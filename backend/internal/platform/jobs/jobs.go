// Package jobs membungkus River, antrean job di PostgreSQL (dokumen 17 §4, dokumen 20 §6).
//
// Tabel River dibuat oleh alat migrasi River (versi mengikuti modul yang dipatok di go.mod), terpisah dari
// migrasi aplikasi, lalu role aplikasi diberi hak yang sama seperti tabel lain (0009).
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"github.com/riverqueue/river/rivertype"
)

// AppRole sama dengan role aplikasi di migrasi 0009.
const AppRole = "membership_app"

type Client = river.Client[pgx.Tx]

// Migrate menerapkan migrasi River lalu memberi hak role aplikasi. Dijalankan oleh pemilik skema.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	m, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return err
	}
	res, err := m.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return fmt.Errorf("migrasi River: %w", err)
	}
	for _, v := range res.Versions {
		slog.Info("migrasi River diterapkan", "versi", v.Version)
	}
	// Daftar tabel River berubah antarversi, jadi hak diberikan ke semua objek berawalan river_.
	_, err = pool.Exec(ctx, `
		DO $$
		DECLARE r record;
		BEGIN
		  FOR r IN SELECT c.relname, c.relkind FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		           WHERE n.nspname = current_schema() AND c.relname LIKE 'river\_%' AND c.relkind IN ('r', 'p', 'S')
		  LOOP
		    IF r.relkind = 'S' THEN
		      EXECUTE format('GRANT USAGE, SELECT ON SEQUENCE %I TO `+AppRole+`', r.relname);
		    ELSE
		      EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE %I TO `+AppRole+`', r.relname);
		    END IF;
		  END LOOP;
		END $$`)
	return err
}

// Ready memastikan tabel River sudah ada (API dan worker menolak berjalan tanpa itu).
func Ready(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) error {
	var ok bool
	if err := q.QueryRow(ctx, `SELECT to_regclass('river_job') IS NOT NULL`).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return errors.New("tabel River belum ada; jalankan `membership migrate up`")
	}
	return nil
}

// ActiveUnique: satu job aktif per argumen (kunci unik dokumen 20 §6). Job yang sudah selesai tidak
// menghalangi job berikutnya dengan argumen yang sama.
var ActiveUnique = river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{
	rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
	rivertype.JobStateRetryable, rivertype.JobStateScheduled,
}}

// NewInsertOnly: client untuk memasukkan job dari API (tidak mengerjakan job).
func NewInsertOnly(pool *pgxpool.Pool, workers *river.Workers) (*Client, error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{Workers: workers})
}

type WorkerConfig struct {
	MaxWorkers int
	Periodic   []*river.PeriodicJob
	Logger     *slog.Logger
}

// NewWorker: client yang mengerjakan job dan menjadwalkan job berkala. River memilih satu pemimpin untuk
// job berkala, sehingga beberapa proses worker aman berjalan bersamaan.
func NewWorker(pool *pgxpool.Pool, workers *river.Workers, c WorkerConfig) (*Client, error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers:      workers,
		Queues:       map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: c.MaxWorkers}},
		PeriodicJobs: c.Periodic,
		Logger:       c.Logger,
		JobTimeout:   30 * time.Minute,
	})
}
