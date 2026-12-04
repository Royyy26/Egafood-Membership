// Package mapping: hubungan member ↔ customer Accurate (dokumen 02 §B4, TD-24, TD-26, TD-27, RG-7, RG-9, RM-1–RM-7).
// Sisi member (M-07–M-09b), unggah bukti, verifikasi admin A-03, unmapping maker-checker, dan job pendukung
// (tahap I-4a, dokumen 33 §2 dan 34). Perpindahan poin dikerjakan paket points (mapping.reassign).
package mapping

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/blob"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/crypto"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/opaque"
)

const (
	entityMapping = "customer_mapping"
	// EvidenceIDLabel: label codec ID publik mapping_evidence (tabel tanpa public_id).
	EvidenceIDLabel = "mapping_evidence"
)

// Points: kemampuan mesin poin yang dipakai modul ini.
type Points interface {
	QueueReassign(ctx context.Context, tx pgx.Tx, mappingID int64, mode string, on time.Time) error
	ForfeitAll(ctx context.Context, tx pgx.Tx, membershipID, memberUserID int64) (int64, error)
}

type Service struct {
	pool    *pgxpool.Pool
	adm     *admin.Service
	mem     *members.Service
	pts     Points
	store   blob.Store
	disk    *blob.Disk
	cfg     *config.Config
	evIDs   *opaque.Codec
	sealer  *crypto.Sealer
	lookups *windowLimiter
	now     func() time.Time
}

func New(pool *pgxpool.Pool, adm *admin.Service, mem *members.Service, pts Points, cfg *config.Config) (*Service, error) {
	ev, err := opaque.New(cfg.DataEncryptionKey, EvidenceIDLabel)
	if err != nil {
		return nil, err
	}
	sealer, err := crypto.NewSealer(cfg.DataEncryptionKey)
	if err != nil {
		return nil, err
	}
	s := &Service{pool: pool, adm: adm, mem: mem, pts: pts, cfg: cfg, evIDs: ev, sealer: sealer,
		lookups: newWindowLimiter(), now: time.Now}
	if cfg.BlobDir != "" {
		d, err := blob.NewDisk(cfg.BlobDir, cfg.BlobBaseURL, cfg.JWTSigningKey)
		if err != nil {
			return nil, err
		}
		s.store, s.disk = d, d
	}
	for t, e := range map[string]admin.Executor{
		"MAPPING_CLAIM_ABOVE_THRESHOLD": claimExecutor{s},
		"UNMAPPING":                     unlinkExecutor{s},
	} {
		if err := adm.RegisterExecutor(t, e); err != nil {
			return nil, err
		}
	}
	adm.RegisterEntityResolver(entityMapping, func(ctx context.Context, q db.Q, ids []int64) (map[int64]uuid.UUID, error) {
		rows, err := q.Query(ctx, `SELECT id, public_id FROM membership_customer_mappings WHERE id = ANY($1)`, ids)
		if err != nil {
			return nil, err
		}
		out := map[int64]uuid.UUID{}
		for rows.Next() {
			var id int64
			var pub uuid.UUID
			if err := rows.Scan(&id, &pub); err != nil {
				return nil, err
			}
			out[id] = pub
		}
		return out, rows.Err()
	})
	return s, nil
}

// SetClock dipakai uji.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// SetStore dipakai uji.
func (s *Service) SetStore(b blob.Store) { s.store = b }

func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	r.Group(func(r chi.Router) {
		r.Use(s.mem.Authenticate)
		r.Get("/membership/customer-mapping", w(s.handleMemberList))
		r.Get("/membership/customer-mapping/{link_id}", w(s.handleMemberGet))
		r.Post("/membership/link-customer/phone-candidates", w(s.handlePhoneCandidates))
		r.Post("/membership/link-customer/phone", w(s.handleLinkByPhone))
		r.Post("/membership/customer-mapping/{link_id}/documents", w(s.handleSubmitDocuments))
		r.Post("/uploads/mapping-evidence", w(s.handleCreateUpload))
		r.Get("/account/deactivation-preview", w(s.handleDeactivationPreview))
		r.Post("/account/deactivate", w(s.handleDeactivate))
	})
	r.Group(func(r chi.Router) {
		r.Use(s.adm.Authenticate)
		r.With(admin.Require("mappings:view")).Get("/admin/customer-mappings", w(s.handleAdminList))
		r.With(admin.Require("mappings:view")).Get("/admin/customer-mappings/{mapping_id}", w(s.handleAdminGet))
		r.With(admin.Require("mappings:approve")).Post("/admin/customer-mappings/{mapping_id}/approve", w(s.handleApprove))
		r.With(admin.Require("mappings:approve")).Post("/admin/customer-mappings/{mapping_id}/reject", w(s.handleReject))
		r.With(admin.Require("mappings:approve")).Post("/admin/customer-mappings/{mapping_id}/request-documents", w(s.handleRequestDocuments))
		r.With(admin.Require("mappings.unlink:create")).Post("/admin/customer-mappings/{mapping_id}/unlink", w(s.handleUnlink))
		r.With(admin.Require("mappings:view")).Get("/admin/mapping-evidence/{evidence_id}/url", w(s.handleEvidenceURL))
	})
	// URL bertanda tangan penyimpanan disk (I4-4). Bukan bagian kontrak API: setara URL presigned penyimpanan objek.
	if s.disk != nil {
		r.Route("/blob", s.disk.Handler)
	}
}

// ---- pembantu bersama ----

func trimmed(v *string) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(*v)
}

// optNote: teks opsional maksimal max karakter.
func optNote(f httpx.Fields, field string, v *string, max int) *string {
	t := trimmed(v)
	if t == "" {
		return nil
	}
	if utf8.RuneCountInString(t) > max {
		f.Add(field, "TOO_LONG")
	}
	return &t
}

func setting[T any](ctx context.Context, q db.Q, key string) (T, error) {
	var v T
	err := admin.RequireSetting(ctx, q, key, &v)
	return v, err
}

func jsonOf(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func history(ctx context.Context, tx pgx.Tx, mappingID int64, from *string, to, actorType string, actor *int64, note *string, at time.Time) error {
	if _, err := tx.Exec(ctx, `INSERT INTO mapping_history (mapping_id, from_status, to_status, actor_type, actor_id, note, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, mappingID, from, to, actorType, actor, note, at); err != nil {
		return err
	}
	// Notifikasi status akun pelanggan untuk member (I-6a, dokumen 41 §2).
	event, ok := linkEvents[to]
	if !ok {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, payload, created_at)
		SELECT $2, 'customer_mapping', m.id, jsonb_build_object('mapping_id', m.public_id, 'company', db.alias), $3
		FROM membership_customer_mappings m JOIN accurate_databases db ON db.id = m.accurate_database_id
		WHERE m.id = $1`, mappingID, event, at)
	return err
}

var linkEvents = map[string]string{
	"LINKED":                  "customer_link.linked",
	"REJECTED":                "customer_link.rejected",
	"WAITING_MEMBER_DOCUMENT": "customer_link.document_requested",
	"UNLINKED":                "customer_link.unlinked", // F-4 (dokumen 47)
}

func strp(s string) *string { return &s }

// windowLimiter: batas per kunci per jam dengan nilai dari konfigurasi (anti-enumerasi, B4.3 butir 4). Satu instans
// API; bila API lebih dari satu instans, batas berlaku per instans (sama dengan dokumen 21 §8).
type windowLimiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func newWindowLimiter() *windowLimiter { return &windowLimiter{hits: map[string][]time.Time{}} }

func (l *windowLimiter) allow(key string, limit int64, window time.Duration, now time.Time) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.hits) > 50000 {
		l.hits = map[string][]time.Time{}
	}
	keep := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < window {
			keep = append(keep, t)
		}
	}
	if int64(len(keep)) >= limit {
		l.hits[key] = keep
		return false, int(window.Seconds()-now.Sub(keep[0]).Seconds()) + 1
	}
	l.hits[key] = append(keep, now)
	return true, 0
}

// lookupAllowed: pencarian customer (HP, No. Pelanggan, verifikasi manual) per member per jam.
func (s *Service) lookupAllowed(ctx context.Context, m *members.Member) error {
	limit, err := setting[int64](ctx, s.pool, "mapping.lookup_max_per_hour")
	if err != nil {
		return err
	}
	if ok, retry := s.lookups.allow("m:"+m.PublicID.String(), limit, time.Hour, s.now()); !ok {
		return httpx.RateLimited("RATE_LIMITED", retry)
	}
	return nil
}

var errNoStore = errors.New("penyimpanan bukti belum dikonfigurasi (BLOB_DIR)")
