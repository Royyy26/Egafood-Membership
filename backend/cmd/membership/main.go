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
	"egafood-membership/backend/internal/adminview"
	"egafood-membership/backend/internal/catalog"
	"egafood-membership/backend/internal/dashboard"
	"egafood-membership/backend/internal/demoseed"
	"egafood-membership/backend/internal/integration"
	"egafood-membership/backend/internal/leaderboard"
	"egafood-membership/backend/internal/mapping"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/notify"
	"egafood-membership/backend/internal/platform/blob"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/jobs"
	"egafood-membership/backend/internal/platform/logx"
	"egafood-membership/backend/internal/points"
	"egafood-membership/backend/internal/programs"
	"egafood-membership/backend/internal/promotions"
	"egafood-membership/backend/internal/rewards"
	"egafood-membership/backend/internal/server"
	"egafood-membership/backend/internal/transactions"
	"egafood-membership/backend/migrations"
)

const usage = `pemakaian: membership <mode>
  api                          menjalankan HTTP API
  worker                       menjalankan pekerja job River dan job berkala (pemimpin dipilih River)
  scheduler                    alias worker (mode penjadwal digabung ke worker sejak I-2)
  migrate up|down|status       migrasi skema (memakai MIGRATE_DATABASE_URL, role pemilik skema);
                               up juga menerapkan migrasi tabel River
  migrate up-to N              migrasi sampai versi N (uji migrasi turun)
  provision --email E --name N menyiapkan izin, template role, dan Super Admin pertama
  seed-demo --out FILE         mengisi database kosong dengan data demo (bukan produksi; ACCURATE_MODE=fixture)`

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
	case "seed-demo":
		err = runSeedDemo(ctx, os.Args[2:])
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

// modules: modul yang memakai antrean job.
type modules struct {
	integ *integration.Service
	pts   *points.Service
	trx   *transactions.Service
	prog  *programs.Service
	mem   *members.Service
	links *mapping.Service
	rew   *rewards.Service
	ntf   *notify.Service
	dash  *dashboard.Service
	promo *promotions.Service
}

func (m modules) setJobs(c *jobs.Client) {
	m.integ.SetJobs(c)
	m.pts.SetJobs(c)
	m.dash.SetJobs(c)
}

// newModules menyiapkan modul integrasi Accurate dan mesin poin beserta daftar worker-nya.
func newModules(cfg *config.Config, svc *admin.Service) (modules, *river.Workers, error) {
	ad, err := integration.NewAdapter(cfg)
	if err != nil {
		return modules{}, nil, err
	}
	integ, err := integration.New(svc.Pool(), svc, ad, cfg)
	if err != nil {
		return modules{}, nil, err
	}
	pts := points.New(svc.Pool())
	integ.SetEvaluator(pts) // sinkron mengantrekan evaluasi DO (dokumen 20 §3.1)
	workers := river.NewWorkers()
	if err := integ.Workers(workers); err != nil {
		return modules{}, nil, err
	}
	if err := pts.Workers(workers); err != nil {
		return modules{}, nil, err
	}
	// Layar Transaksi (I-3b1): executor approval DO dan retur ikut terdaftar di proses mana pun yang memakai modul.
	trx, err := transactions.New(svc.Pool(), svc, pts, integ, cfg, integration.ReturnIDLabel)
	if err != nil {
		return modules{}, nil, err
	}
	// Program, aturan, produk program, customer dikecualikan (I-3b2).
	prog, err := programs.New(svc.Pool(), svc, pts, pts, cfg)
	if err != nil {
		return modules{}, nil, err
	}
	if err := prog.Workers(workers); err != nil {
		return modules{}, nil, err
	}
	// Auth member dan mapping Customer ID (I-4a). Executor klaim di atas ambang dan unmapping ikut terdaftar.
	mem, err := members.New(svc.Pool(), cfg)
	if err != nil {
		return modules{}, nil, err
	}
	links, err := mapping.New(svc.Pool(), svc, mem, pts, cfg)
	if err != nil {
		return modules{}, nil, err
	}
	if err := links.Workers(workers); err != nil {
		return modules{}, nil, err
	}
	// Katalog reward, penukaran, dan antrean redemption A-05 (I-5a).
	rew, err := rewards.New(svc.Pool(), svc, mem, pts, cfg)
	if err != nil {
		return modules{}, nil, err
	}
	// Info & Promosi Beranda dan kontak layanan member (V-4, dokumen 48 §10).
	promo, err := promotions.New(svc.Pool(), svc, mem, cfg)
	if err != nil {
		return modules{}, nil, err
	}
	// Kotak notifikasi member, outbox.dispatch, dan push (I-6a).
	ntf, err := notify.New(svc.Pool(), mem, cfg)
	if err != nil {
		return modules{}, nil, err
	}
	if err := ntf.Workers(workers); err != nil {
		return modules{}, nil, err
	}
	// Overview A-01 (I-6b) dan Laporan A-25 dengan ekspor di latar belakang (I-7).
	dash, err := dashboard.New(svc.Pool(), svc, cfg)
	if err != nil {
		return modules{}, nil, err
	}
	if err := dash.Workers(workers); err != nil {
		return modules{}, nil, err
	}
	return modules{integ: integ, pts: pts, trx: trx, prog: prog, mem: mem, links: links, rew: rew, ntf: ntf, dash: dash,
		promo: promo}, workers, nil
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
	mods, workers, err := newModules(cfg, svc)
	if err != nil {
		return err
	}
	integ := mods.integ
	// API hanya memasukkan job; job dikerjakan proses worker.
	jc, err := jobs.NewInsertOnly(svc.Pool(), workers)
	if err != nil {
		return err
	}
	mods.setJobs(jc)
	lb := leaderboard.New(svc.Pool(), svc, mods.mem)
	srv := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: server.Router(cfg, svc.Pool(), svc, integ.Mount, mods.trx.Mount, mods.prog.Mount,
			mods.mem.Mount, mods.links.Mount, mods.rew.Mount, mods.trx.MemberMount(mods.mem.Authenticate), mods.ntf.Mount,
			mods.dash.Mount, lb.Mount, adminview.New(svc.Pool(), svc).Mount, mods.promo.Mount),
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
	mods, workers, err := newModules(cfg, svc)
	if err != nil {
		return err
	}
	jc, err := jobs.NewWorker(svc.Pool(), workers, jobs.WorkerConfig{MaxWorkers: cfg.WorkerMaxWorkers,
		Periodic: append(append(append(integration.Periodic(), points.Periodic()...), programs.Periodic()...),
			append(append(mapping.Periodic(), notify.Periodic()...), dashboard.Periodic()...)...), Logger: slog.Default()})
	if err != nil {
		return err
	}
	mods.setJobs(jc)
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

// runSeedDemo: data demo staging (dokumen 49 P-1). Ditolak di produksi; database yang sudah berisi data dilewati.
func runSeedDemo(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("seed-demo", flag.ContinueOnError)
	out := fs.String("out", "", "file akun demo yang akan dibuat (tidak boleh sudah ada; simpan lalu hapus)")
	domain := fs.String("email-domain", "demo.test", "domain email admin demo")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("isi --out FILE untuk akun demo")
	}
	cfg, svc, closeDB, err := setup(ctx)
	if err != nil {
		return err
	}
	defer closeDB()
	if cfg.Env == config.EnvProduction || cfg.AccurateMode != "fixture" {
		return errors.New("seed-demo hanya untuk staging/development dengan ACCURATE_MODE=fixture")
	}
	if err := svc.SyncPermissions(ctx); err != nil {
		return fmt.Errorf("sinkron katalog izin: %w", err)
	}
	mods, workers, err := newModules(cfg, svc)
	if err != nil {
		return err
	}
	jc, err := jobs.NewInsertOnly(svc.Pool(), workers)
	if err != nil {
		return err
	}
	mods.setJobs(jc)
	var store *blob.Disk
	if cfg.BlobDir != "" {
		if store, err = blob.NewDisk(cfg.BlobDir, cfg.BlobBaseURL, cfg.JWTSigningKey); err != nil {
			return err
		}
	}
	lb := leaderboard.New(svc.Pool(), svc, mods.mem)
	api := server.Router(cfg, svc.Pool(), svc, mods.integ.Mount, mods.trx.Mount, mods.prog.Mount,
		mods.mem.Mount, mods.links.Mount, mods.rew.Mount, mods.trx.MemberMount(mods.mem.Authenticate), mods.ntf.Mount,
		mods.dash.Mount, lb.Mount, adminview.New(svc.Pool(), svc).Mount, mods.promo.Mount)
	err = demoseed.Run(ctx, demoseed.Deps{Pool: svc.Pool(), Integ: mods.integ, Points: mods.pts, API: api, Blob: store,
		EmailDomain: *domain, OutFile: *out, Log: os.Stdout})
	if errors.Is(err, demoseed.ErrNotEmpty) {
		fmt.Println(err)
		return nil
	}
	return err
}
