package integration

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/jobs"
)

// Sinkron ulang satu DO (I3-6, RV-5; dokumen 27 §4.2): ambil ulang DO, faktur yang menunjuknya, dan retur yang
// tertaut (referensi Accurate atau penautan admin) lewat operasi adapter yang sudah ada, dalam satu run MANUAL.
// Retur yang tidak ada lagi di Accurate ditandai deleted_in_source. Evaluasi poin diantrekan seperti sinkron biasa.

type SyncDOArgs struct {
	DeliveryOrderID int64 `json:"delivery_order_id" river:"unique"`
	AdminID         int64 `json:"admin_id"`
}

func (SyncDOArgs) Kind() string { return "accurate.sync_delivery_order" }

// DOSyncBlocked: alasan sinkron per DO tidak bisa dijalankan sekarang (A-04.10). "" = boleh.
func (s *Service) DOSyncBlocked(ctx context.Context, q db.Q, dbID int64) (string, error) {
	var integration, connection, account string
	var failing bool
	err := q.QueryRow(ctx, `SELECT d.integration_status, d.connection_status, a.connection_status,
		  d.last_failed_sync_at IS NOT NULL AND (d.last_success_sync_at IS NULL OR d.last_failed_sync_at > d.last_success_sync_at)
		FROM accurate_databases d JOIN accurate_accounts a ON a.id = d.accurate_account_id WHERE d.id = $1`, dbID).
		Scan(&integration, &connection, &account, &failing)
	if err != nil {
		return "", err
	}
	switch {
	case integration != "ACTIVE":
		return "DATABASE_NOT_ACTIVE", nil
	case account != "CONNECTED":
		return "ACCURATE_DISCONNECTED", nil
	case connection == "SESSION_ERROR" || connection == "LICENSE_EXPIRED" || failing:
		return "SYNC_FAILING", nil
	}
	return "", nil
}

// QueueDOSync mengantrekan sinkron ulang DO dalam transaksi pemanggil. false = job yang sama sudah antre.
func (s *Service) QueueDOSync(ctx context.Context, tx pgx.Tx, doID, adminID int64) (bool, error) {
	res, err := s.jobs.InsertTx(ctx, tx, SyncDOArgs{DeliveryOrderID: doID, AdminID: adminID},
		&river.InsertOpts{MaxAttempts: maxAttempts, UniqueOpts: jobs.ActiveUnique})
	if err != nil {
		return false, err
	}
	return !res.UniqueSkippedAsDuplicate, nil
}

// SyncDeliveryOrder menjalankan sinkron ulang satu DO.
func (s *Service) SyncDeliveryOrder(ctx context.Context, doID, adminID int64) error {
	var dbID, accDO int64
	if err := s.pool.QueryRow(ctx, `SELECT accurate_database_id, accurate_do_id FROM delivery_orders WHERE id = $1`, doID).
		Scan(&dbID, &accDO); err != nil {
		return err
	}
	// Kunci faktur dan retur lebih dulu; kunci DO diambil prepare. Semua kunci bersifat coba-sekali (tanpa menunggu),
	// jadi urutan ini tidak bisa saling mengunci dengan run lain.
	unlockInv, err := s.lockEntity(ctx, dbID, string(accurate.SalesInvoice))
	if err != nil {
		return err
	}
	defer unlockInv()
	unlockRet, err := s.lockEntity(ctx, dbID, string(accurate.SalesReturn))
	if err != nil {
		return err
	}
	defer unlockRet()
	r, c, unlock, err := s.prepare(ctx, dbID, string(accurate.DeliveryOrder), "MANUAL", &adminID, nil, nil)
	if err != nil {
		return err
	}
	defer unlock()
	runErr := s.syncOneDO(ctx, r, &c, doID, accDO)
	if cerr := s.closeRun(ctx, r, "", runErr); cerr != nil {
		return errors.Join(runErr, cerr)
	}
	return runErr
}

func (s *Service) syncOneDO(ctx context.Context, r *run, c *accurate.Conn, doID, accDO int64) error {
	r.counts.fetched++
	if err := s.fetchOne(ctx, r, c, accurate.DeliveryOrder, accDO); err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT i.accurate_invoice_id FROM sales_invoices i
		JOIN sales_invoice_lines l ON l.sales_invoice_id = i.id
		WHERE l.delivery_order_id = $1 AND NOT i.deleted_in_source ORDER BY 1`, doID)
	if err != nil {
		return err
	}
	invoices, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	for _, id := range invoices {
		r.counts.fetched++
		if err := s.fetchOne(ctx, r, c, accurate.SalesInvoice, id); err != nil {
			return err
		}
	}
	rows, err = s.pool.Query(ctx, `SELECT accurate_return_id FROM sales_returns
		WHERE (delivery_order_id = $1 OR linked_delivery_order_id = $1) AND NOT deleted_in_source ORDER BY 1`, doID)
	if err != nil {
		return err
	}
	returns, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	for _, id := range returns {
		r.counts.fetched++
		var f accurate.Fetched[accurate.SalesReturnDoc]
		err := s.call(ctx, r.db, c, func(c accurate.Conn) (err error) {
			f, err = s.ad.GetSalesReturn(ctx, c, id)
			return
		})
		switch {
		case errors.Is(err, accurate.ErrNotFound):
			if err := s.markReturnDeleted(ctx, r, id); err != nil {
				return err
			}
			continue
		case err != nil:
			return err
		}
		if err := s.doc(ctx, r, accurate.SalesReturn, id, f.Raw, func(tx pgx.Tx) (outcome, error) {
			return s.processReturn(ctx, tx, r.db.ID, f)
		}); err != nil {
			return err
		}
	}
	return nil
}

// markReturnDeleted: retur tidak ada lagi di Accurate (RV-5). DO yang ditunjuknya dievaluasi ulang.
func (s *Service) markReturnDeleted(ctx context.Context, r *run, accurateID int64) error {
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var id int64
		var doID *int64
		err := tx.QueryRow(ctx, `UPDATE sales_returns SET deleted_in_source = true, synced_at = $3
			WHERE accurate_database_id = $1 AND accurate_return_id = $2 AND NOT deleted_in_source
			RETURNING id, COALESCE(delivery_order_id, linked_delivery_order_id)`, r.db.ID, accurateID, s.now()).Scan(&id, &doID)
		if errors.Is(err, pgx.ErrNoRows) {
			r.counts.unchanged++
			return nil
		}
		if err != nil {
			return err
		}
		r.counts.updated++
		if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "SYSTEM", Action: "sales_return.deleted_in_source",
			EntityType: "sales_return", EntityID: s.retIDs.UUID(id).String(), DBID: &r.db.ID}); err != nil {
			return err
		}
		return s.queueEvaluation(ctx, tx, r.db.ID, "RETURN", deref64(doID))
	})
}

type syncDOWorker struct {
	river.WorkerDefaults[SyncDOArgs]
	s *Service
}

func (w *syncDOWorker) Work(ctx context.Context, j *river.Job[SyncDOArgs]) error {
	return retryWhenBusy(w.s.SyncDeliveryOrder(ctx, j.Args.DeliveryOrderID, j.Args.AdminID), j.Attempt)
}
