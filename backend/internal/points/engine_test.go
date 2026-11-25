package points

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// Uji Evaluate dari ujung ke ujung: validasi V1–V10, pemilik, state, dan basis aktivasi (dokumen 20 §3).

type accState struct {
	state         string
	target        int64
	member        *int64
	eligible      string
	deadline      *time.Time
	eligibleSince *time.Time
	p, a, d       int64
}

func (e *env) accrual(label string) *accState {
	e.t.Helper()
	s := &accState{}
	err := e.pool.QueryRow(e.ctx, `SELECT state, target_points, membership_id, eligible_amount::text, claim_deadline,
		  activation_eligible_since, posted_pending, posted_available, posted_debt
		FROM point_accruals WHERE delivery_order_id = $1`, e.dos[label]).Scan(&s.state, &s.target, &s.member, &s.eligible,
		&s.deadline, &s.eligibleSince, &s.p, &s.a, &s.d)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return nil
		}
		e.t.Fatal(err)
	}
	return s
}

func (e *env) doStatus(label string) (status string, reason *string, evaluated bool) {
	e.t.Helper()
	var at *time.Time
	e.must(e.pool.QueryRow(e.ctx, `SELECT processing_status, review_reason, last_evaluated_at FROM delivery_orders WHERE id = $1`,
		e.dos[label]).Scan(&status, &reason, &at))
	return status, reason, at != nil
}

func rowsOf(e *env, r *Result) [][]any {
	out := [][]any{}
	for _, x := range r.Rows {
		out = append(out, []any{e.names[x.Member], x.Entry, x.Bucket, x.Points})
	}
	return out
}

func sameRows(t *testing.T, what string, got [][]any, want ...[]any) {
	t.Helper()
	if want == nil {
		want = [][]any{}
	}
	if len(got) != len(want) {
		t.Fatalf("%s: harap %v, dapat %v", what, want, got)
	}
	for i := range got {
		if !slices.Equal(got[i], want[i]) {
			t.Fatalf("%s: harap %v, dapat %v", what, want, got)
		}
	}
}

func (e *env) noInvariantBreak() {
	e.t.Helper()
	for _, p := range e.invariants() {
		e.t.Errorf("invarian: %s", p)
	}
}

var contoh2 = []doLine{
	{item: "MZ100", eligible: true, qty: "500", price: "10000", disc: ptr("5")},
	{item: "PRODUK_X", qty: "100", price: "20000"},
}

// Contoh 2 dan 3 lewat Evaluate: DO campuran, faktur terbit → siap ditukar; retur → ADJUSTED dan nomor retur
// tercatat di ledger.
func TestEvaluateInvoiceIssuedAndReturn(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	e.link("M2", 501, e.clock)
	e.deliveryOrder(doSpec{label: "DO-231", customer: 501, status: "SENT", header: ptr("300000"), lines: contoh2})
	r := e.eval("DO-231")
	if r.State != "PENDING" || r.Target != 453888 {
		t.Fatalf("harap PENDING 453888, dapat %s %d", r.State, r.Target)
	}
	sameRows(t, "earning", rowsOf(e, r), []any{"M2", "EARNING", "PENDING", int64(453888)})
	if a := e.accrual("DO-231"); a.eligible != "4538888.89" || a.eligibleSince != nil {
		t.Fatalf("accrual %+v", a)
	}
	// Faktur terbit: status INVOICED dan faktur terkait ada.
	e.revise("DO-231", "status = 'INVOICED'", nil, nil)
	e.invoice("DO-231", nil)
	r = e.eval("DO-231")
	if r.State != "AVAILABLE" {
		t.Fatalf("harap AVAILABLE, dapat %s", r.State)
	}
	sameRows(t, "aktivasi", rowsOf(e, r), []any{"M2", "ACTIVATION", "PENDING", int64(-453888)},
		[]any{"M2", "ACTIVATION", "AVAILABLE", int64(453888)})
	// Retur 50 unit (Contoh 3).
	e.salesReturn("DO-231", "RT-0012", "MZ100", "50")
	r = e.eval("DO-231")
	if r.State != "ADJUSTED" || r.Target != 408500 {
		t.Fatalf("harap ADJUSTED 408500, dapat %s %d", r.State, r.Target)
	}
	sameRows(t, "retur", rowsOf(e, r), []any{"M2", "ADJUSTMENT", "AVAILABLE", int64(-45388)})
	var related string
	e.must(e.pool.QueryRow(e.ctx, `SELECT related_document_no FROM point_ledger WHERE id = $1`, r.Rows[0].ID).Scan(&related))
	if related != "RT-0012" {
		t.Fatalf("related_document_no %q", related)
	}
	if b := e.balances("M2"); b != [3]int64{0, 408500, 0} {
		t.Fatalf("saldo %v", b)
	}
	// SC-15: evaluasi ulang tanpa perubahan tidak menulis ledger dan tidak memakai nomor evaluasi.
	var before int
	e.must(e.pool.QueryRow(e.ctx, `SELECT evaluation_no FROM point_accruals WHERE delivery_order_id = $1`, e.dos["DO-231"]).Scan(&before))
	for range 3 {
		if r := e.eval("DO-231"); len(r.Rows) != 0 {
			t.Fatalf("evaluasi ulang menulis %v", rowsOf(e, r))
		}
	}
	var after int
	e.must(e.pool.QueryRow(e.ctx, `SELECT evaluation_no FROM point_accruals WHERE delivery_order_id = $1`, e.dos["DO-231"]).Scan(&after))
	if before != after {
		t.Fatalf("evaluation_no berubah %d → %d", before, after)
	}
	// Kolom hasil hitung baris diisi dari revisi terakhir.
	var gross, eligible string
	var isElig bool
	e.must(e.pool.QueryRow(e.ctx, `SELECT l.gross_amount::text, l.eligible_amount::text, l.is_eligible FROM delivery_order_lines l
		JOIN delivery_order_revisions r ON r.id = l.revision_id
		WHERE r.delivery_order_id = $1 AND r.revision_no = 2 AND l.line_no = 1`, e.dos["DO-231"]).Scan(&gross, &eligible, &isElig))
	if gross != "5000000.00" || eligible != "4538888.89" || !isElig {
		t.Fatalf("baris %s %s %v", gross, eligible, isElig)
	}
	e.noInvariantBreak()
}

// NEEDS_REVIEW membekukan accrual; target 0 mendahului NEEDS_REVIEW.
func TestEvaluateNeedsReviewFreezes(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	e.link("M1", 601, e.clock)
	e.deliveryOrder(doSpec{label: "DO-1", customer: 601, lines: []doLine{{item: "MZ100", eligible: true, qty: "10", price: "10000"}}})
	e.eval("DO-1")
	// Revisi 2: harga kosong (EC-U14) → Perlu ditinjau, poin tidak berubah.
	e.revise("DO-1", "", nil, []doLine{{item: "MZ100", eligible: true, qty: "20"}})
	r := e.eval("DO-1")
	if r.Outcome != OutcomeNeedsReview || len(r.Rows) != 0 {
		t.Fatalf("harap NEEDS_REVIEW tanpa ledger, dapat %s %v", r.Outcome, rowsOf(e, r))
	}
	if st, reason, ok := e.doStatus("DO-1"); st != "NEEDS_REVIEW" || reason == nil || *reason != IssueIncomplete || !ok {
		t.Fatalf("status DO %s %v %v", st, reason, ok)
	}
	if a := e.accrual("DO-1"); a.target != 10000 {
		t.Fatalf("accrual berubah: %+v", a)
	}
	// Mata uang bukan IDR juga ditinjau.
	e.revise("DO-1", "currency_code = 'USD'", nil, []doLine{{item: "MZ100", eligible: true, qty: "20", price: "10000"}})
	if r := e.eval("DO-1"); r.Outcome != OutcomeNeedsReview || r.Eval.Issues[0].Code != IssueCurrency {
		t.Fatalf("non-IDR: %s %v", r.Outcome, r.Eval.Issues)
	}
	// Diperbaiki di Accurate → status kembali OK dan selisih diposting.
	e.revise("DO-1", "currency_code = 'IDR'", nil, nil)
	r = e.eval("DO-1")
	sameRows(t, "setelah diperbaiki", rowsOf(e, r), []any{"M1", "ADJUSTMENT", "PENDING", int64(10000)})
	if st, reason, _ := e.doStatus("DO-1"); st != "OK" || reason != nil {
		t.Fatalf("status DO %s %v", st, reason)
	}
	// DO terhapus dengan data rusak: tetap dibatalkan (target 0 mendahului NEEDS_REVIEW).
	e.revise("DO-1", "deleted_in_source = true", nil, []doLine{{item: "MZ100", eligible: true, qty: "20"}})
	r = e.eval("DO-1")
	sameRows(t, "dihapus", rowsOf(e, r), []any{"M1", "REVERSAL", "PENDING", int64(-20000)})
	if r.State != "REVERSED" {
		t.Fatalf("state %s", r.State)
	}
	e.noInvariantBreak()
}

// V3, V5, V7 dan DO tanpa accrual (MP-2); SALES_INVOICE belum didukung (I3-3); dua program (I3-4).
func TestEvaluateZeroAndUnsupported(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	line := []doLine{{item: "MZ100", eligible: true, qty: "1", price: "10000"}}
	e.deliveryOrder(doSpec{label: "DRAFT", customer: 1, status: "DRAFT", lines: line})
	e.deliveryOrder(doSpec{label: "NONPROG", customer: 1, lines: []doLine{{item: "LAIN", qty: "1", price: "10000"}}})
	e.deliveryOrder(doSpec{label: "EXCL", customer: 77, lines: line})
	_, err := e.pool.Exec(e.ctx, `INSERT INTO excluded_customers (accurate_database_id, accurate_customer_id, reason,
		created_by_admin_id, effective_from) VALUES ($1, 77, 'uji', $2, $3)`, e.dbID, e.adminID, e.base)
	e.must(err)
	for label, code := range map[string]string{"DRAFT": "DO_STATUS", "NONPROG": "NO_PROGRAM_PRODUCT", "EXCL": "CUSTOMER_EXCLUDED"} {
		r := e.eval(label)
		if r.Outcome != OutcomeNoAccrual || e.accrual(label) != nil {
			t.Fatalf("%s: harap tanpa accrual, dapat %s", label, r.Outcome)
		}
		if !slices.ContainsFunc(r.Eval.Checks, func(c Check) bool { return c.Code == code && c.OK != nil && !*c.OK }) {
			t.Fatalf("%s: pemeriksaan %s tidak gagal: %+v", label, code, r.Eval.Checks)
		}
		if len(r.Eval.Checks) != 10 {
			t.Fatalf("%s: harap 10 pemeriksaan, dapat %d", label, len(r.Eval.Checks))
		}
	}
	_, err = e.pool.Exec(e.ctx, `UPDATE loyalty_programs SET value_source = 'SALES_INVOICE' WHERE id = $1`, e.progID)
	e.must(err)
	e.deliveryOrder(doSpec{label: "SI", customer: 1, lines: line})
	if r := e.eval("SI"); r.Outcome != OutcomeNeedsReview || r.Eval.Issues[0].Code != IssueValueSource {
		t.Fatalf("SALES_INVOICE: %s %v", r.Outcome, r.Eval.Issues)
	}
	_, err = e.pool.Exec(e.ctx, `UPDATE loyalty_programs SET value_source = 'DELIVERY_ORDER' WHERE id = $1`, e.progID)
	e.must(err)
	first := e.progID
	e.program("INVOICE_ISSUED", 0, nil, "10")
	e.deliveryOrder(doSpec{label: "DUA", customer: 1, lines: line})
	if r := e.eval("DUA"); r.Outcome != OutcomeNeedsReview || r.Eval.Issues[0].Code != IssueMultiplePrograms {
		t.Fatalf("dua program: %s %v", r.Outcome, r.Eval.Issues)
	}
	_, err = e.pool.Exec(e.ctx, `UPDATE loyalty_programs SET status = 'ENDED' WHERE id = $1`, e.progID)
	e.must(err)
	e.progID = first
}

// UNCLAIMED: tanpa mapping, tenggat = trans_date + claim_window_days, tanpa ledger; lewat tenggat → EXPIRED_UNCLAIMED.
func TestEvaluateUnclaimed(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	e.deliveryOrder(doSpec{label: "DO-C", customer: 999, lines: []doLine{{item: "MZ100", eligible: true, qty: "120", price: "10000"}}})
	r := e.eval("DO-C")
	if r.State != "UNCLAIMED" || len(r.Rows) != 0 {
		t.Fatalf("harap UNCLAIMED tanpa ledger, dapat %s %v", r.State, rowsOf(e, r))
	}
	a := e.accrual("DO-C")
	if a.member != nil || a.target != 120000 || !a.deadline.Equal(e.base.AddDate(0, 0, 90)) {
		t.Fatalf("accrual %+v", a)
	}
	// Mapping baru tidak membuat evaluasi mengklaim (klaim lewat mapping.reassign, I-4).
	e.link("M3", 999, e.clock)
	if r := e.eval("DO-C"); r.State != "UNCLAIMED" {
		t.Fatalf("evaluasi mengklaim: %s", r.State)
	}
	e.clock = e.base.AddDate(0, 0, 91).Add(12 * time.Hour)
	n, err := e.s.ExpireUnclaimed(e.ctx)
	e.must(err)
	if n < 1 || e.accrual("DO-C").state != "EXPIRED_UNCLAIMED" {
		t.Fatalf("tidak kedaluwarsa: %d %s", n, e.accrual("DO-C").state)
	}
}

// INVOICE_PAID dan masa tunggu: belum lunas → tertunda; lunas → siap ditukar setelah masa tunggu; kembali
// belum lunas → DEACTIVATION (EC-D7).
func TestEvaluateInvoicePaidWithHold(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_PAID", 7, nil, "10")
	e.link("M1", 701, e.clock)
	e.deliveryOrder(doSpec{label: "DO-9", customer: 701, status: "INVOICED", lines: []doLine{{item: "MZ100", eligible: true, qty: "10", price: "10000"}}})
	inv := e.invoice("DO-9", ptr(false))
	if r := e.eval("DO-9"); r.State != "PENDING" || e.accrual("DO-9").eligibleSince != nil {
		t.Fatalf("belum lunas: %s", r.State)
	}
	_, err := e.pool.Exec(e.ctx, `UPDATE sales_invoices SET is_paid = true WHERE id = $1`, inv)
	e.must(err)
	start := e.clock
	if r := e.eval("DO-9"); r.State != "PENDING" || e.accrual("DO-9").eligibleSince == nil {
		t.Fatalf("lunas, masa tunggu: %s", r.State)
	}
	due, err := e.s.DueForActivation(e.ctx, 1000)
	e.must(err)
	if slices.Contains(due, e.dos["DO-9"]) {
		t.Fatal("aktivasi sebelum masa tunggu selesai")
	}
	e.clock = start.AddDate(0, 0, 7)
	due, err = e.s.DueForActivation(e.ctx, 1000)
	e.must(err)
	if !slices.Contains(due, e.dos["DO-9"]) {
		t.Fatal("DO tidak masuk sapuan aktivasi")
	}
	r := e.eval("DO-9")
	sameRows(t, "aktivasi", rowsOf(e, r), []any{"M1", "ACTIVATION", "PENDING", int64(-10000)},
		[]any{"M1", "ACTIVATION", "AVAILABLE", int64(10000)})
	_, err = e.pool.Exec(e.ctx, `UPDATE sales_invoices SET is_paid = NULL WHERE id = $1`, inv) // P-12: kosong = belum lunas
	e.must(err)
	r = e.eval("DO-9")
	sameRows(t, "deaktivasi", rowsOf(e, r), []any{"M1", "DEACTIVATION", "AVAILABLE", int64(-10000)},
		[]any{"M1", "DEACTIVATION", "PENDING", int64(10000)})
	e.noInvariantBreak()
}

// Akun belum VERIFIED dan mapping SUSPENDED: poin terkumpul tetapi aktivasi menunggu (EC-A5, V10).
func TestEvaluateActivationWaitsForAccountAndMapping(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	mapID := e.link("M1", 801, e.clock)
	_, err := e.pool.Exec(e.ctx, `UPDATE member_users SET account_status = 'SUSPENDED' WHERE id =
		(SELECT member_user_id FROM memberships WHERE id = $1)`, e.member("M1"))
	e.must(err)
	e.deliveryOrder(doSpec{label: "DO-1", customer: 801, status: "INVOICED", lines: []doLine{{item: "MZ100", eligible: true, qty: "1", price: "10000"}}})
	e.invoice("DO-1", nil)
	if r := e.eval("DO-1"); r.State != "PENDING" {
		t.Fatalf("akun di-suspend: %s", r.State)
	}
	_, err = e.pool.Exec(e.ctx, `UPDATE member_users SET account_status = 'VERIFIED' WHERE id =
		(SELECT member_user_id FROM memberships WHERE id = $1)`, e.member("M1"))
	e.must(err)
	_, err = e.pool.Exec(e.ctx, `UPDATE membership_customer_mappings SET status = 'SUSPENDED' WHERE id = $1`, mapID)
	e.must(err)
	r := e.eval("DO-1")
	if r.State != "PENDING" || !slices.ContainsFunc(r.Eval.Checks, func(c Check) bool { return c.ID == "V10" && c.OK != nil && !*c.OK }) {
		t.Fatalf("mapping SUSPENDED: %s %+v", r.State, r.Eval.Checks)
	}
	_, err = e.pool.Exec(e.ctx, `UPDATE membership_customer_mappings SET status = 'LINKED' WHERE id = $1`, mapID)
	e.must(err)
	if r := e.eval("DO-1"); r.State != "AVAILABLE" {
		t.Fatalf("setelah LINKED: %s", r.State)
	}
}

// EC-C5 lewat Evaluate: customer DO diganti ke customer milik member lain.
func TestEvaluateCustomerChanged(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	e.link("MA", 901, e.clock)
	e.link("MB", 902, e.clock)
	e.deliveryOrder(doSpec{label: "DO-1", customer: 901, lines: []doLine{{item: "MZ100", eligible: true, qty: "30", price: "10000"}}})
	e.eval("DO-1")
	e.revise("DO-1", "accurate_customer_id = 902", nil, nil)
	r := e.eval("DO-1")
	sameRows(t, "ganti customer", rowsOf(e, r), []any{"MA", "REVERSAL", "PENDING", int64(-30000)},
		[]any{"MB", "EARNING", "PENDING", int64(30000)})
	// Diganti lagi ke customer tanpa mapping → UNCLAIMED.
	e.revise("DO-1", "accurate_customer_id = 903", nil, nil)
	r = e.eval("DO-1")
	sameRows(t, "tanpa mapping", rowsOf(e, r), []any{"MB", "REVERSAL", "PENDING", int64(-30000)})
	if a := e.accrual("DO-1"); a.state != "UNCLAIMED" || a.member != nil || a.deadline == nil {
		t.Fatalf("accrual %+v", a)
	}
	e.noInvariantBreak()
}

// V1 dan TD-25: database dijeda tidak dievaluasi; database nonaktif menahan poin tertunda (RDB-5).
func TestEvaluatePausedAndDeactivated(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	e.link("M1", 1001, e.clock)
	e.deliveryOrder(doSpec{label: "DO-1", customer: 1001, lines: []doLine{{item: "MZ100", eligible: true, qty: "1", price: "10000"}}})
	_, err := e.pool.Exec(e.ctx, `UPDATE accurate_databases SET point_processing_status = 'PAUSED',
		point_processing_pause_reason = 'NO_ELIGIBLE_PRODUCTS' WHERE id = $1`, e.dbID)
	e.must(err)
	if r := e.eval("DO-1"); r.Outcome != OutcomeSkipped {
		t.Fatalf("dijeda: %s", r.Outcome)
	}
	if _, _, ok := e.doStatus("DO-1"); ok {
		t.Fatal("last_evaluated_at terisi saat dijeda")
	}
	// Saat jeda dibuka, evaluate_batch UNEVALUATED mengambil DO ini.
	if ids, err := e.s.BatchPage(e.ctx, e.dbID, "UNEVALUATED", 0, 10); err != nil || !slices.Equal(ids, []int64{e.dos["DO-1"]}) {
		t.Fatalf("batch UNEVALUATED: %v %v", ids, err)
	}
	_, err = e.pool.Exec(e.ctx, `UPDATE accurate_databases SET point_processing_status = 'RUNNING', point_processing_pause_reason = NULL
		WHERE id = $1`, e.dbID)
	e.must(err)
	e.eval("DO-1")
	_, err = e.pool.Exec(e.ctx, `UPDATE accurate_databases SET integration_status = 'DEACTIVATED' WHERE id = $1`, e.dbID)
	e.must(err)
	r := e.eval("DO-1")
	if r.State != "ON_HOLD" || len(r.Rows) != 0 {
		t.Fatalf("nonaktif: %s %v", r.State, rowsOf(e, r))
	}
	if ids, err := e.s.BatchPage(e.ctx, e.dbID, "ON_HOLD", 0, 10); err != nil || !slices.Equal(ids, []int64{e.dos["DO-1"]}) {
		t.Fatalf("batch ON_HOLD: %v %v", ids, err)
	}
	if ids, _ := e.s.BatchPage(e.ctx, e.dbID, "UNEVALUATED", 0, 10); len(ids) != 0 {
		t.Fatalf("DO sudah dievaluasi masih di batch UNEVALUATED: %v", ids)
	}
	_, err = e.pool.Exec(e.ctx, `UPDATE accurate_databases SET integration_status = 'ACTIVE' WHERE id = $1`, e.dbID)
	e.must(err)
	if r := e.eval("DO-1"); r.State != "PENDING" || len(r.Rows) != 0 {
		t.Fatalf("aktif kembali: %s %v", r.State, rowsOf(e, r))
	}
}

// Kedaluwarsa (§4.5): lot dari program berbatas waktu, job menghanguskan sisa lot sekali saja.
func TestExpireLots(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, ptr(12), "10")
	e.link("M1", 1101, e.clock)
	e.deliveryOrder(doSpec{label: "DO-1", customer: 1101, status: "INVOICED", lines: []doLine{{item: "MZ100", eligible: true, qty: "10", price: "10000"}}})
	e.invoice("DO-1", nil)
	if r := e.eval("DO-1"); r.State != "AVAILABLE" {
		t.Fatalf("state %s", r.State)
	}
	var exp time.Time
	e.must(e.pool.QueryRow(e.ctx, `SELECT expires_at FROM point_lots WHERE membership_id = $1`, e.member("M1")).Scan(&exp))
	if !exp.Equal(e.clock.AddDate(0, 12, 0)) {
		t.Fatalf("expires_at %s", exp)
	}
	e.clock = exp.Add(time.Minute)
	for range 2 {
		_, err := e.s.ExpireDue(e.ctx, 1000)
		e.must(err)
	}
	if b := e.balances("M1"); b != [3]int64{0, 0, 0} {
		t.Fatalf("saldo %v", b)
	}
	var n int
	e.must(e.pool.QueryRow(e.ctx, `SELECT count(*) FROM point_ledger WHERE membership_id = $1 AND entry_type = 'EXPIRATION'`,
		e.member("M1")).Scan(&n))
	if n != 1 {
		t.Fatalf("EXPIRATION %d kali", n)
	}
	// Retur setelah kedaluwarsa: tanpa ledger, tanpa utang (EC-R8).
	e.salesReturn("DO-1", "RT-1", "MZ100", "5")
	if r := e.eval("DO-1"); r.State != "ADJUSTED" || len(r.Rows) != 0 {
		t.Fatalf("retur setelah hangus: %s %v", r.State, rowsOf(e, r))
	}
	// Retur dibatalkan: W dikembalikan tanpa ledger; poin yang sudah hangus tidak hidup lagi (§4.4).
	_, err := e.pool.Exec(e.ctx, `UPDATE sales_returns SET deleted_in_source = true WHERE delivery_order_id = $1`, e.dos["DO-1"])
	e.must(err)
	if r := e.eval("DO-1"); r.State != "ADJUSTED" || len(r.Rows) != 0 || r.Target != 10000 {
		t.Fatalf("retur dibatalkan: %s target %d %v", r.State, r.Target, rowsOf(e, r))
	}
	if b := e.balances("M1"); b != [3]int64{0, 0, 0} {
		t.Fatalf("saldo setelah retur dibatalkan %v", b)
	}
	e.noInvariantBreak()
}

// EC-P2, EC-P6: dua evaluasi paralel atas DO yang sama menghasilkan posting sekali saja.
func TestEvaluateConcurrent(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	e.link("M1", 1201, e.clock)
	e.deliveryOrder(doSpec{label: "DO-1", customer: 1201, status: "INVOICED", lines: []doLine{{item: "MZ100", eligible: true, qty: "10", price: "10000"}}})
	e.invoice("DO-1", nil)
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.s.Evaluate(e.ctx, e.dos["DO-1"]); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	var n int
	e.must(e.pool.QueryRow(e.ctx, `SELECT count(*) FROM point_ledger WHERE delivery_order_id = $1`, e.dos["DO-1"]).Scan(&n))
	if n != 1 {
		t.Fatalf("harap 1 entri (EARNING AVAILABLE), dapat %d", n)
	}
	if b := e.balances("M1"); b != [3]int64{0, 10000, 0} {
		t.Fatalf("saldo %v", b)
	}
	e.noInvariantBreak()
}
