package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Executor menjalankan aksi yang disetujui, di transaksi yang sama dengan perubahan status pengajuan dan
// audit log (dokumen 17 §8.3). Execute wajib memvalidasi ulang payload terhadap data terkini; error *httpx.Error
// (mis. STATE_CONFLICT) membatalkan seluruh transaksi dan diteruskan ke checker.
// Modul pemilik aksi (I-2 dan seterusnya) mendaftarkan executor-nya lewat RegisterExecutor.
type Executor interface {
	Execute(ctx context.Context, tx pgx.Tx, req *ApprovalRow) error
	// Diff menghasilkan tampilan sebelum/sesudah untuk A-29; nil bila tidak ada.
	Diff(ctx context.Context, q db.Q, req *ApprovalRow) ([]DiffItem, error)
}

// Rejecter: executor yang perlu tahu bila pengajuannya ditolak checker (mis. mapping kembali ke antrean dengan
// catatan, I4-6). Dipanggil dalam transaksi keputusan.
type Rejecter interface {
	OnReject(ctx context.Context, tx pgx.Tx, req *ApprovalRow, note *string) error
}

type DiffItem struct {
	Field  string `json:"field"`
	Before any    `json:"before"`
	After  any    `json:"after"`
}

// ApprovalRow adalah baris approval_requests (ID internal; tidak dikirim ke luar).
type ApprovalRow struct {
	ID          int64
	PublicID    uuid.UUID
	ActionType  string
	Status      string
	Payload     json.RawMessage
	Summary     string
	EntityType  *string
	EntityID    *int64
	DBID        *int64
	MakerID     int64
	MakerNote   *string
	CheckerID   *int64
	CheckerNote *string
	CreatedAt   time.Time
	DecidedAt   *time.Time
	// AP-5, AP-6 (dokumen 31).
	DecisionDiff json.RawMessage
	CancelledBy  *string
	CancelReason *string
}

func (s *Service) RegisterExecutor(actionType string, e Executor) error {
	if _, ok := s.cat.CheckerPermission[actionType]; !ok {
		return fmt.Errorf("action_type %s tidak ada di katalog approval_checker_permission", actionType)
	}
	if _, dup := s.executors[actionType]; dup {
		return fmt.Errorf("executor %s sudah terdaftar", actionType)
	}
	s.executors[actionType] = e
	return nil
}

// ApprovalInput: data pengajuan dari modul maker.
type ApprovalInput struct {
	ActionType     string
	Payload        any
	Summary        string
	EntityType     string
	EntityID       *int64
	DBID           *int64
	MakerNote      *string
	IdempotencyKey string
}

// ValidIdempotencyKey: header Idempotency-Key 16–100 karakter (kontrak, parameter IdempotencyKey; IL-11 dokumen 24).
func ValidIdempotencyKey(k string) bool {
	k = strings.TrimSpace(k)
	return len(k) >= 16 && len(k) <= 100
}

// CreateApproval membuat pengajuan dalam transaksi pemanggil. Kunci idempotensi sama + isi sama → pengajuan
// yang sudah ada dikembalikan (created = false); isi berbeda → IDEMPOTENCY_KEY_REUSED.
func (s *Service) CreateApproval(ctx context.Context, tx pgx.Tx, p *Principal, in ApprovalInput) (*ApprovalRow, bool, error) {
	if _, ok := s.cat.CheckerPermission[in.ActionType]; !ok {
		return nil, false, fmt.Errorf("action_type tidak dikenal: %s", in.ActionType)
	}
	if !ValidIdempotencyKey(in.IdempotencyKey) {
		return nil, false, httpx.Fields{"Idempotency-Key": "INVALID"}.Err()
	}
	payload, err := json.Marshal(in.Payload)
	if err != nil {
		return nil, false, err
	}
	if existing, err := approvalByIdem(ctx, tx, p.AdminID, in.IdempotencyKey); err != nil {
		return nil, false, err
	} else if existing != nil {
		if existing.ActionType != in.ActionType || !jsonEqual(existing.Payload, payload) {
			return nil, false, httpx.E(422, "IDEMPOTENCY_KEY_REUSED", "kunci idempotensi dipakai untuk isi berbeda")
		}
		return existing, false, nil
	}
	var entityType *string
	if in.EntityType != "" {
		entityType = &in.EntityType
	}
	pub := newID()
	// SAVEPOINT agar pelanggaran UNIQUE tidak membatalkan transaksi pemanggil.
	sp, err := tx.Begin(ctx)
	if err != nil {
		return nil, false, err
	}
	_, err = sp.Exec(ctx, `
		INSERT INTO approval_requests (public_id, action_type, payload, summary, entity_type, entity_id,
		                               accurate_database_id, maker_admin_id, maker_note, idempotency_key, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		pub, in.ActionType, payload, in.Summary, entityType, in.EntityID, in.DBID, p.AdminID, in.MakerNote,
		in.IdempotencyKey, s.now())
	if err != nil {
		_ = sp.Rollback(ctx)
		switch {
		case db.IsUniqueViolation(err, "approval_requests_one_pending_uq"):
			return nil, false, httpx.E(409, "APPROVAL_ALREADY_PENDING", "sudah ada pengajuan aktif untuk data ini")
		case db.IsUniqueViolation(err, "approval_requests_maker_admin_id_idempotency_key_key"):
			// Permintaan kembar yang bersamaan: kembalikan hasil yang pertama.
			return s.CreateApproval(ctx, tx, p, in)
		}
		return nil, false, err
	}
	if err := sp.Commit(ctx); err != nil {
		return nil, false, err
	}
	row, err := approvalBy(ctx, tx, `a.public_id = $1`, pub)
	if err != nil {
		return nil, false, err
	}
	t, actor := adminActor(p)
	if err := Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: actor, Action: "approval.create",
		EntityType: "approval_request", EntityID: pub.String(), DBID: in.DBID,
		After: map[string]any{"action_type": in.ActionType, "summary": in.Summary}}); err != nil {
		return nil, false, err
	}
	return row, true, nil
}

func jsonEqual(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return bytes.Equal(a, b)
	}
	ax, _ := json.Marshal(x)
	by, _ := json.Marshal(y)
	return bytes.Equal(ax, by)
}

const approvalCols = `a.id, a.public_id, a.action_type, a.status, a.payload, a.summary, a.entity_type, a.entity_id,
	a.accurate_database_id, a.maker_admin_id, a.maker_note, a.checker_admin_id, a.checker_note, a.created_at, a.decided_at,
	a.decision_diff, a.cancelled_by, a.cancel_reason`

func scanApproval(row pgx.Row) (*ApprovalRow, error) {
	a := &ApprovalRow{}
	err := row.Scan(&a.ID, &a.PublicID, &a.ActionType, &a.Status, &a.Payload, &a.Summary, &a.EntityType, &a.EntityID,
		&a.DBID, &a.MakerID, &a.MakerNote, &a.CheckerID, &a.CheckerNote, &a.CreatedAt, &a.DecidedAt,
		&a.DecisionDiff, &a.CancelledBy, &a.CancelReason)
	return a, err
}

func approvalBy(ctx context.Context, q db.Q, cond string, args ...any) (*ApprovalRow, error) {
	a, err := scanApproval(q.QueryRow(ctx, `SELECT `+approvalCols+` FROM approval_requests a WHERE `+cond, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return a, err
}

func approvalByIdem(ctx context.Context, q db.Q, maker int64, key string) (*ApprovalRow, error) {
	return approvalBy(ctx, q, `a.maker_admin_id = $1 AND a.idempotency_key = $2`, maker, key)
}

// visible: checker hanya melihat pengajuan yang izin checker-nya ia punya (atau yang ia ajukan sendiri), dan
// yang databasenya dalam data scope (dokumen 19 §3.2 adminListApprovals, §5.3).
func (s *Service) visible(p *Principal, a *ApprovalRow) bool {
	if a.DBID != nil && !p.InScope(*a.DBID) {
		return false
	}
	return a.MakerID == p.AdminID || p.Has(s.cat.CheckerPermission[a.ActionType])
}

func (s *Service) canDecide(p *Principal, a *ApprovalRow) bool {
	return a.Status == "PENDING" && a.MakerID != p.AdminID && p.Has(s.cat.CheckerPermission[a.ActionType]) &&
		(a.DBID == nil || p.InScope(*a.DBID))
}

type approvalView struct {
	ID          uuid.UUID       `json:"id"`
	ActionType  string          `json:"action_type"`
	Status      string          `json:"status"`
	Summary     string          `json:"summary"`
	Company     *CompanyRef     `json:"company"`
	Entity      any             `json:"entity"`
	Payload     json.RawMessage `json:"payload"`
	Diff        []DiffItem      `json:"diff"`
	Maker       AdminRef        `json:"maker"`
	MakerNote   *string         `json:"maker_note"`
	Checker     *AdminRef       `json:"checker"`
	CheckerNote *string         `json:"checker_note"`
	CreatedAt   time.Time       `json:"created_at"`
	DecidedAt   *time.Time      `json:"decided_at"`
	CanDecide   bool            `json:"can_decide"`
	// AP-9: izin checker jenis ini (permissions.yaml).
	CheckerPermission string `json:"checker_permission"`
	// AP-6: MAKER atau SYSTEM.
	CancelledBy  *string `json:"cancelled_by"`
	CancelReason *string `json:"cancel_reason"`
}

// EntityResolver memetakan entity_id internal ke UUID publik untuk satu entity_type (kontrak memakai UUID).
// Didaftarkan modul pemilik entitas bersama executor-nya. Entitas tanpa resolver tampil sebagai null.
type EntityResolver func(ctx context.Context, q db.Q, ids []int64) (map[int64]uuid.UUID, error)

func (s *Service) RegisterEntityResolver(entityType string, fn EntityResolver) {
	s.resolvers[entityType] = fn
}

type entityRef struct {
	Type string    `json:"type"`
	ID   uuid.UUID `json:"id"`
}

// ApprovalView mengembalikan satu pengajuan dalam bentuk ApprovalRequest kontrak (untuk respons 202 modul lain).
func (s *Service) ApprovalView(ctx context.Context, q db.Q, p *Principal, a *ApprovalRow) (any, error) {
	v, err := s.views(ctx, q, p, []*ApprovalRow{a}, false)
	if err != nil {
		return nil, err
	}
	return v[0], nil
}

// PendingApproval mengembalikan pengajuan PENDING satu jenis untuk satu entitas yang terlihat oleh p, atau nil.
func (s *Service) PendingApproval(ctx context.Context, q db.Q, p *Principal, actionType, entityType string, id int64) (any, error) {
	a, err := approvalBy(ctx, q, `a.status = 'PENDING' AND a.action_type = $1 AND a.entity_type = $2 AND a.entity_id = $3`,
		actionType, entityType, id)
	if err != nil || a == nil || !s.visible(p, a) {
		return nil, err
	}
	return s.ApprovalView(ctx, q, p, a)
}

// PendingApprovals mengembalikan pengajuan PENDING yang terlihat oleh p untuk entitas tertentu, per entity_id.
func (s *Service) PendingApprovals(ctx context.Context, q db.Q, p *Principal, entityType string, ids []int64) (map[int64]any, error) {
	out := map[int64]any{}
	if len(ids) == 0 {
		return out, nil
	}
	rs, err := q.Query(ctx, `SELECT `+approvalCols+` FROM approval_requests a
		WHERE a.status = 'PENDING' AND a.entity_type = $1 AND a.entity_id = ANY($2) ORDER BY a.id`, entityType, ids)
	if err != nil {
		return nil, err
	}
	var rows []*ApprovalRow
	for rs.Next() {
		a, err := scanApproval(rs)
		if err != nil {
			rs.Close()
			return nil, err
		}
		if s.visible(p, a) {
			rows = append(rows, a)
		}
	}
	if err := rs.Err(); err != nil {
		return nil, err
	}
	vs, err := s.views(ctx, q, p, rows, false)
	if err != nil {
		return nil, err
	}
	for i, a := range rows {
		out[*a.EntityID] = vs[i]
	}
	return out, nil
}

// views membentuk respons. entity: approval_requests.entity_id adalah ID internal; UUID publiknya diambil dari
// resolver modul pemilik entitas. Tanpa resolver, entity null.
func (s *Service) views(ctx context.Context, q db.Q, p *Principal, rows []*ApprovalRow, withDiff bool) ([]approvalView, error) {
	adminIDs, dbIDs := []int64{}, []int64{}
	for _, a := range rows {
		adminIDs = append(adminIDs, a.MakerID)
		if a.CheckerID != nil {
			adminIDs = append(adminIDs, *a.CheckerID)
		}
		if a.DBID != nil {
			dbIDs = append(dbIDs, *a.DBID)
		}
	}
	admins := map[int64]AdminRef{}
	if len(adminIDs) > 0 {
		rs, err := q.Query(ctx, `SELECT id, public_id, name FROM admin_users WHERE id = ANY($1)`, adminIDs)
		if err != nil {
			return nil, err
		}
		for rs.Next() {
			var id int64
			var ref AdminRef
			if err := rs.Scan(&id, &ref.ID, &ref.Name); err != nil {
				return nil, err
			}
			admins[id] = ref
		}
		if err := rs.Err(); err != nil {
			return nil, err
		}
	}
	companies := map[int64]CompanyRef{}
	if len(dbIDs) > 0 {
		rs, err := q.Query(ctx, `SELECT id, public_id, alias FROM accurate_databases WHERE id = ANY($1)`, dbIDs)
		if err != nil {
			return nil, err
		}
		for rs.Next() {
			var id int64
			var c CompanyRef
			if err := rs.Scan(&id, &c.DatabaseID, &c.Name); err != nil {
				return nil, err
			}
			companies[id] = c
		}
		if err := rs.Err(); err != nil {
			return nil, err
		}
	}
	entities := map[string]map[int64]uuid.UUID{}
	byType := map[string][]int64{}
	for _, a := range rows {
		if a.EntityType != nil && a.EntityID != nil && s.resolvers[*a.EntityType] != nil {
			byType[*a.EntityType] = append(byType[*a.EntityType], *a.EntityID)
		}
	}
	for t, ids := range byType {
		m, err := s.resolvers[t](ctx, q, ids)
		if err != nil {
			return nil, err
		}
		entities[t] = m
	}
	out := make([]approvalView, 0, len(rows))
	for _, a := range rows {
		v := approvalView{ID: a.PublicID, ActionType: a.ActionType, Status: a.Status, Summary: a.Summary,
			Payload: a.Payload, Maker: admins[a.MakerID], MakerNote: a.MakerNote, CheckerNote: a.CheckerNote,
			CreatedAt: a.CreatedAt, DecidedAt: a.DecidedAt, CanDecide: s.canDecide(p, a),
			CheckerPermission: s.cat.CheckerPermission[a.ActionType], CancelledBy: a.CancelledBy, CancelReason: a.CancelReason}
		if a.DBID != nil {
			c := companies[*a.DBID]
			v.Company = &c
		}
		if a.EntityType != nil && a.EntityID != nil {
			if id, ok := entities[*a.EntityType][*a.EntityID]; ok {
				v.Entity = entityRef{Type: *a.EntityType, ID: id}
			}
		}
		if a.CheckerID != nil {
			c := admins[*a.CheckerID]
			v.Checker = &c
		}
		if withDiff && a.Status != "PENDING" {
			// AP-5: pengajuan selesai memakai salinan saat ditutup, bukan data sekarang.
			if len(a.DecisionDiff) > 0 {
				if err := json.Unmarshal(a.DecisionDiff, &v.Diff); err != nil {
					return nil, err
				}
			}
		} else if withDiff {
			if e := s.executors[a.ActionType]; e != nil {
				d, err := e.Diff(ctx, q, a)
				if err != nil {
					return nil, err
				}
				v.Diff = d
			}
		}
		out = append(out, v)
	}
	return out, nil
}

// handleListApprovals: tab TO_DECIDE / MINE / HISTORY (AP-1, AP-2), filter perusahaan dan rentang tanggal
// keputusan (AP-3), meta.counts untuk angka tab dan badge sidebar (AP-4). Tanpa tab: perilaku lama.
func (s *Service) handleListApprovals(w http.ResponseWriter, r *http.Request) error {
	p := PrincipalFrom(r.Context())
	ctx := r.Context()
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	f := httpx.Fields{}
	status := nilIfEmpty(q.Get("status"))
	if status != nil {
		switch *status {
		case "PENDING", "EXECUTED", "REJECTED", "CANCELLED":
		default:
			f.Add("status", "INVALID")
		}
	}
	actionType := nilIfEmpty(q.Get("action_type"))
	if actionType != nil {
		if _, ok := s.cat.CheckerPermission[*actionType]; !ok {
			f.Add("action_type", "INVALID")
		}
	}
	mine := false
	switch q.Get("mine") {
	case "", "false":
	case "true":
		mine = true
	default:
		f.Add("mine", "INVALID")
	}
	tab := q.Get("tab")
	switch tab {
	case "", "TO_DECIDE", "MINE", "HISTORY":
	default:
		f.Add("tab", "INVALID")
	}
	var dbID *int64
	if v := q.Get("database_id"); v != "" {
		var id int64
		pub, perr := uuid.Parse(v)
		if perr == nil {
			perr = s.pool.QueryRow(ctx, `SELECT id FROM accurate_databases WHERE public_id = $1`, pub).Scan(&id)
		}
		if perr != nil || !p.InScope(id) {
			f.Add("database_id", "INVALID")
		} else {
			dbID = &id
		}
	}
	day := func(k string, add int) *time.Time {
		v := q.Get(k)
		if v == "" {
			return nil
		}
		t, err := time.ParseInLocation(time.DateOnly, v, time.Local)
		if err != nil {
			f.Add(k, "INVALID_FORMAT")
			return nil
		}
		t = t.AddDate(0, 0, add)
		return &t
	}
	from, to := day("decided_from", 0), day("decided_to", 1)
	if from != nil && to != nil && !from.Before(*to) {
		f.Add("decided_to", "BEFORE_START")
	}
	if err := f.Err(); err != nil {
		return err
	}
	types := s.cat.ActionTypesFor(p.Has)
	if types == nil {
		types = []string{}
	}
	// Aturan terlihat sama dengan visible(); TO_DECIDE sama dengan canDecide().
	base := `
		WHERE (a.maker_admin_id = $1 OR a.action_type = ANY($2))
		  AND ($3::bigint[] IS NULL OR a.accurate_database_id IS NULL OR a.accurate_database_id = ANY($3))`
	const toDecide = ` AND a.status = 'PENDING' AND a.maker_admin_id <> $1 AND a.action_type = ANY($2)`
	where := base + `
		  AND ($4::text IS NULL OR a.status = $4)
		  AND ($5::text IS NULL OR a.action_type = $5)
		  AND (NOT $6 OR a.maker_admin_id = $1)
		  AND ($7::bigint IS NULL OR a.accurate_database_id = $7)
		  AND ($8::timestamptz IS NULL OR a.decided_at >= $8)
		  AND ($9::timestamptz IS NULL OR a.decided_at < $9)`
	order := `(a.status = 'PENDING') DESC, a.created_at DESC, a.id DESC`
	switch tab {
	case "TO_DECIDE":
		where += toDecide
		order = `a.created_at ASC, a.id ASC`
	case "MINE":
		where += ` AND a.maker_admin_id = $1`
	case "HISTORY":
		where += ` AND a.status <> 'PENDING'`
		order = `a.decided_at DESC, a.id DESC`
	}
	args := []any{p.AdminID, types, p.scopeFilter(), status, actionType, mine, dbID, from, to}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM approval_requests a`+where, args...).Scan(&total); err != nil {
		return err
	}
	counts := map[string]int{}
	var nDecide, nMine int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE TRUE`+toDecide+`),
		  count(*) FILTER (WHERE a.status = 'PENDING' AND a.maker_admin_id = $1)
		FROM approval_requests a`+base, p.AdminID, types, p.scopeFilter()).Scan(&nDecide, &nMine); err != nil {
		return err
	}
	counts["TO_DECIDE"], counts["MINE_PENDING"] = nDecide, nMine
	rs, err := s.pool.Query(ctx, `SELECT `+approvalCols+` FROM approval_requests a`+where+`
		ORDER BY `+order+` LIMIT $10 OFFSET $11`, append(args, size, (page-1)*size)...)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rs, func(row pgx.CollectableRow) (*ApprovalRow, error) { return scanApproval(row) })
	if err != nil {
		return err
	}
	views, err := s.views(ctx, s.pool, p, list, false)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, views, map[string]any{"page": page, "page_size": size, "total": total, "counts": counts})
	return nil
}

func (s *Service) approvalParam(ctx context.Context, q db.Q, r *http.Request, p *Principal, lock bool) (*ApprovalRow, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "approval_id"))
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	cond := `a.public_id = $1`
	if lock {
		cond += ` FOR UPDATE`
	}
	a, err := approvalBy(ctx, q, cond, pub)
	if err != nil {
		return nil, err
	}
	if a == nil || !s.visible(p, a) {
		return nil, httpx.ErrNotFound()
	}
	return a, nil
}

func (s *Service) handleGetApproval(w http.ResponseWriter, r *http.Request) error {
	p := PrincipalFrom(r.Context())
	a, err := s.approvalParam(r.Context(), s.pool, r, p, false)
	if err != nil {
		return err
	}
	v, err := s.views(r.Context(), s.pool, p, []*ApprovalRow{a}, true)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, v[0], nil)
	return nil
}

// decide menjalankan setujui atau tolak. Urutan pemeriksaan: ada dan terlihat (404) → bukan maker (403
// MAKER_CANNOT_APPROVE) → izin checker (403) → masih PENDING (409).
func (s *Service) decide(w http.ResponseWriter, r *http.Request, approve bool, note *string) error {
	p := PrincipalFrom(r.Context())
	ctx := r.Context()
	var out approvalView
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		a, err := s.approvalParam(ctx, tx, r, p, true)
		if err != nil {
			return err
		}
		if a.MakerID == p.AdminID {
			return httpx.E(403, "MAKER_CANNOT_APPROVE", "maker tidak boleh memutuskan pengajuannya sendiri")
		}
		if !p.Has(s.cat.CheckerPermission[a.ActionType]) {
			return httpx.ErrForbidden("butuh izin " + s.cat.CheckerPermission[a.ActionType])
		}
		if a.Status != "PENDING" {
			return httpx.ErrConflict("pengajuan sudah "+a.Status).With("status", a.Status)
		}
		snap, err := s.snapshotDiff(ctx, tx, a)
		if err != nil {
			return err
		}
		status, action := "REJECTED", "approval.reject"
		if approve {
			e := s.executors[a.ActionType]
			if e == nil {
				return fmt.Errorf("executor untuk %s belum terdaftar", a.ActionType)
			}
			if err := e.Execute(ctx, tx, a); err != nil {
				return err
			}
			status, action = "EXECUTED", "approval.execute"
		} else if rj, ok := s.executors[a.ActionType].(Rejecter); ok {
			if err := rj.OnReject(ctx, tx, a, note); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE approval_requests SET status = $2, checker_admin_id = $3, checker_note = $4,
			decided_at = $5, decision_diff = $6 WHERE id = $1`, a.ID, status, p.AdminID, note, s.now(), snap); err != nil {
			return err
		}
		t, actor := adminActor(p)
		if err := Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: actor, Action: action,
			EntityType: "approval_request", EntityID: a.PublicID.String(), DBID: a.DBID,
			Before: map[string]any{"status": a.Status}, After: map[string]any{"status": status, "note": note}}); err != nil {
			return err
		}
		fresh, err := approvalBy(ctx, tx, `a.id = $1`, a.ID)
		if err != nil {
			return err
		}
		v, err := s.views(ctx, tx, p, []*ApprovalRow{fresh}, false)
		if err != nil {
			return err
		}
		out = v[0]
		return nil
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) handleApprove(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Note *string `json:"note"`
	}
	if err := httpx.DecodeOptional(r, &in); err != nil {
		return err
	}
	note, err := cleanNote(in.Note, 0)
	if err != nil {
		return err
	}
	return s.decide(w, r, true, note)
}

func (s *Service) handleReject(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Note *string `json:"note"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	note, err := cleanNote(in.Note, 5)
	if err != nil {
		return err
	}
	return s.decide(w, r, false, note)
}

// cleanNote: catatan opsional (min = 0) atau wajib minimal min karakter; maksimal 500.
func cleanNote(n *string, min int) (*string, error) {
	if n == nil {
		if min > 0 {
			return nil, httpx.Fields{"note": "REQUIRED"}.Err()
		}
		return nil, nil
	}
	t := strings.TrimSpace(*n)
	switch c := utf8.RuneCountInString(t); {
	case c > 500:
		return nil, httpx.Fields{"note": "TOO_LONG"}.Err()
	case c < min:
		return nil, httpx.Fields{"note": "TOO_SHORT"}.Err()
	case c == 0:
		return nil, nil
	}
	return &t, nil
}

func (s *Service) handleCancel(w http.ResponseWriter, r *http.Request) error {
	p := PrincipalFrom(r.Context())
	ctx := r.Context()
	var out approvalView
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		a, err := s.approvalParam(ctx, tx, r, p, true)
		if err != nil {
			return err
		}
		if a.MakerID != p.AdminID {
			return httpx.ErrForbidden("hanya maker yang bisa membatalkan")
		}
		if a.Status != "PENDING" {
			return httpx.ErrConflict("pengajuan sudah "+a.Status).With("status", a.Status)
		}
		snap, err := s.snapshotDiff(ctx, tx, a)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE approval_requests SET status = 'CANCELLED', decided_at = $2, decision_diff = $3,
			cancelled_by = 'MAKER' WHERE id = $1`, a.ID, s.now(), snap); err != nil {
			return err
		}
		t, actor := adminActor(p)
		if err := Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: actor, Action: "approval.cancel",
			EntityType: "approval_request", EntityID: a.PublicID.String(), DBID: a.DBID,
			Before: map[string]any{"status": a.Status}, After: map[string]any{"status": "CANCELLED"}}); err != nil {
			return err
		}
		fresh, err := approvalBy(ctx, tx, `a.id = $1`, a.ID)
		if err != nil {
			return err
		}
		v, err := s.views(ctx, tx, p, []*ApprovalRow{fresh}, false)
		if err != nil {
			return err
		}
		out = v[0]
		return nil
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// snapshotDiff: salinan perbandingan saat pengajuan ditutup (AP-5). Dihitung dalam transaksi keputusan, sebelum
// executor berjalan. Diff yang gagal karena data rujukan sudah tidak ada disimpan kosong agar keputusan tetap bisa
// diambil; galat database lain membatalkan transaksi seperti biasa.
func (s *Service) snapshotDiff(ctx context.Context, tx pgx.Tx, a *ApprovalRow) ([]byte, error) {
	d := []DiffItem{}
	if e := s.executors[a.ActionType]; e != nil {
		sp, err := tx.Begin(ctx)
		if err != nil {
			return nil, err
		}
		got, err := e.Diff(ctx, sp, a)
		if err != nil {
			_ = sp.Rollback(ctx)
			var he *httpx.Error
			if !errors.As(err, &he) && !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
		} else {
			if err := sp.Commit(ctx); err != nil {
				return nil, err
			}
			if got != nil {
				d = got
			}
		}
	}
	return json.Marshal(d)
}

// CancelBySystem membatalkan pengajuan PENDING atas nama sistem (AP-6), mis. job pengajuan yang lewat tanggal
// berlaku (I3b-5). Dipanggil dalam transaksi pemanggil; pengajuan yang sudah tidak PENDING dilewati (false).
func (s *Service) CancelBySystem(ctx context.Context, tx pgx.Tx, id int64, reason string) (bool, error) {
	a, err := approvalBy(ctx, tx, `a.id = $1 FOR UPDATE`, id)
	if err != nil || a == nil || a.Status != "PENDING" {
		return false, err
	}
	snap, err := s.snapshotDiff(ctx, tx, a)
	if err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE approval_requests SET status = 'CANCELLED', decided_at = $2, decision_diff = $3,
		cancelled_by = 'SYSTEM', cancel_reason = $4 WHERE id = $1`, a.ID, s.now(), snap, reason); err != nil {
		return false, err
	}
	if err := Audit(ctx, tx, AuditEntry{ActorType: "SYSTEM", Action: "approval.cancel",
		EntityType: "approval_request", EntityID: a.PublicID.String(), DBID: a.DBID,
		Before: map[string]any{"status": a.Status},
		After:  map[string]any{"status": "CANCELLED", "cancelled_by": "SYSTEM", "reason": reason}}); err != nil {
		return false, err
	}
	return true, nil
}
