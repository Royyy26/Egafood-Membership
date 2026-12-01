// Package config membaca konfigurasi teknis dari variabel lingkungan (dokumen 17 §7).
// Data bisnis tidak pernah ada di sini; data bisnis ada di database dan diubah lewat admin.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Env string

const (
	EnvDevelopment Env = "development"
	EnvTest        Env = "test"
	EnvStaging     Env = "staging"
	EnvProduction  Env = "production"
)

type Config struct {
	Env      Env
	HTTPAddr string
	LogLevel string

	DatabaseURL        string // role aplikasi (membership_app)
	MigrateDatabaseURL string // role pemilik skema; hanya untuk perintah migrate

	AccurateMode string // fixture | http (dokumen 17 §5.2)
	// AccurateFixtureFile: file data contoh untuk mode fixture (dokumen 21 §5, dokumen 22).
	AccurateFixtureFile string

	WorkerMaxWorkers int // job River yang dikerjakan bersamaan per proses worker

	JWTSigningKey     []byte // HS256, ≥ 32 byte
	DataEncryptionKey []byte // AES-256-GCM, tepat 32 byte (rahasia TOTP)

	AdminWebBaseURL      string // dipakai untuk tautan undangan
	TOTPIssuer           string // nama yang tampil di aplikasi authenticator
	AdminAccessTTL       time.Duration
	AdminRefreshTTL      time.Duration
	AdminChallengeTTL    time.Duration
	AdminInvitationTTL   time.Duration
	AdminLoginMaxFailure int
	AdminLockDuration    time.Duration
	AuthRateLimitPerMin  int  // per IP untuk endpoint masuk, 2FA, refresh, terima undangan
	AdminLocalDemoAuth   bool // password-only login/reset, hanya untuk demo development di loopback

	// Member (I-4a, dokumen 34). OTPSender: hanya "log" sampai OBD-20; ditolak di produksi (I4-2).
	OTPSender          string
	MemberAccessTTL    time.Duration
	MemberRefreshTTL   time.Duration
	MemberOTPTokenTTL  time.Duration
	MemberCandidateTTL time.Duration

	// Push notifikasi member (I-6a, I6-2): "log" (dicatat saja, ditolak di produksi) atau "fcm" (FCM HTTP v1).
	// Kredensial akun layanan Firebase dibaca dari berkas di luar repositori.
	PushSender         string
	FCMCredentialsFile string

	// Bukti foto (I4-4): folder privat di disk + URL bertanda tangan. Penyimpanan objek setelah OBD-40.
	BlobDir     string
	BlobBaseURL string // alamat dasar URL bertanda tangan (host API yang dilihat aplikasi/admin)
	BlobURLTTL  time.Duration

	// TrustProxy: percayai X-Forwarded-For dari BFF untuk IP klien di audit log. Aktifkan hanya bila API
	// tidak bisa dihubungi langsung dari internet (hanya lewat BFF / jaringan privat).
	TrustProxy bool
}

// Load membaca dan memvalidasi konfigurasi. Kesalahan dikumpulkan agar semua masalah terlihat sekaligus.
func Load() (*Config, error) {
	var errs []error
	c := &Config{
		Env:                 Env(get("APP_ENV", "development")),
		HTTPAddr:            get("HTTP_ADDR", ":8080"),
		LogLevel:            get("LOG_LEVEL", "info"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		MigrateDatabaseURL:  os.Getenv("MIGRATE_DATABASE_URL"),
		AccurateMode:        get("ACCURATE_MODE", "fixture"),
		AccurateFixtureFile: os.Getenv("ACCURATE_FIXTURE_FILE"),
		AdminWebBaseURL:     strings.TrimRight(os.Getenv("ADMIN_WEB_BASE_URL"), "/"),
		TOTPIssuer:          os.Getenv("TOTP_ISSUER"),
		OTPSender:           get("OTP_SENDER", "log"),
		PushSender:          get("PUSH_SENDER", "log"),
		FCMCredentialsFile:  os.Getenv("FCM_CREDENTIALS_FILE"),
		BlobDir:             os.Getenv("BLOB_DIR"),
		BlobBaseURL:         strings.TrimRight(os.Getenv("BLOB_BASE_URL"), "/"),
	}
	switch c.Env {
	case EnvDevelopment, EnvTest, EnvStaging, EnvProduction:
	default:
		errs = append(errs, fmt.Errorf("APP_ENV tidak dikenal: %q", c.Env))
	}
	switch c.AccurateMode {
	case "fixture":
		if c.AccurateFixtureFile == "" {
			errs = append(errs, errors.New("ACCURATE_FIXTURE_FILE wajib diisi di mode fixture"))
		}
	case "http":
		// Client http dan mapper respons Accurate baru ditulis di I-7 setelah POC (dokumen 17 §5.2).
		errs = append(errs, errors.New("ACCURATE_MODE=http belum tersedia sampai tahap I-7"))
	default:
		errs = append(errs, fmt.Errorf("ACCURATE_MODE harus fixture atau http, bukan %q", c.AccurateMode))
	}
	// Data contoh tidak boleh tercampur dengan data nyata (Phase 1 B §B10, dokumen 17 §5.2).
	if c.Env == EnvProduction && c.AccurateMode == "fixture" {
		errs = append(errs, errors.New("ACCURATE_MODE=fixture ditolak di produksi"))
	}
	switch get("ADMIN_LOCAL_DEMO_AUTH", "false") {
	case "true":
		c.AdminLocalDemoAuth = true
		if c.Env != EnvDevelopment {
			errs = append(errs, errors.New("ADMIN_LOCAL_DEMO_AUTH=true hanya diizinkan di development"))
		}
		if !isLoopbackAddr(c.HTTPAddr) {
			errs = append(errs, errors.New("ADMIN_LOCAL_DEMO_AUTH=true mewajibkan HTTP_ADDR loopback, mis. 127.0.0.1:18080"))
		}
	case "false":
	default:
		errs = append(errs, errors.New("ADMIN_LOCAL_DEMO_AUTH harus true atau false"))
	}
	// I4-2: kode OTP di log hanya untuk dev/staging. Pengirim nyata dipasang setelah OBD-20.
	switch c.OTPSender {
	case "log":
		if c.Env == EnvProduction {
			errs = append(errs, errors.New("OTP_SENDER=log ditolak di produksi (pengirim OTP nyata menunggu OBD-20)"))
		}
	default:
		errs = append(errs, fmt.Errorf("OTP_SENDER harus log, bukan %q", c.OTPSender))
	}
	// I6-2: push di log hanya untuk dev/staging (isi notifikasi tidak boleh masuk log produksi).
	switch c.PushSender {
	case "log":
		if c.Env == EnvProduction {
			errs = append(errs, errors.New("PUSH_SENDER=log ditolak di produksi"))
		}
	case "fcm":
		if c.FCMCredentialsFile == "" {
			errs = append(errs, errors.New("FCM_CREDENTIALS_FILE wajib diisi bila PUSH_SENDER=fcm"))
		}
	default:
		errs = append(errs, fmt.Errorf("PUSH_SENDER harus log atau fcm, bukan %q", c.PushSender))
	}
	// I4-4: penyimpanan disk hanya untuk dev/staging.
	if c.Env == EnvProduction && c.BlobDir != "" {
		errs = append(errs, errors.New("BLOB_DIR (penyimpanan bukti di disk) ditolak di produksi; penyimpanan objek menunggu OBD-40"))
	}
	if c.BlobDir != "" {
		if u, perr := url.Parse(c.BlobBaseURL); c.BlobBaseURL == "" || perr != nil || u.Scheme == "" || u.Host == "" {
			errs = append(errs, fmt.Errorf("BLOB_BASE_URL wajib berupa URL lengkap bila BLOB_DIR diisi, dapat %q", c.BlobBaseURL))
		}
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL wajib diisi"))
	}
	var err error
	if c.JWTSigningKey, err = key("JWT_SIGNING_KEY", 32, false); err != nil {
		errs = append(errs, err)
	}
	if c.DataEncryptionKey, err = key("DATA_ENCRYPTION_KEY", 32, true); err != nil {
		errs = append(errs, err)
	}
	if c.AdminWebBaseURL == "" {
		errs = append(errs, errors.New("ADMIN_WEB_BASE_URL wajib diisi (tautan undangan admin)"))
	} else if u, perr := url.Parse(c.AdminWebBaseURL); perr != nil || u.Scheme == "" || u.Host == "" {
		errs = append(errs, fmt.Errorf("ADMIN_WEB_BASE_URL tidak valid: %q", c.AdminWebBaseURL))
	} else if c.Env == EnvProduction && u.Scheme != "https" {
		errs = append(errs, errors.New("ADMIN_WEB_BASE_URL wajib https di produksi"))
	}
	if c.AdminLocalDemoAuth {
		u, err := url.Parse(c.AdminWebBaseURL)
		if err != nil || u == nil || !isLoopbackHost(u.Hostname()) {
			errs = append(errs, errors.New("ADMIN_LOCAL_DEMO_AUTH=true mewajibkan ADMIN_WEB_BASE_URL loopback"))
		}
	}
	if strings.TrimSpace(c.TOTPIssuer) == "" {
		errs = append(errs, errors.New("TOTP_ISSUER wajib diisi (nama yang tampil di aplikasi authenticator)"))
	}
	c.AdminAccessTTL = dur("ADMIN_ACCESS_TOKEN_TTL", 10*time.Minute, &errs)
	c.AdminRefreshTTL = dur("ADMIN_REFRESH_TOKEN_TTL", 12*time.Hour, &errs)
	c.AdminChallengeTTL = dur("ADMIN_CHALLENGE_TTL", 5*time.Minute, &errs)
	c.AdminInvitationTTL = dur("ADMIN_INVITATION_TTL", 72*time.Hour, &errs)
	c.AdminLockDuration = dur("ADMIN_LOCK_DURATION", 15*time.Minute, &errs)
	c.AdminLoginMaxFailure = num("ADMIN_LOGIN_MAX_FAILURES", 5, &errs)
	c.MemberAccessTTL = dur("MEMBER_ACCESS_TOKEN_TTL", 15*time.Minute, &errs)
	c.MemberRefreshTTL = dur("MEMBER_REFRESH_TOKEN_TTL", 30*24*time.Hour, &errs)
	c.MemberOTPTokenTTL = dur("MEMBER_OTP_TOKEN_TTL", 10*time.Minute, &errs)
	c.MemberCandidateTTL = dur("MEMBER_CANDIDATE_TTL", 15*time.Minute, &errs)
	c.BlobURLTTL = dur("BLOB_URL_TTL", 10*time.Minute, &errs)
	c.AuthRateLimitPerMin = num("AUTH_RATE_LIMIT_PER_MINUTE", 20, &errs)
	c.WorkerMaxWorkers = num("WORKER_MAX_WORKERS", 10, &errs)
	switch v := get("TRUST_PROXY", "false"); v {
	case "true":
		c.TrustProxy = true
	case "false":
	default:
		errs = append(errs, fmt.Errorf("TRUST_PROXY harus true atau false, dapat %q", v))
	}
	if c.AdminLocalDemoAuth && c.TrustProxy {
		errs = append(errs, errors.New("ADMIN_LOCAL_DEMO_AUTH=true tidak boleh digabung dengan TRUST_PROXY=true"))
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return c, nil
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	return isLoopbackHost(host)
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// LoadMigrate hanya butuh URL pemilik skema.
func LoadMigrate() (string, error) {
	u := os.Getenv("MIGRATE_DATABASE_URL")
	if u == "" {
		return "", errors.New("MIGRATE_DATABASE_URL wajib diisi untuk migrasi")
	}
	return u, nil
}

func get(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func key(name string, size int, exact bool) ([]byte, error) {
	v := os.Getenv(name)
	if v == "" {
		return nil, fmt.Errorf("%s wajib diisi (base64, %d byte)", name, size)
	}
	b, err := base64.StdEncoding.DecodeString(v)
	if err != nil {
		return nil, fmt.Errorf("%s bukan base64 yang valid", name)
	}
	if (exact && len(b) != size) || len(b) < size {
		return nil, fmt.Errorf("%s harus %d byte setelah decode, dapat %d", name, size, len(b))
	}
	return b, nil
}

func dur(name string, def time.Duration, errs *[]error) time.Duration {
	v := os.Getenv(name)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		*errs = append(*errs, fmt.Errorf("%s harus durasi positif (mis. 10m), dapat %q", name, v))
		return def
	}
	return d
}

func num(name string, def int, errs *[]error) int {
	v := os.Getenv(name)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		*errs = append(*errs, fmt.Errorf("%s harus bilangan bulat positif, dapat %q", name, v))
		return def
	}
	return n
}
