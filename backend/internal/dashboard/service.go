// Package dashboard: Overview admin A-01 (I-6b, dokumen 16 dan 41) dan Laporan A-25 dengan ekspor (I-7, dokumen 44). Definisi angka mengikuti RO-2 (dokumen 16
// §3.2); antrean "Perlu tindakan" memakai penghitung milik modul masing-masing agar sama dengan badge sidebar.
package dashboard

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/blob"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/jobs"
	"egafood-membership/backend/internal/platform/opaque"
)

type Service struct {
	pool    *pgxpool.Pool
	adm     *admin.Service
	cursors *opaque.Codec
	store   exportStore // nil bila BLOB_DIR kosong: ekspor laporan tidak tersedia
	jobs    *jobs.Client
	now     func() time.Time
}

func New(pool *pgxpool.Pool, adm *admin.Service, cfg *config.Config) (*Service, error) {
	c, err := opaque.New(cfg.DataEncryptionKey, "report-cursor")
	if err != nil {
		return nil, err
	}
	s := &Service{pool: pool, adm: adm, cursors: c, now: time.Now}
	if cfg.BlobDir != "" {
		d, err := blob.NewDisk(cfg.BlobDir, cfg.BlobBaseURL, cfg.JWTSigningKey)
		if err != nil {
			return nil, err
		}
		s.store = d
	}
	return s, nil
}

func (s *Service) SetJobs(c *jobs.Client) { s.jobs = c }

func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	r.Group(func(r chi.Router) {
		r.Use(s.adm.Authenticate, admin.Require("dashboard:view"))
		r.Get("/admin/dashboard/overview", w(s.handleOverview))
		r.Get("/admin/dashboard/charts/{chart}", w(s.handleChart))
	})
	// Laporan A-25 (I-7): lihat dengan reports:view, ekspor dan "Ekspor saya" dengan reports:export.
	r.Group(func(r chi.Router) {
		r.Use(s.adm.Authenticate)
		r.With(admin.Require("reports:view")).Get("/admin/reports", w(s.handleReportList))
		r.With(admin.Require("reports:view")).Get("/admin/reports/{type}", w(s.handleReport))
		r.With(admin.Require("reports:export")).Post("/admin/reports/{type}/export", w(s.handleExportCreate))
		r.With(admin.Require("reports:export")).Get("/admin/exports", w(s.handleExportList))
		r.With(admin.Require("reports:export")).Get("/admin/exports/{export_id}", w(s.handleExportGet))
		r.With(admin.Require("reports:export")).Get("/admin/exports/{export_id}/file", w(s.handleExportFile))
	})
}

// scope: cakupan angka. ids nil = semua database (konsolidasi admin tanpa data scope).
type scope struct {
	ids     []int64
	db      *int64
	company *admin.CompanyRef
}

func (sc *scope) all() bool { return sc.ids == nil }

// scopeOf: database_id kosong = konsolidasi dalam data scope admin; di luar data scope atau tidak dikenal → 404.
func (s *Service) scopeOf(ctx context.Context, r *http.Request) (*scope, error) {
	p := admin.PrincipalFrom(ctx)
	v := r.URL.Query().Get("database_id")
	if v == "" {
		return &scope{ids: p.ScopeIDs()}, nil
	}
	pub, err := uuid.Parse(v)
	if err != nil {
		return nil, httpx.Fields{"database_id": "INVALID"}.Err()
	}
	var id int64
	var name string
	err = s.pool.QueryRow(ctx, `SELECT id, alias FROM accurate_databases WHERE public_id = $1`, pub).Scan(&id, &name)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !p.InScope(id)) {
		return nil, httpx.ErrNotFound()
	}
	if err != nil {
		return nil, err
	}
	return &scope{ids: []int64{id}, db: &id, company: &admin.CompanyRef{DatabaseID: pub, Name: name}}, nil
}

// day: awal hari (zona waktu server, sama dengan filter tanggal lain di admin).
func day(t time.Time) time.Time {
	y, m, d := t.In(time.Local).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

// period: bawaan 30 hari terakhir termasuk hari ini (wireframe A-01); maksimal 366 hari.
func period(r *http.Request, today time.Time) (from, to time.Time, err error) {
	f := httpx.Fields{}
	parse := func(k string, def time.Time) time.Time {
		v := r.URL.Query().Get(k)
		if v == "" {
			return def
		}
		t, e := time.ParseInLocation(time.DateOnly, v, time.Local)
		if e != nil {
			f.Add(k, "INVALID_FORMAT")
			return def
		}
		return t
	}
	to = parse("to", today)
	from = parse("from", to.AddDate(0, 0, -29))
	if len(f) == 0 {
		if from.After(to) {
			f.Add("to", "BEFORE_START")
		} else if to.Sub(from) > 366*24*time.Hour {
			f.Add("from", "RANGE_TOO_LONG")
		}
	}
	return from, to, f.Err()
}

const dateFmt = time.DateOnly
