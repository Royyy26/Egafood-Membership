package integration

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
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
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/catalog"
	"egafood-membership/backend/internal/integration/accurate/fixture"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/jobs"
)

// Uji integrasi butuh database yang sudah `migrate up` (termasuk tabel River), dihubungi sebagai role aplikasi:
//   TEST_DATABASE_URL=postgres://membership_app@localhost:55432/egafood_t?sslmode=disable
// Setiap uji memakai ID database Accurate dan akun acak sehingga uji bisa diulang tanpa membersihkan tabel.

type env struct {
	t    *testing.T
	pool *pgxpool.Pool
	cfg  *config.Config
	adm  *admin.Service
	s    *Service
	fx   *fixture.Adapter
	srv  *httptest.Server
	dbID map[string]int64 // alias → accurate_db_id acak
}

func newEnv(t *testing.T) *env {
	t.Helper()
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi; uji integrasi dilewati")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("TEST_DATABASE_URL"))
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
	d, err := fixture.Load("../../testdata/fixtures/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	// ID acak: accurate_db_id unik global dan akun unik per pengguna Accurate.
	e := &env{t: t, pool: pool, cfg: cfg, adm: adm, dbID: map[string]int64{}}
	base := 9_000_000_000 + rand.Int64N(1_000_000_000)*10
	d.Account.UserID = "uji-" + uuid.NewString()
	for i := range d.Databases {
		d.Databases[i].AccurateDBID = base + int64(i)
		e.dbID[d.Databases[i].Alias] = d.Databases[i].AccurateDBID
	}
	e.fx = fixture.New(d, cfg.AdminWebBaseURL, nil)
	e.fx.SetPageSize(2) // memaksa beberapa halaman
	if e.s, err = New(pool, adm, e.fx, cfg); err != nil {
		t.Fatal(err)
	}
	workers := river.NewWorkers()
	if err := e.s.Workers(workers); err != nil {
		t.Fatal(err)
	}
	jc, err := jobs.NewInsertOnly(pool, workers)
	if err != nil {
		t.Fatal(err)
	}
	e.s.SetJobs(jc)
	for k, v := range map[string]string{"sync.last_update_overlap_minutes": "5", "sync.reconcile_window_days": "30",
		"sync.full_reconcile_window_days": "365", "sync.full_reconcile_interval_days": "30",
		"sync.min_interval_minutes": "15"} {
		if _, err := pool.Exec(ctx, `INSERT INTO system_settings (key, value) VALUES ($1, $2::jsonb)
			ON CONFLICT (key) DO NOTHING`, k, v); err != nil {
			t.Fatal(err)
		}
	}
	// RAL-1: hanya satu akun integrasi yang boleh terhubung. Akun sisa uji sebelumnya di database bersama diputus
	// agar setiap uji mulai dari keadaan "belum terhubung".
	if _, err := pool.Exec(ctx, `UPDATE accurate_accounts SET connection_status = 'DISCONNECTED'
		WHERE connection_status <> 'DISCONNECTED'`); err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", func(r chi.Router) { adm.Mount(r); e.s.Mount(r) })
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)
	return e
}

func testConfig() *config.Config {
	return &config.Config{
		Env: config.EnvTest, JWTSigningKey: bytes.Repeat([]byte{3}, 32), DataEncryptionKey: bytes.Repeat([]byte{5}, 32),
		AdminWebBaseURL: "http://admin.uji.local", TOTPIssuer: "Membership Uji", AccurateMode: "fixture",
		AdminAccessTTL: 10 * time.Minute, AdminRefreshTTL: 12 * time.Hour, AdminChallengeTTL: 5 * time.Minute,
		AdminInvitationTTL: 72 * time.Hour, AdminLoginMaxFailure: 5, AdminLockDuration: 15 * time.Minute,
		AuthRateLimitPerMin: 100000,
	}
}

func uniq(prefix string) string { return prefix + strings.ReplaceAll(uuid.NewString()[:8], "-", "") }

// seedAdmin membuat admin aktif dengan sesi dan token akses langsung (alur masuk diuji di paket admin).
func (e *env) seedAdmin(perms []string, all bool, dbIDs ...int64) (int64, string) {
	e.t.Helper()
	ctx := context.Background()
	pub, sess := uuid.New(), uuid.New()
	var id, roleID int64
	if err := e.pool.QueryRow(ctx, `INSERT INTO admin_users (public_id, email, name, password_hash, totp_enabled_at, all_databases)
		VALUES ($1, $2, 'Admin Uji', 'x', now(), $3) RETURNING id`, pub, uniq("admin")+"@uji.local", all).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `INSERT INTO roles (public_id, code, name) VALUES ($1, $2, 'Role Uji') RETURNING id`,
		uuid.New(), strings.ToUpper(uniq("UJI_"))).Scan(&roleID); err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO role_permissions (role_id, permission_code) SELECT $1, unnest($2::text[])`, roleID, perms); err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO admin_user_roles VALUES ($1, $2)`, id, roleID); err != nil {
		e.t.Fatal(err)
	}
	for _, d := range dbIDs {
		if _, err := e.pool.Exec(ctx, `INSERT INTO admin_data_scopes VALUES ($1, $2)`, id, d); err != nil {
			e.t.Fatal(err)
		}
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO admin_sessions (public_id, admin_user_id, refresh_token_hash, expires_at)
		VALUES ($1, $2, $3, now() + interval '1 hour')`, sess, id, []byte(uuid.NewString())); err != nil {
		e.t.Fatal(err)
	}
	m := hmac.New(sha256.New, e.cfg.JWTSigningKey)
	m.Write([]byte("admin-access"))
	now := time.Now()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sid": sess.String(), "iss": "egafood-membership", "sub": pub.String(), "aud": []string{"admin"},
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}).SignedString(m.Sum(nil))
	if err != nil {
		e.t.Fatal(err)
	}
	return id, tok
}

type resp struct {
	Status int
	Header http.Header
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

var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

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
	res, err := noRedirect.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(res.Body)
	out := resp{Status: res.StatusCode, Header: res.Header, Raw: buf.Bytes()}
	_ = json.Unmarshal(buf.Bytes(), &out.Body)
	return out
}

func (e *env) expect(r resp, status int, code string) {
	e.t.Helper()
	if r.Status != status || (code != "" && r.code() != code) {
		e.t.Fatalf("harap %d %s, dapat %d %s", status, code, r.Status, string(r.Raw))
	}
}

func (e *env) one(sql string, args ...any) int64 {
	e.t.Helper()
	var n int64
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// connect menjalankan alur connect → callback lewat HTTP dan discovery langsung.
func (e *env) connect(token string) (accountID int64) {
	e.t.Helper()
	r := e.do("POST", "/admin/integrations/accurate/connect", token, nil)
	e.expect(r, 200, "")
	u := r.data()["authorize_url"].(string)
	// authorize_url fixture menunjuk route BFF; uji memanggil endpoint backend yang diteruskan BFF.
	q := u[strings.Index(u, "?"):]
	cb := e.do("GET", "/admin/integrations/accurate/oauth/callback"+q, "", nil)
	if cb.Status != 302 || !strings.HasSuffix(cb.Header.Get("Location"), "akun=terhubung") {
		e.t.Fatalf("callback: %d %s", cb.Status, cb.Header.Get("Location"))
	}
	var id int64
	if err := e.pool.QueryRow(context.Background(), `SELECT id FROM accurate_accounts WHERE accurate_user_id = $1`,
		e.fx.UserID()).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.s.discover(context.Background(), id, nil); err != nil {
		e.t.Fatal(err)
	}
	return id
}

// db mengembalikan ID internal database berdasarkan alias data contoh.
func (e *env) db(alias string) (int64, uuid.UUID) {
	e.t.Helper()
	var id int64
	var pub uuid.UUID
	if err := e.pool.QueryRow(context.Background(), `SELECT id, public_id FROM accurate_databases WHERE accurate_db_id = $1`,
		e.dbID[alias]).Scan(&id, &pub); err != nil {
		e.t.Fatalf("database %s: %v", alias, err)
	}
	return id, pub
}

// activate menyalakan database langsung (alur approval diuji tersendiri).
func (e *env) activate(alias string) int64 {
	e.t.Helper()
	id, _ := e.db(alias)
	if _, err := e.pool.Exec(context.Background(), `UPDATE accurate_databases SET integration_status = 'ACTIVE',
		sync_interval_minutes = 15, backfill_from_date = '2026-11-01', activated_at = now() WHERE id = $1`, id); err != nil {
		e.t.Fatal(err)
	}
	return id
}
