package transactions

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/points"
)

// Executor maker-checker I-3b1. Execute memvalidasi ulang terhadap data terkini; kondisi yang berubah sejak
// pengajuan → 409 STATE_CONFLICT dan seluruh persetujuan dibatalkan (dokumen 17 §8.3).

func decodePayload(req *admin.ApprovalRow, v any) error {
	return json.Unmarshal(req.Payload, v)
}

func lockDORow(ctx context.Context, tx pgx.Tx, id int64) (*doRef, error) {
	d := &doRef{}
	err := tx.QueryRow(ctx, `SELECT id, public_id, accurate_database_id, do_number, processing_status
		FROM delivery_orders WHERE id = $1 FOR UPDATE`, id).Scan(&d.ID, &d.PublicID, &d.DBID, &d.Number, &d.Processing)
	return d, err
}

// ---- DO_POINT_ADJUSTMENT ----

type adjustmentExecutor struct{ s *Service }

func (e adjustmentExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	var pl adjustPayload
	if err := decodePayload(req, &pl); err != nil {
		return err
	}
	if req.EntityID == nil {
		return errors.New("DO_POINT_ADJUSTMENT tanpa entity_id")
	}
	ref, err := lockDORow(ctx, tx, *req.EntityID)
	if err != nil {
		return err
	}
	// Pengajuan ini sendiri berstatus PENDING; pengecekan pengajuan lain tidak relevan di sini.
	blocked, bucket, err := e.s.adjustBlock(ctx, tx, ref, nil)
	if err != nil {
		return err
	}
	if blocked != "" {
		return httpx.ErrConflict("Faktur tidak lagi bisa di-adjust: " + blocked)
	}
	if bucket != pl.Bucket {
		return httpx.ErrConflict("status poin faktur berubah sejak pengajuan")
	}
	posted, err := points.AccrualOf(ctx, tx, ref.ID)
	if err != nil {
		return err
	}
	var member uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT public_id FROM memberships WHERE id = $1`, *posted.MembershipID).Scan(&member); err != nil {
		return err
	}
	if member.String() != pl.MembershipID {
		return httpx.ErrConflict("pemilik poin faktur berubah sejak pengajuan")
	}
	err = e.s.pts.PostManualAdjustment(ctx, tx, points.ManualAdjustment{ApprovalID: req.ID, MakerID: req.MakerID,
		MembershipID: *posted.MembershipID, DOID: ref.ID, DBID: ref.DBID, ProgramID: posted.ProgramID, Points: pl.Points,
		Reason: adjustReason(pl)})
	if errors.Is(err, points.ErrInsufficientBalance) {
		bal, berr := points.MemberBalance(ctx, tx, *posted.MembershipID)
		if berr != nil {
			return berr
		}
		return insufficient(bal.Available) // I3-7: dicek lagi saat eksekusi
	}
	return err
}

// adjustReason: teks ledger. Kode alasan dari tabel reason_codes, catatan dari maker.
func adjustReason(pl adjustPayload) string {
	if pl.Note == "" {
		return pl.ReasonCode
	}
	return pl.ReasonCode + ": " + pl.Note
}

func (e adjustmentExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	var pl adjustPayload
	if err := decodePayload(req, &pl); err != nil || req.EntityID == nil {
		return nil, err
	}
	posted, err := points.AccrualOf(ctx, q, *req.EntityID)
	if err != nil || posted == nil || posted.MembershipID == nil {
		return nil, err
	}
	bal, err := points.MemberBalance(ctx, q, *posted.MembershipID)
	if err != nil {
		return nil, err
	}
	var manual int64
	if err := q.QueryRow(ctx, `SELECT COALESCE(sum(points), 0) FROM point_ledger WHERE delivery_order_id = $1
		AND source_type = 'MANUAL_ADJUSTMENT'`, *req.EntityID).Scan(&manual); err != nil {
		return nil, err
	}
	return []admin.DiffItem{
		{Field: "member_available_points", Before: bal.Available, After: bal.Available + pl.Points},
		{Field: "do_manual_adjustment_points", Before: manual, After: manual + pl.Points},
	}, nil
}

// ---- DO_REVIEW_IGNORE (RV-2) ----

type ignoreExecutor struct{ s *Service }

func (e ignoreExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	var pl ignorePayload
	if err := decodePayload(req, &pl); err != nil {
		return err
	}
	if req.EntityID == nil {
		return errors.New("DO_REVIEW_IGNORE tanpa entity_id")
	}
	ref, err := lockDORow(ctx, tx, *req.EntityID)
	if err != nil {
		return err
	}
	if ref.Processing != "NEEDS_REVIEW" {
		return httpx.ErrConflict("Faktur tidak lagi berstatus Perlu ditinjau")
	}
	return e.s.ignoreDO(ctx, tx, ref.ID, req.MakerID, pl.Reason, ref.PublicID.String(), ref.DBID, &req.ID)
}

func (e ignoreExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	if req.EntityID == nil {
		return nil, nil
	}
	var status string
	var reason *string
	if err := q.QueryRow(ctx, `SELECT processing_status, review_reason FROM delivery_orders WHERE id = $1`,
		*req.EntityID).Scan(&status, &reason); err != nil {
		return nil, err
	}
	posted, err := points.AccrualOf(ctx, q, *req.EntityID)
	if err != nil {
		return nil, err
	}
	frozen := posted.Effective()
	return []admin.DiffItem{
		{Field: "processing_status", Before: status, After: "IGNORED"},
		{Field: "review_reason", Before: reason, After: nil},
		{Field: "frozen_points", Before: frozen, After: frozen},
	}, nil
}

// ---- RETURN_LINK (RV-3) ----

type linkExecutor struct{ s *Service }

func (e linkExecutor) load(ctx context.Context, q db.Q, req *admin.ApprovalRow, lock bool) (*returnRef, *linkPayload, error) {
	var pl linkPayload
	if err := decodePayload(req, &pl); err != nil {
		return nil, nil, err
	}
	if req.EntityID == nil {
		return nil, nil, errors.New("RETURN_LINK tanpa entity_id")
	}
	sql := `SELECT id, accurate_database_id, return_number, trans_date, accurate_customer_id, delivery_order_id,
		linked_delivery_order_id, review_status, deleted_in_source FROM sales_returns WHERE id = $1`
	if lock {
		sql += ` FOR UPDATE`
	}
	v := &returnRef{PublicID: e.s.retIDs.UUID(*req.EntityID)}
	err := q.QueryRow(ctx, sql, *req.EntityID).Scan(&v.ID, &v.DBID, &v.Number, &v.TransDate, &v.CustomerID, &v.DOID,
		&v.LinkedDO, &v.Status, &v.Deleted)
	return v, &pl, err
}

func (e linkExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	ret, pl, err := e.load(ctx, tx, req, true)
	if err != nil {
		return err
	}
	if ret.Status != "PENDING_REVIEW" || ret.Deleted || ret.DOID != nil {
		return httpx.ErrConflict("retur tidak lagi menunggu peninjauan")
	}
	doPub, err := uuid.Parse(pl.DeliveryOrderID)
	if err != nil {
		return err
	}
	doID, err := e.s.candidateDO(ctx, tx, ret, doPub)
	if err != nil {
		return httpx.ErrConflict("Faktur tidak lagi menjadi kandidat retur ini")
	}
	if _, err := lockDORow(ctx, tx, doID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE sales_returns SET linked_delivery_order_id = $2, review_status = 'REVIEWED',
		reviewed_by_admin_id = $3, reviewed_at = $4, review_note = $5, review_since = NULL WHERE id = $1`,
		ret.ID, doID, req.MakerID, e.s.now(), pl.Note); err != nil {
		return err
	}
	if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &req.MakerID, Action: "sales_return.link",
		EntityType: entityReturn, EntityID: ret.PublicID.String(), DBID: &ret.DBID,
		Before: map[string]any{"review_status": "PENDING_REVIEW"},
		After: map[string]any{"review_status": "REVIEWED", "delivery_order_id": pl.DeliveryOrderID,
			"approval_request_id": req.ID}}); err != nil {
		return err
	}
	return e.s.requeue(ctx, tx, ret.DBID, "RETURN", doID)
}

func (e linkExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	ret, pl, err := e.load(ctx, q, req, false)
	if err != nil {
		return nil, err
	}
	doPub, err := uuid.Parse(pl.DeliveryOrderID)
	if err != nil {
		return nil, err
	}
	var doID int64
	var doNo string
	if err := q.QueryRow(ctx, `SELECT id, do_number FROM delivery_orders WHERE public_id = $1`, doPub).Scan(&doID, &doNo); err != nil {
		return nil, err
	}
	out := []admin.DiffItem{{Field: "delivery_order", Before: nil, After: doNo}}
	if ret.Status == "PENDING_REVIEW" && ret.DOID == nil {
		im, err := e.s.linkImpact(ctx, ret.ID, doID)
		if err != nil {
			return nil, err
		}
		out = append(out, admin.DiffItem{Field: "do_target_points", Before: im.EnginePosted, After: im.TargetAfter})
		if im.AvailableBefore != nil {
			out = append(out, admin.DiffItem{Field: "member_available_points", Before: *im.AvailableBefore,
				After: *im.AvailableAfter})
		}
	}
	return out, nil
}
