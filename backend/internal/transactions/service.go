// Package transactions: layar Transaksi admin (tahap I-3b1, dokumen 29 §2): Monitoring DO (A-13), Detail DO (A-04),
// dan Perlu ditinjau (A-15). Paket ini hanya membaca dan mengajukan; ledger hanya ditulis mesin poin (paket points),
// sinkron hanya oleh paket integration.
package transactions

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/config"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/opaque"
	"egafood-membership/backend/internal/points"
)

const (
	entityDO     = "delivery_order"
	entityReturn = "sales_return"
	reasonMin    = 5
	reasonMax    = 500
)

// DOSyncer: sinkron ulang satu DO (paket integration, I3-6).
type DOSyncer interface {
	DOSyncBlocked(ctx context.Context, q db.Q, dbID int64) (string, error)
	QueueDOSync(ctx context.Context, tx pgx.Tx, doID, adminID int64) (bool, error)
}

type Service struct {
	pool    *pgxpool.Pool
	adm     *admin.Service
	pts     *points.Service
	sync    DOSyncer
	retIDs  *opaque.Codec
	cursors *opaque.Codec
	now     func() time.Time
}

// New. retLabel: label codec ID publik retur, sama dengan paket integration (audit log dan URL memakai ID yang sama).
func New(pool *pgxpool.Pool, adm *admin.Service, pts *points.Service, sync DOSyncer, cfg *config.Config,
	retLabel string) (*Service, error) {
	retIDs, err := opaque.New(cfg.DataEncryptionKey, retLabel)
	if err != nil {
		return nil, err
	}
	cursors, err := opaque.New(cfg.DataEncryptionKey, "member-transactions-cursor")
	if err != nil {
		return nil, err
	}
	s := &Service{pool: pool, adm: adm, pts: pts, sync: sync, retIDs: retIDs, cursors: cursors, now: time.Now}
	for t, e := range map[string]admin.Executor{
		"DO_POINT_ADJUSTMENT": adjustmentExecutor{s},
		"DO_REVIEW_IGNORE":    ignoreExecutor{s},
		"RETURN_LINK":         linkExecutor{s},
	} {
		if err := adm.RegisterExecutor(t, e); err != nil {
			return nil, err
		}
	}
	adm.RegisterEntityResolver(entityDO, func(ctx context.Context, q db.Q, ids []int64) (map[int64]uuid.UUID, error) {
		rows, err := q.Query(ctx, `SELECT id, public_id FROM delivery_orders WHERE id = ANY($1)`, ids)
		if err != nil {
			return nil, err
		}
		out := map[int64]uuid.UUID{}
		for rows.Next() {
			var id int64
			var pub uuid.UUID
			if err := rows.Scan(&id, &pub); err != nil {
				rows.Close()
				return nil, err
			}
			out[id] = pub
		}
		return out, rows.Err()
	})
	adm.RegisterEntityResolver(entityReturn, func(_ context.Context, _ db.Q, ids []int64) (map[int64]uuid.UUID, error) {
		out := map[int64]uuid.UUID{}
		for _, id := range ids {
			out[id] = s.retIDs.UUID(id)
		}
		return out, nil
	})
	return s, nil
}

// SetClock untuk uji.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Mount memasang endpoint /admin/delivery-orders, /admin/review-items, /admin/unclaimed, dan /admin/sales-returns. Data scope diperiksa
// di tiap handler (DO di luar cakupan = 404, RD-5).
func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	r.Group(func(r chi.Router) {
		r.Use(s.adm.Authenticate)
		const do = "/admin/delivery-orders"
		r.With(admin.Require("delivery_orders:view")).Get(do, w(s.handleList))
		r.With(admin.Require("delivery_orders:view")).Get(do+"/{delivery_order_id}", w(s.handleDetail))
		r.With(admin.Require("delivery_orders:view")).Get(do+"/{delivery_order_id}/revisions/{revision_no}/payload", w(s.handlePayload))
		r.With(admin.Require("delivery_orders:view")).Post(do+"/{delivery_order_id}/simulate", w(s.handleSimulate))
		r.With(admin.Require("delivery_orders:sync")).Post(do+"/{delivery_order_id}/reprocess", w(s.handleReprocess))
		r.With(admin.Require("delivery_orders:sync")).Post(do+"/{delivery_order_id}/sync", w(s.handleSync))
		r.With(admin.Require("points.adjustment:create")).Post(do+"/{delivery_order_id}/adjustments", w(s.handleAdjust))
		r.With(admin.Require("delivery_orders:sync")).Post(do+"/{delivery_order_id}/ignore", w(s.handleIgnoreDO))
		r.With(admin.Require("delivery_orders:sync")).Post(do+"/{delivery_order_id}/restore", w(s.handleRestoreDO))

		r.With(admin.Require("delivery_orders:view")).Get("/admin/review-items", w(s.handleReviewItems))
		r.With(admin.Require("unclaimed:view")).Get("/admin/unclaimed", w(s.handleUnclaimed))
		r.With(admin.Require("unclaimed:export")).Get("/admin/unclaimed/export", w(s.handleUnclaimedExport))
		const sr = "/admin/sales-returns/{sales_return_id}"
		r.With(admin.Require("delivery_orders:view")).Get(sr, w(s.handleReturn))
		r.With(admin.Require("delivery_orders:view")).Get(sr+"/link-candidates", w(s.handleLinkCandidates))
		r.With(admin.Require("delivery_orders:sync")).Post(sr+"/link", w(s.handleLink))
		r.With(admin.Require("delivery_orders:sync")).Post(sr+"/ignore", w(s.handleIgnoreReturn))
	})
}

// ---- bantuan bersama ----

// doRef: DO yang dibuka lewat URL, sudah dicek data scope.
type doRef struct {
	ID         int64
	PublicID   uuid.UUID
	DBID       int64
	Number     string
	Processing string
}

// doParam memuat DO dari path. Tidak ada dan di luar cakupan sama-sama 404 (RD-5).
func (s *Service) doParam(ctx context.Context, q db.Q, r *http.Request, lock bool) (*doRef, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "delivery_order_id"))
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	sql := `SELECT id, public_id, accurate_database_id, do_number, processing_status FROM delivery_orders WHERE public_id = $1`
	if lock {
		sql += ` FOR UPDATE`
	}
	d := &doRef{}
	err = q.QueryRow(ctx, sql, pub).Scan(&d.ID, &d.PublicID, &d.DBID, &d.Number, &d.Processing)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrNotFound()
	}
	if err != nil {
		return nil, err
	}
	if !admin.PrincipalFrom(ctx).InScope(d.DBID) {
		return nil, httpx.ErrNotFound()
	}
	return d, nil
}

// scopeArg: nil = semua database; selain itu ID internal yang boleh dilihat.
func scopeArg(p *admin.Principal) []int64 {
	if p.AllDatabases {
		return nil
	}
	if p.DBIDs == nil {
		return []int64{}
	}
	return p.DBIDs
}

// dbQuery membaca database_id (public_id). Tidak dikenal atau di luar cakupan → 404 (kontrak ScopeDatabaseId).
func (s *Service) dbQuery(ctx context.Context, r *http.Request) (*int64, error) {
	v := r.URL.Query().Get("database_id")
	if v == "" {
		return nil, nil
	}
	pub, err := uuid.Parse(v)
	if err != nil {
		return nil, httpx.Fields{"database_id": "INVALID"}.Err()
	}
	var id int64
	err = s.pool.QueryRow(ctx, `SELECT id FROM accurate_databases WHERE public_id = $1`, pub).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !admin.PrincipalFrom(ctx).InScope(id)) {
		return nil, httpx.ErrNotFound()
	}
	return &id, err
}

// requiredText: alasan/catatan wajib 5–500 karakter (sama dengan A-28.4).
func requiredText(field string, in *string) (string, error) {
	t, code := textCode(in)
	if code != "" {
		return "", httpx.Fields{field: code}.Err()
	}
	return t, nil
}

// textCode: teks yang dirapikan, atau kode kesalahan kolom.
func textCode(in *string) (string, string) {
	if in == nil {
		return "", "REQUIRED"
	}
	t := strings.TrimSpace(*in)
	switch n := utf8.RuneCountInString(t); {
	case n == 0:
		return "", "REQUIRED"
	case n < reasonMin:
		return "", "TOO_SHORT"
	case n > reasonMax:
		return "", "TOO_LONG"
	}
	return t, ""
}

func requireIdem(r *http.Request) (string, error) {
	k := r.Header.Get("Idempotency-Key")
	if !admin.ValidIdempotencyKey(k) {
		return "", httpx.Fields{"Idempotency-Key": "INVALID"}.Err()
	}
	return k, nil
}

// requeue: DO ditandai belum dievaluasi dan, bila poin database berjalan, diantrekan (pola sinkron, dokumen 20 §3.1).
func (s *Service) requeue(ctx context.Context, tx pgx.Tx, dbID int64, reason string, doIDs ...int64) error {
	if _, err := tx.Exec(ctx, `UPDATE delivery_orders SET last_evaluated_at = NULL WHERE id = ANY($1)`, doIDs); err != nil {
		return err
	}
	var status string
	if err := tx.QueryRow(ctx, `SELECT point_processing_status FROM accurate_databases WHERE id = $1`, dbID).Scan(&status); err != nil {
		return err
	}
	if status != "RUNNING" {
		return nil
	}
	return s.pts.Enqueue(ctx, tx, reason, doIDs...)
}

// submit membuat pengajuan maker-checker dan membalas 202 dengan ApprovalRequest.
func (s *Service) submit(w http.ResponseWriter, r *http.Request, tx pgx.Tx, in admin.ApprovalInput) error {
	p := admin.PrincipalFrom(r.Context())
	row, _, err := s.adm.CreateApproval(r.Context(), tx, p, in)
	if err != nil {
		return err
	}
	v, err := s.adm.ApprovalView(r.Context(), tx, p, row)
	if err != nil {
		return err
	}
	httpx.Data(w, 202, v, nil)
	return nil
}
