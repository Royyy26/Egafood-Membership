package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Koneksi akun (A-26) dan jadwal database (A-27), dokumen 23 §4.2.

const entityAccount = "accurate_account"

// ---- status ----

type databaseCount struct {
	Total  int `json:"total"`
	Active int `json:"active"`
	New    int `json:"new"`
}

type accountView struct {
	ID               uuid.UUID       `json:"id"`
	AuthType         string          `json:"auth_type"`
	UserEmail        *string         `json:"user_email"`
	ConnectionStatus string          `json:"connection_status"`
	LastConnectedAt  *time.Time      `json:"last_connected_at"`
	TokenExpiresAt   *time.Time      `json:"token_expires_at"`
	Scopes           []string        `json:"scopes"` // strip akun A-02 (usulan I2)
	ConnectedBy      *admin.AdminRef `json:"connected_by"`
	LastErrorAt      *time.Time      `json:"last_error_at"`
	LastErrorCode    *string         `json:"last_error_code"`
	DatabaseCount    databaseCount   `json:"database_count"`
	PendingApproval  any             `json:"pending_approval"`
	internalID       int64
}

// handleStatus: akun Accurate dengan jumlah database dalam data scope admin. Token tidak pernah dikirim.
func (s *Service) handleStatus(w http.ResponseWriter, r *http.Request) error {
	p := admin.PrincipalFrom(r.Context())
	rows, err := s.pool.Query(r.Context(), `
		SELECT a.id, a.public_id, a.auth_type, a.accurate_user_email, a.connection_status, a.last_connected_at,
		       a.token_expires_at, a.scopes, au.public_id, au.name, a.last_error_at, a.last_error_code,
		       (SELECT count(*) FROM accurate_databases d WHERE d.accurate_account_id = a.id
		          AND ($1::bigint[] IS NULL OR d.id = ANY($1))),
		       (SELECT count(*) FROM accurate_databases d WHERE d.accurate_account_id = a.id
		          AND d.integration_status = 'ACTIVE' AND ($1::bigint[] IS NULL OR d.id = ANY($1))),
		       (SELECT count(*) FROM accurate_databases d WHERE d.accurate_account_id = a.id
		          AND d.integration_status = 'INACTIVE' AND d.discovery_status = 'DISCOVERED'
		          AND ($1::bigint[] IS NULL OR d.id = ANY($1)))
		FROM accurate_accounts a LEFT JOIN admin_users au ON au.id = COALESCE(a.last_connected_by_admin_id, a.created_by_admin_id)
		ORDER BY a.created_at, a.id`, scopeArg(p))
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*accountView, error) {
		a := &accountView{}
		var byID *uuid.UUID
		var byName *string
		err := row.Scan(&a.internalID, &a.ID, &a.AuthType, &a.UserEmail, &a.ConnectionStatus, &a.LastConnectedAt,
			&a.TokenExpiresAt, &a.Scopes, &byID, &byName, &a.LastErrorAt, &a.LastErrorCode, &a.DatabaseCount.Total,
			&a.DatabaseCount.Active, &a.DatabaseCount.New)
		if byID != nil {
			a.ConnectedBy = &admin.AdminRef{ID: *byID, Name: *byName}
		}
		return a, err
	})
	if err != nil {
		return err
	}
	ids := make([]int64, len(out))
	for i, a := range out {
		ids[i] = a.internalID
	}
	pending, err := s.adm.PendingApprovals(r.Context(), s.pool, p, entityAccount, ids)
	if err != nil {
		return err
	}
	for _, a := range out {
		if v, ok := pending[a.internalID]; ok {
			a.PendingApproval = v
		}
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// ---- putuskan akun (RAL-2) ----

type disconnectPayload struct {
	AccountID uuid.UUID `json:"account_id"`
	Reason    string    `json:"reason"`
}

// ConfirmWord: kata konfirmasi bila Accurate tidak mengembalikan email akun.
const ConfirmWord = "PUTUSKAN"

func confirmTarget(email *string) string {
	if email != nil && strings.TrimSpace(*email) != "" {
		return strings.TrimSpace(*email)
	}
	return ConfirmWord
}

func (s *Service) handleDisconnect(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		AccountID *string `json:"account_id"`
		Confirm   *string `json:"confirm"`
		Reason    *string `json:"reason"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	f := httpx.Fields{}
	var pub uuid.UUID
	if body.AccountID == nil {
		f.Add("account_id", "REQUIRED")
	} else if id, err := uuid.Parse(*body.AccountID); err != nil {
		f.Add("account_id", "INVALID")
	} else {
		pub = id
	}
	if body.Confirm == nil {
		f.Add("confirm", "REQUIRED")
	}
	reason, code := reasonCode(body.Reason)
	if code != "" {
		f.Add("reason", code)
	}
	if err := f.Err(); err != nil {
		return err
	}
	var id int64
	var email *string
	var status string
	err := s.pool.QueryRow(r.Context(), `SELECT id, accurate_user_email, connection_status FROM accurate_accounts
		WHERE public_id = $1`, pub).Scan(&id, &email, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.ErrNotFound()
	}
	if err != nil {
		return err
	}
	if !strings.EqualFold(strings.TrimSpace(*body.Confirm), confirmTarget(email)) {
		return httpx.Fields{"confirm": "MISMATCH"}.Err()
	}
	if status == "DISCONNECTED" {
		return httpx.ErrConflict("akun sudah diputus")
	}
	return s.submit(w, r, admin.ApprovalInput{
		ActionType: "ACCURATE_ACCOUNT_DISCONNECT",
		Payload:    disconnectPayload{AccountID: pub, Reason: reason},
		Summary:    "Putuskan akun Accurate " + confirmTarget(email),
		EntityType: entityAccount, EntityID: &id, MakerNote: &reason,
	})
}

type disconnectExecutor struct{ s *Service }

// Execute menghapus token dan sesi database akun (kredensial), lalu menandai akun DISCONNECTED. Status aktif
// database tidak berubah; sinkron berhenti karena akun tidak terhubung (dokumen 23 A-26.3).
func (e disconnectExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	var p disconnectPayload
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return err
	}
	var id int64
	var status string
	err := tx.QueryRow(ctx, `SELECT id, connection_status FROM accurate_accounts WHERE public_id = $1 FOR UPDATE`, p.AccountID).
		Scan(&id, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.ErrNotFound()
	}
	if err != nil {
		return err
	}
	if status == "DISCONNECTED" {
		return httpx.ErrConflict("akun sudah diputus")
	}
	if _, err := tx.Exec(ctx, `UPDATE accurate_accounts SET connection_status = 'DISCONNECTED', access_token_enc = NULL,
		refresh_token_enc = NULL, token_expires_at = NULL WHERE id = $1`, id); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE accurate_databases SET session_enc = NULL, host_enc = NULL WHERE accurate_account_id = $1`, id)
	if err != nil {
		return err
	}
	return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "SYSTEM", Action: "accurate_account.disconnect",
		EntityType: entityAccount, EntityID: p.AccountID.String(),
		Before: map[string]any{"connection_status": status},
		After: map[string]any{"connection_status": "DISCONNECTED", "reason": p.Reason, "sessions_cleared": tag.RowsAffected(),
			"approval_id": req.PublicID}})
}

func (e disconnectExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	var p disconnectPayload
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	var status string
	var active int
	err := q.QueryRow(ctx, `SELECT a.connection_status, (SELECT count(*) FROM accurate_databases d
		WHERE d.accurate_account_id = a.id AND d.integration_status = 'ACTIVE') FROM accurate_accounts a WHERE a.public_id = $1`,
		p.AccountID).Scan(&status, &active)
	if err != nil {
		return nil, err
	}
	return []admin.DiffItem{
		{Field: "connection_status", Before: status, After: "DISCONNECTED"},
		{Field: "active_databases_stopped", Before: nil, After: active},
	}, nil
}

func accountResolver(ctx context.Context, q db.Q, ids []int64) (map[int64]uuid.UUID, error) {
	out := map[int64]uuid.UUID{}
	rs, err := q.Query(ctx, `SELECT id, public_id FROM accurate_accounts WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	for rs.Next() {
		var id int64
		var pub uuid.UUID
		if err := rs.Scan(&id, &pub); err != nil {
			return nil, err
		}
		out[id] = pub
	}
	return out, rs.Err()
}

// ---- satu akun integrasi (RAL-1) ----

// errAccountMismatch: login Accurate memakai akun lain, padahal masih ada akun integrasi yang belum diputus.
var errAccountMismatch = errors.New("akun Accurate berbeda dari akun integrasi")

// checkSingleAccount dipanggil di transaksi penyimpanan akun. Akun lain yang belum DISCONNECTED dikunci agar dua
// callback bersamaan tidak sama-sama lolos.
func checkSingleAccount(ctx context.Context, tx pgx.Tx, userID string) error {
	rows, err := tx.Query(ctx, `SELECT accurate_user_id FROM accurate_accounts WHERE connection_status <> 'DISCONNECTED'
		FOR UPDATE`)
	if err != nil {
		return err
	}
	others, err := pgx.CollectRows(rows, pgx.RowTo[*string])
	if err != nil {
		return err
	}
	for _, o := range others {
		if o == nil || *o != userID {
			return errAccountMismatch
		}
	}
	return nil
}

// ---- jadwal (RAL-3) ----

func (s *Service) handleSchedule(w http.ResponseWriter, r *http.Request) error {
	v, err := s.databaseParam(r.Context(), s.pool, r)
	if err != nil {
		return err
	}
	var body struct {
		SyncIntervalMinutes *int    `json:"sync_interval_minutes"`
		Reason              *string `json:"reason"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	f := httpx.Fields{}
	if err := s.checkInterval(r.Context(), body.SyncIntervalMinutes, f); err != nil {
		return err
	}
	reason, code := reasonCode(body.Reason)
	if code != "" {
		f.Add("reason", code)
	}
	if err := f.Err(); err != nil {
		return err
	}
	if v.IntegrationStatus != "ACTIVE" {
		return httpx.ErrConflict("database tidak aktif")
	}
	p := admin.PrincipalFrom(r.Context())
	err = db.InTx(r.Context(), s.pool, func(tx pgx.Tx) error {
		var before *int
		if err := tx.QueryRow(r.Context(), `SELECT sync_interval_minutes FROM accurate_databases WHERE id = $1 FOR UPDATE`,
			v.internalID).Scan(&before); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE accurate_databases SET sync_interval_minutes = $2 WHERE id = $1`,
			v.internalID, *body.SyncIntervalMinutes); err != nil {
			return err
		}
		return admin.Audit(r.Context(), tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID,
			Action: "accurate_database.schedule", EntityType: entityDatabase, EntityID: v.ID.String(), DBID: &v.internalID,
			Before: map[string]any{"sync_interval_minutes": before},
			After:  map[string]any{"sync_interval_minutes": *body.SyncIntervalMinutes, "reason": reason}})
	})
	if err != nil {
		return err
	}
	d, err := s.detail(r.Context(), v)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, d, nil)
	return nil
}

// maxIntervalMinutes: batas teknis input (satu minggu), hanya menolak angka yang jelas salah. Batas bawahnya
// adalah pengaturan sync.min_interval_minutes.
const maxIntervalMinutes = 7 * 24 * 60

// checkInterval memeriksa interval sinkron untuk Ubah jadwal (RAL-3) dan aktivasi (IL-8, dokumen 24): batas bawah
// dari sync.min_interval_minutes (kosong → SETTING_REQUIRED), batas atas teknis maxIntervalMinutes.
func (s *Service) checkInterval(ctx context.Context, v *int, f httpx.Fields) error {
	var min int64
	if err := admin.RequireSetting(ctx, s.pool, "sync.min_interval_minutes", &min); err != nil {
		return err
	}
	switch {
	case v == nil:
		f.Add("sync_interval_minutes", "REQUIRED")
	case int64(*v) < min:
		f.Add("sync_interval_minutes", "BELOW_MINIMUM")
	case *v > maxIntervalMinutes:
		f.Add("sync_interval_minutes", "OUT_OF_RANGE")
	}
	return nil
}
