package admin

import (
	"context"
	"errors"
	"math"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/crypto"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/totp"
)

const (
	stepVerify = "TOTP_VERIFY"
	stepSetup  = "TOTP_SETUP"
)

var (
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	codePattern  = regexp.MustCompile(`^[0-9]{6}$`)
)

func newID() uuid.UUID {
	if id, err := uuid.NewV7(); err == nil {
		return id
	}
	return uuid.New()
}

func totpAAD(admin uuid.UUID) []byte { return []byte("totp:" + admin.String()) }

// Pesan gagal masuk selalu sama, tidak membedakan email salah, kata sandi salah, atau akun nonaktif (dokumen 19 §4).
func errLogin() *httpx.Error { return httpx.ErrAuthInvalid("kredensial tidak sah") }

func retryAfter(until, now time.Time) int { return int(math.Ceil(until.Sub(now).Seconds())) }

// ---------- langkah 1: email + kata sandi ----------

func (s *Service) handleLogin(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	in.Email = strings.TrimSpace(in.Email)
	if in.Email == "" || len(in.Email) > 254 {
		f.Add("email", "REQUIRED")
	}
	if in.Password == "" || utf8.RuneCountInString(in.Password) > 200 {
		f.Add("password", "REQUIRED")
	}
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	now := s.now()

	var (
		id            int64
		pub           uuid.UUID
		email, status string
		hash          *string
		totpOn        bool
		lockedUntil   *time.Time
	)
	err := s.pool.QueryRow(ctx, `
		SELECT id, public_id, email, password_hash, status, totp_enabled_at IS NOT NULL, locked_until
		FROM admin_users WHERE lower(email) = lower($1)`, in.Email).
		Scan(&id, &pub, &email, &hash, &status, &totpOn, &lockedUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		crypto.BurnPasswordCheck(in.Password) // waktu respons sama dengan email terdaftar
		return errLogin()
	}
	if err != nil {
		return err
	}
	if lockedUntil != nil && lockedUntil.After(now) {
		return httpx.RateLimited("RATE_LIMITED", retryAfter(*lockedUntil, now))
	}
	if hash == nil { // undangan belum diterima
		crypto.BurnPasswordCheck(in.Password)
		return errLogin()
	}
	if !crypto.VerifyPassword(in.Password, *hash) {
		if err := s.registerFailure(ctx, id, "password"); err != nil {
			return err
		}
		return errLogin()
	}
	if status != "ACTIVE" {
		_ = Audit(ctx, s.pool, AuditEntry{ActorType: "ADMIN", ActorID: &id, Action: "admin.login_blocked",
			EntityType: "admin_user", EntityID: pub.String(), After: map[string]any{"status": status}})
		return errLogin()
	}

	if s.cfg.AdminLocalDemoAuth {
		var pair tokenPair
		err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `UPDATE admin_users SET failed_login_count = 0, locked_until = NULL,
				last_login_at = $2, totp_secret_enc = CASE WHEN totp_enabled_at IS NULL THEN NULL ELSE totp_secret_enc END
				WHERE id = $1`, id, now); err != nil {
				return err
			}
			var err error
			pair, err = s.openSession(ctx, tx, id, pub, nil, now.Add(s.cfg.AdminRefreshTTL), now)
			if err != nil {
				return err
			}
			return Audit(ctx, tx, AuditEntry{ActorType: "ADMIN", ActorID: &id, Action: "admin.login",
				EntityType: "admin_user", EntityID: pub.String(), After: map[string]any{"auth_mode": "local_demo_password_only"}})
		})
		if err != nil {
			return err
		}
		httpx.Data(w, 200, map[string]any{
			"next_step":               "PASSWORD_ONLY",
			"access_token":            pair.AccessToken,
			"access_token_expires_at": pair.AccessTokenExpiresAt,
			"refresh_token":           pair.RefreshToken,
		}, nil)
		return nil
	}

	out := map[string]any{"next_step": stepVerify, "totp_setup_uri": nil}
	step := stepVerify
	if !totpOn {
		// 2FA belum diaktifkan: buat rahasia baru setiap kali sampai kode pertama berhasil diverifikasi.
		secret, err := totp.NewSecret()
		if err != nil {
			return err
		}
		sealed, err := s.sealer.Seal(secret, totpAAD(pub))
		if err != nil {
			return err
		}
		if _, err := s.pool.Exec(ctx, `UPDATE admin_users SET totp_secret_enc = $2 WHERE id = $1 AND totp_enabled_at IS NULL`,
			id, sealed); err != nil {
			return err
		}
		step = stepSetup
		out["next_step"] = stepSetup
		out["totp_setup_uri"] = totp.URI(secret, s.cfg.TOTPIssuer, email)
	}
	tok, err := s.signChallenge(pub, step, now)
	if err != nil {
		return err
	}
	out["challenge_token"] = tok
	httpx.Data(w, 200, out, nil)
	return nil
}

// handleLocalPasswordReset exists only in explicitly enabled loopback development mode.
func (s *Service) handleLocalPasswordReset(w http.ResponseWriter, r *http.Request) error {
	ip := net.ParseIP(httpx.ClientFrom(r.Context()).IP)
	if !s.cfg.AdminLocalDemoAuth || ip == nil || !ip.IsLoopback() {
		return httpx.ErrForbidden("reset lokal hanya tersedia di mesin development")
	}
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	in.Email = strings.TrimSpace(in.Email)
	f := httpx.Fields{}
	if !emailPattern.MatchString(in.Email) || len(in.Email) > 254 {
		f.Add("email", "INVALID")
	}
	if err := validateLocalDemoPassword(in.Password); err != nil {
		f.Add("password", "INVALID")
	}
	if err := f.Err(); err != nil {
		return err
	}
	hash, err := crypto.HashPassword(in.Password)
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var id int64
		var pub uuid.UUID
		err := tx.QueryRow(ctx, `SELECT id, public_id FROM admin_users
			WHERE lower(email) = lower($1) AND status = 'ACTIVE' FOR UPDATE`, in.Email).Scan(&id, &pub)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		now := s.now()
		if _, err := tx.Exec(ctx, `UPDATE admin_users SET password_hash = $2, failed_login_count = 0,
			locked_until = NULL, totp_secret_enc = CASE WHEN totp_enabled_at IS NULL THEN NULL ELSE totp_secret_enc END
			WHERE id = $1`, id, hash); err != nil {
			return err
		}
		if err := revokeAllSessions(ctx, tx, id, "LOCAL_PASSWORD_RESET", now); err != nil {
			return err
		}
		return Audit(ctx, tx, AuditEntry{ActorType: "SYSTEM", Action: "admin.password_reset",
			EntityType: "admin_user", EntityID: pub.String(), After: map[string]any{"auth_mode": "local_demo"}})
	})
	if err != nil {
		return err
	}
	httpx.NoContent(w)
	return nil
}

func validateLocalDemoPassword(pw string) error {
	n := utf8.RuneCountInString(pw)
	switch {
	case n < 8:
		return httpx.Fields{"password": "TOO_SHORT"}.Err()
	case n > 200:
		return httpx.Fields{"password": "TOO_LONG"}.Err()
	case strings.TrimSpace(pw) == "":
		return httpx.Fields{"password": "INVALID"}.Err()
	}
	return nil
}

// registerFailure menambah hitungan gagal; mencapai batas → akun dikunci sementara (Phase 1 A §3.5).
func (s *Service) registerFailure(ctx context.Context, id int64, kind string) error {
	now := s.now()
	var locked bool
	err := s.pool.QueryRow(ctx, `
		UPDATE admin_users SET
		  failed_login_count = CASE WHEN failed_login_count + 1 >= $2 THEN 0 ELSE failed_login_count + 1 END,
		  locked_until       = CASE WHEN failed_login_count + 1 >= $2 THEN $3 ELSE locked_until END
		WHERE id = $1
		RETURNING locked_until IS NOT NULL AND locked_until > $4`,
		id, s.cfg.AdminLoginMaxFailure, now.Add(s.cfg.AdminLockDuration), now).Scan(&locked)
	if err != nil {
		return err
	}
	action := "admin.login_failed"
	if locked {
		action = "admin.locked"
	}
	return Audit(ctx, s.pool, AuditEntry{ActorType: "ADMIN", ActorID: &id, Action: action,
		EntityType: "admin_user", After: map[string]any{"factor": kind}})
}

// ---------- langkah 2: TOTP ----------

type tokenPair struct {
	AccessToken          string    `json:"access_token"`
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
	RefreshToken         string    `json:"refresh_token"`
}

func (s *Service) handleVerify2FA(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		ChallengeToken string `json:"challenge_token"`
		Code           string `json:"code"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if !codePattern.MatchString(in.Code) {
		return httpx.Fields{"code": "INVALID_FORMAT"}.Err()
	}
	pub, step, err := s.parseChallenge(in.ChallengeToken)
	if err != nil {
		return httpx.ErrAuthInvalid("token tantangan tidak sah")
	}
	ctx := r.Context()
	now := s.now()
	var (
		id          int64
		status      string
		sealed      []byte
		enabledAt   *time.Time
		lockedUntil *time.Time
		lastStep    *int64
	)
	err = s.pool.QueryRow(ctx, `
		SELECT id, status, totp_secret_enc, totp_enabled_at, locked_until, totp_last_used_step
		FROM admin_users WHERE public_id = $1`, pub).
		Scan(&id, &status, &sealed, &enabledAt, &lockedUntil, &lastStep)
	if errors.Is(err, pgx.ErrNoRows) {
		return errLogin()
	}
	if err != nil {
		return err
	}
	if status != "ACTIVE" || sealed == nil {
		return errLogin()
	}
	if lockedUntil != nil && lockedUntil.After(now) {
		return httpx.RateLimited("RATE_LIMITED", retryAfter(*lockedUntil, now))
	}
	// Tantangan lama tidak berlaku lagi bila status 2FA sudah berubah.
	if (step == stepVerify) != (enabledAt != nil) {
		return httpx.ErrAuthInvalid("token tantangan kedaluwarsa")
	}
	secret, err := s.sealer.Open(sealed, totpAAD(pub))
	if err != nil {
		return err
	}
	matched, ok := totp.Verify(secret, in.Code, now)
	if !ok || (lastStep != nil && matched <= *lastStep) {
		if err := s.registerFailure(ctx, id, "totp"); err != nil {
			return err
		}
		return httpx.ErrAuthInvalid("kode 2FA salah")
	}

	var pair tokenPair
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		// Syarat langkah waktu menjaga kode tidak dipakai dua kali, juga saat dua permintaan bersamaan.
		tag, err := tx.Exec(ctx, `
			UPDATE admin_users SET totp_last_used_step = $2, totp_enabled_at = COALESCE(totp_enabled_at, $3),
			       failed_login_count = 0, locked_until = NULL, last_login_at = $3
			WHERE id = $1 AND (totp_last_used_step IS NULL OR totp_last_used_step < $2)`, id, matched, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.ErrAuthInvalid("kode 2FA sudah dipakai")
		}
		if step == stepSetup {
			if err := Audit(ctx, tx, AuditEntry{ActorType: "ADMIN", ActorID: &id, Action: "admin.totp_enabled",
				EntityType: "admin_user", EntityID: pub.String()}); err != nil {
				return err
			}
		}
		pair, err = s.openSession(ctx, tx, id, pub, nil, now.Add(s.cfg.AdminRefreshTTL), now)
		if err != nil {
			return err
		}
		return Audit(ctx, tx, AuditEntry{ActorType: "ADMIN", ActorID: &id, Action: "admin.login",
			EntityType: "admin_user", EntityID: pub.String()})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, pair, nil)
	return nil
}

// openSession membuat baris sesi dan pasangan token. Hanya hash refresh token yang disimpan.
func (s *Service) openSession(ctx context.Context, tx pgx.Tx, adminID int64, adminPub uuid.UUID, rotatedFrom *int64,
	expires, now time.Time) (tokenPair, error) {
	refresh, err := crypto.RandomToken(32)
	if err != nil {
		return tokenPair{}, err
	}
	sid := newID()
	c := httpx.ClientFrom(ctx)
	if _, err := tx.Exec(ctx, `
		INSERT INTO admin_sessions (public_id, admin_user_id, refresh_token_hash, rotated_from_id, ip, user_agent, created_at, expires_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, '')::inet, NULLIF($6, ''), $7, $8)`,
		sid, adminID, crypto.TokenHash(refresh), rotatedFrom, c.IP, c.UserAgent, now, expires); err != nil {
		return tokenPair{}, err
	}
	access, exp, err := s.signAccess(adminPub, sid, now)
	if err != nil {
		return tokenPair{}, err
	}
	return tokenPair{AccessToken: access, AccessTokenExpiresAt: exp.UTC(), RefreshToken: refresh}, nil
}

// ---------- refresh (diputar, deteksi pemakaian ulang) ----------

func (s *Service) handleRefresh(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.RefreshToken == "" || len(in.RefreshToken) > 200 {
		return httpx.ErrAuthInvalid("refresh token tidak sah")
	}
	ctx := r.Context()
	now := s.now()
	var (
		pair  tokenPair
		reuse bool
	)
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var (
			sid, adminID int64
			adminPub     uuid.UUID
			expires      time.Time
			revokedAt    *time.Time
			reason       *string
			status       string
		)
		err := tx.QueryRow(ctx, `
			SELECT s.id, s.admin_user_id, u.public_id, s.expires_at, s.revoked_at, s.revoke_reason, u.status
			FROM admin_sessions s JOIN admin_users u ON u.id = s.admin_user_id
			WHERE s.refresh_token_hash = $1 FOR UPDATE OF s`, crypto.TokenHash(in.RefreshToken)).
			Scan(&sid, &adminID, &adminPub, &expires, &revokedAt, &reason, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrAuthInvalid("refresh token tidak dikenal")
		}
		if err != nil {
			return err
		}
		if revokedAt != nil {
			if reason != nil && *reason == "ROTATED" {
				// Token lama dipakai lagi: kemungkinan dicuri. Cabut semua sesi admin ini (Phase 1 A §3.4).
				reuse = true
				if err := revokeAllSessions(ctx, tx, adminID, "REUSE_DETECTED", now); err != nil {
					return err
				}
				return Audit(ctx, tx, AuditEntry{ActorType: "SYSTEM", Action: "admin.session_reuse_detected",
					EntityType: "admin_user", EntityID: adminPub.String()})
			}
			return httpx.ErrAuthInvalid("sesi sudah dicabut")
		}
		if !expires.After(now) || status != "ACTIVE" {
			return httpx.ErrAuthInvalid("sesi kedaluwarsa")
		}
		if _, err := tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at = $2, revoke_reason = 'ROTATED' WHERE id = $1`,
			sid, now); err != nil {
			return err
		}
		// Umur sesi absolut: sesi baru mewarisi expires_at sesi pertama.
		pair, err = s.openSession(ctx, tx, adminID, adminPub, &sid, expires, now)
		return err
	})
	if err != nil {
		return err
	}
	if reuse {
		return httpx.ErrAuthInvalid("refresh token dipakai ulang")
	}
	httpx.Data(w, 200, pair, nil)
	return nil
}

func revokeAllSessions(ctx context.Context, q db.Q, adminID int64, reason string, now time.Time) error {
	_, err := q.Exec(ctx, `UPDATE admin_sessions SET revoked_at = $2, revoke_reason = $3
		WHERE admin_user_id = $1 AND revoked_at IS NULL`, adminID, now, reason)
	return err
}

func (s *Service) handleLogout(w http.ResponseWriter, r *http.Request) error {
	p := PrincipalFrom(r.Context())
	ctx := r.Context()
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at = $2, revoke_reason = 'LOGOUT'
			WHERE id = $1 AND revoked_at IS NULL`, p.SessionID, s.now()); err != nil {
			return err
		}
		t, id := adminActor(p)
		return Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: id, Action: "admin.logout",
			EntityType: "admin_user", EntityID: p.PublicID.String()})
	})
	if err != nil {
		return err
	}
	httpx.NoContent(w)
	return nil
}

// ---------- terima undangan (I1-1) ----------

func (s *Service) handleAcceptInvitation(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if n := len(in.Token); n < 20 || n > 200 {
		return httpx.ErrAuthInvalid("tautan undangan tidak sah")
	}
	if err := validatePassword(in.Password); err != nil {
		return err
	}
	hash, err := crypto.HashPassword(in.Password)
	if err != nil {
		return err
	}
	ctx := r.Context()
	now := s.now()
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var invID, adminID int64
		var adminPub uuid.UUID
		err := tx.QueryRow(ctx, `
			SELECT i.id, u.id, u.public_id FROM admin_invitations i JOIN admin_users u ON u.id = i.admin_user_id
			WHERE i.token_hash = $1 AND i.accepted_at IS NULL AND i.revoked_at IS NULL AND i.expires_at > $2
			  AND u.status = 'ACTIVE' AND u.password_hash IS NULL
			FOR UPDATE OF i, u`, crypto.TokenHash(in.Token), now).Scan(&invID, &adminID, &adminPub)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrAuthInvalid("tautan undangan tidak sah atau kedaluwarsa")
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE admin_invitations SET accepted_at = $2 WHERE id = $1`, invID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE admin_users SET password_hash = $2, failed_login_count = 0, locked_until = NULL
			WHERE id = $1`, adminID, hash); err != nil {
			return err
		}
		return Audit(ctx, tx, AuditEntry{ActorType: "ADMIN", ActorID: &adminID, Action: "admin_user.invitation_accept",
			EntityType: "admin_user", EntityID: adminPub.String()})
	})
	if err != nil {
		return err
	}
	httpx.NoContent(w)
	return nil
}

// validatePassword: panjang 12–200 karakter (kontrak). Aturan komposisi tidak dipaksakan (NIST SP 800-63B).
func validatePassword(pw string) error {
	n := utf8.RuneCountInString(pw)
	switch {
	case n < 12:
		return httpx.Fields{"password": "TOO_SHORT"}.Err()
	case n > 200:
		return httpx.Fields{"password": "TOO_LONG"}.Err()
	case strings.TrimSpace(pw) == "":
		return httpx.Fields{"password": "INVALID"}.Err()
	}
	return nil
}
