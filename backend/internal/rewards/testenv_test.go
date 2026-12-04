package rewards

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

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/catalog"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/notify"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/points"
)

// Uji katalog reward, penukaran, dan antrean A-05 (I-5a, dokumen 37/38). Butuh database yang sudah `migrate up`,
// dihubungi sebagai role aplikasi:
//   TEST_DATABASE_URL=postgres://membership_app@localhost:55432/egafood_go?sslmode=disable
// Nilai konfigurasi di bawah hanya untuk uji; nilai sebenarnya diisi admin di Konfigurasi sistem.

var testSettings = map[string]string{
	"otp.ttl_seconds": "300", "otp.max_attempts": "3", "otp.resend_cooldown_seconds": "60",
	"otp.lock_seconds": "900", "otp.max_sends_per_hour": "5", "membership.number_format": `"UJI-{ACAK:8}"`,
	"redemption.number_format": `"UJIR-{URUT:8}"`, "redemption.refund_grace_days": "30",
	"redemption.high_value_threshold_points": "1000000", "reward.low_stock_threshold": "3",
}

var rejectReasons = [][]any{{"STOK_FISIK_HABIS", "Stok fisik habis", false}, {"LAINNYA", "Lainnya", true}}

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
	for _, rc := range rejectReasons {
		if _, err := pool.Exec(ctx, `INSERT INTO reason_codes (context, code, label, requires_note) VALUES ('REDEMPTION_REJECTION', $1, $2, $3)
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

func (c *capture) code(p string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.codes[p]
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
	ntf     *notify.Service
	sent    *capture
	srv     *httptest.Server
	adminID int64
	tag     string // awalan nama reward uji ini, untuk menyaring antrean bersama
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
	adm, err := admin.New(pool, cfg, cat)
	if err != nil {
		t.Fatal(err)
	}
	if err := adm.SyncPermissions(ctx); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, ctx: ctx, pool: pool, cfg: cfg, adm: adm, pts: points.New(pool), srv: srv,
		sent: &capture{codes: map[string]string{}}, tag: uniq("Uji ")}
	e.mem, err = members.New(pool, cfg)
	e.must(err)
	e.mem.SetSender(e.sent)
	e.s, err = New(pool, adm, e.mem, e.pts, cfg)
	e.must(err)
	e.ntf, err = notify.New(pool, e.mem, cfg)
	e.must(err)
	e.must(pool.QueryRow(ctx, `SELECT id FROM admin_users ORDER BY id LIMIT 1`).Scan(&e.adminID))
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", func(r chi.Router) { adm.Mount(r); e.mem.Mount(r); e.s.Mount(r); e.ntf.Mount(r) })
	router = r
	return e
}

// setNow memajukan jam layanan reward dan mesin poin bersama-sama.
func (e *env) setNow(t time.Time) {
	e.s.SetClock(func() time.Time { return t })
	e.pts.SetClock(func() time.Time { return t })
}

func (e *env) must(err error) {
	e.t.Helper()
	if err != nil {
		e.t.Fatal(err)
	}
}

func uniq(prefix string) string { return prefix + strings.ReplaceAll(uuid.NewString()[:8], "-", "") }

func newPhone() string { return fmt.Sprintf("+62814%08d", rand.IntN(100_000_000)) }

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

func (e *env) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(e.ctx, sql, args...); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
}

// setSetting mengubah konfigurasi untuk satu uji lalu memulihkannya. value "" menghapus kunci.
func (e *env) setSetting(key, value string) {
	e.t.Helper()
	if value == "" {
		e.exec(`DELETE FROM system_settings WHERE key = $1`, key)
	} else {
		e.exec(`INSERT INTO system_settings (key, value) VALUES ($1, $2::jsonb)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, key, value)
	}
	e.t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `INSERT INTO system_settings (key, value) VALUES ($1, $2::jsonb)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, key, testSettings[key])
	})
}

// ---- data reward ----

type category struct {
	id  int64
	pub string
}

func (e *env) category(name string, active bool) category {
	e.t.Helper()
	var c category
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO reward_categories (public_id, name, active) VALUES ($1, $2, $3)
		RETURNING id, public_id::text`, uuid.New(), e.tag+" "+name, active).Scan(&c.id, &c.pub))
	return c
}

type reward struct {
	id      int64
	pub     string
	name    string
	points  int64
	stock   int
	status  string
	targets []string
	start   *time.Time
	end     *time.Time
	cat     *category
}

func (e *env) reward(x reward) reward {
	e.t.Helper()
	if x.status == "" {
		x.status = "ACTIVE"
	}
	if x.targets == nil {
		x.targets = []string{}
	}
	x.name = e.tag + " " + x.name
	var catID *int64
	if x.cat != nil {
		catID = &x.cat.id
	}
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO rewards (public_id, category_id, name, description, terms, required_points,
		  stock, status, start_at, end_at, target_categories)
		VALUES ($1, $2, $3, 'Deskripsi uji', 'Syarat uji', $4, $5, $6, $7, $8, $9) RETURNING id, public_id::text`,
		uuid.New(), catID, x.name, x.points, x.stock, x.status, x.start, x.end, x.targets).Scan(&x.id, &x.pub))
	e.t.Cleanup(func() { e.stockReconciled(x) })
	return x
}

// stockReconciled (rencana I-5 §2.4): stok = stok awal + jumlah pergerakan, dan stock_after pergerakan terakhir sama
// dengan stok sekarang. Reward uji dibuat langsung dengan stok awal, tanpa baris INITIAL.
func (e *env) stockReconciled(x reward) {
	var now, sum int64
	var last *int64
	if err := e.pool.QueryRow(e.ctx, `SELECT r.stock, COALESCE(SUM(m.change), 0),
		  (SELECT stock_after FROM reward_stock_movements WHERE reward_id = r.id ORDER BY id DESC LIMIT 1)
		FROM rewards r LEFT JOIN reward_stock_movements m ON m.reward_id = r.id WHERE r.id = $1 GROUP BY r.id`,
		x.id).Scan(&now, &sum, &last); err != nil {
		e.t.Errorf("rekonsiliasi stok %s: %v", x.name, err)
		return
	}
	if now != int64(x.stock)+sum || (last != nil && *last != now) {
		e.t.Errorf("rekonsiliasi stok %s: stok %d, awal %d + pergerakan %d, stock_after terakhir %v", x.name, now, x.stock, sum, last)
	}
}

func (e *env) stock(x reward) int64 { return e.one(`SELECT stock FROM rewards WHERE id = $1`, x.id) }

// ---- member ----

type member struct {
	phone, token string
	userID, ms   int64
}

func (e *env) member(category string, verified bool) member {
	e.t.Helper()
	p := newPhone()
	r := e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": p, "purpose": "AUTH"})
	e.expect(r, 202, "")
	r = e.do("POST", "/auth/verify-otp", "", map[string]any{"otp_request_id": r.data()["otp_request_id"], "code": e.sent.code(p)})
	e.expect(r, 200, "")
	r = e.do("POST", "/auth/register", "", map[string]any{"otp_token": r.data()["otp_token"],
		"device": map[string]any{"device_id": uniq("perangkat-"), "platform": "ANDROID"}, "name": "Budi Santoso",
		"password":     "kata sandi uji 1",
		"company_name": "Toko Makmur Jaya",
		"consents":     map[string]any{"tnc_version": "v1", "privacy_version": "v1", "marketing_opt_in": false}})
	e.expect(r, 201, "")
	m := member{phone: p, token: r.data()["access_token"].(string)}
	m.userID = e.one(`SELECT id FROM member_users WHERE phone_e164 = $1`, p)
	m.ms = e.one(`SELECT id FROM memberships WHERE member_user_id = $1`, m.userID)
	e.exec(`UPDATE memberships SET address = 'Jl. Melati No. 5, Bandung', category = $2, category_source = 'ADMIN' WHERE id = $1`,
		m.ms, category)
	if verified {
		e.exec(`UPDATE member_users SET account_status = 'VERIFIED' WHERE id = $1`, m.userID)
	}
	return m
}

// grant memberi poin siap ditukar lewat ADJUSTMENT admin (satu lot). expires nil = tanpa kedaluwarsa.
func (e *env) grant(m member, pts int64, expires *time.Time) int64 {
	e.t.Helper()
	tx, err := e.pool.Begin(e.ctx)
	e.must(err)
	defer func() { _ = tx.Rollback(e.ctx) }()
	_, err = tx.Exec(e.ctx, `INSERT INTO point_balances (membership_id) VALUES ($1) ON CONFLICT DO NOTHING`, m.ms)
	e.must(err)
	var before int64
	e.must(tx.QueryRow(e.ctx, `SELECT available FROM point_balances WHERE membership_id = $1 FOR UPDATE`, m.ms).Scan(&before))
	var id, lot int64
	e.must(tx.QueryRow(e.ctx, `INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points,
		  bucket_balance_before, bucket_balance_after, source_type, reason, idempotency_key, created_by_type, created_by_id)
		VALUES ($1, $2, 'ADJUSTMENT', 'AVAILABLE', $3, $4, $5, 'MANUAL_ADJUSTMENT', 'uji', $6, 'ADMIN', $7) RETURNING id`,
		uuid.New(), m.ms, pts, before, before+pts, uniq("UJI-GRANT-"), e.adminID).Scan(&id))
	e.must(tx.QueryRow(e.ctx, `INSERT INTO point_lots (membership_id, source_ledger_id, original_points, remaining_points,
		earned_at, expires_at) VALUES ($1, $2, $3, $3, now() - interval '1 day', $4) RETURNING id`, m.ms, id, pts, expires).Scan(&lot))
	_, err = tx.Exec(e.ctx, `UPDATE point_balances SET available = available + $2, lifetime_earned = lifetime_earned + $2
		WHERE membership_id = $1`, m.ms, pts)
	e.must(err)
	e.must(tx.Commit(e.ctx))
	return lot
}

// debt mencatat utang poin (koreksi tertunda, OBD-13).
func (e *env) debt(m member, pts int64) {
	e.t.Helper()
	e.exec(`INSERT INTO point_balances (membership_id) VALUES ($1) ON CONFLICT DO NOTHING`, m.ms)
	before := e.one(`SELECT point_debt FROM point_balances WHERE membership_id = $1`, m.ms)
	e.exec(`INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points, bucket_balance_before,
		  bucket_balance_after, source_type, reason, idempotency_key, created_by_type, created_by_id)
		VALUES ($1, $2, 'DEBT_RECORDED', 'DEBT', $3, $4, $5, 'MANUAL_ADJUSTMENT', 'uji', $6, 'ADMIN', $7)`,
		uuid.New(), m.ms, pts, before, before+pts, uniq("UJI-DEBT-"), e.adminID)
	e.exec(`UPDATE point_balances SET point_debt = point_debt + $2 WHERE membership_id = $1`, m.ms, pts)
}

func (e *env) available(m member) int64 {
	return e.one(`SELECT COALESCE((SELECT available FROM point_balances WHERE membership_id = $1), 0)`, m.ms)
}

// reconciled: empat pemeriksaan rekonsiliasi saldo (dokumen 20 §4.7) bersih untuk member ini.
func (e *env) reconciled(ms ...member) {
	e.t.Helper()
	all, err := e.pts.Reconcile(e.ctx)
	e.must(err)
	for _, d := range all {
		for _, m := range ms {
			if d.Member != nil && *d.Member == m.ms {
				e.t.Fatalf("rekonsiliasi %s: %s", d.Check, d.Detail)
			}
		}
	}
}

func (e *env) redeem(m member, x reward, key string, body map[string]any) resp {
	e.t.Helper()
	if body == nil {
		body = map[string]any{}
	}
	if _, ok := body["reward_id"]; !ok {
		body["reward_id"] = x.pub
	}
	if _, ok := body["expected_points"]; !ok {
		body["expected_points"] = x.points
	}
	if key == "" {
		key = uniq("idem-key-uji-rdm-")
	}
	return e.do("POST", "/rewards/redeem", m.token, body, "Idempotency-Key", key)
}

// ---- admin ----

var (
	viewPerms = []string{"redemptions:view"}
	allPerms  = []string{"redemptions:view", "redemptions:approve", "redemptions:fulfil"}
)

func (e *env) seedAdmin(name string, perms []string) (int64, string) {
	e.t.Helper()
	pub, sess := uuid.New(), uuid.New()
	var id, roleID int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO admin_users (public_id, email, name, password_hash, all_databases)
		VALUES ($1, $2, $3, 'x', true) RETURNING id`, pub, uniq("admin")+"@uji.local", name).Scan(&id))
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO roles (public_id, code, name) VALUES ($1, $2, 'Role Uji') RETURNING id`,
		uuid.New(), strings.ToUpper(uniq("UJI_"))).Scan(&roleID))
	e.exec(`INSERT INTO role_permissions (role_id, permission_code) SELECT $1, unnest($2::text[])`, roleID, perms)
	e.exec(`INSERT INTO admin_user_roles VALUES ($1, $2)`, id, roleID)
	e.exec(`INSERT INTO admin_sessions (public_id, admin_user_id, refresh_token_hash, expires_at)
		VALUES ($1, $2, $3, now() + interval '1 hour')`, sess, id, []byte(uuid.NewString()))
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

// ---- HTTP ----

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
		e.t.Error(err)
		return resp{}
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

func num(v any) int64 { f, _ := v.(float64); return int64(f) }
