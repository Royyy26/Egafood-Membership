package points

import (
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// Uji operasi mesin untuk layar admin I-3b1: retur tertaut admin, simulasi, adjustment manual (RD-3, I3-7),
// dan DO yang diabaikan.

// unlinkedReturn membuat retur tanpa referensi DO (A-15.2), lalu (bila doLabel diisi) menautkannya seperti
// executor RETURN_LINK.
func (e *env) unlinkedReturn(number, item, qty, doLabel string) int64 {
	e.t.Helper()
	var id int64
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO sales_returns (accurate_database_id, accurate_return_id, return_number, trans_date,
		accurate_customer_id, review_status, review_since) VALUES ($1, $2, $3, $4, 501, 'PENDING_REVIEW', now()) RETURNING id`,
		e.dbID, rand.Int64N(1<<40), number, e.base.AddDate(0, 0, 1)).Scan(&id))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO sales_return_lines (sales_return_id, line_no, accurate_item_id, quantity)
		VALUES ($1, 1, $2, $3::numeric)`, id, e.items[item], qty)
	e.must(err)
	if doLabel != "" {
		_, err := e.pool.Exec(e.ctx, `UPDATE sales_returns SET linked_delivery_order_id = $2, review_status = 'REVIEWED',
			reviewed_at = now(), review_since = NULL WHERE id = $1`, id, e.dos[doLabel])
		e.must(err)
	}
	return id
}

// availableDO: DO-231 Contoh 2 yang sudah siap ditukar (453.888 poin, member M2).
func availableDO(t *testing.T) *env {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	e.link("M2", 501, e.clock)
	e.deliveryOrder(doSpec{label: "DO-231", customer: 501, status: "INVOICED", header: ptr("300000"), lines: contoh2})
	e.invoice("DO-231", nil)
	if r := e.eval("DO-231"); r.State != "AVAILABLE" || r.Target != 453888 {
		t.Fatalf("harap AVAILABLE 453888, dapat %s %d", r.State, r.Target)
	}
	return e
}

func (e *env) ledgerCount() int64 {
	var n int64
	e.must(e.pool.QueryRow(e.ctx, `SELECT count(*) FROM point_ledger WHERE membership_id = $1`, e.member("M2")).Scan(&n))
	return n
}

func TestLinkedReturnRecalculates(t *testing.T) {
	e := availableDO(t)
	// Retur yang belum ditautkan tidak memengaruhi DO.
	ret := e.unlinkedReturn("RT-0019", "MZ100", "50", "")
	if r := e.eval("DO-231"); len(r.Rows) != 0 {
		t.Fatalf("retur belum tertaut menulis ledger %v", rowsOf(e, r))
	}
	// Simulasi penautan: dihitung mesin, tidak menulis apa pun.
	before := e.ledgerCount()
	sim, err := e.s.SimulateReturnLink(e.ctx, ret, e.dos["DO-231"])
	e.must(err)
	if sim.Target != 408500 || sim.Delta != -45388 || sim.Bucket != AVAILABLE || sim.Posted.Effective() != 453888 {
		t.Fatalf("simulasi penautan %+v", sim)
	}
	var linked *int64
	e.must(e.pool.QueryRow(e.ctx, `SELECT linked_delivery_order_id FROM sales_returns WHERE id = $1`, ret).Scan(&linked))
	if linked != nil || e.ledgerCount() != before {
		t.Fatal("simulasi penautan menulis data")
	}
	// Setelah ditautkan, mesin membaca retur lewat linked_delivery_order_id.
	_, err = e.pool.Exec(e.ctx, `UPDATE sales_returns SET linked_delivery_order_id = $2, review_status = 'REVIEWED',
		reviewed_at = now(), review_since = NULL WHERE id = $1`, ret, e.dos["DO-231"])
	e.must(err)
	r := e.eval("DO-231")
	if r.State != "ADJUSTED" || r.Target != 408500 {
		t.Fatalf("harap ADJUSTED 408500, dapat %s %d", r.State, r.Target)
	}
	sameRows(t, "retur tertaut", rowsOf(e, r), []any{"M2", "ADJUSTMENT", "AVAILABLE", int64(-45388)})
	// Retur yang diabaikan atau dihapus di Accurate tidak dihitung lagi.
	_, err = e.pool.Exec(e.ctx, `UPDATE sales_returns SET review_status = 'IGNORED' WHERE id = $1`, ret)
	e.must(err)
	if r := e.eval("DO-231"); r.Target != 453888 {
		t.Fatalf("retur diabaikan masih dihitung: %d", r.Target)
	}
	e.noInvariantBreak()
}

func TestSimulateDoesNotPost(t *testing.T) {
	e := availableDO(t)
	e.salesReturn("DO-231", "RT-0012", "MZ100", "50")
	before := e.ledgerCount()
	sim, err := e.s.Simulate(e.ctx, e.dos["DO-231"])
	e.must(err)
	if sim.Outcome != OutcomePosted || sim.Target != 408500 || sim.Delta != -45388 || sim.Bucket != AVAILABLE {
		t.Fatalf("simulasi %+v", sim)
	}
	if e.ledgerCount() != before {
		t.Fatal("simulasi menulis ledger")
	}
	if st, _, _ := e.doStatus("DO-231"); st != "OK" {
		t.Fatalf("status %s", st)
	}
	// Ledger sudah sesuai → selisih 0.
	e.eval("DO-231")
	sim, err = e.s.Simulate(e.ctx, e.dos["DO-231"])
	e.must(err)
	if sim.Delta != 0 {
		t.Fatalf("selisih setelah posting %d", sim.Delta)
	}
}

// adjust memposting adjustment manual lewat approval tiruan (sumber MANUAL_ADJUSTMENT wajib approval_request_id).
func (e *env) adjust(label string, pts int64) error {
	e.t.Helper()
	var apID, prog int64
	tx, err := e.pool.Begin(e.ctx)
	e.must(err)
	defer func() { _ = tx.Rollback(e.ctx) }()
	e.must(tx.QueryRow(e.ctx, `INSERT INTO approval_requests (public_id, action_type, payload, summary, entity_type,
		entity_id, maker_admin_id, idempotency_key) VALUES ($1, 'DO_POINT_ADJUSTMENT', '{}', 'uji', 'delivery_order', $2, $3, $4)
		RETURNING id`, uuid.New(), e.dos[label], e.adminID, uuid.NewString()).Scan(&apID))
	e.must(tx.QueryRow(e.ctx, `SELECT program_id FROM point_accruals WHERE delivery_order_id = $1`, e.dos[label]).Scan(&prog))
	if err := e.s.PostManualAdjustment(e.ctx, tx, ManualAdjustment{ApprovalID: apID, MakerID: e.adminID,
		MembershipID: e.member("M2"), DOID: e.dos[label], DBID: e.dbID, ProgramID: prog, Points: pts,
		Reason: "SALAH_HITUNG: uji"}); err != nil {
		return err
	}
	_, err = tx.Exec(e.ctx, `UPDATE approval_requests SET status = 'CANCELLED', decided_at = now(), cancelled_by = 'MAKER'
		WHERE id = $1`, apID)
	e.must(err)
	e.must(tx.Commit(e.ctx))
	return nil
}

func TestManualAdjustmentSeparateFromEngine(t *testing.T) {
	e := availableDO(t)
	e.must(e.adjust("DO-231", 1000))
	if b := e.balances("M2"); b != [3]int64{0, 454888, 0} {
		t.Fatalf("saldo setelah +1000: %v", b)
	}
	// RD-3: counter accrual tidak berubah, jadi evaluasi berikutnya tidak membatalkan adjustment.
	if a := e.accrual("DO-231"); a.a != 453888 {
		t.Fatalf("posted_available berubah: %d", a.a)
	}
	if r := e.eval("DO-231"); len(r.Rows) != 0 {
		t.Fatalf("evaluasi membatalkan adjustment: %v", rowsOf(e, r))
	}
	// Retur setelahnya: mesin hanya memposting selisih target, adjustment tetap.
	e.salesReturn("DO-231", "RT-0012", "MZ100", "50")
	r := e.eval("DO-231")
	sameRows(t, "retur setelah adjustment", rowsOf(e, r), []any{"M2", "ADJUSTMENT", "AVAILABLE", int64(-45388)})
	if b := e.balances("M2"); b != [3]int64{0, 409500, 0} {
		t.Fatalf("saldo setelah retur: %v", b)
	}
	// I3-7: adjustment negatif melebihi saldo ditolak, tidak membuat utang.
	if err := e.adjust("DO-231", -409501); !errors.Is(err, ErrInsufficientBalance) {
		t.Fatalf("harap ErrInsufficientBalance, dapat %v", err)
	}
	e.must(e.adjust("DO-231", -409500))
	if b := e.balances("M2"); b != [3]int64{0, 0, 0} {
		t.Fatalf("saldo setelah -409500: %v", b)
	}
	var manual int64
	e.must(e.pool.QueryRow(e.ctx, `SELECT sum(points) FROM point_ledger WHERE delivery_order_id = $1
		AND source_type = 'MANUAL_ADJUSTMENT' AND point_accrual_id IS NULL`, e.dos["DO-231"]).Scan(&manual))
	if manual != 1000-409500 {
		t.Fatalf("jumlah adjustment manual %d", manual)
	}
	e.noInvariantBreak()
}

func TestIgnoredDOIsNotEvaluated(t *testing.T) {
	e := availableDO(t)
	_, err := e.pool.Exec(e.ctx, `UPDATE delivery_orders SET processing_status = 'IGNORED', ignored_at = now(),
		ignore_reason = 'uji abaikan', ignored_by_admin_id = $2 WHERE id = $1`, e.dos["DO-231"], e.adminID)
	e.must(err)
	e.salesReturn("DO-231", "RT-0012", "MZ100", "50")
	if r := e.eval("DO-231"); r.Outcome != OutcomeSkipped || len(r.Rows) != 0 {
		t.Fatalf("DO diabaikan dievaluasi: %s %v", r.Outcome, rowsOf(e, r))
	}
	if b := e.balances("M2"); b != [3]int64{0, 453888, 0} {
		t.Fatalf("poin DO diabaikan berubah: %v", b)
	}
}
