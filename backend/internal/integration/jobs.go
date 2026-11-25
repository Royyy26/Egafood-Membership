package integration

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/jobs"
)

// Katalog job Accurate (dokumen 20 §6). Tag river:"unique" membatasi kunci unik pada kolom itu saja.

type DiscoverArgs struct {
	AccountID int64 `json:"account_id" river:"unique"`
}

func (DiscoverArgs) Kind() string { return "accurate.discover" }

type SyncArgs struct {
	DatabaseID int64  `json:"database_id" river:"unique"`
	Entity     string `json:"entity" river:"unique"`
	Trigger    string `json:"trigger"` // SCHEDULED | MANUAL
	AdminID    *int64 `json:"admin_id,omitempty"`
}

func (SyncArgs) Kind() string { return "accurate.sync" }

type ResyncRangeArgs struct {
	DatabaseID int64  `json:"database_id" river:"unique"`
	From       string `json:"from"`
	To         string `json:"to"`
	Trigger    string `json:"trigger"` // BACKFILL | RESYNC_RANGE
	AdminID    *int64 `json:"admin_id,omitempty"`
}

func (ResyncRangeArgs) Kind() string { return "accurate.resync_range" }

type ReconcileArgs struct {
	DatabaseID int64  `json:"database_id" river:"unique"`
	Layer      string `json:"layer" river:"unique"` // DAILY | FULL
}

func (ReconcileArgs) Kind() string { return "accurate.reconcile_deleted" }

type DispatchArgs struct{}

func (DispatchArgs) Kind() string { return "accurate.sync_dispatch" }

type ReconcileDispatchArgs struct{}

func (ReconcileDispatchArgs) Kind() string { return "accurate.reconcile_dispatch" }

type TokenRefreshArgs struct{}

func (TokenRefreshArgs) Kind() string { return "accurate.token_refresh" }

// Jadwal teknis (dokumen 20 §6: konfigurasi teknis, bukan data bisnis).
const (
	itemInterval       = 24 * time.Hour // item sekali sehari (§5.1)
	tokenRefreshBefore = 3 * 24 * time.Hour
	maxAttempts        = 5
)

var syncOpts = &river.InsertOpts{MaxAttempts: maxAttempts, UniqueOpts: jobs.ActiveUnique}

// busyRetry: jeda bila entitas DO sedang dikerjakan proses lain (job yang tidak boleh hilang).
const busyRetry = 5 * time.Second

func retryWhenBusy(err error, attempt int) error {
	if errors.Is(err, errBusy) {
		return river.JobSnooze(busyRetry + time.Duration(rand.Int64N(int64(busyRetry))))
	}
	return result(err, attempt)
}

// Workers mendaftarkan semua worker integrasi.
func (s *Service) Workers(w *river.Workers) error {
	for _, add := range []func() error{
		func() error { return river.AddWorkerSafely(w, &discoverWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &syncWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &resyncWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &reconcileWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &dispatchWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &syncDOWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &reconcileDispatchWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &tokenRefreshWorker{s: s}) },
		func() error { return river.AddWorkerSafely(w, &retryDocWorker{s: s}) },
	} {
		if err := add(); err != nil {
			return err
		}
	}
	return nil
}

// Periodic: job berkala. River menjalankannya hanya di proses pemimpin.
func Periodic() []*river.PeriodicJob {
	every := func(d time.Duration, args river.JobArgs) *river.PeriodicJob {
		return river.NewPeriodicJob(river.PeriodicInterval(d),
			func() (river.JobArgs, *river.InsertOpts) {
				return args, &river.InsertOpts{UniqueOpts: jobs.ActiveUnique}
			},
			&river.PeriodicJobOpts{RunOnStart: true})
	}
	return []*river.PeriodicJob{
		every(time.Minute, DispatchArgs{}),
		every(24*time.Hour, ReconcileDispatchArgs{}),
		every(24*time.Hour, TokenRefreshArgs{}),
	}
}

// result memetakan error ke tindakan job (dokumen 20 §5.7).
func result(err error, attempt int) error {
	var he *httpx.Error
	switch {
	case err == nil, errors.Is(err, errSkip), errors.Is(err, errBusy):
		return nil
	case errors.Is(err, accurate.ErrRateLimited):
		// Tidak dihitung sebagai gagal; backoff eksponensial dengan jitter.
		d := time.Duration(15<<min(attempt, 6)) * time.Second
		return river.JobSnooze(d + time.Duration(rand.Int64N(int64(d/2+1))))
	case errors.Is(err, errAccountDisconnected), errors.Is(err, accurate.ErrAuth), errors.Is(err, accurate.ErrScope),
		errors.Is(err, accurate.ErrLicense), errors.Is(err, pgx.ErrNoRows):
		return river.JobCancel(err)
	case errors.As(err, &he) && he.Code == "SETTING_REQUIRED":
		// Admin harus mengisi pengaturan; jadwal berikutnya akan mencoba lagi.
		return river.JobCancel(err)
	}
	return err // sementara, sesi, dan lain-lain: retry River sampai MaxAttempts
}

type discoverWorker struct {
	river.WorkerDefaults[DiscoverArgs]
	s *Service
}

func (w *discoverWorker) Work(ctx context.Context, j *river.Job[DiscoverArgs]) error {
	_, err := w.s.discover(ctx, j.Args.AccountID, nil)
	return result(err, j.Attempt)
}

type syncWorker struct {
	river.WorkerDefaults[SyncArgs]
	s *Service
}

func (w *syncWorker) Work(ctx context.Context, j *river.Job[SyncArgs]) error {
	e := accurate.Entity(j.Args.Entity)
	if !e.Valid() {
		return river.JobCancel(errors.New("entitas tidak dikenal: " + j.Args.Entity))
	}
	return result(w.s.SyncEntity(ctx, j.Args.DatabaseID, e, j.Args.Trigger, j.Args.AdminID), j.Attempt)
}

type resyncWorker struct {
	river.WorkerDefaults[ResyncRangeArgs]
	s *Service
}

func (w *resyncWorker) Work(ctx context.Context, j *river.Job[ResyncRangeArgs]) error {
	from, ok1 := parseDate(j.Args.From)
	to, ok2 := parseDate(j.Args.To)
	if !ok1 || !ok2 {
		return river.JobCancel(errors.New("rentang tanggal rusak"))
	}
	return retryWhenBusy(w.s.SyncRange(ctx, j.Args.DatabaseID, from, to, j.Args.Trigger, j.Args.AdminID), j.Attempt)
}

type reconcileWorker struct {
	river.WorkerDefaults[ReconcileArgs]
	s *Service
}

func (w *reconcileWorker) Work(ctx context.Context, j *river.Job[ReconcileArgs]) error {
	key := "sync.reconcile_window_days"
	if j.Args.Layer == "FULL" {
		key = "sync.full_reconcile_window_days"
	}
	var days int
	if err := admin.RequireSetting(ctx, w.s.pool, key, &days); err != nil {
		return result(err, j.Attempt)
	}
	return retryWhenBusy(w.s.Reconcile(ctx, j.Args.DatabaseID, days), j.Attempt)
}

// dispatchWorker mengantrekan entitas yang jadwalnya tiba (§5.1): DO, faktur, retur, customer mengikuti
// sync_interval_minutes; item sekali sehari. Database dengan akun terputus atau lisensi habis tidak diantrekan.
type dispatchWorker struct {
	river.WorkerDefaults[DispatchArgs]
	s *Service
}

func (w *dispatchWorker) Work(ctx context.Context, _ *river.Job[DispatchArgs]) error {
	n, err := w.s.Dispatch(ctx)
	if n > 0 {
		slog.InfoContext(ctx, "sinkron terjadwal diantrekan", "jumlah", n)
	}
	return err
}

func (s *Service) Dispatch(ctx context.Context) (int, error) {
	ents := make([]string, len(accurate.Entities))
	for i, e := range accurate.Entities {
		ents[i] = string(e)
	}
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, e.entity, d.sync_interval_minutes,
		       (SELECT max(r.started_at) FROM sync_runs r WHERE r.accurate_database_id = d.id AND r.entity = e.entity
		          AND r.trigger_type = 'SCHEDULED')
		FROM accurate_databases d JOIN accurate_accounts a ON a.id = d.accurate_account_id
		CROSS JOIN unnest($1::text[]) AS e(entity)
		WHERE d.integration_status = 'ACTIVE' AND a.connection_status = 'CONNECTED'
		  AND d.connection_status <> 'LICENSE_EXPIRED' AND d.discovery_status = 'DISCOVERED'`, ents)
	if err != nil {
		return 0, err
	}
	type due struct {
		db     int64
		entity string
	}
	var list []due
	now := s.now()
	for rows.Next() {
		var d due
		var interval int
		var last *time.Time
		if err := rows.Scan(&d.db, &d.entity, &interval, &last); err != nil {
			rows.Close()
			return 0, err
		}
		every := time.Duration(interval) * time.Minute
		if d.entity == string(accurate.Item) {
			every = itemInterval
		}
		if last == nil || !now.Before(last.Add(every)) {
			list = append(list, d)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for _, d := range list {
		res, err := s.jobs.Insert(ctx, SyncArgs{DatabaseID: d.db, Entity: d.entity, Trigger: "SCHEDULED"}, syncOpts)
		if err != nil {
			return n, err
		}
		if !res.UniqueSkippedAsDuplicate {
			n++
		}
	}
	return n, nil
}

type reconcileDispatchWorker struct {
	river.WorkerDefaults[ReconcileDispatchArgs]
	s *Service
}

// Harian untuk semua database aktif; lapis penuh bila rekonsiliasi penuh terakhir lebih lama dari
// sync.full_reconcile_interval_days (dokumen 20 §5.4).
func (w *reconcileDispatchWorker) Work(ctx context.Context, _ *river.Job[ReconcileDispatchArgs]) error {
	var fullWindow, fullEvery int
	errW := admin.RequireSetting(ctx, w.s.pool, "sync.full_reconcile_window_days", &fullWindow)
	errE := admin.RequireSetting(ctx, w.s.pool, "sync.full_reconcile_interval_days", &fullEvery)
	rows, err := w.s.pool.Query(ctx, `
		SELECT d.id, (SELECT max(r.started_at) FROM sync_runs r WHERE r.accurate_database_id = d.id
		                AND r.entity = 'RECONCILE_DELIVERY_ORDER' AND r.status IN ('SUCCEEDED', 'PARTIAL')
		                AND r.range_to - r.range_from + 1 >= $1)
		FROM accurate_databases d JOIN accurate_accounts a ON a.id = d.accurate_account_id
		WHERE d.integration_status = 'ACTIVE' AND a.connection_status = 'CONNECTED'
		  AND d.connection_status <> 'LICENSE_EXPIRED'`, fullWindow)
	if err != nil {
		return err
	}
	type item struct {
		id   int64
		last *time.Time
	}
	var list []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.last); err != nil {
			rows.Close()
			return err
		}
		list = append(list, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	opts := &river.InsertOpts{MaxAttempts: maxAttempts, UniqueOpts: jobs.ActiveUnique}
	for _, it := range list {
		if _, err := w.s.jobs.Insert(ctx, ReconcileArgs{DatabaseID: it.id, Layer: "DAILY"}, opts); err != nil {
			return err
		}
		if errW == nil && errE == nil && (it.last == nil || w.s.now().Sub(*it.last) >= time.Duration(fullEvery)*24*time.Hour) {
			if _, err := w.s.jobs.Insert(ctx, ReconcileArgs{DatabaseID: it.id, Layer: "FULL"}, opts); err != nil {
				return err
			}
		}
	}
	return nil
}

type tokenRefreshWorker struct {
	river.WorkerDefaults[TokenRefreshArgs]
	s *Service
}

// Token yang akan habis diperbarui. Kegagalan satu akun tidak menghentikan akun lain.
func (w *tokenRefreshWorker) Work(ctx context.Context, _ *river.Job[TokenRefreshArgs]) error {
	rows, err := w.s.pool.Query(ctx, `SELECT id FROM accurate_accounts WHERE connection_status = 'CONNECTED'
		AND token_expires_at IS NOT NULL AND token_expires_at < $1`, w.s.now().Add(tokenRefreshBefore))
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := w.s.refreshToken(ctx, id); err != nil {
			slog.WarnContext(ctx, "perbarui token Accurate gagal", "akun", id, "kode", accurate.Code(err))
			if errors.Is(err, accurate.ErrAuth) || errors.Is(err, accurate.ErrScope) {
				w.s.markAccountError(ctx, id, err)
			}
		}
	}
	return nil
}
