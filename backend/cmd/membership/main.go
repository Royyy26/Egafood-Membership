// Biner tunggal backend (dokumen 17 §3). Mode: api | worker | scheduler | migrate | provision.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/catalog"
	"egafood-membership/backend/internal/integration"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/jobs"
	"egafood-membership/backend/internal/platform/logx"
	"egafood-membership/backend/internal/server"
	"egafood-membership/backend/migrations"
)

const usage = `pemakaian: membership <mode>
  api                          menjalankan HTTP API
  worker                       menjalankan pekerja job River dan job berkala (pemimpin dipilih River)
  scheduler                    alias worker (mode penjadwal digabung ke worker sejak I-2)
  migrate up|down|status       migrasi skema (memakai MIGRATE_DATABASE_URL, role pemilik skema);
                               up juga menerapkan migrasi tabel River
  migrate up-to N              migrasi sampai versi N (uji migrasi turun)
  provision --email E --name N menyiapkan izin, template role, dan Super Admin pertama`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var err error
	switch os.Args[1] {
	case "api":
		err = runAPI(ctx)
	case "worker", "scheduler":
		err = runWorker(ctx, os.Args[1])
	case "migrate":
		err = runMigrate(os.Args[2:])
	case "provision":
		err = runProvision(ctx, os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		slog.Error("berhenti dengan kesalahan", "mode", os.Args[1], "err", err)
		os.Exit(1)
	}
}

func setup(ctx context.Context) (*config.Config, *admin.Service, func(), error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("konfigurasi tidak valid:\n%w", err)
	}
	slog.SetDefault(logx.New(cfg.LogLevel))
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, nil, err
	}
	// Kode tidak boleh berjalan di atas skema yang lebih lama dari yang ia harapkan.
	want, err := migrations.Latest()
	if err != nil {
		pool.Close()
		return nil, nil, nil, err
	}
	have, err := db.SchemaVersion(ctx, pool)
	if err != nil {
		pool.Close()
		return nil, nil, nil, fmt.Errorf("versi skema tidak terbaca (sudah migrate?): %w", err)
	}
	if have < want {
		pool.Close()
		return nil, nil, nil, fmt.Errorf("skema database versi %d, kode membutuhkan %d: jalankan `membership migrate up`", have, want)
	}
	if err := jobs.Ready(ctx, pool); err != nil {
		pool.Close()
		return nil, nil, nil, err
	}
	cat, err := catalog.Load()
	if err != nil {
		pool.Close()
		return nil, nil, nil, err
	}
	svc, err := admin.New(pool, cfg, cat)
	if err != nil {
		pool.Close()
		return nil, nil, nil, err
	}
	return cfg, svc, pool.Close, nil
}

// newIntegration menyiapkan modul integrasi Accurate beserta daftar worker-nya.
func newIntegration(cfg *config.Config, svc *admin.Service) (*integration.Service, *river.Workers, error) {
	ad, err := integration.NewAdapter(cfg)
	if err != nil {
		return nil, nil, err
	}
	integ, err := integration.New(svc.Pool(), svc, ad, cfg)
	if err != nil {
		return nil, nil, err
	}
	workers := river.NewWorkers()
	if err := integ.Workers(workers); err != nil {
		return nil, nil, err
	}
	return integ, workers, nil
}

func runAPI(ctx context.Context) error {
	cfg, svc, closeDB, err := setup(ctx)
	if err != nil {
		return err
	}
	defer closeDB()
	if err := svc.SyncPermissions(ctx); err != nil {
		return fmt.Errorf("sinkron katalog izin: %w", err)
	}
	integ, workers, err := newIntegration(cfg, svc)
	if err != nil {
		return err
	}
	// API hanya memasukkan job; job dikerjakan proses worker.
	jc, err := jobs.NewInsertOnly(svc.Pool(), workers)
	if err != nil {
		return err
	}
	integ.SetJobs(jc)
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           server.Router(cfg, svc.Pool(), svc, integ.Mount),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errc := make(chan error, 1)
	go func() {
		slog.Info("API berjalan", "addr", cfg.HTTPAddr, "env", cfg.Env, "accurate_mode", cfg.AccurateMode)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	slog.Info("berhenti: menunggu permintaan selesai")
	shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func runWorker(ctx context.Context, mode string) error {
	cfg, svc, closeDB, err := setup(ctx)
	if err != nil {
		return err
	}
	defer closeDB()
	if mode == "scheduler" {
		slog.Warn("mode scheduler digabung ke worker; jalankan `membership worker`")
	}
	integ, workers, err := newIntegration(cfg, svc)
	if err != nil {
		return err
	}
	jc, err := jobs.NewWorker(svc.Pool(), workers, jobs.WorkerConfig{MaxWorkers: cfg.WorkerMaxWorkers,
		Periodic: integration.Periodic(), Logger: slog.Default()})
	if err != nil {
		return err
	}
	integ.SetJobs(jc)
	if err := jc.Start(ctx); err != nil {
		return err
	}
	slog.Info("worker berjalan", "max_workers", cfg.WorkerMaxWorkers, "accurate_mode", cfg.AccurateMode)
	<-ctx.Done()
	slog.Info("berhenti: menunggu job selesai")
	stop, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return jc.Stop(stop)
}

func runMigrate(args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("pakai: membership migrate up|down|status|up-to N")
	}
	url, err := config.LoadMigrate()
	if err != nil {
		return err
	}
	conn, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer conn.Close()
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	switch args[0] {
	case "up":
		if err := goose.Up(conn, "."); err != nil {
			return err
		}
		// Tabel River (versi mengikuti modul di go.mod), lalu hak role aplikasi.
		ctx := context.Background()
		pool, err := pgxpool.New(ctx, url)
		if err != nil {
			return err
		}
		defer pool.Close()
		return jobs.Migrate(ctx, pool)
	case "down":
		return goose.Down(conn, ".")
	case "status":
		return goose.Status(conn, ".")
	case "up-to":
		if len(args) != 2 {
			return errors.New("pakai: membership migrate up-to N")
		}
		v, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("versi tidak valid: %s", args[1])
		}
		return goose.UpTo(conn, ".", v)
	}
	return fmt.Errorf("perintah migrate tidak dikenal: %s", args[0])
}

func runProvision(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("provision", flag.ContinueOnError)
	email := fs.String("email", "", "email Super Admin pertama")
	name := fs.String("name", "", "nama Super Admin pertama")
	if err := fs.Parse(args); err != nil {
		return err
	}
	_, svc, closeDB, err := setup(ctx)
	if err != nil {
		return err
	}
	defer closeDB()
	res, err := svc.Provision(ctx, *email, *name)
	if err != nil {
		return err
	}
	if len(res.RolesCreated) > 0 {
		fmt.Printf("Template role dibuat: %v\n", res.RolesCreated)
	} else {
		fmt.Println("Role sudah ada; template tidak dibuat ulang.")
	}
	if res.AdminCreated {
		fmt.Printf("Super Admin dibuat. Tautan undangan (%s):\n%s\n", res.InvitationNote, res.InvitationURL)
	} else {
		fmt.Println(res.InvitationNote)
	}
	return nil
}
