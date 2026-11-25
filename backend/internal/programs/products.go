package programs

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// normName: pembanding nama item lintas database (PP-6): huruf kecil, spasi dirapikan.
const normName = `regexp_replace(lower(btrim(%s)), '\s+', ' ', 'g')`

func norm(col string) string { return strings.Replace(normName, "%s", col, 1) }

type productView struct {
	ID              int64           `json:"id"` // accurate_item_id (ID item di Accurate)
	ItemNo          *string         `json:"item_no"`
	Name            string          `json:"name"`
	CategoryName    *string         `json:"category_name"`
	Suspended       bool            `json:"suspended"`
	DeletedInSource bool            `json:"deleted_in_source"`
	EffectiveFrom   Date            `json:"effective_from"`
	EffectiveTo     *Date           `json:"effective_to"` // eksklusif: hari terakhir = sehari sebelumnya
	Status          string          `json:"status"`
	CreatedBy       *admin.AdminRef `json:"created_by"`
	EndedBy         *admin.AdminRef `json:"ended_by"`
}

type productsResponse struct {
	Company            admin.CompanyRef `json:"company"`
	Items              []productView    `json:"items"`
	PendingChange      any              `json:"pending_change"`
	FirstConfiguration bool             `json:"first_configuration"`
	EarliestFrom       Date             `json:"earliest_effective_from"`
}

func periodStatus(from time.Time, to *time.Time, today time.Time) string {
	switch {
	case from.After(today):
		return "SCHEDULED"
	case to != nil && !to.After(today):
		return "ENDED"
	}
	return "ACTIVE"
}

func (s *Service) handleListProducts(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pr := admin.PrincipalFrom(ctx)
	p, err := s.programParam(ctx, s.pool, r, false)
	if err != nil {
		return err
	}
	d, err := s.dbParam(ctx, s.pool, r.URL.Query().Get("database_id"), true)
	if err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT e.accurate_item_id, i.item_no, COALESCE(i.name, ''), i.category_name,
		  COALESCE(i.suspended, false), COALESCE(i.deleted_in_source, false), e.effective_from, e.effective_to,
		  e.created_by_admin_id, e.ended_by_admin_id
		FROM eligible_products e
		LEFT JOIN accurate_items i ON i.accurate_database_id = e.accurate_database_id AND i.accurate_item_id = e.accurate_item_id
		WHERE e.program_id = $1 AND e.accurate_database_id = $2
		ORDER BY (e.effective_to IS NOT NULL AND e.effective_to <= $3), i.name, e.effective_from DESC`, p.ID, d.ID, s.today())
	if err != nil {
		return err
	}
	type raw struct {
		v              productView
		created, ended *int64
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (raw, error) {
		var x raw
		var from time.Time
		var to *time.Time
		var created int64
		err := r.Scan(&x.v.ID, &x.v.ItemNo, &x.v.Name, &x.v.CategoryName, &x.v.Suspended, &x.v.DeletedInSource, &from, &to,
			&created, &x.ended)
		x.v.EffectiveFrom, x.v.EffectiveTo, x.created = Date{from}, dptr(to), &created
		return x, err
	})
	if err != nil {
		return err
	}
	ids := map[int64]bool{}
	for _, x := range list {
		ids[*x.created] = true
		if x.ended != nil {
			ids[*x.ended] = true
		}
	}
	refs, err := adminRefs(ctx, s.pool, ids)
	if err != nil {
		return err
	}
	out := productsResponse{Company: company(d), Items: []productView{}}
	today := s.today()
	for _, x := range list {
		v := x.v
		v.Status = periodStatus(v.EffectiveFrom.Time, ptrTime(v.EffectiveTo), today)
		if ref, ok := refs[*x.created]; ok {
			v.CreatedBy = &ref
		}
		if x.ended != nil {
			if ref, ok := refs[*x.ended]; ok {
				v.EndedBy = &ref
			}
		}
		out.Items = append(out.Items, v)
	}
	if out.PendingChange, err = s.adm.PendingApproval(ctx, s.pool, pr, "ELIGIBLE_PRODUCTS_CHANGE", entityDatabase, d.ID); err != nil {
		return err
	}
	first, err := s.firstConfiguration(ctx, s.pool, p.ID, d.ID)
	if err != nil {
		return err
	}
	out.FirstConfiguration = first
	out.EarliestFrom = Date{s.earliestFrom(p, first)}
	httpx.Data(w, 200, out, nil)
	return nil
}

func ptrTime(d *Date) *time.Time {
	if d == nil {
		return nil
	}
	return &d.Time
}

// firstConfiguration: database belum pernah punya produk program ini dan belum ada poin program ini di sana.
// Hanya saat itu tanggal mulai boleh mundur sampai mulai program (PP-5).
func (s *Service) firstConfiguration(ctx context.Context, q db.Q, programID, dbID int64) (bool, error) {
	var used bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM eligible_products WHERE program_id = $1 AND accurate_database_id = $2)
		OR EXISTS (SELECT 1 FROM point_accruals WHERE program_id = $1 AND accurate_database_id = $2)`, programID, dbID).Scan(&used)
	return !used, err
}

func (s *Service) earliestFrom(p *Program, first bool) time.Time {
	if first {
		return p.EffectiveFrom
	}
	t := s.tomorrow()
	if t.Before(p.EffectiveFrom) {
		return p.EffectiveFrom
	}
	return t
}

// productsPayload: ELIGIBLE_PRODUCTS_CHANGE (PP-5). Item memakai accurate_item_id.
type productsPayload struct {
	ProgramID     string  `json:"program_id"`
	DatabaseID    string  `json:"database_id"`
	Add           []int64 `json:"add"`
	Remove        []int64 `json:"remove"`
	EffectiveFrom string  `json:"effective_from"`
	Note          string  `json:"note"`
}

type productsInput struct {
	DatabaseID    string  `json:"database_id"`
	Add           []int64 `json:"add"`
	Remove        []int64 `json:"remove"`
	EffectiveFrom *string `json:"effective_from"`
	Note          *string `json:"note"`
}

// validateProducts memeriksa item terhadap data terkini; dipakai saat pengajuan dan saat dijalankan.
func (s *Service) validateProducts(ctx context.Context, q db.Q, p *Program, dbID int64, add, remove []int64,
	from time.Time, f httpx.Fields) error {
	if len(add)+len(remove) == 0 {
		f.Add("add", "EMPTY")
	}
	if from.Before(p.EffectiveFrom) {
		f.Add("effective_from", "BEFORE_PROGRAM_START")
	}
	if p.EffectiveTo != nil && from.After(*p.EffectiveTo) {
		f.Add("effective_from", "AFTER_PROGRAM_END")
	}
	seen := map[int64]bool{}
	for _, id := range append(append([]int64{}, add...), remove...) {
		if seen[id] {
			f.Add("add", "DUPLICATE_ITEM")
		}
		seen[id] = true
	}
	if len(add) > 0 {
		var missing, taken []int64
		rows, err := q.Query(ctx, `SELECT x.id,
			  NOT EXISTS (SELECT 1 FROM accurate_items i WHERE i.accurate_database_id = $1 AND i.accurate_item_id = x.id),
			  EXISTS (SELECT 1 FROM eligible_products e WHERE e.program_id = $2 AND e.accurate_database_id = $1
			    AND e.accurate_item_id = x.id AND (e.effective_to IS NULL OR e.effective_to > $3))
			FROM unnest($4::bigint[]) AS x(id)`, dbID, p.ID, from, add)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id int64
			var miss, tk bool
			if err := rows.Scan(&id, &miss, &tk); err != nil {
				rows.Close()
				return err
			}
			if miss {
				missing = append(missing, id)
			} else if tk {
				taken = append(taken, id)
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(missing) > 0 {
			f.Add("add", "ITEM_NOT_FOUND")
		}
		if len(taken) > 0 {
			f.Add("add", "ALREADY_SELECTED")
		}
	}
	if len(remove) > 0 {
		var n int
		if err := q.QueryRow(ctx, `SELECT count(DISTINCT accurate_item_id) FROM eligible_products WHERE program_id = $1
			AND accurate_database_id = $2 AND accurate_item_id = ANY($3) AND effective_from < $4
			AND (effective_to IS NULL OR effective_to > $4)`, p.ID, dbID, remove, from).Scan(&n); err != nil {
			return err
		}
		if n != len(dedupe(append([]int64{}, remove...))) {
			f.Add("remove", "NOT_SELECTED")
		}
	}
	return nil
}

func (s *Service) handleProductChange(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	key, err := requireIdem(r)
	if err != nil {
		return err
	}
	var in productsInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		p, err := s.programParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if p.Status == "ENDED" {
			return httpx.E(409, "PROGRAM_ENDED", "program sudah berakhir")
		}
		d, err := s.dbParam(ctx, tx, in.DatabaseID, true)
		if err != nil {
			return err
		}
		f := httpx.Fields{}
		note, code := textCode(in.Note)
		if code != "" {
			f.Add("note", code)
		}
		var from *time.Time
		if in.EffectiveFrom == nil {
			f.Add("effective_from", "REQUIRED")
		} else {
			from = parseDate("effective_from", *in.EffectiveFrom, f)
		}
		if from != nil {
			first, err := s.firstConfiguration(ctx, tx, p.ID, d.ID)
			if err != nil {
				return err
			}
			if !first && from.Before(s.tomorrow()) {
				f.Add("effective_from", "MIN_TOMORROW")
			}
			if err := s.validateProducts(ctx, tx, p, d.ID, in.Add, in.Remove, *from, f); err != nil {
				return err
			}
		}
		if err := f.Err(); err != nil {
			return err
		}
		add, remove := sorted(in.Add), sorted(in.Remove)
		summary := "Produk program " + p.Name + " · " + d.Alias + " (+" + strconv.Itoa(len(add)) + " / −" +
			strconv.Itoa(len(remove)) + ")"
		return s.submit(w, r, tx, admin.ApprovalInput{ActionType: "ELIGIBLE_PRODUCTS_CHANGE",
			Payload: productsPayload{ProgramID: p.PublicID.String(), DatabaseID: d.PublicID.String(), Add: add,
				Remove: remove, EffectiveFrom: from.Format(time.DateOnly), Note: note},
			Summary: summary, EntityType: entityDatabase, EntityID: &d.ID, DBID: &d.ID, MakerNote: &note,
			IdempotencyKey: key})
	})
}

func sorted(ids []int64) []int64 {
	out := dedupe(append([]int64{}, ids...))
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	if out == nil {
		out = []int64{}
	}
	return out
}

// ---- executor ELIGIBLE_PRODUCTS_CHANGE ----

type productsExecutor struct{ s *Service }

func (e productsExecutor) load(ctx context.Context, q db.Q, req *admin.ApprovalRow, lock bool) (*Program, *productsPayload, time.Time, error) {
	var pl productsPayload
	if err := decodePayload(req, &pl); err != nil {
		return nil, nil, time.Time{}, err
	}
	from, err := time.Parse(time.DateOnly, pl.EffectiveFrom)
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	cond := `p.public_id = $1`
	if lock {
		cond += ` FOR UPDATE`
	}
	pub, err := uuid.Parse(pl.ProgramID)
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	p, err := programBy(ctx, q, cond, pub)
	return p, &pl, from, err
}

// Execute: baris baru untuk item yang ditambah dan effective_to untuk item yang dihentikan, satu transaksi.
// Tanggal mulai yang sudah lewat hanya sah untuk konfigurasi pertama; DO bertanggal sejak itu dihitung ulang.
func (e productsExecutor) Execute(ctx context.Context, tx pgx.Tx, req *admin.ApprovalRow) error {
	s := e.s
	p, pl, from, err := e.load(ctx, tx, req, true)
	if err != nil {
		return err
	}
	if p.Status == "ENDED" || req.EntityID == nil {
		return httpx.E(409, "STATE_CONFLICT", "program sudah berakhir").With("status", p.Status)
	}
	dbID := *req.EntityID
	first, err := s.firstConfiguration(ctx, tx, p.ID, dbID)
	if err != nil {
		return err
	}
	if !first && !from.After(s.today()) {
		return httpx.E(422, "RULE_DATE_PASSED", "tanggal mulai sudah tiba; ajukan ulang dengan tanggal baru")
	}
	f := httpx.Fields{}
	if err := s.validateProducts(ctx, tx, p, dbID, pl.Add, pl.Remove, from, f); err != nil {
		return err
	}
	if err := f.Err(); err != nil {
		return httpx.E(409, "STATE_CONFLICT", "produk program sudah berubah sejak diajukan").With("fields", map[string]string(f))
	}
	for _, id := range pl.Add {
		if _, err := tx.Exec(ctx, `INSERT INTO eligible_products (program_id, accurate_database_id, accurate_item_id,
			effective_from, created_by_admin_id, approval_request_id) VALUES ($1, $2, $3, $4, $5, $6)`,
			p.ID, dbID, id, from, req.MakerID, req.ID); err != nil {
			return err
		}
	}
	if len(pl.Remove) > 0 {
		if _, err := tx.Exec(ctx, `UPDATE eligible_products SET effective_to = $4, ended_by_admin_id = $5 WHERE program_id = $1
			AND accurate_database_id = $2 AND accurate_item_id = ANY($3) AND effective_from < $4
			AND (effective_to IS NULL OR effective_to > $4)`, p.ID, dbID, pl.Remove, from, req.MakerID); err != nil {
			return err
		}
	}
	if !from.After(s.today()) && p.Status == "ACTIVE" {
		if err := s.requeueFrom(ctx, tx, &dbID, from, p.EffectiveTo); err != nil {
			return err
		}
	}
	return audit(ctx, tx, req.MakerID, "eligible_products.change", entityProgram, p.PublicID.String(), &dbID, nil,
		map[string]any{"add": pl.Add, "remove": pl.Remove, "effective_from": pl.EffectiveFrom,
			"approval_request_id": req.PublicID})
}

// Diff: satu baris per item, sebelum = dipilih/tidak pada tanggal mulai.
func (e productsExecutor) Diff(ctx context.Context, q db.Q, req *admin.ApprovalRow) ([]admin.DiffItem, error) {
	_, pl, _, err := e.load(ctx, q, req, false)
	if err != nil {
		return nil, err
	}
	if req.EntityID == nil {
		return nil, errors.New("ELIGIBLE_PRODUCTS_CHANGE tanpa entity_id")
	}
	names := map[int64]string{}
	ids := append(append([]int64{}, pl.Add...), pl.Remove...)
	rows, err := q.Query(ctx, `SELECT accurate_item_id, COALESCE(item_no || ' · ', '') || name FROM accurate_items
		WHERE accurate_database_id = $1 AND accurate_item_id = ANY($2)`, *req.EntityID, ids)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var n string
		if err := rows.Scan(&id, &n); err != nil {
			rows.Close()
			return nil, err
		}
		names[id] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	label := func(id int64) string {
		if n, ok := names[id]; ok {
			return n
		}
		return strconv.FormatInt(id, 10)
	}
	out := []admin.DiffItem{{Field: "effective_from", Before: nil, After: pl.EffectiveFrom}}
	for _, id := range pl.Add {
		out = append(out, admin.DiffItem{Field: "item:" + label(id), Before: "NOT_SELECTED", After: "SELECTED"})
	}
	for _, id := range pl.Remove {
		out = append(out, admin.DiffItem{Field: "item:" + label(id), Before: "SELECTED", After: "NOT_SELECTED"})
	}
	return out, nil
}

// ---- GET /admin/accurate-items ----

type itemView struct {
	ID                       int64   `json:"id"` // accurate_item_id
	ItemNo                   *string `json:"item_no"`
	Name                     string  `json:"name"`
	CategoryName             *string `json:"category_name"`
	Suspended                bool    `json:"suspended"`
	DeletedInSource          bool    `json:"deleted_in_source"`
	IsProgramProduct         bool    `json:"is_program_product"`
	SameNameProgramDatabases int     `json:"same_name_program_databases"`
}

func boolQuery(r *http.Request, k string, f httpx.Fields) bool {
	switch r.URL.Query().Get(k) {
	case "", "false":
		return false
	case "true":
		return true
	}
	f.Add(k, "INVALID")
	return false
}

func (s *Service) handleItems(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pr := admin.PrincipalFrom(ctx)
	d, err := s.dbParam(ctx, s.pool, r.URL.Query().Get("database_id"), true)
	if err != nil {
		return err
	}
	f := httpx.Fields{}
	includeSusp := boolQuery(r, "include_suspended", f)
	selectedOnly := boolQuery(r, "selected_only", f)
	limit, err := httpx.IntQuery(r, "limit", 100, 1, 500)
	if err != nil {
		return err
	}
	var after *int64
	if c := r.URL.Query().Get("cursor"); c != "" {
		id, err := s.itemCursor.Decode(c)
		if err != nil {
			f.Add("cursor", "INVALID")
		} else {
			after = &id
		}
	}
	if err := f.Err(); err != nil {
		return err
	}
	qtext := strings.TrimSpace(r.URL.Query().Get("q"))
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	today := s.today()
	// Produk program hari ini = program apa pun (satu program berlaku pada satu waktu, PROGRAM_OVERLAP).
	const current = `EXISTS (SELECT 1 FROM eligible_products e WHERE e.accurate_database_id = i.accurate_database_id
		AND e.accurate_item_id = i.accurate_item_id AND e.effective_from <= $2 AND (e.effective_to IS NULL OR e.effective_to > $2))`
	where := ` WHERE i.accurate_database_id = $1
		AND ($3 OR (NOT i.suspended AND NOT i.deleted_in_source))
		AND ($4 = '' OR i.name ILIKE '%' || $4 || '%' OR i.item_no ILIKE '%' || $4 || '%')
		AND ($5 = '' OR i.category_name = $5)
		AND (NOT $6 OR ` + current + `)`
	args := []any{d.ID, today, includeSusp, qtext, category, selectedOnly}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM accurate_items i`+where, args...).Scan(&total); err != nil {
		return err
	}
	args = append(args, scope(pr))
	rows, err := s.pool.Query(ctx, `SELECT i.id, i.accurate_item_id, i.item_no, i.name, i.category_name, i.suspended,
		  i.deleted_in_source, `+current+`,
		  (SELECT count(DISTINCT e.accurate_database_id) FROM eligible_products e
		     JOIN accurate_items o ON o.accurate_database_id = e.accurate_database_id AND o.accurate_item_id = e.accurate_item_id
		   WHERE e.accurate_database_id <> i.accurate_database_id
		     AND ($7::bigint[] IS NULL OR e.accurate_database_id = ANY($7))
		     AND e.effective_from <= $2 AND (e.effective_to IS NULL OR e.effective_to > $2)
		     AND `+norm("o.name")+` = `+norm("i.name")+`)
		FROM accurate_items i`+where+`
		  AND ($8::bigint IS NULL OR (i.name, i.id) > (SELECT name, id FROM accurate_items WHERE id = $8))
		ORDER BY i.name, i.id LIMIT $9`, append(args, after, limit+1)...)
	if err != nil {
		return err
	}
	type rowT struct {
		internal int64
		v        itemView
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (rowT, error) {
		var x rowT
		err := r.Scan(&x.internal, &x.v.ID, &x.v.ItemNo, &x.v.Name, &x.v.CategoryName, &x.v.Suspended,
			&x.v.DeletedInSource, &x.v.IsProgramProduct, &x.v.SameNameProgramDatabases)
		return x, err
	})
	if err != nil {
		return err
	}
	var next *string
	if len(list) > limit {
		list = list[:limit]
		c := s.itemCursor.Encode(list[len(list)-1].internal)
		next = &c
	}
	out := make([]itemView, 0, len(list))
	for _, x := range list {
		out = append(out, x.v)
	}
	httpx.Data(w, 200, out, map[string]any{"next_cursor": next, "total": total})
	return nil
}

// ---- GET /admin/accurate-customers (pencarian minimal untuk A-20.4) ----

type customerView struct {
	ID           int64   `json:"id"` // accurate_customer_id
	CustomerNo   *string `json:"customer_no"`
	Name         string  `json:"name"`
	CategoryName *string `json:"category_name"`
	Suspended    bool    `json:"suspended"`
	ExcludedNow  bool    `json:"excluded_now"`
}

func (s *Service) handleCustomers(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	d, err := s.dbParam(ctx, s.pool, r.URL.Query().Get("database_id"), true)
	if err != nil {
		return err
	}
	qtext := strings.TrimSpace(r.URL.Query().Get("q"))
	if n := len([]rune(qtext)); n < 2 || n > 100 {
		return httpx.Fields{"q": "INVALID_LENGTH"}.Err()
	}
	limit, err := httpx.IntQuery(r, "limit", 20, 1, 50)
	if err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx, `SELECT c.accurate_customer_id, c.customer_no, c.name, c.category_name, c.suspended,
		  EXISTS (SELECT 1 FROM excluded_customers x WHERE x.accurate_database_id = c.accurate_database_id
		    AND x.accurate_customer_id = c.accurate_customer_id AND x.effective_from <= $3
		    AND (x.effective_to IS NULL OR x.effective_to > $3))
		FROM accurate_customers c WHERE c.accurate_database_id = $1 AND NOT c.deleted_in_source
		  AND (c.name ILIKE '%' || $2 || '%' OR c.customer_no ILIKE '%' || $2 || '%')
		ORDER BY c.name, c.id LIMIT $4`, d.ID, qtext, s.today(), limit)
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (customerView, error) {
		var c customerView
		err := r.Scan(&c.ID, &c.CustomerNo, &c.Name, &c.CategoryName, &c.Suspended, &c.ExcludedNow)
		return c, err
	})
	if err != nil {
		return err
	}
	if out == nil {
		out = []customerView{}
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// scope: nil = semua database (petunjuk PP-6 hanya menghitung database dalam cakupan admin).
func scope(p *admin.Principal) []int64 {
	if p.AllDatabases {
		return nil
	}
	if p.DBIDs == nil {
		return []int64{}
	}
	return p.DBIDs
}
