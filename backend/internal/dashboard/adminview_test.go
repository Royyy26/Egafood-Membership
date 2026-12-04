package dashboard

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"egafood-membership/backend/internal/adminview"
	"egafood-membership/backend/internal/platform/httpx"
)

// Uji layar baca pelengkap menu (paket adminview, dokumen 46). Memakai lingkungan uji paket ini karena datanya
// (database, member, DO, ledger) sama.
func TestAdminView(t *testing.T) {
	e := newEnv(t)
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", func(r chi.Router) { e.adm.Mount(r); adminview.New(e.pool, e.adm).Mount(r) })
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)

	e.database("A")
	e.database("B")
	e.program()
	x := e.member("X", "A", 101)
	e.member("Y", "B", 202)
	// Member Y juga pernah mengajukan customer 101 di A (ditolak): kasus konflik.
	_, err := e.pool.Exec(e.ctx, `INSERT INTO membership_customer_mappings (public_id, membership_id, accurate_database_id,
		accurate_customer_id, status, match_method) VALUES ($1, $2, $3, 101, 'REJECTED', 'MANUAL')`,
		uuid.New(), e.members["Y"], e.dbs["A"])
	e.must(err)
	_, err = e.pool.Exec(e.ctx, `INSERT INTO mapping_history (mapping_id, from_status, to_status, actor_type, note)
		SELECT id, 'PENDING_VERIFICATION', 'LINKED', 'SYSTEM', 'uji' FROM membership_customer_mappings
		WHERE membership_id = $1`, x)
	e.must(err)
	e.deliveryOrder("A", "d1", uniq("DO-"), 101, "10", "10000")
	e.eval("d1")

	perms := []string{"members:view", "mappings:view", "point_ledger:view", "points.activation:approve"}
	_, all := e.seedAdmin(perms)
	_, onlyB := e.seedAdmin(perms, "B")

	var xPub, yPub string
	e.must(e.pool.QueryRow(e.ctx, `SELECT u.public_id::text FROM member_users u JOIN memberships m ON m.member_user_id = u.id
		WHERE m.id = $1`, x).Scan(&xPub))
	e.must(e.pool.QueryRow(e.ctx, `SELECT u.public_id::text FROM member_users u JOIN memberships m ON m.member_user_id = u.id
		WHERE m.id = $1`, e.members["Y"]).Scan(&yPub))

	// Daftar dan detail member; data scope.
	res := e.do("GET", "/admin/members?q=Member+X", all, nil)
	e.expect(res, 200, "")
	if len(res.list()) == 0 {
		t.Fatalf("member X tidak ditemukan: %s", res.Raw)
	}
	e.expect(e.do("GET", "/admin/members?status=BUKAN", all, nil), 422, "VALIDATION_FAILED")
	d := e.do("GET", "/admin/members/"+xPub, all, nil)
	e.expect(d, 200, "")
	if n := len(d.data()["mappings"].([]any)); n != 1 {
		t.Fatalf("mapping X: %d", n)
	}
	if n := len(d.data()["recent_ledger"].([]any)); n == 0 {
		t.Fatalf("ledger X kosong: %s", d.Raw)
	}
	e.expect(e.do("GET", "/admin/members/"+xPub, onlyB, nil), 404, "NOT_FOUND")
	dy := e.do("GET", "/admin/members/"+yPub, onlyB, nil)
	e.expect(dy, 200, "")
	if dy.data()["partially_hidden_by_scope"] != true || len(dy.data()["mappings"].([]any)) != 1 {
		t.Fatalf("detail Y untuk admin B: %s", dy.Raw)
	}

	// Ledger: admin B tidak melihat mutasi dari database A.
	l := e.do("GET", "/admin/point-ledger?member_id="+xPub, all, nil)
	e.expect(l, 200, "")
	if l.meta()["total"].(float64) == 0 {
		t.Fatalf("ledger kosong: %s", l.Raw)
	}
	lb := e.do("GET", "/admin/point-ledger?member_id="+xPub, onlyB, nil)
	if lb.meta()["total"].(float64) != 0 {
		t.Fatalf("ledger bocor ke admin B: %s", lb.Raw)
	}
	e.expect(e.do("GET", "/admin/point-ledger?from=2026-02-01&to=2026-01-01", all, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/point-ledger?source_type=X", all, nil), 422, "VALIDATION_FAILED")

	// Konflik: customer 101 di A diajukan dua member.
	c := e.do("GET", "/admin/mapping-duplicates?database_id="+e.dbPub("A"), all, nil)
	e.expect(c, 200, "")
	if len(c.list()) != 1 || c.list()[0].(map[string]any)["kind"] != "CUSTOMER_MULTI_MEMBER" ||
		len(c.list()[0].(map[string]any)["claims"].([]any)) != 2 {
		t.Fatalf("kasus konflik: %s", c.Raw)
	}
	e.expect(e.do("GET", "/admin/mapping-duplicates?database_id="+e.dbPub("A"), onlyB, nil), 404, "NOT_FOUND")

	// Customer Accurate per database.
	b := e.do("GET", "/admin/accurate-customers/browse?database_id="+e.dbPub("A"), all, nil)
	e.expect(b, 200, "")
	counts := b.meta()["counts"].(map[string]any)
	if counts["ALL"].(float64) != 1 || counts["MAPPED"].(float64) != 1 {
		t.Fatalf("customer A: %s", b.Raw)
	}
	e.expect(e.do("GET", "/admin/accurate-customers/browse", all, nil), 422, "VALIDATION_FAILED")

	// Riwayat mapping dalam cakupan.
	h := e.do("GET", fmt.Sprintf("/admin/mapping-history?database_id=%s", e.dbPub("A")), all, nil)
	e.expect(h, 200, "")
	if h.meta()["total"].(float64) != 1 {
		t.Fatalf("riwayat A: %s", h.Raw)
	}
	e.expect(e.do("GET", "/admin/points/awaiting-validation", all, nil), 200, "")

	// V-3 (dokumen 48 §8): Member terhubung dan kategori ditetapkan admin.
	var zUser int64
	zPub := uuid.New()
	e.must(e.pool.QueryRow(e.ctx, `INSERT INTO member_users (public_id, name, phone_e164, account_status)
		VALUES ($1, 'Member Z', $2, 'VERIFIED') RETURNING id`, zPub, fmt.Sprintf("+6289%09d", uuid.New().ID()%1_000_000_000)).Scan(&zUser))
	zNo := "UJI-" + uuid.NewString()
	_, err = e.pool.Exec(e.ctx, `INSERT INTO memberships (public_id, member_user_id, membership_number, category, category_source)
		VALUES ($1, $2, $3, 'CUSTOMER', 'DEFAULT')`, uuid.New(), zUser, zNo)
	e.must(err)
	var xNo string
	e.must(e.pool.QueryRow(e.ctx, `SELECT membership_number FROM memberships WHERE id = $1`, x).Scan(&xNo))
	lx := e.do("GET", "/admin/members?linked=true&q="+xNo, all, nil)
	e.expect(lx, 200, "")
	if len(lx.list()) != 1 {
		t.Fatalf("member terhubung X: %s", lx.Raw)
	}
	row := lx.list()[0].(map[string]any)
	acc, _ := row["linked_accounts"].([]any)
	if len(acc) != 1 || acc[0].(map[string]any)["customer_name"] != "Toko X" ||
		acc[0].(map[string]any)["company"].(map[string]any)["database_id"] != e.dbPub("A") || row["first_linked_at"] == nil {
		t.Fatalf("akun terhubung X: %s", lx.Raw)
	}
	if r := e.do("GET", "/admin/members?linked=true&q="+zNo, all, nil); len(r.list()) != 0 {
		t.Fatalf("member belum terhubung ikut tampil: %s", r.Raw)
	}
	if r := e.do("GET", "/admin/members?q="+zNo, all, nil); len(r.list()) != 1 ||
		r.list()[0].(map[string]any)["category_source"] != "DEFAULT" {
		t.Fatalf("member Z: %s", r.Raw)
	}
	if r := e.do("GET", "/admin/members?linked=true&q="+xNo, onlyB, nil); len(r.list()) != 0 {
		t.Fatalf("member terhubung di luar cakupan: %s", r.Raw)
	}
	e.expect(e.do("GET", "/admin/members?linked=ya", all, nil), 422, "VALIDATION_FAILED")

	_, editor := e.seedAdmin([]string{"members:view", "members:edit"})
	_, editorB := e.seedAdmin([]string{"members:view", "members:edit"}, "B")
	cat := func(tok, pub string, body map[string]any) resp {
		return e.do("POST", "/admin/members/"+pub+"/category", tok, body)
	}
	e.expect(cat(all, xPub, map[string]any{"category": "DISTRIBUTOR", "reason": "Data distributor"}), 403, "")
	e.expect(cat(editor, xPub, map[string]any{"category": "RESELLER", "reason": "Data distributor"}), 422, "VALIDATION_FAILED")
	e.expect(cat(editor, xPub, map[string]any{"category": "DISTRIBUTOR", "reason": "ok"}), 422, "VALIDATION_FAILED")
	e.expect(cat(editorB, xPub, map[string]any{"category": "DISTRIBUTOR", "reason": "Data distributor"}), 404, "NOT_FOUND")
	e.expect(cat(editor, uuid.NewString(), map[string]any{"category": "DISTRIBUTOR", "reason": "Data distributor"}), 404, "NOT_FOUND")
	cr := cat(editor, xPub, map[string]any{"category": "DISTRIBUTOR", "reason": "Data distributor"})
	e.expect(cr, 200, "")
	if cr.data()["category"] != "DISTRIBUTOR" || cr.data()["category_source"] != "ADMIN" ||
		e.one(`SELECT count(*) FROM memberships WHERE id = $1 AND category = 'DISTRIBUTOR' AND category_source = 'ADMIN'`, x) != 1 {
		t.Fatalf("ubah kategori: %s", cr.Raw)
	}
	audit := `SELECT count(*) FROM audit_logs WHERE action = 'member.category_change' AND entity_id = $1`
	if e.one(audit, xPub) != 1 {
		t.Fatal("ubah kategori tidak tercatat di audit")
	}
	// Kiriman ulang dengan kategori sama: tanpa perubahan dan tanpa audit baru.
	e.expect(cat(editor, xPub, map[string]any{"category": "DISTRIBUTOR", "reason": "Data distributor"}), 200, "")
	if e.one(audit, xPub) != 1 {
		t.Fatal("kiriman ulang menulis audit")
	}
	// Kategori DEFAULT yang sama tetap dicatat sebagai keputusan admin.
	e.expect(cat(editor, zPub.String(), map[string]any{"category": "CUSTOMER", "reason": "Sudah dicek"}), 200, "")
	if e.one(`SELECT count(*) FROM memberships WHERE member_user_id = $1 AND category_source = 'ADMIN'`, zUser) != 1 {
		t.Fatal("sumber kategori Z bukan ADMIN")
	}

	// Catatan internal admin (dokumen 49 P-2): izin edit, 1–500 karakter, data scope, append-only, ikut di detail.
	note := func(tok, pub, body string) resp {
		return e.do("POST", "/admin/members/"+pub+"/notes", tok, map[string]any{"body": body})
	}
	e.expect(note(all, xPub, "Pelanggan lama"), 403, "")
	e.expect(note(editor, xPub, "   "), 422, "VALIDATION_FAILED")
	e.expect(note(editor, xPub, strings.Repeat("a", 501)), 422, "VALIDATION_FAILED")
	e.expect(note(editorB, xPub, "Pelanggan lama"), 404, "NOT_FOUND")
	n1 := note(editor, xPub, "  Pelanggan lama, minta dihubungi lewat WhatsApp  ")
	e.expect(n1, 201, "")
	if n1.data()["body"] != "Pelanggan lama, minta dihubungi lewat WhatsApp" || n1.data()["created_by"] == nil {
		t.Fatalf("catatan: %s", n1.Raw)
	}
	e.expect(note(editor, xPub, strings.Repeat("é", 500)), 201, "")
	dn := e.do("GET", "/admin/members/"+xPub, all, nil)
	if ns, _ := dn.data()["notes"].([]any); len(ns) != 2 || ns[1].(map[string]any)["id"] != n1.data()["id"] {
		t.Fatalf("catatan di detail (terbaru dulu): %s", dn.Raw)
	}
	if e.one(`SELECT count(*) FROM audit_logs WHERE action = 'member.note_add' AND entity_id = $1`, xPub) != 2 {
		t.Fatal("catatan tidak tercatat di audit")
	}
	if _, err := e.pool.Exec(e.ctx, `UPDATE member_notes SET body = 'ubah' WHERE public_id = $1`, n1.data()["id"]); err == nil {
		t.Fatal("catatan bisa diubah")
	}
	if l := e.do("GET", "/admin/members?q="+xNo, all, nil).list(); len(l) != 1 || l[0].(map[string]any)["notes_count"] != float64(2) {
		t.Fatalf("notes_count: %v", l)
	}
	// Urutan daftar: hanya kunci yang dikenal.
	for _, k := range []string{"joined_desc", "joined_asc", "name", "category", "points_desc"} {
		e.expect(e.do("GET", "/admin/members?sort="+k, all, nil), 200, "")
	}
	e.expect(e.do("GET", "/admin/members?sort=u.name", all, nil), 422, "VALIDATION_FAILED")

	// Tanpa izin → 403.
	_, none := e.seedAdmin([]string{"dashboard:view"})
	e.expect(e.do("GET", "/admin/members", none, nil), 403, "")
}
