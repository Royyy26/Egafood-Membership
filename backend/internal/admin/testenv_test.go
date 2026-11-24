package admin

import (
	"bytes"
	"context"
	"encoding/base32"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/catalog"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/crypto"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/totp"
)

// Uji integrasi butuh database yang sudah dimigrasi, dihubungi sebagai role aplikasi:
//   TEST_DATABASE_URL=postgres://membership_app@localhost:55432/egafood_t?sslmode=disable
// Tanpa variabel itu uji dilewati. Data uji memakai email/kode acak sehingga uji bisa diulang tanpa
// membersihkan tabel (audit log append-only memang tidak bisa dibersihkan role aplikasi).

type env struct {
	t   *testing.T
	svc *Service
	srv *httptest.Server
	mu  sync.Mutex
	clk time.Time
}

func newEnv(t *testing.T) *env {
	t.Helper()
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi; uji integrasi dilewati")
	}
	pool, err := pgxpool.New(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e, err := buildEnv(pool)
	if err != nil {
		t.Fatal(err)
	}
	e.t = t
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", e.svc.Mount)
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)
	return e
}

// newEnvForMain: versi tanpa server HTTP untuk TestMain.
func newEnvForMain(_ *testing.T) *env {
	pool, err := pgxpool.New(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		return nil
	}
	e, err := buildEnv(pool)
	if err != nil {
		return nil
	}
	return e
}

func buildEnv(pool *pgxpool.Pool) (*env, error) {
	ctx := context.Background()
	cat, err := catalog.Load()
	if err != nil {
		return nil, err
	}
	cfg := &config.Config{
		Env: config.EnvTest, JWTSigningKey: bytes.Repeat([]byte{3}, 32), DataEncryptionKey: bytes.Repeat([]byte{5}, 32),
		AdminWebBaseURL: "http://admin.uji.local", TOTPIssuer: "Membership Uji",
		AdminAccessTTL: 10 * time.Minute, AdminRefreshTTL: 12 * time.Hour, AdminChallengeTTL: 5 * time.Minute,
		AdminInvitationTTL: 72 * time.Hour, AdminLoginMaxFailure: 5, AdminLockDuration: 15 * time.Minute,
		AuthRateLimitPerMin: 100000,
	}
	svc, err := New(pool, cfg, cat)
	if err != nil {
		return nil, err
	}
	e := &env{svc: svc, clk: time.Now().UTC()}
	svc.now = e.now
	return e, svc.SyncPermissions(ctx)
}

func (e *env) now() time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.clk
}

// tick memajukan jam uji satu langkah TOTP agar kode berikutnya berbeda.
func (e *env) tick() {
	e.mu.Lock()
	e.clk = e.clk.Add(31 * time.Second)
	e.mu.Unlock()
}

func uniq(prefix string) string { return prefix + strings.ReplaceAll(uuid.NewString()[:8], "-", "") }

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

func (e *env) do(method, path, token string, body any) resp {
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

// account adalah admin uji yang sudah bisa masuk.
type account struct {
	ID       int64
	PublicID uuid.UUID
	Email    string
	Password string
	Secret   []byte
}

// seedAdmin membuat admin aktif dengan kata sandi dan 2FA aktif langsung di database, dengan satu role
// berisi izin yang diminta. dbIDs nil + all = true → semua database.
func (e *env) seedAdmin(perms []string, all bool, dbIDs ...int64) account {
	e.t.Helper()
	ctx := context.Background()
	a := account{PublicID: newID(), Email: uniq("admin") + "@uji.local", Password: "kata-sandi-uji-panjang"}
	hash, _ := crypto.HashPassword(a.Password)
	a.Secret, _ = totp.NewSecret()
	sealed, _ := e.svc.sealer.Seal(a.Secret, totpAAD(a.PublicID))
	q := e.svc.pool
	if err := q.QueryRow(ctx, `INSERT INTO admin_users (public_id, email, name, password_hash, totp_secret_enc, totp_enabled_at, all_databases)
		VALUES ($1, $2, 'Admin Uji', $3, $4, now(), $5) RETURNING id`, a.PublicID, a.Email, hash, sealed, all).Scan(&a.ID); err != nil {
		e.t.Fatal(err)
	}
	var roleID int64
	if err := q.QueryRow(ctx, `INSERT INTO roles (public_id, code, name) VALUES ($1, $2, 'Role Uji') RETURNING id`,
		newID(), strings.ToUpper(uniq("UJI_"))).Scan(&roleID); err != nil {
		e.t.Fatal(err)
	}
	if _, err := q.Exec(ctx, `INSERT INTO role_permissions (role_id, permission_code) SELECT $1, unnest($2::text[])`, roleID, perms); err != nil {
		e.t.Fatal(err)
	}
	if _, err := q.Exec(ctx, `INSERT INTO admin_user_roles VALUES ($1, $2)`, a.ID, roleID); err != nil {
		e.t.Fatal(err)
	}
	for _, d := range dbIDs {
		if _, err := q.Exec(ctx, `INSERT INTO admin_data_scopes VALUES ($1, $2)`, a.ID, d); err != nil {
			e.t.Fatal(err)
		}
	}
	return a
}

func (e *env) allPerms() []string { return e.svc.cat.Codes() }

// login menjalankan dua langkah masuk lewat HTTP dan mengembalikan pasangan token.
func (e *env) login(a account) (access, refresh string) {
	e.t.Helper()
	e.tick()
	r := e.do("POST", "/admin/auth/login", "", map[string]any{"email": a.Email, "password": a.Password})
	e.expect(r, 200, "")
	r = e.do("POST", "/admin/auth/2fa/verify", "", map[string]any{
		"challenge_token": r.data()["challenge_token"], "code": totp.Code(a.Secret, e.now().Unix()/30)})
	e.expect(r, 200, "")
	return r.data()["access_token"].(string), r.data()["refresh_token"].(string)
}

// seedDatabase membuat satu database Accurate uji (nama dari alias, seperti data asli).
func (e *env) seedDatabase() (int64, uuid.UUID) {
	e.t.Helper()
	ctx := context.Background()
	var acc int64
	// Akun pemegang database saja. DISCONNECTED agar tidak bentrok dengan aturan satu akun terhubung (RAL-1)
	// saat uji paket integration berjalan bersamaan di database yang sama.
	if err := e.svc.pool.QueryRow(ctx, `INSERT INTO accurate_accounts (public_id, auth_type, accurate_user_id, connection_status)
		VALUES ($1, 'OAUTH', $2, 'DISCONNECTED') RETURNING id`, newID(), uniq("u")).Scan(&acc); err != nil {
		e.t.Fatal(err)
	}
	pub := newID()
	var id int64
	if err := e.svc.pool.QueryRow(ctx, `INSERT INTO accurate_databases (public_id, accurate_account_id, accurate_db_id, alias)
		VALUES ($1, $2, (extract(epoch from clock_timestamp()) * 1000000)::bigint, $3) RETURNING id`,
		pub, acc, "Perusahaan "+uniq("")).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	return id, pub
}

func secretFromURI(t *testing.T, uri string) []byte {
	t.Helper()
	u, err := url.Parse(uri)
	if err != nil {
		t.Fatal(err)
	}
	s, err := totpEnc.DecodeString(u.Query().Get("secret"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func fragmentToken(t *testing.T, link string) string {
	t.Helper()
	_, tok, ok := strings.Cut(link, "#token=")
	if !ok {
		t.Fatalf("tautan undangan tanpa token: %s", link)
	}
	return tok
}

var totpEnc = base32.StdEncoding.WithPadding(base32.NoPadding)
