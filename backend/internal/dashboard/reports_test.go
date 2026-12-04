package dashboard

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
	"time"
)

// TestReports: daftar laporan, angka sama dengan Overview, data scope, filter, dan paging.
func TestReports(t *testing.T) {
	e := newEnv(t)
	e.database("A")
	e.database("B")
	e.program()
	e.s.now = func() time.Time { return e.base.Add(10 * time.Hour) }
	e.member("Satu", "A", 501)
	e.member("Dua", "B", 601)
	e.deliveryOrder("A", "A1", "DO-"+uniq(""), 501, "10", "10000") // 100.000 → 10.000 poin
	e.deliveryOrder("A", "A2", "DO-"+uniq(""), 502, "3", "10000")  // customer belum terhubung: tidak dihitung
	e.deliveryOrder("B", "B1", "DO-"+uniq(""), 601, "5", "10000")
	for _, l := range []string{"A1", "A2", "B1"} {
		e.eval(l)
	}
	_, none := e.seedAdmin([]string{"dashboard:view"}, "A")
	_, onlyA := e.seedAdmin([]string{"reports:view"}, "A")
	_, ab := e.seedAdmin([]string{"reports:view"}, "A", "B")

	e.expect(e.do("GET", "/admin/reports", none, nil), 403, "")
	r := e.do("GET", "/admin/reports", onlyA, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 11 {
		t.Fatalf("jumlah laporan: %d", len(r.list()))
	}
	e.expect(e.do("GET", "/admin/reports/TIDAK_ADA", onlyA, nil), 404, "")
	e.expect(e.do("GET", "/admin/reports/DELIVERY_ORDERS?point_status=SALAH", onlyA, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/reports/DELIVERY_ORDERS?cursor=salah", onlyA, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/reports/DELIVERY_ORDERS?page=0", onlyA, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/reports/DELIVERY_ORDERS?database_id="+e.dbPub("B"), onlyA, nil), 404, "")

	get := func(tok, path string) map[string]any {
		t.Helper()
		r := e.do("GET", path, tok, nil)
		e.expect(r, 200, "")
		return r.data()
	}
	tot := func(d map[string]any, k string) any { return d["totals"].(map[string]any)[k] }

	d := get(onlyA, "/admin/reports/DELIVERY_ORDERS")
	if d["row_count"].(float64) != 1 || tot(d, "counted_amount") != "100000.00" || tot(d, "points") != 10000.0 {
		t.Fatalf("transaksi DO A: %v", d)
	}
	row := d["rows"].([]any)[0].(map[string]any)
	if row["member"] != "Member Satu" || row["trans_date"] != e.base.Format(dateFmt) || row["point_status"] == nil {
		t.Fatalf("baris DO: %v", row)
	}
	d = get(ab, "/admin/reports/DELIVERY_ORDERS")
	if d["row_count"].(float64) != 2 || tot(d, "counted_amount") != "150000.00" || d["next_cursor"] != nil {
		t.Fatalf("transaksi DO A+B: %v", d)
	}
	// Halaman bernomor: total tetap atas semua baris, baris per halaman sesuai page_size.
	d = get(ab, "/admin/reports/DELIVERY_ORDERS?page=2&page_size=1")
	if len(d["rows"].([]any)) != 1 || d["page"] != 2.0 || d["page_size"] != 1.0 || d["next_cursor"] != nil ||
		tot(d, "counted_amount") != "150000.00" {
		t.Fatalf("halaman 2: %v", d)
	}
	if d = get(ab, "/admin/reports/DELIVERY_ORDERS?page=3&page_size=1"); len(d["rows"].([]any)) != 0 {
		t.Fatalf("halaman 3: %v", d)
	}
	d = get(ab, "/admin/reports/DELIVERY_ORDERS?database_id="+e.dbPub("B"))
	if d["row_count"].(float64) != 1 || d["scope"].(map[string]any)["consolidated"] != false {
		t.Fatalf("transaksi DO B: %v", d)
	}
	// Distribusi poin sama dengan Overview per perusahaan.
	d = get(ab, "/admin/reports/POINT_DISTRIBUTION")
	if d["row_count"].(float64) != 2 || tot(d, "points_issued") != 15000.0 || tot(d, "delivery_orders") != 2.0 {
		t.Fatalf("distribusi poin: %v", d)
	}
	d = get(ab, "/admin/reports/SALES")
	if tot(d, "counted_amount") != "150000.00" || tot(d, "delivery_orders") != 2.0 {
		t.Fatalf("penjualan: %v", d)
	}
	d = get(onlyA, "/admin/reports/CUSTOMER_ACTIVITY")
	if d["row_count"].(float64) != 1 || d["rows"].([]any)[0].(map[string]any)["mapping_status"] != "LINKED" {
		t.Fatalf("aktivitas customer: %v", d)
	}
	d = get(onlyA, "/admin/reports/PRODUCT_PERFORMANCE")
	if d["row_count"].(float64) != 1 || tot(d, "counted_amount") != "100000.00" ||
		d["rows"].([]any)[0].(map[string]any)["quantity"] != "10" {
		t.Fatalf("performa produk: %v", d)
	}
	// Member didaftarkan uji dengan jam nyata; periode tanggal hari ini.
	today := time.Now().Format(dateFmt)
	d = get(onlyA, "/admin/reports/MEMBER_REGISTRATION?from="+today+"&to="+today)
	if d["row_count"].(float64) != 1 || tot(d, "linked_accounts") != 1.0 {
		t.Fatalf("registrasi A: %v", d)
	}
	d = get(onlyA, "/admin/reports/MEMBER_REGISTRATION?from="+today+"&to="+today+"&category=DISTRIBUTOR")
	if d["row_count"].(float64) != 0 {
		t.Fatalf("registrasi filter kategori: %v", d)
	}
	d = get(ab, "/admin/reports/MEMBER_GROWTH?from="+today+"&to="+today)
	if rows := d["rows"].([]any); len(rows) != 1 || rows[0].(map[string]any)["new_members"] != 2.0 {
		t.Fatalf("pertumbuhan: %v", d)
	}
	// Ringkasan member (dokumen 51): revenue faktur dari customer terhubung, sesuai data scope.
	d = get(onlyA, "/admin/reports/MEMBER_SUMMARY")
	if d["row_count"].(float64) != 1 || tot(d, "revenue") != "100000.00" || tot(d, "points_earned") != 10000.0 {
		t.Fatalf("ringkasan member A: %v", d)
	}
	d = get(ab, "/admin/reports/MEMBER_SUMMARY")
	if d["row_count"].(float64) != 2 || tot(d, "revenue") != "150000.00" {
		t.Fatalf("ringkasan member A+B: %v", d)
	}
	d = get(ab, "/admin/reports/POINT_LIABILITY")
	if d["period"] != nil {
		t.Fatalf("liabilitas: %v", d)
	}
	if a, p := tot(d, "available").(float64), tot(d, "pending").(float64); a+p != 15000 {
		t.Fatalf("liabilitas siap + tertunda: %v", d)
	}
	for _, typ := range []string{"REDEMPTIONS", "REWARD_PERFORMANCE"} {
		if d = get(ab, "/admin/reports/"+typ); d["cross_company"] != true {
			t.Fatalf("%s lintas perusahaan: %v", typ, d)
		}
	}
}

// TestExports: ekspor di latar belakang, idempotensi, batas baris, pemilik file, audit, dan kedaluwarsa.
func TestExports(t *testing.T) {
	e := newEnv(t)
	e.database("A")
	e.database("B")
	e.program()
	e.s.now = func() time.Time { return e.base.Add(10 * time.Hour) }
	e.member("Satu", "A", 501)
	e.member("Dua", "B", 601)
	e.deliveryOrder("A", "A1", "DO-"+uniq(""), 501, "10", "10000")
	e.deliveryOrder("B", "B1", "DO-"+uniq(""), 601, "5", "10000")
	e.eval("A1")
	e.eval("B1")
	_, viewer := e.seedAdmin([]string{"reports:view"}, "A", "B")
	_, tok := e.seedAdmin([]string{"reports:view", "reports:export"}, "A", "B")
	_, other := e.seedAdmin([]string{"reports:view", "reports:export"}, "A", "B")
	key := func() []string { return []string{"Idempotency-Key", uniq("ekspor-uji-kunci-")} }
	body := map[string]any{"format": "XLSX", "filters": map[string]string{"point_status": ""}}

	e.expect(e.do("POST", "/admin/reports/DELIVERY_ORDERS/export", viewer, body, key()...), 403, "")
	e.expect(e.do("POST", "/admin/reports/DELIVERY_ORDERS/export", tok, body), 422, "VALIDATION_FAILED")
	e.expect(e.do("POST", "/admin/reports/DELIVERY_ORDERS/export", tok, map[string]any{"format": "CSV"}, key()...), 422, "VALIDATION_FAILED")
	_, err := e.pool.Exec(e.ctx, `DELETE FROM system_settings WHERE key IN ('reports.export_max_rows', 'reports.export_retention_days')`)
	e.must(err)
	e.expect(e.do("POST", "/admin/reports/DELIVERY_ORDERS/export", tok, body, key()...), 409, "SETTING_REQUIRED")
	set := func(k string, v int) {
		_, err := e.pool.Exec(e.ctx, `INSERT INTO system_settings (key, value) VALUES ($1, to_jsonb($2::int))
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, k, v)
		e.must(err)
	}
	set("reports.export_retention_days", 7)
	set("reports.export_max_rows", 1)
	e.expect(e.do("POST", "/admin/reports/DELIVERY_ORDERS/export", tok, body, key()...), 422, "EXPORT_TOO_LARGE")
	set("reports.export_max_rows", 100000)

	k := key()
	r := e.do("POST", "/admin/reports/DELIVERY_ORDERS/export", tok, body, k...)
	e.expect(r, 202, "")
	id := r.data()["id"].(string)
	if r.data()["status"] != "QUEUED" || r.data()["filters"].(map[string]any)["from"] == nil {
		t.Fatalf("ekspor baru: %v", r.data())
	}
	r = e.do("POST", "/admin/reports/DELIVERY_ORDERS/export", tok, body, k...)
	e.expect(r, 202, "")
	if r.data()["id"] != id {
		t.Fatalf("idempotensi: %v", r.data())
	}
	e.expect(e.do("GET", "/admin/exports/"+id+"/file", tok, nil), 409, "EXPORT_NOT_READY")
	exportID := e.one(`SELECT id FROM report_exports WHERE public_id = $1`, id)
	e.must(e.s.runExport(e.ctx, exportID))
	r = e.do("GET", "/admin/exports/"+id, tok, nil)
	e.expect(r, 200, "")
	if r.data()["status"] != "DONE" || r.data()["row_count"].(float64) != 2 || !strings.HasSuffix(r.data()["file_name"].(string), ".xlsx") {
		t.Fatalf("ekspor selesai: %v", r.data())
	}
	e.expect(e.do("GET", "/admin/exports/"+id, other, nil), 404, "")
	e.expect(e.do("GET", "/admin/exports/"+id+"/file", other, nil), 404, "")
	f := e.do("GET", "/admin/exports/"+id+"/file", tok, nil)
	if f.Status != 200 {
		t.Fatalf("unduh: %d %s", f.Status, f.Raw)
	}
	z, err := zip.NewReader(bytes.NewReader(f.Raw), int64(len(f.Raw)))
	e.must(err)
	found := false
	for _, zf := range z.File {
		if zf.Name == "xl/worksheets/sheet1.xml" {
			rc, err := zf.Open()
			e.must(err)
			var b bytes.Buffer
			_, _ = b.ReadFrom(rc)
			rc.Close()
			found = strings.Contains(b.String(), "Satu") && strings.Contains(b.String(), "150000.00") &&
				!strings.Contains(b.String(), "phone")
		}
	}
	if !found {
		t.Fatal("isi xlsx tidak lengkap")
	}
	if n := e.one(`SELECT count(*) FROM audit_logs WHERE action IN ('report.export', 'report.export_download')
		AND entity_id = $1`, id); n != 2 {
		t.Fatalf("audit ekspor: %d", n)
	}
	// PDF.
	r = e.do("POST", "/admin/reports/POINT_DISTRIBUTION/export", tok, map[string]any{"format": "PDF",
		"filters": map[string]string{"database_id": e.dbPub("A")}}, key()...)
	e.expect(r, 202, "")
	pid := r.data()["id"].(string)
	e.must(e.s.runExport(e.ctx, e.one(`SELECT id FROM report_exports WHERE public_id = $1`, pid)))
	f = e.do("GET", "/admin/exports/"+pid+"/file", tok, nil)
	if f.Status != 200 || !bytes.HasPrefix(f.Raw, []byte("%PDF-1.4")) || !bytes.Contains(f.Raw, []byte("%%EOF")) {
		t.Fatalf("pdf: %d %q", f.Status, f.Raw[:min(len(f.Raw), 40)])
	}
	r = e.do("GET", "/admin/exports", tok, nil)
	e.expect(r, 200, "")
	if l := r.list(); len(l) != 2 || l[0].(map[string]any)["id"] != pid || l[0].(map[string]any)["company"] == nil {
		t.Fatalf("ekspor saya: %v", l)
	}
	// Lewat masa simpan: file dihapus, status EXPIRED.
	_, err = e.pool.Exec(e.ctx, `UPDATE report_exports SET expires_at = $2 WHERE public_id = $1`, id, e.s.now().Add(-time.Minute))
	e.must(err)
	e.must(e.s.cleanupExports(e.ctx))
	r = e.do("GET", "/admin/exports/"+id, tok, nil)
	if r.data()["status"] != "EXPIRED" {
		t.Fatalf("kedaluwarsa: %v", r.data())
	}
	e.expect(e.do("GET", "/admin/exports/"+id+"/file", tok, nil), 409, "EXPORT_NOT_READY")
}

func TestRenderFormat(t *testing.T) {
	if got := idDecimal("1234567.50", true); got != "1.234.567,50" {
		t.Fatal(got)
	}
	if got := groupDigits("-1234"); got != "-1.234" {
		t.Fatal(got)
	}
	if got := string(winAnsi("Kedaluwarsa ≤ 1 bulan – ok")); got != "Kedaluwarsa <= 1 bulan \x96 ok" {
		t.Fatalf("%q", got)
	}
	if got := colName(27); got != "AB" {
		t.Fatal(got)
	}
}
