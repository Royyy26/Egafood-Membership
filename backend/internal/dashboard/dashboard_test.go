package dashboard

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestOverview: angka RO-2 dalam data scope admin, cakupan satu perusahaan, 404 di luar scope, dan "Perlu tindakan"
// per izin. Jam layanan disetel ke tanggal DO uji (tahun 3000+) agar data uji bersama tidak ikut terhitung.
func TestOverview(t *testing.T) {
	e := newEnv(t)
	e.database("A")
	e.database("B")
	e.program()
	e.s.now = func() time.Time { return e.base.Add(10 * time.Hour) }
	e.member("Satu", "A", 501)
	e.member("Dua", "B", 601)
	e.deliveryOrder("A", "A1", "DO-"+uniq(""), 501, "10", "10000") // 100.000 → 10.000 poin
	e.deliveryOrder("A", "A2", "DO-"+uniq(""), 502, "3", "10000")  // customer belum terhubung
	e.deliveryOrder("B", "B1", "DO-"+uniq(""), 601, "5", "10000")
	for _, l := range []string{"A1", "A2", "B1"} {
		e.eval(l)
	}
	// Pengajuan mapping customer 502 di A (antrean verifikasi).
	_, err := e.pool.Exec(e.ctx, `INSERT INTO membership_customer_mappings (public_id, membership_id, accurate_database_id,
		accurate_customer_id, status, match_method, submitted_at) VALUES ($1, $2, $3, 502, 'PENDING_VERIFICATION', 'MANUAL', now())`,
		uuid.New(), e.members["Dua"], e.dbs["A"])
	e.must(err)

	_, worker := e.seedAdmin([]string{"dashboard:view", "mappings:view", "mappings:approve", "delivery_orders:view"}, "A")
	_, viewer := e.seedAdmin([]string{"dashboard:view", "mappings:view", "delivery_orders:view"}, "A")
	_, none := e.seedAdmin([]string{"mappings:view"}, "A")
	_, all := e.seedAdmin([]string{"dashboard:view"})

	e.expect(e.do("GET", "/admin/dashboard/overview", none, nil), 403, "")
	e.expect(e.do("GET", "/admin/dashboard/overview?database_id="+e.dbPub("B"), worker, nil), 404, "")
	e.expect(e.do("GET", "/admin/dashboard/overview?from=2026-13-01", worker, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/dashboard/overview?from=2026-02-01&to=2026-01-01", worker, nil), 422, "VALIDATION_FAILED")

	r := e.do("GET", "/admin/dashboard/overview", worker, nil)
	e.expect(r, 200, "")
	d := r.data()
	num := func(m any, k string) float64 { return m.(map[string]any)[k].(float64) }
	if d["scope"].(map[string]any)["consolidated"] != true {
		t.Fatalf("konsolidasi: %v", d["scope"])
	}
	if p := d["period"].(map[string]any); p["to"] != e.base.Format(dateFmt) || p["from"] != e.base.AddDate(0, 0, -29).Format(dateFmt) {
		t.Fatalf("periode bawaan: %v", p)
	}
	if m := d["members"]; num(m, "total") != 1 || num(m, "active_30d") != 1 || num(m, "pending_verification") != 1 {
		t.Fatalf("member: %v", m)
	}
	tr := d["transactions"].(map[string]any)
	if tr["delivery_orders"].(float64) != 1 || tr["counted_amount"] != "100000.00" || tr["unclaimed_delivery_orders"].(float64) != 1 {
		t.Fatalf("transaksi: %v", tr)
	}
	pt := d["points"].(map[string]any)
	if pt["issued"].(float64) != 10000 || pt["outstanding"].(float64)+pt["pending"].(float64) != 10000 || pt["redeemed"].(float64) != 0 {
		t.Fatalf("poin: %v", pt)
	}
	// Database uji: akun Accurate terputus → aktif tetapi bermasalah.
	if db := d["databases"]; num(db, "total") != 1 || num(db, "active") != 1 || num(db, "problem") != 1 {
		t.Fatalf("database: %v", db)
	}
	pc := d["per_company"].([]any)
	if len(pc) != 1 || pc[0].(map[string]any)["sync_state"] != "PROBLEM" || pc[0].(map[string]any)["points_issued"].(float64) != 10000 {
		t.Fatalf("per perusahaan: %v", pc)
	}
	todo := d["todo"].([]any)
	if len(todo) != 1 || todo[0].(map[string]any)["kind"] != "MAPPING_QUEUE" || todo[0].(map[string]any)["count"].(float64) != 1 ||
		todo[0].(map[string]any)["actionable"] != true {
		t.Fatalf("perlu tindakan: %v", todo)
	}
	// Hanya lihat: antrean tim, tidak bisa dikerjakan.
	r = e.do("GET", "/admin/dashboard/overview", viewer, nil)
	e.expect(r, 200, "")
	todo = r.data()["todo"].([]any)
	if len(todo) != 1 || todo[0].(map[string]any)["actionable"] != false {
		t.Fatalf("antrean tim: %v", todo)
	}
	// Satu perusahaan: tanpa per_company, angka hanya B.
	r = e.do("GET", "/admin/dashboard/overview?database_id="+e.dbPub("B"), all, nil)
	e.expect(r, 200, "")
	d = r.data()
	if _, ok := d["per_company"]; ok || d["scope"].(map[string]any)["consolidated"] != false {
		t.Fatalf("satu perusahaan: %v", d["scope"])
	}
	if d["transactions"].(map[string]any)["counted_amount"] != "50000.00" || num(d["members"], "total") != 1 {
		t.Fatalf("angka B: %v %v", d["transactions"], d["members"])
	}
	// Periode di luar tanggal DO: angka periode 0, member aktif tetap 30 hari terakhir.
	r = e.do("GET", "/admin/dashboard/overview?from="+e.base.AddDate(0, 0, -60).Format(dateFmt)+"&to="+
		e.base.AddDate(0, 0, -31).Format(dateFmt), worker, nil)
	e.expect(r, 200, "")
	if d = r.data(); d["transactions"].(map[string]any)["delivery_orders"].(float64) != 0 || num(d["members"], "active_30d") != 1 {
		t.Fatalf("periode lain: %v %v", d["transactions"], d["members"])
	}
}

func TestCharts(t *testing.T) {
	e := newEnv(t)
	e.database("A")
	e.program()
	e.s.now = func() time.Time { return e.base.Add(10 * time.Hour) }
	e.member("Satu", "A", 501)
	e.deliveryOrder("A", "A1", "DO-"+uniq(""), 501, "10", "10000")
	e.eval("A1")
	_, tok := e.seedAdmin([]string{"dashboard:view"}, "A")

	e.expect(e.do("GET", "/admin/dashboard/charts/TIDAK_ADA", tok, nil), 404, "")
	for chart, want := range map[string]any{"MONTHLY_TRANSACTIONS": 1.0, "COUNTED_SALES": "100000.00", "POINT_DISTRIBUTION": 10000.0} {
		r := e.do("GET", "/admin/dashboard/charts/"+chart, tok, nil)
		e.expect(r, 200, "")
		d := r.data()
		months := d["months"].([]any)
		last := months[len(months)-1].(map[string]any)
		if len(months) != 6 || last["partial"] != true || last["month"] != e.base.Format("2006-01") || last["through_date"] != e.base.Format(dateFmt) {
			t.Fatalf("%s bulan: %v", chart, months)
		}
		vals := d["series"].([]any)[0].(map[string]any)["values"].([]any)
		if len(vals) != 6 || vals[5] != want {
			t.Fatalf("%s nilai: %v", chart, vals)
		}
	}
	r := e.do("GET", "/admin/dashboard/charts/COMPANY_PERFORMANCE", tok, nil)
	e.expect(r, 200, "")
	ser := r.data()["series"].([]any)
	if len(ser) != 1 || ser[0].(map[string]any)["key"] != e.dbPub("A") || ser[0].(map[string]any)["label"] == nil {
		t.Fatalf("performa perusahaan: %v", ser)
	}
}
