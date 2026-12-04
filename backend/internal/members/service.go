// Package members: akun member aplikasi — OTP (log-saja sampai OBD-20), daftar, masuk, sesi berotasi per perangkat,
// perangkat, dan profil (tahap I-4a, dokumen 33 §2.1 dan 34). Mapping customer ada di paket mapping.
package members

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/opaque"
)

const issuer = "egafood-membership"

type Service struct {
	pool      *pgxpool.Pool
	cfg       *config.Config
	sender    OtpSender
	sessIDs   *opaque.Codec
	accessKey []byte
	otpKey    []byte
	codeKey   []byte
	now       func() time.Time
}

func New(pool *pgxpool.Pool, cfg *config.Config) (*Service, error) {
	sender, err := NewSender(cfg)
	if err != nil {
		return nil, err
	}
	sc, err := opaque.New(cfg.DataEncryptionKey, "member_session")
	if err != nil {
		return nil, err
	}
	return &Service{pool: pool, cfg: cfg, sender: sender, sessIDs: sc,
		accessKey: derive(cfg.JWTSigningKey, "member-access"),
		otpKey:    derive(cfg.JWTSigningKey, "member-otp-token"),
		codeKey:   derive(cfg.JWTSigningKey, "member-otp-code"),
		now:       time.Now}, nil
}

// SetClock dipakai uji.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// SetSender dipakai uji untuk menangkap kode OTP.
func (s *Service) SetSender(o OtpSender) { s.sender = o }

func derive(master []byte, label string) []byte {
	m := hmac.New(sha256.New, master)
	m.Write([]byte(label))
	return m.Sum(nil)
}

// Mount memasang endpoint member di bawah /api/v1 (dokumen 19 §3.1).
func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	limiter := httpx.NewRateLimiter(s.cfg.AuthRateLimitPerMin)
	r.Group(func(r chi.Router) {
		r.Use(limiter.Middleware)
		r.Post("/auth/send-otp", w(s.handleSendOTP))
		r.Post("/auth/verify-otp", w(s.handleVerifyOTP))
		r.Post("/auth/register", w(s.handleRegister))
		r.Post("/auth/login", w(s.handleLogin))
		r.Post("/auth/reset-password", w(s.handleResetPassword))
		r.Post("/auth/refresh", w(s.handleRefresh))
	})
	r.Group(func(r chi.Router) {
		r.Use(s.Authenticate)
		r.Post("/auth/logout", w(s.handleLogout))
		r.Get("/auth/devices", w(s.handleListDevices))
		r.Delete("/auth/devices/{device_id}", w(s.handleRevokeDevice))
		r.Post("/devices/push-token", w(s.handlePushToken))
		r.Get("/membership/profile", w(s.handleProfile))
	})
}

// Member: member yang sedang masuk, dimuat ulang dari database di setiap permintaan (pencabutan sesi dan
// pemblokiran berlaku seketika).
type Member struct {
	UserID       int64
	PublicID     uuid.UUID
	MembershipID int64
	Phone        string
	Status       string
	Category     string
	SessionID    int64
	DeviceRowID  int64
	DeviceID     string
}

type memberKey struct{}

func MemberFrom(ctx context.Context) *Member {
	m, _ := ctx.Value(memberKey{}).(*Member)
	return m
}

// WithMember dipakai uji.
func WithMember(ctx context.Context, m *Member) context.Context {
	return context.WithValue(ctx, memberKey{}, m)
}

type accessClaims struct {
	SID string `json:"sid"`
	jwt.RegisteredClaims
}

func (s *Service) signAccess(member uuid.UUID, session int64, now time.Time) (string, time.Time, error) {
	exp := now.Add(s.cfg.MemberAccessTTL)
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims{SID: s.sessIDs.Encode(session),
		RegisteredClaims: jwt.RegisteredClaims{Issuer: issuer, Subject: member.String(), Audience: jwt.ClaimStrings{"member"},
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(exp)}})
	str, err := t.SignedString(s.accessKey)
	return str, exp, err
}

var errBadToken = errors.New("token tidak sah")

func (s *Service) parseAccess(tok string) (uuid.UUID, int64, error) {
	var c accessClaims
	_, err := jwt.ParseWithClaims(tok, &c, func(*jwt.Token) (any, error) { return s.accessKey, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithAudience("member"), jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(), jwt.WithTimeFunc(s.now))
	if err != nil {
		return uuid.Nil, 0, errBadToken
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return uuid.Nil, 0, errBadToken
	}
	sid, err := s.sessIDs.Decode(c.SID)
	if err != nil {
		return uuid.Nil, 0, errBadToken
	}
	return id, sid, nil
}

// Authenticate memeriksa token akses member (audience member, TD-16).
func (s *Service) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			httpx.Fail(w, r, httpx.ErrAuthRequired())
			return
		}
		pub, sid, err := s.parseAccess(strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			httpx.Fail(w, r, httpx.ErrAuthInvalid("token tidak sah"))
			return
		}
		m := &Member{}
		err = s.pool.QueryRow(r.Context(), `SELECT u.id, u.public_id, ms.id, u.phone_e164, u.account_status, ms.category,
			  se.id, d.id, d.device_id
			FROM member_sessions se
			JOIN member_users u ON u.id = se.member_user_id
			JOIN memberships ms ON ms.member_user_id = u.id
			JOIN member_devices d ON d.id = se.member_device_id
			WHERE se.id = $1 AND u.public_id = $2 AND se.revoked_at IS NULL AND se.expires_at > $3
			  AND d.revoked_at IS NULL AND u.anonymized_at IS NULL`, sid, pub, s.now()).
			Scan(&m.UserID, &m.PublicID, &m.MembershipID, &m.Phone, &m.Status, &m.Category, &m.SessionID, &m.DeviceRowID, &m.DeviceID)
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.Fail(w, r, httpx.ErrAuthInvalid("sesi berakhir"))
			return
		}
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		if blocked(m.Status) {
			httpx.Fail(w, r, errBlocked())
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), memberKey{}, m)))
	})
}

// blocked: akun yang tidak boleh dipakai (RG-6: alasan tidak ditampilkan).
func blocked(status string) bool { return status == "SUSPENDED" || status == "INACTIVE" }

func errBlocked() *httpx.Error { return httpx.E(403, "ACCOUNT_BLOCKED", "akun tidak dapat digunakan") }
