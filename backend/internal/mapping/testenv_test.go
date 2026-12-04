package mapping

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/catalog"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/jobs"
	"egafood-membership/backend/internal/points"
)

// Uji mapping member ↔ customer dan verifikasi admin A-03 (I-4a, dokumen 34). Butuh database yang sudah
// `migrate up`, dihubungi sebagai role aplikasi:
//   TEST_DATABASE_URL=postgres://membership_app@localhost:55432/egafood_go?sslmode=disable
// Konfigurasi uji ditulis di TestMain. Nilai OTP sama dengan paket members (database uji bersama).

var testSettings = map[string]string{
	"otp.ttl_seconds": "300", "otp.max_attempts": "3", "otp.resend_cooldown_seconds": "60",
	"otp.lock_seconds": "900", "otp.max_sends_per_hour": "5", "membership.number_format": `"UJI-{ACAK:8}"`,
	"mapping.auto_link_enabled": "true", "mapping.claim_approval_threshold_points": "1000",
	"mapping.shared_phone_max_customers": "3", "mapping.document_due_days": "7", "mapping.lookup_max_per_hour": "1000",
	"uploads.ticket_ttl_minutes": "30",
}

func TestMain(m *testing.M) {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		if err := prepare(url); err != nil {
			fmt.Fprintln(os.Stderr, "penyiapan uji gagal:", err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func prepare(url string) error {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	for k, v := range testSettings {
		if _, err := pool.Exec(ctx, `INSERT INTO system_settings (key, value) VALUES ($1, $2::jsonb)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, k, v); err != nil {
			return err
		}
	}
	for _, rc := range [][]any{{"DATA_TIDAK_COCOK", "Data tidak cocok", false}, {"LAINNYA", "Lainnya", true}} {
		if _, err := pool.Exec(ctx, `INSERT INTO reason_codes (context, code, label, requires_note) VALUES ('MAPPING_REJECTION', $1, $2, $3)
			ON CONFLICT (context, code) DO UPDATE SET active = true, requires_note = EXCLUDED.requires_note`, rc...); err != nil {
			return err
		}
	}
	cat, err := catalog.Load()
	if err != nil {
		return err
	}
	adm, err := admin.New(pool, testConfig(), cat)
	if err != nil {
		return err
	}
	_, err = adm.Provision(ctx, "pertama-"+uuid.NewString()[:8]+"@uji.local", "Super Admin Uji")
	return err
}

func testConfig() *config.Config {
	return &config.Config{Env: config.EnvTest, JWTSigningKey: bytes.Repeat([]byte{3}, 32),
		DataEncryptionKey: bytes.Repeat([]byte{5}, 32), AdminWebBaseURL: "http://admin.uji.local", AccurateMode: "fixture", AdminAccessTTL: 10 * time.Minute, AdminRefreshTTL: 12 * time.Hour,
		AdminInvitationTTL: 72 * time.Hour, AdminPasswordResetTTL: 24 * time.Hour, AdminLoginMaxFailure: 5,
		AdminLockDuration: 15 * time.Minute, AuthRateLimitPerMin: 100000, OTPSender: "log",
		MemberAccessTTL: 15 * time.Minute, MemberRefreshTTL: 720 * time.Hour, MemberOTPTokenTTL: 10 * time.Minute, MemberLoginMaxFailure: 5, MemberLockDuration: 15 * time.Minute,
		MemberCandidateTTL: 15 * time.Minute, BlobURLTTL: 10 * time.Minute}
}

type capture struct {
	mu    sync.Mutex
	codes map[string]string
}

func (c *capture) Send(_ context.Context, p, code, _ string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.codes[p] = code
	return "UJI", nil
}

type env struct {
	t       *testing.T
	ctx     context.Context
	pool    *pgxpool.Pool
	cfg     *config.Config
	adm     *admin.Service
	mem     *members.Service
	pts     *points.Service
	s       *Service
	sent    *capture
	srv     *httptest.Server
	adminID int64
	base    time.Time // tanggal DO uji
	dbs     map[string]int64
	progID  int64
}

func newEnv(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi; uji integrasi dilewati")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	var router http.Handler
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { router.ServeHTTP(w, r) }))
	t.Cleanup(srv.Close)
	cfg := testConfig()
	cfg.BlobDir = t.TempDir()
	cfg.BlobBaseURL = srv.URL + "/api/v1/blob"
	adm, err := admin.New(pool, cfg, cat)
	if err != nil {
		t.Fatal(err)
	}
	if err := adm.SyncPermissions(ctx); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, ctx: ctx, pool: pool, cfg: cfg, adm: adm, pts: points.New(pool), srv: srv, dbs: map[string]int64{},
		sent: &capture{codes: map[string]string{}}}
	workers := river.NewWorkers()
	e.must(e.pts.Workers(workers))
	jc, err := jobs.NewInsertOnly(pool, workers)
	e.must(err)
	e.pts.SetJobs(jc)
	e.mem, err = members.New(pool, cfg)
	e.must(err)
	e.mem.SetSender(e.sent)
	e.s, err = New(pool, adm, e.mem, e.pts, cfg)
	e.must(err)
	e.must(pool.QueryRow(ctx, `SELECT id FROM admin_users ORDER BY id LIMIT 1`).Scan(&e.adminID))
	e.base = time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(rand.Int64N(300_000))*3)
	e.setToday(5)
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", func(r chi.Router) { adm.Mount(r); e.mem.Mount(r); e.s.Mount(r) })
	router = r
	return e
}

// setToday: "hari ini" layanan mapping = base + n hari (tengah hari waktu lokal). Klaim dan pengecualian memakai
// tanggal ini; sesi member tetap memakai jam nyata.
func (e *env) setToday(n int) {
	d := e.base.AddDate(0, 0, n)
	local := time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, time.Local)
	e.s.SetClock(func() time.Time { return local })
}

func (e *env) must(err error) {
	e.t.Helper()
	if err != nil {
		e.t.Fatal(err)
	}
}

func uniq(prefix string) string { return prefix + strings.ReplaceAll(uuid.NewString()[:8], "-", "") }

func newPhone() string { return fmt.Sprintf("+62813%08d", rand.IntN(100_000_000)) }

func (e *env) one(sql string, args ...any) int64 {
	e.t.Helper()
	var n int64
	if err := e.pool.QueryRow(e.ctx, sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
	return n
}

func (e *env) text(sql string, args ...any) string {
	e.t.Helper()
	var s string
	if err := e.pool.QueryRow(e.ctx, sql, args...).Scan(&s); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
	return s
}

func (e *env) database(alias, status string) int64 {
	e.t.Helper()
	var acct, id int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO accurate_accounts (public_id, auth_type, accurate_user_id, connection_status)
		VALUES ($1, 'OAUTH', $2, 'DISCONNECTED') RETURNING id`, uuid.New(), "uji-map-"+uuid.NewString()).Scan(&acct))
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO accurate_databases (public_id, accurate_account_id, accurate_db_id, alias,
		  integration_status, sync_interval_minutes, point_processing_status, last_success_sync_at)
		VALUES ($1, $2, $3, $4, $5, 60, 'RUNNING', now()) RETURNING id`, uuid.New(), acct, 7_000_000_000+rand.Int64N(1_000_000_000),
		alias+" "+uniq(""), status).Scan(&id))
	e.dbs[alias] = id
	return id
}

func (e *env) dbPub(alias string) string {
	return e.text(`SELECT public_id::text FROM accurate_databases WHERE id = $1`, e.dbs[alias])
}

type cust struct {
	id          int64
	no, name    string
	mobile, wa  *string
	suspended   bool
	deleted     bool
	accrualDOID int64
}

func (e *env) customer(db string, c cust) cust {
	e.t.Helper()
	if c.id == 0 {
		c.id = rand.Int64N(1 << 40)
	}
	if c.no == "" {
		c.no = uniq("CUST-")
	}
	if c.name == "" {
		c.name = "Toko Makmur Jaya"
	}
	_, err := e.pool.Exec(e.ctx, `INSERT INTO accurate_customers (accurate_database_id, accurate_customer_id, customer_no, name,
		mobile_phone_e164, whatsapp_no_e164, suspended, deleted_in_source, address, category_name)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'Jl. Uji 1', 'Retail')`, e.dbs[db], c.id, c.no, c.name, c.mobile, c.wa,
		c.suspended, c.deleted)
	e.must(err)
	return c
}

// program aktif 3 hari mulai base dengan masa klaim 90 hari dan satu produk eligible.
func (e *env) program(db string) {
	e.t.Helper()
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO loyalty_programs (public_id, code, name, status, effective_from, effective_to,
		  claim_window_days, activation_basis, value_source, expiry_policy, redemption_hold_days)
		VALUES ($1, $2, 'Program Uji', 'ACTIVE', $3, $4, 90, 'INVOICE_ISSUED', 'SALES_INVOICE', 'NONE', 0) RETURNING id`,
		uuid.New(), fmt.Sprintf("UJIM_%d", rand.Int64N(1<<62)), e.base, e.base.AddDate(0, 0, 2)).Scan(&e.progID))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO point_rule_versions (program_id, version_no, rupiah_per_point, effective_from, created_by_admin_id)
		VALUES ($1, 1, 10, $2, $3)`, e.progID, e.base, e.adminID)
	e.must(err)
	_, err = e.pool.Exec(e.ctx, `INSERT INTO eligible_products (program_id, accurate_database_id, accurate_item_id, effective_from,
		created_by_admin_id) VALUES ($1, $2, 5001, $3, $4)`, e.progID, e.dbs[db], e.base, e.adminID)
	e.must(err)
}

// deliveryOrder: DO tanggal base untuk customer, dievaluasi (tanpa pemilik → UNCLAIMED). Poin = 10% × qty × harga.
func (e *env) deliveryOrder(db string, customer int64, qty int) int64 {
	e.t.Helper()
	var doID, revID int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO delivery_orders (public_id, accurate_database_id, accurate_do_id, do_number,
		  trans_date, accurate_customer_id, currency_code, inclusive_tax, current_revision_no)
		VALUES ($1, $2, $3, $4, $5, $6, 'IDR', false, 1) RETURNING id`, uuid.New(), e.dbs[db], rand.Int64N(1<<40), uniq("DO-"),
		e.base, customer).Scan(&doID))
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO delivery_order_revisions (delivery_order_id, revision_no, payload_hash, change_type,
		accurate_customer_id) VALUES ($1, 1, $2, 'CREATED', $3) RETURNING id`, doID, []byte(uuid.NewString()), customer).Scan(&revID))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO delivery_order_lines (revision_id, line_no, accurate_item_id, quantity, unit_price)
		VALUES ($1, 1, 5001, $2, 10000)`, revID, qty)
	e.must(err)
	_, err = e.pts.Evaluate(e.ctx, doID)
	e.must(err)
	if st := e.text(`SELECT state FROM point_accruals WHERE delivery_order_id = $1`, doID); st != "UNCLAIMED" {
		e.t.Fatalf("DO uji harap UNCLAIMED, dapat %s", st)
	}
	return doID
}

// ---- admin ----

var (
	makerPerms   = []string{"mappings:view", "mappings:approve", "mappings.unlink:create", "approvals:view"}
	checkerPerms = append([]string{"mappings.claim:approve", "mappings.unlink:approve"}, makerPerms...)
)

func (e *env) seedAdmin(perms []string, dbAliases ...string) (int64, string) {
	e.t.Helper()
	pub, sess := uuid.New(), uuid.New()
	var id, roleID int64
	all := len(dbAliases) == 0
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO admin_users (public_id, email, name, password_hash, all_databases)
		VALUES ($1, $2, 'Admin Uji', 'x', $3) RETURNING id`, pub, uniq("admin")+"@uji.local", all).Scan(&id))
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO roles (public_id, code, name) VALUES ($1, $2, 'Role Uji') RETURNING id`,
		uuid.New(), strings.ToUpper(uniq("UJI_"))).Scan(&roleID))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO role_permissions (role_id, permission_code) SELECT $1, unnest($2::text[])`, roleID, perms)
	e.must(err)
	_, err = e.pool.Exec(e.ctx, `INSERT INTO admin_user_roles VALUES ($1, $2)`, id, roleID)
	e.must(err)
	for _, a := range dbAliases {
		_, err := e.pool.Exec(e.ctx, `INSERT INTO admin_data_scopes VALUES ($1, $2)`, id, e.dbs[a])
		e.must(err)
	}
	_, err = e.pool.Exec(e.ctx, `INSERT INTO admin_sessions (public_id, admin_user_id, refresh_token_hash, expires_at)
		VALUES ($1, $2, $3, now() + interval '1 hour')`, sess, id, []byte(uuid.NewString()))
	e.must(err)
	m := hmac.New(sha256.New, e.cfg.JWTSigningKey)
	m.Write([]byte("admin-access"))
	now := time.Now()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sid": sess.String(), "iss": "egafood-membership", "sub": pub.String(), "aud": []string{"admin"},
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}).SignedString(m.Sum(nil))
	e.must(err)
	return id, tok
}

func idem() []string { return []string{"Idempotency-Key", uniq("idem-key-uji-map-")} }

// ---- member ----

type member struct {
	phone, token string
	userID       int64
}

func (e *env) member() member {
	e.t.Helper()
	p := newPhone()
	r := e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": p, "purpose": "AUTH"})
	e.expect(r, 202, "")
	r = e.do("POST", "/auth/verify-otp", "", map[string]any{"otp_request_id": r.data()["otp_request_id"], "code": e.sent.codes[p]})
	e.expect(r, 200, "")
	r = e.do("POST", "/auth/register", "", map[string]any{"otp_token": r.data()["otp_token"],
		"device": map[string]any{"device_id": uniq("perangkat-"), "platform": "ANDROID"}, "name": "Budi Santoso",
		"password":     "kata sandi uji 1",
		"company_name": "Toko Makmur Jaya",
		"consents":     map[string]any{"tnc_version": "v1", "privacy_version": "v1", "marketing_opt_in": false}})
	e.expect(r, 201, "")
	m := member{phone: p, token: r.data()["access_token"].(string)}
	m.userID = e.one(`SELECT id FROM member_users WHERE phone_e164 = $1`, p)
	return m
}

// pendingLink: V-3 (dokumen 48 §8) — satu-satunya jalur member adalah nomor HP. Customer diberi HP member, lalu batas
// HP bersama diset 0 sehingga hasilnya menunggu verifikasi admin (RG-7). Mengembalikan ID publik mapping.
func (e *env) pendingLink(m member, db string, c cust) string {
	e.t.Helper()
	_, err := e.pool.Exec(e.ctx, `UPDATE accurate_customers SET mobile_phone_e164 = $1
		WHERE accurate_database_id = $2 AND accurate_customer_id = $3`, m.phone, e.dbs[db], c.id)
	e.must(err)
	e.setSetting("mapping.shared_phone_max_customers", "0")
	r := e.do("POST", "/membership/link-customer/phone-candidates", m.token, nil)
	e.expect(r, 200, "")
	want, cand := maskNo(&c.no), ""
	for _, x := range r.list() {
		if k := x.(map[string]any); k["customer_no_masked"] == want {
			cand = k["candidate_id"].(string)
		}
	}
	if cand == "" {
		e.t.Fatalf("kandidat %s tidak ditemukan: %s", want, r.Raw)
	}
	r = e.do("POST", "/membership/link-customer/phone", m.token, map[string]any{"candidate_ids": []string{cand}})
	e.expect(r, 200, "")
	lr := r.list()[0].(map[string]any)
	if lr["result"] != "PENDING" {
		e.t.Fatalf("harap PENDING: %s", r.Raw)
	}
	e.setSetting("mapping.shared_phone_max_customers", testSettings["mapping.shared_phone_max_customers"])
	return lr["link"].(map[string]any)["id"].(string)
}

func (e *env) accountStatus(m member) string {
	return e.text(`SELECT account_status FROM member_users WHERE id = $1`, m.userID)
}

func (e *env) mappingStatus(pub string) string {
	return e.text(`SELECT status FROM membership_customer_mappings WHERE public_id = $1`, pub)
}

func (e *env) reassignJobs(pub, mode string) int64 {
	return e.one(`SELECT count(*) FROM river_job j JOIN membership_customer_mappings m ON j.args->>'mapping_id' = m.id::text
		WHERE j.kind = 'mapping.reassign' AND m.public_id = $1 AND j.args->>'mode' = $2`, pub, mode)
}

// ---- HTTP ----

type resp struct {
	Status int
	Body   map[string]any
	Raw    []byte
}

func (r resp) data() map[string]any { m, _ := r.Body["data"].(map[string]any); return m }
func (r resp) list() []any          { l, _ := r.Body["data"].([]any); return l }
func (r resp) code() string {
	e, _ := r.Body["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}
func (r resp) detail(k string) any {
	e, _ := r.Body["error"].(map[string]any)
	d, _ := e["details"].(map[string]any)
	return d[k]
}
func (r resp) field(k string) string {
	f, _ := r.detail("fields").(map[string]any)
	s, _ := f[k].(string)
	return s
}

func (e *env) do(method, path, token string, body any, hdr ...string) resp {
	e.t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	url := path
	if !strings.HasPrefix(path, "http") {
		url = e.srv.URL + "/api/v1" + path
	}
	req, _ := http.NewRequest(method, url, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(res.Body)
	out := resp{Status: res.StatusCode, Raw: buf.Bytes()}
	_ = json.Unmarshal(buf.Bytes(), &out.Body)
	return out
}

func (e *env) raw(method, url, contentType string, body []byte) (int, []byte) {
	e.t.Helper()
	req, _ := http.NewRequest(method, url, bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(res.Body)
	return res.StatusCode, buf.Bytes()
}

func (e *env) expect(r resp, status int, code string) {
	e.t.Helper()
	if r.Status != status || (code != "" && r.code() != code) {
		e.t.Fatalf("harap %d %s, dapat %d %s", status, code, r.Status, string(r.Raw))
	}
}

func (e *env) expectField(r resp, field, code string) {
	e.t.Helper()
	if r.Status != 422 || r.field(field) != code {
		e.t.Fatalf("harap %s=%s, dapat %d %s", field, code, r.Status, string(r.Raw))
	}
}

// setSetting mengubah konfigurasi untuk satu uji lalu memulihkannya.
func (e *env) setSetting(key, value string) {
	e.t.Helper()
	_, err := e.pool.Exec(e.ctx, `UPDATE system_settings SET value = $2::jsonb WHERE key = $1`, key, value)
	e.must(err)
	e.t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `UPDATE system_settings SET value = $2::jsonb WHERE key = $1`, key, testSettings[key])
	})
}

// pngBytes: berkas PNG kecil (DetectContentType mengenali tanda tangan PNG).
func pngBytes() []byte {
	return append([]byte("\x89PNG\x0d\x0a\x1a\x0a"), bytes.Repeat([]byte{7}, 120)...)
}

// upload membuat tiket lalu mengunggah file lewat URL bertanda tangan.
func (e *env) upload(m member) string {
	e.t.Helper()
	body := pngBytes()
	r := e.do("POST", "/uploads/mapping-evidence", m.token, map[string]any{"content_type": "image/png", "size_bytes": len(body)})
	e.expect(r, 201, "")
	st, raw := e.raw("PUT", r.data()["upload_url"].(string), "image/png", body)
	if st != 204 {
		e.t.Fatalf("unggah gagal: %d %s", st, raw)
	}
	return r.data()["upload_id"].(string)
}
