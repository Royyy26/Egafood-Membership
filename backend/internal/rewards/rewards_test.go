package rewards

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func ptrTime(t time.Time) *time.Time { return &t }

// Katalog M-15/M-16: draf, nonaktif, di luar periode, kategori reward nonaktif, dan kategori member lain tidak
// tampil; tautan langsung ke reward kategori lain menjawab NOT_FOR_CATEGORY (RR-1). Status ketersediaan per member.
func TestCatalog(t *testing.T) {
	e := newEnv(t)
	cat := e.category("Peralatan", true)
	off := e.category("Arsip", false)
	now := time.Now()
	cheap := e.reward(reward{name: "Celemek", points: 100, stock: 10, cat: &cat})
	low := e.reward(reward{name: "Panci", points: 300, stock: 2, cat: &cat})
	empty := e.reward(reward{name: "Wajan", points: 200, stock: 0, cat: &cat})
	dear := e.reward(reward{name: "Kompor", points: 5000, stock: 5, cat: &cat})
	agentOnly := e.reward(reward{name: "Etalase", points: 150, stock: 5, cat: &cat, targets: []string{"AGENT"}})
	draft := e.reward(reward{name: "Draf", points: 100, stock: 5, cat: &cat, status: "DRAFT"})
	e.reward(reward{name: "Nonaktif", points: 100, stock: 5, cat: &cat, status: "INACTIVE"})
	e.reward(reward{name: "Belum mulai", points: 100, stock: 5, cat: &cat, start: ptrTime(now.Add(time.Hour))})
	e.reward(reward{name: "Sudah lewat", points: 100, stock: 5, cat: &cat, end: ptrTime(now.Add(-time.Hour)),
		start: ptrTime(now.Add(-48 * time.Hour))})
	e.reward(reward{name: "Kategori arsip", points: 100, stock: 5, cat: &off})

	m := e.member("CUSTOMER", true)
	e.grant(m, 250, nil)

	r := e.do("GET", "/rewards/categories", m.token, nil)
	e.expect(r, 200, "")
	if strings.Contains(string(r.Raw), off.pub) || !strings.Contains(string(r.Raw), cat.pub) {
		t.Fatalf("kategori aktif saja: %s", r.Raw)
	}

	r = e.do("GET", "/rewards?category_id="+cat.pub, m.token, nil)
	e.expect(r, 200, "")
	got := map[string]map[string]any{}
	var order []string
	for _, x := range r.list() {
		v := x.(map[string]any)
		got[v["id"].(string)] = v
		order = append(order, v["id"].(string))
	}
	if len(got) != 4 {
		t.Fatalf("harap 4 reward (celemek, wajan, panci, kompor): %s", r.Raw)
	}
	if order[0] != cheap.pub || order[3] != dear.pub {
		t.Fatalf("urutan harap poin terkecil dulu: %v", order)
	}
	state := func(x reward) string { return got[x.pub]["availability"].(map[string]any)["state"].(string) }
	if state(cheap) != "AVAILABLE" || state(empty) != "OUT_OF_STOCK" || state(low) != "INSUFFICIENT_POINTS" {
		t.Fatalf("status: %s", r.Raw)
	}
	if num(got[low.pub]["availability"].(map[string]any)["shortfall_points"]) != 50 {
		t.Fatalf("kekurangan harap 50: %v", got[low.pub])
	}
	if got[low.pub]["stock_status"] != "LOW" || got[empty.pub]["stock_status"] != "OUT_OF_STOCK" ||
		got[cheap.pub]["stock_status"] != "IN_STOCK" {
		t.Fatalf("stock_status: %s", r.Raw)
	}
	if got[cheap.pub]["category"].(map[string]any)["id"] != cat.pub {
		t.Fatalf("kategori reward: %v", got[cheap.pub])
	}

	// Terjangkau saja.
	r = e.do("GET", "/rewards?affordable=true&category_id="+cat.pub, m.token, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 2 { // celemek 100, wajan 200
		t.Fatalf("terjangkau harap 2: %s", r.Raw)
	}
	// Kursor.
	r = e.do("GET", "/rewards?limit=3&category_id="+cat.pub, m.token, nil)
	e.expect(r, 200, "")
	next, _ := r.meta()["next_cursor"].(string)
	if len(r.list()) != 3 || next == "" {
		t.Fatalf("halaman 1: %s", r.Raw)
	}
	r = e.do("GET", "/rewards?limit=3&category_id="+cat.pub+"&cursor="+next, m.token, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 1 || r.list()[0].(map[string]any)["id"] != dear.pub || r.meta()["next_cursor"] != nil {
		t.Fatalf("halaman 2: %s", r.Raw)
	}
	e.expectField(e.do("GET", "/rewards?cursor=rusak", m.token, nil), "cursor", "INVALID")
	e.expectField(e.do("GET", "/rewards?category_id=bukan-uuid", m.token, nil), "category_id", "INVALID")

	// Detail: kategori member lain lewat tautan langsung; draf 404.
	r = e.do("GET", "/rewards/"+agentOnly.pub, m.token, nil)
	e.expect(r, 200, "")
	if r.data()["availability"].(map[string]any)["state"] != "NOT_FOR_CATEGORY" || r.data()["terms"] != "Syarat uji" {
		t.Fatalf("detail kategori lain: %s", r.Raw)
	}
	e.expect(e.do("GET", "/rewards/"+draft.pub, m.token, nil), 404, "NOT_FOUND")
	agent := e.member("AGENT", true)
	r = e.do("GET", "/rewards?category_id="+cat.pub, agent.token, nil)
	if !strings.Contains(string(r.Raw), agentOnly.pub) {
		t.Fatalf("agen harus melihat reward khusus agen: %s", r.Raw)
	}

	// Akun belum terverifikasi dan koreksi tertunda.
	unv := e.member("CUSTOMER", false)
	r = e.do("GET", "/rewards/"+cheap.pub, unv.token, nil)
	if r.data()["availability"].(map[string]any)["state"] != "ACCOUNT_NOT_VERIFIED" {
		t.Fatalf("belum terverifikasi: %s", r.Raw)
	}
	e.debt(m, 10)
	r = e.do("GET", "/rewards/"+cheap.pub, m.token, nil)
	if r.data()["availability"].(map[string]any)["state"] != "PENDING_CORRECTION" {
		t.Fatalf("koreksi tertunda: %s", r.Raw)
	}
}

// Tukar poin (Phase 1 §B8): semua penolakan, potong poin dan stok, ledger, lot FIFO, riwayat, outbox, idempotensi.
func TestRedeem(t *testing.T) {
	e := newEnv(t)
	x := e.reward(reward{name: "Celemek", points: 300, stock: 2})
	agentOnly := e.reward(reward{name: "Etalase", points: 100, stock: 5, targets: []string{"AGENT"}})
	inactive := e.reward(reward{name: "Nonaktif", points: 100, stock: 5, status: "INACTIVE"})
	empty := e.reward(reward{name: "Wajan", points: 100, stock: 0})
	m := e.member("CUSTOMER", true)
	soon := time.Now().Add(48 * time.Hour)
	lotSoon := e.grant(m, 200, &soon) // kedaluwarsa lebih dulu, dipakai dulu
	lotLate := e.grant(m, 400, nil)

	e.expectField(e.do("POST", "/rewards/redeem", m.token, map[string]any{"reward_id": x.pub, "expected_points": 300}),
		"Idempotency-Key", "INVALID")
	e.expectField(e.redeem(m, x, "", map[string]any{"shipping_address": map[string]any{"recipient_name": "B",
		"phone_e164": "0812", "address_line": "Jl"}}), "shipping_address.recipient_name", "LENGTH")
	r := e.redeem(m, x, "", map[string]any{"expected_points": 250})
	e.expect(r, 409, "PRICE_CHANGED")
	if num(r.detail("current_points")) != 300 {
		t.Fatalf("current_points: %s", r.Raw)
	}
	e.expect(e.redeem(m, agentOnly, "", nil), 409, "NOT_FOR_CATEGORY")
	e.expect(e.redeem(m, inactive, "", nil), 409, "REWARD_NOT_AVAILABLE")
	e.expect(e.redeem(m, empty, "", nil), 409, "OUT_OF_STOCK")
	unv := e.member("CUSTOMER", false)
	e.expect(e.redeem(unv, x, "", nil), 409, "ACCOUNT_NOT_VERIFIED")
	poor := e.member("CUSTOMER", true)
	e.grant(poor, 120, nil)
	r = e.redeem(poor, x, "", nil)
	e.expect(r, 409, "POINTS_INSUFFICIENT")
	if num(r.detail("shortfall_points")) != 180 {
		t.Fatalf("shortfall: %s", r.Raw)
	}
	e.expect(e.do("POST", "/rewards/redeem", m.token, map[string]any{"reward_id": "00000000-0000-4000-8000-000000000000",
		"expected_points": 1}, "Idempotency-Key", uniq("idem-key-uji-rdm-")), 404, "NOT_FOUND")
	// Format nomor belum diisi (I5-11).
	e.setSetting("redemption.number_format", "")
	e.expect(e.redeem(m, x, "", nil), 409, "SETTING_REQUIRED")
	e.setSetting("redemption.number_format", testSettings["redemption.number_format"])

	key := uniq("idem-key-uji-rdm-")
	r = e.redeem(m, x, key, nil)
	e.expect(r, 201, "")
	id := r.data()["id"].(string)
	if r.data()["status"] != "REQUESTED" || r.data()["can_cancel"] != true || num(r.data()["points_used"]) != 300 ||
		!strings.HasPrefix(r.data()["redemption_number"].(string), "UJIR-") {
		t.Fatalf("penukaran: %s", r.Raw)
	}
	if e.available(m) != 300 || e.stock(x) != 1 {
		t.Fatalf("saldo %d stok %d", e.available(m), e.stock(x))
	}
	// FIFO: lot yang kedaluwarsa lebih dulu habis, sisanya dari lot berikutnya.
	if e.one(`SELECT remaining_points FROM point_lots WHERE id = $1`, lotSoon) != 0 ||
		e.one(`SELECT remaining_points FROM point_lots WHERE id = $1`, lotLate) != 300 {
		t.Fatal("pemakaian lot bukan FIFO")
	}
	// Alamat dari profil (I5-7).
	if e.text(`SELECT shipping_address_snapshot->>'address_line' FROM redemptions WHERE public_id = $1`, id) != "Jl. Melati No. 5, Bandung" {
		t.Fatal("alamat profil tidak tersalin")
	}
	for sql, want := range map[string]int64{
		`SELECT count(*) FROM point_ledger l JOIN redemptions d ON d.id = l.redemption_id WHERE d.public_id = $1 AND l.entry_type = 'REDEMPTION' AND l.points = -300`:     1,
		`SELECT count(*) FROM reward_stock_movements s JOIN redemptions d ON d.id = s.redemption_id WHERE d.public_id = $1 AND s.reason = 'REDEMPTION' AND s.change = -1`: 1,
		`SELECT count(*) FROM redemption_status_history h JOIN redemptions d ON d.id = h.redemption_id WHERE d.public_id = $1 AND h.actor_type = 'MEMBER'`:                1,
		`SELECT count(*) FROM outbox_events o JOIN redemptions d ON d.id = o.aggregate_id WHERE d.public_id = $1 AND o.event_type = 'redemption.requested'`:               1,
		`SELECT count(*) FROM audit_logs WHERE entity_type = 'redemption' AND entity_id = $1 AND action = 'redemption.create'`:                                            1,
	} {
		if n := e.one(sql, id); n != want {
			t.Fatalf("%s: %d", sql, n)
		}
	}
	// Ulangan dengan kunci sama: penukaran yang sama, tanpa potongan kedua. Isi berbeda: 422.
	r = e.redeem(m, x, key, nil)
	e.expect(r, 201, "")
	if r.data()["id"] != id || e.available(m) != 300 {
		t.Fatalf("ulangan: %s", r.Raw)
	}
	e.expect(e.redeem(m, x, key, map[string]any{"expected_points": 999}), 422, "IDEMPOTENCY_KEY_REUSED")

	// Alamat lain untuk penukaran ini saja.
	r = e.redeem(m, x, "", map[string]any{"shipping_address": map[string]any{"recipient_name": "Siti Aminah",
		"phone_e164": "+6281234567890", "address_line": "Gudang Utama, Jl. Kenanga 9", "notes": "  "}})
	e.expect(r, 201, "")
	d := e.do("GET", "/rewards/redemptions/"+r.data()["id"].(string), m.token, nil)
	e.expect(d, 200, "")
	addr := d.data()["shipping_address"].(map[string]any)
	if addr["recipient_name"] != "Siti Aminah" || addr["notes"] != nil || len(d.data()["history"].([]any)) != 1 {
		t.Fatalf("detail: %s", d.Raw)
	}
	if e.stock(x) != 0 {
		t.Fatal("stok harap 0")
	}
	e.expect(e.redeem(m, x, "", nil), 409, "OUT_OF_STOCK")

	// Koreksi tertunda memblokir (I5-4).
	y := e.reward(reward{name: "Topi", points: 10, stock: 5})
	e.debt(m, 5)
	e.expect(e.redeem(m, y, "", nil), 409, "PENDING_CORRECTION")
	e.reconciled(m, poor)

	// Penukaran saya: kelompok, member lain tidak bisa melihat.
	l := e.do("GET", "/rewards/redemptions?group=ONGOING", m.token, nil)
	e.expect(l, 200, "")
	if len(l.list()) != 2 {
		t.Fatalf("berjalan harap 2: %s", l.Raw)
	}
	if _, ok := l.list()[0].(map[string]any)["history"]; ok {
		t.Fatal("daftar tidak membawa riwayat")
	}
	l = e.do("GET", "/rewards/redemptions?group=DONE", m.token, nil)
	if len(l.list()) != 0 {
		t.Fatalf("selesai harap 0: %s", l.Raw)
	}
	e.expectField(e.do("GET", "/rewards/redemptions?group=X", m.token, nil), "group", "INVALID")
	e.expect(e.do("GET", "/rewards/redemptions/"+id, poor.token, nil), 404, "NOT_FOUND")
}

// Batal oleh member hanya saat Diajukan (I5-5): poin dan stok kembali, lot dipulihkan.
func TestCancel(t *testing.T) {
	e := newEnv(t)
	x := e.reward(reward{name: "Celemek", points: 300, stock: 3})
	m := e.member("CUSTOMER", true)
	lot := e.grant(m, 500, nil)
	r := e.redeem(m, x, "", nil)
	e.expect(r, 201, "")
	id := r.data()["id"].(string)
	other := e.member("CUSTOMER", true)
	e.expect(e.do("POST", "/rewards/redemptions/"+id+"/cancel", other.token, nil), 404, "NOT_FOUND")

	r = e.do("POST", "/rewards/redemptions/"+id+"/cancel", m.token, nil)
	e.expect(r, 200, "")
	if r.data()["status"] != "CANCELLED" || r.data()["can_cancel"] != false {
		t.Fatalf("batal: %s", r.Raw)
	}
	if e.available(m) != 500 || e.stock(x) != 3 || e.one(`SELECT remaining_points FROM point_lots WHERE id = $1`, lot) != 500 {
		t.Fatalf("saldo %d stok %d", e.available(m), e.stock(x))
	}
	r = e.do("POST", "/rewards/redemptions/"+id+"/cancel", m.token, nil)
	e.expect(r, 409, "STATE_CONFLICT")
	d := e.do("GET", "/rewards/redemptions/"+id, m.token, nil)
	if num(d.data()["points_refunded"]) != 300 || len(d.data()["history"].([]any)) != 2 {
		t.Fatalf("detail batal: %s", d.Raw)
	}
	e.reconciled(m)

	// Setelah disetujui member tidak bisa membatalkan.
	_, tok := e.seedAdmin("Admin Penyetuju", allPerms)
	r = e.redeem(m, x, "", nil)
	id = r.data()["id"].(string)
	e.expect(e.do("POST", "/admin/redemptions/"+id+"/approve", tok, nil), 200, "")
	e.expect(e.do("POST", "/rewards/redemptions/"+id+"/cancel", m.token, nil), 409, "STATE_CONFLICT")
}

// A-05: antrean, penanda risiko, setujui massal, alur proses–kirim–selesai, tolak dengan dan tanpa stok kembali,
// konflik antar-admin, izin.
func TestAdminQueue(t *testing.T) {
	e := newEnv(t)
	_, tok := e.seedAdmin("Rina Admin", allPerms)
	_, viewer := e.seedAdmin("Lihat Saja", viewPerms)
	x := e.reward(reward{name: "Celemek", points: 100, stock: 20})
	big := e.reward(reward{name: "Kulkas", points: 1_000_000, stock: 20})
	scarce := e.reward(reward{name: "Panci", points: 100, stock: 4})
	m := e.member("CUSTOMER", true)
	e.grant(m, 2_000_000, nil)
	ids := map[string]string{}
	for _, k := range []string{"a", "b", "c"} {
		r := e.redeem(m, x, "", nil)
		e.expect(r, 201, "")
		ids[k] = r.data()["id"].(string)
	}
	r := e.redeem(m, big, "", nil)
	ids["big"] = r.data()["id"].(string)
	r = e.redeem(m, scarce, "", nil) // stok tersisa 3 → stok rendah
	ids["low"] = r.data()["id"].(string)

	q := "/admin/redemptions?q=" + strings.ReplaceAll(e.tag, " ", "+")
	e.expect(e.do("GET", q, "", nil), 401, "")
	l := e.do("GET", q+"&status=REQUESTED", viewer, nil)
	e.expect(l, 200, "")
	if len(l.list()) != 5 || num(l.meta()["total"]) != 5 || num(l.meta()["counts_by_status"].(map[string]any)["REQUESTED"]) != 5 {
		t.Fatalf("antrean: %s", l.Raw)
	}
	if l.list()[0].(map[string]any)["id"] != ids["a"] { // RX-1 terlama dulu
		t.Fatalf("urutan Diajukan harap terlama dulu: %s", l.Raw)
	}
	flags := map[string]string{}
	for _, v := range l.list() {
		o := v.(map[string]any)
		f := []string{}
		for _, s := range o["risk_flags"].([]any) {
			f = append(f, s.(string))
		}
		flags[o["id"].(string)] = strings.Join(f, ",")
		if o["member"].(map[string]any)["name"] != "Budi Santoso" {
			t.Fatalf("member: %v", o)
		}
	}
	if flags[ids["big"]] != "HIGH_VALUE" || flags[ids["low"]] != "LOW_STOCK" || flags[ids["a"]] != "" {
		t.Fatalf("penanda risiko: %v", flags)
	}
	l = e.do("GET", q+"&has_risk=true", viewer, nil)
	if len(l.list()) != 2 {
		t.Fatalf("Ada catatan risiko harap 2: %s", l.Raw)
	}
	e.expectField(e.do("GET", q+"&status=X", viewer, nil), "status", "INVALID")
	// Izin lihat saja tidak bisa menyetujui.
	e.expect(e.do("POST", "/admin/redemptions/"+ids["a"]+"/approve", viewer, nil), 403, "")

	// Setujui massal: berisiko tidak ikut, yang sudah disetujui → STATUS_CHANGED, tidak dikenal → NOT_FOUND.
	e.expect(e.do("POST", "/admin/redemptions/"+ids["c"]+"/approve", tok, nil), 200, "")
	missing := "00000000-0000-4000-8000-000000000001"
	r = e.do("POST", "/admin/redemptions/approve-batch", tok, map[string]any{"redemption_ids": []string{ids["a"], ids["b"],
		ids["c"], ids["big"], ids["low"], missing}})
	e.expect(r, 200, "")
	if len(r.data()["approved"].([]any)) != 2 {
		t.Fatalf("massal: %s", r.Raw)
	}
	reasons := map[string]string{}
	for _, s := range r.data()["skipped"].([]any) {
		o := s.(map[string]any)
		reasons[o["redemption_id"].(string)] = o["reason"].(string)
	}
	if reasons[ids["c"]] != "STATUS_CHANGED" || reasons[ids["big"]] != "HAS_RISK" || reasons[ids["low"]] != "HAS_RISK" ||
		reasons[missing] != "NOT_FOUND" {
		t.Fatalf("dilewati: %v", reasons)
	}
	e.expectField(e.do("POST", "/admin/redemptions/approve-batch", tok, map[string]any{"redemption_ids": []string{}}),
		"redemption_ids", "LENGTH")
	// Berisiko tetap bisa disetujui satu per satu (RX-2).
	e.expect(e.do("POST", "/admin/redemptions/"+ids["big"]+"/approve", tok, nil), 200, "")

	// Konflik antar-admin: sudah disetujui → STATE_CONFLICT dengan siapa dan kapan (A-05.13).
	r = e.do("POST", "/admin/redemptions/"+ids["a"]+"/approve", tok, nil)
	e.expect(r, 409, "STATE_CONFLICT")
	if r.detail("status") != "APPROVED" || r.detail("changed_by") != "Rina Admin" || r.detail("changed_at") == nil {
		t.Fatalf("konflik: %s", r.Raw)
	}

	// Proses → kirim → selesai. Kirim dari Disetujui ditolak.
	e.expect(e.do("POST", "/admin/redemptions/"+ids["a"]+"/ship", tok, map[string]any{"courier": "JNE",
		"tracking_number": "JNE123"}), 409, "STATE_CONFLICT")
	e.expect(e.do("POST", "/admin/redemptions/"+ids["a"]+"/process", tok, nil), 200, "")
	e.expectField(e.do("POST", "/admin/redemptions/"+ids["a"]+"/ship", tok, map[string]any{"courier": " ",
		"tracking_number": "JNE123"}), "courier", "LENGTH")
	r = e.do("POST", "/admin/redemptions/"+ids["a"]+"/ship", tok, map[string]any{"courier": "JNE", "tracking_number": "JNE123"})
	e.expect(r, 200, "")
	if r.data()["status"] != "SHIPPED" || r.data()["courier"] != "JNE" || r.data()["tracking_number"] != "JNE123" {
		t.Fatalf("kirim: %s", r.Raw)
	}
	// Tidak bisa ditolak setelah diproses (PRD).
	e.expect(e.do("POST", "/admin/redemptions/"+ids["a"]+"/reject", tok, map[string]any{"reason_code": "STOK_FISIK_HABIS",
		"restock": true}), 409, "STATE_CONFLICT")
	r = e.do("POST", "/admin/redemptions/"+ids["a"]+"/complete", tok, nil)
	e.expect(r, 200, "")
	h := r.data()["history"].([]any)
	if r.data()["status"] != "COMPLETED" || len(h) != 5 || h[1].(map[string]any)["actor_name"] != "Rina Admin" ||
		h[0].(map[string]any)["actor_name"] != "Budi Santoso" {
		t.Fatalf("selesai: %s", r.Raw)
	}
	md := e.do("GET", "/rewards/redemptions/"+ids["a"], m.token, nil)
	if md.data()["tracking_number"] != "JNE123" || md.data()["status"] != "COMPLETED" {
		t.Fatalf("detail member: %s", md.Raw)
	}

	// Tolak: alasan wajib, catatan wajib untuk "Lainnya", stok kembali hanya bila dipilih (RX-4).
	before := e.available(m)
	stockBefore := e.stock(x)
	e.expectField(e.do("POST", "/admin/redemptions/"+ids["b"]+"/reject", tok, map[string]any{"reason_code": "STOK_FISIK_HABIS"}),
		"restock", "REQUIRED")
	e.expectField(e.do("POST", "/admin/redemptions/"+ids["b"]+"/reject", tok, map[string]any{"reason_code": "TIDAK_ADA",
		"restock": true}), "reason_code", "INVALID")
	e.expectField(e.do("POST", "/admin/redemptions/"+ids["b"]+"/reject", tok, map[string]any{"reason_code": "LAINNYA",
		"note": "ok", "restock": true}), "note", "REQUIRED")
	r = e.do("POST", "/admin/redemptions/"+ids["b"]+"/reject", tok, map[string]any{"reason_code": "STOK_FISIK_HABIS",
		"restock": false})
	e.expect(r, 200, "")
	if r.data()["status"] != "REJECTED" || r.data()["rejected_restock"] != false || r.data()["rejected_reason_label"] != "Stok fisik habis" {
		t.Fatalf("tolak: %s", r.Raw)
	}
	if e.available(m) != before+100 || e.stock(x) != stockBefore {
		t.Fatalf("tolak tanpa stok: saldo %d stok %d", e.available(m), e.stock(x))
	}
	r = e.do("POST", "/admin/redemptions/"+ids["low"]+"/reject", tok, map[string]any{"reason_code": "LAINNYA",
		"note": "Alamat tidak terjangkau kurir", "restock": true})
	e.expect(r, 200, "")
	if e.stock(scarce) != 4 {
		t.Fatalf("tolak dengan stok: stok %d", e.stock(scarce))
	}
	md = e.do("GET", "/rewards/redemptions/"+ids["low"], m.token, nil)
	if md.data()["rejected_reason_label"] != "Lainnya" || num(md.data()["points_refunded"]) != 100 {
		t.Fatalf("detail member ditolak: %s", md.Raw)
	}
	if e.one(`SELECT count(*) FROM outbox_events o JOIN redemptions d ON d.id = o.aggregate_id
		WHERE d.public_id = $1 AND o.event_type = 'redemption.rejected'`, ids["low"]) != 1 {
		t.Fatal("outbox redemption.rejected")
	}
	// Ditolak tidak bisa ditolak lagi.
	e.expect(e.do("POST", "/admin/redemptions/"+ids["low"]+"/reject", tok, map[string]any{"reason_code": "STOK_FISIK_HABIS",
		"restock": true}), 409, "STATE_CONFLICT")
	e.expect(e.do("GET", "/admin/redemptions/"+missing, viewer, nil), 404, "NOT_FOUND")
	d := e.do("GET", "/admin/redemptions/"+ids["c"], viewer, nil)
	e.expect(d, 200, "")
	if num(d.data()["reward_stock"]) != stockBefore || d.data()["shipping_address"] == nil {
		t.Fatalf("detail admin: %s", d.Raw)
	}
	e.reconciled(m)
}

// Pengembalian dari lot yang sudah kedaluwarsa menjadi lot baru dengan masa tenggang (I5-6, OBD-32).
func TestRefundFromExpiredLot(t *testing.T) {
	e := newEnv(t)
	_, tok := e.seedAdmin("Admin Tolak", allPerms)
	x := e.reward(reward{name: "Celemek", points: 300, stock: 5})
	m := e.member("CUSTOMER", true)
	now := time.Now()
	exp := now.Add(24 * time.Hour)
	expiring := e.grant(m, 200, &exp)
	e.grant(m, 400, nil)
	e.setNow(now)
	r := e.redeem(m, x, "", nil)
	e.expect(r, 201, "")
	id := r.data()["id"].(string)

	// Dua hari kemudian lot pertama (sudah habis dipakai) lewat masa berlaku.
	later := now.Add(48 * time.Hour)
	e.setNow(later)
	e.setSetting("redemption.refund_grace_days", "")
	r = e.do("POST", "/admin/redemptions/"+id+"/reject", tok, map[string]any{"reason_code": "STOK_FISIK_HABIS", "restock": true})
	e.expect(r, 409, "SETTING_REQUIRED")
	if r.detail("key") != "redemption.refund_grace_days" || e.available(m) != 300 {
		t.Fatalf("tanpa tenggang: %s", r.Raw)
	}
	e.setSetting("redemption.refund_grace_days", "30")
	e.expect(e.do("POST", "/admin/redemptions/"+id+"/reject", tok, map[string]any{"reason_code": "STOK_FISIK_HABIS",
		"restock": true}), 200, "")
	if e.available(m) != 600 {
		t.Fatalf("saldo harap 600, dapat %d", e.available(m))
	}
	if e.one(`SELECT remaining_points FROM point_lots WHERE id = $1`, expiring) != 0 {
		t.Fatal("lot kedaluwarsa tidak boleh dipulihkan")
	}
	var days int64
	e.must(e.pool.QueryRow(e.ctx, `SELECT round(extract(epoch FROM l.expires_at - $2::timestamptz) / 86400)::bigint
		FROM point_lots l JOIN point_ledger g ON g.id = l.source_ledger_id JOIN redemptions d ON d.id = g.redemption_id
		WHERE d.public_id = $1 AND g.entry_type = 'REDEMPTION_REVERSAL' AND l.original_points = 200`, id, later).Scan(&days))
	if days != 30 {
		t.Fatalf("lot tenggang harap 30 hari, dapat %d", days)
	}
	e.reconciled(m)
}

// EC-RD1: dua member berebut stok terakhir. EC-RD2: satu member mengirim dua penukaran sekaligus dengan poin untuk
// satu saja. Kirim ganda dengan kunci sama: satu penukaran.
func TestConcurrentRedeem(t *testing.T) {
	e := newEnv(t)
	last := e.reward(reward{name: "Stok terakhir", points: 100, stock: 1})
	members := []member{}
	for i := 0; i < 4; i++ {
		m := e.member("CUSTOMER", true)
		e.grant(m, 500, nil)
		members = append(members, m)
	}
	codes := make([]string, len(members))
	var wg sync.WaitGroup
	for i, m := range members {
		wg.Add(1)
		go func(i int, m member) {
			defer wg.Done()
			r := e.redeem(m, last, "", nil)
			codes[i] = r.code()
			if r.Status == 201 {
				codes[i] = "OK"
			}
		}(i, m)
	}
	wg.Wait()
	ok, out := 0, 0
	for _, c := range codes {
		switch c {
		case "OK":
			ok++
		case "OUT_OF_STOCK":
			out++
		}
	}
	if ok != 1 || out != 3 || e.stock(last) != 0 {
		t.Fatalf("stok terakhir: %v, stok %d", codes, e.stock(last))
	}

	a := e.reward(reward{name: "A", points: 400, stock: 5})
	b := e.reward(reward{name: "B", points: 400, stock: 5})
	m := e.member("CUSTOMER", true)
	e.grant(m, 500, nil)
	res := make([]resp, 2)
	wg.Add(2)
	go func() { defer wg.Done(); res[0] = e.redeem(m, a, "", nil) }()
	go func() { defer wg.Done(); res[1] = e.redeem(m, b, "", nil) }()
	wg.Wait()
	if !((res[0].Status == 201 && res[1].code() == "POINTS_INSUFFICIENT") ||
		(res[1].Status == 201 && res[0].code() == "POINTS_INSUFFICIENT")) || e.available(m) != 100 {
		t.Fatalf("poin untuk satu: %s / %s", res[0].Raw, res[1].Raw)
	}

	twin := e.member("CUSTOMER", true)
	e.grant(twin, 1000, nil)
	key := uniq("idem-key-uji-rdm-")
	wg.Add(2)
	go func() { defer wg.Done(); res[0] = e.redeem(twin, a, key, nil) }()
	go func() { defer wg.Done(); res[1] = e.redeem(twin, a, key, nil) }()
	wg.Wait()
	if res[0].Status != 201 || res[1].Status != 201 || res[0].data()["id"] != res[1].data()["id"] || e.available(twin) != 600 {
		t.Fatalf("kirim ganda: %s / %s", res[0].Raw, res[1].Raw)
	}
	e.reconciled(append(members, m, twin)...)
}
