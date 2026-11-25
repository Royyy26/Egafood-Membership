package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Payload pengajuan. database_id = public_id agar payload aman ditampilkan di A-29.
type activationPayload struct {
	DatabaseID          uuid.UUID `json:"database_id"`
	SyncIntervalMinutes int       `json:"sync_interval_minutes"`
	BackfillFromDate    string    `json:"backfill_from_date"`
}

type deactivationPayload struct {
	DatabaseID uuid.UUID `json:"database_id"`
	Reason     string    `json:"reason"`
}

type resyncPayload struct {
	DatabaseID uuid.UUID `json:"database_id"`
	From       string    `json:"from"`
	To         string    `json:"to"`
}

const dateLayout = "2006-01-02"

func parseDate(s string) (time.Time, bool) {
	t, err := time.Parse(dateLayout, s)
	return t, err == nil
}

// today: tanggal hari ini di zona waktu bisnis. Zona dari pengaturan belum ada; I-2 memakai zona server.
func (s *Service) today() time.Time {
	n := s.now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

func cleanNote(n *string) (*string, error) {
	if n == nil {
		return nil, nil
	}
	t := strings.TrimSpace(*n)
	if t == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(t) > 500 {
		return nil, httpx.Fields{"note": "TOO_LONG"}.Err()
	}
	return &t, nil
}

// lockDatabase memuat ulang database dalam transaksi dengan kunci baris.
func lockDatabase(ctx context.Context, tx pgx.Tx, pub uuid.UUID) (id int64, alias, integration, discovery, account string, err error) {
	err = tx.QueryRow(ctx, `SELECT d.id, d.alias, d.integration_status, d.discovery_status, a.connection_status
		FROM accurate_databases d JOIN accurate_accounts a ON a.id = d.accurate_account_id
		WHERE d.public_id = $1 FOR UPDATE OF d`, pub).Scan(&id, &alias, &integration, &discovery, &account)
	if errors.Is(err, pgx.ErrNoRows) {
		err = httpx.ErrNotFound()
	}
	return
}

func (s *Service) submit(w http.ResponseWriter, r *http.Request, in admin.ApprovalInput) error {
	p := admin.PrincipalFrom(r.Context())
	in.IdempotencyKey = r.Header.Get("Idempotency-Key")
	return db.InTx(r.Context(), s.pool, func(tx pgx.Tx) error {
		row, _, err := s.adm.CreateApproval(r.Context(), tx, p, in)
		if err != nil {
			return err
		}
		v, err := s.adm.ApprovalView(r.Context(), tx, p, row)
		if err != nil {
			return err
		}
		httpx.Data(w, 202, v, nil)
		return nil
	})
}

// ---- aktivasi (RDB-2, tahap 1 dokumen 15) ----

func (s *Service) handleActivate(w http.ResponseWriter, r *http.Request) error {
	v, err := s.databaseParam(r.Context(), s.pool, r)
	if err != nil {
		return err
	}
	var body struct {
		SyncIntervalMinutes *int    `json:"sync_interval_minutes"`
		BackfillFromDate    *string `json:"backfill_from_date"`
		Note                *string `json:"note"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	f := httpx.Fields{}
	if err := s.checkInterval(r.Context(), body.SyncIntervalMinutes, f); err != nil {
		return err
	}
	if body.BackfillFromDate == nil {
		f.Add("backfill_from_date", "REQUIRED")
	} else if d, ok := parseDate(*body.BackfillFromDate); !ok {
		f.Add("backfill_from_date", "INVALID_FORMAT")
	} else if d.After(s.today()) {
		f.Add("backfill_from_date", "IN_FUTURE")
	}
	note, err := cleanNote(body.Note)
	if err != nil {
		return err
	}
	if err := f.Err(); err != nil {
		return err
	}
	if err := activationAllowed(v.IntegrationStatus, v.DiscoveryStatus, v.accountStatus); err != nil {
		return err
	}
	return s.submit(w, r, admin.ApprovalInput{
		ActionType: "DATABASE_ACTIVATION",
		Payload: activationPayload{DatabaseID: v.ID, SyncIntervalMinutes: *body.SyncIntervalMinutes,
			BackfillFromDate: *body.BackfillFromDate},
		Summary:    "Aktifkan sinkron " + v.Name,
		EntityType: entityDatabase, EntityID: &v.internalID, DBID: &v.internalID, MakerNote: note,
	})
}

func activationAllowed(integration, discovery, account string) error {
	switch {
	case integration == "ACTIVE":
		return httpx.ErrConflict("database sudah aktif")
	case discovery != "DISCOVERED":
		return httpx.ErrConflict("database tidak lagi muncul di daftar Accurate")
	case account != "CONNECTED":
		return httpx.E(409, "ACCURATE_DISCONNECTED", "akun Accurate tidak terhubung")
	}
	return nil
}

type activationExecutor struct{ s *Service }

func (e activationExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	var p activationPayload
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return err
	}
	id, _, integration, discovery, account, err := lockDatabase(ctx, tx, p.DatabaseID)
	if err != nil {
		return err
	}
	if err := activationAllowed(integration, discovery, account); err != nil {
		return err
	}
	from, ok := parseDate(p.BackfillFromDate)
	if !ok {
		return fmt.Errorf("payload aktivasi rusak: %q", p.BackfillFromDate)
	}
	// Tahap 1 hanya menyalakan sinkron. Poin tetap PAUSED (NOT_ACTIVATED) sampai tahap 2 (produk program dan
	// tanggal mulai, I-3).
	if _, err := tx.Exec(ctx, `
		UPDATE accurate_databases SET integration_status = 'ACTIVE', sync_interval_minutes = $2, backfill_from_date = $3,
		  activated_at = $4, activated_by_admin_id = $5, deactivated_at = NULL
		WHERE id = $1`, id, p.SyncIntervalMinutes, from, e.s.now(), req.MakerID); err != nil {
		return err
	}
	if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "SYSTEM", Action: "accurate_database.activate",
		EntityType: entityDatabase, EntityID: p.DatabaseID.String(), DBID: &id,
		Before: map[string]any{"integration_status": integration},
		After: map[string]any{"integration_status": "ACTIVE", "sync_interval_minutes": p.SyncIntervalMinutes,
			"backfill_from_date": p.BackfillFromDate, "approval_id": req.PublicID}}); err != nil {
		return err
	}
	for _, ent := range accurate.Entities {
		if err := e.s.insertJob(ctx, tx, SyncArgs{DatabaseID: id, Entity: string(ent), Trigger: "SCHEDULED"},
			syncOpts); err != nil {
			return err
		}
	}
	return e.s.insertJob(ctx, tx, ResyncRangeArgs{DatabaseID: id, From: p.BackfillFromDate,
		To: e.s.today().Format(dateLayout), Trigger: "BACKFILL", AdminID: &req.MakerID}, syncOpts)
}

func (e activationExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	var p activationPayload
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	var integration string
	var interval *int
	var backfill *string
	err := q.QueryRow(ctx, `SELECT integration_status, sync_interval_minutes, to_char(backfill_from_date, 'YYYY-MM-DD')
		FROM accurate_databases WHERE public_id = $1`, p.DatabaseID).Scan(&integration, &interval, &backfill)
	if err != nil {
		return nil, err
	}
	return []admin.DiffItem{
		{Field: "integration_status", Before: integration, After: "ACTIVE"},
		{Field: "sync_interval_minutes", Before: interval, After: p.SyncIntervalMinutes},
		{Field: "backfill_from_date", Before: backfill, After: p.BackfillFromDate},
	}, nil
}

// ---- nonaktifkan (RDB-2, RDB-5) ----

func (s *Service) handleDeactivate(w http.ResponseWriter, r *http.Request) error {
	v, err := s.databaseParam(r.Context(), s.pool, r)
	if err != nil {
		return err
	}
	var body struct {
		Reason *string `json:"reason"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	reason := ""
	if body.Reason != nil {
		reason = strings.TrimSpace(*body.Reason)
	}
	switch n := utf8.RuneCountInString(reason); {
	case body.Reason == nil:
		return httpx.Fields{"reason": "REQUIRED"}.Err()
	case n < 5:
		return httpx.Fields{"reason": "TOO_SHORT"}.Err()
	case n > 500:
		return httpx.Fields{"reason": "TOO_LONG"}.Err()
	}
	if v.IntegrationStatus != "ACTIVE" {
		return httpx.ErrConflict("database tidak aktif")
	}
	return s.submit(w, r, admin.ApprovalInput{
		ActionType: "DATABASE_DEACTIVATION",
		Payload:    deactivationPayload{DatabaseID: v.ID, Reason: reason},
		Summary:    "Nonaktifkan integrasi " + v.Name,
		EntityType: entityDatabase, EntityID: &v.internalID, DBID: &v.internalID, MakerNote: &reason,
	})
}

type deactivationExecutor struct{ s *Service }

func (e deactivationExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	var p deactivationPayload
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return err
	}
	id, _, integration, _, _, err := lockDatabase(ctx, tx, p.DatabaseID)
	if err != nil {
		return err
	}
	if integration != "ACTIVE" {
		return httpx.ErrConflict("database tidak aktif")
	}
	if _, err := tx.Exec(ctx, `
		UPDATE accurate_databases SET integration_status = 'DEACTIVATED', deactivated_at = $2,
		  point_processing_status = 'PAUSED', point_processing_pause_reason = 'DEACTIVATED'
		WHERE id = $1`, id, e.s.now()); err != nil {
		return err
	}
	// RDB-5: poin tertunda database ini ditahan. Pengaruhnya pada saldo dan evaluasi ulang ditangani mesin poin (I-3).
	tag, err := tx.Exec(ctx, `UPDATE point_accruals SET state = 'ON_HOLD', hold_reason = 'DATABASE_DEACTIVATED',
		  activation_eligible_since = NULL
		WHERE accurate_database_id = $1 AND state = 'PENDING'`, id)
	if err != nil {
		return err
	}
	return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "SYSTEM", Action: "accurate_database.deactivate",
		EntityType: entityDatabase, EntityID: p.DatabaseID.String(), DBID: &id,
		Before: map[string]any{"integration_status": integration},
		After: map[string]any{"integration_status": "DEACTIVATED", "reason": p.Reason,
			"accruals_on_hold": tag.RowsAffected(), "approval_id": req.PublicID}})
}

func (e deactivationExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	var p deactivationPayload
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	var integration, processing string
	err := q.QueryRow(ctx, `SELECT integration_status, point_processing_status FROM accurate_databases WHERE public_id = $1`,
		p.DatabaseID).Scan(&integration, &processing)
	if err != nil {
		return nil, err
	}
	return []admin.DiffItem{
		{Field: "integration_status", Before: integration, After: "DEACTIVATED"},
		{Field: "point_processing_status", Before: processing, After: "PAUSED"},
	}, nil
}

// ---- sinkron ulang rentang (RDB-2, dokumen 20 §5.5) ----

func (s *Service) handleResyncRange(w http.ResponseWriter, r *http.Request) error {
	v, err := s.databaseParam(r.Context(), s.pool, r)
	if err != nil {
		return err
	}
	var body struct {
		From *string `json:"from"`
		To   *string `json:"to"`
		Note *string `json:"note"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	f := httpx.Fields{}
	var from, to time.Time
	var ok bool
	if body.From == nil {
		f.Add("from", "REQUIRED")
	} else if from, ok = parseDate(*body.From); !ok {
		f.Add("from", "INVALID_FORMAT")
	}
	if body.To == nil {
		f.Add("to", "REQUIRED")
	} else if to, ok = parseDate(*body.To); !ok {
		f.Add("to", "INVALID_FORMAT")
	} else if to.After(s.today()) {
		f.Add("to", "IN_FUTURE")
	}
	if len(f) == 0 && from.After(to) {
		f.Add("to", "BEFORE_FROM")
	}
	note, err := cleanNote(body.Note)
	if err != nil {
		return err
	}
	if err := f.Err(); err != nil {
		return err
	}
	if v.IntegrationStatus != "ACTIVE" {
		return httpx.ErrConflict("database tidak aktif")
	}
	return s.submit(w, r, admin.ApprovalInput{
		ActionType: "DATABASE_RESYNC_RANGE",
		Payload:    resyncPayload{DatabaseID: v.ID, From: *body.From, To: *body.To},
		Summary:    fmt.Sprintf("Sinkron ulang %s, %s s.d. %s", v.Name, *body.From, *body.To),
		EntityType: entityDatabase, EntityID: &v.internalID, DBID: &v.internalID, MakerNote: note,
	})
}

type resyncExecutor struct{ s *Service }

func (e resyncExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	var p resyncPayload
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return err
	}
	id, _, integration, _, _, err := lockDatabase(ctx, tx, p.DatabaseID)
	if err != nil {
		return err
	}
	if integration != "ACTIVE" {
		return httpx.ErrConflict("database tidak aktif")
	}
	if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "SYSTEM", Action: "accurate_database.resync_range",
		EntityType: entityDatabase, EntityID: p.DatabaseID.String(), DBID: &id,
		After: map[string]any{"from": p.From, "to": p.To, "approval_id": req.PublicID}}); err != nil {
		return err
	}
	return e.s.insertJob(ctx, tx, ResyncRangeArgs{DatabaseID: id, From: p.From, To: p.To, Trigger: "RESYNC_RANGE",
		AdminID: &req.MakerID}, syncOpts)
}

func (e resyncExecutor) Diff(_ context.Context, _ db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	var p resyncPayload
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, err
	}
	return []admin.DiffItem{{Field: "range", Before: nil, After: map[string]string{"from": p.From, "to": p.To}}}, nil
}
