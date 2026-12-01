package transactions

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/httpx"
)

// memberServer: endpoint member I-6a dengan member tetap (autentikasi member diuji di paket members).
func (e *env) memberServer(name string) *httptest.Server {
	e.t.Helper()
	m := &members.Member{MembershipID: e.members[name]}
	e.must(e.pool.QueryRow(e.ctx, `SELECT member_user_id FROM memberships WHERE id = $1`, m.MembershipID).Scan(&m.UserID))
	auth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(members.WithMember(r.Context(), m)))
		})
	}
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", e.s.MemberMount(auth))
	srv := httptest.NewServer(r)
	e.t.Cleanup(srv.Close)
	return srv
}

func (e *env) memberDo(srv *httptest.Server, path string) resp {
	e.t.Helper()
	old := e.srv
	e.srv = srv
	defer func() { e.srv = old }()
	return e.do("GET", path, "", nil)
}

func TestMemberTransactions(t *testing.T) {
	e, number := twoCompanies(t)
	srv := e.memberServer("Makmur")

	// M-12: hanya transaksi milik member; perusahaan dari alias database.
	r := e.memberDo(srv, "/transactions")
	e.expect(r, 200, "")
	if len(r.list()) != 1 || r.meta()["next_cursor"] != nil {
		t.Fatalf("daftar: %s", r.Raw)
	}
	tx := r.list()[0].(map[string]any)
	company := tx["company"].(map[string]any)
	if tx["do_number"] != number || tx["status"] != "AVAILABLE" || tx["points"] != float64(10000) ||
		tx["original_points"] != nil || company["database_id"] != e.dbPub("A") {
		t.Fatalf("transaksi: %v", tx)
	}
	id := tx["id"].(string)
	if r := e.memberDo(srv, "/transactions?status=PENDING"); len(r.list()) != 0 {
		t.Fatalf("filter status: %s", r.Raw)
	}
	if r := e.memberDo(srv, "/transactions?database_id="+e.dbPub("B")); len(r.list()) != 0 {
		t.Fatalf("filter perusahaan: %s", r.Raw)
	}
	e.expect(e.memberDo(srv, "/transactions?status=SELESAI"), 422, "VALIDATION_FAILED")
	e.expect(e.memberDo(srv, "/transactions?from=kemarin"), 422, "VALIDATION_FAILED")

	// Ringkasan per status.
	r = e.memberDo(srv, "/transactions/points")
	e.expect(r, 200, "")
	if len(r.list()) != 1 {
		t.Fatalf("ringkasan: %s", r.Raw)
	}
	if s := r.list()[0].(map[string]any); s["status"] != "AVAILABLE" || s["transactions"] != float64(1) || s["points"] != float64(10000) {
		t.Fatalf("ringkasan: %v", s)
	}

	// M-13: timeline mengikuti basis INVOICE_ISSUED, hanya baris produk program, riwayat poin DO ini.
	r = e.memberDo(srv, "/transactions/"+id)
	e.expect(r, 200, "")
	d := r.data()
	steps := []string{}
	for _, s := range d["timeline"].([]any) {
		st := s.(map[string]any)
		if st["done"] != true || st["at"] == nil {
			t.Fatalf("langkah belum selesai: %v", st)
		}
		steps = append(steps, st["step"].(string))
	}
	if len(steps) != 3 || steps[0] != "DO_RECEIVED" || steps[1] != "INVOICE_ISSUED" || steps[2] != "POINTS_AVAILABLE" {
		t.Fatalf("timeline: %v", steps)
	}
	calc := d["calculation"].(map[string]any)
	if len(d["lines"].([]any)) != 1 || calc["eligible_amount"] != "100000.00" || calc["target_points"] != float64(10000) ||
		d["correction"] != nil || d["hold_reason"] != nil {
		t.Fatalf("detail: %s", r.Raw)
	}
	hist := d["point_history"].([]any)
	if len(hist) == 0 {
		t.Fatalf("riwayat poin DO kosong: %s", r.Raw)
	}
	if ref := hist[0].(map[string]any)["transaction"].(map[string]any); ref["id"] != id || ref["do_number"] != number {
		t.Fatalf("tautan transaksi: %v", ref)
	}

	// Transaksi member lain dan ID asal = 404.
	other := e.memberServer("Jaya")
	r = e.memberDo(other, "/transactions")
	if len(r.list()) != 1 {
		t.Fatalf("daftar Jaya: %s", r.Raw)
	}
	e.expect(e.memberDo(srv, "/transactions/"+r.list()[0].(map[string]any)["id"].(string)), 404, "NOT_FOUND")
	e.expect(e.memberDo(srv, "/transactions/"+uuid.NewString()), 404, "NOT_FOUND")
	e.expect(e.memberDo(srv, "/transactions/bukan-uuid"), 404, "NOT_FOUND")

	// M-14: entri terbaru dulu, filter bucket, paginasi. DO kedua 1 × 10.000 × 10% = 1.000 poin.
	e.deliveryOrder("A", "DO-A2", "DO-"+uniq(""), 501, "1", "10000")
	e.eval("DO-A2")
	r = e.memberDo(srv, "/membership/history?limit=1")
	e.expect(r, 200, "")
	if len(r.list()) != 1 || r.meta()["next_cursor"] == nil {
		t.Fatalf("riwayat halaman 1: %s", r.Raw)
	}
	first := r.list()[0].(map[string]any)
	if first["bucket"] != "AVAILABLE" || first["balance_after"] != float64(11000) || first["transaction"] == nil {
		t.Fatalf("entri terbaru: %v", first)
	}
	next := e.memberDo(srv, "/membership/history?limit=1&cursor="+r.meta()["next_cursor"].(string))
	if len(next.list()) != 1 || next.list()[0].(map[string]any)["id"] == first["id"] {
		t.Fatalf("riwayat halaman 2: %s", next.Raw)
	}
	for _, it := range e.memberDo(srv, "/membership/history?bucket=PENDING").list() {
		if it.(map[string]any)["bucket"] != "PENDING" {
			t.Fatalf("filter bucket: %v", it)
		}
	}
	e.expect(e.memberDo(srv, "/membership/history?cursor=asal"), 422, "VALIDATION_FAILED")
	e.expect(e.memberDo(srv, "/membership/history?bucket=DEBT"), 422, "VALIDATION_FAILED")

	// Notifikasi "poin siap ditukar" tercatat sekali di outbox saat aktivasi; evaluasi ulang tidak menambah.
	acc := e.one(`SELECT id FROM point_accruals WHERE delivery_order_id = $1`, e.dos["DO-A"])
	e.eval("DO-A")
	if n := e.one(`SELECT count(*) FROM outbox_events WHERE event_type = 'points.available' AND aggregate_id = $1`, acc); n != 1 {
		t.Fatalf("event points.available: %d", n)
	}
}

func TestMemberNetwork(t *testing.T) {
	e := newEnv(t)
	e.database("A")
	dist := e.member("Distributor", "A", 701)
	agent := e.member("Agen", "A", 702)
	e.member("Sendiri", "A", 703)
	_, err := e.pool.Exec(e.ctx, `UPDATE memberships SET company_name = 'CV Distributor Uji' WHERE id = $1`, dist)
	e.must(err)
	_, err = e.pool.Exec(e.ctx, `INSERT INTO distributor_agent_relations (distributor_membership_id, agent_membership_id,
		effective_from) VALUES ($1, $2, '2026-10-01')`, dist, agent)
	e.must(err)

	r := e.memberDo(e.memberServer("Agen"), "/membership/network")
	e.expect(r, 200, "")
	if d := r.data()["distributor"].(map[string]any); d["name"] != "CV Distributor Uji" || d["since"] != "2026-10-01" ||
		len(r.data()["agents"].([]any)) != 0 {
		t.Fatalf("jaringan agen: %s", r.Raw)
	}
	r = e.memberDo(e.memberServer("Distributor"), "/membership/network")
	if ag := r.data()["agents"].([]any); r.data()["distributor"] != nil || len(ag) != 1 ||
		ag[0].(map[string]any)["name"] != "Member Agen" {
		t.Fatalf("jaringan distributor: %s", r.Raw)
	}
	r = e.memberDo(e.memberServer("Sendiri"), "/membership/network")
	if r.data()["distributor"] != nil || len(r.data()["agents"].([]any)) != 0 {
		t.Fatalf("tanpa jaringan: %s", r.Raw)
	}
}
