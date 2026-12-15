package members

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/httpx"
)

// Uji auth member (I-4a, dokumen 34). Butuh database yang sudah `migrate up`, dihubungi sebagai role aplikasi:
//   TEST_DATABASE_URL=postgres://membership_app@localhost:55432/egafood_go?sslmode=disable
// Nilai konfigurasi OTP uji ditulis di TestMain (database uji bersama paket mapping, nilai sama).

var testSettings = map[string]string{
	"otp.ttl_seconds": "300", "otp.max_attempts": "3", "otp.resend_cooldown_seconds": "60",
	"otp.lock_seconds": "900", "otp.max_sends_per_hour": "5", "membership.number_format": `"UJI-{ACAK:8}"`,
}

func TestMain(m *testing.M) {
	if url := os.Getenv("TEST_DATABASE_URL"); url != "" {
		pool, err := pgxpool.New(context.Background(), url)
		if err == nil {
			for k, v := range testSettings {
				if _, err = pool.Exec(context.Background(), `INSERT INTO system_settings (key, value) VALUES ($1, $2::jsonb)
					ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, k, v); err != nil {
					break
				}
			}
			pool.Close()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "penyiapan uji gagal:", err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func testConfig() *config.Config {
	return &config.Config{Env: config.EnvTest, JWTSigningKey: bytes.Repeat([]byte{3}, 32),
		DataEncryptionKey: bytes.Repeat([]byte{5}, 32), AuthRateLimitPerMin: 100000, OTPSender: "log",
		MemberAccessTTL: 15 * time.Minute, MemberRefreshTTL: 720 * time.Hour, MemberOTPTokenTTL: 10 * time.Minute, MemberLoginMaxFailure: 5, MemberLockDuration: 15 * time.Minute,
		MemberCandidateTTL: 15 * time.Minute}
}

// capture menyimpan kode terakhir per nomor (pengganti penyedia OTP).
type capture struct {
	mu    sync.Mutex
	codes map[string]string
	sends int
	fail  string // saluran yang dibuat gagal oleh penyedia tiruan (dokumen 52 OT-5)
}

func (c *capture) Send(_ context.Context, p, code, channel string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if channel == c.fail {
		return "", errors.New("penyedia tiruan menolak")
	}
	c.codes[p] = code
	c.sends++
	return "UJI", nil
}

type env struct {
	t    *testing.T
	ctx  context.Context
	pool *pgxpool.Pool
	s    *Service
	sent *capture
	srv  *httptest.Server
	now  time.Time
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
	s, err := New(pool, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, ctx: ctx, pool: pool, s: s, sent: &capture{codes: map[string]string{}}, now: time.Now().Truncate(time.Second)}
	s.SetSender(e.sent)
	s.SetClock(func() time.Time { return e.now })
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", s.Mount)
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)
	return e
}

func (e *env) advance(d time.Duration) { e.now = e.now.Add(d) }

func (e *env) must(err error) {
	e.t.Helper()
	if err != nil {
		e.t.Fatal(err)
	}
}

// phone: nomor seluler Indonesia acak (unik per uji).
func newPhone() string { return fmt.Sprintf("+62812%08d", rand.IntN(100_000_000)) }

type resp struct {
	Status int
	Body   map[string]any
	Raw    []byte
}

func (r resp) data() map[string]any { m, _ := r.Body["data"].(map[string]any); return m }
func (r resp) list() []any          { l, _ := r.Body["data"].([]any); return l }
func (r resp) errField(k string) any {
	e, _ := r.Body["error"].(map[string]any)
	if v, ok := e[k]; ok {
		return v
	}
	d, _ := e["details"].(map[string]any)
	if f, ok := d["fields"].(map[string]any); ok && f[k] != nil {
		return f[k]
	}
	return d[k]
}
func (r resp) code() string { s, _ := r.errField("code").(string); return s }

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

func (e *env) sendOTP(p string) string {
	e.t.Helper()
	r := e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": p, "purpose": "AUTH"})
	e.expect(r, 202, "")
	return r.data()["otp_request_id"].(string)
}

func (e *env) verify(id, code string) resp {
	e.t.Helper()
	return e.do("POST", "/auth/verify-otp", "", map[string]any{"otp_request_id": id, "code": code})
}

// otpToken: kirim OTP lalu verifikasi kode yang benar.
func (e *env) otpToken(p string) (string, string) {
	e.t.Helper()
	id := e.sendOTP(p)
	r := e.verify(id, e.sent.codes[p])
	e.expect(r, 200, "")
	return r.data()["otp_token"].(string), r.data()["account_state"].(string)
}

func device(id string) map[string]any {
	return map[string]any{"device_id": id, "platform": "ANDROID", "app_version": "1.0.0"}
}

func (e *env) register(p, dev string) resp {
	e.t.Helper()
	tok, state := e.otpToken(p)
	if state != "NEW" {
		e.t.Fatalf("harap NEW, dapat %s", state)
	}
	r := e.do("POST", "/auth/register", "", map[string]any{"otp_token": tok, "device": device(dev), "name": "Toko Uji",
		"company_name": "Toko Uji Jaya", "address": "Jl. Uji 1", "password": memberPassword,
		"consents": map[string]any{"tnc_version": "v1", "privacy_version": "v1", "marketing_opt_in": false}})
	e.expect(r, 201, "")
	return r
}

// memberPassword: kata sandi member uji (V-2).
const memberPassword = "kata sandi uji 1"

// login: nomor HP + kata sandi, tanpa OTP (V-2).
func (e *env) login(p, dev string) resp {
	e.t.Helper()
	e.advance(61 * time.Second)
	r := e.do("POST", "/auth/login", "", map[string]any{"phone_e164": p, "password": memberPassword, "device": device(dev)})
	e.expect(r, 200, "")
	return r
}

// V-2 (dokumen 48 §12): masuk HP + kata sandi tanpa OTP, kunci sementara, lupa kata sandi lewat OTP.
func TestPasswordLoginLockoutReset(t *testing.T) {
	e := newEnv(t)
	p := newPhone()
	dev := "perangkat-pw-" + uuid.NewString()[:8]
	old := e.register(p, dev).data()["access_token"].(string)
	in := func(phone, pw string) resp {
		return e.do("POST", "/auth/login", "", map[string]any{"phone_e164": phone, "password": pw, "device": device(dev)})
	}

	// Nomor tidak terdaftar dan kata sandi salah: pesan sama (tidak membocorkan nomor terdaftar).
	unknown, wrong := in(newPhone(), "apa saja 123"), in(p, "kata sandi salah")
	e.expect(unknown, 401, "AUTH_INVALID")
	e.expect(wrong, 401, "AUTH_INVALID")
	if unknown.Body["error"].(map[string]any)["message"] != wrong.Body["error"].(map[string]any)["message"] {
		t.Error("pesan nomor tidak dikenal dan kata sandi salah harus sama")
	}
	// Kata sandi saat daftar minimal 8 karakter.
	e.expect(e.do("POST", "/auth/reset-password", "", map[string]any{"otp_token": "x", "password": "pendek",
		"device": device(dev)}), 422, "VALIDATION_FAILED")

	// 5 kali gagal → terkunci; kata sandi benar pun ditolak sampai waktu kunci habis.
	for i := 0; i < 4; i++ {
		in(p, "kata sandi salah")
	}
	e.expect(in(p, memberPassword), 429, "RATE_LIMITED")
	e.advance(16 * time.Minute)
	r := in(p, memberPassword)
	e.expect(r, 200, "")
	if r.data()["member"] == nil || r.data()["refresh_token"] == nil {
		t.Fatalf("masuk harus mengembalikan sesi dan profil: %s", r.Raw)
	}

	// Lupa kata sandi: OTP → kata sandi baru; semua sesi lama dicabut, perangkat ini langsung masuk.
	e.advance(61 * time.Second)
	tok, _ := e.otpToken(p)
	r = e.do("POST", "/auth/reset-password", "", map[string]any{"otp_token": tok, "password": "kata sandi baru 2026",
		"device": device(dev)})
	e.expect(r, 200, "")
	e.expect(e.do("GET", "/membership/profile", old, nil), 401, "AUTH_INVALID")
	e.expect(e.do("GET", "/membership/profile", r.data()["access_token"].(string), nil), 200, "")
	e.expect(e.do("POST", "/auth/reset-password", "", map[string]any{"otp_token": tok, "password": "kata sandi lain 2026",
		"device": device(dev)}), 400, "OTP_TOKEN_INVALID")
	e.expect(in(p, memberPassword), 401, "AUTH_INVALID")
	e.expect(in(p, "kata sandi baru 2026"), 200, "")

	// Member lama tanpa kata sandi: masuk ditolak dengan pesan umum, lalu membuat kata sandi lewat lupa kata sandi.
	q := newPhone()
	e.register(q, "perangkat-lama-"+uuid.NewString()[:8])
	_, err := e.pool.Exec(e.ctx, `UPDATE member_users SET password_hash = NULL, password_set_at = NULL WHERE phone_e164 = $1`, q)
	e.must(err)
	e.expect(e.do("POST", "/auth/login", "", map[string]any{"phone_e164": q, "password": memberPassword, "device": device(dev)}),
		401, "AUTH_INVALID")
	e.advance(61 * time.Second)
	tok, _ = e.otpToken(q)
	e.expect(e.do("POST", "/auth/reset-password", "", map[string]any{"otp_token": tok, "password": "kata sandi baru 2026",
		"device": device(dev)}), 200, "")

	// Audit lupa kata sandi tercatat.
	var n int
	e.must(e.pool.QueryRow(e.ctx, `SELECT count(*) FROM audit_logs WHERE action = 'member.password_reset'
		AND entity_id IN (SELECT public_id::text FROM member_users WHERE phone_e164 IN ($1, $2))`, p, q).Scan(&n))
	if n != 2 {
		t.Errorf("audit member.password_reset harap 2, dapat %d", n)
	}
}

func TestRegisterLoginProfile(t *testing.T) {
	e := newEnv(t)
	p := newPhone()
	r := e.register(p, "perangkat-a-"+uuid.NewString()[:8])
	m := r.data()["member"].(map[string]any)
	if !regexp.MustCompile(`^UJI-[` + unambiguous + `]{8}$`).MatchString(m["membership_number"].(string)) {
		t.Fatalf("nomor membership tidak mengikuti format: %v", m["membership_number"])
	}
	if m["account_status"] != "REGISTERED" || strings.Contains(fmt.Sprint(m["phone_masked"]), p[6:10]) {
		t.Fatalf("profil tidak sesuai: %v", m)
	}
	// V3-1: member tidak memilih kategori; kategori awal CUSTOMER dengan sumber DEFAULT sampai ditetapkan admin.
	var cat, src string
	e.must(e.pool.QueryRow(e.ctx, `SELECT ms.category, ms.category_source FROM memberships ms
		JOIN member_users u ON u.id = ms.member_user_id WHERE u.phone_e164 = $1`, p).Scan(&cat, &src))
	if cat != "CUSTOMER" || src != "DEFAULT" || m["category"] != "CUSTOMER" {
		t.Fatalf("kategori awal %s/%s", cat, src)
	}
	access := r.data()["access_token"].(string)
	e.expect(e.do("GET", "/membership/profile", access, nil), 200, "")

	// Daftar ulang nomor yang sama ditolak; verifikasi menyebut akun sudah ada.
	e.advance(61 * time.Second)
	tok, state := e.otpToken(p)
	if state != "EXISTING" {
		t.Fatalf("harap EXISTING, dapat %s", state)
	}
	e.expect(e.do("POST", "/auth/register", "", map[string]any{"otp_token": tok, "device": device("perangkat-x-1234"),
		"name": "Lain", "password": memberPassword, "consents": map[string]any{"tnc_version": "v1", "privacy_version": "v1"}}),
		409, "PHONE_ALREADY_REGISTERED")
	// Daftar gagal → transaksi batal, token belum terpakai: lupa kata sandi dengan token itu berhasil, lalu token habis.
	reset := map[string]any{"otp_token": tok, "password": memberPassword, "device": device("perangkat-b-1234")}
	e.expect(e.do("POST", "/auth/reset-password", "", reset), 200, "")
	e.expect(e.do("POST", "/auth/reset-password", "", reset), 400, "OTP_TOKEN_INVALID")

	// Kategori tidak lagi dikirim member: field lama ditolak.
	p2 := newPhone()
	tok2, _ := e.otpToken(p2)
	r = e.do("POST", "/auth/register", "", map[string]any{"otp_token": tok2, "device": device("perangkat-c-1234"), "name": "Toko",
		"category": "AGENT", "password": memberPassword, "consents": map[string]any{"tnc_version": "v1", "privacy_version": "v1"}})
	if r.Status == 201 {
		t.Fatalf("field category harap ditolak: %s", r.Raw)
	}
	// Lupa kata sandi untuk nomor yang belum terdaftar.
	e.expect(e.do("POST", "/auth/reset-password", "", map[string]any{"otp_token": tok2, "password": memberPassword,
		"device": device("perangkat-c-1234")}), 400, "OTP_TOKEN_INVALID")
}

// Respons kirim OTP sama untuk nomor terdaftar dan belum (RG-6).
func TestSendOTPNoEnumeration(t *testing.T) {
	e := newEnv(t)
	known := newPhone()
	e.register(known, "perangkat-enum-1")
	e.advance(61 * time.Second)
	a := e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": known, "purpose": "AUTH"})
	b := e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": newPhone(), "purpose": "AUTH"})
	e.expect(a, 202, "")
	e.expect(b, 202, "")
	keys := func(m map[string]any) string {
		out := []string{}
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return strings.Join(out, ",")
	}
	if keys(a.data()) != keys(b.data()) {
		t.Fatalf("bentuk respons berbeda: %s / %s", a.Raw, b.Raw)
	}
	if strings.Contains(string(a.Raw), e.sent.codes[known]) {
		t.Fatal("kode OTP bocor di respons")
	}
	e.expect(e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": newPhone(), "purpose": "CHANGE_PHONE"}),
		422, "VALIDATION_FAILED")
	e.expect(e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": "+6221555", "purpose": "AUTH"}),
		422, "VALIDATION_FAILED")
}

func TestOTPCooldownHourlyAndOldCode(t *testing.T) {
	e := newEnv(t)
	p := newPhone()
	first := e.sendOTP(p)
	firstCode := e.sent.codes[p]
	r := e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": p, "purpose": "AUTH", "channel": "SMS"})
	e.expect(r, 429, "RATE_LIMITED") // SMS juga kena jeda kirim ulang (I4-3)
	// Kode lama tidak berlaku setelah kode baru dikirim, walau masa berlakunya belum habis.
	e.advance(61 * time.Second)
	e.sendOTP(p)
	e.expect(e.verify(first, firstCode), 400, "OTP_EXPIRED")
	for range 3 {
		e.advance(61 * time.Second)
		e.sendOTP(p)
	}
	e.advance(61 * time.Second)
	e.expect(e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": p, "purpose": "AUTH"}), 429, "RATE_LIMITED")
	e.advance(time.Hour)
	e.sendOTP(p)
}

// Dokumen 52: OTP hanya ke +62 (O-4); gagal kirim memberi 503 OTP_SEND_FAILED, kodenya tidak berlaku, tidak memicu
// jeda kirim ulang (SMS bisa langsung dicoba), tetapi tetap dihitung dalam batas per jam (O-5).
func TestOTPSendFailedAndCountry(t *testing.T) {
	e := newEnv(t)
	r := e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": "+6591234567", "purpose": "AUTH"})
	e.expect(r, 422, "VALIDATION_FAILED")
	if r.errField("phone_e164") != "COUNTRY_NOT_SUPPORTED" {
		t.Fatalf("harap COUNTRY_NOT_SUPPORTED: %s", r.Raw)
	}
	p := newPhone()
	e.sent.fail = "PRIMARY"
	e.expect(e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": p, "purpose": "AUTH"}), 503, "OTP_SEND_FAILED")
	var provider string
	var live bool
	e.must(e.pool.QueryRow(e.ctx, `SELECT provider, expires_at > $2 FROM otp_requests WHERE phone_e164 = $1
		ORDER BY created_at DESC LIMIT 1`, p, e.now).Scan(&provider, &live))
	if provider != "FAILED" || live {
		t.Fatalf("kode gagal kirim harap FAILED dan tidak berlaku: %s %v", provider, live)
	}
	id := e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": p, "purpose": "AUTH", "channel": "SMS"})
	e.expect(id, 202, "") // tanpa jeda setelah gagal
	e.expect(e.verify(id.data()["otp_request_id"].(string), e.sent.codes[p]), 200, "")
	e.sent.fail = ""
	for range 2 {
		e.advance(61 * time.Second)
		e.sendOTP(p)
	}
	e.advance(61 * time.Second)
	// Batas per jam (5) sudah terpakai: 1 gagal + 1 SMS + 2 kirim + 1 di bawah ini = 5.
	e.sendOTP(p)
	e.advance(61 * time.Second)
	e.expect(e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": p, "purpose": "AUTH"}), 429, "RATE_LIMITED")
}

func TestOTPLock(t *testing.T) {
	e := newEnv(t)
	p := newPhone()
	id := e.sendOTP(p)
	good := e.sent.codes[p]
	bad := "000000"
	if bad == good {
		bad = "111111"
	}
	r := e.verify(id, bad)
	e.expect(r, 400, "OTP_INVALID")
	if fmt.Sprint(r.errField("attempts_left")) != "2" {
		t.Fatalf("attempts_left harap 2: %s", r.Raw)
	}
	e.expect(e.verify(id, bad), 400, "OTP_INVALID")
	e.expect(e.verify(id, bad), 429, "OTP_LOCKED")
	e.expect(e.verify(id, good), 429, "OTP_LOCKED")
	e.advance(2 * time.Minute)
	e.expect(e.do("POST", "/auth/send-otp", "", map[string]any{"phone_e164": p, "purpose": "AUTH"}), 429, "OTP_LOCKED")
	e.advance(15 * time.Minute)
	id = e.sendOTP(p)
	e.expect(e.verify(id, e.sent.codes[p]), 200, "")
	e.expect(e.verify(id, e.sent.codes[p]), 400, "OTP_EXPIRED") // sekali pakai
	e.expect(e.verify(uuid.NewString(), "123456"), 400, "OTP_INVALID")
}

func TestRefreshRotationAndReuse(t *testing.T) {
	e := newEnv(t)
	p := newPhone()
	dev := "perangkat-r-" + uuid.NewString()[:8]
	r := e.register(p, dev)
	old := r.data()["refresh_token"].(string)
	r2 := e.do("POST", "/auth/refresh", "", map[string]any{"refresh_token": old, "device_id": dev})
	e.expect(r2, 200, "")
	fresh := r2.data()["refresh_token"].(string)
	access := r2.data()["access_token"].(string)
	e.expect(e.do("GET", "/membership/profile", access, nil), 200, "")
	// Token lama dipakai ulang → rantai perangkat dicabut, token baru ikut mati.
	e.expect(e.do("POST", "/auth/refresh", "", map[string]any{"refresh_token": old, "device_id": dev}), 401, "AUTH_INVALID")
	e.expect(e.do("POST", "/auth/refresh", "", map[string]any{"refresh_token": fresh, "device_id": dev}), 401, "AUTH_INVALID")
	e.expect(e.do("GET", "/membership/profile", access, nil), 401, "AUTH_INVALID")
	var n int
	e.must(e.pool.QueryRow(e.ctx, `SELECT count(*) FROM audit_logs a JOIN member_users u ON a.entity_id = u.public_id::text
		WHERE u.phone_e164 = $1 AND a.action = 'member_session.reuse_detected'`, p).Scan(&n))
	if n != 1 {
		t.Fatalf("audit reuse_detected harap 1, dapat %d", n)
	}
	// Perangkat lain memakai refresh token → dicabut.
	r = e.login(p, dev)
	tok := r.data()["refresh_token"].(string)
	e.expect(e.do("POST", "/auth/refresh", "", map[string]any{"refresh_token": tok, "device_id": "perangkat-lain-99"}), 401, "AUTH_INVALID")
	e.expect(e.do("POST", "/auth/refresh", "", map[string]any{"refresh_token": tok, "device_id": dev}), 401, "AUTH_INVALID")
	// Refresh token kedaluwarsa.
	r = e.login(p, dev)
	e.advance(721 * time.Hour)
	e.expect(e.do("POST", "/auth/refresh", "", map[string]any{"refresh_token": r.data()["refresh_token"], "device_id": dev}),
		401, "AUTH_INVALID")
}

func TestDevicesLogoutAndBlocked(t *testing.T) {
	e := newEnv(t)
	p := newPhone()
	a, b := "perangkat-da-"+uuid.NewString()[:8], "perangkat-db-"+uuid.NewString()[:8]
	ra := e.register(p, a)
	rb := e.login(p, b)
	ta, tb := ra.data()["access_token"].(string), rb.data()["access_token"].(string)
	l := e.do("GET", "/auth/devices", ta, nil)
	e.expect(l, 200, "")
	if len(l.list()) != 2 {
		t.Fatalf("harap 2 perangkat: %s", l.Raw)
	}
	cur := 0
	for _, d := range l.list() {
		if d.(map[string]any)["is_current"] == true {
			cur++
			if d.(map[string]any)["device_id"] != a {
				t.Fatalf("perangkat aktif salah: %s", l.Raw)
			}
		}
	}
	if cur != 1 {
		t.Fatalf("harap tepat satu is_current: %s", l.Raw)
	}
	e.expect(e.do("DELETE", "/auth/devices/"+a, ta, nil), 409, "STATE_CONFLICT")
	e.expect(e.do("DELETE", "/auth/devices/"+b, ta, nil), 204, "")
	e.expect(e.do("GET", "/membership/profile", tb, nil), 401, "AUTH_INVALID")
	e.expect(e.do("DELETE", "/auth/devices/"+b, ta, nil), 404, "NOT_FOUND")
	e.expect(e.do("POST", "/devices/push-token", ta, map[string]any{"fcm_token": "token-fcm-uji"}), 204, "")
	// Member lain tidak bisa mencabut perangkat member ini.
	other := e.register(newPhone(), "perangkat-lain-"+uuid.NewString()[:8])
	e.expect(e.do("DELETE", "/auth/devices/"+a, other.data()["access_token"].(string), nil), 404, "NOT_FOUND")

	// Akun diblokir: akses 403, verifikasi menyebut BLOCKED, masuk 403.
	_, err := e.pool.Exec(e.ctx, `UPDATE member_users SET account_status = 'SUSPENDED' WHERE phone_e164 = $1`, p)
	e.must(err)
	e.expect(e.do("GET", "/membership/profile", ta, nil), 403, "ACCOUNT_BLOCKED")
	e.advance(61 * time.Second)
	tok, state := e.otpToken(p)
	if state != "BLOCKED" {
		t.Fatalf("harap BLOCKED, dapat %s", state)
	}
	_ = tok
	e.expect(e.do("POST", "/auth/login", "", map[string]any{"phone_e164": p, "password": memberPassword, "device": device(a)}),
		403, "ACCOUNT_BLOCKED")
	_, err = e.pool.Exec(e.ctx, `UPDATE member_users SET account_status = 'REGISTERED' WHERE phone_e164 = $1`, p)
	e.must(err)
	e.expect(e.do("POST", "/auth/logout", ta, nil), 204, "")
	e.expect(e.do("GET", "/membership/profile", ta, nil), 401, "AUTH_INVALID")
	e.expect(e.do("GET", "/membership/profile", "", nil), 401, "")
}

func TestNumberFormat(t *testing.T) {
	for f, ok := range map[string]bool{"EGF-{ACAK:8}": true, "{URUT:6}": true, "A{ACAK:3}": false, "{ACAK:8}{URUT:4}": false,
		"X-{ACAK:17}": false, "TANPA": false, "{ACAK:8}}": false, "M-{acak:8}": false} {
		if ValidNumberFormat(f) != ok {
			t.Errorf("ValidNumberFormat(%q) harap %v", f, ok)
		}
	}
}

// Nomor demo lokal memakai kode tetap; nomor lain tetap acak.
func TestDemoOTP(t *testing.T) {
	e := newEnv(t)
	demo, other := newPhone(), newPhone()
	e.s.cfg.MemberDemoPhone, e.s.cfg.MemberDemoOTP = demo, "246810"
	if e.sendOTP(demo); e.sent.codes[demo] != "246810" {
		t.Fatalf("kode demo: %s", e.sent.codes[demo])
	}
	tok, _ := e.otpToken(other)
	if tok == "" || e.sent.codes[other] == "246810" {
		t.Fatal("nomor lain ikut memakai kode demo")
	}
}
