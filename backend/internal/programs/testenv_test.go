package programs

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
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/catalog"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/jobs"
	"egafood-membership/backend/internal/points"
)

// Uji endpoint program, aturan, produk program, dan customer dikecualikan (I-3b2). Butuh database yang sudah
// `migrate up`, dihubungi sebagai role aplikasi:
//   TEST_DATABASE_URL=postgres://membership_app@localhost:55432/egafood_go?sslmode=disable
// Setiap uji memakai rentang tanggal program unik (tahun 3000 ke atas) dan jam layanan yang digeser ke rentang itu.

func TestMain(m *testing.M) {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		if err := provision(url); err != nil {
			fmt.Fprintln(os.Stderr, "provisioning uji gagal:", err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func testConfig() *config.Config {
	return &config.Config{Env: config.EnvTest, JWTSigningKey: bytes.Repeat([]byte{3}, 32),
		DataEncryptionKey: bytes.Repeat([]byte{5}, 32), AdminWebBaseURL: "http://admin.uji.local", TOTPIssuer: "Membership Uji",
		AccurateMode: "fixture", AdminAccessTTL: 10 * time.Minute, AdminRefreshTTL: 12 * time.Hour,
		AdminChallengeTTL: 5 * time.Minute, AdminInvitationTTL: 72 * time.Hour, AdminLoginMaxFailure: 5,
		AdminLockDuration: 15 * time.Minute, AuthRateLimitPerMin: 100000}
}

func provision(url string) error {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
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

// batchSpy mencatat evaluate_batch yang diantrekan.
type batchSpy struct {
	pts *points.Service
	dbs []int64
}

func (b *batchSpy) QueueBatch(ctx context.Context, tx pgx.Tx, dbID int64) error {
	b.dbs = append(b.dbs, dbID)
	return b.pts.QueueBatch(ctx, tx, dbID)
}

type env struct {
	t       *testing.T
	ctx     context.Context
	pool    *pgxpool.Pool
	cfg     *config.Config
	adm     *admin.Service
	pts     *points.Service
	spy     *batchSpy
	s       *Service
	srv     *httptest.Server
	adminID int64
	base    time.Time // tanggal mulai program uji
	today   time.Time // "hari ini" layanan
	dbs     map[string]int64
}

const codePrefix = "UJIP_"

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
	cfg := testConfig()
	adm, err := admin.New(pool, cfg, cat)
	if err != nil {
		t.Fatal(err)
	}
	if err := adm.SyncPermissions(ctx); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, ctx: ctx, pool: pool, cfg: cfg, adm: adm, pts: points.New(pool), dbs: map[string]int64{}}
	workers := river.NewWorkers()
	if err := e.pts.Workers(workers); err != nil {
		t.Fatal(err)
	}
	jc, err := jobs.NewInsertOnly(pool, workers)
	if err != nil {
		t.Fatal(err)
	}
	e.pts.SetJobs(jc)
	e.spy = &batchSpy{pts: e.pts}
	if e.s, err = New(pool, adm, e.pts, e.spy, cfg); err != nil {
		t.Fatal(err)
	}
	e.must(pool.QueryRow(ctx, `SELECT id FROM admin_users ORDER BY id LIMIT 1`).Scan(&e.adminID))
	e.base = time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(rand.Int64N(300_000))*3)
	e.setToday(e.base.AddDate(0, 0, 2))
	// Satu draf pada satu waktu: draf sisa uji sebelumnya di database bersama ditutup (hanya kode uji, awalan UJI).
	_, err = pool.Exec(ctx, `UPDATE loyalty_programs SET status = 'ENDED', activation_basis = COALESCE(activation_basis, 'MANUAL'),
		value_source = COALESCE(value_source, 'DELIVERY_ORDER'), claim_window_days = COALESCE(claim_window_days, 0),
		expiry_policy = 'NONE', expiry_months = NULL, effective_to = effective_from
		WHERE status = 'DRAFT' AND code LIKE 'UJI%'`)
	e.must(err)
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", func(r chi.Router) { adm.Mount(r); e.s.Mount(r) })
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)
	return e
}

// setToday menggeser "hari ini" layanan program (tengah hari agar zona server tidak menggeser tanggal).
func (e *env) setToday(d time.Time) {
	e.today = d
	local := time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, time.Local)
	e.s.SetClock(func() time.Time { return local })
}

func (e *env) day(n int) string { return e.base.AddDate(0, 0, n).Format(time.DateOnly) }

func (e *env) must(err error) {
	e.t.Helper()
	if err != nil {
		e.t.Fatal(err)
	}
}

func uniq(prefix string) string { return prefix + strings.ReplaceAll(uuid.NewString()[:8], "-", "") }

func (e *env) database(alias, processing string) int64 {
	e.t.Helper()
	var acct, id int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO accurate_accounts (public_id, auth_type, accurate_user_id, connection_status)
		VALUES ($1, 'OAUTH', $2, 'DISCONNECTED') RETURNING id`, uuid.New(), "uji-prog-"+uuid.NewString()).Scan(&acct))
	reason := any(nil)
	if processing == "PAUSED" {
		reason = "NOT_ACTIVATED"
	}
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO accurate_databases (public_id, accurate_account_id, accurate_db_id, alias,
		  integration_status, sync_interval_minutes, point_processing_status, point_processing_pause_reason)
		VALUES ($1, $2, $3, $4, 'ACTIVE', 60, $5, $6) RETURNING id`, uuid.New(), acct, 6_000_000_000+rand.Int64N(1_000_000_000),
		alias+" "+uniq(""), processing, reason).Scan(&id))
	e.dbs[alias] = id
	return id
}

func (e *env) dbPub(alias string) string {
	var pub string
	e.must(e.pool.QueryRow(e.ctx, `SELECT public_id::text FROM accurate_databases WHERE id = $1`, e.dbs[alias]).Scan(&pub))
	return pub
}

func (e *env) item(db string, id int64, name string) {
	_, err := e.pool.Exec(e.ctx, `INSERT INTO accurate_items (accurate_database_id, accurate_item_id, item_no, name)
		VALUES ($1, $2, $3, $4)`, e.dbs[db], id, fmt.Sprintf("IT-%d", id), name)
	e.must(err)
}

func (e *env) customer(db string, id int64, name string) {
	_, err := e.pool.Exec(e.ctx, `INSERT INTO accurate_customers (accurate_database_id, accurate_customer_id, customer_no, name)
		VALUES ($1, $2, $3, $4)`, e.dbs[db], id, fmt.Sprintf("C-%d", id), name)
	e.must(err)
}

// deliveryOrder: DO bertanggal base+offset, sudah dievaluasi (last_evaluated_at terisi).
func (e *env) deliveryOrder(db string, offset int) int64 {
	var id int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO delivery_orders (public_id, accurate_database_id, accurate_do_id, do_number,
		  trans_date, status, currency_code, inclusive_tax, current_revision_no, last_evaluated_at)
		VALUES ($1, $2, $3, $4, $5, 'INVOICED', 'IDR', false, 1, now()) RETURNING id`, uuid.New(), e.dbs[db],
		rand.Int64N(1<<40), uniq("DO-"), e.base.AddDate(0, 0, offset)).Scan(&id))
	return id
}

func (e *env) one(sql string, args ...any) int64 {
	e.t.Helper()
	var n int64
	if err := e.pool.QueryRow(e.ctx, sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
	return n
}

func (e *env) seedAdmin(perms []string, dbAliases ...string) (int64, string) {
	e.t.Helper()
	pub, sess := uuid.New(), uuid.New()
	var id, roleID int64
	all := len(dbAliases) == 0
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO admin_users (public_id, email, name, password_hash, totp_enabled_at, all_databases)
		VALUES ($1, $2, 'Admin Uji', 'x', now(), $3) RETURNING id`, pub, uniq("admin")+"@uji.local", all).Scan(&id))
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

// Izin maker Finance dan checker (Super Admin untuk aturan dan program, dokumen 28 PP-9).
var (
	makerPerms = []string{"point_rules:view", "point_rules:edit", "eligible_products:view", "eligible_products:edit",
		"excluded_customers:view", "excluded_customers:edit", "approvals:view"}
	checkerPerms = append([]string{"point_rules:approve", "eligible_products:approve"}, makerPerms...)
)

type resp struct {
	Status int
	Body   map[string]any
	Raw    []byte
}

func (r resp) data() map[string]any { m, _ := r.Body["data"].(map[string]any); return m }
func (r resp) list() []any          { l, _ := r.Body["data"].([]any); return l }
func (r resp) meta() map[string]any { m, _ := r.Body["meta"].(map[string]any); return m }
func (r resp) code() string {
	e, _ := r.Body["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}

// field: details.fields[k] dari VALIDATION_FAILED.
func (r resp) field(k string) string {
	e, _ := r.Body["error"].(map[string]any)
	d, _ := e["details"].(map[string]any)
	f, _ := d["fields"].(map[string]any)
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
	req, _ := http.NewRequest(method, e.srv.URL+"/api/v1"+path, rd)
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

func idem() []string { return []string{"Idempotency-Key", uniq("idem-key-uji-")} }

// activeProgram membuat program draf lewat API, versi aturan pertama, lalu memberlakukannya lewat checker.
func (e *env) activeProgram(maker, checker string) string {
	e.t.Helper()
	r := e.do("POST", "/admin/programs", maker, map[string]any{"code": fmt.Sprintf("%s%d", codePrefix, rand.Int64N(1<<40)),
		"name": "Program Uji", "effective_from": e.day(0), "effective_to": e.day(30), "activation_basis": "INVOICE_ISSUED",
		"value_source": "DELIVERY_ORDER", "claim_window_days": 30, "expiry_policy": "NONE"})
	e.expect(r, 201, "")
	id := r.data()["id"].(string)
	e.expect(e.do("POST", "/admin/programs/"+id+"/rule-versions", maker, map[string]any{"general_percentage": "10",
		"reason": "versi pertama"}), 200, "")
	a := e.do("POST", "/admin/programs/"+id+"/activate", maker, map[string]any{"reason": "mulai program"}, idem()...)
	e.expect(a, 202, "")
	e.expect(e.do("POST", "/admin/approvals/"+a.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	return id
}
