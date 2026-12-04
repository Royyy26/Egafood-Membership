package transactions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/points"
)

// Perlu ditinjau (A-15, dokumen 27 §3–§4.2): satu antrean untuk DO NEEDS_REVIEW dan retur PENDING_REVIEW, urut
// terlama dulu. Tab dikelompokkan dari kode masalah mesin.

const reasonReturnWithoutDO = "RETURN_WITHOUT_DO"

var reviewGroups = []string{"DO_DATA", "RETURN", "PROGRAM", "FAILED"}

// groupSQL: pengelompokan tab dari kode masalah (tabel §3 dokumen 27). Kode yang tidak dikenal masuk Program & aturan.
var groupSQL = fmt.Sprintf(`CASE WHEN u.code IN ('%s','%s') THEN 'DO_DATA'
	WHEN u.code IN ('%s','%s') THEN 'RETURN'
	WHEN u.code = '%s' THEN 'FAILED' ELSE 'PROGRAM' END`, points.IssueIncomplete, points.IssueCurrency,
	points.IssueReturnExceeds, reasonReturnWithoutDO, points.IssueEvaluationFailed)

const reviewUnion = `
	SELECT 'DELIVERY_ORDER' AS kind, d.id, d.accurate_database_id AS dbid, d.do_number AS num, d.trans_date,
	  CASE WHEN d.processing_status = 'NEEDS_REVIEW' THEN d.review_reason
	       ELSE COALESCE(d.review_resolved_reason, d.review_reason) END AS code,
	  d.review_since AS since,
	  CASE d.processing_status WHEN 'NEEDS_REVIEW' THEN 'OPEN' WHEN 'IGNORED' THEN 'IGNORED' ELSE 'RESOLVED' END AS st,
	  CASE WHEN d.processing_status = 'IGNORED' THEN d.ignored_at ELSE d.review_resolved_at END AS resolved_at,
	  d.ignored_by_admin_id AS resolved_by, d.ignore_reason AS note, d.accurate_customer_id AS cust,
	  d.last_evaluation AS eval, NULL::bigint AS linked
	FROM delivery_orders d WHERE d.processing_status = 'NEEDS_REVIEW' OR d.review_resolved_at IS NOT NULL
	UNION ALL
	SELECT 'SALES_RETURN', r.id, r.accurate_database_id, r.return_number, r.trans_date, '` + reasonReturnWithoutDO + `',
	  r.review_since,
	  CASE r.review_status WHEN 'PENDING_REVIEW' THEN 'OPEN' WHEN 'IGNORED' THEN 'IGNORED' ELSE 'RESOLVED' END,
	  r.reviewed_at, r.reviewed_by_admin_id, r.review_note, r.accurate_customer_id, NULL::jsonb, r.linked_delivery_order_id
	FROM sales_returns r
	WHERE (r.review_status = 'PENDING_REVIEW' AND NOT r.deleted_in_source) OR r.reviewed_at IS NOT NULL`

type reviewItem struct {
	Kind         string           `json:"kind"`
	ID           uuid.UUID        `json:"id"`
	Number       string           `json:"document_number"`
	TransDate    string           `json:"trans_date"`
	Company      admin.CompanyRef `json:"company"`
	ReasonCode   string           `json:"reason_code"`
	ReasonDetail *string          `json:"reason_detail"`
	ReasonLine   *int             `json:"reason_line"`
	Group        string           `json:"group"`
	Status       string           `json:"status"`
	ReviewSince  *time.Time       `json:"review_since"`
	FrozenPoints int64            `json:"frozen_points"`
	CustomerNo   *string          `json:"customer_no"`
	CustomerName *string          `json:"customer_name"`
	Member       *memberRef       `json:"member"`
	ResolvedAt   *time.Time       `json:"resolved_at"`
	ResolvedBy   *admin.AdminRef  `json:"resolved_by"`
	Note         *string          `json:"note"`
	LinkedDO     *docRef          `json:"linked_delivery_order"`
}

type docRef struct {
	ID     uuid.UUID `json:"id"`
	Number string    `json:"do_number"`
}

func (s *Service) handleReviewItems(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	dbID, err := s.dbQuery(ctx, r)
	if err != nil {
		return err
	}
	kind, err := enumQuery(r, "kind", map[string]bool{"DELIVERY_ORDER": true, "SALES_RETURN": true})
	if err != nil {
		return err
	}
	groups := map[string]bool{}
	for _, g := range reviewGroups {
		groups[g] = true
	}
	group, err := enumQuery(r, "group", groups)
	if err != nil {
		return err
	}
	status, err := enumQuery(r, "status", map[string]bool{"OPEN": true, "RESOLVED": true, "IGNORED": true})
	if err != nil {
		return err
	}
	st := "OPEN"
	if status != nil {
		st = *status
	}
	with := `WITH it AS (SELECT u.*, ` + groupSQL + ` AS grp FROM (` + reviewUnion + `) u) `
	conds := `($1::bigint[] IS NULL OR it.dbid = ANY($1)) AND ($2::bigint IS NULL OR it.dbid = $2)
		AND ($3::text IS NULL OR it.kind = $3) AND it.st = $4`
	args := []any{scopeArg(p), dbID, kind, st}
	counts := map[string]int{"ALL": 0}
	for _, g := range reviewGroups {
		counts[g] = 0
	}
	rows, err := s.pool.Query(ctx, with+`SELECT it.grp, count(*) FROM it WHERE `+conds+` GROUP BY 1`, args...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var g string
		var n int
		if err := rows.Scan(&g, &n); err != nil {
			rows.Close()
			return err
		}
		counts[g] = n
		counts["ALL"] += n
	}
	if err := rows.Err(); err != nil {
		return err
	}
	total := counts["ALL"]
	args = append(args, group)
	conds += ` AND ($5::text IS NULL OR it.grp = $5)`
	if group != nil {
		total = counts[*group]
	}
	order := `it.since ASC NULLS LAST, it.kind, it.id`
	if st != "OPEN" {
		order = `it.resolved_at DESC NULLS LAST, it.kind, it.id`
	}
	args = append(args, size, (page-1)*size)
	rows, err = s.pool.Query(ctx, with+`SELECT it.kind, it.id, db.public_id, db.alias, it.num, to_char(it.trans_date, 'YYYY-MM-DD'),
		  it.code, it.grp, it.st, it.since, it.resolved_at, au.public_id, au.name, it.note, c.customer_no, c.name,
		  mem.public_id, COALESCE(mem.company_name, mu.name), mem.membership_number, mem.category, it.eval,
		  COALESCE(a.eff, 0), ld.public_id, ld.do_number
		FROM it JOIN accurate_databases db ON db.id = it.dbid
		LEFT JOIN admin_users au ON au.id = it.resolved_by
		LEFT JOIN accurate_customers c ON c.accurate_database_id = it.dbid AND c.accurate_customer_id = it.cust
		LEFT JOIN LATERAL (SELECT pa.membership_id,
		    pa.posted_pending + pa.posted_available - pa.posted_debt - pa.posted_absorbed AS eff
		  FROM point_accruals pa WHERE it.kind = 'DELIVERY_ORDER' AND pa.delivery_order_id = it.id
		  ORDER BY pa.id DESC LIMIT 1) a ON true
		LEFT JOIN LATERAL (SELECT mcm.membership_id FROM membership_customer_mappings mcm
		  WHERE mcm.accurate_database_id = it.dbid AND mcm.accurate_customer_id = it.cust AND mcm.status = 'LINKED'
		  LIMIT 1) mp ON true
		LEFT JOIN memberships mem ON mem.id = COALESCE(a.membership_id, mp.membership_id)
		LEFT JOIN member_users mu ON mu.id = mem.member_user_id
		LEFT JOIN delivery_orders ld ON ld.id = it.linked
		WHERE `+conds+` ORDER BY `+order+` LIMIT $6 OFFSET $7`, args...)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*reviewItem, error) {
		v := &reviewItem{}
		var id int64
		var adminPub, memPub *uuid.UUID
		var adminName, memName, memNo, memCat, ldNo *string
		var eval []byte
		var ldPub *uuid.UUID
		err := row.Scan(&v.Kind, &id, &v.Company.DatabaseID, &v.Company.Name, &v.Number, &v.TransDate, &v.ReasonCode,
			&v.Group, &v.Status, &v.ReviewSince, &v.ResolvedAt, &adminPub, &adminName, &v.Note, &v.CustomerNo,
			&v.CustomerName, &memPub, &memName, &memNo, &memCat, &eval, &v.FrozenPoints, &ldPub, &ldNo)
		if err != nil {
			return nil, err
		}
		if adminPub != nil {
			v.ResolvedBy = &admin.AdminRef{ID: *adminPub, Name: deref(adminName)}
		}
		if memPub != nil {
			v.Member = &memberRef{ID: *memPub, Name: deref(memName), Number: deref(memNo), Category: deref(memCat)}
		}
		if ldPub != nil {
			v.LinkedDO = &docRef{ID: *ldPub, Number: deref(ldNo)}
		}
		if v.Status != "OPEN" {
			v.FrozenPoints = 0
		}
		if len(eval) > 0 {
			ev := points.Evaluation{}
			if json.Unmarshal(eval, &ev) == nil {
				for _, i := range ev.Issues {
					if i.Code == v.ReasonCode {
						d, l := i.Detail, i.Line
						v.ReasonDetail = &d
						if l > 0 {
							v.ReasonLine = &l
						}
						break
					}
				}
			}
		}
		if v.Kind == "SALES_RETURN" {
			v.ID = s.retIDs.UUID(id)
		} else {
			v.ID, err = s.doPublic(ctx, id)
		}
		return v, err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, items, map[string]any{"page": page, "page_size": size, "total": total, "counts": counts})
	return nil
}

func (s *Service) doPublic(ctx context.Context, id int64) (uuid.UUID, error) {
	var pub uuid.UUID
	err := s.pool.QueryRow(ctx, `SELECT public_id FROM delivery_orders WHERE id = $1`, id).Scan(&pub)
	return pub, err
}

// ---- retur ----

type returnRef struct {
	ID         int64
	PublicID   uuid.UUID
	DBID       int64
	Number     string
	TransDate  time.Time
	CustomerID *int64
	DOID       *int64
	LinkedDO   *int64
	Status     string
	Deleted    bool
}

func (s *Service) returnParam(ctx context.Context, q db.Q, r *http.Request, lock bool) (*returnRef, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "sales_return_id"))
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	id, err := s.retIDs.FromUUID(pub)
	if err != nil {
		return nil, httpx.ErrNotFound()
	}
	sql := `SELECT id, accurate_database_id, return_number, trans_date, accurate_customer_id, delivery_order_id,
		linked_delivery_order_id, review_status, deleted_in_source FROM sales_returns WHERE id = $1`
	if lock {
		sql += ` FOR UPDATE`
	}
	v := &returnRef{PublicID: pub}
	err = q.QueryRow(ctx, sql, id).Scan(&v.ID, &v.DBID, &v.Number, &v.TransDate, &v.CustomerID, &v.DOID, &v.LinkedDO,
		&v.Status, &v.Deleted)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !admin.PrincipalFrom(ctx).InScope(v.DBID)) {
		return nil, httpx.ErrNotFound()
	}
	return v, err
}

type returnLine struct {
	LineNo   int     `json:"line_no"`
	ItemNo   *string `json:"item_no"`
	ItemName *string `json:"item_name"`
	Quantity string  `json:"quantity"`
}

type returnView struct {
	ID               uuid.UUID        `json:"id"`
	Number           string           `json:"return_number"`
	TransDate        string           `json:"trans_date"`
	Company          admin.CompanyRef `json:"company"`
	CustomerNo       *string          `json:"customer_no"`
	CustomerName     *string          `json:"customer_name"`
	Member           *memberRef       `json:"member"`
	ReturnType       *string          `json:"return_type"`
	InvoiceNumber    *string          `json:"invoice_number"`
	DONumberRef      *string          `json:"delivery_order_number"`
	DeliveryOrder    *docRef          `json:"delivery_order"`
	LinkedDO         *docRef          `json:"linked_delivery_order"`
	ReviewStatus     string           `json:"review_status"`
	ReviewSince      *time.Time       `json:"review_since"`
	ReviewedAt       *time.Time       `json:"reviewed_at"`
	ReviewedBy       *admin.AdminRef  `json:"reviewed_by"`
	ReviewNote       *string          `json:"review_note"`
	Deleted          bool             `json:"deleted_in_source"`
	Lines            []returnLine     `json:"lines"`
	PendingApprovals []any            `json:"pending_approvals"`
}

func (s *Service) returnView(ctx context.Context, q db.Q, ref *returnRef) (*returnView, error) {
	v := &returnView{ID: ref.PublicID, PendingApprovals: []any{}}
	var doPub, ldPub, memPub *uuid.UUID
	var doNo, ldNo, memName, memNo, memCat *string
	var reviewer *int64
	err := q.QueryRow(ctx, `SELECT r.return_number, to_char(r.trans_date, 'YYYY-MM-DD'), db.public_id, db.alias,
		  c.customer_no, c.name, mem.public_id, COALESCE(mem.company_name, mu.name), mem.membership_number, mem.category,
		  r.return_type, r.invoice_number, r.delivery_order_number, d.public_id, d.do_number, ld.public_id, ld.do_number,
		  r.review_status, r.review_since, r.reviewed_at, r.reviewed_by_admin_id, r.review_note, r.deleted_in_source
		FROM sales_returns r JOIN accurate_databases db ON db.id = r.accurate_database_id
		LEFT JOIN accurate_customers c ON c.accurate_database_id = r.accurate_database_id
		  AND c.accurate_customer_id = r.accurate_customer_id
		LEFT JOIN LATERAL (SELECT mcm.membership_id FROM membership_customer_mappings mcm
		  WHERE mcm.accurate_database_id = r.accurate_database_id AND mcm.accurate_customer_id = r.accurate_customer_id
		    AND mcm.status = 'LINKED' LIMIT 1) mp ON true
		LEFT JOIN memberships mem ON mem.id = mp.membership_id
		LEFT JOIN member_users mu ON mu.id = mem.member_user_id
		LEFT JOIN delivery_orders d ON d.id = r.delivery_order_id
		LEFT JOIN delivery_orders ld ON ld.id = r.linked_delivery_order_id
		WHERE r.id = $1`, ref.ID).Scan(&v.Number, &v.TransDate, &v.Company.DatabaseID, &v.Company.Name, &v.CustomerNo,
		&v.CustomerName, &memPub, &memName, &memNo, &memCat, &v.ReturnType, &v.InvoiceNumber, &v.DONumberRef, &doPub, &doNo,
		&ldPub, &ldNo, &v.ReviewStatus, &v.ReviewSince, &v.ReviewedAt, &reviewer, &v.ReviewNote, &v.Deleted)
	if err != nil {
		return nil, err
	}
	if memPub != nil {
		v.Member = &memberRef{ID: *memPub, Name: deref(memName), Number: deref(memNo), Category: deref(memCat)}
	}
	if doPub != nil {
		v.DeliveryOrder = &docRef{ID: *doPub, Number: deref(doNo)}
	}
	if ldPub != nil {
		v.LinkedDO = &docRef{ID: *ldPub, Number: deref(ldNo)}
	}
	if reviewer != nil {
		if v.ReviewedBy, err = adminRef(ctx, q, *reviewer); err != nil {
			return nil, err
		}
	}
	rows, err := q.Query(ctx, `SELECT l.line_no, i.item_no, i.name, l.quantity::text FROM sales_return_lines l
		JOIN sales_returns r ON r.id = l.sales_return_id
		LEFT JOIN accurate_items i ON i.accurate_database_id = r.accurate_database_id AND i.accurate_item_id = l.accurate_item_id
		WHERE l.sales_return_id = $1 ORDER BY l.line_no`, ref.ID)
	if err != nil {
		return nil, err
	}
	v.Lines, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (returnLine, error) {
		var l returnLine
		return l, r.Scan(&l.LineNo, &l.ItemNo, &l.ItemName, &l.Quantity)
	})
	if err != nil {
		return nil, err
	}
	if v.Lines == nil {
		v.Lines = []returnLine{}
	}
	m, err := s.adm.PendingApprovals(ctx, q, admin.PrincipalFrom(ctx), entityReturn, []int64{ref.ID})
	if err != nil {
		return nil, err
	}
	if a, ok := m[ref.ID]; ok {
		v.PendingApprovals = append(v.PendingApprovals, a)
	}
	return v, nil
}

func (s *Service) handleReturn(w http.ResponseWriter, r *http.Request) error {
	ref, err := s.returnParam(r.Context(), s.pool, r, false)
	if err != nil {
		return err
	}
	v, err := s.returnView(r.Context(), s.pool, ref)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, v, nil)
	return nil
}

// ---- kandidat DO asal (keputusan desain 12–13 dokumen 27) ----

// maxCandidates: batas tampilan panel A-15.2, bukan aturan bisnis.
const maxCandidates = 10

type candItem struct {
	ItemNo       *string `json:"item_no"`
	ItemName     *string `json:"item_name"`
	ReturnQty    string  `json:"return_qty"`
	DOQty        string  `json:"do_qty"`
	RemainingQty string  `json:"remaining_qty"`
	enough       bool
}

type candidate struct {
	doID          int64
	DeliveryOrder *doItem    `json:"delivery_order"`
	Items         []candItem `json:"items"`
	CoversAll     bool       `json:"covers_all"`
	Impact        *impact    `json:"impact"`
}

type impact struct {
	Outcome         string  `json:"outcome"`
	EnginePosted    int64   `json:"engine_posted_points"`
	TargetAfter     int64   `json:"target_points_after"`
	PointDelta      int64   `json:"point_delta"`
	Bucket          *string `json:"bucket"`
	AvailableBefore *int64  `json:"member_available_before"`
	AvailableAfter  *int64  `json:"member_available_after"`
}

// candidates: DO dari database dan customer yang sama, tanggal DO tidak setelah tanggal retur, memuat barang retur
// dengan sisa qty > 0 (qty baris revisi terakhir dikurangi retur lain yang sudah menunjuk DO itu).
func (s *Service) candidates(ctx context.Context, q db.Q, ret *returnRef, only *int64) ([]*candidate, error) {
	if ret.CustomerID == nil {
		return []*candidate{}, nil
	}
	rows, err := q.Query(ctx, `
		WITH ret AS (SELECT accurate_item_id, sum(quantity) AS q FROM sales_return_lines WHERE sales_return_id = $1 GROUP BY 1),
		dq AS (
		  SELECT d.id, d.trans_date, l.accurate_item_id, sum(l.quantity) AS q
		  FROM delivery_orders d
		  JOIN delivery_order_revisions rv ON rv.delivery_order_id = d.id AND rv.revision_no = d.current_revision_no
		  JOIN delivery_order_lines l ON l.revision_id = rv.id
		  WHERE d.accurate_database_id = $2 AND d.accurate_customer_id = $3 AND d.trans_date <= $4
		    AND NOT d.deleted_in_source AND d.processing_status <> 'IGNORED'
		    AND l.accurate_item_id IN (SELECT accurate_item_id FROM ret) AND ($5::bigint IS NULL OR d.id = $5)
		  GROUP BY 1, 2, 3),
		used AS (
		  SELECT COALESCE(r.delivery_order_id, r.linked_delivery_order_id) AS do_id, rl.accurate_item_id, sum(rl.quantity) AS q
		  FROM sales_returns r JOIN sales_return_lines rl ON rl.sales_return_id = r.id
		  WHERE r.id <> $1 AND NOT r.deleted_in_source AND r.review_status <> 'IGNORED'
		    AND COALESCE(r.delivery_order_id, r.linked_delivery_order_id) IN (SELECT id FROM dq)
		  GROUP BY 1, 2),
		x AS (
		  SELECT dq.id, dq.trans_date, dq.accurate_item_id, ret.q AS rq, dq.q AS dqty, dq.q - COALESCE(u.q, 0) AS rem
		  FROM dq JOIN ret USING (accurate_item_id)
		  LEFT JOIN used u ON u.do_id = dq.id AND u.accurate_item_id = dq.accurate_item_id),
		ok AS (SELECT id FROM x GROUP BY id HAVING bool_or(rem > 0) ORDER BY max(trans_date) DESC, id DESC LIMIT $6)
		SELECT x.id, i.item_no, i.name, x.rq::text, x.dqty::text, GREATEST(x.rem, 0)::text, x.rem >= x.rq
		FROM x JOIN ok USING (id)
		LEFT JOIN accurate_items i ON i.accurate_database_id = $2 AND i.accurate_item_id = x.accurate_item_id
		ORDER BY x.trans_date DESC, x.id DESC, i.item_no`, ret.ID, ret.DBID, *ret.CustomerID, ret.TransDate, only, maxCandidates)
	if err != nil {
		return nil, err
	}
	out := []*candidate{}
	byID := map[int64]*candidate{}
	for rows.Next() {
		var id int64
		var it candItem
		if err := rows.Scan(&id, &it.ItemNo, &it.ItemName, &it.ReturnQty, &it.DOQty, &it.RemainingQty, &it.enough); err != nil {
			rows.Close()
			return nil, err
		}
		c := byID[id]
		if c == nil {
			c = &candidate{doID: id, CoversAll: true}
			byID[id] = c
			out = append(out, c)
		}
		c.Items = append(c.Items, it)
		c.CoversAll = c.CoversAll && it.enough
	}
	return out, rows.Err()
}

func (s *Service) handleLinkCandidates(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	ret, err := s.returnParam(ctx, s.pool, r, false)
	if err != nil {
		return err
	}
	if ret.Status != "PENDING_REVIEW" || ret.Deleted {
		return conflict("RETURN_NOT_IN_REVIEW", "retur tidak sedang ditinjau")
	}
	cs, err := s.candidates(ctx, s.pool, ret, nil)
	if err != nil {
		return err
	}
	p := admin.PrincipalFrom(ctx)
	for _, c := range cs {
		if c.DeliveryOrder, err = s.loadItem(ctx, s.pool, c.doID); err != nil {
			return err
		}
		if c.Impact, err = s.linkImpact(ctx, ret.ID, c.doID); err != nil {
			return err
		}
	}
	items := make([]*doItem, 0, len(cs))
	for _, c := range cs {
		items = append(items, c.DeliveryOrder)
	}
	if err := s.markShared(ctx, p, items); err != nil {
		return err
	}
	httpx.Data(w, 200, cs, nil)
	return nil
}

// linkImpact: dampak poin penautan, dihitung mesin dalam transaksi yang dibatalkan (A-15.2).
func (s *Service) linkImpact(ctx context.Context, returnID, doID int64) (*impact, error) {
	sim, err := s.pts.SimulateReturnLink(ctx, returnID, doID)
	if err != nil {
		return nil, err
	}
	im := &impact{Outcome: sim.Outcome, EnginePosted: sim.Posted.Effective(), TargetAfter: sim.Target,
		PointDelta: sim.Delta, Bucket: nilIfEmpty(sim.Bucket)}
	if sim.Posted != nil && sim.Posted.MembershipID != nil {
		bal, err := points.MemberBalance(ctx, s.pool, *sim.Posted.MembershipID)
		if err != nil {
			return nil, err
		}
		before, after := bal.Available, bal.Available
		if sim.Bucket == points.AVAILABLE {
			after += sim.Delta
		}
		im.AvailableBefore, im.AvailableAfter = &before, &after
	}
	return im, nil
}

// ---- tautkan dan abaikan retur ----

type linkPayload struct {
	SalesReturnID   string `json:"sales_return_id"`
	DeliveryOrderID string `json:"delivery_order_id"`
	Note            string `json:"note"`
}

func (s *Service) handleLink(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	key, err := requireIdem(r)
	if err != nil {
		return err
	}
	var body struct {
		DeliveryOrderID *string `json:"delivery_order_id"`
		Note            *string `json:"note"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	f := httpx.Fields{}
	var doPub uuid.UUID
	if body.DeliveryOrderID == nil || strings.TrimSpace(*body.DeliveryOrderID) == "" {
		f.Add("delivery_order_id", "REQUIRED")
	} else if doPub, err = uuid.Parse(*body.DeliveryOrderID); err != nil {
		f.Add("delivery_order_id", "INVALID")
	}
	note, code := textCode(body.Note)
	if code != "" {
		f.Add("note", code)
	}
	if err := f.Err(); err != nil {
		return err
	}
	return db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		ret, err := s.returnParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if ret.Status != "PENDING_REVIEW" || ret.Deleted || ret.DOID != nil {
			return conflict("RETURN_NOT_IN_REVIEW", "retur tidak sedang ditinjau")
		}
		doID, err := s.candidateDO(ctx, tx, ret, doPub)
		if err != nil {
			return err
		}
		var doNo string
		if err := tx.QueryRow(ctx, `SELECT do_number FROM delivery_orders WHERE id = $1`, doID).Scan(&doNo); err != nil {
			return err
		}
		return s.submit(w, r, tx, admin.ApprovalInput{ActionType: "RETURN_LINK",
			Payload: linkPayload{SalesReturnID: ret.PublicID.String(), DeliveryOrderID: doPub.String(), Note: note},
			Summary: fmt.Sprintf("Tautkan retur %s ke faktur %s", ret.Number, doNo), EntityType: entityReturn,
			EntityID: &ret.ID, DBID: &ret.DBID, MakerNote: &note, IdempotencyKey: key})
	})
}

// candidateDO memastikan DO yang dipilih masih kandidat retur ini. Bukan kandidat (termasuk di luar cakupan) → 422.
func (s *Service) candidateDO(ctx context.Context, q db.Q, ret *returnRef, doPub uuid.UUID) (int64, error) {
	var doID, dbID int64
	err := q.QueryRow(ctx, `SELECT id, accurate_database_id FROM delivery_orders WHERE public_id = $1`, doPub).Scan(&doID, &dbID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.Fields{"delivery_order_id": "NOT_A_CANDIDATE"}.Err()
	}
	if err != nil {
		return 0, err
	}
	if dbID != ret.DBID {
		return 0, httpx.Fields{"delivery_order_id": "NOT_A_CANDIDATE"}.Err()
	}
	cs, err := s.candidates(ctx, q, ret, &doID)
	if err != nil {
		return 0, err
	}
	if len(cs) == 0 {
		return 0, httpx.Fields{"delivery_order_id": "NOT_A_CANDIDATE"}.Err()
	}
	return doID, nil
}

func (s *Service) handleIgnoreReturn(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var body struct {
		Reason *string `json:"reason"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		return err
	}
	reason, err := requiredText("reason", body.Reason)
	if err != nil {
		return err
	}
	p := admin.PrincipalFrom(ctx)
	var ret *returnRef
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		ret, err = s.returnParam(ctx, tx, r, true)
		if err != nil {
			return err
		}
		if ret.Status != "PENDING_REVIEW" || ret.Deleted {
			return conflict("RETURN_NOT_IN_REVIEW", "retur tidak sedang ditinjau")
		}
		var pending bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM approval_requests WHERE status = 'PENDING'
			AND entity_type = $1 AND entity_id = $2)`, entityReturn, ret.ID).Scan(&pending); err != nil {
			return err
		}
		if pending {
			return httpx.E(409, "APPROVAL_ALREADY_PENDING", "penautan retur ini sedang menunggu persetujuan")
		}
		if _, err := tx.Exec(ctx, `UPDATE sales_returns SET review_status = 'IGNORED', reviewed_by_admin_id = $2,
			reviewed_at = $3, review_note = $4, review_since = NULL WHERE id = $1`, ret.ID, p.AdminID, s.now(), reason); err != nil {
			return err
		}
		return audit(ctx, tx, "sales_return.ignore", entityReturn, ret.PublicID.String(), ret.DBID,
			map[string]any{"review_status": "PENDING_REVIEW"}, map[string]any{"review_status": "IGNORED", "reason": reason})
	})
	if err != nil {
		return err
	}
	v, err := s.returnView(ctx, s.pool, ret)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, v, nil)
	return nil
}
