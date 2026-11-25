package transactions

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/points"
)

// Detail DO (A-04, dokumen 14). Semua angka dibaca dari data yang sudah disimpan sinkron dan mesin poin; halaman ini
// tidak menghitung apa pun sendiri kecuali penjumlahan baris untuk blok "Perhitungan poin".

type lineView struct {
	LineNo          int     `json:"line_no"`
	ItemNo          *string `json:"item_no"`
	ItemName        string  `json:"item_name"`
	Quantity        string  `json:"quantity"`
	UnitName        *string `json:"unit_name"`
	UnitPrice       *string `json:"unit_price"`
	DiscPercent     *string `json:"disc_percent"`
	CashDiscount    *string `json:"cash_discount"`
	TaxAmount       *string `json:"tax_amount"`
	GrossAmount     *string `json:"gross_amount"`
	NetAmount       *string `json:"net_amount"`
	HeaderDiscAlloc *string `json:"header_disc_alloc"`
	IsEligible      bool    `json:"is_eligible"`
	EligibleAmount  string  `json:"eligible_amount"`
}

type calculation struct {
	GrossAmount        string  `json:"gross_amount"`
	LineDiscountAmount string  `json:"line_discount_amount"`
	HeaderDiscAlloc    string  `json:"header_discount_alloc"`
	TaxExcludedAmount  *string `json:"tax_excluded_amount"`
	EligibleBefore     string  `json:"eligible_before_returns"`
	ReturnedAmount     *string `json:"returned_amount"`
	EligibleAmount     string  `json:"eligible_amount"`
	Percentage         string  `json:"percentage"`
	TargetPoints       int64   `json:"target_points"`
	Rounding           string  `json:"rounding"`
}

type checkView struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Passed *bool  `json:"passed"`
	Detail string `json:"detail,omitempty"`
}

// issueView: masalah mesin tanpa ID barang Accurate (integer); baris DO sudah menunjuk barangnya.
type issueView struct {
	Code   string `json:"code"`
	Line   int    `json:"line,omitempty"`
	Detail string `json:"detail"`
}

func issueViews(ev *points.Evaluation) []issueView {
	out := []issueView{}
	if ev != nil {
		for _, i := range ev.Issues {
			out = append(out, issueView{Code: i.Code, Line: i.Line, Detail: i.Detail})
		}
	}
	return out
}

type evaluationView struct {
	EvaluatedAt time.Time   `json:"evaluated_at"`
	Outcome     string      `json:"outcome"`
	RevisionNo  int         `json:"revision_no"`
	Program     string      `json:"program,omitempty"`
	ValueSource string      `json:"value_source,omitempty"`
	Issues      []issueView `json:"issues"`
	Returns     []string    `json:"returns"`
}

type revisionView struct {
	RevisionNo     int       `json:"revision_no"`
	ChangeType     string    `json:"change_type"`
	DetectedAt     time.Time `json:"detected_at"`
	AccurateStatus *string   `json:"accurate_status"`
	ApprovalStatus *string   `json:"approval_status"`
	PayloadHash    string    `json:"payload_hash"`
	HasPayload     bool      `json:"has_payload"`
	// Target per revisi tidak disimpan mesin (target-state); layar menampilkan entri ledger menurut waktu.
	TargetPoints *int64 `json:"target_points"`
}

type accrualView struct {
	ID              uuid.UUID  `json:"id"`
	State           string     `json:"state"`
	HoldReason      *string    `json:"hold_reason"`
	Program         progRef    `json:"program"`
	ActivationBasis string     `json:"activation_basis"`
	TargetPoints    int64      `json:"target_points"`
	EnginePosted    int64      `json:"engine_posted_points"`
	PostedPending   int64      `json:"posted_pending"`
	PostedAvailable int64      `json:"posted_available"`
	PostedDebt      int64      `json:"posted_debt"`
	ManualPoints    int64      `json:"manual_adjustment_points"`
	DeltaPoints     int64      `json:"delta_points"`
	ClaimDeadline   *string    `json:"claim_deadline"`
	ActivatedAt     *time.Time `json:"activated_at"`
}

type progRef struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ledgerView struct {
	ID            uuid.UUID `json:"id"`
	EntryType     string    `json:"entry_type"`
	Bucket        string    `json:"bucket"`
	Points        int64     `json:"points"`
	BalanceAfter  int64     `json:"bucket_balance_after"`
	SourceType    string    `json:"source_type"`
	Reason        *string   `json:"reason"`
	RelatedDocNo  *string   `json:"related_document_no"`
	CreatedByType string    `json:"created_by_type"`
	CreatedAt     time.Time `json:"created_at"`
}

type relatedDoc struct {
	Type          string     `json:"type"`
	ID            *uuid.UUID `json:"id,omitempty"`
	Number        string     `json:"number"`
	TransDate     *string    `json:"trans_date"`
	IsPaid        *bool      `json:"is_paid,omitempty"`
	TotalAmount   *string    `json:"total_amount,omitempty"`
	Deleted       bool       `json:"deleted_in_source"`
	LinkedByAdmin bool       `json:"linked_by_admin,omitempty"`
	ReviewStatus  *string    `json:"review_status,omitempty"`
}

type syncInfo struct {
	BlockedReason *string    `json:"blocked_reason"`
	LastSuccessAt *time.Time `json:"last_success_sync_at"`
}

type ignoredInfo struct {
	At     time.Time       `json:"at"`
	By     *admin.AdminRef `json:"by"`
	Reason string          `json:"reason"`
}

type detailView struct {
	*doItem
	Lines            []lineView      `json:"lines"`
	Calculation      *calculation    `json:"calculation"`
	Checks           []checkView     `json:"checks"`
	Evaluation       *evaluationView `json:"evaluation"`
	Revisions        []revisionView  `json:"revisions"`
	Accrual          *accrualView    `json:"accrual"`
	Ledger           []ledgerView    `json:"ledger"`
	Related          []relatedDoc    `json:"related_documents"`
	ReviewSince      *time.Time      `json:"review_since"`
	Ignored          *ignoredInfo    `json:"ignored"`
	Sync             syncInfo        `json:"sync"`
	AdjustAllowed    bool            `json:"adjustment_allowed"`
	AdjustBlocked    *string         `json:"adjustment_blocked_reason"`
	AdjustBucket     *string         `json:"adjustment_bucket"`
	MemberAvailable  *int64          `json:"member_available_points"`
	PendingApprovals []any           `json:"pending_approvals"`
}

func (s *Service) handleDetail(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	ref, err := s.doParam(ctx, s.pool, r, false)
	if err != nil {
		return err
	}
	v, err := s.detail(ctx, s.pool, ref)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, v, nil)
	return nil
}

func (s *Service) loadItem(ctx context.Context, q db.Q, doID int64) (*doItem, error) {
	return scanDO(q.QueryRow(ctx, `SELECT `+doCols+doFrom+` WHERE d.id = $1`, doID))
}

func (s *Service) detail(ctx context.Context, q db.Q, ref *doRef) (*detailView, error) {
	p := admin.PrincipalFrom(ctx)
	it, err := s.loadItem(ctx, q, ref.ID)
	if err != nil {
		return nil, err
	}
	if err := s.markShared(ctx, p, []*doItem{it}); err != nil {
		return nil, err
	}
	v := &detailView{doItem: it, Checks: []checkView{}, PendingApprovals: []any{}}
	if v.Lines, err = s.lines(ctx, q, ref.ID); err != nil {
		return nil, err
	}
	var inclusive *bool
	var ignoredAt *time.Time
	var ignoredBy *int64
	var ignoreReason *string
	if err := q.QueryRow(ctx, `SELECT inclusive_tax, review_since, ignored_at, ignored_by_admin_id, ignore_reason
		FROM delivery_orders WHERE id = $1`, ref.ID).Scan(&inclusive, &v.ReviewSince, &ignoredAt, &ignoredBy, &ignoreReason); err != nil {
		return nil, err
	}
	if ignoredAt != nil {
		v.Ignored = &ignoredInfo{At: *ignoredAt, Reason: deref(ignoreReason)}
		if ignoredBy != nil {
			v.Ignored.By, err = adminRef(ctx, q, *ignoredBy)
			if err != nil {
				return nil, err
			}
		}
	}
	if ev := it.eval; ev != nil {
		for _, c := range ev.Checks {
			v.Checks = append(v.Checks, checkView{ID: c.ID, Code: c.Code, Passed: c.OK, Detail: c.Detail})
		}
		rets := ev.Returns
		if rets == nil {
			rets = []string{}
		}
		v.Evaluation = &evaluationView{EvaluatedAt: ev.EvaluatedAt, Outcome: ev.Outcome, RevisionNo: ev.RevisionNo,
			Program: ev.Program, ValueSource: ev.ValueSource, Issues: issueViews(ev), Returns: rets}
		v.Calculation = calcOf(ev, v.Lines, inclusive)
	}
	if v.Revisions, err = s.revisions(ctx, q, ref.ID); err != nil {
		return nil, err
	}
	if v.Ledger, err = s.ledger(ctx, q, ref.ID); err != nil {
		return nil, err
	}
	if v.Related, err = s.related(ctx, q, ref.ID); err != nil {
		return nil, err
	}
	if v.Accrual, err = s.accrual(ctx, q, ref.ID, v.Ledger); err != nil {
		return nil, err
	}
	blocked, err := s.sync.DOSyncBlocked(ctx, q, ref.DBID)
	if err != nil {
		return nil, err
	}
	if blocked != "" {
		v.Sync.BlockedReason = &blocked
	}
	if err := q.QueryRow(ctx, `SELECT last_success_sync_at FROM accurate_databases WHERE id = $1`, ref.DBID).
		Scan(&v.Sync.LastSuccessAt); err != nil {
		return nil, err
	}
	pend, err := s.pendingTypes(ctx, q, ref.ID)
	if err != nil {
		return nil, err
	}
	blockedAdj, bucket, err := s.adjustBlock(ctx, q, ref, pend)
	if err != nil {
		return nil, err
	}
	v.AdjustAllowed, v.AdjustBlocked = blockedAdj == "", nilIfEmpty(blockedAdj)
	v.AdjustBucket = nilIfEmpty(bucket)
	if v.Member != nil {
		var mid int64
		if err := q.QueryRow(ctx, `SELECT id FROM memberships WHERE public_id = $1`, v.Member.ID).Scan(&mid); err != nil {
			return nil, err
		}
		bal, err := points.MemberBalance(ctx, q, mid)
		if err != nil {
			return nil, err
		}
		v.MemberAvailable = &bal.Available
	}
	views, err := s.pendingViews(ctx, q, p, ref.ID)
	if err != nil {
		return nil, err
	}
	v.PendingApprovals = views
	return v, nil
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func adminRef(ctx context.Context, q db.Q, id int64) (*admin.AdminRef, error) {
	a := &admin.AdminRef{}
	err := q.QueryRow(ctx, `SELECT public_id, name FROM admin_users WHERE id = $1`, id).Scan(&a.ID, &a.Name)
	return a, err
}

func (s *Service) lines(ctx context.Context, q db.Q, doID int64) ([]lineView, error) {
	rows, err := q.Query(ctx, `SELECT l.line_no, l.item_no, COALESCE(l.item_name, ''), l.quantity::text, l.unit_name,
		  l.unit_price::text, l.disc_percent::text, l.cash_discount::text, l.tax_amount::text, l.gross_amount::text,
		  l.net_amount::text, l.header_disc_alloc::text, l.is_eligible, l.eligible_amount::text
		FROM delivery_order_lines l
		JOIN delivery_order_revisions rv ON rv.id = l.revision_id
		JOIN delivery_orders d ON d.id = rv.delivery_order_id AND rv.revision_no = d.current_revision_no
		WHERE d.id = $1 ORDER BY l.line_no`, doID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (lineView, error) {
		var l lineView
		err := r.Scan(&l.LineNo, &l.ItemNo, &l.ItemName, &l.Quantity, &l.UnitName, &l.UnitPrice, &l.DiscPercent,
			&l.CashDiscount, &l.TaxAmount, &l.GrossAmount, &l.NetAmount, &l.HeaderDiscAlloc, &l.IsEligible, &l.EligibleAmount)
		return l, err
	})
	if out == nil {
		out = []lineView{}
	}
	return out, err
}

// calcOf: blok "Perhitungan poin" (Phase 1 §B7). Hanya bila mesin menghasilkan nilai (bukan NEEDS_REVIEW).
func calcOf(ev *points.Evaluation, lines []lineView, inclusive *bool) *calculation {
	if ev.Eligible == "" || ev.RulePercent == "" {
		return nil
	}
	gross, net, alloc, tax := new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat)
	add := func(acc *big.Rat, s *string) {
		if r, err := points.ParseDecimal(s); err == nil && r != nil {
			acc.Add(acc, r)
		}
	}
	// Hanya baris produk program, agar rinciannya berjumlah sama dengan nilai dihitung (hi-fi A-04.1).
	for _, l := range lines {
		if !l.IsEligible {
			continue
		}
		add(gross, l.GrossAmount)
		add(net, l.NetAmount)
		add(alloc, l.HeaderDiscAlloc)
		add(tax, l.TaxAmount)
	}
	c := &calculation{GrossAmount: points.Dec2(gross), LineDiscountAmount: points.Dec2(new(big.Rat).Sub(gross, net)),
		HeaderDiscAlloc: points.Dec2(alloc), EligibleBefore: ev.EligibleBefore, EligibleAmount: ev.Eligible,
		Percentage: ev.RulePercent, TargetPoints: ev.Target, Rounding: "FLOOR_PER_DO"}
	if inclusive != nil && *inclusive {
		t := points.Dec2(tax)
		c.TaxExcludedAmount = &t
	}
	if ev.Returned != "" {
		c.ReturnedAmount = &ev.Returned
	}
	return c
}

func (s *Service) revisions(ctx context.Context, q db.Q, doID int64) ([]revisionView, error) {
	rows, err := q.Query(ctx, `SELECT revision_no, change_type, detected_at, status, approval_status, payload_hash,
		  raw_document_id IS NOT NULL
		FROM delivery_order_revisions WHERE delivery_order_id = $1 ORDER BY revision_no DESC`, doID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (revisionView, error) {
		var v revisionView
		var hash []byte
		err := r.Scan(&v.RevisionNo, &v.ChangeType, &v.DetectedAt, &v.AccurateStatus, &v.ApprovalStatus, &hash, &v.HasPayload)
		v.PayloadHash = hex.EncodeToString(hash)
		return v, err
	})
	if out == nil {
		out = []revisionView{}
	}
	return out, err
}

// ledger: entri DO ini, terlama dulu (keputusan desain 8 dokumen 14).
func (s *Service) ledger(ctx context.Context, q db.Q, doID int64) ([]ledgerView, error) {
	rows, err := q.Query(ctx, `SELECT ledger_uid, entry_type, bucket, points, bucket_balance_after, source_type, reason,
		  related_document_no, created_by_type, created_at
		FROM point_ledger WHERE delivery_order_id = $1 ORDER BY id`, doID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ledgerView, error) {
		var v ledgerView
		err := r.Scan(&v.ID, &v.EntryType, &v.Bucket, &v.Points, &v.BalanceAfter, &v.SourceType, &v.Reason,
			&v.RelatedDocNo, &v.CreatedByType, &v.CreatedAt)
		return v, err
	})
	if out == nil {
		out = []ledgerView{}
	}
	return out, err
}

func (s *Service) related(ctx context.Context, q db.Q, doID int64) ([]relatedDoc, error) {
	out := []relatedDoc{}
	rows, err := q.Query(ctx, `SELECT DISTINCT i.id, i.invoice_number, to_char(i.trans_date, 'YYYY-MM-DD'), i.is_paid,
		  i.total_amount::text, i.deleted_in_source
		FROM sales_invoices i JOIN sales_invoice_lines l ON l.sales_invoice_id = i.id
		WHERE l.delivery_order_id = $1 ORDER BY 3, 1`, doID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		d := relatedDoc{Type: "SALES_INVOICE"}
		var id int64
		if err := rows.Scan(&id, &d.Number, &d.TransDate, &d.IsPaid, &d.TotalAmount, &d.Deleted); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = q.Query(ctx, `SELECT id, return_number, to_char(trans_date, 'YYYY-MM-DD'), deleted_in_source,
		  delivery_order_id IS NULL, review_status
		FROM sales_returns WHERE COALESCE(delivery_order_id, linked_delivery_order_id) = $1 ORDER BY trans_date, id`, doID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		d := relatedDoc{Type: "SALES_RETURN"}
		var id int64
		var st string
		if err := rows.Scan(&id, &d.Number, &d.TransDate, &d.Deleted, &d.LinkedByAdmin, &st); err != nil {
			rows.Close()
			return nil, err
		}
		pub := s.retIDs.UUID(id)
		d.ID, d.ReviewStatus = &pub, &st
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Service) accrual(ctx context.Context, q db.Q, doID int64, ledger []ledgerView) (*accrualView, error) {
	a := &accrualView{}
	var membership *int64
	err := q.QueryRow(ctx, `SELECT a.public_id, a.state, a.hold_reason, p.code, p.name, p.activation_basis, a.target_points,
		  a.posted_pending, a.posted_available, a.posted_debt, a.posted_absorbed, to_char(a.claim_deadline, 'YYYY-MM-DD'),
		  a.activated_at, a.membership_id
		FROM point_accruals a JOIN loyalty_programs p ON p.id = a.program_id
		WHERE a.delivery_order_id = $1 ORDER BY a.id DESC LIMIT 1`, doID).Scan(&a.ID, &a.State, &a.HoldReason, &a.Program.Code,
		&a.Program.Name, &a.ActivationBasis, &a.TargetPoints, &a.PostedPending, &a.PostedAvailable, &a.PostedDebt,
		new(int64), &a.ClaimDeadline, &a.ActivatedAt, &membership)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	posted, err := points.AccrualOf(ctx, q, doID)
	if err != nil {
		return nil, err
	}
	a.EnginePosted = posted.Effective()
	for _, l := range ledger {
		if l.SourceType == "MANUAL_ADJUSTMENT" {
			a.ManualPoints += l.Points
		}
	}
	// Selisih target − ledger mesin. Tanpa pemilik (belum diklaim / dibatalkan tanpa member) tidak ada posting.
	if membership != nil {
		a.DeltaPoints = a.TargetPoints - a.EnginePosted
		if a.State == "REVERSED" {
			a.DeltaPoints = -a.EnginePosted
		}
	}
	return a, nil
}

// pendingTypes: jenis pengajuan PENDING untuk DO ini.
func (s *Service) pendingTypes(ctx context.Context, q db.Q, doID int64) (map[string]bool, error) {
	rows, err := q.Query(ctx, `SELECT action_type FROM approval_requests
		WHERE status = 'PENDING' AND entity_type = $1 AND entity_id = $2`, entityDO, doID)
	if err != nil {
		return nil, err
	}
	types, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, t := range types {
		out[t] = true
	}
	return out, nil
}

func (s *Service) pendingViews(ctx context.Context, q db.Q, p *admin.Principal, doID int64) ([]any, error) {
	m, err := s.adm.PendingApprovals(ctx, q, p, entityDO, []int64{doID})
	if err != nil {
		return nil, err
	}
	out := []any{}
	if v, ok := m[doID]; ok {
		out = append(out, v)
	}
	return out, nil
}

// adjustBlock: alasan adjustment tidak bisa diajukan, dan bucket yang dipakai bila bisa (keputusan desain 11
// dokumen 14: bucket mengikuti status poin DO). MVP: adjustment hanya untuk poin yang sudah siap ditukar, karena
// mesin memindahkan bucket Tertunda saat aktivasi dan adjustment manual di bucket itu akan ikut terhapus
// (lihat dokumen implementasi I-3b1).
func (s *Service) adjustBlock(ctx context.Context, q db.Q, ref *doRef, pend map[string]bool) (blocked, bucket string, err error) {
	switch {
	case ref.Processing == "NEEDS_REVIEW":
		return "DO_NEEDS_REVIEW", "", nil
	case ref.Processing == "IGNORED":
		return "DO_IGNORED", "", nil
	case pend["DO_POINT_ADJUSTMENT"]:
		return "APPROVAL_ALREADY_PENDING", "", nil
	}
	posted, err := points.AccrualOf(ctx, q, ref.ID)
	if err != nil {
		return "", "", err
	}
	if posted == nil || posted.MembershipID == nil {
		return "NO_MEMBER", "", nil
	}
	if posted.State != "AVAILABLE" && posted.State != "ADJUSTED" {
		return "POINTS_NOT_AVAILABLE", "", nil
	}
	return "", "AVAILABLE", nil
}

// ---- data mentah per revisi (A-04.5) ----

func (s *Service) handlePayload(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	ref, err := s.doParam(ctx, s.pool, r, false)
	if err != nil {
		return err
	}
	no, err := strconv.Atoi(chi.URLParam(r, "revision_no"))
	if err != nil || no < 1 {
		return httpx.ErrNotFound()
	}
	var out struct {
		RevisionNo  int             `json:"revision_no"`
		Source      string          `json:"source"`
		PayloadHash string          `json:"payload_hash"`
		FetchedAt   time.Time       `json:"fetched_at"`
		Payload     json.RawMessage `json:"payload"`
	}
	var hash []byte
	err = s.pool.QueryRow(ctx, `SELECT rv.revision_no, rd.source, rd.payload_hash, rd.fetched_at, rd.payload
		FROM delivery_order_revisions rv JOIN accurate_raw_documents rd ON rd.id = rv.raw_document_id
		WHERE rv.delivery_order_id = $1 AND rv.revision_no = $2`, ref.ID, no).
		Scan(&out.RevisionNo, &out.Source, &hash, &out.FetchedAt, &out.Payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.ErrNotFound()
	}
	if err != nil {
		return err
	}
	out.PayloadHash = hex.EncodeToString(hash)
	p := admin.PrincipalFrom(ctx)
	if err := admin.Audit(ctx, s.pool, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID,
		Action: "delivery_order.payload_view", EntityType: entityDO, EntityID: ref.PublicID.String(), DBID: &ref.DBID,
		After: map[string]any{"revision_no": no}}); err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}
