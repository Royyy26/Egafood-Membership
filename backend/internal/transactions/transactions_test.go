package transactions

import (
	"net/url"
	"strings"
	"testing"
)

var viewPerms = []string{"delivery_orders:view"}
var makerPerms = []string{"delivery_orders:view", "delivery_orders:sync", "points.adjustment:create"}
var checkerPerms = []string{"delivery_orders:view", "points.adjustment:approve", "approvals:view"}

// twoCompanies: DO bernomor sama di dua perusahaan. DO-A siap ditukar 10.000 poin (10 × 10.000 × 10%). Nomor DO
// unik per uji karena database uji dipakai bersama.
func twoCompanies(t *testing.T) (*env, string) {
	e := newEnv(t)
	e.database("A")
	e.database("B")
	e.program()
	e.member("Makmur", "A", 501)
	e.member("Jaya", "B", 601)
	number := "DO-" + uniq("")
	e.deliveryOrder("A", "DO-A", number, 501, "10", "10000")
	e.deliveryOrder("B", "DO-B", number, 601, "5", "10000")
	if r := e.eval("DO-A"); r.State != "AVAILABLE" || r.Target != 10000 {
		t.Fatalf("DO-A %s %d", r.State, r.Target)
	}
	e.eval("DO-B")
	return e, number
}

func TestListDetailAndScope(t *testing.T) {
	e, number := twoCompanies(t)
	_, all := e.seedAdmin(viewPerms)
	_, onlyA := e.seedAdmin(viewPerms, "A")
	_, none := e.seedAdmin([]string{"approvals:view"})

	e.expect(e.do("GET", "/admin/delivery-orders", "", nil), 401, "")
	e.expect(e.do("GET", "/admin/delivery-orders", none, nil), 403, "")
	// RV-1: kata kunci mencari di semua tanggal, walau filter tanggal diisi.
	q := "/admin/delivery-orders?q=" + url.QueryEscape(number[3:]) + "&from=2020-01-01&to=2020-01-31"
	r := e.do("GET", q, all, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 2 || r.meta()["search_all_dates"] != true {
		t.Fatalf("pencarian admin semua perusahaan: %s", r.Raw)
	}
	for _, it := range r.list() {
		m := it.(map[string]any)
		if m["number_shared"] != true {
			t.Fatalf("nomor sama tidak ditandai: %v", m)
		}
	}
	// Admin satu perusahaan tidak melihat DO perusahaan lain, dan nomornya tidak ditandai sama (A-13.4).
	r = e.do("GET", q, onlyA, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 1 || r.list()[0].(map[string]any)["number_shared"] != false {
		t.Fatalf("pencarian admin A: %s", r.Raw)
	}
	it := r.list()[0].(map[string]any)
	if it["point_status"] != "AVAILABLE" || it["target_points"] != float64(10000) || it["eligible_amount"] != "100000.00" ||
		it["accurate_status"] != "INVOICED" || it["member"] == nil {
		t.Fatalf("ringkasan DO: %v", it)
	}
	// Angka tab dan filter status poin; database di luar cakupan = 404.
	r = e.do("GET", "/admin/delivery-orders?database_id="+e.dbPub("A")+"&point_status=AVAILABLE", onlyA, nil)
	e.expect(r, 200, "")
	if counts := r.meta()["counts"].(map[string]any); counts["AVAILABLE"] != float64(1) || counts["NEEDS_REVIEW"] != float64(0) {
		t.Fatalf("counts: %v", counts)
	}
	e.expect(e.do("GET", "/admin/delivery-orders?database_id="+e.dbPub("B"), onlyA, nil), 404, "NOT_FOUND")
	e.expect(e.do("GET", "/admin/delivery-orders?point_status=SELESAI", all, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/delivery-orders?from=kemarin", all, nil), 422, "VALIDATION_FAILED")

	// Detail A-04.
	d := e.do("GET", "/admin/delivery-orders/"+e.doPub("DO-A"), onlyA, nil)
	e.expect(d, 200, "")
	v := d.data()
	if len(v["lines"].([]any)) != 1 || v["calculation"] == nil || len(v["checks"].([]any)) == 0 || v["accrual"] == nil ||
		len(v["ledger"].([]any)) == 0 || len(v["related_documents"].([]any)) != 1 || v["adjustment_allowed"] != true ||
		v["adjustment_bucket"] != "AVAILABLE" || v["member_available_points"] != float64(10000) {
		t.Fatalf("detail: %s", d.Raw)
	}
	calc := v["calculation"].(map[string]any)
	if calc["eligible_amount"] != "100000.00" || calc["target_points"] != float64(10000) || calc["rounding"] != "FLOOR_PER_DO" {
		t.Fatalf("perhitungan: %v", calc)
	}
	acc := v["accrual"].(map[string]any)
	if acc["engine_posted_points"] != float64(10000) || acc["delta_points"] != float64(0) || acc["manual_adjustment_points"] != float64(0) {
		t.Fatalf("accrual: %v", acc)
	}
	// RD-5: DO perusahaan lain dan ID yang tidak ada sama-sama 404.
	e.expect(e.do("GET", "/admin/delivery-orders/"+e.doPub("DO-B"), onlyA, nil), 404, "NOT_FOUND")
	e.expect(e.do("GET", "/admin/delivery-orders/00000000-0000-7000-8000-000000000000", onlyA, nil), 404, "NOT_FOUND")
	e.expect(e.do("GET", "/admin/delivery-orders/bukan-uuid", onlyA, nil), 404, "NOT_FOUND")
	e.expect(e.do("POST", "/admin/delivery-orders/"+e.doPub("DO-B")+"/simulate", onlyA, nil), 404, "NOT_FOUND")
}

func TestSimulateReprocessSync(t *testing.T) {
	e, _ := twoCompanies(t)
	_, viewer := e.seedAdmin(viewPerms)
	_, maker := e.seedAdmin(makerPerms, "A")
	path := "/admin/delivery-orders/" + e.doPub("DO-A")

	r := e.do("POST", path+"/simulate", viewer, nil)
	e.expect(r, 200, "")
	if r.data()["delta_points"] != float64(0) || r.data()["target_points"] != float64(10000) {
		t.Fatalf("simulasi: %s", r.Raw)
	}
	// RD-6: simulasi tercatat di audit, tanpa ledger.
	ledger := e.one(`SELECT count(*) FROM point_ledger WHERE delivery_order_id = $1`, e.dos["DO-A"])
	e.unlinkedReturnFor("DO-A", "RT-UJI-1", "2")
	r = e.do("POST", path+"/simulate", viewer, nil)
	e.expect(r, 200, "")
	if r.data()["delta_points"] != float64(-2000) || r.data()["target_points"] != float64(8000) {
		t.Fatalf("simulasi dengan retur: %s", r.Raw)
	}
	if n := e.one(`SELECT count(*) FROM point_ledger WHERE delivery_order_id = $1`, e.dos["DO-A"]); n != ledger {
		t.Fatal("simulasi menulis ledger")
	}
	if n := e.one(`SELECT count(*) FROM audit_logs WHERE action = 'delivery_order.simulate' AND entity_id = $1`,
		e.doPub("DO-A")); n != 2 {
		t.Fatalf("audit simulasi %d", n)
	}

	// Proses ulang: butuh delivery_orders:sync; mengantrekan evaluasi.
	e.expect(e.do("POST", path+"/reprocess", viewer, nil), 403, "")
	e.expect(e.do("POST", path+"/reprocess", maker, nil), 202, "")
	if n := e.one(`SELECT count(*) FROM river_job WHERE kind = 'points.evaluate_do'
		AND (args->>'delivery_order_id')::bigint = $1`, e.dos["DO-A"]); n != 1 {
		t.Fatalf("job evaluasi %d", n)
	}
	_, err := e.pool.Exec(e.ctx, `UPDATE accurate_databases SET point_processing_status = 'PAUSED',
		point_processing_pause_reason = 'NOT_ACTIVATED' WHERE id = $1`, e.dbs["A"])
	e.must(err)
	e.expect(e.do("POST", path+"/reprocess", maker, nil), 409, "STATE_CONFLICT", "POINTS_PAUSED")

	// Sinkron ulang DO (I3-6): ditolak saat sinkron database gagal (A-04.10), job tidak dibuat dua kali.
	e.sync.blocked = "SYNC_FAILING"
	e.expect(e.do("POST", path+"/sync", maker, nil), 409, "STATE_CONFLICT", "SYNC_FAILING")
	e.sync.blocked = ""
	r = e.do("POST", path+"/sync", maker, nil)
	e.expect(r, 202, "")
	if r.data()["already_queued"] != false {
		t.Fatalf("sinkron: %s", r.Raw)
	}
	if r = e.do("POST", path+"/sync", maker, nil); r.data()["already_queued"] != true {
		t.Fatalf("sinkron kedua: %s", r.Raw)
	}
	e.expect(e.do("POST", "/admin/delivery-orders/"+e.doPub("DO-B")+"/sync", maker, nil), 404, "NOT_FOUND")
}

// unlinkedReturnFor: retur yang menunjuk DO lewat referensi Accurate.
func (e *env) unlinkedReturnFor(label, number, qty string) {
	id := e.unlinkedReturn("A", number, 501, qty)
	_, err := e.pool.Exec(e.ctx, `UPDATE sales_returns SET delivery_order_id = $2, review_status = 'NOT_REQUIRED',
		review_since = NULL WHERE id = $1`, id, e.dos[label])
	e.must(err)
}

func TestAdjustmentMakerChecker(t *testing.T) {
	e, _ := twoCompanies(t)
	_, maker := e.seedAdmin(makerPerms, "A")
	_, checker := e.seedAdmin(checkerPerms)
	_, outsider := e.seedAdmin(makerPerms, "B")
	path := "/admin/delivery-orders/" + e.doPub("DO-A") + "/adjustments"
	code, withNote := e.reasonCode(false), e.reasonCode(true)
	body := func(pts int64, bucket, reason string) map[string]any {
		return map[string]any{"points": pts, "bucket": bucket, "reason_code": reason, "note": nil}
	}

	e.expect(e.do("POST", path, maker, body(500, "AVAILABLE", code)), 422, "VALIDATION_FAILED") // tanpa Idempotency-Key
	e.expect(e.do("POST", path, outsider, body(500, "AVAILABLE", code), idem()...), 404, "NOT_FOUND")
	for _, c := range []struct {
		b     map[string]any
		field string
	}{
		{body(0, "AVAILABLE", code), "points"},
		{body(500, "BONUS", code), "bucket"},
		{body(500, "PENDING", code), "bucket"},
		{body(500, "AVAILABLE", "TIDAK_ADA"), "reason_code"},
		{body(500, "AVAILABLE", withNote), "note"},
	} {
		r := e.do("POST", path, maker, c.b, idem()...)
		e.expect(r, 422, "VALIDATION_FAILED")
		if !strings.Contains(string(r.Raw), `"`+c.field+`"`) {
			t.Fatalf("harap kesalahan %s: %s", c.field, r.Raw)
		}
	}
	// I3-7: negatif melebihi saldo ditolak saat diajukan.
	r := e.do("POST", path, maker, body(-10001, "AVAILABLE", code), idem()...)
	e.expect(r, 422, "INSUFFICIENT_BALANCE")

	key := idem()
	r = e.do("POST", path, maker, body(-6000, "AVAILABLE", code), key...)
	e.expect(r, 202, "")
	apID := r.data()["id"].(string)
	if r.data()["action_type"] != "DO_POINT_ADJUSTMENT" || r.data()["status"] != "PENDING" {
		t.Fatalf("pengajuan: %s", r.Raw)
	}
	// Kunci yang sama → pengajuan yang sama; kunci lain → masih ada yang aktif.
	if again := e.do("POST", path, maker, body(-6000, "AVAILABLE", code), key...); again.data()["id"] != apID {
		t.Fatalf("idempotensi: %s", again.Raw)
	}
	e.expect(e.do("POST", path, maker, body(-6000, "AVAILABLE", code), idem()...), 409, "APPROVAL_ALREADY_PENDING")
	d := e.do("GET", "/admin/delivery-orders/"+e.doPub("DO-A"), maker, nil)
	if d.data()["adjustment_blocked_reason"] != "APPROVAL_ALREADY_PENDING" || len(d.data()["pending_approvals"].([]any)) != 1 {
		t.Fatalf("detail saat menunggu: %s", d.Raw)
	}
	// Retur menurunkan saldo sebelum disetujui: eksekusi memeriksa ulang saldo (I3-7).
	e.unlinkedReturnFor("DO-A", "RT-UJI-2", "5")
	e.eval("DO-A")
	if got := e.available("Makmur"); got != 5000 {
		t.Fatalf("saldo setelah retur %d", got)
	}
	// F-4: member dikabari poin berkurang (10.000 → 5.000), sekali saja.
	e.eval("DO-A")
	if n := e.one(`SELECT count(*) FROM outbox_events o JOIN point_accruals a ON a.id = o.aggregate_id
		WHERE o.event_type = 'points.reduced' AND a.delivery_order_id = $1
		AND o.payload->>'points_before' = '10000' AND o.payload->>'points' = '5000'`, e.dos["DO-A"]); n != 1 {
		t.Fatalf("event points.reduced: %d", n)
	}
	e.expect(e.do("POST", "/admin/approvals/"+apID+"/approve", maker, map[string]any{}), 403, "MAKER_CANNOT_APPROVE")
	e.expect(e.do("POST", "/admin/approvals/"+apID+"/approve", checker, map[string]any{}), 422, "INSUFFICIENT_BALANCE")
	if n := e.one(`SELECT count(*) FROM approval_requests WHERE public_id = $1 AND status = 'PENDING'`, apID); n != 1 {
		t.Fatal("pengajuan berubah walau eksekusi gagal")
	}
	e.expect(e.do("POST", "/admin/approvals/"+apID+"/reject", checker, map[string]any{"note": "saldo kurang"}), 200, "")

	// Adjustment positif disetujui: ledger MANUAL_ADJUSTMENT terpisah dari counter mesin (RD-3).
	r = e.do("POST", path, maker, map[string]any{"points": 1500, "bucket": "AVAILABLE", "reason_code": withNote,
		"note": "koreksi selisih harga"}, idem()...)
	e.expect(r, 202, "")
	e.expect(e.do("POST", "/admin/approvals/"+r.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	if got := e.available("Makmur"); got != 6500 {
		t.Fatalf("saldo setelah +1500: %d", got)
	}
	// F-4: member dikabari adjustment; ditolak tidak menghasilkan kabar.
	if n := e.one(`SELECT count(*) FROM outbox_events o JOIN delivery_orders d ON d.do_number = o.payload->>'do_number'
		WHERE o.event_type = 'points.adjusted' AND d.id = $1
		AND o.payload->>'points' = '1500' AND o.payload->>'transaction_id' IS NOT NULL`, e.dos["DO-A"]); n != 1 {
		t.Fatalf("event points.adjusted: %d", n)
	}
	d = e.do("GET", "/admin/delivery-orders/"+e.doPub("DO-A"), maker, nil)
	acc := d.data()["accrual"].(map[string]any)
	if acc["manual_adjustment_points"] != float64(1500) || acc["engine_posted_points"] != float64(5000) || acc["delta_points"] != float64(0) {
		t.Fatalf("accrual setelah adjustment: %v", acc)
	}
	if n := e.one(`SELECT count(*) FROM point_ledger WHERE delivery_order_id = $1 AND source_type = 'MANUAL_ADJUSTMENT'
		AND approval_request_id IS NOT NULL AND created_by_type = 'ADMIN'`, e.dos["DO-A"]); n != 1 {
		t.Fatalf("ledger adjustment %d", n)
	}
	if r := e.eval("DO-A"); len(r.Rows) != 0 {
		t.Fatal("evaluasi membatalkan adjustment manual")
	}

	// RD-4: DO Perlu ditinjau → adjustment ditolak.
	_, err := e.pool.Exec(e.ctx, `UPDATE delivery_orders SET processing_status = 'NEEDS_REVIEW', review_reason = 'INCOMPLETE_DATA',
		review_since = now() WHERE id = $1`, e.dos["DO-A"])
	e.must(err)
	e.expect(e.do("POST", path, maker, body(100, "AVAILABLE", code), idem()...), 409, "DO_NEEDS_REVIEW")
	// DO belum diklaim (customer tanpa member) → tidak ada pemilik poin.
	e.deliveryOrder("A", "DO-TANPA", "DO-"+uniq(""), 999, "10", "10000")
	if r := e.eval("DO-TANPA"); r.State != "UNCLAIMED" {
		t.Fatalf("DO tanpa member %s", r.State)
	}
	e.expect(e.do("POST", "/admin/delivery-orders/"+e.doPub("DO-TANPA")+"/adjustments", maker,
		body(100, "AVAILABLE", code), idem()...), 409, "STATE_CONFLICT", "NO_MEMBER")
	// Poin belum siap ditukar (DO belum difakturkan) → MVP hanya bucket AVAILABLE (keputusan 1 dokumen 30).
	e.deliveryOrder("A", "DO-TUNDA", "DO-"+uniq(""), 501, "10", "10000")
	_, err = e.pool.Exec(e.ctx, `DELETE FROM sales_invoice_lines WHERE delivery_order_id = $1`, e.dos["DO-TUNDA"])
	e.must(err)
	_, err = e.pool.Exec(e.ctx, `UPDATE delivery_orders SET status = 'SENT' WHERE id = $1`, e.dos["DO-TUNDA"])
	e.must(err)
	if r := e.eval("DO-TUNDA"); r.State != "PENDING" {
		t.Fatalf("DO belum difakturkan %s", r.State)
	}
	e.expect(e.do("POST", "/admin/delivery-orders/"+e.doPub("DO-TUNDA")+"/adjustments", maker,
		body(100, "AVAILABLE", code), idem()...), 409, "STATE_CONFLICT", "POINTS_NOT_AVAILABLE")
	if d := e.do("GET", "/admin/delivery-orders/"+e.doPub("DO-TUNDA"), maker, nil); d.data()["adjustment_blocked_reason"] != "POINTS_NOT_AVAILABLE" {
		t.Fatalf("detail DO tertunda: %s", d.Raw)
	}
}

func TestIgnoreAndRestoreDO(t *testing.T) {
	e := newEnv(t)
	e.database("A")
	e.program()
	e.member("Makmur", "A", 501)
	e.deliveryOrder("A", "DO-KOSONG", "DO-UJI-0244", 501, "6", "")
	if r := e.eval("DO-KOSONG"); r.Outcome != "NEEDS_REVIEW" {
		t.Fatalf("DO tanpa harga %s", r.Outcome)
	}
	_, maker := e.seedAdmin(makerPerms)
	_, checker := e.seedAdmin(checkerPerms)
	path := "/admin/delivery-orders/" + e.doPub("DO-KOSONG")

	e.expect(e.do("POST", path+"/ignore", maker, map[string]any{"reason": "uji"}), 422, "VALIDATION_FAILED")
	// Tanpa poin tercatat: langsung, dengan audit (RV-2).
	r := e.do("POST", path+"/ignore", maker, map[string]any{"reason": "DO uji internal gudang"})
	e.expect(r, 200, "")
	if r.data()["point_status"] != "IGNORED" || r.data()["ignored"] == nil {
		t.Fatalf("abaikan: %s", r.Raw)
	}
	e.expect(e.do("POST", path+"/ignore", maker, map[string]any{"reason": "DO uji internal gudang"}), 409, "DO_NOT_IN_REVIEW")
	e.expect(e.do("POST", path+"/simulate", maker, nil), 409, "STATE_CONFLICT", "DO_IGNORED")
	items := e.do("GET", "/admin/review-items?status=IGNORED", maker, nil)
	e.expect(items, 200, "")
	if !containsNumber(items, "DO-UJI-0244") {
		t.Fatalf("DO diabaikan tidak ada di filter Diabaikan: %s", items.Raw)
	}
	if n := e.one(`SELECT count(*) FROM audit_logs WHERE action = 'delivery_order.ignore' AND entity_id = $1`,
		e.doPub("DO-KOSONG")); n != 1 {
		t.Fatalf("audit abaikan %d", n)
	}
	// Kembalikan: mesin mengevaluasi lagi.
	r = e.do("POST", path+"/restore", maker, nil)
	e.expect(r, 200, "")
	if r.data()["processing_status"] != "OK" || r.data()["point_status"] != "NOT_EVALUATED" {
		t.Fatalf("kembalikan: %s", r.Raw)
	}
	e.expect(e.do("POST", path+"/restore", maker, nil), 409, "STATE_CONFLICT", "DO_NOT_IGNORED")
	if r := e.eval("DO-KOSONG"); r.Outcome != "NEEDS_REVIEW" {
		t.Fatalf("evaluasi setelah dikembalikan %s", r.Outcome)
	}

	// DO yang sudah punya poin: perubahan membuatnya Perlu ditinjau, abaikan lewat maker-checker.
	e.deliveryOrder("A", "DO-POIN", "DO-UJI-0188", 501, "10", "10000")
	e.eval("DO-POIN")
	// DO normal tidak bisa diabaikan, dengan atau tanpa ledger.
	e.expect(e.do("POST", "/admin/delivery-orders/"+e.doPub("DO-POIN")+"/ignore", maker,
		map[string]any{"reason": "harga tidak akan dilengkapi"}, idem()...), 409, "DO_NOT_IN_REVIEW")
	_, err := e.pool.Exec(e.ctx, `UPDATE delivery_order_lines SET unit_price = NULL WHERE revision_id =
		(SELECT id FROM delivery_order_revisions WHERE delivery_order_id = $1)`, e.dos["DO-POIN"])
	e.must(err)
	if r := e.eval("DO-POIN"); r.Outcome != "NEEDS_REVIEW" {
		t.Fatalf("DO berpoin %s", r.Outcome)
	}
	p2 := "/admin/delivery-orders/" + e.doPub("DO-POIN")
	e.expect(e.do("POST", p2+"/ignore", maker, map[string]any{"reason": "harga tidak akan dilengkapi"}), 422, "VALIDATION_FAILED")
	r = e.do("POST", p2+"/ignore", maker, map[string]any{"reason": "harga tidak akan dilengkapi"}, idem()...)
	e.expect(r, 202, "")
	if r.data()["action_type"] != "DO_REVIEW_IGNORE" {
		t.Fatalf("pengajuan abaikan: %s", r.Raw)
	}
	e.expect(e.do("POST", "/admin/approvals/"+r.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	d := e.do("GET", p2, maker, nil)
	if d.data()["processing_status"] != "IGNORED" || e.available("Makmur") != 10000 {
		t.Fatalf("setelah disetujui: %s saldo %d", d.Raw, e.available("Makmur"))
	}
}

func containsNumber(r resp, number string) bool {
	for _, it := range r.list() {
		if it.(map[string]any)["document_number"] == number {
			return true
		}
	}
	return false
}

func TestReviewQueueAndReturnLink(t *testing.T) {
	e := newEnv(t)
	e.database("A")
	e.database("B")
	e.program()
	e.member("Makmur", "A", 501)
	e.deliveryOrder("A", "DO-A", "DO-UJI-0125", 501, "30", "10000")
	e.eval("DO-A")
	e.deliveryOrder("A", "DO-KOSONG", "DO-UJI-0244", 501, "6", "")
	e.eval("DO-KOSONG")
	e.deliveryOrder("B", "DO-B", "DO-UJI-0125", 501, "30", "10000") // perusahaan lain, customer ber-ID sama
	ret := e.unlinkedReturn("A", "RT-UJI-0019", 501, "20")
	other := e.unlinkedReturn("A", "RT-UJI-0021", 777, "1") // customer tanpa DO
	_, maker := e.seedAdmin(makerPerms, "A")
	_, checker := e.seedAdmin(checkerPerms)
	_, onlyB := e.seedAdmin(makerPerms, "B")

	r := e.do("GET", "/admin/review-items", maker, nil)
	e.expect(r, 200, "")
	counts := r.meta()["counts"].(map[string]any)
	if counts["ALL"] != float64(3) || counts["DO_DATA"] != float64(1) || counts["RETURN"] != float64(2) {
		t.Fatalf("antrean: %s", r.Raw)
	}
	first := r.list()[0].(map[string]any)
	if first["kind"] != "DELIVERY_ORDER" || first["reason_code"] != "INCOMPLETE_DATA" || first["reason_detail"] != "unit_price" {
		t.Fatalf("urutan/isi antrean: %v", first)
	}
	r = e.do("GET", "/admin/review-items?group=RETURN&kind=SALES_RETURN", maker, nil)
	if len(r.list()) != 2 || r.meta()["total"] != float64(2) {
		t.Fatalf("tab Retur: %s", r.Raw)
	}
	if r := e.do("GET", "/admin/review-items", onlyB, nil); r.meta()["total"] != float64(0) {
		t.Fatalf("admin B melihat antrean A: %s", r.Raw)
	}
	e.expect(e.do("GET", "/admin/review-items?status=TERBUKA", maker, nil), 422, "VALIDATION_FAILED")

	retPub := e.s.retIDs.UUID(ret).String()
	sr := "/admin/sales-returns/" + retPub
	e.expect(e.do("GET", sr, onlyB, nil), 404, "NOT_FOUND")
	d := e.do("GET", sr, maker, nil)
	e.expect(d, 200, "")
	if d.data()["review_status"] != "PENDING_REVIEW" || len(d.data()["lines"].([]any)) != 1 {
		t.Fatalf("detail retur: %s", d.Raw)
	}
	// Kandidat: DO customer yang sama, barang sama, sisa qty cukup; dampak dari simulasi mesin.
	c := e.do("GET", sr+"/link-candidates", maker, nil)
	e.expect(c, 200, "")
	// DO-KOSONG (6 pcs) tetap kandidat karena masih punya sisa qty, tetapi tidak menutup seluruh retur.
	if len(c.list()) != 2 {
		t.Fatalf("kandidat: %s", c.Raw)
	}
	var cand map[string]any
	for _, x := range c.list() {
		m := x.(map[string]any)
		if m["delivery_order"].(map[string]any)["id"] == e.doPub("DO-A") {
			cand = m
		} else if m["covers_all"] != false {
			t.Fatalf("DO-KOSONG menutup retur: %v", m)
		}
	}
	im := cand["impact"].(map[string]any)
	if cand["covers_all"] != true || im["point_delta"] != float64(-20000) || im["member_available_before"] != float64(30000) ||
		im["member_available_after"] != float64(10000) {
		t.Fatalf("dampak penautan: %v", cand)
	}
	if n := e.one(`SELECT count(*) FROM sales_returns WHERE id = $1 AND linked_delivery_order_id IS NULL`, ret); n != 1 {
		t.Fatal("kandidat mengubah retur")
	}
	if c := e.do("GET", "/admin/sales-returns/"+e.s.retIDs.UUID(other).String()+"/link-candidates", maker, nil); len(c.list()) != 0 {
		t.Fatalf("retur tanpa DO customer punya kandidat: %s", c.Raw)
	}

	// Ajukan penautan (RV-3): catatan wajib, DO harus kandidat.
	link := func(doPub, note string) resp {
		return e.do("POST", sr+"/link", maker, map[string]any{"delivery_order_id": doPub, "note": note}, idem()...)
	}
	e.expect(link(e.doPub("DO-A"), ""), 422, "VALIDATION_FAILED")
	if r := link(e.doPub("DO-B"), "DO asal menurut gudang"); r.Status != 422 || !strings.Contains(string(r.Raw), "NOT_A_CANDIDATE") {
		t.Fatalf("DO perusahaan lain: %s", r.Raw)
	}
	r = link(e.doPub("DO-A"), "DO asal menurut gudang")
	e.expect(r, 202, "")
	if r.data()["action_type"] != "RETURN_LINK" {
		t.Fatalf("pengajuan penautan: %s", r.Raw)
	}
	e.expect(link(e.doPub("DO-A"), "DO asal menurut gudang"), 409, "APPROVAL_ALREADY_PENDING")
	e.expect(e.do("POST", sr+"/ignore", maker, map[string]any{"reason": "retur salah input"}), 409, "APPROVAL_ALREADY_PENDING")
	e.expect(e.do("POST", "/admin/approvals/"+r.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	d = e.do("GET", sr, maker, nil)
	if d.data()["review_status"] != "REVIEWED" || d.data()["linked_delivery_order"] == nil || d.data()["reviewed_by"] == nil {
		t.Fatalf("setelah penautan: %s", d.Raw)
	}
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE id = $1 AND last_evaluated_at IS NULL`, e.dos["DO-A"]); n != 1 {
		t.Fatal("DO tidak diantrekan ulang")
	}
	if res := e.eval("DO-A"); res.Target != 10000 || e.available("Makmur") != 10000 {
		t.Fatalf("setelah penautan target %d saldo %d", res.Target, e.available("Makmur"))
	}
	if r := e.do("GET", "/admin/review-items?status=RESOLVED&kind=SALES_RETURN", maker, nil); !containsNumber(r, "RT-UJI-0019") {
		t.Fatalf("retur tertaut tidak ada di Selesai: %s", r.Raw)
	}
	e.expect(link(e.doPub("DO-A"), "DO asal menurut gudang"), 409, "STATE_CONFLICT", "RETURN_NOT_IN_REVIEW")

	// Abaikan retur tanpa kandidat (A-15.3).
	op := "/admin/sales-returns/" + e.s.retIDs.UUID(other).String()
	e.expect(e.do("POST", op+"/ignore", maker, map[string]any{"reason": "ok"}), 422, "VALIDATION_FAILED")
	r = e.do("POST", op+"/ignore", maker, map[string]any{"reason": "retur barang promosi"})
	e.expect(r, 200, "")
	if r.data()["review_status"] != "IGNORED" {
		t.Fatalf("abaikan retur: %s", r.Raw)
	}
	e.expect(e.do("POST", op+"/ignore", maker, map[string]any{"reason": "retur barang promosi"}), 409, "STATE_CONFLICT", "RETURN_NOT_IN_REVIEW")
	if r := e.do("GET", "/admin/review-items", maker, nil); r.meta()["counts"].(map[string]any)["ALL"] != float64(1) {
		t.Fatalf("antrean akhir: %s", r.Raw)
	}
}

// Aturan kandidat DO asal (A-15.2, keputusan desain 12–13 dokumen 27).
func TestLinkCandidateRules(t *testing.T) {
	e := newEnv(t)
	e.database("A")
	e.database("B")
	e.program()
	e.member("Makmur", "A", 501)
	e.deliveryOrder("A", "DO-OK", "DO-"+uniq(""), 501, "30", "10000")
	e.deliveryOrder("A", "DO-ABAI", "DO-"+uniq(""), 501, "30", "10000")
	e.deliveryOrder("A", "DO-HABIS", "DO-"+uniq(""), 501, "10", "10000")
	e.deliveryOrder("B", "DO-LAIN", "DO-"+uniq(""), 501, "30", "10000")
	for _, l := range []string{"DO-OK", "DO-ABAI", "DO-HABIS", "DO-LAIN"} {
		e.eval(l)
	}
	adminID, maker := e.seedAdmin(makerPerms)
	_, err := e.pool.Exec(e.ctx, `UPDATE delivery_orders SET processing_status = 'IGNORED', ignored_at = now(),
		ignore_reason = 'uji abaikan', ignored_by_admin_id = $2 WHERE id = $1`, e.dos["DO-ABAI"], adminID)
	e.must(err)
	// Seluruh qty DO-HABIS sudah diretur oleh retur lain: sisa 0.
	e.unlinkedReturnFor("DO-HABIS", "RT-"+uniq(""), "10")
	ret := e.unlinkedReturn("A", "RT-"+uniq(""), 501, "5")
	sr := "/admin/sales-returns/" + e.s.retIDs.UUID(ret).String()

	c := e.do("GET", sr+"/link-candidates", maker, nil)
	e.expect(c, 200, "")
	if len(c.list()) != 1 || c.list()[0].(map[string]any)["delivery_order"].(map[string]any)["id"] != e.doPub("DO-OK") {
		t.Fatalf("kandidat harap hanya DO-OK: %s", c.Raw)
	}
	for _, l := range []string{"DO-ABAI", "DO-HABIS", "DO-LAIN"} {
		r := e.do("POST", sr+"/link", maker, map[string]any{"delivery_order_id": e.doPub(l), "note": "DO asal menurut gudang"}, idem()...)
		if r.Status != 422 || !strings.Contains(string(r.Raw), "NOT_A_CANDIDATE") {
			t.Fatalf("%s bukan kandidat: %d %s", l, r.Status, r.Raw)
		}
	}
}

// Rincian perhitungan hanya dari baris produk program (A-04.1).
func TestCalculationOnlyProgramLines(t *testing.T) {
	e := newEnv(t)
	e.database("A")
	e.program()
	e.member("Makmur", "A", 501)
	e.deliveryOrder("A", "DO-CAMPUR", "DO-"+uniq(""), 501, "10", "10000")
	_, err := e.pool.Exec(e.ctx, `INSERT INTO delivery_order_lines (revision_id, line_no, accurate_item_id, item_no, item_name,
		quantity, unit_price) SELECT id, 2, 99, 'IT-X', 'Barang X', 5, 20000 FROM delivery_order_revisions WHERE delivery_order_id = $1`,
		e.dos["DO-CAMPUR"])
	e.must(err)
	if r := e.eval("DO-CAMPUR"); r.Target != 10000 {
		t.Fatalf("target %d", r.Target)
	}
	_, tok := e.seedAdmin(viewPerms)
	d := e.do("GET", "/admin/delivery-orders/"+e.doPub("DO-CAMPUR"), tok, nil)
	e.expect(d, 200, "")
	calc := d.data()["calculation"].(map[string]any)
	if calc["gross_amount"] != "100000.00" || calc["line_discount_amount"] != "0.00" || calc["eligible_before_returns"] != "100000.00" {
		t.Fatalf("perhitungan: %v", calc)
	}
	if n := len(d.data()["lines"].([]any)); n != 2 {
		t.Fatalf("baris %d", n)
	}
}
