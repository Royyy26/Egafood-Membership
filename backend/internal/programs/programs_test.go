package programs

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

// SK-3, PP-8, PP-9, PP-11: program draf tanpa nilai bawaan, kesiapan, aktivasi lewat checker, kolom terkunci.
func TestProgramDraftToActive(t *testing.T) {
	e := newEnv(t)
	_, maker := e.seedAdmin(makerPerms)
	_, checker := e.seedAdmin(checkerPerms)
	_, viewer := e.seedAdmin([]string{"point_rules:view"})
	code := fmt.Sprintf("%s%d", codePrefix, rand.Int64N(1<<40))

	e.expect(e.do("POST", "/admin/programs", viewer, map[string]any{"code": code}), 403, "FORBIDDEN")
	e.expectField(e.do("POST", "/admin/programs", maker, map[string]any{"code": code, "name": "Program Uji",
		"effective_from": e.day(0), "value_source": "DELIVERY_ORDER"}), "value_source", "NOT_SUPPORTED")
	r := e.do("POST", "/admin/programs", maker, map[string]any{"code": code, "name": "Program Uji",
		"effective_from": e.day(0), "effective_to": e.day(30)})
	e.expect(r, 201, "")
	id := r.data()["id"].(string)
	if r.data()["activation_basis"] != nil || r.data()["status"] != "DRAFT" {
		t.Fatalf("SK-3: draf tanpa nilai bawaan: %s", r.Raw)
	}
	e.expect(e.do("POST", "/admin/programs", maker, map[string]any{"code": code + "X", "name": "Program Dua",
		"effective_from": e.day(0)}), 409, "DRAFT_EXISTS")

	// Belum siap: kolom keputusan dan versi aturan kosong.
	nr := e.do("POST", "/admin/programs/"+id+"/activate", maker, map[string]any{"reason": "mulai program"}, idem()...)
	e.expect(nr, 422, "PROGRAM_NOT_READY")

	e.expect(e.do("PATCH", "/admin/programs/"+id, maker, map[string]any{"activation_basis": "INVOICE_ISSUED",
		"value_source": "SALES_INVOICE", "claim_window_days": 30, "expiry_policy": "MONTHS_FROM_ACTIVATION"}), 422, "")
	e.expect(e.do("PATCH", "/admin/programs/"+id, maker, map[string]any{"activation_basis": "INVOICE_ISSUED",
		"value_source": "SALES_INVOICE", "claim_window_days": 30, "expiry_policy": "MONTHS_FROM_ACTIVATION",
		"expiry_months": 12}), 200, "")
	// A-19.4: versi pertama draf langsung, tanggal = mulai program; dikirim ulang mengganti versi pertama.
	e.expectField(e.do("POST", "/admin/programs/"+id+"/rule-versions", maker, map[string]any{"general_rupiah_per_point": "0",
		"reason": "versi pertama"}), "general_rupiah_per_point", "OUT_OF_RANGE")
	e.expect(e.do("POST", "/admin/programs/"+id+"/rule-versions", maker, map[string]any{"general_rupiah_per_point": "10",
		"categories": map[string]any{"DISTRIBUTOR": "12.5"}, "reason": "versi pertama"}), 200, "")
	v := e.do("POST", "/admin/programs/"+id+"/rule-versions", maker, map[string]any{"general_rupiah_per_point": "10",
		"reason": "versi pertama diganti"})
	e.expect(v, 200, "")
	if n := e.one(`SELECT count(*) FROM point_rule_versions r JOIN loyalty_programs p ON p.id = r.program_id
		WHERE p.public_id = $1`, id); n != 1 {
		t.Fatalf("versi pertama draf harus diganti, ada %d baris", n)
	}
	g := e.do("GET", "/admin/programs/"+id, maker, nil)
	e.expect(g, 200, "")
	if rd, _ := g.data()["readiness"].(map[string]any); rd["ready"] != true {
		t.Fatalf("kesiapan: %s", g.Raw)
	}

	a := e.do("POST", "/admin/programs/"+id+"/activate", maker, map[string]any{"reason": "mulai program"}, idem()...)
	e.expect(a, 202, "")
	apID := a.data()["id"].(string)
	// I3b2-11: selama menunggu, draf dan versi pertamanya tidak bisa diubah.
	lk := e.do("PATCH", "/admin/programs/"+id, maker, map[string]any{"claim_window_days": 60})
	e.expect(lk, 409, "STATE_CONFLICT")
	if !strings.Contains(string(lk.Raw), "ACTIVATION_PENDING") {
		t.Fatalf("alasan ACTIVATION_PENDING: %s", lk.Raw)
	}
	e.expect(e.do("POST", "/admin/programs/"+id+"/rule-versions", maker, map[string]any{"general_rupiah_per_point": "20",
		"reason": "ubah saat menunggu"}), 409, "STATE_CONFLICT")
	if a.data()["checker_permission"] != "point_rules:approve" {
		t.Fatalf("AP-9 checker_permission: %s", a.Raw)
	}
	e.expect(e.do("POST", "/admin/approvals/"+apID+"/approve", maker, map[string]any{}), 403, "MAKER_CANNOT_APPROVE")
	e.expect(e.do("POST", "/admin/approvals/"+apID+"/approve", checker, map[string]any{}), 200, "")
	g = e.do("GET", "/admin/programs/"+id, maker, nil)
	if g.data()["status"] != "ACTIVE" || g.data()["activated_by"] == nil {
		t.Fatalf("program berlaku: %s", g.Raw)
	}
	// AP-5: detail pengajuan selesai memakai salinan saat diputuskan.
	d := e.do("GET", "/admin/approvals/"+apID, checker, nil)
	diff, _ := d.data()["diff"].([]any)
	if len(diff) == 0 || diff[0].(map[string]any)["before"] != "DRAFT" {
		t.Fatalf("AP-5 salinan perbandingan: %s", d.Raw)
	}

	// PP-8: kolom terkunci; PP-9: perubahan program berlaku lewat checker.
	l := e.do("PATCH", "/admin/programs/"+id, maker, map[string]any{"claim_window_days": 10, "reason": "ubah masa klaim"}, idem()...)
	e.expect(l, 422, "FIELD_LOCKED")
	e.expectField(e.do("PATCH", "/admin/programs/"+id, maker, map[string]any{"effective_to": e.day(2),
		"reason": "akhiri program"}, idem()...), "effective_to", "MIN_TOMORROW")
	c := e.do("PATCH", "/admin/programs/"+id, maker, map[string]any{"name": "Program Uji Baru", "reason": "ganti nama"}, idem()...)
	e.expect(c, 202, "")
	if c.data()["action_type"] != "PROGRAM_CHANGE" {
		t.Fatalf("PROGRAM_CHANGE: %s", c.Raw)
	}
	e.expect(e.do("PATCH", "/admin/programs/"+id, maker, map[string]any{"name": "Nama Lain", "reason": "ganti nama"}, idem()...),
		409, "APPROVAL_ALREADY_PENDING")
	e.expect(e.do("POST", "/admin/approvals/"+c.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	if g = e.do("GET", "/admin/programs/"+id, maker, nil); g.data()["name"] != "Program Uji Baru" {
		t.Fatalf("nama program: %s", g.Raw)
	}
}

// PP-1, PP-2, I3b-5, AP-6: versi aturan program berlaku, tanggal paling cepat besok, batal otomatis bila lewat.
func TestRuleVersionChange(t *testing.T) {
	e := newEnv(t)
	_, maker := e.seedAdmin(makerPerms)
	_, checker := e.seedAdmin(checkerPerms)
	id := e.activeProgram(maker, checker)
	path := "/admin/programs/" + id + "/rule-versions"

	e.expectField(e.do("POST", path, maker, map[string]any{"effective_from": e.day(2), "general_rupiah_per_point": "12",
		"reason": "naik dua persen"}, idem()...), "effective_from", "MIN_TOMORROW")
	e.expectField(e.do("POST", path, maker, map[string]any{"effective_from": e.day(5), "reason": "tanpa umum"}, idem()...),
		"general_rupiah_per_point", "REQUIRED")
	r := e.do("POST", path, maker, map[string]any{"effective_from": e.day(5), "general_rupiah_per_point": "12",
		"categories": map[string]any{"AGENT": "11"}, "reason": "naik dua persen"}, idem()...)
	e.expect(r, 202, "")
	ap1 := r.data()["id"].(string)
	e.expect(e.do("POST", path, maker, map[string]any{"effective_from": e.day(6), "general_rupiah_per_point": "13",
		"reason": "versi lain"}, idem()...), 409, "APPROVAL_ALREADY_PENDING")
	l := e.do("GET", path, maker, nil)
	if first := l.list()[0].(map[string]any); first["status"] != "PENDING" || first["version_no"] != float64(2) {
		t.Fatalf("versi menunggu: %s", l.Raw)
	}

	// Tanggal berlaku tiba sebelum disetujui: eksekusi ditolak, job membatalkan atas nama sistem.
	e.setToday(e.base.AddDate(0, 0, 5))
	e.expect(e.do("POST", "/admin/approvals/"+ap1+"/approve", checker, map[string]any{}), 422, "RULE_DATE_PASSED")
	n, err := e.s.ExpireApprovals(e.ctx)
	e.must(err)
	if n < 1 {
		t.Fatal("I3b-5: pengajuan lewat tanggal tidak dibatalkan")
	}
	d := e.do("GET", "/admin/approvals/"+ap1, checker, nil)
	if d.data()["status"] != "CANCELLED" || d.data()["cancelled_by"] != "SYSTEM" || d.data()["cancel_reason"] != ReasonDatePassed {
		t.Fatalf("AP-6: %s", d.Raw)
	}

	r = e.do("POST", path, maker, map[string]any{"effective_from": e.day(8), "general_rupiah_per_point": "12",
		"categories": map[string]any{"AGENT": "11"}, "reason": "naik dua persen"}, idem()...)
	e.expect(r, 202, "")
	e.expect(e.do("POST", "/admin/approvals/"+r.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	var to string
	e.must(e.pool.QueryRow(e.ctx, `SELECT r.effective_to::text FROM point_rule_versions r JOIN loyalty_programs p
		ON p.id = r.program_id WHERE p.public_id = $1 AND r.version_no = 1`, id).Scan(&to))
	if to != e.day(8) {
		t.Fatalf("versi 1 harus berakhir saat versi 2 mulai, effective_to %s", to)
	}
	l = e.do("GET", path, maker, nil)
	v2 := l.list()[0].(map[string]any)
	cats := v2["categories"].(map[string]any)
	if v2["status"] != "SCHEDULED" || v2["general_rupiah_per_point"] != "12" || cats["AGENT"] != "11" || cats["CUSTOMER"] != nil ||
		v2["approved_by"] == nil {
		t.Fatalf("versi 2: %s", l.Raw)
	}
}

// Celah dari putaran mutasi I-3b2 (dokumen 33 I4-10): tumpang tindih program, hitung ulang saat aktivasi,
// urutan dan batas tanggal versi aturan, executor produk program yang basi.
func TestProgramGuards(t *testing.T) {
	e := newEnv(t)
	e.database("A", "RUNNING")
	_, maker := e.seedAdmin(makerPerms)
	_, checker := e.seedAdmin(checkerPerms)
	first := e.activeProgram(maker, checker) // day(0)–day(30)

	// Versi aturan: harus setelah versi terakhir, dan tidak setelah akhir program.
	rv := "/admin/programs/" + first + "/rule-versions"
	r := e.do("POST", rv, maker, map[string]any{"effective_from": e.day(6), "general_rupiah_per_point": "11", "reason": "naik satu"}, idem()...)
	e.expect(r, 202, "")
	e.expect(e.do("POST", "/admin/approvals/"+r.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	e.expectField(e.do("POST", rv, maker, map[string]any{"effective_from": e.day(5), "general_rupiah_per_point": "12",
		"reason": "lebih awal"}, idem()...), "effective_from", "NOT_AFTER_LATEST")
	e.expectField(e.do("POST", rv, maker, map[string]any{"effective_from": e.day(31), "general_rupiah_per_point": "12",
		"reason": "setelah akhir"}, idem()...), "effective_from", "AFTER_PROGRAM_END")

	// Program kedua: periode bertumpang ditolak; setelah digeser, aktivasi menghitung ulang DO dalam periodenya saja.
	code := fmt.Sprintf("%s%d", codePrefix, rand.Int64N(1<<40))
	d := e.do("POST", "/admin/programs", maker, map[string]any{"code": code, "name": "Program Kedua",
		"effective_from": e.day(20), "effective_to": e.day(50), "activation_basis": "INVOICE_ISSUED",
		"value_source": "SALES_INVOICE", "claim_window_days": 30, "expiry_policy": "NONE"})
	e.expect(d, 201, "")
	second := d.data()["id"].(string)
	e.expect(e.do("POST", "/admin/programs/"+second+"/rule-versions", maker, map[string]any{"general_rupiah_per_point": "10",
		"reason": "versi pertama"}), 200, "")
	e.expect(e.do("POST", "/admin/programs/"+second+"/activate", maker, map[string]any{"reason": "mulai program"}, idem()...),
		409, "PROGRAM_OVERLAP")
	e.expect(e.do("PATCH", "/admin/programs/"+second, maker, map[string]any{"effective_from": e.day(31),
		"effective_to": e.day(60)}), 200, "")
	in := e.deliveryOrder("A", 40)
	out := e.deliveryOrder("A", 70)
	a := e.do("POST", "/admin/programs/"+second+"/activate", maker, map[string]any{"reason": "mulai program"}, idem()...)
	e.expect(a, 202, "")
	e.expect(e.do("POST", "/admin/approvals/"+a.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE id = $1 AND last_evaluated_at IS NULL`, in); n != 1 {
		t.Fatal("I3b2-3: DO dalam periode program yang baru berlaku harus dihitung ulang")
	}
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE id = $1 AND last_evaluated_at IS NULL`, out); n != 0 {
		t.Fatal("I3b2-3: DO di luar periode program tidak boleh dihitung ulang")
	}

	// Executor produk program memeriksa ulang: item yang sudah dipilih sejak diajukan membuat pengajuan basi.
	e.item("A", 301, "Tepung Jagung 1 kg")
	pp := "/admin/programs/" + first + "/eligible-products/changes"
	c := e.do("POST", pp, maker, map[string]any{"database_id": e.dbPub("A"), "add": []int64{301},
		"effective_from": e.day(4), "note": "produk baru"}, idem()...)
	e.expect(c, 202, "")
	_, err := e.pool.Exec(e.ctx, `INSERT INTO eligible_products (program_id, accurate_database_id, accurate_item_id,
		effective_from, created_by_admin_id) SELECT id, $2, 301, $3, $4 FROM loyalty_programs WHERE public_id = $1`,
		first, e.dbs["A"], e.day(4), e.adminID)
	e.must(err)
	e.expect(e.do("POST", "/admin/approvals/"+c.data()["id"].(string)+"/approve", checker, map[string]any{}), 409, "STATE_CONFLICT")

	// Executor produk program (bukan konfigurasi pertama) menolak tanggal yang sudah tiba.
	e.database("B", "RUNNING")
	e.item("B", 401, "Tepung Jagung 250 g")
	e.item("B", 402, "Tepung Jagung 2 kg")
	b1 := e.do("POST", pp, maker, map[string]any{"database_id": e.dbPub("B"), "add": []int64{401},
		"effective_from": e.day(0), "note": "produk utama"}, idem()...)
	e.expect(b1, 202, "")
	e.expect(e.do("POST", "/admin/approvals/"+b1.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	b2 := e.do("POST", pp, maker, map[string]any{"database_id": e.dbPub("B"), "add": []int64{402},
		"effective_from": e.day(5), "note": "produk tambahan"}, idem()...)
	e.expect(b2, 202, "")
	// Perubahan akhir program menunggu; job membatalkannya hanya setelah tanggal akhir lewat (inklusif).
	pc := e.do("PATCH", "/admin/programs/"+first, maker, map[string]any{"effective_to": e.day(10), "reason": "akhiri lebih cepat"}, idem()...)
	e.expect(pc, 202, "")
	e.setToday(e.base.AddDate(0, 0, 5))
	e.expect(e.do("POST", "/admin/approvals/"+b2.data()["id"].(string)+"/approve", checker, map[string]any{}), 422, "RULE_DATE_PASSED")
	e.setToday(e.base.AddDate(0, 0, 10))
	_, err = e.s.ExpireApprovals(e.ctx)
	e.must(err)
	if st := e.do("GET", "/admin/approvals/"+pc.data()["id"].(string), checker, nil).data()["status"]; st != "PENDING" {
		t.Fatalf("perubahan akhir program dibatalkan terlalu cepat: %v", st)
	}
	e.setToday(e.base.AddDate(0, 0, 11))
	_, err = e.s.ExpireApprovals(e.ctx)
	e.must(err)
	if g := e.do("GET", "/admin/approvals/"+pc.data()["id"].(string), checker, nil); g.data()["status"] != "CANCELLED" || g.data()["cancelled_by"] != "SYSTEM" {
		t.Fatalf("I3b-5: perubahan akhir program lewat tanggal: %s", g.Raw)
	}
}

// PP-5, MP-7: produk program lewat checker; konfigurasi pertama boleh mundur dan menghitung ulang DO.
func TestEligibleProducts(t *testing.T) {
	e := newEnv(t)
	e.database("A", "RUNNING")
	e.database("B", "RUNNING")
	_, maker := e.seedAdmin(makerPerms)
	_, checker := e.seedAdmin(checkerPerms)
	_, scoped := e.seedAdmin(makerPerms, "B")
	id := e.activeProgram(maker, checker)
	// Nama unik per putaran: DB uji dipakai bersama, jadi item bernama sama dari putaran lain tidak boleh ikut terhitung.
	name := uniq("Tepung Jagung 500 g ")
	e.item("A", 101, name)
	e.item("A", 102, "Kemasan Kardus")
	e.item("B", 201, strings.ToUpper(strings.Replace(name, " ", "  ", 1)))
	do := e.deliveryOrder("A", 1)
	path := "/admin/programs/" + id + "/eligible-products"

	e.expect(e.do("GET", path+"?database_id="+e.dbPub("A"), scoped, nil), 404, "NOT_FOUND")
	g := e.do("GET", path+"?database_id="+e.dbPub("A"), maker, nil)
	if g.data()["first_configuration"] != true || g.data()["earliest_effective_from"] != e.day(0) {
		t.Fatalf("konfigurasi pertama: %s", g.Raw)
	}
	e.expectField(e.do("POST", path+"/changes", maker, map[string]any{"database_id": e.dbPub("A"), "add": []int64{999},
		"effective_from": e.day(0), "note": "produk utama"}, idem()...), "add", "ITEM_NOT_FOUND")
	r := e.do("POST", path+"/changes", maker, map[string]any{"database_id": e.dbPub("A"), "add": []int64{101},
		"effective_from": e.day(0), "note": "produk utama"}, idem()...)
	e.expect(r, 202, "")
	if r.data()["checker_permission"] != "eligible_products:approve" {
		t.Fatalf("checker produk program: %s", r.Raw)
	}
	e.expect(e.do("POST", "/admin/approvals/"+r.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE id = $1 AND last_evaluated_at IS NULL`, do); n != 1 {
		t.Fatal("DO bertanggal sejak tanggal mulai harus dihitung ulang")
	}
	if len(e.spy.dbs) == 0 || e.spy.dbs[len(e.spy.dbs)-1] != e.dbs["A"] {
		t.Fatalf("evaluate_batch: %v", e.spy.dbs)
	}

	// Perubahan berikutnya paling cepat besok; item yang tidak dipilih tidak bisa dihentikan.
	e.expectField(e.do("POST", path+"/changes", maker, map[string]any{"database_id": e.dbPub("A"), "add": []int64{102},
		"effective_from": e.day(2), "note": "tambah kemasan"}, idem()...), "effective_from", "MIN_TOMORROW")
	e.expectField(e.do("POST", path+"/changes", maker, map[string]any{"database_id": e.dbPub("A"), "remove": []int64{102},
		"effective_from": e.day(4), "note": "hentikan kemasan"}, idem()...), "remove", "NOT_SELECTED")
	r = e.do("POST", path+"/changes", maker, map[string]any{"database_id": e.dbPub("A"), "remove": []int64{101},
		"effective_from": e.day(4), "note": "hentikan produk"}, idem()...)
	e.expect(r, 202, "")
	e.expect(e.do("POST", "/admin/approvals/"+r.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	g = e.do("GET", path+"?database_id="+e.dbPub("A"), maker, nil)
	items := g.data()["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["effective_to"] != e.day(4) || items[0].(map[string]any)["ended_by"] == nil {
		t.Fatalf("periode produk: %s", g.Raw)
	}

	// PP-6: petunjuk nama sama di database lain (huruf kecil, spasi dirapikan).
	e.setToday(e.base.AddDate(0, 0, 3))
	it := e.do("GET", "/admin/accurate-items?database_id="+e.dbPub("B"), maker, nil)
	e.expect(it, 200, "")
	row := it.list()[0].(map[string]any)
	if row["id"] != float64(201) || row["same_name_program_databases"] != float64(1) || row["is_program_product"] != false {
		t.Fatalf("petunjuk item: %s", it.Raw)
	}
}

// PP-7: customer dikecualikan tanpa checker, paling cepat besok, berperiode, data scope.
func TestExcludedCustomers(t *testing.T) {
	e := newEnv(t)
	e.database("A", "RUNNING")
	e.database("B", "RUNNING")
	e.customer("A", 7001, "Toko Internal")
	_, maker := e.seedAdmin(makerPerms)
	_, scoped := e.seedAdmin(makerPerms, "B")

	body := func(from string) map[string]any {
		return map[string]any{"database_id": e.dbPub("A"), "accurate_customer_id": 7001, "effective_from": from,
			"reason": "customer internal"}
	}
	e.setToday(e.base)
	e.expectField(e.do("POST", "/admin/excluded-customers", maker, body(e.day(0))), "effective_from", "MIN_TOMORROW")
	e.expect(e.do("POST", "/admin/excluded-customers", scoped, body(e.day(1))), 404, "NOT_FOUND")
	r := e.do("POST", "/admin/excluded-customers", maker, body(e.day(1)))
	e.expect(r, 201, "")
	if r.data()["status"] != "SCHEDULED" || r.data()["customer_name"] != "Toko Internal" {
		t.Fatalf("pengecualian: %s", r.Raw)
	}
	e.expect(e.do("POST", "/admin/excluded-customers", maker, body(e.day(3))), 409, "EXCLUSION_OVERLAP")
	exID := r.data()["id"].(string)
	e.expectField(e.do("POST", "/admin/excluded-customers/"+exID+"/end", maker, map[string]any{"effective_to": e.day(1),
		"reason": "bukan internal"}), "effective_to", "BEFORE_START")
	en := e.do("POST", "/admin/excluded-customers/"+exID+"/end", maker, map[string]any{"effective_to": e.day(5),
		"reason": "bukan internal"})
	e.expect(en, 200, "")
	if en.data()["end_reason"] != "bukan internal" || en.data()["ended_by"] == nil {
		t.Fatalf("akhiri pengecualian: %s", en.Raw)
	}
	e.expect(e.do("POST", "/admin/excluded-customers/"+exID+"/end", scoped, map[string]any{"effective_to": e.day(4),
		"reason": "bukan internal"}), 404, "NOT_FOUND")
	l := e.do("GET", "/admin/excluded-customers?database_id="+e.dbPub("A")+"&status=SCHEDULED", maker, nil)
	if len(l.list()) != 1 {
		t.Fatalf("daftar pengecualian: %s", l.Raw)
	}

	// I3b2-9: pengecualian Terjadwal dibatalkan; yang sudah berlaku tidak.
	cancel := func(id, token string, reason any) resp {
		return e.do("POST", "/admin/excluded-customers/"+id+"/cancel", token, map[string]any{"reason": reason})
	}
	e.expectField(cancel(exID, maker, "sal"), "reason", "TOO_SHORT")
	e.expect(cancel(exID, scoped, "salah pilih customer"), 404, "NOT_FOUND")
	cx := cancel(exID, maker, "salah pilih customer")
	e.expect(cx, 200, "")
	if cx.data()["status"] != "CANCELLED" || cx.data()["effective_to"] != e.day(1) || cx.data()["end_reason"] != "salah pilih customer" {
		t.Fatalf("batalkan pengecualian: %s", cx.Raw)
	}
	if n := e.one(`SELECT count(*) FROM audit_logs WHERE action = 'excluded_customer.cancel' AND entity_id = $1`, exID); n != 1 {
		t.Fatalf("audit pembatalan: %d", n)
	}
	again := cancel(exID, maker, "salah pilih customer")
	e.expect(again, 409, "STATE_CONFLICT")
	if !strings.Contains(string(again.Raw), `"CANCELLED"`) {
		t.Fatalf("alasan pembatalan ulang: %s", again.Raw)
	}
	e.expect(e.do("POST", "/admin/excluded-customers/"+exID+"/end", maker, map[string]any{"effective_to": e.day(2),
		"reason": "bukan internal"}), 409, "STATE_CONFLICT")
	if n := len(e.do("GET", "/admin/excluded-customers?database_id="+e.dbPub("A")+"&status=SCHEDULED", maker, nil).list()); n != 0 {
		t.Fatalf("pengecualian batal masih Terjadwal: %d", n)
	}
	if n := len(e.do("GET", "/admin/excluded-customers?database_id="+e.dbPub("A")+"&status=CANCELLED", maker, nil).list()); n != 1 {
		t.Fatalf("daftar dibatalkan: %d", n)
	}
	// Periode yang dibatalkan bisa dipakai lagi, dan pengecualian yang sudah berlaku tidak bisa dibatalkan.
	r2 := e.do("POST", "/admin/excluded-customers", maker, body(e.day(1)))
	e.expect(r2, 201, "")
	e.setToday(e.base.AddDate(0, 0, 1))
	act := cancel(r2.data()["id"].(string), maker, "salah pilih customer")
	e.expect(act, 409, "STATE_CONFLICT")
	if !strings.Contains(string(act.Raw), `"ACTIVE"`) {
		t.Fatalf("alasan pembatalan yang berlaku: %s", act.Raw)
	}
	e.setToday(e.base)
	c := e.do("GET", "/admin/accurate-customers?database_id="+e.dbPub("A")+"&q=internal", maker, nil)
	if len(c.list()) != 1 || c.list()[0].(map[string]any)["id"] != float64(7001) {
		t.Fatalf("cari customer: %s", c.Raw)
	}
}

// AP-1–AP-4, AP-6: tab, urutan, dan hitungan daftar approval.
func TestApprovalTabs(t *testing.T) {
	e := newEnv(t)
	// Pengaju juga memegang izin checker: pengajuannya sendiri tetap tidak masuk Menunggu saya.
	makerID, maker := e.seedAdmin(checkerPerms)
	_, checker := e.seedAdmin(checkerPerms)
	id := e.activeProgram(maker, checker)
	r := e.do("POST", "/admin/programs/"+id+"/rule-versions", maker, map[string]any{"effective_from": e.day(5),
		"general_rupiah_per_point": "12", "reason": "naik dua persen"}, idem()...)
	e.expect(r, 202, "")
	apID := r.data()["id"].(string)

	tc := e.do("GET", "/admin/approvals?tab=TO_DECIDE&page_size=100", checker, nil)
	counts := tc.meta()["counts"].(map[string]any)
	found := false
	for _, x := range tc.list() {
		found = found || x.(map[string]any)["id"] == apID
	}
	if !found || counts["TO_DECIDE"].(float64) < 1 {
		t.Fatalf("TO_DECIDE checker: %s", tc.Raw)
	}
	mine := e.do("GET", "/admin/approvals?tab=TO_DECIDE", maker, nil)
	for _, x := range mine.list() {
		if x.(map[string]any)["id"] == apID {
			t.Fatal("pengajuan sendiri tidak boleh ada di Menunggu saya")
		}
	}
	if c := mine.meta()["counts"].(map[string]any); c["MINE_PENDING"] != float64(1) {
		t.Fatalf("MINE_PENDING maker %d: %s", makerID, mine.Raw)
	}
	e.expect(e.do("POST", "/admin/approvals/"+apID+"/cancel", maker, map[string]any{}), 200, "")
	h := e.do("GET", "/admin/approvals?tab=HISTORY&page_size=5", maker, nil)
	first := h.list()[0].(map[string]any)
	if first["id"] != apID || first["cancelled_by"] != "MAKER" {
		t.Fatalf("HISTORY terbaru diputuskan dulu: %s", h.Raw)
	}
	var raw []byte
	e.must(e.pool.QueryRow(e.ctx, `SELECT decision_diff FROM approval_requests WHERE public_id = $1`, apID).Scan(&raw))
	var diff []map[string]any
	e.must(json.Unmarshal(raw, &diff))
	if len(diff) == 0 {
		t.Fatal("AP-5: salinan perbandingan pembatalan kosong")
	}
	e.expect(e.do("GET", "/admin/approvals?tab=SEMUA", maker, nil), 422, "VALIDATION_FAILED")
}
