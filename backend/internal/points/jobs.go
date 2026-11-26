package points

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/platform/jobs"
)

// Katalog job mesin poin (dokumen 20 §6). mapping.reassign ada di claim.go (I-4a), points.expiry_reminder di I-6.

// EvaluateArgs: points.evaluate_do. Sengaja tanpa kunci unik River: kunci unik juga menolak job baru saat job
// lama masih berjalan, sehingga revisi yang datang di tengah evaluasi bisa terlewat. Evaluasi ganda aman karena
// target-state dan kunci advisory per DO (§4.6).
type EvaluateArgs struct {
	DeliveryOrderID int64  `json:"delivery_order_id"`
	Reason          string `json:"reason"` // SYNC | INVOICE | RETURN | DELETED | BATCH | SWEEP | ADMIN
}

func (EvaluateArgs) Kind() string { return "points.evaluate_do" }

// EvaluateBatchArgs: points.evaluate_batch. Mode UNEVALUATED = DO yang belum dievaluasi (jeda dibuka);
// ON_HOLD = DO dengan accrual ditahan (database aktif kembali).
type EvaluateBatchArgs struct {
	DatabaseID int64  `json:"database_id" river:"unique"`
	Mode       string `json:"mode" river:"unique"`
	AfterID    int64  `json:"after_id"`
}

func (EvaluateBatchArgs) Kind() string { return "points.evaluate_batch" }

type ActivationSweepArgs struct{}

func (ActivationSweepArgs) Kind() string { return "points.activation_sweep" }

type ExpireLotsArgs struct{}

func (ExpireLotsArgs) Kind() string { return "points.expire_lots" }

type UnclaimedExpireArgs struct{}

func (UnclaimedExpireArgs) Kind() string { return "unclaimed.expire" }

type BalanceReconcileArgs struct{}

func (BalanceReconcileArgs) Kind() string { return "balance.reconcile" }

// Jadwal dan ukuran halaman: konfigurasi teknis (dokumen 20 §6), bukan data bisnis.
const (
	batchPage     = 500
	sweepInterval = 15 * time.Minute
	dailyInterval = 24 * time.Hour
)

// EvaluateOpts dipakai semua pemasuk points.evaluate_do.
func EvaluateOpts(maxAttempts int) *river.InsertOpts {
	return &river.InsertOpts{MaxAttempts: maxAttempts}
}

// Workers mendaftarkan worker mesin poin.
func (s *Service) Workers(w *river.Workers) error {
	for _, add := range []func() error{
		func() error { return river.AddWorkerSafely(w, &evaluateWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &batchWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &sweepWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &expireWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &unclaimedWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &reconcileWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &reassignWorker{s: s}) },
	} {
		if err := add(); err != nil {
			return err
		}
	}
	return nil
}

// Periodic: job berkala mesin poin.
func Periodic() []*river.PeriodicJob {
	every := func(d time.Duration, args river.JobArgs) *river.PeriodicJob {
		return river.NewPeriodicJob(river.PeriodicInterval(d),
			func() (river.JobArgs, *river.InsertOpts) {
				return args, &river.InsertOpts{UniqueOpts: jobs.ActiveUnique}
			}, nil)
	}
	return []*river.PeriodicJob{
		every(sweepInterval, ActivationSweepArgs{}),
		every(dailyInterval, ExpireLotsArgs{}),
		every(dailyInterval, UnclaimedExpireArgs{}),
		every(dailyInterval, BalanceReconcileArgs{}),
	}
}

// Enqueue memasukkan evaluasi DO dalam transaksi pemanggil (tx boleh nil).
func (s *Service) Enqueue(ctx context.Context, tx pgx.Tx, reason string, doIDs ...int64) error {
	if s.jobs == nil {
		return errors.New("antrean job belum dipasang")
	}
	params := make([]river.InsertManyParams, 0, len(doIDs))
	for _, id := range doIDs {
		params = append(params, river.InsertManyParams{Args: EvaluateArgs{DeliveryOrderID: id, Reason: reason},
			InsertOpts: EvaluateOpts(s.MaxAttempts)})
	}
	if len(params) == 0 {
		return nil
	}
	var err error
	if tx != nil {
		_, err = s.jobs.InsertManyTx(ctx, tx, params)
	} else {
		_, err = s.jobs.InsertMany(ctx, params)
	}
	return err
}

type evaluateWorker struct {
	river.WorkerDefaults[EvaluateArgs]
	s *Service
}

func (w *evaluateWorker) Work(ctx context.Context, j *river.Job[EvaluateArgs]) error {
	_, err := w.s.Evaluate(ctx, j.Args.DeliveryOrderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(fmt.Errorf("DO %d tidak ada", j.Args.DeliveryOrderID))
	}
	if err != nil && j.Attempt >= j.MaxAttempts {
		// Percobaan habis → DO masuk Perlu ditinjau (dokumen 20 §6). Accrual tidak diubah.
		if mErr := w.s.markFailed(context.WithoutCancel(ctx), j.Args.DeliveryOrderID, err); mErr != nil {
			slog.Error("gagal menandai DO perlu ditinjau", "do", j.Args.DeliveryOrderID, "err", mErr)
		}
	}
	return err
}

func (s *Service) markFailed(ctx context.Context, doID int64, cause error) error {
	slog.Error("evaluasi DO gagal setelah semua percobaan", "do", doID, "err", cause)
	_, err := s.pool.Exec(ctx, `UPDATE delivery_orders SET processing_status = 'NEEDS_REVIEW', review_reason = $2,
		  review_since = COALESCE(review_since, $3)
		WHERE id = $1 AND processing_status <> 'IGNORED'`, doID, IssueEvaluationFailed, s.now())
	return err
}

type batchWorker struct {
	river.WorkerDefaults[EvaluateBatchArgs]
	s *Service
}

// Work memproses satu halaman lalu mengantrekan halaman berikutnya (bertahap, dokumen 20 §6).
func (w *batchWorker) Work(ctx context.Context, j *river.Job[EvaluateBatchArgs]) error {
	ids, err := w.s.BatchPage(ctx, j.Args.DatabaseID, j.Args.Mode, j.Args.AfterID, batchPage)
	if err != nil || len(ids) == 0 {
		return err
	}
	tx, err := w.s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := w.s.Enqueue(ctx, tx, "BATCH", ids...); err != nil {
		return err
	}
	if len(ids) == batchPage {
		next := j.Args
		next.AfterID = ids[len(ids)-1]
		// Job yang sedang berjalan masih memegang kunci unik; halaman berikutnya memakai kunci tanpa ByState aktif.
		if _, err := w.s.jobs.InsertTx(ctx, tx, next, &river.InsertOpts{}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// BatchPage: DO satu database untuk evaluate_batch, urut id.
func (s *Service) BatchPage(ctx context.Context, dbID int64, mode string, after int64, limit int) ([]int64, error) {
	var sql string
	switch mode {
	case "UNEVALUATED":
		sql = `SELECT id FROM delivery_orders WHERE accurate_database_id = $1 AND last_evaluated_at IS NULL AND id > $2
			ORDER BY id LIMIT $3`
	case "ON_HOLD":
		sql = `SELECT DISTINCT delivery_order_id FROM point_accruals WHERE accurate_database_id = $1 AND state = 'ON_HOLD'
			AND delivery_order_id > $2 ORDER BY delivery_order_id LIMIT $3`
	default:
		return nil, fmt.Errorf("mode batch tidak dikenal: %q", mode)
	}
	rows, err := s.pool.Query(ctx, sql, dbID, after, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

type sweepWorker struct {
	river.WorkerDefaults[ActivationSweepArgs]
	s *Service
}

func (w *sweepWorker) Work(ctx context.Context, _ *river.Job[ActivationSweepArgs]) error {
	ids, err := w.s.DueForActivation(ctx, batchPage)
	if err != nil {
		return err
	}
	return w.s.Enqueue(ctx, nil, "SWEEP", ids...)
}

type expireWorker struct {
	river.WorkerDefaults[ExpireLotsArgs]
	s *Service
}

func (w *expireWorker) Work(ctx context.Context, _ *river.Job[ExpireLotsArgs]) error {
	for {
		n, err := w.s.ExpireDue(ctx, batchPage)
		if err != nil || n < batchPage {
			return err
		}
	}
}

type unclaimedWorker struct {
	river.WorkerDefaults[UnclaimedExpireArgs]
	s *Service
}

func (w *unclaimedWorker) Work(ctx context.Context, _ *river.Job[UnclaimedExpireArgs]) error {
	_, err := w.s.ExpireUnclaimed(ctx)
	return err
}

type reconcileWorker struct {
	river.WorkerDefaults[BalanceReconcileArgs]
	s *Service
}

func (w *reconcileWorker) Work(ctx context.Context, _ *river.Job[BalanceReconcileArgs]) error {
	_, err := w.s.Reconcile(ctx)
	return err
}

// QueueBatch mengantrekan points.evaluate_batch (DO yang belum dievaluasi) untuk satu database dalam transaksi
// pemanggil. Tanpa kunci unik: batch yang sedang berjalan bisa sudah melewati DO yang baru direset, dan
// evaluasi DO idempoten sehingga batch ganda hanya mengulang pekerjaan.
func (s *Service) QueueBatch(ctx context.Context, tx pgx.Tx, dbID int64) error {
	if s.jobs == nil {
		return errors.New("antrean job belum dipasang")
	}
	_, err := s.jobs.InsertTx(ctx, tx, EvaluateBatchArgs{DatabaseID: dbID, Mode: "UNEVALUATED"}, &river.InsertOpts{})
	return err
}
