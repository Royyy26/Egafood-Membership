package mapping

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func strPtr(s string) *string { return &s }

// Jalur A (M-07a): kandidat dari HP; cocok dan aman → terhubung otomatis, akun VERIFIED, klaim diantrekan.
// Customer disuspend → antre verifikasi admin.
func TestLinkByPhone(t *testing.T) {
	e := newEnv(t)
	e.database("A", "ACTIVE")
	m := e.member()
	c1 := e.customer("A", cust{name: "Toko Makmur Jaya", mobile: &m.phone})
	e.customer("A", cust{name: "Warung Sentosa", wa: &m.phone, suspended: true})
	e.customer("A", cust{name: "Toko Lain", mobile: strPtr(newPhone())})

	r := e.do("POST", "/membership/link-customer/phone-candidates", m.token, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 2 {
		t.Fatalf("harap 2 kandidat: %s", r.Raw)
	}
	if strings.Contains(string(r.Raw), c1.no) || strings.Contains(string(r.Raw), "Makmur") {
		t.Fatalf("data customer tidak disamarkan: %s", r.Raw)
	}
	ids := []string{}
	for _, c := range r.list() {
		ids = append(ids, c.(map[string]any)["candidate_id"].(string))
	}
	// Kandidat milik member lain tidak bisa dipakai.
	other := e.member()
	e.expectField(e.do("POST", "/membership/link-customer/phone", other.token, map[string]any{"candidate_ids": ids[:1]}),
		"candidate_ids.0", "INVALID")

	r = e.do("POST", "/membership/link-customer/phone", m.token, map[string]any{"candidate_ids": ids})
	e.expect(r, 200, "")
	results := map[string]string{}
	var linkedID string
	for _, x := range r.list() {
		lr := x.(map[string]any)
		link := lr["link"].(map[string]any)
		results[lr["result"].(string)] = link["customer_name"].(string)
		if lr["result"] == "LINKED" {
			linkedID = link["id"].(string)
		}
	}
	// Nama asli tampil setelah terhubung; sebelum itu disamarkan.
	if results["LINKED"] != "Toko Makmur Jaya" || results["PENDING"] != "Warung S•••sa" {
		t.Fatalf("hasil %v", results)
	}
	if e.accountStatus(m) != "VERIFIED" {
		t.Fatalf("akun harap VERIFIED, dapat %s", e.accountStatus(m))
	}
	if e.reassignJobs(linkedID, "CLAIM") != 1 {
		t.Fatal("mapping.reassign CLAIM tidak diantrekan")
	}
	if e.text(`SELECT match_method FROM membership_customer_mappings WHERE public_id = $1`, linkedID) != "AUTO_PHONE" {
		t.Fatal("match_method harap AUTO_PHONE")
	}
	// Pengajuan ulang: kandidat yang sudah dipegang tidak muncul lagi.
	r = e.do("POST", "/membership/link-customer/phone-candidates", m.token, nil)
	e.expect(r, 200, "")
	if len(r.list()) != 0 {
		t.Fatalf("kandidat yang sudah dipegang muncul lagi: %s", r.Raw)
	}
	l := e.do("GET", "/membership/customer-mapping", m.token, nil)
	e.expect(l, 200, "")
	if len(l.list()) != 2 {
		t.Fatalf("harap 2 mapping: %s", l.Raw)
	}
	e.expect(e.do("GET", "/membership/customer-mapping/"+linkedID, other.token, nil), 404, "NOT_FOUND")
	e.expect(e.do("GET", "/membership/customer-mapping/"+linkedID, m.token, nil), 200, "")
}

// Hubungkan otomatis tidak berlaku bila dimatikan, HP dipakai banyak customer, atau klaim melewati ambang (RM-2).
func TestAutoLinkGuards(t *testing.T) {
	e := newEnv(t)
	e.database("A", "ACTIVE")
	e.program("A")
	linkOne := func(m member) string {
		r := e.do("POST", "/membership/link-customer/phone-candidates", m.token, nil)
		e.expect(r, 200, "")
		ids := []string{}
		for _, c := range r.list() {
			ids = append(ids, c.(map[string]any)["candidate_id"].(string))
		}
		r = e.do("POST", "/membership/link-customer/phone", m.token, map[string]any{"candidate_ids": ids})
		e.expect(r, 200, "")
		return r.list()[0].(map[string]any)["result"].(string)
	}
	// Ambang: 10% × 2 × 10.000 = 2.000 poin > 1.000.
	m1 := e.member()
	c := e.customer("A", cust{mobile: &m1.phone})
	e.deliveryOrder("A", c.id, 2)
	if got := linkOne(m1); got != "PENDING" {
		t.Fatalf("di atas ambang harap PENDING, dapat %s", got)
	}
	if e.accountStatus(m1) != "PENDING_VERIFICATION" {
		t.Fatalf("akun harap PENDING_VERIFICATION, dapat %s", e.accountStatus(m1))
	}
	// Dimatikan.
	e.setSetting("mapping.auto_link_enabled", "false")
	m2 := e.member()
	e.customer("A", cust{mobile: &m2.phone})
	if got := linkOne(m2); got != "PENDING" {
		t.Fatalf("auto-link mati harap PENDING, dapat %s", got)
	}
	e.setSetting("mapping.auto_link_enabled", "true")
	// HP dipakai lebih dari 3 customer.
	m3 := e.member()
	for range 4 {
		e.customer("A", cust{mobile: &m3.phone})
	}
	r := e.do("POST", "/membership/link-customer/phone-candidates", m3.token, nil)
	ids := []string{}
	for _, c := range r.list() {
		ids = append(ids, c.(map[string]any)["candidate_id"].(string))
	}
	r = e.do("POST", "/membership/link-customer/phone", m3.token, map[string]any{"candidate_ids": ids})
	e.expect(r, 200, "")
	for _, x := range r.list() {
		if x.(map[string]any)["result"] != "PENDING" {
			t.Fatalf("HP bersama harap PENDING: %s", r.Raw)
		}
	}
}

// V3-3 (dokumen 48 §8): jalur No. Pelanggan, ajukan manual, dan daftar perusahaan sudah dihapus.
func TestRemovedLinkPaths(t *testing.T) {
	e := newEnv(t)
	e.database("A", "ACTIVE")
	m := e.member()
	for _, c := range []struct{ method, path string }{
		{"POST", "/membership/link-customer"},
		{"POST", "/membership/customer-mapping/manual-request"},
		{"GET", "/membership/companies"},
	} {
		r := e.do(c.method, c.path, m.token, map[string]any{"customer_no": "X-1"})
		if r.Status != 404 && r.Status != 405 {
			t.Fatalf("%s %s masih tersedia: %d %s", c.method, c.path, r.Status, r.Raw)
		}
	}
}

func TestLookupRateLimit(t *testing.T) {
	e := newEnv(t)
	e.database("A", "ACTIVE")
	e.setSetting("mapping.lookup_max_per_hour", "2")
	m := e.member()
	e.expect(e.do("POST", "/membership/link-customer/phone-candidates", m.token, nil), 200, "")
	e.expect(e.do("POST", "/membership/link-customer/phone-candidates", m.token, nil), 200, "")
	e.expect(e.do("POST", "/membership/link-customer/phone-candidates", m.token, nil), 429, "RATE_LIMITED")
	e.expect(e.do("POST", "/membership/link-customer/phone-candidates", e.member().token, nil), 200, "")
}

// Pengajuan HP yang menunggu verifikasi, antrean admin, data scope, minta dokumen, bukti foto, kirim dokumen, tolak.
func TestManualRequestAndAdminReview(t *testing.T) {
	e := newEnv(t)
	e.database("A", "ACTIVE")
	e.database("B", "ACTIVE")
	m := e.member()
	c := e.customer("A", cust{name: "Toko Makmur Jaya"})

	// Unggah: tipe dan ukuran harus sama dengan tiket; URL sekali pakai.
	e.expectField(e.do("POST", "/uploads/mapping-evidence", m.token, map[string]any{"content_type": "image/gif", "size_bytes": 10}),
		"content_type", "INVALID")
	body := pngBytes()
	tk := e.do("POST", "/uploads/mapping-evidence", m.token, map[string]any{"content_type": "image/png", "size_bytes": len(body)})
	e.expect(tk, 201, "")
	url := tk.data()["upload_url"].(string)
	if st, _ := e.raw("PUT", url, "image/png", body[:50]); st != 422 {
		t.Fatalf("ukuran berbeda harap 422, dapat %d", st)
	}
	if st, _ := e.raw("PUT", url, "image/png", bytes.Repeat([]byte("a"), len(body))); st != 422 {
		t.Fatalf("bukan gambar harap 422, dapat %d", st)
	}
	if st, _ := e.raw("PUT", strings.Replace(url, "sig=", "sig=0", 1), "image/png", body); st != 404 {
		t.Fatalf("tanda tangan salah harap 404, dapat %d", st)
	}
	if st, _ := e.raw("PUT", url, "image/png", body); st != 204 {
		t.Fatalf("unggah harap 204, dapat %d", st)
	}
	if st, _ := e.raw("PUT", url, "image/png", body); st != 409 {
		t.Fatalf("unggah ulang harap 409, dapat %d", st)
	}
	up := tk.data()["upload_id"].(string)

	link := map[string]any{"id": e.pendingLink(m, "A", c)}
	if e.mappingStatus(link["id"].(string)) != "PENDING_VERIFICATION" {
		t.Fatal("pengajuan HP harap PENDING_VERIFICATION")
	}
	var r resp

	// Admin: antrean, data scope, detail.
	_, tokA := e.seedAdmin(makerPerms, "A")
	_, tokB := e.seedAdmin(makerPerms, "B")
	q := e.do("GET", "/admin/customer-mappings?database_id="+e.dbPub("A"), tokA, nil)
	e.expect(q, 200, "")
	found := false
	for _, x := range q.list() {
		found = found || x.(map[string]any)["id"] == link["id"]
	}
	if !found {
		t.Fatalf("pengajuan tidak ada di antrean: %s", q.Raw)
	}
	e.expect(e.do("GET", "/admin/customer-mappings?database_id="+e.dbPub("A"), tokB, nil), 404, "NOT_FOUND")
	e.expect(e.do("GET", "/admin/customer-mappings/"+link["id"].(string), tokB, nil), 404, "NOT_FOUND")
	e.expect(e.do("GET", "/admin/customer-mappings?status=SALAH", tokA, nil), 422, "VALIDATION_FAILED")
	d := e.do("GET", "/admin/customer-mappings/"+link["id"].(string), tokA, nil)
	e.expect(d, 200, "")
	dd := d.data()
	checks := map[string]string{}
	for _, x := range dd["checks"].([]any) {
		c := x.(map[string]any)
		checks[c["code"].(string)] = c["result"].(string)
	}
	if checks["PHONE_MATCH"] != "PASS" || checks["NAME_SIMILARITY"] != "PASS" || checks["CUSTOMER_EXCLUDED"] != "PASS" {
		t.Fatalf("pemeriksaan: %v", checks)
	}
	if strings.Contains(string(d.Raw), m.phone) {
		t.Fatal("HP member tidak disamarkan di detail")
	}

	// Minta dokumen → member melihat pesan → kirim dokumen → kembali ke antrean (ronde 2).
	id := link["id"].(string)
	e.expectField(e.do("POST", "/admin/customer-mappings/"+id+"/request-documents", tokA, map[string]any{"message": "ab"}),
		"message", "LENGTH")
	r = e.do("POST", "/admin/customer-mappings/"+id+"/request-documents", tokA, map[string]any{"message": "Mohon foto papan nama toko"})
	e.expect(r, 200, "")
	if r.data()["status"] != "WAITING_MEMBER_DOCUMENT" || r.data()["document_request_message"] != "Mohon foto papan nama toko" {
		t.Fatalf("minta dokumen: %s", r.Raw)
	}
	ml := e.do("GET", "/membership/customer-mapping/"+id, m.token, nil)
	e.expect(ml, 200, "")
	if dr, _ := ml.data()["document_request"].(map[string]any); dr == nil || dr["message"] != "Mohon foto papan nama toko" {
		t.Fatalf("member tidak melihat permintaan dokumen: %s", ml.Raw)
	}
	e.expect(e.do("POST", "/admin/customer-mappings/"+id+"/approve", tokA, map[string]any{}, idem()...), 409, "STATE_CONFLICT")
	up2 := up
	r = e.do("POST", "/membership/customer-mapping/"+id+"/documents", m.token, map[string]any{"upload_ids": []string{up2}})
	e.expect(r, 200, "")
	if e.mappingStatus(id) != "PENDING_VERIFICATION" ||
		e.one(`SELECT max(submission_round) FROM mapping_evidence me JOIN membership_customer_mappings x ON x.id = me.mapping_id
			WHERE x.public_id = $1`, id) != 2 {
		t.Fatal("kirim dokumen tidak kembali ke antrean ronde 2")
	}
	// Bukti: URL lihat berumur pendek; setiap akses tercatat; admin di luar cakupan tidak bisa melihat.
	d = e.do("GET", "/admin/customer-mappings/"+id, tokA, nil)
	evs := d.data()["evidence"].([]any)
	if len(evs) != 1 {
		t.Fatalf("bukti dokumen: %s", d.Raw)
	}
	evID := evs[0].(map[string]any)["id"].(string)
	e.expect(e.do("GET", "/admin/mapping-evidence/"+evID+"/url", tokB, nil), 404, "NOT_FOUND")
	u := e.do("GET", "/admin/mapping-evidence/"+evID+"/url", tokA, nil)
	e.expect(u, 200, "")
	st, img := e.raw("GET", u.data()["url"].(string), "", nil)
	if st != 200 || !bytes.Equal(img, body) {
		t.Fatalf("lihat bukti: %d", st)
	}
	if e.one(`SELECT count(*) FROM audit_logs WHERE action = 'mapping_evidence.view' AND entity_id = $1`, id) != 1 {
		t.Fatal("akses bukti tidak tercatat")
	}
	// Tiket yang sudah terpakai ditandai consumed_at (tidak bisa dipakai lagi: pencarian tiket mensyaratkan consumed_at IS NULL).
	if e.one(`SELECT count(*) FROM upload_tickets WHERE public_id = $1 AND consumed_at IS NOT NULL AND mapping_evidence_id IS NOT NULL`, up) != 1 {
		t.Fatal("tiket bukti tidak ditandai terpakai")
	}
	// HD-13: kiriman ulang dengan upload_ids yang sama dijawab 200 tanpa menulis apa pun; foto lain tetap 409.
	evBefore := e.one(`SELECT count(*) FROM mapping_evidence me JOIN membership_customer_mappings x ON x.id = me.mapping_id
		WHERE x.public_id = $1`, id)
	histBefore := e.one(`SELECT count(*) FROM mapping_history h JOIN membership_customer_mappings x ON x.id = h.mapping_id
		WHERE x.public_id = $1`, id)
	r = e.do("POST", "/membership/customer-mapping/"+id+"/documents", m.token, map[string]any{"upload_ids": []string{up2}})
	e.expect(r, 200, "")
	if r.data()["status"] != "PENDING_VERIFICATION" ||
		e.one(`SELECT count(*) FROM mapping_evidence me JOIN membership_customer_mappings x ON x.id = me.mapping_id
			WHERE x.public_id = $1`, id) != evBefore ||
		e.one(`SELECT count(*) FROM mapping_history h JOIN membership_customer_mappings x ON x.id = h.mapping_id
			WHERE x.public_id = $1`, id) != histBefore {
		t.Fatalf("kiriman ulang menulis data atau status salah: %s", r.Raw)
	}
	e.expect(e.do("POST", "/membership/customer-mapping/"+id+"/documents", m.token, map[string]any{"upload_ids": []string{e.upload(m)}}),
		409, "STATE_CONFLICT")
	e.expect(e.do("POST", "/membership/customer-mapping/"+id+"/documents", m.token, map[string]any{"upload_ids": []string{up2, e.upload(m)}}),
		409, "STATE_CONFLICT")

	// Tolak: kode wajib dari daftar; "Lainnya" wajib catatan. Member hanya melihat label alasan.
	e.expectField(e.do("POST", "/admin/customer-mappings/"+id+"/reject", tokA, map[string]any{"reason_code": "TIDAK_ADA"}),
		"reason_code", "INVALID")
	e.expectField(e.do("POST", "/admin/customer-mappings/"+id+"/reject", tokA, map[string]any{"reason_code": "LAINNYA"}),
		"note", "REQUIRED")
	r = e.do("POST", "/admin/customer-mappings/"+id+"/reject", tokA, map[string]any{"reason_code": "DATA_TIDAK_COCOK",
		"note": "catatan internal admin"})
	e.expect(r, 200, "")
	ml = e.do("GET", "/membership/customer-mapping/"+id, m.token, nil)
	if ml.data()["status"] != "REJECTED" || ml.data()["rejected_reason_label"] != "Data tidak cocok" ||
		strings.Contains(string(ml.Raw), "catatan internal") {
		t.Fatalf("member melihat penolakan: %s", ml.Raw)
	}
	e.expect(e.do("POST", "/admin/customer-mappings/"+id+"/reject", tokA, map[string]any{"reason_code": "DATA_TIDAK_COCOK"}),
		409, "STATE_CONFLICT")
	// Notifikasi status akun pelanggan (I-6a): dokumen diminta dan ditolak, masing-masing satu event outbox.
	for _, ev := range []string{"customer_link.document_requested", "customer_link.rejected"} {
		if n := e.one(`SELECT count(*) FROM outbox_events o JOIN membership_customer_mappings x ON x.id = o.aggregate_id
			WHERE o.aggregate_type = 'customer_mapping' AND o.event_type = $1 AND x.public_id = $2`, ev, id); n != 1 {
			t.Fatalf("event %s: %d", ev, n)
		}
	}
	// Setelah ditolak, customer bisa diajukan lagi.
	if again := e.pendingLink(m, "A", c); again == id {
		t.Fatal("pengajuan ulang setelah ditolak memakai mapping lama")
	}
}

// Setujui di bawah ambang → LINKED langsung; di atas ambang → pengajuan checker (RM-2), maker ≠ checker,
// penolakan checker mengembalikan catatan ke riwayat (I4-6), lalu klaim memindahkan poin.
func TestApproveThresholdMakerChecker(t *testing.T) {
	e := newEnv(t)
	e.database("A", "ACTIVE")
	e.program("A")
	makerID, maker := e.seedAdmin(makerPerms, "A")
	_, checker := e.seedAdmin(checkerPerms, "A")
	_ = makerID

	// Di bawah ambang.
	m1 := e.member()
	small := e.customer("A", cust{})
	id1 := e.pendingLink(m1, "A", small)
	var r resp
	e.expect(e.do("POST", "/admin/customer-mappings/"+id1+"/approve", e.mustToken(nil), map[string]any{}, idem()...), 403, "")
	r = e.do("POST", "/admin/customer-mappings/"+id1+"/approve", maker, map[string]any{"note": "sesuai papan nama"}, idem()...)
	e.expect(r, 200, "")
	if r.data()["status"] != "LINKED" || e.accountStatus(m1) != "VERIFIED" || e.reassignJobs(id1, "CLAIM") != 1 {
		t.Fatalf("setujui di bawah ambang: %s", r.Raw)
	}
	if e.one(`SELECT count(*) FROM outbox_events o JOIN membership_customer_mappings x ON x.id = o.aggregate_id
		WHERE o.event_type = 'customer_link.linked' AND x.public_id::text = $1 AND o.payload->>'mapping_id' = $1`, id1) != 1 {
		t.Fatal("event customer_link.linked tidak tercatat")
	}
	if e.text(`SELECT match_method FROM membership_customer_mappings WHERE public_id = $1`, id1) != "AUTO_PHONE" {
		t.Fatal("match_method berubah")
	}

	// Di atas ambang: 10% × 3 × 10.000 = 3.000 poin.
	m2 := e.member()
	big := e.customer("A", cust{})
	doID := e.deliveryOrder("A", big.id, 3)
	id2 := e.pendingLink(m2, "A", big)
	d := e.do("GET", "/admin/customer-mappings/"+id2, maker, nil)
	imp := d.data()["impact"].(map[string]any)
	if imp["claimable_points"] != float64(3000) || imp["requires_second_approval"] != true {
		t.Fatalf("dampak: %s", d.Raw)
	}
	a := e.do("POST", "/admin/customer-mappings/"+id2+"/approve", maker, map[string]any{}, idem()...)
	e.expect(a, 202, "")
	if e.mappingStatus(id2) != "PENDING_VERIFICATION" {
		t.Fatal("mapping berubah sebelum checker")
	}
	d = e.do("GET", "/admin/customer-mappings/"+id2, maker, nil)
	if len(d.data()["pending_approvals"].([]any)) != 1 {
		t.Fatalf("pending_approvals: %s", d.Raw)
	}
	e.expect(e.do("POST", "/admin/customer-mappings/"+id2+"/approve", maker, map[string]any{}, idem()...), 409, "APPROVAL_ALREADY_PENDING")
	e.expect(e.do("POST", "/admin/customer-mappings/"+id2+"/reject", maker, map[string]any{"reason_code": "DATA_TIDAK_COCOK"}),
		409, "APPROVAL_ALREADY_PENDING")
	aid := a.data()["id"].(string)
	e.expect(e.do("POST", "/admin/approvals/"+aid+"/approve", maker, map[string]any{}), 403, "MAKER_CANNOT_APPROVE")
	// Checker menolak → mapping tetap di antrean dengan catatan di riwayat.
	e.expect(e.do("POST", "/admin/approvals/"+aid+"/reject", checker, map[string]any{"note": "cek ulang faktur lama"}), 200, "")
	if e.mappingStatus(id2) != "PENDING_VERIFICATION" {
		t.Fatal("penolakan checker mengubah status mapping")
	}
	d = e.do("GET", "/admin/customer-mappings/"+id2, maker, nil)
	if !strings.Contains(string(d.Raw), "cek ulang faktur lama") {
		t.Fatalf("catatan checker tidak ada di riwayat: %s", d.Raw)
	}
	// Ajukan lagi → checker menyetujui → LINKED, klaim diantrekan; klaim memindahkan accrual ke member.
	a = e.do("POST", "/admin/customer-mappings/"+id2+"/approve", maker, map[string]any{"note": "faktur sudah dicek"}, idem()...)
	e.expect(a, 202, "")
	e.expect(e.do("POST", "/admin/approvals/"+a.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	if e.mappingStatus(id2) != "LINKED" || e.accountStatus(m2) != "VERIFIED" || e.reassignJobs(id2, "CLAIM") != 1 {
		t.Fatal("eksekusi checker tidak menghubungkan mapping")
	}
	mapID := e.one(`SELECT id FROM membership_customer_mappings WHERE public_id = $1`, id2)
	n, err := e.pts.Claim(e.ctx, mapID, e.base.AddDate(0, 0, 5))
	e.must(err)
	if n != 1 || e.one(`SELECT count(*) FROM point_accruals a JOIN memberships ms ON ms.id = a.membership_id
		WHERE a.delivery_order_id = $1 AND ms.member_user_id = $2`, doID, m2.userID) != 1 {
		t.Fatalf("klaim tidak memindahkan accrual (n=%d)", n)
	}
}

// mustToken: token admin tanpa izin mapping.
func (e *env) mustToken(perms []string) string {
	if perms == nil {
		perms = []string{"approvals:view"}
	}
	_, tok := e.seedAdmin(perms)
	return tok
}

// Unmapping selalu lewat checker; eksekusi mencabut mapping dan mengantrekan RELEASE.
func TestUnlinkMakerChecker(t *testing.T) {
	e := newEnv(t)
	e.database("A", "ACTIVE")
	_, maker := e.seedAdmin(makerPerms, "A")
	_, checker := e.seedAdmin(checkerPerms, "A")
	m := e.member()
	e.customer("A", cust{mobile: &m.phone})
	r := e.do("POST", "/membership/link-customer/phone-candidates", m.token, nil)
	r = e.do("POST", "/membership/link-customer/phone", m.token,
		map[string]any{"candidate_ids": []string{r.list()[0].(map[string]any)["candidate_id"].(string)}})
	id := r.list()[0].(map[string]any)["link"].(map[string]any)["id"].(string)
	if e.mappingStatus(id) != "LINKED" {
		t.Fatal("mapping uji belum LINKED")
	}
	e.expectField(e.do("POST", "/admin/customer-mappings/"+id+"/unlink", maker, map[string]any{"reason": "x"}, idem()...),
		"reason", "LENGTH")
	e.expect(e.do("POST", "/admin/customer-mappings/"+id+"/unlink", maker, map[string]any{"reason": "salah orang"}), 422, "VALIDATION_FAILED")
	a := e.do("POST", "/admin/customer-mappings/"+id+"/unlink", maker, map[string]any{"reason": "salah orang"}, idem()...)
	e.expect(a, 202, "")
	if e.mappingStatus(id) != "LINKED" {
		t.Fatal("unmapping berjalan tanpa checker")
	}
	e.expect(e.do("POST", "/admin/customer-mappings/"+id+"/unlink", maker, map[string]any{"reason": "salah orang"}, idem()...),
		409, "APPROVAL_ALREADY_PENDING")
	e.expect(e.do("POST", "/admin/approvals/"+a.data()["id"].(string)+"/approve", checker, map[string]any{}), 200, "")
	if e.mappingStatus(id) != "UNLINKED" || e.reassignJobs(id, "RELEASE") != 1 {
		t.Fatal("eksekusi unmapping")
	}
	e.expect(e.do("POST", "/admin/customer-mappings/"+id+"/unlink", maker, map[string]any{"reason": "salah orang"}, idem()...),
		409, "STATE_CONFLICT")
	l := e.do("GET", "/membership/customer-mapping/"+id, m.token, nil)
	if l.data()["status"] != "UNLINKED" {
		t.Fatalf("member melihat UNLINKED: %s", l.Raw)
	}
	// F-4: member dikabari pencabutan.
	if n := e.one(`SELECT count(*) FROM outbox_events o JOIN membership_customer_mappings x ON x.id = o.aggregate_id
		WHERE o.event_type = 'customer_link.unlinked' AND x.public_id::text = $1`, id); n != 1 {
		t.Fatalf("event customer_link.unlinked: %d", n)
	}

	// Status diperiksa ulang saat checker mengeksekusi: mapping yang sudah tidak terhubung tidak diproses lagi.
	m2 := e.member()
	e.customer("A", cust{mobile: &m2.phone})
	r = e.do("POST", "/membership/link-customer/phone-candidates", m2.token, nil)
	r = e.do("POST", "/membership/link-customer/phone", m2.token,
		map[string]any{"candidate_ids": []string{r.list()[0].(map[string]any)["candidate_id"].(string)}})
	id2 := r.list()[0].(map[string]any)["link"].(map[string]any)["id"].(string)
	a = e.do("POST", "/admin/customer-mappings/"+id2+"/unlink", maker, map[string]any{"reason": "salah orang"}, idem()...)
	e.expect(a, 202, "")
	_, err := e.pool.Exec(e.ctx, `UPDATE membership_customer_mappings SET status = 'UNLINKED', unlinked_at = linked_at WHERE public_id = $1`, id2)
	e.must(err)
	e.expect(e.do("POST", "/admin/approvals/"+a.data()["id"].(string)+"/approve", checker, map[string]any{}), 409, "STATE_CONFLICT")
	if e.reassignJobs(id2, "RELEASE") != 0 {
		t.Fatal("RELEASE diantrekan untuk mapping yang sudah tidak terhubung")
	}
}

// Batas dokumen lewat → kembali ke antrean dengan penanda "Tidak ada balasan"; tiket unggah kedaluwarsa dibersihkan.
func TestDocumentDueAndUploadCleanup(t *testing.T) {
	e := newEnv(t)
	e.database("A", "ACTIVE")
	_, admin := e.seedAdmin(makerPerms, "A")
	m := e.member()
	c := e.customer("A", cust{})
	id := e.pendingLink(m, "A", c)
	e.expect(e.do("POST", "/admin/customer-mappings/"+id+"/request-documents", admin, map[string]any{"message": "Mohon foto toko"}), 200, "")
	e.setToday(13) // batas 7 hari dari hari ke-5
	n, err := e.s.ExpireDocumentRequests(e.ctx)
	e.must(err)
	if n < 1 || e.mappingStatus(id) != "PENDING_VERIFICATION" {
		t.Fatalf("job batas dokumen (n=%d) status %s", n, e.mappingStatus(id))
	}
	q := e.do("GET", "/admin/customer-mappings?no_response=true&database_id="+e.dbPub("A"), admin, nil)
	e.expect(q, 200, "")
	if len(q.list()) != 1 || q.list()[0].(map[string]any)["no_response"] != true {
		t.Fatalf("filter tidak ada balasan: %s", q.Raw)
	}

	// Tiket tak terpakai yang sudah kedaluwarsa dihapus beserta file-nya; tiket yang masih berlaku tetap.
	e.setToday(5)
	old := e.upload(m)
	e.setToday(13)
	fresh := e.upload(m)
	_, err = e.s.CleanupUploads(context.Background())
	e.must(err)
	if e.one(`SELECT count(*) FROM upload_tickets WHERE public_id = $1`, old) != 0 ||
		e.one(`SELECT count(*) FROM upload_tickets WHERE public_id = $1`, fresh) != 1 {
		t.Fatal("pembersihan tiket")
	}
}
