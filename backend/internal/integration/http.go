package integration

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/platform/httpx"
)

// Mount memasang endpoint /admin/integrations/accurate (dokumen 19). Data scope diperiksa di tiap handler.
func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	const base = "/admin/integrations/accurate"
	// Publik: dipanggil browser lewat BFF setelah redirect Accurate; identitas dari state bertanda tangan.
	r.Get(base+"/oauth/callback", w(s.handleCallback))

	r.Group(func(r chi.Router) {
		r.Use(s.adm.Authenticate)
		r.With(admin.Require("accurate.account:configure")).Post(base+"/connect", w(s.handleConnect))
		// Kepala A-02 dan layar A-26 (dokumen 23 §4.2).
		r.With(admin.RequireAny("accurate.account:view", "accurate.databases:view")).Get(base+"/status", w(s.handleStatus))
		r.With(admin.Require("accurate.databases:view")).Get(base+"/databases", w(s.handleListDatabases))
		r.With(admin.Require("accurate.databases:configure")).Post(base+"/databases/refresh", w(s.handleRefreshDatabases))
		r.With(admin.Require("accurate.databases:sync")).Post(base+"/databases/sync-all", w(s.handleSyncAll))
		r.With(admin.Require("accurate.databases:view")).Get(base+"/databases/{database_id}", w(s.handleGetDatabase))
		r.With(admin.Require("accurate.databases:configure")).Post(base+"/databases/{database_id}/activate", w(s.handleActivate))
		r.With(admin.Require("accurate.databases:configure")).Post(base+"/databases/{database_id}/deactivate", w(s.handleDeactivate))
		r.With(admin.Require("accurate.databases:configure")).Post(base+"/databases/{database_id}/points/start", w(s.handlePointsStart))
		r.With(admin.Require("accurate.databases:sync")).Post(base+"/databases/{database_id}/resync-range", w(s.handleResyncRange))
		r.With(admin.Require("accurate.databases:sync")).Post(base+"/databases/{database_id}/sync", w(s.handleSync))
		r.With(admin.Require("accurate.databases:sync")).Post(base+"/databases/{database_id}/session/reload", w(s.handleReloadSession))
		r.With(admin.Require("accurate.databases:configure")).Patch(base+"/databases/{database_id}/schedule", w(s.handleSchedule))
		r.With(admin.Require("accurate.account:configure")).Post(base+"/disconnect", w(s.handleDisconnect))

		// Log & error sinkron (A-28, dokumen 23 §4.1). Payload berisi data pribadi: hanya sync_logs:sync (RAL-5 b).
		r.With(admin.Require("sync_logs:view")).Get(base+"/sync-runs", w(s.handleListRuns))
		r.With(admin.Require("sync_logs:view")).Get(base+"/sync-runs/{run_id}", w(s.handleGetRun))
		r.With(admin.Require("sync_logs:view")).Get(base+"/sync-errors", w(s.handleListErrors))
		r.With(admin.Require("sync_logs:sync")).Get(base+"/sync-errors/{error_id}/payload", w(s.handlePayload))
		r.With(admin.Require("sync_logs:sync")).Post(base+"/sync-errors/{error_id}/retry", w(s.handleRetry))
		r.With(admin.Require("sync_logs:sync")).Post(base+"/sync-errors/{error_id}/ignore", w(s.handleIgnore))
	})
}

func (s *Service) handleSync(w http.ResponseWriter, r *http.Request) error {
	v, err := s.databaseParam(r.Context(), s.pool, r)
	if err != nil {
		return err
	}
	ents := accurate.Entities
	if q := r.URL.Query().Get("entity"); q != "" {
		e := accurate.Entity(q)
		if !e.Valid() {
			return httpx.Fields{"entity": "INVALID"}.Err()
		}
		ents = []accurate.Entity{e}
	}
	switch {
	case v.IntegrationStatus != "ACTIVE":
		return httpx.ErrConflict("database tidak aktif")
	case v.accountStatus != "CONNECTED":
		return httpx.E(409, "ACCURATE_DISCONNECTED", "akun Accurate tidak terhubung") // RDB-3
	case v.ConnectionStatus == "LICENSE_EXPIRED":
		return httpx.E(409, "LICENSE_EXPIRED", "lisensi database Accurate habis")
	}
	p := admin.PrincipalFrom(r.Context())
	queued := []string{}
	for _, e := range ents {
		res, err := s.jobs.Insert(r.Context(), SyncArgs{DatabaseID: v.internalID, Entity: string(e), Trigger: "MANUAL",
			AdminID: &p.AdminID}, syncOpts)
		if err != nil {
			return err
		}
		if !res.UniqueSkippedAsDuplicate {
			queued = append(queued, string(e))
		}
	}
	if err := admin.Audit(r.Context(), s.pool, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID,
		Action: "accurate_database.sync", EntityType: entityDatabase, EntityID: v.ID.String(), DBID: &v.internalID,
		After: map[string]any{"queued_entities": queued}}); err != nil {
		return err
	}
	httpx.Data(w, 202, map[string]any{"queued_entities": queued}, nil)
	return nil
}

type skipped struct {
	Company admin.CompanyRef `json:"company"`
	Reason  string           `json:"reason"`
}

func (s *Service) handleSyncAll(w http.ResponseWriter, r *http.Request) error {
	p := admin.PrincipalFrom(r.Context())
	vs, err := s.listDatabases(r.Context(), s.pool, p, `d.integration_status = 'ACTIVE'`)
	if err != nil {
		return err
	}
	queued := 0
	skips := []skipped{}
	for _, v := range vs {
		ref := admin.CompanyRef{DatabaseID: v.ID, Name: v.Name}
		switch {
		case v.accountStatus != "CONNECTED":
			skips = append(skips, skipped{ref, "ACCOUNT_DISCONNECTED"})
			continue
		case v.ConnectionStatus == "LICENSE_EXPIRED":
			skips = append(skips, skipped{ref, "LICENSE_EXPIRED"})
			continue
		}
		queuedAny := false
		for _, e := range accurate.Entities {
			res, err := s.jobs.Insert(r.Context(), SyncArgs{DatabaseID: v.internalID, Entity: string(e), Trigger: "MANUAL",
				AdminID: &p.AdminID}, syncOpts)
			if err != nil {
				return err
			}
			queuedAny = queuedAny || !res.UniqueSkippedAsDuplicate
		}
		if queuedAny {
			queued++
		} else {
			skips = append(skips, skipped{ref, "ALREADY_RUNNING"})
		}
	}
	if err := admin.Audit(r.Context(), s.pool, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID,
		Action: "accurate_database.sync_all", EntityType: entityDatabase,
		After: map[string]any{"queued_databases": queued, "skipped": len(skips)}}); err != nil {
		return err
	}
	httpx.Data(w, 202, map[string]any{"queued_databases": queued, "skipped": skips}, nil)
	return nil
}

// handleReloadSession: open-db ulang. Sesi atau lisensi yang gagal tetap dibalas 200 dengan status koneksi
// terbaru (tampil sebagai Bermasalah); token ditolak atau Accurate tidak bisa dihubungi → 502.
func (s *Service) handleReloadSession(w http.ResponseWriter, r *http.Request) error {
	v, err := s.databaseParam(r.Context(), s.pool, r)
	if err != nil {
		return err
	}
	d, err := s.loadDatabase(r.Context(), s.pool, v.internalID)
	if err != nil {
		return err
	}
	acc, err := s.loadAccount(r.Context(), s.pool, d.AccountID, false)
	if err != nil {
		return err
	}
	if acc.Status != "CONNECTED" {
		return httpx.E(409, "ACCURATE_DISCONNECTED", "akun Accurate tidak terhubung")
	}
	p := admin.PrincipalFrom(r.Context())
	sess, oerr := s.ad.OpenDatabase(r.Context(), acc.Access, d.AccDBID)
	switch {
	case oerr == nil:
		if err := s.saveSession(r.Context(), d, sess); err != nil {
			return err
		}
	case errors.Is(oerr, accurate.ErrSession), errors.Is(oerr, accurate.ErrLicense):
		s.setConnection(r.Context(), d, oerr)
	case errors.Is(oerr, accurate.ErrAuth), errors.Is(oerr, accurate.ErrScope):
		s.markAccountError(r.Context(), d.AccountID, oerr)
		return upstream(oerr)
	default:
		return upstream(oerr)
	}
	if err := admin.Audit(r.Context(), s.pool, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID,
		Action: "accurate_database.session_reload", EntityType: entityDatabase, EntityID: v.ID.String(), DBID: &v.internalID,
		Before: map[string]any{"connection_status": v.ConnectionStatus},
		After:  map[string]any{"connection_status": d.Connection}}); err != nil {
		return err
	}
	nv, err := s.databaseParam(r.Context(), s.pool, r)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, nv, nil)
	return nil
}
