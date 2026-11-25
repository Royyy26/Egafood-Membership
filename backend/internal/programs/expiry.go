package programs

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/jobs"
)

// ExpireApprovalsArgs: programs.expire_approvals (I3b-5, PP-2). Pengajuan aturan yang tanggal berlakunya sudah tiba
// dan pengajuan program yang tanggal berakhirnya sudah lewat dibatalkan sistem (AP-6). Executor juga menolak
// pengajuan seperti itu (RULE_DATE_PASSED), jadi job ini hanya merapikan daftar; selang waktunya tidak memengaruhi poin.
type ExpireApprovalsArgs struct{}

func (ExpireApprovalsArgs) Kind() string { return "programs.expire_approvals" }

const expireInterval = time.Hour

func (s *Service) Workers(w *river.Workers) error {
	return river.AddWorkerSafely(w, &expireWorker{s: s})
}

func Periodic() []*river.PeriodicJob {
	return []*river.PeriodicJob{river.NewPeriodicJob(river.PeriodicInterval(expireInterval),
		func() (river.JobArgs, *river.InsertOpts) {
			return ExpireApprovalsArgs{}, &river.InsertOpts{UniqueOpts: jobs.ActiveUnique}
		}, &river.PeriodicJobOpts{RunOnStart: true})}
}

type expireWorker struct {
	river.WorkerDefaults[ExpireApprovalsArgs]
	s *Service
}

func (w *expireWorker) Work(ctx context.Context, _ *river.Job[ExpireApprovalsArgs]) error {
	_, err := w.s.ExpireApprovals(ctx)
	return err
}

// ExpireApprovals menjalankan pembatalan sekali; mengembalikan jumlah pengajuan yang dibatalkan.
func (s *Service) ExpireApprovals(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, action_type, payload FROM approval_requests WHERE status = 'PENDING'
		AND action_type IN ('POINT_RULE_CHANGE', 'PROGRAM_CHANGE') ORDER BY id`)
	if err != nil {
		return 0, err
	}
	type cand struct {
		id      int64
		at      string
		payload []byte
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (cand, error) {
		var c cand
		return c, r.Scan(&c.id, &c.at, &c.payload)
	})
	if err != nil {
		return 0, err
	}
	today := s.today()
	n := 0
	for _, c := range list {
		due := false
		switch c.at {
		case "POINT_RULE_CHANGE":
			t := dueRule(c.payload)
			due = t != nil && !t.After(today)
		case "PROGRAM_CHANGE":
			t := dueProgramChange(c.payload)
			due = t != nil && t.Before(today)
		}
		if !due {
			continue
		}
		err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
			ok, err := s.adm.CancelBySystem(ctx, tx, c.id, ReasonDatePassed)
			if ok {
				n++
			}
			return err
		})
		if err != nil {
			return n, err
		}
	}
	return n, nil
}
