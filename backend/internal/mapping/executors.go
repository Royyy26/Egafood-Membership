package mapping

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/jobs"
	"egafood-membership/backend/internal/points"
)

type mappingPayload struct {
	MappingID uuid.UUID `json:"mapping_id"`
	Reason    string    `json:"reason"`
}

func (s *Service) payloadMapping(ctx context.Context, q db.Q, req *admin.ApprovalRow, lock bool) (*row, *mappingPayload, error) {
	var p mappingPayload
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, nil, err
	}
	x, err := s.mappingBy(ctx, q, `m.public_id = $1`, lock, p.MappingID)
	return x, &p, err
}

func checkerID(ctx context.Context) (int64, error) {
	p := admin.PrincipalFrom(ctx)
	if p == nil {
		return 0, errors.New("tidak ada principal checker")
	}
	return p.AdminID, nil
}

// claimExecutor: MAPPING_CLAIM_ABOVE_THRESHOLD (RM-2). Saat dieksekusi semua pemeriksaan diulang; poin yang
// diklaim dihitung ulang oleh mapping.reassign, bukan dari payload.
type claimExecutor struct{ s *Service }

func (e claimExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	s := e.s
	x, _, err := s.payloadMapping(ctx, tx, req, true)
	if err != nil {
		return err
	}
	if x.Status != "PENDING_VERIFICATION" {
		return httpx.ErrConflict("status mapping sudah berubah").With("reason", x.Status)
	}
	bl, err := s.blocking(ctx, tx, x)
	if err != nil {
		return err
	}
	if len(bl) > 0 {
		return httpx.ErrConflict("mapping tidak bisa disetujui").With("reason", bl[0])
	}
	cid, err := checkerID(ctx)
	if err != nil {
		return err
	}
	return s.link(ctx, tx, x, cid, req.MakerNote)
}

func (e claimExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	s := e.s
	x, _, err := s.payloadMapping(ctx, q, req, false)
	if err != nil {
		return nil, err
	}
	out := []admin.DiffItem{{Field: "status", Before: x.Status, After: "LINKED"}}
	if x.Status == "PENDING_VERIFICATION" {
		pre, err := points.ClaimPreview(ctx, q, x.DBID, x.CustID, dateOf(s.now()))
		if err != nil {
			return nil, err
		}
		out = append(out, admin.DiffItem{Field: "claimable_points", Before: 0, After: pre.Points},
			admin.DiffItem{Field: "claimable_delivery_orders", Before: 0, After: len(pre.DOIDs)})
	}
	return out, nil
}

// OnReject: pengajuan ditolak checker → mapping tetap di antrean verifikasi dengan catatan di riwayat (I4-6).
func (e claimExecutor) OnReject(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow, note *string) error {
	s := e.s
	x, _, err := s.payloadMapping(ctx, tx, req, true)
	if err != nil {
		var he *httpx.Error
		if errors.As(err, &he) { // mapping sudah tidak terlihat: penolakan tetap tercatat di approval
			return nil
		}
		return err
	}
	cid, err := checkerID(ctx)
	if err != nil {
		return err
	}
	msg := "Klaim di atas ambang ditolak checker"
	if note != nil {
		msg += ": " + *note
	}
	return history(ctx, tx, x.ID, strp(x.Status), x.Status, "ADMIN", &cid, &msg, s.now())
}

// unlinkExecutor: UNMAPPING. Mapping dicabut per tanggal eksekusi (TD-27); accrual yang belum tersedia dilepas
// lewat mapping.reassign RELEASE. Poin yang sudah tersedia tetap milik member (dokumen 02 §B4.4).
type unlinkExecutor struct{ s *Service }

func (e unlinkExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	s := e.s
	x, p, err := s.payloadMapping(ctx, tx, req, true)
	if err != nil {
		return err
	}
	if x.Status != "LINKED" && x.Status != "SUSPENDED" {
		return httpx.ErrConflict("mapping tidak terhubung").With("reason", x.Status)
	}
	cid, err := checkerID(ctx)
	if err != nil {
		return err
	}
	now := s.now()
	if x.LinkedAt != nil && now.Before(*x.LinkedAt) {
		now = *x.LinkedAt
	}
	if _, err := tx.Exec(ctx, `UPDATE membership_customer_mappings SET status = 'UNLINKED', unlinked_at = $2 WHERE id = $1`,
		x.ID, now); err != nil {
		return err
	}
	reason := p.Reason
	if err := history(ctx, tx, x.ID, strp(x.Status), "UNLINKED", "ADMIN", &cid, &reason, now); err != nil {
		return err
	}
	if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &cid, Action: "customer_mapping.unlink",
		EntityType: entityMapping, EntityID: x.PublicID.String(), DBID: &x.DBID, Before: map[string]any{"status": x.Status},
		After: map[string]any{"status": "UNLINKED", "reason": reason, "maker_admin_id": req.MakerID}}); err != nil {
		return err
	}
	return s.pts.QueueReassign(ctx, tx, x.ID, "RELEASE", now)
}

func (e unlinkExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	x, _, err := e.s.payloadMapping(ctx, q, req, false)
	if err != nil {
		return nil, err
	}
	return []admin.DiffItem{{Field: "status", Before: x.Status, After: "UNLINKED"}}, nil
}

// ---- job berkala ----

// DocumentDueArgs: mapping.document_due. Permintaan dokumen yang lewat batas kembali ke antrean dengan penanda
// "Tidak ada balasan" (RM-3).
type DocumentDueArgs struct{}

func (DocumentDueArgs) Kind() string { return "mapping.document_due" }

// UploadsCleanupArgs: uploads.cleanup. Tiket unggah tak terpakai yang sudah lewat masa berlaku dihapus beserta
// file-nya (0010 AP-3).
type UploadsCleanupArgs struct{}

func (UploadsCleanupArgs) Kind() string { return "uploads.cleanup" }

const (
	jobInterval = time.Hour
	jobPage     = 500
)

func (s *Service) Workers(w *river.Workers) error {
	if err := river.AddWorkerSafely(w, &dueWorker{s: s}); err != nil {
		return err
	}
	return river.AddWorkerSafely(w, &cleanupWorker{s: s})
}

func Periodic() []*river.PeriodicJob {
	every := func(args river.JobArgs) *river.PeriodicJob {
		return river.NewPeriodicJob(river.PeriodicInterval(jobInterval),
			func() (river.JobArgs, *river.InsertOpts) {
				return args, &river.InsertOpts{UniqueOpts: jobs.ActiveUnique}
			}, &river.PeriodicJobOpts{RunOnStart: true})
	}
	return []*river.PeriodicJob{every(DocumentDueArgs{}), every(UploadsCleanupArgs{})}
}

type dueWorker struct {
	river.WorkerDefaults[DocumentDueArgs]
	s *Service
}

func (w *dueWorker) Work(ctx context.Context, _ *river.Job[DocumentDueArgs]) error {
	_, err := w.s.ExpireDocumentRequests(ctx)
	return err
}

// ExpireDocumentRequests memindahkan mapping WAITING_MEMBER_DOCUMENT yang lewat batas ke PENDING_VERIFICATION.
func (s *Service) ExpireDocumentRequests(ctx context.Context) (int, error) {
	total := 0
	for {
		n := 0
		err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
			now := s.now()
			rows, err := tx.Query(ctx, `SELECT id, public_id, accurate_database_id FROM membership_customer_mappings
				WHERE status = 'WAITING_MEMBER_DOCUMENT' AND document_due_at <= $1 ORDER BY id LIMIT $2
				FOR UPDATE SKIP LOCKED`, now, jobPage)
			if err != nil {
				return err
			}
			type due struct {
				id   int64
				pub  uuid.UUID
				dbID int64
			}
			list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (due, error) {
				var d due
				return d, r.Scan(&d.id, &d.pub, &d.dbID)
			})
			if err != nil {
				return err
			}
			for _, d := range list {
				if _, err := tx.Exec(ctx, `UPDATE membership_customer_mappings SET status = 'PENDING_VERIFICATION',
					no_response = true WHERE id = $1`, d.id); err != nil {
					return err
				}
				note := "Batas waktu dokumen terlewati"
				if err := history(ctx, tx, d.id, strp("WAITING_MEMBER_DOCUMENT"), "PENDING_VERIFICATION", "SYSTEM", nil, &note, now); err != nil {
					return err
				}
				dbID := d.dbID
				if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "SYSTEM", Action: "customer_mapping.document_overdue",
					EntityType: entityMapping, EntityID: d.pub.String(), DBID: &dbID,
					Before: map[string]any{"status": "WAITING_MEMBER_DOCUMENT"},
					After:  map[string]any{"status": "PENDING_VERIFICATION", "no_response": true}}); err != nil {
					return err
				}
			}
			n = len(list)
			return nil
		})
		total += n
		if err != nil || n < jobPage {
			return total, err
		}
	}
}

type cleanupWorker struct {
	river.WorkerDefaults[UploadsCleanupArgs]
	s *Service
}

func (w *cleanupWorker) Work(ctx context.Context, _ *river.Job[UploadsCleanupArgs]) error {
	_, err := w.s.CleanupUploads(ctx)
	return err
}

// CleanupUploads menghapus tiket kedaluwarsa yang tidak terpakai. File dihapus dulu; baris dihapus hanya bila
// file sudah tidak ada, sehingga kegagalan hapus file diulang pada jadwal berikutnya.
func (s *Service) CleanupUploads(ctx context.Context) (int, error) {
	if s.store == nil {
		return 0, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT id, object_key FROM upload_tickets WHERE consumed_at IS NULL AND expires_at < $1
		ORDER BY id LIMIT $2`, s.now(), jobPage)
	if err != nil {
		return 0, err
	}
	type ticket struct {
		id  int64
		key string
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ticket, error) {
		var t ticket
		return t, r.Scan(&t.id, &t.key)
	})
	if err != nil {
		return 0, err
	}
	n := 0
	for _, t := range list {
		if err := s.store.Delete(t.key); err != nil {
			slog.Warn("gagal menghapus file unggahan kedaluwarsa", "ticket", t.id, "err", err)
			continue
		}
		tag, err := s.pool.Exec(ctx, `DELETE FROM upload_tickets WHERE id = $1 AND consumed_at IS NULL`, t.id)
		if err != nil {
			return n, err
		}
		n += int(tag.RowsAffected())
	}
	return n, nil
}
