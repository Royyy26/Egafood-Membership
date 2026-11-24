// Package server merakit router HTTP API.
package server

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/httpx"
)

// Router merakit API. mounts: modul lain yang memasang endpoint di bawah /api/v1 (mis. integrasi Accurate).
func Router(cfg *config.Config, pool *pgxpool.Pool, adm *admin.Service, mounts ...func(chi.Router)) http.Handler {
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(cfg.TrustProxy), httpx.Recover, httpx.AccessLog, httpx.SecurityHeaders)
	r.NotFound(httpx.Wrap(func(http.ResponseWriter, *http.Request) error { return httpx.ErrNotFound() }))
	r.MethodNotAllowed(httpx.Wrap(func(http.ResponseWriter, *http.Request) error {
		return httpx.E(405, "NOT_FOUND", "metode tidak didukung")
	}))

	// Liveness dan readiness untuk orkestrator (dokumen 17 §9).
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { httpx.JSON(w, 200, map[string]string{"status": "ok"}) })
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			httpx.JSON(w, 503, map[string]string{"status": "database tidak tersedia"})
			return
		}
		httpx.JSON(w, 200, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		adm.Mount(r)
		for _, m := range mounts {
			m(r)
		}
	})
	return r
}
