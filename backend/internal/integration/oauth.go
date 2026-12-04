package integration

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/jobs"
)

const stateTTL = 10 * time.Minute

func deriveKey(master []byte, label string) []byte {
	m := hmac.New(sha256.New, master)
	m.Write([]byte(label))
	return m.Sum(nil)
}

// CallbackPath: route BFF yang menerima redirect Accurate. Cookie sesi admin bersifat SameSite=Strict dan tidak
// ikut pada redirect lintas situs, sehingga identitas admin dibawa oleh state yang ditandatangani.
const CallbackPath = "/api/accurate/callback"

func (s *Service) redirectURI() string { return s.adminBase + CallbackPath }

type oauthState struct {
	Admin uuid.UUID `json:"a"`
	Exp   int64     `json:"e"`
	Nonce string    `json:"n"`
}

func (s *Service) signState(adminPub uuid.UUID) (string, error) {
	n := make([]byte, 16)
	if _, err := rand.Read(n); err != nil {
		return "", err
	}
	body, err := json.Marshal(oauthState{Admin: adminPub, Exp: s.now().Add(stateTTL).Unix(),
		Nonce: base64.RawURLEncoding.EncodeToString(n)})
	if err != nil {
		return "", err
	}
	b := base64.RawURLEncoding.EncodeToString(body)
	m := hmac.New(sha256.New, s.stateKey)
	m.Write([]byte(b))
	return b + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil)), nil
}

var errBadState = errors.New("state OAuth tidak valid")

func (s *Service) verifyState(st string) (uuid.UUID, error) {
	b, sig, ok := strings.Cut(st, ".")
	if !ok {
		return uuid.Nil, errBadState
	}
	want := hmac.New(sha256.New, s.stateKey)
	want.Write([]byte(b))
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, want.Sum(nil)) {
		return uuid.Nil, errBadState
	}
	body, err := base64.RawURLEncoding.DecodeString(b)
	if err != nil {
		return uuid.Nil, errBadState
	}
	var o oauthState
	if err := json.Unmarshal(body, &o); err != nil || o.Admin == uuid.Nil {
		return uuid.Nil, errBadState
	}
	if s.now().Unix() > o.Exp {
		return uuid.Nil, errBadState
	}
	return o.Admin, nil
}

func (s *Service) handleConnect(w http.ResponseWriter, r *http.Request) error {
	p := admin.PrincipalFrom(r.Context())
	st, err := s.signState(p.PublicID)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, map[string]string{"authorize_url": s.ad.AuthorizeURL(st, s.redirectURI())}, nil)
	return nil
}

// handleCallback: endpoint publik. Hasil selalu berupa redirect ke halaman Koneksi akun (A-26); detail
// kegagalan hanya di log, bukan di URL.
func (s *Service) handleCallback(w http.ResponseWriter, r *http.Request) error {
	back := func(result string) {
		http.Redirect(w, r, s.adminBase+"/accurate/koneksi?akun="+url.QueryEscape(result), http.StatusFound)
	}
	code, st := r.URL.Query().Get("code"), r.URL.Query().Get("state")
	if code == "" || st == "" {
		back("gagal")
		return nil
	}
	adminPub, err := s.verifyState(st)
	if err != nil {
		slog.WarnContext(r.Context(), "callback Accurate ditolak", "alasan", err)
		back("kedaluwarsa")
		return nil
	}
	adminID, err := s.callbackAdmin(r.Context(), adminPub)
	if err != nil {
		slog.WarnContext(r.Context(), "callback Accurate ditolak", "alasan", err)
		back("ditolak")
		return nil
	}
	t, err := s.ad.ExchangeCode(r.Context(), code, s.redirectURI())
	if err != nil {
		slog.WarnContext(r.Context(), "tukar kode Accurate gagal", "kode", accurate.Code(err))
		back("gagal")
		return nil
	}
	if err := s.saveAccount(r.Context(), adminID, t); errors.Is(err, errAccountMismatch) {
		// RAL-1: koneksi tidak diubah (A-26.4). Email akun yang dipakai tidak dimasukkan ke URL maupun log.
		slog.WarnContext(r.Context(), "login Accurate memakai akun lain; ditolak", "kode", "ACCOUNT_MISMATCH")
		_ = admin.Audit(r.Context(), s.pool, admin.AuditEntry{ActorType: "ADMIN", ActorID: &adminID,
			Action: "accurate_account.connect_rejected", EntityType: entityAccount,
			After: map[string]any{"reason": "ACCOUNT_MISMATCH"}})
		back("akun-berbeda")
		return nil
	} else if err != nil {
		return err
	}
	back("terhubung")
	return nil
}

// callbackAdmin memastikan admin pada state masih aktif dan masih memegang izin konfigurasi akun.
func (s *Service) callbackAdmin(ctx context.Context, pub uuid.UUID) (int64, error) {
	var id int64
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, EXISTS (SELECT 1 FROM admin_user_roles ur JOIN role_permissions rp ON rp.role_id = ur.role_id
		                     WHERE ur.admin_user_id = u.id AND rp.permission_code = 'accurate.account:configure')
		FROM admin_users u WHERE u.public_id = $1 AND u.status = 'ACTIVE'`, pub).Scan(&id, &ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errors.New("admin tidak aktif")
	}
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, errors.New("admin tidak lagi memegang accurate.account:configure")
	}
	return id, nil
}

func (s *Service) saveAccount(ctx context.Context, adminID int64, t accurate.Tokens) error {
	if strings.TrimSpace(t.UserID) == "" {
		return errors.New("Accurate tidak mengembalikan identitas pengguna")
	}
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := checkSingleAccount(ctx, tx, t.UserID); err != nil {
			return err
		}
		var id int64
		var pub uuid.UUID
		err := tx.QueryRow(ctx, `SELECT id, public_id FROM accurate_accounts WHERE auth_type = 'OAUTH' AND accurate_user_id = $1
			FOR UPDATE`, t.UserID).Scan(&id, &pub)
		isNew := errors.Is(err, pgx.ErrNoRows)
		if err != nil && !isNew {
			return err
		}
		if isNew {
			pub = uuid.New()
		}
		acc, ref, err := s.sealTokens(pub, t)
		if err != nil {
			return err
		}
		now := s.now()
		if isNew {
			err = tx.QueryRow(ctx, `
				INSERT INTO accurate_accounts (public_id, auth_type, accurate_user_id, accurate_user_email, access_token_enc,
				  refresh_token_enc, token_expires_at, scopes, connection_status, last_connected_at, created_by_admin_id,
				  last_connected_by_admin_id)
				VALUES ($1, 'OAUTH', $2, NULLIF($3, ''), $4, $5, $6, $7, 'CONNECTED', $8, $9, $9) RETURNING id`,
				pub, t.UserID, t.UserEmail, acc, ref, t.ExpiresAt, scopesOf(t), now, adminID).Scan(&id)
		} else {
			_, err = tx.Exec(ctx, `
				UPDATE accurate_accounts SET accurate_user_email = NULLIF($2, ''), access_token_enc = $3, refresh_token_enc = $4,
				  token_expires_at = $5, scopes = $6, connection_status = 'CONNECTED', last_connected_at = $7,
				  last_connected_by_admin_id = $8, last_error_at = NULL, last_error_code = NULL WHERE id = $1`,
				id, t.UserEmail, acc, ref, t.ExpiresAt, scopesOf(t), now, adminID)
		}
		if err != nil {
			return err
		}
		action := "accurate_account.reconnect"
		if isNew {
			action = "accurate_account.connect"
		}
		if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &adminID, Action: action,
			EntityType: "accurate_account", EntityID: pub.String(),
			After: map[string]any{"connection_status": "CONNECTED", "scopes": scopesOf(t)}}); err != nil {
			return err
		}
		return s.insertJob(ctx, tx, DiscoverArgs{AccountID: id}, &river.InsertOpts{UniqueOpts: jobs.ActiveUnique})
	})
}

// ConnectFixture menghubungkan akun data contoh dan menemukan database-nya tanpa alur OAuth di browser. Hanya untuk
// perintah seed-demo (dokumen 49 P-1); ditolak bila adapter bukan data contoh. Konfigurasi sudah menolak data contoh
// di produksi.
func (s *Service) ConnectFixture(ctx context.Context, adminID int64) (int64, error) {
	if s.ad.Source() != "FIXTURE" {
		return 0, errors.New("ConnectFixture hanya untuk ACCURATE_MODE=fixture")
	}
	t, err := s.ad.ExchangeCode(ctx, "fixture-code", s.redirectURI())
	if err != nil {
		return 0, err
	}
	if err := s.saveAccount(ctx, adminID, t); err != nil {
		return 0, err
	}
	var id int64
	if err := s.pool.QueryRow(ctx, `SELECT id FROM accurate_accounts WHERE auth_type = 'OAUTH' AND accurate_user_id = $1`,
		t.UserID).Scan(&id); err != nil {
		return 0, err
	}
	_, err = s.discover(ctx, id, &adminID)
	return id, err
}

func scopesOf(t accurate.Tokens) []string {
	if t.Scopes == nil {
		return []string{}
	}
	return t.Scopes
}

// refreshToken memperbarui token akun (job accurate.token_refresh, dan sekali saat ErrAuth; dokumen 20 §5.7).
func (s *Service) refreshToken(ctx context.Context, accountID int64) error {
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		a, err := s.loadAccount(ctx, tx, accountID, true)
		if err != nil {
			return err
		}
		if a.Status != "CONNECTED" {
			return errAccountDisconnected
		}
		t, err := s.ad.RefreshToken(ctx, a.Refresh)
		if err != nil {
			return err
		}
		if t.Refresh == "" {
			t.Refresh = a.Refresh // rotasi refresh token belum pasti (P-10)
		}
		acc, ref, err := s.sealTokens(a.PublicID, t)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE accurate_accounts SET access_token_enc = $2, refresh_token_enc = $3,
			token_expires_at = $4 WHERE id = $1`, a.ID, acc, ref, t.ExpiresAt)
		if err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "SYSTEM", Action: "accurate_account.token_refresh",
			EntityType: "accurate_account", EntityID: a.PublicID.String(),
			After: map[string]any{"token_expires_at": t.ExpiresAt.UTC().Format(time.RFC3339)}})
	})
}

// ---- discovery ----

type discoverResult struct {
	Discovered int `json:"discovered"`
	Missing    int `json:"missing"`
	Unchanged  int `json:"unchanged"`
	Moved      int `json:"moved"` // dari akun yang sudah diputus (RAL-1)
}

// discover: ListDatabases untuk satu akun, upsert accurate_databases, dan tandai yang hilang (RDB-6).
// Database yang tercatat di akun lain tidak dipindahkan (accurate_db_id unik global, TD-19), kecuali akun lama
// sudah diputus lewat approval: itulah jalan mengganti akun integrasi (RAL-1, dokumen 23).
func (s *Service) discover(ctx context.Context, accountID int64, actor *int64) (discoverResult, error) {
	var res discoverResult
	a, err := s.loadAccount(ctx, s.pool, accountID, false)
	if err != nil {
		return res, err
	}
	if a.Status != "CONNECTED" {
		return res, errAccountDisconnected
	}
	list, err := s.ad.ListDatabases(ctx, a.Access)
	if err != nil {
		if errors.Is(err, accurate.ErrAuth) || errors.Is(err, accurate.ErrScope) {
			s.markAccountError(ctx, accountID, err)
		}
		return res, err
	}
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		now := s.now()
		seen := make([]int64, 0, len(list))
		for _, d := range list {
			seen = append(seen, d.AccurateDBID)
			var owner int64
			var status string
			err := tx.QueryRow(ctx, `SELECT accurate_account_id, discovery_status FROM accurate_databases
				WHERE accurate_db_id = $1 FOR UPDATE`, d.AccurateDBID).Scan(&owner, &status)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				pub := uuid.New()
				if _, err := tx.Exec(ctx, `
					INSERT INTO accurate_databases (public_id, accurate_account_id, accurate_db_id, alias, is_admin,
					  data_access_type, is_sample, license_end, accessible_until, last_discovered_at)
					VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, $9, $10)`,
					pub, accountID, d.AccurateDBID, d.Alias, d.IsAdmin, d.DataAccessType, d.IsSample,
					d.LicenseEnd, d.AccessibleUntil, now); err != nil {
					return err
				}
				res.Discovered++
				continue
			case err != nil:
				return err
			}
			if owner != accountID {
				var ownerStatus string
				if err := tx.QueryRow(ctx, `SELECT connection_status FROM accurate_accounts WHERE id = $1`, owner).
					Scan(&ownerStatus); err != nil {
					return err
				}
				if ownerStatus != "DISCONNECTED" {
					slog.WarnContext(ctx, "database Accurate tercatat di akun lain; dilewati", "accurate_db_id", d.AccurateDBID)
					continue
				}
				if _, err := tx.Exec(ctx, `UPDATE accurate_databases SET accurate_account_id = $2, session_enc = NULL,
					host_enc = NULL WHERE accurate_db_id = $1`, d.AccurateDBID, accountID); err != nil {
					return err
				}
				res.Moved++
			}
			if _, err := tx.Exec(ctx, `
				UPDATE accurate_databases SET alias = $2, is_admin = $3, data_access_type = NULLIF($4, ''), is_sample = $5,
				  license_end = $6, accessible_until = $7, discovery_status = 'DISCOVERED', last_discovered_at = $8
				WHERE accurate_db_id = $1`, d.AccurateDBID, d.Alias, d.IsAdmin, d.DataAccessType, d.IsSample,
				d.LicenseEnd, d.AccessibleUntil, now); err != nil {
				return err
			}
			if status == "DISCOVERY_MISSING" {
				res.Discovered++
			} else {
				res.Unchanged++
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE accurate_databases SET discovery_status = 'DISCOVERY_MISSING'
			WHERE accurate_account_id = $1 AND discovery_status = 'DISCOVERED' AND NOT (accurate_db_id = ANY($2))`,
			accountID, seen)
		if err != nil {
			return err
		}
		res.Missing = int(tag.RowsAffected())
		actorType := "SYSTEM"
		if actor != nil {
			actorType = "ADMIN"
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: actorType, ActorID: actor, Action: "accurate_database.discover",
			EntityType: "accurate_account", EntityID: a.PublicID.String(), After: res})
	})
	return res, err
}

func (s *Service) handleRefreshDatabases(w http.ResponseWriter, r *http.Request) error {
	p := admin.PrincipalFrom(r.Context())
	rows, err := s.pool.Query(r.Context(), `SELECT id FROM accurate_accounts WHERE connection_status = 'CONNECTED' ORDER BY id`)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return httpx.E(409, "ACCURATE_DISCONNECTED", "belum ada akun Accurate yang terhubung")
	}
	var total discoverResult
	for _, id := range ids {
		res, err := s.discover(r.Context(), id, &p.AdminID)
		if err != nil {
			return upstream(err)
		}
		total.Discovered += res.Discovered
		total.Missing += res.Missing
		total.Unchanged += res.Unchanged
	}
	httpx.Data(w, 200, total, nil)
	return nil
}

// upstream mengubah error adapter menjadi respons 502 (UpstreamError). Pesan asli Accurate tidak dikirim.
func upstream(err error) error {
	switch {
	case errors.Is(err, accurate.ErrAuth), errors.Is(err, accurate.ErrScope):
		return httpx.E(502, "ACCURATE_AUTH_ERROR", "akun Accurate perlu dihubungkan ulang")
	case errors.Is(err, errAccountDisconnected):
		return httpx.E(409, "ACCURATE_DISCONNECTED", "akun Accurate tidak terhubung")
	case errors.Is(err, accurate.ErrTemporary), errors.Is(err, accurate.ErrRateLimited),
		errors.Is(err, accurate.ErrSession), errors.Is(err, accurate.ErrLicense):
		return httpx.E(502, "ACCURATE_UNAVAILABLE", fmt.Sprint("Accurate: ", accurate.Code(err)))
	}
	return err
}
