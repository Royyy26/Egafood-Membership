package members

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/crypto"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

type deviceIn struct {
	DeviceID   string  `json:"device_id"`
	Platform   string  `json:"platform"`
	AppVersion *string `json:"app_version"`
}

func (d *deviceIn) check(f httpx.Fields) {
	if n := len(d.DeviceID); n < 8 || n > 200 {
		f.Add("device.device_id", "LENGTH")
	}
	if d.Platform != "ANDROID" {
		f.Add("device.platform", "INVALID")
	}
	if d.AppVersion != nil && utf8.RuneCountInString(*d.AppVersion) > 40 {
		f.Add("device.app_version", "TOO_LONG")
	}
}

type tokenPair struct {
	AccessToken string    `json:"access_token"`
	AccessExp   time.Time `json:"access_token_expires_at"`
	Refresh     string    `json:"refresh_token"`
}

// openSession: perangkat di-upsert (dibuka lagi bila pernah dicabut), sesi lama di perangkat itu dicabut, lalu
// sesi baru dengan refresh token acak (hanya hash yang disimpan).
func (s *Service) openSession(ctx context.Context, tx pgx.Tx, userID int64, pub uuid.UUID, d deviceIn, rotatedFrom *int64) (*tokenPair, error) {
	now := s.now()
	var devID int64
	if err := tx.QueryRow(ctx, `INSERT INTO member_devices (member_user_id, device_id, platform, app_version, last_seen_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (member_user_id, device_id) DO UPDATE SET platform = EXCLUDED.platform,
		  app_version = EXCLUDED.app_version, last_seen_at = EXCLUDED.last_seen_at, revoked_at = NULL
		RETURNING id`, userID, d.DeviceID, d.Platform, d.AppVersion, now).Scan(&devID); err != nil {
		return nil, err
	}
	if rotatedFrom == nil {
		if _, err := tx.Exec(ctx, `UPDATE member_sessions SET revoked_at = $2, revoke_reason = 'REPLACED'
			WHERE member_device_id = $1 AND revoked_at IS NULL`, devID, now); err != nil {
			return nil, err
		}
	}
	return s.newSession(ctx, tx, userID, pub, devID, rotatedFrom)
}

func (s *Service) newSession(ctx context.Context, tx pgx.Tx, userID int64, pub uuid.UUID, devID int64, rotatedFrom *int64) (*tokenPair, error) {
	now := s.now()
	refresh, err := crypto.RandomToken(32)
	if err != nil {
		return nil, err
	}
	var sid int64
	if err := tx.QueryRow(ctx, `INSERT INTO member_sessions (member_user_id, member_device_id, refresh_token_hash,
		rotated_from_id, created_at, expires_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		userID, devID, crypto.TokenHash(refresh), rotatedFrom, now, now.Add(s.cfg.MemberRefreshTTL)).Scan(&sid); err != nil {
		return nil, err
	}
	at, exp, err := s.signAccess(pub, sid, now)
	if err != nil {
		return nil, err
	}
	return &tokenPair{AccessToken: at, AccessExp: exp.UTC(), Refresh: refresh}, nil
}

type session struct {
	tokenPair
	Member *Profile `json:"member"`
}

func optText(f httpx.Fields, field string, v *string, max int) *string {
	if v == nil {
		return nil
	}
	t := strings.TrimSpace(*v)
	if t == "" {
		return nil
	}
	if utf8.RuneCountInString(t) > max {
		f.Add(field, "TOO_LONG")
	}
	return &t
}

func (s *Service) handleRegister(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		OTPToken    string   `json:"otp_token"`
		Device      deviceIn `json:"device"`
		Name        string   `json:"name"`
		Category    string   `json:"category"`
		CompanyName *string  `json:"company_name"`
		PICName     *string  `json:"pic_name"`
		Address     *string  `json:"address"`
		Area        *string  `json:"distribution_area"`
		Distributor *string  `json:"distributor_name_text"`
		Consents    *struct {
			TNC       string `json:"tnc_version"`
			Privacy   string `json:"privacy_version"`
			Marketing bool   `json:"marketing_opt_in"`
		} `json:"consents"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	if in.OTPToken == "" {
		f.Add("otp_token", "REQUIRED")
	}
	in.Device.check(f)
	name := strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n < 2 || n > 120 {
		f.Add("name", "LENGTH")
	}
	switch in.Category {
	case "DISTRIBUTOR", "AGENT", "CUSTOMER":
	default:
		f.Add("category", "INVALID")
	}
	company := optText(f, "company_name", in.CompanyName, 200)
	pic := optText(f, "pic_name", in.PICName, 120)
	address := optText(f, "address", in.Address, 500)
	area := optText(f, "distribution_area", in.Area, 200)
	dist := optText(f, "distributor_name_text", in.Distributor, 200)
	if dist != nil && in.Category != "AGENT" {
		f.Add("distributor_name_text", "NOT_ALLOWED") // hanya Agen (OBD-07)
	}
	if in.Consents == nil {
		f.Add("consents", "REQUIRED")
	} else {
		for k, v := range map[string]string{"consents.tnc_version": in.Consents.TNC, "consents.privacy_version": in.Consents.Privacy} {
			if t := strings.TrimSpace(v); t == "" || utf8.RuneCountInString(t) > 40 {
				f.Add(k, "REQUIRED")
			}
		}
	}
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	var out *session
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		ph, err := s.useOTPToken(ctx, tx, in.OTPToken, "AUTH")
		if err != nil {
			return err
		}
		var format string
		if err := admin.RequireSetting(ctx, tx, "membership.number_format", &format); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM member_users WHERE phone_e164 = $1 AND anonymized_at IS NULL)`,
			ph).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return httpx.E(409, "PHONE_ALREADY_REGISTERED", "nomor sudah terdaftar")
		}
		now := s.now()
		pub := uuid.New()
		var userID, msID int64
		if err := tx.QueryRow(ctx, `INSERT INTO member_users (public_id, name, phone_e164, account_status,
			consent_tnc_version, consent_privacy_version, consent_at) VALUES ($1, $2, $3, 'REGISTERED', $4, $5, $6) RETURNING id`,
			pub, name, ph, strings.TrimSpace(in.Consents.TNC), strings.TrimSpace(in.Consents.Privacy), now).Scan(&userID); err != nil {
			if db.IsUniqueViolation(err, "member_users_phone_uq") {
				return httpx.E(409, "PHONE_ALREADY_REGISTERED", "nomor sudah terdaftar")
			}
			return err
		}
		for attempt := 0; ; attempt++ {
			num, err := membershipNumber(ctx, tx, format)
			if err != nil {
				return err
			}
			sp, err := tx.Begin(ctx)
			if err != nil {
				return err
			}
			err = sp.QueryRow(ctx, `INSERT INTO memberships (public_id, member_user_id, membership_number, category,
				company_name, pic_name, address, distribution_area, joined_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
				uuid.New(), userID, num, in.Category, company, pic, address, area, now).Scan(&msID)
			if err == nil {
				if err := sp.Commit(ctx); err != nil {
					return err
				}
				break
			}
			_ = sp.Rollback(ctx)
			if !db.IsUniqueViolation(err, "memberships_membership_number_key") || attempt >= 4 {
				return err
			}
		}
		// RN-1, RN-2: pemberitahuan transaksi dan penukaran menyala, promo mengikuti persetujuan pemasaran.
		if _, err := tx.Exec(ctx, `INSERT INTO member_notification_preferences (member_user_id, points_transactions,
			redemption, program_info) VALUES ($1, true, true, $2)`, userID, in.Consents.Marketing); err != nil {
			return err
		}
		if dist != nil {
			if _, err := tx.Exec(ctx, `INSERT INTO distributor_agent_relations (distributor_name_text, agent_membership_id,
				effective_from) VALUES ($1, $2, $3)`, *dist, msID, now.Format(time.DateOnly)); err != nil {
				return err
			}
		}
		if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "MEMBER", ActorID: &userID, Action: "member.register",
			EntityType: "member_user", EntityID: pub.String(), After: map[string]any{"category": in.Category,
				"tnc_version": in.Consents.TNC, "privacy_version": in.Consents.Privacy, "marketing_opt_in": in.Consents.Marketing}}); err != nil {
			return err
		}
		tp, err := s.openSession(ctx, tx, userID, pub, in.Device, nil)
		if err != nil {
			return err
		}
		prof, err := s.profile(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = &session{tokenPair: *tp, Member: prof}
		return nil
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

func (s *Service) handleLogin(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		OTPToken string   `json:"otp_token"`
		Device   deviceIn `json:"device"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	if in.OTPToken == "" {
		f.Add("otp_token", "REQUIRED")
	}
	in.Device.check(f)
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	var out *session
	var fail error
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		ph, err := s.useOTPToken(ctx, tx, in.OTPToken, "AUTH")
		if err != nil {
			return err
		}
		var userID int64
		var pub uuid.UUID
		var status string
		err = tx.QueryRow(ctx, `SELECT id, public_id, account_status FROM member_users WHERE phone_e164 = $1
			AND anonymized_at IS NULL FOR UPDATE`, ph).Scan(&userID, &pub, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.E(400, "OTP_TOKEN_INVALID", "nomor belum terdaftar")
		}
		if err != nil {
			return err
		}
		if blocked(status) {
			fail = errBlocked() // token tetap terpakai
			return nil
		}
		if status == "INVITED" { // akun dibuat admin, aktif setelah OTP (G-27)
			if _, err := tx.Exec(ctx, `UPDATE member_users SET account_status = 'REGISTERED' WHERE id = $1`, userID); err != nil {
				return err
			}
		}
		tp, err := s.openSession(ctx, tx, userID, pub, in.Device, nil)
		if err != nil {
			return err
		}
		prof, err := s.profile(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = &session{tokenPair: *tp, Member: prof}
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

// handleRefresh: refresh token berotasi. Token lama yang dipakai ulang mencabut semua sesi perangkat itu (dokumen 19).
func (s *Service) handleRefresh(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Refresh  string `json:"refresh_token"`
		DeviceID string `json:"device_id"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Refresh == "" || in.DeviceID == "" || len(in.DeviceID) > 200 {
		return httpx.ErrAuthInvalid("refresh token tidak sah")
	}
	ctx := r.Context()
	now := s.now()
	var out *tokenPair
	var fail error
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var sid, userID, devID int64
		var pub uuid.UUID
		var device, status string
		var revoked *time.Time
		var reason *string
		var expires time.Time
		var devRevoked *time.Time
		err := tx.QueryRow(ctx, `SELECT se.id, se.member_user_id, se.member_device_id, se.revoked_at, se.revoke_reason,
			se.expires_at, d.device_id, d.revoked_at, u.public_id, u.account_status
			FROM member_sessions se JOIN member_devices d ON d.id = se.member_device_id
			JOIN member_users u ON u.id = se.member_user_id
			WHERE se.refresh_token_hash = $1 FOR UPDATE OF se`, crypto.TokenHash(in.Refresh)).
			Scan(&sid, &userID, &devID, &revoked, &reason, &expires, &device, &devRevoked, &pub, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			fail = httpx.ErrAuthInvalid("refresh token tidak sah")
			return nil
		}
		if err != nil {
			return err
		}
		revokeDevice := func(why string) error {
			_, err := tx.Exec(ctx, `UPDATE member_sessions SET revoked_at = $2, revoke_reason = $3
				WHERE member_device_id = $1 AND revoked_at IS NULL`, devID, now, why)
			return err
		}
		switch {
		case revoked != nil && reason != nil && *reason == "ROTATED":
			// Dipakai ulang: kemungkinan dicuri. Seluruh rantai perangkat ini dicabut.
			fail = httpx.ErrAuthInvalid("refresh token sudah dipakai")
			if err := revokeDevice("REUSE_DETECTED"); err != nil {
				return err
			}
			return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "SYSTEM", Action: "member_session.reuse_detected",
				EntityType: "member_user", EntityID: pub.String(), After: map[string]any{"device_id": device}})
		case revoked != nil || !expires.After(now) || devRevoked != nil:
			fail = httpx.ErrAuthInvalid("sesi berakhir")
			return nil
		case device != in.DeviceID:
			fail = httpx.ErrAuthInvalid("perangkat tidak cocok")
			return revokeDevice("DEVICE_MISMATCH")
		case blocked(status):
			fail = httpx.ErrAuthInvalid("akun tidak dapat digunakan")
			return revokeDevice("ACCOUNT_BLOCKED")
		}
		if _, err := tx.Exec(ctx, `UPDATE member_sessions SET revoked_at = $2, revoke_reason = 'ROTATED' WHERE id = $1`,
			sid, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE member_devices SET last_seen_at = $2 WHERE id = $1`, devID, now); err != nil {
			return err
		}
		out, err = s.newSession(ctx, tx, userID, pub, devID, &sid)
		return err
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

func (s *Service) handleLogout(w http.ResponseWriter, r *http.Request) error {
	m := MemberFrom(r.Context())
	if _, err := s.pool.Exec(r.Context(), `UPDATE member_sessions SET revoked_at = $2, revoke_reason = 'LOGOUT'
		WHERE member_device_id = $1 AND revoked_at IS NULL`, m.DeviceRowID, s.now()); err != nil {
		return err
	}
	httpx.NoContent(w)
	return nil
}

func (s *Service) handleListDevices(w http.ResponseWriter, r *http.Request) error {
	m := MemberFrom(r.Context())
	rows, err := s.pool.Query(r.Context(), `SELECT d.id, d.device_id, d.platform, d.app_version, d.last_seen_at
		FROM member_devices d WHERE d.member_user_id = $1 AND d.revoked_at IS NULL
		  AND EXISTS (SELECT 1 FROM member_sessions se WHERE se.member_device_id = d.id AND se.revoked_at IS NULL AND se.expires_at > $2)
		ORDER BY d.last_seen_at DESC NULLS LAST, d.id`, m.UserID, s.now())
	if err != nil {
		return err
	}
	type device struct {
		DeviceID   string     `json:"device_id"`
		Platform   string     `json:"platform"`
		AppVersion *string    `json:"app_version"`
		LastSeen   *time.Time `json:"last_seen_at"`
		IsCurrent  bool       `json:"is_current"`
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (device, error) {
		var d device
		var id int64
		err := row.Scan(&id, &d.DeviceID, &d.Platform, &d.AppVersion, &d.LastSeen)
		d.IsCurrent = id == m.DeviceRowID
		return d, err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// handleRevokeDevice: "Keluarkan perangkat lain". Perangkat yang sedang dipakai keluar lewat /auth/logout.
func (s *Service) handleRevokeDevice(w http.ResponseWriter, r *http.Request) error {
	m := MemberFrom(r.Context())
	ctx := r.Context()
	dev := chi.URLParam(r, "device_id")
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, `SELECT id FROM member_devices WHERE member_user_id = $1 AND device_id = $2
			AND revoked_at IS NULL FOR UPDATE`, m.UserID, dev).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		if id == m.DeviceRowID {
			return httpx.ErrConflict("perangkat ini dipakai sekarang; gunakan keluar").With("reason", "CURRENT_DEVICE")
		}
		now := s.now()
		if _, err := tx.Exec(ctx, `UPDATE member_devices SET revoked_at = $2, fcm_token = NULL WHERE id = $1`, id, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE member_sessions SET revoked_at = $2, revoke_reason = 'DEVICE_REVOKED'
			WHERE member_device_id = $1 AND revoked_at IS NULL`, id, now); err != nil {
			return err
		}
		httpx.NoContent(w)
		return nil
	})
}

// handlePushToken: disimpan saja; pengiriman di I-6 (outbox + FCM).
func (s *Service) handlePushToken(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Token *string `json:"fcm_token"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Token != nil && (len(*in.Token) == 0 || len(*in.Token) > 4096) {
		return httpx.Fields{"fcm_token": "INVALID"}.Err()
	}
	m := MemberFrom(r.Context())
	if _, err := s.pool.Exec(r.Context(), `UPDATE member_devices SET fcm_token = $2 WHERE id = $1`, m.DeviceRowID, in.Token); err != nil {
		return err
	}
	httpx.NoContent(w)
	return nil
}

// Format nomor membership dari konfigurasi membership.number_format (OBD-37 belum diputuskan, dokumen 34 I4a-3):
// teks tetap + tepat satu penanda {ACAK:n} (huruf/angka tanpa yang mirip) atau {URUT:n} (urutan, n digit minimal).
var numPlaceholder = regexp.MustCompile(`\{(ACAK|URUT):([0-9]{1,2})\}`)

const unambiguous = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// ValidNumberFormat dipakai saat menyimpan konfigurasi dan saat daftar.
func ValidNumberFormat(f string) bool {
	m := numPlaceholder.FindAllStringSubmatch(f, -1)
	if len(m) != 1 || strings.ContainsAny(numPlaceholder.ReplaceAllString(f, ""), "{}") {
		return false
	}
	n, _ := strconv.Atoi(m[0][2])
	return n >= 4 && n <= 16
}

func membershipNumber(ctx context.Context, tx pgx.Tx, format string) (string, error) {
	return FormatNumber(ctx, tx, format, "membership_number_seq", "membership.number_format")
}

// FormatNumber membuat nomor dari templat konfigurasi key ({ACAK:n} atau {URUT:n} dari sequence seq). Templat tidak
// sah dijawab 409 SETTING_REQUIRED. Dipakai juga untuk nomor penukaran (I5-11, dokumen 37).
func FormatNumber(ctx context.Context, tx pgx.Tx, format, seq, key string) (string, error) {
	if !ValidNumberFormat(format) {
		return "", httpx.E(409, "SETTING_REQUIRED", "format nomor tidak sah").With("key", key)
	}
	m := numPlaceholder.FindStringSubmatch(format)
	n, _ := strconv.Atoi(m[2])
	var part string
	if m[1] == "URUT" {
		var v int64
		if err := tx.QueryRow(ctx, `SELECT nextval($1::regclass)`, seq).Scan(&v); err != nil {
			return "", err
		}
		part = fmt.Sprintf("%0*d", n, v)
	} else {
		b := make([]byte, n)
		for i := range b {
			x, err := rand.Int(rand.Reader, big.NewInt(int64(len(unambiguous))))
			if err != nil {
				return "", err
			}
			b[i] = unambiguous[x.Int64()]
		}
		part = string(b)
	}
	return strings.Replace(format, m[0], part, 1), nil
}
