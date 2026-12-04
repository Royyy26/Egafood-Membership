package transactions

import (
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// customerRow: customer Accurate tanpa mapping. phone "" = tanpa HP dan WhatsApp.
func (e *env) customerRow(db string, id int64, name, phone string) {
	var p *string
	if phone != "" {
		p = &phone
	}
	_, err := e.pool.Exec(e.ctx, `INSERT INTO accurate_customers (accurate_database_id, accurate_customer_id, customer_no, name,
		whatsapp_no_e164, category_name) VALUES ($1, $2, $3, $4, $5, 'Toko')`, e.dbs[db], id, "C-"+uniq(""), name, p)
	e.must(err)
}

func TestUnclaimedByCustomer(t *testing.T) {
	e := newEnv(t)
	e.database("A")
	e.database("B")
	e.program()
	e.customerRow("A", 701, "=UD Segar", "")
	e.customerRow("A", 702, "Toko Dua", "+6281300000702")
	e.customerRow("B", 801, "Toko Bebas", "")
	for _, d := range []struct {
		db, label string
		cust      int64
		qty       string
	}{{"A", "U1", 701, "10"}, {"A", "U2", 701, "5"}, {"A", "U3", 702, "3"}, {"A", "U4", 702, "2"}, {"B", "U5", 801, "1"}} {
		e.deliveryOrder(d.db, d.label, "DO-"+uniq(""), d.cust, d.qty, "10000")
		if r := e.eval(d.label); r.State != "UNCLAIMED" {
			t.Fatalf("%s %s", d.label, r.State)
		}
	}
	// U4 dilepas dari mapping yang dicabut: punya ledger, tidak diklaim otomatis (MP-6, I4b-1).
	old := e.member("Lama", "B", 999)
	var accID int64
	e.must(e.pool.QueryRow(e.ctx, `SELECT id FROM point_accruals WHERE delivery_order_id = $1`, e.dos["U4"]).Scan(&accID))
	_, err := e.pool.Exec(e.ctx, `INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points,
		bucket_balance_before, bucket_balance_after, source_type, point_accrual_id, accurate_database_id, delivery_order_id,
		idempotency_key, created_by_type) VALUES ($1, $2, 'EARNING', 'PENDING', 2000, 0, 2000, 'ACCRUAL', $3, $4, $5, $6, 'SYSTEM')`,
		uuid.New(), old, accID, e.dbs["A"], e.dos["U4"], uniq("uji-lepas-"))
	e.must(err)
	// Pengajuan mapping yang sedang berjalan untuk 702.
	var pend uuid.UUID
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO membership_customer_mappings (public_id, membership_id, accurate_database_id,
		accurate_customer_id, status, match_method) VALUES ($1, $2, $3, 702, 'PENDING_VERIFICATION', 'MANUAL') RETURNING public_id`,
		uuid.New(), old, e.dbs["A"]).Scan(&pend))

	_, all := e.seedAdmin([]string{"unclaimed:view", "unclaimed:export"}, "A", "B")
	_, onlyA := e.seedAdmin([]string{"unclaimed:view"}, "A")
	_, dos := e.seedAdmin(viewPerms)

	e.expect(e.do("GET", "/admin/unclaimed", dos, nil), 403, "")
	r := e.do("GET", "/admin/unclaimed?database_id="+e.dbPub("A"), all, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 2 {
		t.Fatalf("daftar A: %s", r.Raw)
	}
	byName := map[string]map[string]any{}
	for _, it := range r.list() {
		m := it.(map[string]any)
		byName[m["customer_name"].(string)] = m
	}
	segar, dua := byName["=UD Segar"], byName["Toko Dua"]
	if segar["delivery_orders"] != float64(2) || segar["potential_points"] != float64(15000) || segar["has_phone"] != false ||
		len(segar["open_mappings"].([]any)) != 0 || segar["accurate_customer_id"] != float64(701) {
		t.Fatalf("UD Segar: %v", segar)
	}
	if dua["delivery_orders"] != float64(1) || dua["potential_points"] != float64(3000) || dua["has_phone"] != true ||
		dua["released_delivery_orders"] != float64(1) || dua["released_points"] != float64(2000) {
		t.Fatalf("Toko Dua (dilepas tidak ikut potensi): %v", dua)
	}
	om := dua["open_mappings"].([]any)
	if len(om) != 1 || om[0].(map[string]any)["id"] != pend.String() || om[0].(map[string]any)["status"] != "PENDING_VERIFICATION" {
		t.Fatalf("pengajuan berjalan: %v", om)
	}
	sum := r.meta()["summary"].(map[string]any)
	if sum["customers"] != float64(2) || sum["delivery_orders"] != float64(3) || sum["potential_points"] != float64(18000) ||
		sum["released_delivery_orders"] != float64(1) || sum["near_deadline_customers"] != nil {
		t.Fatalf("ringkasan: %v", sum)
	}

	// Filter HP dan kata kunci; ringkasan tidak ikut kata kunci.
	r = e.do("GET", "/admin/unclaimed?phone=MISSING", all, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 2 { // UD Segar (A) dan Toko Bebas (B)
		t.Fatalf("tanpa HP: %s", r.Raw)
	}
	r = e.do("GET", "/admin/unclaimed?q="+url.QueryEscape("dua"), all, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 1 || r.meta()["total"] != float64(1) || r.meta()["summary"].(map[string]any)["customers"] != float64(3) {
		t.Fatalf("kata kunci: %s", r.Raw)
	}
	e.expect(e.do("GET", "/admin/unclaimed?q=d", all, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/unclaimed?deadline_within_days=0", all, nil), 422, "VALIDATION_FAILED")

	// Data scope: admin A tidak melihat B; database B = 404.
	r = e.do("GET", "/admin/unclaimed", onlyA, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 2 || r.meta()["summary"].(map[string]any)["customers"] != float64(2) {
		t.Fatalf("cakupan A: %s", r.Raw)
	}
	e.expect(e.do("GET", "/admin/unclaimed?database_id="+e.dbPub("B"), onlyA, nil), 404, "NOT_FOUND")

	// AU-1 (dokumen 49): accrual yang sudah lewat batas klaim tidak tampil walau tugas harian belum mengubahnya.
	_, err = e.pool.Exec(e.ctx, `UPDATE point_accruals SET claim_deadline = current_date - 1 WHERE delivery_order_id = $1`,
		e.dos["U5"])
	e.must(err)
	r = e.do("GET", "/admin/unclaimed?database_id="+e.dbPub("B"), all, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 0 || r.meta()["summary"].(map[string]any)["delivery_orders"] != float64(0) {
		t.Fatalf("lewat batas klaim masih tampil: %s", r.Raw)
	}

	// HD-7: setelah pengaturan diisi, ringkasan dekat batas ikut dihitung. Tanggal DO uji jauh di masa depan, jadi
	// cukup diperiksa bahwa angkanya ada.
	_, err = e.pool.Exec(e.ctx, `INSERT INTO system_settings (key, value) VALUES ('unclaimed.deadline_warning_days', '14')
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`)
	e.must(err)
	t.Cleanup(func() {
		_, _ = e.pool.Exec(e.ctx, `DELETE FROM system_settings WHERE key = 'unclaimed.deadline_warning_days'`)
	})
	r = e.do("GET", "/admin/unclaimed?database_id="+e.dbPub("A"), all, nil)
	sum = r.meta()["summary"].(map[string]any)
	if sum["near_deadline_days"] != float64(14) || sum["near_deadline_customers"] == nil {
		t.Fatalf("ringkasan dekat batas: %v", sum)
	}

	// Ekspor: hanya dengan izin ekspor, CSV tanpa data kontak, formula dinetralkan, tercatat di audit log.
	e.expect(e.do("GET", "/admin/unclaimed/export", onlyA, nil), 403, "")
	before := e.one(`SELECT count(*) FROM audit_logs WHERE action = 'unclaimed.export'`)
	res := e.do("GET", "/admin/unclaimed/export?database_id="+e.dbPub("A"), all, nil)
	if res.Status != 200 {
		t.Fatalf("ekspor %d: %s", res.Status, res.Raw)
	}
	csv := string(res.Raw)
	if !strings.HasPrefix(csv, string([]byte{0xEF, 0xBB, 0xBF})+"Perusahaan;") || !strings.Contains(csv, ";'=UD Segar;Kosong;2;15000;") ||
		strings.Contains(csv, "+6281300000702") || !strings.Contains(csv, "Menunggu verifikasi") {
		t.Fatalf("csv:\n%s", csv)
	}
	if e.one(`SELECT count(*) FROM audit_logs WHERE action = 'unclaimed.export'`) != before+1 {
		t.Fatal("ekspor tidak tercatat")
	}

	// A-14 panel: DO satu customer dari daftar DO, terlama dulu; customer tanpa database = 422.
	q := "/admin/delivery-orders?database_id=" + e.dbPub("A") + "&accurate_customer_id=701&point_status=UNCLAIMED&sort=OLDEST"
	_, doView := e.seedAdmin(viewPerms)
	r = e.do("GET", q, doView, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 2 {
		t.Fatalf("DO customer 701: %s", r.Raw)
	}
	e.expect(e.do("GET", "/admin/delivery-orders?accurate_customer_id=701", doView, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/delivery-orders?sort=ACAK", doView, nil), 422, "VALIDATION_FAILED")
}
