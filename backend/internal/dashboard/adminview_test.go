package dashboard

import (
	"fmt"
	"net/http/httptest"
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

	// Tanpa izin → 403.
	_, none := e.seedAdmin([]string{"dashboard:view"})
	e.expect(e.do("GET", "/admin/members", none, nil), 403, "")
}
