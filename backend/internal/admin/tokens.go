package admin

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const issuer = "egafood-membership"

// accessClaims: token akses admin (audience "admin", TD-16). sid = public_id sesi, dicek setiap permintaan
// sehingga keluar atau penangguhan berlaku seketika.
type accessClaims struct {
	SID string `json:"sid"`
	jwt.RegisteredClaims
}

// challengeClaims: token langkah 2FA, berlaku singkat, hanya bisa dipakai di /admin/auth/2fa/verify.
type challengeClaims struct {
	Step string `json:"step"`
	jwt.RegisteredClaims
}

func (s *Service) signAccess(admin, session uuid.UUID, now time.Time) (string, time.Time, error) {
	exp := now.Add(s.cfg.AdminAccessTTL)
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims{
		SID: session.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: issuer, Subject: admin.String(), Audience: jwt.ClaimStrings{"admin"},
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(exp),
		},
	})
	str, err := t.SignedString(s.accessKey)
	return str, exp, err
}

func (s *Service) signChallenge(admin uuid.UUID, step string, now time.Time) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, challengeClaims{
		Step: step,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: issuer, Subject: admin.String(), Audience: jwt.ClaimStrings{"admin-2fa"},
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.AdminChallengeTTL)),
			ID: uuid.NewString(),
		},
	})
	return t.SignedString(s.chalKey)
}

var errBadToken = errors.New("token tidak sah")

func (s *Service) parseAccess(tok string) (admin, session uuid.UUID, err error) {
	var c accessClaims
	_, err = jwt.ParseWithClaims(tok, &c, func(*jwt.Token) (any, error) { return s.accessKey, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithAudience("admin"), jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(), jwt.WithTimeFunc(s.now))
	if err != nil {
		return uuid.Nil, uuid.Nil, errBadToken
	}
	if admin, err = uuid.Parse(c.Subject); err != nil {
		return uuid.Nil, uuid.Nil, errBadToken
	}
	if session, err = uuid.Parse(c.SID); err != nil {
		return uuid.Nil, uuid.Nil, errBadToken
	}
	return admin, session, nil
}

func (s *Service) parseChallenge(tok string) (uuid.UUID, string, error) {
	var c challengeClaims
	_, err := jwt.ParseWithClaims(tok, &c, func(*jwt.Token) (any, error) { return s.chalKey, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithAudience("admin-2fa"), jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(), jwt.WithTimeFunc(s.now))
	if err != nil {
		return uuid.Nil, "", errBadToken
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil || (c.Step != stepVerify && c.Step != stepSetup) {
		return uuid.Nil, "", errBadToken
	}
	return id, c.Step, nil
}
