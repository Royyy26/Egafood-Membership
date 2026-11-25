// Package programs: program poin, versi aturan, produk program, dan customer dikecualikan (tahap I-3b2, dokumen 29
// §3; hi-fi A-19–A-21, dokumen 28). Paket ini hanya mengubah konfigurasi; poin dihitung oleh paket points, dan
// perubahan yang berdampak poin berjalan lewat maker-checker (PP-5, PP-9, POINT_RULE_CHANGE).
package programs

import (
	"context"
	"encoding/json"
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
)

const (
	entityProgram  = "loyalty_program"
	entityDatabase = "accurate_database"
	// ExcludedIDLabel: label codec ID publik customer dikecualikan.
	ExcludedIDLabel = "excluded_customer"
	reasonMin       = 5
	reasonMax       = 500
	// ReasonDatePassed: catatan pembatalan sistem (I3b-5).
	ReasonDatePassed = "Lewat tanggal berlaku"
)

// Requeuer: mengantrekan evaluasi ulang DO (paket points).
type Requeuer interface {
	Enqueue(ctx context.Context, tx pgx.Tx, reason string, doIDs ...int64) error
}

type Service struct {
	pool  *pgxpool.Pool
	adm   *admin.Service
	pts   Requeuer
	exIDs *opaque.Codec
	// itemCursor: kursor daftar item (A-20.1).
	itemCursor *opaque.Codec
	now        func() time.Time
	batchQ     BatchQueuer
}

// BatchQueuer: mengantrekan points.evaluate_batch untuk satu database (DO yang belum dievaluasi).
type BatchQueuer interface {
	QueueBatch(ctx context.Context, tx pgx.Tx, dbID int64) error
}

func New(pool *pgxpool.Pool, adm *admin.Service, pts Requeuer, batch BatchQueuer, cfg *config.Config) (*Service, error) {
	ex, err := opaque.New(cfg.DataEncryptionKey, ExcludedIDLabel)
	if err != nil {
		return nil, err
	}
	ic, err := opaque.New(cfg.DataEncryptionKey, "accurate_item_cursor")
	if err != nil {
		return nil, err
	}
	s := &Service{pool: pool, adm: adm, pts: pts, exIDs: ex, itemCursor: ic, now: time.Now, batchQ: batch}
	for t, e := range map[string]admin.Executor{
		"POINT_RULE_CHANGE":        ruleExecutor{s},
		"PROGRAM_CHANGE":           programExecutor{s},
		"ELIGIBLE_PRODUCTS_CHANGE": productsExecutor{s},
	} {
		if err := adm.RegisterExecutor(t, e); err != nil {
			return nil, err
		}
	}
	adm.RegisterEntityResolver(entityProgram, func(ctx context.Context, q db.Q, ids []int64) (map[int64]uuid.UUID, error) {
		return resolve(ctx, q, `SELECT id, public_id FROM loyalty_programs WHERE id = ANY($1)`, ids)
	})
	return s, nil
}

func resolve(ctx context.Context, q db.Q, sql string, ids []int64) (map[int64]uuid.UUID, error) {
	rows, err := q.Query(ctx, sql, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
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
}

// SetClock untuk uji.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Mount memasang /admin/programs, /admin/accurate-items, /admin/accurate-customers, /admin/excluded-customers.
func (s *Service) Mount(r chi.Router) {
	w := httpx.Wrap
	r.Group(func(r chi.Router) {
		r.Use(s.adm.Authenticate)
		const p = "/admin/programs"
		r.With(admin.Require("point_rules:view")).Get(p, w(s.handleListPrograms))
		r.With(admin.Require("point_rules:edit")).Post(p, w(s.handleCreateProgram))
		r.With(admin.Require("point_rules:view")).Get(p+"/{program_id}", w(s.handleGetProgram))
		r.With(admin.Require("point_rules:edit")).Patch(p+"/{program_id}", w(s.handlePatchProgram))
		r.With(admin.Require("point_rules:edit")).Post(p+"/{program_id}/activate", w(s.handleActivateProgram))
		r.With(admin.Require("point_rules:view")).Get(p+"/{program_id}/rule-versions", w(s.handleListRules))
		r.With(admin.Require("point_rules:edit")).Post(p+"/{program_id}/rule-versions", w(s.handleCreateRule))
		r.With(admin.Require("eligible_products:view")).Get(p+"/{program_id}/eligible-products", w(s.handleListProducts))
		r.With(admin.Require("eligible_products:edit")).Post(p+"/{program_id}/eligible-products/changes", w(s.handleProductChange))
		r.With(admin.Require("eligible_products:view")).Get("/admin/accurate-items", w(s.handleItems))
		r.With(admin.Require("excluded_customers:edit")).Get("/admin/accurate-customers", w(s.handleCustomers))
		const ex = "/admin/excluded-customers"
		r.With(admin.Require("excluded_customers:view")).Get(ex, w(s.handleListExcluded))
		r.With(admin.Require("excluded_customers:edit")).Post(ex, w(s.handleCreateExcluded))
		r.With(admin.Require("excluded_customers:edit")).Post(ex+"/{excluded_id}/end", w(s.handleEndExcluded))
		r.With(admin.Require("excluded_customers:edit")).Post(ex+"/{excluded_id}/cancel", w(s.handleCancelExcluded))
	})
}

// ---- tanggal ----

// Date: tanggal bisnis "YYYY-MM-DD" (DATE di database).
type Date struct{ time.Time }

func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(d.Format(time.DateOnly)) }

func dateOf(t time.Time) time.Time {
	t = t.In(time.Local)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// today: tanggal bisnis hari ini; zona sama dengan mesin poin (zona server, dokumen 26).
func (s *Service) today() time.Time { return dateOf(s.now()) }

func (s *Service) tomorrow() time.Time { return s.today().AddDate(0, 0, 1) }

func parseDate(field, v string, f httpx.Fields) *time.Time {
	if strings.TrimSpace(v) == "" {
		f.Add(field, "REQUIRED")
		return nil
	}
	t, err := time.Parse(time.DateOnly, v)
	if err != nil {
		f.Add(field, "INVALID_FORMAT")
		return nil
	}
	return &t
}

func dptr(t *time.Time) *Date {
	if t == nil {
		return nil
	}
	return &Date{*t}
}

// ---- teks ----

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

// ---- database ----

type dbRef struct {
	ID          int64
	PublicID    uuid.UUID
	Alias       string
	Integration string
	Points      string
}

// dbParam membaca database_id (public_id). Tidak dikenal atau di luar cakupan → 404.
func (s *Service) dbParam(ctx context.Context, q db.Q, v string, required bool) (*dbRef, error) {
	if v == "" {
		if required {
			return nil, httpx.Fields{"database_id": "REQUIRED"}.Err()
		}
		return nil, nil
	}
	pub, err := uuid.Parse(v)
	if err != nil {
		return nil, httpx.Fields{"database_id": "INVALID"}.Err()
	}
	d := &dbRef{}
	err = q.QueryRow(ctx, `SELECT id, public_id, alias, integration_status, point_processing_status
		FROM accurate_databases WHERE public_id = $1`, pub).Scan(&d.ID, &d.PublicID, &d.Alias, &d.Integration, &d.Points)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !admin.PrincipalFrom(ctx).InScope(d.ID)) {
		return nil, httpx.ErrNotFound()
	}
	return d, err
}

func company(d *dbRef) admin.CompanyRef {
	return admin.CompanyRef{DatabaseID: d.PublicID, Name: d.Alias}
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

func decodePayload(req *admin.ApprovalRow, v any) error {
	if err := json.Unmarshal(req.Payload, v); err != nil {
		return err
	}
	return nil
}

func audit(ctx context.Context, q db.Q, actor int64, action, entityType, entityID string, dbID *int64, before, after any) error {
	return admin.Audit(ctx, q, admin.AuditEntry{ActorType: "ADMIN", ActorID: &actor, Action: action,
		EntityType: entityType, EntityID: entityID, DBID: dbID, Before: before, After: after})
}

// requeueFrom: DO di database yang poinnya berjalan, bertanggal mulai from, dihitung ulang (konfigurasi baru
// berlaku surut hanya untuk konfigurasi pertama dan aktivasi program; dokumen 32 I3b2-3).
func (s *Service) requeueFrom(ctx context.Context, tx pgx.Tx, dbID *int64, from time.Time, to *time.Time) error {
	rows, err := tx.Query(ctx, `WITH u AS (UPDATE delivery_orders d SET last_evaluated_at = NULL
		FROM accurate_databases a WHERE a.id = d.accurate_database_id AND a.point_processing_status = 'RUNNING'
		  AND ($1::bigint IS NULL OR d.accurate_database_id = $1) AND d.trans_date >= $2
		  AND ($3::date IS NULL OR d.trans_date <= $3) AND d.processing_status <> 'IGNORED'
		RETURNING d.accurate_database_id) SELECT DISTINCT accurate_database_id FROM u`, dbID, from, to)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return err
	}
	for _, id := range dedupe(ids) {
		if err := s.batchQ.QueueBatch(ctx, tx, id); err != nil {
			return err
		}
	}
	return nil
}

func dedupe(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := ids[:0]
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
