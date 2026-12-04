package transactions

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/membercat"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/points"
)

// Monitoring DO (A-13, dokumen 27 §4.1). point_status diturunkan dari data yang sudah ada: processing_status,
// state accrual, dan apakah DO sudah dievaluasi. Tidak ada kolom baru.

var pointStatuses = map[string]bool{"PENDING": true, "AVAILABLE": true, "UNCLAIMED": true, "ON_HOLD": true, "REVERSED": true,
	"EXPIRED_UNCLAIMED": true, "NO_POINTS": true, "NOT_EVALUATED": true, "NEEDS_REVIEW": true, "IGNORED": true}

// pointStatusSQL: satu status per DO (keputusan desain 3 dokumen 27). ADJUSTED tampil sebagai Siap ditukar · dikoreksi.
const pointStatusSQL = `CASE WHEN d.processing_status = 'IGNORED' THEN 'IGNORED'
	WHEN d.processing_status = 'NEEDS_REVIEW' THEN 'NEEDS_REVIEW'
	WHEN a.state IS NOT NULL THEN CASE a.state WHEN 'ADJUSTED' THEN 'AVAILABLE' ELSE a.state END
	WHEN d.last_evaluated_at IS NULL THEN 'NOT_EVALUATED'
	ELSE 'NO_POINTS' END`

// doFrom: DO dengan perusahaan, customer, accrual terbaru, program, dan member (pemilik accrual, atau mapping
// LINKED bila belum ada accrual).
const doFrom = `
	FROM delivery_orders d
	JOIN accurate_databases db ON db.id = d.accurate_database_id
	LEFT JOIN accurate_customers c ON c.accurate_database_id = d.accurate_database_id
	  AND c.accurate_customer_id = d.accurate_customer_id
	LEFT JOIN LATERAL (SELECT pa.* FROM point_accruals pa WHERE pa.delivery_order_id = d.id ORDER BY pa.id DESC LIMIT 1) a ON true
	LEFT JOIN loyalty_programs prog ON prog.id = a.program_id
	LEFT JOIN LATERAL (SELECT mcm.membership_id FROM membership_customer_mappings mcm
	  WHERE mcm.accurate_database_id = d.accurate_database_id AND mcm.accurate_customer_id = d.accurate_customer_id
	    AND mcm.status = 'LINKED' LIMIT 1) mp ON true
	LEFT JOIN memberships mem ON mem.id = COALESCE(a.membership_id, mp.membership_id)
	LEFT JOIN member_users mu ON mu.id = mem.member_user_id`

const doCols = `d.id, d.public_id, d.do_number, to_char(d.trans_date, 'YYYY-MM-DD'), db.public_id, db.alias, d.customer_no,
	c.name, mem.public_id, COALESCE(mem.company_name, mu.name), mem.membership_number, mem.category, d.status,
	a.eligible_amount::text, d.total_eligible_amount::text, a.target_points, a.state, d.processing_status, d.review_reason,
	d.current_revision_no, d.last_evaluated_at, d.last_evaluation, to_char(a.claim_deadline, 'YYYY-MM-DD'), a.hold_reason,
	db.point_processing_status, prog.activation_basis, d.deleted_in_source, ` + pointStatusSQL

type memberRef struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Number   string    `json:"membership_number"`
	Category string    `json:"category"`
}

// statusNote: baris kedua status poin (keputusan desain 4 dokumen 27). Teks layar dibuat aplikasi dari kode.
type statusNote struct {
	Code  string  `json:"code"`
	Value *string `json:"value,omitempty"`
	Line  int     `json:"line,omitempty"`
}

type doItem struct {
	ID               uuid.UUID        `json:"id"`
	DONumber         string           `json:"do_number"`
	TransDate        string           `json:"trans_date"`
	Company          admin.CompanyRef `json:"company"`
	CustomerNo       *string          `json:"customer_no"`
	CustomerName     *string          `json:"customer_name"`
	Member           *memberRef       `json:"member"`
	AccurateStatus   *string          `json:"accurate_status"`
	EligibleAmount   *string          `json:"eligible_amount"`
	TargetPoints     *int64           `json:"target_points"`
	AccrualState     *string          `json:"accrual_state"`
	ProcessingStatus string           `json:"processing_status"`
	PointStatus      string           `json:"point_status"`
	PointNote        *statusNote      `json:"point_status_note"`
	ReviewReason     *string          `json:"review_reason"`
	RevisionNo       int              `json:"revision_no"`
	LastEvaluatedAt  *time.Time       `json:"last_evaluated_at"`
	DeletedInSource  bool             `json:"deleted_in_source"`
	NumberShared     bool             `json:"number_shared"`

	internalID int64
	dbInternal int64
	eval       *points.Evaluation
	basis      *string
	paused     bool
}

func scanDO(row pgx.Row) (*doItem, error) {
	v := &doItem{}
	var memID *uuid.UUID
	var memName, memNo, memCat, accEligible, doEligible, claimDeadline, holdReason *string
	var lastEval []byte
	var processingDB string
	err := row.Scan(&v.internalID, &v.ID, &v.DONumber, &v.TransDate, &v.Company.DatabaseID, &v.Company.Name, &v.CustomerNo,
		&v.CustomerName, &memID, &memName, &memNo, &memCat, &v.AccurateStatus, &accEligible, &doEligible, &v.TargetPoints,
		&v.AccrualState, &v.ProcessingStatus, &v.ReviewReason, &v.RevisionNo, &v.LastEvaluatedAt, &lastEval, &claimDeadline,
		&holdReason, &processingDB, &v.basis, &v.DeletedInSource, &v.PointStatus)
	if err != nil {
		return nil, err
	}
	if memID != nil {
		v.Member = &memberRef{ID: *memID, Name: deref(memName), Number: deref(memNo), Category: deref(memCat)}
	}
	v.paused = processingDB == "PAUSED"
	if len(lastEval) > 0 {
		ev := &points.Evaluation{}
		if json.Unmarshal(lastEval, ev) == nil {
			v.eval = ev
		}
	}
	switch {
	case accEligible != nil:
		v.EligibleAmount = accEligible
	case v.PointStatus == "NO_POINTS":
		v.EligibleAmount = doEligible
	}
	v.PointNote = noteOf(v, claimDeadline, holdReason)
	return v, nil
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// noteOf: alasan singkat dari mesin dalam kode (A-13 baris kedua, A-15 kolom Masalah).
func noteOf(v *doItem, claimDeadline, holdReason *string) *statusNote {
	switch v.PointStatus {
	case "NOT_EVALUATED":
		if v.paused {
			return &statusNote{Code: "POINTS_PAUSED"}
		}
		return &statusNote{Code: "QUEUED"}
	case "PENDING":
		if v.basis != nil {
			return &statusNote{Code: "WAITING_ACTIVATION", Value: v.basis}
		}
	case "AVAILABLE":
		if v.AccrualState != nil && *v.AccrualState == "ADJUSTED" {
			return &statusNote{Code: "ADJUSTED"}
		}
	case "UNCLAIMED":
		if claimDeadline != nil {
			return &statusNote{Code: "CLAIM_DEADLINE", Value: claimDeadline}
		}
	case "ON_HOLD":
		return &statusNote{Code: "ON_HOLD", Value: holdReason}
	case "NEEDS_REVIEW":
		n := &statusNote{Code: "REVIEW", Value: v.ReviewReason}
		if v.eval != nil {
			for _, i := range v.eval.Issues {
				if v.ReviewReason != nil && i.Code == *v.ReviewReason {
					d := i.Detail
					n.Value, n.Line = &d, i.Line
					n.Code = "REVIEW_" + i.Code
					break
				}
			}
		}
		return n
	case "NO_POINTS", "REVERSED":
		if v.DeletedInSource {
			return &statusNote{Code: "ZERO", Value: ptr("DELETED_IN_SOURCE")}
		}
		if v.eval != nil {
			for _, c := range v.eval.Checks {
				if c.OK != nil && !*c.OK && zeroCodes[c.Code] {
					code := c.Code
					return &statusNote{Code: "ZERO", Value: &code}
				}
			}
		}
	case "IGNORED":
		return &statusNote{Code: "IGNORED"}
	}
	return nil
}

// zeroCodes: pemeriksaan yang membuat target 0 (V2, V3, V4, V5, V7; I3a-1).
var zeroCodes = map[string]bool{"DELETED_IN_SOURCE": true, "DO_STATUS": true, "DO_APPROVAL": true, "NO_PROGRAM": true,
	"CUSTOMER_EXCLUDED": true, "NO_PROGRAM_PRODUCT": true}

func ptr[T any](v T) *T { return &v }

// likeArg: kata kunci untuk ILIKE dengan karakter khusus di-escape.
func likeArg(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(q) + "%"
}

type listFilter struct {
	scope    []int64
	db       *int64
	q        string
	from, to *string
	category *string
	process  *string
	accrual  *string
	customer *int64
}

func (f listFilter) where() (string, []any) {
	conds := []string{"($1::bigint[] IS NULL OR d.accurate_database_id = ANY($1))", "($2::bigint IS NULL OR d.accurate_database_id = $2)"}
	args := []any{f.scope, f.db}
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, strings.ReplaceAll(cond, "$?", fmt.Sprintf("$%d", len(args))))
	}
	if f.q != "" {
		// RV-1: kata kunci mencari di semua tanggal.
		add(`(d.do_number ILIKE $? OR d.customer_no ILIKE $? OR c.name ILIKE $? OR mem.company_name ILIKE $? OR mu.name ILIKE $?)`,
			likeArg(f.q))
	} else {
		if f.from != nil {
			add(`d.trans_date >= $?::date`, *f.from)
		}
		if f.to != nil {
			add(`d.trans_date <= $?::date`, *f.to)
		}
	}
	if f.category != nil {
		add(`mem.category = $?`, *f.category)
	}
	if f.process != nil {
		add(`d.processing_status = $?`, *f.process)
	}
	if f.accrual != nil {
		add(`a.state = $?`, *f.accrual)
	}
	if f.customer != nil {
		add(`d.accurate_customer_id = $?`, *f.customer)
	}
	return strings.Join(conds, " AND "), args
}

func dateQuery(r *http.Request, name string) (*string, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	if _, err := time.Parse(time.DateOnly, v); err != nil {
		return nil, httpx.Fields{name: "INVALID_FORMAT"}.Err()
	}
	return &v, nil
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

func (s *Service) handleList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	f := listFilter{scope: scopeArg(p), q: strings.TrimSpace(r.URL.Query().Get("q"))}
	if len([]rune(f.q)) > 100 {
		return httpx.Fields{"q": "TOO_LONG"}.Err()
	}
	if f.db, err = s.dbQuery(ctx, r); err != nil {
		return err
	}
	if f.from, err = dateQuery(r, "from"); err != nil {
		return err
	}
	if f.to, err = dateQuery(r, "to"); err != nil {
		return err
	}
	cats, err := membercat.AllCodes(ctx, s.pool)
	if err != nil {
		return err
	}
	allowedCats := map[string]bool{}
	for _, c := range cats {
		allowedCats[c] = true
	}
	if f.category, err = enumQuery(r, "member_category", allowedCats); err != nil {
		return err
	}
	if f.process, err = enumQuery(r, "processing_status", map[string]bool{"OK": true, "NEEDS_REVIEW": true, "IGNORED": true}); err != nil {
		return err
	}
	if f.accrual, err = enumQuery(r, "accrual_state", map[string]bool{"UNCLAIMED": true, "PENDING": true, "AVAILABLE": true,
		"ADJUSTED": true, "REVERSED": true, "ON_HOLD": true, "EXPIRED_UNCLAIMED": true}); err != nil {
		return err
	}
	status, err := enumQuery(r, "point_status", pointStatuses)
	if err != nil {
		return err
	}
	// Dokumen 35 §4.2: satu customer Accurate, wajib bersama database_id (ID customer unik per database).
	if v := r.URL.Query().Get("accurate_customer_id"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 {
			return httpx.Fields{"accurate_customer_id": "INVALID"}.Err()
		}
		if f.db == nil {
			return httpx.Fields{"database_id": "REQUIRED"}.Err()
		}
		f.customer = &n
	}
	order := "d.trans_date DESC, d.id DESC"
	if sort, err := enumQuery(r, "sort", map[string]bool{"NEWEST": true, "OLDEST": true}); err != nil {
		return err
	} else if sort != nil && *sort == "OLDEST" {
		order = "d.trans_date, d.id"
	}
	where, args := f.where()
	// Angka tab: semua filter kecuali point_status.
	counts := map[string]int{}
	rows, err := s.pool.Query(ctx, `SELECT `+pointStatusSQL+`, count(*) `+doFrom+` WHERE `+where+` GROUP BY 1`, args...)
	if err != nil {
		return err
	}
	all := 0
	for rows.Next() {
		var k string
		var n int
		if err := rows.Scan(&k, &n); err != nil {
			rows.Close()
			return err
		}
		counts[k] = n
		all += n
	}
	if err := rows.Err(); err != nil {
		return err
	}
	total := all
	if status != nil {
		args = append(args, *status)
		where += fmt.Sprintf(" AND %s = $%d", pointStatusSQL, len(args))
		total = counts[*status]
	}
	args = append(args, size, (page-1)*size)
	rows, err = s.pool.Query(ctx, `SELECT `+doCols+doFrom+` WHERE `+where+
		fmt.Sprintf(` ORDER BY %s LIMIT $%d OFFSET $%d`, order, len(args)-1, len(args)), args...)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*doItem, error) { return scanDO(row) })
	if err != nil {
		return err
	}
	if err := s.markShared(ctx, p, items); err != nil {
		return err
	}
	for k := range pointStatuses {
		if _, ok := counts[k]; !ok {
			counts[k] = 0
		}
	}
	httpx.Data(w, 200, items, map[string]any{"page": page, "page_size": size, "total": total, "counts": counts,
		"all": all, "search_all_dates": f.q != ""})
	return nil
}

// markShared: nomor DO yang sama ada di lebih dari satu perusahaan dalam cakupan admin (A-13.1, A-13.2).
func (s *Service) markShared(ctx context.Context, p *admin.Principal, items []*doItem) error {
	if len(items) == 0 {
		return nil
	}
	nums := make([]string, 0, len(items))
	for _, it := range items {
		nums = append(nums, it.DONumber)
	}
	rows, err := s.pool.Query(ctx, `SELECT do_number FROM delivery_orders WHERE do_number = ANY($1)
		AND ($2::bigint[] IS NULL OR accurate_database_id = ANY($2))
		GROUP BY do_number HAVING count(DISTINCT accurate_database_id) > 1`, nums, scopeArg(p))
	if err != nil {
		return err
	}
	shared, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	set := map[string]bool{}
	for _, n := range shared {
		set[n] = true
	}
	for _, it := range items {
		it.NumberShared = set[it.DONumber]
	}
	return nil
}
