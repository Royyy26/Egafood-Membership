package members

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/phone"
)

// OtpSender mengirim kode OTP lewat penyedia (OBD-20). Kode tidak pernah dikembalikan ke API.
type OtpSender interface {
	Send(ctx context.Context, phoneE164, code, channel string) (provider string, err error)
}

// logSender (I4-2): kode ditulis ke log server. Hanya untuk dev/staging; config menolaknya di produksi.
type logSender struct{}

func (logSender) Send(ctx context.Context, p, code, channel string) (string, error) {
	slog.WarnContext(ctx, "OTP log-saja (bukan untuk produksi)", "phone", p, "code", code, "channel", channel)
	return "LOG_ONLY", nil
}

func NewSender(cfg *config.Config) (OtpSender, error) {
	if cfg.OTPSender == "log" && cfg.Env != config.EnvProduction {
		return logSender{}, nil
	}
	return nil, fmt.Errorf("pengirim OTP %q tidak tersedia di %s", cfg.OTPSender, cfg.Env)
}

// providerFailed: nilai otp_requests.provider untuk kode yang gagal dikirim penyedia (dokumen 52 OT-2).
const providerFailed = "FAILED"

var errOTPSendFailed = httpx.E(503, "OTP_SEND_FAILED", "kode verifikasi belum terkirim; coba lagi atau pilih saluran lain")

// maskPhone: nomor untuk log, hanya 4 digit terakhir yang terlihat.
func maskPhone(p string) string {
	if len(p) <= 4 {
		return "****"
	}
	return strings.Repeat("*", len(p)-4) + p[len(p)-4:]
}

// codeDigits: panjang kode OTP (Phase 1 §B3.2). Parameter keamanan, bukan data bisnis.
const codeDigits = 6

var e164 = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

// normPhone: nomor E.164; nomor Indonesia harus nomor seluler yang dikenali normalisasi customer (TD-24),
// agar pencocokan dengan HP di Accurate memakai bentuk yang sama.
func normPhone(p string) (string, bool) {
	p = strings.TrimSpace(p)
	if !e164.MatchString(p) {
		return "", false
	}
	if strings.HasPrefix(p, "+62") {
		n := phone.NormalizeID(p)
		return n, n != ""
	}
	return p, true
}

type otpSettings struct {
	TTL, MaxAttempts, Cooldown, Lock, PerHour int64
}

func loadOTPSettings(ctx context.Context, q db.Q) (*otpSettings, error) {
	o := &otpSettings{}
	for k, dst := range map[string]*int64{"otp.ttl_seconds": &o.TTL, "otp.max_attempts": &o.MaxAttempts,
		"otp.resend_cooldown_seconds": &o.Cooldown, "otp.lock_seconds": &o.Lock, "otp.max_sends_per_hour": &o.PerHour} {
		if err := admin.RequireSetting(ctx, q, k, dst); err != nil {
			return nil, err
		}
	}
	return o, nil
}

func secs(d time.Duration) int { return int(d.Seconds() + 0.999) }

func (s *Service) codeHash(public uuid.UUID, code string) []byte {
	m := hmac.New(sha256.New, s.codeKey)
	m.Write(public[:])
	m.Write([]byte(code))
	return m.Sum(nil)
}

func randomCode() (string, error) {
	max := big.NewInt(1)
	for range codeDigits {
		max.Mul(max, big.NewInt(10))
	}
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", codeDigits, n), nil
}

func clientIP(r *http.Request) *netip.Addr {
	a, err := netip.ParseAddr(httpx.ClientFrom(r.Context()).IP)
	if err != nil {
		return nil
	}
	return &a
}

// handleSendOTP: respons sama untuk nomor terdaftar maupun belum (RG-6). Batas: jeda kirim ulang, kirim per jam per
// nomor, dan kunci setelah salah kode (RG-8). SMS dihitung sebagai kirim ulang (I4-3). Kiriman yang gagal di penyedia
// tidak memicu jeda kirim ulang tetapi tetap dihitung dalam batas per jam (dokumen 52 O-5).
func (s *Service) handleSendOTP(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Phone   string  `json:"phone_e164"`
		Purpose string  `json:"purpose"`
		Channel *string `json:"channel"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	p, ok := normPhone(in.Phone)
	switch {
	case !ok:
		f.Add("phone_e164", "INVALID")
	case !strings.HasPrefix(p, "+62"):
		f.Add("phone_e164", "COUNTRY_NOT_SUPPORTED") // dokumen 52 O-4: OTP hanya ke nomor seluler Indonesia
	}
	switch in.Purpose {
	case "AUTH", "DELETE_ACCOUNT": // DELETE_ACCOUNT: hapus akun (dokumen 49 P-4, RN-3)
	case "CHANGE_PHONE":
		f.Add("purpose", "NOT_AVAILABLE") // ganti nomor belum dibangun (dokumen 33 §4)
	default:
		f.Add("purpose", "INVALID")
	}
	channel := "PRIMARY"
	if in.Channel != nil {
		channel = *in.Channel
	}
	if channel != "PRIMARY" && channel != "SMS" {
		f.Add("channel", "INVALID")
	}
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	now := s.now()
	pub := uuid.New()
	var expires, resend time.Time
	var code string
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		set, err := loadOTPSettings(ctx, tx)
		if err != nil {
			return err
		}
		// Kunci per nomor agar dua permintaan bersamaan tidak melewati batas.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('otp-phone'), hashtext($1))`, p); err != nil {
			return err
		}
		var lockedUntil *time.Time
		if err := tx.QueryRow(ctx, `SELECT max(locked_until) FROM otp_requests WHERE phone_e164 = $1 AND locked_until > $2`,
			p, now).Scan(&lockedUntil); err != nil {
			return err
		}
		if lockedUntil != nil {
			return httpx.RateLimited("OTP_LOCKED", secs(lockedUntil.Sub(now)))
		}
		var last *time.Time
		var hour int64
		if err := tx.QueryRow(ctx, `SELECT max(created_at) FILTER (WHERE provider <> $3), count(*) FILTER (WHERE created_at > $2)
			FROM otp_requests WHERE phone_e164 = $1`, p, now.Add(-time.Hour), providerFailed).Scan(&last, &hour); err != nil {
			return err
		}
		cool := time.Duration(set.Cooldown) * time.Second
		if last != nil && last.Add(cool).After(now) {
			return httpx.RateLimited("RATE_LIMITED", secs(last.Add(cool).Sub(now)))
		}
		if hour >= set.PerHour {
			var oldest time.Time
			if err := tx.QueryRow(ctx, `SELECT min(created_at) FROM (SELECT created_at FROM otp_requests
				WHERE phone_e164 = $1 AND created_at > $2 ORDER BY created_at DESC LIMIT $3) x`,
				p, now.Add(-time.Hour), set.PerHour).Scan(&oldest); err != nil {
				return err
			}
			return httpx.RateLimited("RATE_LIMITED", secs(oldest.Add(time.Hour).Sub(now)))
		}
		if code, err = randomCode(); err != nil {
			return err
		}
		if s.cfg.MemberDemoPhone != "" && p == s.cfg.MemberDemoPhone {
			code = s.cfg.MemberDemoOTP // nomor demo lokal (config menolaknya di luar development loopback)
		}
		expires, resend = now.Add(time.Duration(set.TTL)*time.Second), now.Add(cool)
		// Kode lama untuk nomor yang sama tidak berlaku lagi setelah kode baru dibuat.
		if _, err := tx.Exec(ctx, `UPDATE otp_requests SET expires_at = $2 WHERE phone_e164 = $1 AND consumed_at IS NULL
			AND expires_at > $2`, p, now); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO otp_requests (public_id, phone_e164, purpose, code_hash, max_attempts, provider,
			ip, created_at, expires_at, channel) VALUES ($1, $2, $3, $4, $5, 'PENDING', $6, $7, $8, $9)`,
			pub, p, in.Purpose, s.codeHash(pub, code), set.MaxAttempts, clientIP(r), now, expires, channel)
		return err
	})
	if err != nil {
		return err
	}
	provider, err := s.sender.Send(ctx, p, code, channel)
	if err != nil {
		// Kode yang tidak terkirim langsung tidak berlaku; penyebabnya hanya ke log (tanpa kode, nomor disamarkan).
		slog.ErrorContext(ctx, "OTP gagal dikirim", "otp_request_id", pub, "phone", maskPhone(p), "channel", channel, "err", err)
		if _, uerr := s.pool.Exec(ctx, `UPDATE otp_requests SET provider = $2, expires_at = least(expires_at, $3)
			WHERE public_id = $1`, pub, providerFailed, s.now()); uerr != nil {
			return uerr
		}
		return errOTPSendFailed
	}
	if _, err := s.pool.Exec(ctx, `UPDATE otp_requests SET provider = $2 WHERE public_id = $1`, pub, provider); err != nil {
		return err
	}
	httpx.Data(w, 202, map[string]any{"otp_request_id": pub, "expires_at": expires.UTC(), "resend_available_at": resend.UTC()}, nil)
	return nil
}

type otpClaims struct {
	Purpose string `json:"purpose"`
	Phone   string `json:"phone"`
	jwt.RegisteredClaims
}

func (s *Service) handleVerifyOTP(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		ID   string `json:"otp_request_id"`
		Code string `json:"code"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	id, err := uuid.Parse(in.ID)
	if err != nil {
		f.Add("otp_request_id", "INVALID")
	}
	if !regexp.MustCompile(`^[0-9]{4,8}$`).MatchString(in.Code) {
		f.Add("code", "INVALID")
	}
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	now := s.now()
	var out map[string]any
	var fail error
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		set, err := loadOTPSettings(ctx, tx)
		if err != nil {
			return err
		}
		var rowID int64
		var ph, purpose string
		var hash []byte
		var attempts, maxAtt int
		var expires time.Time
		var consumed, locked *time.Time
		err = tx.QueryRow(ctx, `SELECT id, phone_e164, purpose, code_hash, attempts, max_attempts, expires_at, consumed_at,
			locked_until FROM otp_requests WHERE public_id = $1 FOR UPDATE`, id).
			Scan(&rowID, &ph, &purpose, &hash, &attempts, &maxAtt, &expires, &consumed, &locked)
		if errors.Is(err, pgx.ErrNoRows) {
			fail = httpx.E(400, "OTP_INVALID", "kode tidak dikenal")
			return nil
		}
		if err != nil {
			return err
		}
		var anyLock *time.Time
		if err := tx.QueryRow(ctx, `SELECT max(locked_until) FROM otp_requests WHERE phone_e164 = $1 AND locked_until > $2`,
			ph, now).Scan(&anyLock); err != nil {
			return err
		}
		switch {
		case anyLock != nil:
			fail = httpx.RateLimited("OTP_LOCKED", secs(anyLock.Sub(now)))
			return nil
		case consumed != nil || !expires.After(now):
			fail = httpx.E(400, "OTP_EXPIRED", "kode sudah tidak berlaku")
			return nil
		case attempts >= maxAtt:
			fail = httpx.E(400, "OTP_EXPIRED", "batas percobaan kode ini habis")
			return nil
		}
		if !hmac.Equal(hash, s.codeHash(id, in.Code)) {
			attempts++
			if attempts >= maxAtt {
				until := now.Add(time.Duration(set.Lock) * time.Second)
				if _, err := tx.Exec(ctx, `UPDATE otp_requests SET attempts = $2, locked_until = $3 WHERE id = $1`,
					rowID, attempts, until); err != nil {
					return err
				}
				fail = httpx.RateLimited("OTP_LOCKED", secs(until.Sub(now)))
				return nil
			}
			if _, err := tx.Exec(ctx, `UPDATE otp_requests SET attempts = $2 WHERE id = $1`, rowID, attempts); err != nil {
				return err
			}
			fail = httpx.E(400, "OTP_INVALID", "kode salah").With("attempts_left", maxAtt-attempts)
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE otp_requests SET consumed_at = $2, attempts = $3 WHERE id = $1`,
			rowID, now, attempts+1); err != nil {
			return err
		}
		state := "NEW"
		var status string
		err = tx.QueryRow(ctx, `SELECT account_status FROM member_users WHERE phone_e164 = $1 AND anonymized_at IS NULL`, ph).Scan(&status)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			return err
		case blocked(status):
			state = "BLOCKED"
		default:
			state = "EXISTING"
		}
		exp := now.Add(s.cfg.MemberOTPTokenTTL)
		tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, otpClaims{Purpose: purpose, Phone: ph,
			RegisteredClaims: jwt.RegisteredClaims{Issuer: issuer, Subject: id.String(), Audience: jwt.ClaimStrings{"member-otp"},
				IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(exp)}}).SignedString(s.otpKey)
		if err != nil {
			return err
		}
		out = map[string]any{"otp_token": tok, "otp_token_expires_at": exp.UTC(), "account_state": state}
		return nil
	})
	if err != nil {
		return err
	}
	if fail != nil {
		return fail
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// UseOTPToken: useOTPToken untuk paket lain (hapus akun, dokumen 49 P-4).
func (s *Service) UseOTPToken(ctx context.Context, tx pgx.Tx, tok, purpose string) (string, error) {
	return s.useOTPToken(ctx, tx, tok, purpose)
}

// useOTPToken memeriksa otp_token dan menandainya terpakai dalam transaksi pemanggil (sekali pakai).
func (s *Service) useOTPToken(ctx context.Context, tx pgx.Tx, tok, purpose string) (string, error) {
	var c otpClaims
	_, err := jwt.ParseWithClaims(tok, &c, func(*jwt.Token) (any, error) { return s.otpKey, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithAudience("member-otp"), jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(), jwt.WithTimeFunc(s.now))
	invalid := httpx.E(400, "OTP_TOKEN_INVALID", "otp_token tidak sah")
	if err != nil || c.Purpose != purpose {
		return "", invalid
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return "", invalid
	}
	tag, err := tx.Exec(ctx, `UPDATE otp_requests SET token_used_at = $3 WHERE public_id = $1 AND phone_e164 = $2
		AND consumed_at IS NOT NULL AND token_used_at IS NULL`, id, c.Phone, s.now())
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() != 1 {
		return "", invalid
	}
	return c.Phone, nil
}
