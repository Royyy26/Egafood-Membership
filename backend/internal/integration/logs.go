package integration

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
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/platform/jobs"
)

// Log & error sinkron (A-28, dokumen 23 §4.1). Semua daftar dibatasi data scope admin.

const entitySyncError = "sync_record_error"

var (
	runEntities = map[string]bool{"CUSTOMER": true, "ITEM": true, "DELIVERY_ORDER": true, "SALES_INVOICE": true, "SALES_RETURN": true, entityReconcile: true}
	runTriggers = map[string]bool{"SCHEDULED": true, "MANUAL": true, "WEBHOOK": true, "RECONCILE": true, "BACKFILL": true, "RESYNC_RANGE": true}
	runStatuses = map[string]bool{"RUNNING": true, "SUCCEEDED": true, "PARTIAL": true, "FAILED": true, "CANCELLED": true}
	errStatuses = map[string]bool{"OPEN": true, "RETRIED": true, "IGNORED": true, "RESOLVED": true}
	errEntities = map[string]bool{"CUSTOMER": true, "ITEM": true, "DELIVERY_ORDER": true, "SALES_INVOICE": true, "SALES_RETURN": true}
	// DELIVERY_ORDER tidak bisa dicoba ulang sejak V-1 (dokumen 48): DO tidak disinkron lagi.
	retryEntity  = map[string]accurate.Entity{entityReconcile: accurate.SalesInvoice, "SALES_INVOICE": accurate.SalesInvoice, "SALES_RETURN": accurate.SalesReturn}
	errReasonMin = 5
	errReasonMax = 500
)

// docEntity: error dari run rekonsiliasi dicatat dengan entitas run; tampil sebagai faktur (dokumen poin, V-1).
func docEntity(e string) string {
	if e == entityReconcile {
		return "SALES_INVOICE"
	}
	return e
}

// scopeArg: nil = semua database; selain itu daftar ID internal yang boleh dilihat.
func scopeArg(p *admin.Principal) []int64 {
	if p.AllDatabases {
		return nil
	}
	return scopeIDs(p)
}

// dbFilter membaca database_id (boleh berulang) sebagai public_id. ID yang tidak dikenal tidak cocok dengan baris
// mana pun, sama seperti database di luar scope.
func dbFilter(r *http.Request) ([]uuid.UUID, error) {
	var out []uuid.UUID
	for _, raw := range r.URL.Query()["database_id"] {
		for _, part := range strings.Split(raw, ",") {
			id, err := uuid.Parse(strings.TrimSpace(part))
			if err != nil {
				return nil, httpx.Fields{"database_id": "INVALID"}.Err()
			}
			out = append(out, id)
		}
	}
	return out, nil
}

func enumQuery(r *http.Request, name string, allowed map[string]bool) (*string, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	if !allowed[v] {
		return nil, httpx.Fields{name: "INVALID"}.Err()
	}
	return &v, nil
}

func timeQuery(r *http.Request, name string) (*time.Time, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil, httpx.Fields{name: "INVALID_FORMAT"}.Err()
	}
	return &t, nil
}

func (s *Service) cursorQuery(r *http.Request) (*int64, error) {
	c := r.URL.Query().Get("cursor")
	if c == "" {
		return nil, nil
	}
	id, err := s.runIDs.Decode(c)
	if err != nil {
		return nil, httpx.Fields{"cursor": "INVALID"}.Err()
	}
	return &id, nil
}

// ---- run ----

type runItem struct {
	ID             uuid.UUID        `json:"id"`
	Company        admin.CompanyRef `json:"company"`
	Entity         string           `json:"entity"`
	TriggerType    string           `json:"trigger_type"`
	TriggeredBy    *admin.AdminRef  `json:"triggered_by"`
	RangeFrom      *string          `json:"range_from"`
	RangeTo        *string          `json:"range_to"`
	Status         string           `json:"status"`
	StartedAt      time.Time        `json:"started_at"`
	FinishedAt     *time.Time       `json:"finished_at"`
	FetchedCount   int              `json:"fetched_count"`
	CreatedCount   int              `json:"created_count"`
	UpdatedCount   int              `json:"updated_count"`
	UnchangedCount int              `json:"unchanged_count"`
	FailedCount    int              `json:"failed_count"`
	ErrorCode      *string          `json:"error_code"`
	ErrorSummary   *string          `json:"error_summary"`
	Errors         []syncErrorItem  `json:"errors,omitempty"`
	internalID     int64
}

const runSelect = `
	SELECT r.id, d.public_id, d.alias, r.entity, r.trigger_type, au.public_id, au.name,
	       to_char(r.range_from, 'YYYY-MM-DD'), to_char(r.range_to, 'YYYY-MM-DD'), r.status, r.started_at, r.finished_at,
	       r.fetched_count, r.created_count, r.updated_count, r.unchanged_count, r.failed_count, r.error_code, r.error_summary
	FROM sync_runs r
	JOIN accurate_databases d ON d.id = r.accurate_database_id
	LEFT JOIN admin_users au ON au.id = r.triggered_by_admin_id`

func (s *Service) scanRun(row pgx.Row) (runItem, error) {
	var v runItem
	var byID *uuid.UUID
	var byName *string
	err := row.Scan(&v.internalID, &v.Company.DatabaseID, &v.Company.Name, &v.Entity, &v.TriggerType, &byID, &byName,
		&v.RangeFrom, &v.RangeTo, &v.Status, &v.StartedAt, &v.FinishedAt, &v.FetchedCount, &v.CreatedCount,
		&v.UpdatedCount, &v.UnchangedCount, &v.FailedCount, &v.ErrorCode, &v.ErrorSummary)
	if err != nil {
		return v, err
	}
	v.ID = s.runIDs.UUID(v.internalID)
	if byID != nil {
		v.TriggeredBy = &admin.AdminRef{ID: *byID, Name: *byName}
	}
	return v, nil
}

func (s *Service) handleListRuns(w http.ResponseWriter, r *http.Request) error {
	p := admin.PrincipalFrom(r.Context())
	limit, err := httpx.IntQuery(r, "limit", 50, 1, 100)
	if err != nil {
		return err
	}
	dbs, err := dbFilter(r)
	if err != nil {
		return err
	}
	entity, err := enumQuery(r, "entity", runEntities)
	if err != nil {
		return err
	}
	trigger, err := enumQuery(r, "trigger_type", runTriggers)
	if err != nil {
		return err
	}
	status, err := enumQuery(r, "status", runStatuses)
	if err != nil {
		return err
	}
	from, err := timeQuery(r, "from")
	if err != nil {
		return err
	}
	to, err := timeQuery(r, "to")
	if err != nil {
		return err
	}
	before, err := s.cursorQuery(r)
	if err != nil {
		return err
	}
	// Kursor = ID run terakhir di halaman sebelumnya; urutan (started_at, id) menurun.
	rows, err := s.pool.Query(r.Context(), runSelect+`
		WHERE ($1::bigint[] IS NULL OR d.id = ANY($1))
		  AND ($2::uuid[] IS NULL OR d.public_id = ANY($2))
		  AND ($3::text IS NULL OR r.entity = $3)
		  AND ($4::text IS NULL OR r.trigger_type = $4)
		  AND ($5::text IS NULL OR r.status = $5)
		  AND ($6::timestamptz IS NULL OR r.started_at >= $6)
		  AND ($7::timestamptz IS NULL OR r.started_at < $7)
		  AND ($8::bigint IS NULL OR (r.started_at, r.id) < (SELECT started_at, id FROM sync_runs WHERE id = $8))
		ORDER BY r.started_at DESC, r.id DESC LIMIT $9`,
		scopeArg(p), nilUUIDs(dbs), entity, trigger, status, from, to, before, limit+1)
	if err != nil {
		return err
	}
	out := []runItem{}
	for rows.Next() {
		v, err := s.scanRun(rows)
		if err != nil {
			rows.Close()
			return err
		}
		out = append(out, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	var next *string
	if len(out) > limit {
		out = out[:limit]
		c := s.runIDs.Encode(out[limit-1].internalID)
		next = &c
	}
	httpx.Data(w, 200, out, map[string]any{"next_cursor": next})
	return nil
}

func nilUUIDs(v []uuid.UUID) []uuid.UUID {
	if len(v) == 0 {
		return nil
	}
	return v
}

func (s *Service) handleGetRun(w http.ResponseWriter, r *http.Request) error {
	p := admin.PrincipalFrom(r.Context())
	pub, err := uuid.Parse(chi.URLParam(r, "run_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	id, err := s.runIDs.FromUUID(pub)
	if err != nil {
		return httpx.ErrNotFound()
	}
	v, err := s.scanRun(s.pool.QueryRow(r.Context(), runSelect+` WHERE r.id = $1 AND ($2::bigint[] IS NULL OR d.id = ANY($2))`,
		id, scopeArg(p)))
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.ErrNotFound()
	}
	if err != nil {
		return err
	}
	v.Errors, _, err = s.queryErrors(r.Context(), p, errorFilter{runID: &id}, 50)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, v, nil)
	return nil
}

// ---- error per dokumen ----

type syncErrorItem struct {
	ID             uuid.UUID        `json:"id"`
	Company        admin.CompanyRef `json:"company"`
	Entity         string           `json:"entity"`
	AccurateID     *int64           `json:"accurate_id"`
	DocumentNumber *string          `json:"document_number"`
	ErrorCode      string           `json:"error_code"`
	Message        string           `json:"message"`
	Status         string           `json:"status"`
	RunID          uuid.UUID        `json:"run_id"`
	CreatedAt      time.Time        `json:"created_at"`
	ResolvedAt     *time.Time       `json:"resolved_at"`
	ResolvedBy     *admin.AdminRef  `json:"resolved_by"`
	ResolutionNote *string          `json:"resolution_note"`
	HasPayload     bool             `json:"has_payload"`
	CanRetry       bool             `json:"can_retry"`
	internalID     int64
	dbID           int64
	rawID          *int64
}

type errorFilter struct {
	runID  *int64
	id     *int64
	status *string
	entity *string
	code   *string
	dbs    []uuid.UUID
	before *int64
}

// Nomor dokumen dibaca dari tabel dokumen yang sudah tersimpan; dokumen yang gagal dibaca tidak punya nomor.
const errorSelect = `
	SELECT e.id, d.id, d.public_id, d.alias, e.entity, e.accurate_id,
	       CASE e.entity
	         WHEN 'DELIVERY_ORDER' THEN (SELECT o.do_number FROM delivery_orders o
	              WHERE o.accurate_database_id = e.accurate_database_id AND o.accurate_do_id = e.accurate_id)
	         WHEN 'RECONCILE_DELIVERY_ORDER' THEN (SELECT o.do_number FROM delivery_orders o
	              WHERE o.accurate_database_id = e.accurate_database_id AND o.accurate_do_id = e.accurate_id)
	         WHEN 'SALES_INVOICE' THEN (SELECT o.do_number FROM delivery_orders o
	              WHERE o.accurate_database_id = e.accurate_database_id AND o.accurate_do_id = e.accurate_id)
	         WHEN 'SALES_RETURN' THEN (SELECT x.return_number FROM sales_returns x
	              WHERE x.accurate_database_id = e.accurate_database_id AND x.accurate_return_id = e.accurate_id)
	         WHEN 'CUSTOMER' THEN (SELECT c.customer_no FROM accurate_customers c
	              WHERE c.accurate_database_id = e.accurate_database_id AND c.accurate_customer_id = e.accurate_id)
	         WHEN 'ITEM' THEN (SELECT it.item_no FROM accurate_items it
	              WHERE it.accurate_database_id = e.accurate_database_id AND it.accurate_item_id = e.accurate_id)
	       END,
	       e.error_code, e.message, e.status, e.sync_run_id, e.created_at, e.resolved_at, au.public_id, au.name,
	       e.resolution_note, e.raw_document_id
	FROM sync_record_errors e
	JOIN accurate_databases d ON d.id = e.accurate_database_id
	LEFT JOIN admin_users au ON au.id = e.resolved_by_admin_id`

const errorWhere = `
	WHERE ($1::bigint[] IS NULL OR d.id = ANY($1))
	  AND ($2::bigint IS NULL OR e.sync_run_id = $2)
	  AND ($3::bigint IS NULL OR e.id = $3)
	  AND ($4::text IS NULL OR e.status = $4)
	  AND ($5::text IS NULL OR e.entity = $5 OR ($5 = 'SALES_INVOICE' AND e.entity = 'RECONCILE_DELIVERY_ORDER'))
	  AND ($6::text IS NULL OR e.error_code = $6)
	  AND ($7::uuid[] IS NULL OR d.public_id = ANY($7))`

func (s *Service) queryErrors(ctx context.Context, p *admin.Principal, f errorFilter, limit int) ([]syncErrorItem, bool, error) {
	rows, err := s.pool.Query(ctx, errorSelect+errorWhere+`
		  AND ($8::bigint IS NULL OR (e.created_at, e.id) < (SELECT created_at, id FROM sync_record_errors WHERE id = $8))
		ORDER BY e.created_at DESC, e.id DESC LIMIT $9`,
		scopeArg(p), f.runID, f.id, f.status, f.entity, f.code, nilUUIDs(f.dbs), f.before, limit+1)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	out := []syncErrorItem{}
	for rows.Next() {
		var v syncErrorItem
		var runID int64
		var byID *uuid.UUID
		var byName *string
		if err := rows.Scan(&v.internalID, &v.dbID, &v.Company.DatabaseID, &v.Company.Name, &v.Entity, &v.AccurateID,
			&v.DocumentNumber, &v.ErrorCode, &v.Message, &v.Status, &runID, &v.CreatedAt, &v.ResolvedAt, &byID, &byName,
			&v.ResolutionNote, &v.rawID); err != nil {
			return nil, false, err
		}
		_, retryable := retryEntity[v.Entity]
		v.Entity = docEntity(v.Entity)
		v.ID = s.errIDs.UUID(v.internalID)
		v.RunID = s.runIDs.UUID(runID)
		v.HasPayload = v.rawID != nil
		v.CanRetry = retryable && v.AccurateID != nil && v.Status == "OPEN"
		if byID != nil {
			v.ResolvedBy = &admin.AdminRef{ID: *byID, Name: *byName}
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	more := len(out) > limit
	if more {
		out = out[:limit]
	}
	return out, more, nil
}

func (s *Service) handleListErrors(w http.ResponseWriter, r *http.Request) error {
	p := admin.PrincipalFrom(r.Context())
	limit, err := httpx.IntQuery(r, "limit", 50, 1, 100)
	if err != nil {
		return err
	}
	f := errorFilter{}
	if f.dbs, err = dbFilter(r); err != nil {
		return err
	}
	if f.status, err = enumQuery(r, "status", errStatuses); err != nil {
		return err
	}
	if r.URL.Query().Get("status") == "" {
		open := "OPEN" // bawaan: error terbuka (A-28.3)
		f.status = &open
	}
	if f.entity, err = enumQuery(r, "entity", errEntities); err != nil {
		return err
	}
	if c := strings.TrimSpace(r.URL.Query().Get("error_code")); c != "" {
		f.code = &c
	}
	if c := r.URL.Query().Get("cursor"); c != "" {
		id, err := s.errIDs.Decode(c)
		if err != nil {
			return httpx.Fields{"cursor": "INVALID"}.Err()
		}
		f.before = &id
	}
	out, more, err := s.queryErrors(r.Context(), p, f, limit)
	if err != nil {
		return err
	}
	var total int64
	if err := s.pool.QueryRow(r.Context(), `SELECT count(*) FROM sync_record_errors e
		JOIN accurate_databases d ON d.id = e.accurate_database_id`+errorWhere,
		scopeArg(p), nil, nil, f.status, f.entity, f.code, nilUUIDs(f.dbs)).Scan(&total); err != nil {
		return err
	}
	var next *string
	if more {
		c := s.errIDs.Encode(out[len(out)-1].internalID)
		next = &c
	}
	httpx.Data(w, 200, out, map[string]any{"next_cursor": next, "total": total})
	return nil
}

// errorParam memuat satu error dari path, dalam data scope admin.
func (s *Service) errorParam(r *http.Request) (*syncErrorItem, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "error_id"))
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	id, err := s.errIDs.FromUUID(pub)
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	out, _, err := s.queryErrors(r.Context(), admin.PrincipalFrom(r.Context()), errorFilter{id: &id}, 1)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, httpx.ErrNotFound()
	}
	return &out[0], nil
}

// handlePayload: payload asli dokumen. Berisi data pribadi customer, jadi setiap pembukaan dicatat (RAL-5 b).
func (s *Service) handlePayload(w http.ResponseWriter, r *http.Request) error {
	v, err := s.errorParam(r)
	if err != nil {
		return err
	}
	if v.rawID == nil {
		return httpx.ErrNotFound()
	}
	var out struct {
		Payload   json.RawMessage `json:"payload"`
		FetchedAt time.Time       `json:"fetched_at"`
		Source    string          `json:"source"`
	}
	if err := s.pool.QueryRow(r.Context(), `SELECT payload, fetched_at, source FROM accurate_raw_documents WHERE id = $1`,
		*v.rawID).Scan(&out.Payload, &out.FetchedAt, &out.Source); err != nil {
		return err
	}
	p := admin.PrincipalFrom(r.Context())
	if err := admin.Audit(r.Context(), s.pool, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID,
		Action: "sync_error.payload_view", EntityType: entitySyncError, EntityID: v.ID.String(), DBID: &v.dbID,
		After: map[string]any{"entity": v.Entity, "accurate_id": v.AccurateID}}); err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) handleIgnore(w http.ResponseWriter, r *http.Request) error {
	v, err := s.errorParam(r)
	if err != nil {
		return err
	}
	var body struct {
		Reason *string `json:"reason"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	reason, err := requiredReason(body.Reason)
	if err != nil {
		return err
	}
	p := admin.PrincipalFrom(r.Context())
	err = db.InTx(r.Context(), s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `UPDATE sync_record_errors SET status = 'IGNORED', resolution_note = $2,
			resolved_by_admin_id = $3, resolved_at = $4 WHERE id = $1 AND status = 'OPEN'`, v.internalID, reason, p.AdminID, s.now())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.ErrConflict("error tidak lagi terbuka")
		}
		return admin.Audit(r.Context(), tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID,
			Action: "sync_error.ignore", EntityType: entitySyncError, EntityID: v.ID.String(), DBID: &v.dbID,
			Before: map[string]any{"status": "OPEN"}, After: map[string]any{"status": "IGNORED", "reason": reason}})
	})
	if err != nil {
		return err
	}
	nv, err := s.errorParam(r)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, nv, nil)
	return nil
}

func requiredReason(in *string) (string, error) {
	t, code := reasonCode(in)
	if code != "" {
		return "", httpx.Fields{"reason": code}.Err()
	}
	return t, nil
}

// reasonCode memeriksa alasan wajib 5–500 karakter; code kosong bila valid.
func reasonCode(in *string) (string, string) {
	if in == nil {
		return "", "REQUIRED"
	}
	t := strings.TrimSpace(*in)
	switch n := utf8.RuneCountInString(t); {
	case n < errReasonMin:
		return "", "TOO_SHORT"
	case n > errReasonMax:
		return "", "TOO_LONG"
	}
	return t, ""
}

// ---- coba ulang satu dokumen ----

type RetryDocArgs struct {
	ErrorID int64 `json:"error_id" river:"unique"`
	AdminID int64 `json:"admin_id"`
}

func (RetryDocArgs) Kind() string { return "accurate.retry_document" }

func (s *Service) handleRetry(w http.ResponseWriter, r *http.Request) error {
	v, err := s.errorParam(r)
	if err != nil {
		return err
	}
	if !admin.ValidIdempotencyKey(r.Header.Get("Idempotency-Key")) {
		return httpx.Fields{"Idempotency-Key": "INVALID"}.Err()
	}
	switch {
	case v.Status != "OPEN":
		return httpx.ErrConflict("error tidak lagi terbuka")
	case !v.CanRetry:
		// Customer dan Item tidak punya pengambilan satu dokumen di adapter (RAL-6).
		return httpx.Fields{"entity": "NOT_RETRYABLE"}.Err()
	}
	var integration, account string
	if err := s.pool.QueryRow(r.Context(), `SELECT d.integration_status, a.connection_status FROM accurate_databases d
		JOIN accurate_accounts a ON a.id = d.accurate_account_id WHERE d.id = $1`, v.dbID).Scan(&integration, &account); err != nil {
		return err
	}
	switch {
	case integration != "ACTIVE":
		return httpx.ErrConflict("database tidak aktif")
	case account != "CONNECTED":
		return httpx.E(409, "ACCURATE_DISCONNECTED", "akun Accurate tidak terhubung")
	}
	p := admin.PrincipalFrom(r.Context())
	err = db.InTx(r.Context(), s.pool, func(tx pgx.Tx) error {
		res, err := s.jobs.InsertTx(r.Context(), tx, RetryDocArgs{ErrorID: v.internalID, AdminID: p.AdminID},
			&river.InsertOpts{MaxAttempts: maxAttempts, UniqueOpts: jobs.ActiveUnique})
		if err != nil {
			return err
		}
		if res.UniqueSkippedAsDuplicate {
			return nil // klik ganda: job yang sama sudah antre
		}
		return admin.Audit(r.Context(), tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID,
			Action: "sync_error.retry", EntityType: entitySyncError, EntityID: v.ID.String(), DBID: &v.dbID,
			After: map[string]any{"entity": v.Entity, "accurate_id": v.AccurateID}})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 202, map[string]any{"error": v, "queued": true}, nil)
	return nil
}

// RetryDocument mengambil ulang satu dokumen dalam run MANUAL baru. Cursor tidak berubah. Hasil:
// tidak ada error baru untuk dokumen itu → RESOLVED; ada error baru → RETRIED (error baru tetap OPEN);
// run gagal (mis. sesi) → error tetap OPEN.
func (s *Service) RetryDocument(ctx context.Context, errID, adminID int64) error {
	var dbID int64
	var entity, status string
	var accID *int64
	err := s.pool.QueryRow(ctx, `SELECT accurate_database_id, entity, accurate_id, status FROM sync_record_errors WHERE id = $1`,
		errID).Scan(&dbID, &entity, &accID, &status)
	if err != nil {
		return err
	}
	e, ok := retryEntity[entity]
	if status != "OPEN" || !ok || accID == nil {
		return errSkip
	}
	r, c, unlock, err := s.prepare(ctx, dbID, string(e), "MANUAL", &adminID, nil, nil)
	if err != nil {
		return err
	}
	defer unlock()
	r.counts.fetched++
	runErr := s.fetchOne(ctx, r, &c, e, *accID)
	if cerr := s.closeRun(ctx, r, "", runErr); cerr != nil {
		return errors.Join(runErr, cerr)
	}
	if runErr != nil {
		return runErr
	}
	ctx = context.WithoutCancel(ctx)
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var again bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sync_record_errors WHERE sync_run_id = $1 AND accurate_id = $2)`,
			r.id, *accID).Scan(&again); err != nil {
			return err
		}
		next := "RESOLVED"
		if again {
			next = "RETRIED"
		}
		// Di run ini error sudah ditutup sistem tanpa admin: RETRIED oleh supersedeOpen bila gagal lagi, RESOLVED oleh
		// resolveOpen bila berhasil (I3-8). Admin yang meminta Coba ulang tetap dicatat.
		tag, err := tx.Exec(ctx, `UPDATE sync_record_errors SET status = $2, resolved_by_admin_id = $3, resolved_at = $4
			WHERE id = $1 AND (status = 'OPEN' OR (status IN ('RETRIED', 'RESOLVED') AND resolved_by_admin_id IS NULL))`,
			errID, next, adminID, s.now())
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "SYSTEM", Action: "sync_error.retry_result",
			EntityType: entitySyncError, EntityID: s.errIDs.UUID(errID).String(), DBID: &dbID,
			After: map[string]any{"status": next, "run_id": s.runIDs.UUID(r.id).String()}})
	})
}

type retryDocWorker struct {
	river.WorkerDefaults[RetryDocArgs]
	s *Service
}

func (w *retryDocWorker) Work(ctx context.Context, j *river.Job[RetryDocArgs]) error {
	return retryWhenBusy(w.s.RetryDocument(ctx, j.Args.ErrorID, j.Args.AdminID), j.Attempt)
}
