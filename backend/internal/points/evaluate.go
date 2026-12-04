package points

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Evaluasi satu dokumen poin (dokumen 20 §3, §4.2; sejak V-1 dokumen poin = faktur, nama internal "DO" tetap).
// Satu evaluasi = satu transaksi. Hasilnya selalu sama walau dijalankan berkali-kali (target-state, TD-07).

const (
	OutcomePosted      = "POSTED"       // accrual ada dan sudah sesuai target
	OutcomeNoAccrual   = "NO_ACCRUAL"   // target 0 dan belum pernah ada accrual (MP-2)
	OutcomeNeedsReview = "NEEDS_REVIEW" // accrual dibekukan
	OutcomeSkipped     = "SKIPPED"      // pemrosesan poin database dijeda (TD-25)
)

// Kode alasan NEEDS_REVIEW selain hasil rumus (calc.go).
const (
	IssueCurrency         = "CURRENCY_NOT_IDR"
	IssueMultiplePrograms = "MULTIPLE_PROGRAMS"        // I3-4
	IssueValueSource      = "VALUE_SOURCE_UNSUPPORTED" // I3-3
	IssueRuleMissing      = "RULE_MISSING"
	IssueProgramChanged   = "PROGRAM_CHANGED"
	IssueEvaluationFailed = "EVALUATION_FAILED"
)

// Nilai status dan approval dari Accurate yang tidak menghasilkan poin (Phase 1 A §4.1 [VERIFIED], G-20).
var invalidDOStatus = []string{"DRAFT", "UNAPPROVED", "REJECTED"}

// Check: satu pemeriksaan V1–V10. OK nil = tidak bisa diperiksa karena pemeriksaan lain gagal.
type Check struct {
	ID     string `json:"id"`
	OK     *bool  `json:"ok"`
	Code   string `json:"code,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Evaluation disimpan di delivery_orders.last_evaluation (MP-2).
type Evaluation struct {
	Version        int       `json:"version"`
	EvaluatedAt    time.Time `json:"evaluated_at"`
	RevisionNo     int       `json:"revision_no"`
	TransDate      string    `json:"trans_date"`
	Outcome        string    `json:"outcome"`
	Checks         []Check   `json:"checks"`
	Issues         []Issue   `json:"issues,omitempty"`
	Program        string    `json:"program,omitempty"`
	ValueSource    string    `json:"value_source,omitempty"`
	RupiahPerPoint string    `json:"rupiah_per_point,omitempty"` // aturan tabungan (V1-5)
	EligibleBefore string    `json:"eligible_before_returns,omitempty"`
	Returned       string    `json:"returned,omitempty"`
	Eligible       string    `json:"eligible,omitempty"`
	Target         int64     `json:"target"`
	State          string    `json:"state,omitempty"`
	Returns        []string  `json:"returns,omitempty"`
}

// Result: ringkasan evaluasi untuk pemanggil dan uji.
type Result struct {
	Outcome string
	State   string
	Target  int64
	Rows    []Row
	Eval    *Evaluation
}

type doRow struct {
	id, dbID        int64
	number          string
	transDate       time.Time
	customerID      *int64
	status          *string
	approval        *string
	currency        *string
	inclusiveTax    *bool
	headerDiscount  *string
	isPaid          *bool // status bayar faktur [P-12]
	deleted         bool
	processing      string
	revisionNo      int
	lastEval        []byte
	integration     string
	pointProcessing string
}

type program struct {
	id              int64
	code            string
	valueSource     string
	basis           string
	claimWindowDays int
	expiryPolicy    string
	expiryMonths    *int
	holdDays        int
}

type accrualRow struct {
	id                int64
	programID         int64
	membershipID      *int64
	mappingID         *int64
	ruleVersionID     *int64
	target            int64
	state             string
	absorbed          int64
	evalNo            int
	eligibleSince     *time.Time
	manuallyValidated *time.Time
	activatedAt       *time.Time
	claimDeadline     *time.Time
	eligible          string // eligible_amount tersimpan (2 desimal)
}

const accrualCols = `id, program_id, membership_id, mapping_id, rule_version_id, target_points, state, posted_absorbed,
	evaluation_no, activation_eligible_since, manually_validated_at, activated_at, claim_deadline, eligible_amount::text`

func scanAccrual(r pgx.Row) (*accrualRow, error) {
	a := &accrualRow{}
	err := r.Scan(&a.id, &a.programID, &a.membershipID, &a.mappingID, &a.ruleVersionID, &a.target, &a.state, &a.absorbed,
		&a.evalNo, &a.eligibleSince, &a.manuallyValidated, &a.activatedAt, &a.claimDeadline, &a.eligible)
	return a, err
}

func ptr[T any](v T) *T { return &v }

func isAvailable(state string) bool { return state == "AVAILABLE" || state == "ADJUSTED" }

// Evaluate mengevaluasi satu DO dalam satu transaksi.
func (s *Service) Evaluate(ctx context.Context, doID int64) (*Result, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	res, err := s.evaluateTx(ctx, tx, doID, false)
	if err != nil {
		return nil, err
	}
	return res, tx.Commit(ctx)
}

// lockDO: kunci advisory per DO (§4.6 langkah 1). Kunci transaksi dilepas saat commit/rollback.
func lockDO(ctx context.Context, tx pgx.Tx, doID int64) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('points-do'), mod($1, 2147483647)::int)`, doID)
	return err
}

// evaluateTx: dryRun = hitung tanpa menulis apa pun (simulasi A-04.3, I-3b).
func (s *Service) evaluateTx(ctx context.Context, tx pgx.Tx, doID int64, dryRun bool) (*Result, error) {
	return s.evaluateWith(ctx, tx, doID, dryRun, 0)
}

// evaluateWith: release ≠ 0 = unmapping mapping itu (MP-6, B4.3 butir 8). Accrual mapping itu yang belum siap
// ditukar kehilangan pemilik dan menjadi UNCLAIMED; yang sudah siap ditukar tetap milik member lama.
func (s *Service) evaluateWith(ctx context.Context, tx pgx.Tx, doID int64, dryRun bool, release int64) (*Result, error) {
	now := s.now()
	if err := lockDO(ctx, tx, doID); err != nil {
		return nil, err
	}
	d := doRow{}
	err := tx.QueryRow(ctx, `SELECT d.id, d.accurate_database_id, d.do_number, d.trans_date, d.accurate_customer_id, d.status,
		  d.approval_status, d.currency_code, d.inclusive_tax, d.header_cash_discount::text, d.is_paid, d.deleted_in_source,
		  d.processing_status, d.current_revision_no, d.last_evaluation, db.integration_status, db.point_processing_status
		FROM delivery_orders d JOIN accurate_databases db ON db.id = d.accurate_database_id
		WHERE d.id = $1 FOR UPDATE OF d`, doID).Scan(&d.id, &d.dbID, &d.number, &d.transDate, &d.customerID, &d.status,
		&d.approval, &d.currency, &d.inclusiveTax, &d.headerDiscount, &d.isPaid, &d.deleted, &d.processing, &d.revisionNo,
		&d.lastEval, &d.integration, &d.pointProcessing)
	if err != nil {
		return nil, err
	}
	// TD-25: database dengan poin dijeda tidak dievaluasi; last_evaluated_at tetap kosong. IGNORED: keputusan
	// admin di layar Perlu ditinjau (I-3c), tidak diubah mesin.
	if d.pointProcessing == "PAUSED" || d.processing == "IGNORED" {
		return &Result{Outcome: OutcomeSkipped}, nil
	}
	var prev Evaluation
	if len(d.lastEval) > 0 {
		_ = json.Unmarshal(d.lastEval, &prev)
	}
	transDate := d.transDate.Format(time.DateOnly)
	ev := &Evaluation{Version: 1, EvaluatedAt: now, RevisionNo: d.revisionNo, TransDate: transDate}
	pass := func(id string) { ev.Checks = append(ev.Checks, Check{ID: id, OK: ptr(true)}) }
	fail := func(id, code, detail string) {
		ev.Checks = append(ev.Checks, Check{ID: id, OK: ptr(false), Code: code, Detail: detail})
	}
	skip := func(id string) { ev.Checks = append(ev.Checks, Check{ID: id}) }
	zero := false // pemeriksaan yang membuat target 0 (V2, V3, V4, V5, V7)

	// V1
	dbActive := d.integration == "ACTIVE"
	if dbActive {
		pass("V1")
	} else {
		fail("V1", "DATABASE_DEACTIVATED", d.integration)
	}
	// V2
	if d.deleted {
		fail("V2", "DELETED_IN_SOURCE", "")
		zero = true
	} else {
		pass("V2")
	}
	// V3
	if d.status != nil && slices.Contains(invalidDOStatus, *d.status) {
		fail("V3", "DO_STATUS", *d.status)
		zero = true
	} else if d.approval != nil && slices.Contains(invalidDOStatus, *d.approval) {
		fail("V3", "DO_APPROVAL", *d.approval)
		zero = true
	} else {
		pass("V3")
	}
	// V4
	progs, err := activePrograms(ctx, tx, d.transDate)
	if err != nil {
		return nil, err
	}
	var prog *program
	switch len(progs) {
	case 0:
		fail("V4", "NO_PROGRAM", "")
		zero = true
	case 1:
		prog = &progs[0]
		ev.Program, ev.ValueSource = prog.code, prog.valueSource
		pass("V4")
	default:
		fail("V4", IssueMultiplePrograms, "")
		ev.Issues = append(ev.Issues, Issue{Code: IssueMultiplePrograms, Detail: "lebih dari satu program aktif pada tanggal faktur"})
	}
	// V5 (MP-7: pengecualian berperiode)
	excluded := false
	if d.customerID != nil {
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM excluded_customers WHERE accurate_database_id = $1
			AND accurate_customer_id = $2 AND effective_from <= $3 AND (effective_to IS NULL OR effective_to > $3))`,
			d.dbID, *d.customerID, d.transDate).Scan(&excluded); err != nil {
			return nil, err
		}
	}
	if excluded {
		fail("V5", "CUSTOMER_EXCLUDED", "")
		zero = true
	} else {
		pass("V5")
	}
	// V6
	if d.currency != nil && *d.currency == "IDR" {
		pass("V6")
	} else {
		cur := ""
		if d.currency != nil {
			cur = *d.currency
		}
		fail("V6", IssueCurrency, cur)
		ev.Issues = append(ev.Issues, Issue{Code: IssueCurrency, Detail: "mata uang " + strings.TrimSpace(cur+" ") + "bukan IDR"})
	}
	// Accrual yang sudah ada (satu per DO dan program, L3).
	accRows, err := tx.Query(ctx, `SELECT `+accrualCols+` FROM point_accruals WHERE delivery_order_id = $1 ORDER BY id`, d.id)
	if err != nil {
		return nil, err
	}
	accs, err := pgx.CollectRows(accRows, func(r pgx.CollectableRow) (*accrualRow, error) { return scanAccrual(r) })
	if err != nil {
		return nil, err
	}
	var acc *accrualRow
	for _, a := range accs {
		if prog != nil && a.programID == prog.id {
			acc = a
		} else if prog != nil || len(progs) == 0 {
			// DO berpindah program (tanggal DO berubah). Satu program per DO di MVP (I3-4): ditinjau admin.
			ev.Issues = append(ev.Issues, Issue{Code: IssueProgramChanged, Detail: "accrual faktur ini milik program lain"})
		}
	}
	if acc == nil && len(accs) == 1 && prog == nil {
		acc = accs[0] // target 0 diposting ke accrual yang ada
		ev.Issues = slices.DeleteFunc(ev.Issues, func(i Issue) bool { return i.Code == IssueProgramChanged })
	}
	// V7, V8: baris revisi terakhir yang bukan penghapusan.
	var amount *Amount
	var lines []Line
	var revID int64
	var returns []ReturnLine
	if prog != nil {
		lines, revID, err = s.loadLines(ctx, tx, d, prog)
		if err != nil {
			return nil, err
		}
		anyEligible := slices.ContainsFunc(lines, func(l Line) bool { return l.Eligible })
		if anyEligible {
			pass("V7")
		} else {
			fail("V7", "NO_PROGRAM_PRODUCT", "")
			zero = true
		}
		if prog.valueSource != "SALES_INVOICE" { // V1-1: nilai dari baris faktur
			fail("V8", IssueValueSource, prog.valueSource)
			ev.Issues = append(ev.Issues, Issue{Code: IssueValueSource, Detail: "sumber nilai " + prog.valueSource + " belum didukung"})
		} else {
			if returns, err = loadReturns(ctx, tx, d.id); err != nil {
				return nil, err
			}
			hd, err := ParseDecimal(d.headerDiscount)
			if err != nil {
				return nil, err
			}
			a := Compute(Doc{HeaderDiscount: hd, InclusiveTax: d.inclusiveTax, Lines: lines}, returns)
			amount = &a
			if len(a.Issues) > 0 {
				fail("V8", a.Issues[0].Code, a.Issues[0].Detail)
				ev.Issues = append(ev.Issues, a.Issues...)
			} else {
				pass("V8")
			}
		}
	} else {
		skip("V7")
		skip("V8")
	}
	for _, r := range returns {
		if !slices.Contains(ev.Returns, r.ReturnNo) {
			ev.Returns = append(ev.Returns, r.ReturnNo)
		}
	}

	// Pemilik (§3.5).
	own, err := s.resolveOwner(ctx, tx, d, prog, acc, zero)
	if err != nil {
		return nil, err
	}
	if release != 0 && !zero && acc != nil && acc.mappingID != nil && *acc.mappingID == release && !isAvailable(acc.state) {
		own = &owner{}
	}
	// V1-6: tabungan member dihitung berurutan; pemilik lama dan baru dikunci.
	if !dryRun {
		var ids []int64
		if own.member != nil {
			ids = append(ids, *own.member)
		}
		if acc != nil && acc.membershipID != nil {
			ids = append(ids, *acc.membershipID)
		}
		if err := lockMember(ctx, tx, ids...); err != nil {
			return nil, err
		}
	}
	switch {
	case own.member != nil:
		pass("V9")
	case zero:
		skip("V9")
	default:
		fail("V9", "UNCLAIMED", "")
	}
	switch {
	case own.member == nil:
		skip("V10")
	case own.linked:
		pass("V10")
	default:
		fail("V10", "MAPPING_NOT_LINKED", own.mappingStatus)
	}

	// Target 0 mendahului NEEDS_REVIEW: data yang tidak lengkap tidak penting bila DO memang tidak berpoin
	// (mis. DO terhapus tetap membatalkan poin). Lihat I3a-1 dokumen 26.
	review := !zero && len(ev.Issues) > 0
	var target int64
	var rule *ruleVersion
	contrib := new(big.Rat)
	if !zero && !review {
		rule, err = s.pickRule(ctx, tx, prog, acc, own, d.transDate, prev.TransDate == transDate)
		if err != nil {
			return nil, err
		}
		if rule == nil {
			ev.Issues = append(ev.Issues, Issue{Code: IssueRuleMissing, Detail: "tidak ada versi aturan poin pada tanggal faktur"})
			review = true
		} else {
			contrib = Contribution(amount.Final, rule.rate)
			ev.RupiahPerPoint = rule.rate.FloatString(2)
		}
	}
	// Tanpa nilai (faktur dibatalkan, dikecualikan, atau nilai eligible 0) → REVERSED. Faktur bernilai di bawah
	// Rupiah per poin tetap dicatat: nilainya masuk tabungan walau poinnya 0 (V1-6).
	noValue := zero || contrib.Sign() == 0
	amountText := "0"
	if amount != nil && len(amount.Issues) == 0 {
		ev.EligibleBefore, ev.Returned, ev.Eligible = Dec2(amount.Before), Dec2(amount.Returned), Dec2(amount.Final)
		amountText = Dec2(amount.Final)
	}

	res := &Result{Eval: ev}
	if review {
		ev.Outcome = OutcomeNeedsReview
		res.Outcome = OutcomeNeedsReview
		if acc != nil {
			ev.State, res.State = acc.state, acc.state
		}
		if dryRun {
			return res, nil
		}
		return res, s.saveEvaluation(ctx, tx, d, ev, amount, revID, now)
	}

	// State (§3.6).
	st, err := s.decideState(ctx, tx, d, prog, acc, own, noValue, amountText, dbActive, prev.TransDate == transDate, now)
	if err != nil {
		return nil, err
	}
	ev.State, res.State = st.state, st.state
	if !noValue {
		if target, err = savingsTarget(ctx, tx, d, prog, own, st.state, contrib); err != nil {
			return nil, err
		}
	}
	ev.Target, res.Target = target, target
	if acc == nil && noValue {
		ev.Outcome, res.Outcome = OutcomeNoAccrual, OutcomeNoAccrual
		if dryRun {
			return res, nil
		}
		return res, s.saveEvaluation(ctx, tx, d, ev, amount, revID, now)
	}
	ev.Outcome, res.Outcome = OutcomePosted, OutcomePosted
	if dryRun {
		return res, nil
	}
	rows, err := s.post(ctx, tx, d, prog, acc, own, rule, st, target, amount, newReturns(prev.Returns, ev.Returns), now)
	if err != nil {
		return nil, err
	}
	res.Rows = rows
	if err := s.saveEvaluation(ctx, tx, d, ev, amount, revID, now); err != nil {
		return nil, err
	}
	// V1-6: faktur lain milik pemilik lama dan baru yang poinnya bergeser ikut disesuaikan.
	var progID int64
	if prog != nil {
		progID = prog.id
	} else if acc != nil {
		progID = acc.programID
	}
	if own.member != nil {
		if err := s.rebalance(ctx, tx, *own.member, progID); err != nil {
			return nil, err
		}
	}
	if acc != nil && acc.membershipID != nil && (own.member == nil || *own.member != *acc.membershipID) {
		if err := s.rebalance(ctx, tx, *acc.membershipID, progID); err != nil {
			return nil, err
		}
	}
	return res, nil
}

// savingsTarget: poin faktur ini (V1-6, V1-7). Faktur milik member → bagiannya dari tabungan member; faktur belum
// diklaim → perkiraan faktur itu sendiri; REVERSED → 0.
func savingsTarget(ctx context.Context, tx pgx.Tx, d doRow, prog *program, o *owner, state string, contrib *big.Rat) (int64, error) {
	switch state {
	case "REVERSED":
		return 0, nil
	case "UNCLAIMED", "EXPIRED_UNCLAIMED":
		return floorRat(contrib), nil
	}
	if o.member == nil || prog == nil {
		return floorRat(contrib), nil
	}
	docs, err := savingsDocs(ctx, tx, *o.member, prog.id, d.id)
	if err != nil {
		return 0, err
	}
	docs = append(docs, SavingsDoc{DOID: d.id, TransDate: d.transDate, Contrib: contrib})
	alloc, _ := Allocate(docs)
	return alloc[d.id], nil
}

func newReturns(before, now []string) *string {
	var add []string
	for _, n := range now {
		if !slices.Contains(before, n) {
			add = append(add, n)
		}
	}
	if len(add) == 0 {
		return nil
	}
	return ptr(strings.Join(add, ", "))
}

func activePrograms(ctx context.Context, tx pgx.Tx, transDate time.Time) ([]program, error) {
	// ENDED tetap dihitung untuk DO dalam periodenya: konfigurasi baru tidak membatalkan poin lama (MP-7).
	rows, err := tx.Query(ctx, `SELECT id, code, value_source, activation_basis, claim_window_days, expiry_policy, expiry_months,
		  redemption_hold_days FROM loyalty_programs
		WHERE status IN ('ACTIVE', 'ENDED') AND effective_from <= $1 AND (effective_to IS NULL OR effective_to >= $1)
		ORDER BY id`, transDate)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (program, error) {
		var p program
		return p, r.Scan(&p.id, &p.code, &p.valueSource, &p.basis, &p.claimWindowDays, &p.expiryPolicy, &p.expiryMonths,
			&p.holdDays)
	})
}

func (s *Service) loadLines(ctx context.Context, tx pgx.Tx, d doRow, prog *program) ([]Line, int64, error) {
	var revID int64
	err := tx.QueryRow(ctx, `SELECT id FROM delivery_order_revisions WHERE delivery_order_id = $1 AND change_type <> 'DELETED'
		ORDER BY revision_no DESC LIMIT 1`, d.id).Scan(&revID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	rows, err := tx.Query(ctx, `SELECT accurate_item_id FROM eligible_products WHERE program_id = $1 AND accurate_database_id = $2
		AND effective_from <= $3 AND (effective_to IS NULL OR effective_to > $3)`, prog.id, d.dbID, d.transDate)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, 0, err
	}
	rows, err = tx.Query(ctx, `SELECT line_no, accurate_item_id, quantity::text, unit_price::text, disc_percent::text,
		  cash_discount::text, tax_amount::text FROM delivery_order_lines WHERE revision_id = $1 ORDER BY line_no`, revID)
	if err != nil {
		return nil, 0, err
	}
	type raw struct {
		no                     int
		item                   int64
		qty                    string
		price, disc, cash, tax *string
	}
	rs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (raw, error) {
		var v raw
		return v, r.Scan(&v.no, &v.item, &v.qty, &v.price, &v.disc, &v.cash, &v.tax)
	})
	if err != nil {
		return nil, 0, err
	}
	lines := make([]Line, 0, len(rs))
	for _, r := range rs {
		l := Line{No: r.no, ItemID: r.item, Eligible: slices.Contains(items, r.item)}
		var err error
		if l.Qty, err = ParseDecimal(&r.qty); err != nil {
			return nil, 0, err
		}
		for _, p := range []struct {
			dst **big.Rat
			src *string
		}{{&l.UnitPrice, r.price}, {&l.DiscPercent, r.disc}, {&l.CashDiscount, r.cash}, {&l.Tax, r.tax}} {
			if *p.dst, err = ParseDecimal(p.src); err != nil {
				return nil, 0, err
			}
		}
		lines = append(lines, l)
	}
	return lines, revID, nil
}

// loadReturns: retur yang menunjuk DO ini. Referensi Accurate didahulukan; bila kosong, penautan admin (RV-3,
// dokumen 27 §4.2). Retur yang diabaikan admin tidak dihitung.
func loadReturns(ctx context.Context, tx pgx.Tx, doID int64) ([]ReturnLine, error) {
	rows, err := tx.Query(ctx, `SELECT r.return_number, l.accurate_item_id, l.quantity::text FROM sales_returns r
		JOIN sales_return_lines l ON l.sales_return_id = r.id
		WHERE COALESCE(r.delivery_order_id, r.linked_delivery_order_id) = $1 AND NOT r.deleted_in_source
		  AND r.review_status <> 'IGNORED'
		ORDER BY r.trans_date, r.id, l.line_no`, doID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (ReturnLine, error) {
		var v ReturnLine
		var q string
		if err := r.Scan(&v.ReturnNo, &v.ItemID, &q); err != nil {
			return v, err
		}
		var err error
		v.Qty, err = ParseDecimal(&q)
		return v, err
	})
}

// owner: hasil resolusi pemilik (§3.5).
type owner struct {
	member        *int64
	mappingID     *int64
	linked        bool   // mapping LINKED (V10)
	mappingStatus string // untuk detail V10
	category      *string
	verified      bool // akun member VERIFIED
	unclaimedFrom *time.Time
}

// resolveOwner. Klaim accrual UNCLAIMED (mapping baru, ambang approval) dan unmapping (MP-6) dikerjakan
// mapping.reassign di I-4; evaluasi tidak memberi pemilik pada accrual yang sudah UNCLAIMED.
func (s *Service) resolveOwner(ctx context.Context, tx pgx.Tx, d doRow, prog *program, acc *accrualRow, zero bool) (*owner, error) {
	o := &owner{}
	if acc != nil && (acc.state == "UNCLAIMED" || acc.state == "EXPIRED_UNCLAIMED") {
		return o, nil
	}
	if zero || prog == nil {
		// Target 0: dibalik ke pemilik yang ada, tanpa mencari pemilik baru.
		if acc != nil && acc.membershipID != nil {
			o.member, o.mappingID = acc.membershipID, acc.mappingID
		}
		return o, nil
	}
	var mapID, member *int64
	var status string
	var linkedAt *time.Time
	if d.customerID != nil {
		err := tx.QueryRow(ctx, `SELECT id, membership_id, status, linked_at FROM membership_customer_mappings
			WHERE accurate_database_id = $1 AND accurate_customer_id = $2 AND status IN ('LINKED', 'SUSPENDED')`,
			d.dbID, *d.customerID).Scan(&mapID, &member, &status, &linkedAt)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	// Jangkauan mapping: trans_date ≥ tanggal link − claim_window_days (TD-27).
	if member != nil && linkedAt != nil && !Claimable(d.transDate, dateOf(*linkedAt), prog.claimWindowDays) {
		member, mapID = nil, nil
	}
	switch {
	case member != nil:
		o.member, o.mappingID, o.mappingStatus, o.linked = member, mapID, status, status == "LINKED"
	case acc != nil && acc.membershipID != nil:
		// Tanpa mapping aktif. Customer DO diganti (EC-C5) → UNCLAIMED. Customer sama tetapi mapping berakhir
		// (unmapping) → tetap milik pemilik lama sampai mapping.reassign (I-4) memutuskan sesuai MP-6.
		changed := true
		if acc.mappingID != nil && d.customerID != nil {
			var cust int64
			if err := tx.QueryRow(ctx, `SELECT accurate_customer_id FROM membership_customer_mappings WHERE id = $1`,
				*acc.mappingID).Scan(&cust); err != nil {
				return nil, err
			}
			changed = cust != *d.customerID
		}
		if !changed {
			o.member, o.mappingID, o.mappingStatus = acc.membershipID, acc.mappingID, "ENDED"
		}
	}
	if o.member != nil {
		var cat, acct string
		if err := tx.QueryRow(ctx, `SELECT m.category, u.account_status FROM memberships m
			JOIN member_users u ON u.id = m.member_user_id WHERE m.id = $1`, *o.member).Scan(&cat, &acct); err != nil {
			return nil, err
		}
		o.category, o.verified = &cat, acct == "VERIFIED"
	}
	return o, nil
}

type ruleVersion struct {
	id   int64
	rate *big.Rat // Rupiah per 1 poin (V1-5)
}

// pickRule: §3.4. Snapshot dipakai lagi kecuali trans_date berubah atau accrual belum punya aturan. Aturan
// kategori member didahulukan, lalu aturan umum (kategori kosong). UNCLAIMED memakai aturan umum (MP-5).
func (s *Service) pickRule(ctx context.Context, tx pgx.Tx, prog *program, acc *accrualRow, o *owner, transDate time.Time,
	sameDate bool) (*ruleVersion, error) {
	r := &ruleVersion{}
	var pct string
	if acc != nil && acc.ruleVersionID != nil && sameDate {
		if err := tx.QueryRow(ctx, `SELECT id, rupiah_per_point::text FROM point_rule_versions WHERE id = $1`,
			*acc.ruleVersionID).Scan(&r.id, &pct); err != nil {
			return nil, err
		}
	} else {
		err := tx.QueryRow(ctx, `SELECT id, rupiah_per_point::text FROM point_rule_versions
			WHERE program_id = $1 AND (membership_category = $2 OR membership_category IS NULL)
			  AND effective_from <= $3 AND (effective_to IS NULL OR effective_to > $3)
			ORDER BY membership_category NULLS LAST LIMIT 1`, prog.id, o.category, transDate).Scan(&r.id, &pct)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
	}
	var ok bool
	if r.rate, ok = new(big.Rat).SetString(pct); !ok || r.rate.Sign() <= 0 {
		return nil, fmt.Errorf("Rupiah per poin aturan %d tidak valid", r.id)
	}
	return r, nil
}
