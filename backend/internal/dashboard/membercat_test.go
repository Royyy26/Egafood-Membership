package dashboard

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"egafood-membership/backend/internal/adminview"
	"egafood-membership/backend/internal/platform/httpx"
)

// Uji kategori member CRUD dan ringkasan member (dokumen 51 KM-2/KM-3). Kategori bawaan tidak dipindah di sini
// karena database uji dipakai bersama paket lain; aturan bawaannya diuji lewat jalur yang ditolak.
func TestMemberCategoriesAndSummary(t *testing.T) {
	e := newEnv(t)
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", func(r chi.Router) { e.adm.Mount(r); adminview.New(e.pool, e.adm).Mount(r) })
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)

	e.database("A")
	e.database("B")
	e.program()
	// Nama tanpa angka: pencarian dengan 4+ digit juga mencocokkan nomor HP member lain.
	sName := "S" + strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return 'g' + (r - '0')
		}
		return r
	}, uniq(""))
	x := e.member(sName, "A", 301)
	e.deliveryOrder("A", "d1", uniq("DO-"), 301, "10", "10000")
	e.eval("d1")

	view := []string{"members:view", "members:edit"}
	_, viewer := e.seedAdmin(view)
	_, super := e.seedAdmin(append(view, "member_categories:manage"))
	_, onlyB := e.seedAdmin(view, "B")
	var xPub string
	e.must(e.pool.QueryRow(e.ctx, `SELECT u.public_id::text FROM member_users u JOIN memberships m ON m.member_user_id = u.id
		WHERE m.id = $1`, x).Scan(&xPub))

	// Daftar: semua admin yang boleh melihat member; tepat satu bawaan.
	l := e.do("GET", "/admin/member-categories", viewer, nil)
	e.expect(l, 200, "")
	defaults := 0
	for _, c := range l.list() {
		if c.(map[string]any)["is_default"] == true {
			defaults++
		}
	}
	if defaults != 1 {
		t.Fatalf("kategori bawaan %d: %s", defaults, l.Raw)
	}

	// Tambah: hanya izin manage; kode diseragamkan huruf besar; unik.
	suffix := strings.ToUpper(uniq(""))
	code, name := "UJI_"+suffix, "Kategori Uji "+suffix
	body := map[string]any{"code": strings.ToLower(code), "name": "  " + name + " "}
	e.expect(e.do("POST", "/admin/member-categories", viewer, body), 403, "FORBIDDEN")
	c := e.do("POST", "/admin/member-categories", super, body)
	e.expect(c, 201, "")
	if c.data()["code"] != code || c.data()["name"] != name || c.data()["is_active"] != true || c.data()["is_default"] != false {
		t.Fatalf("kategori baru: %s", c.Raw)
	}
	t.Cleanup(func() {
		_, _ = e.pool.Exec(e.ctx, `UPDATE memberships SET category = 'AGENT' WHERE id = $1`, x)
		_, _ = e.pool.Exec(e.ctx, `DELETE FROM member_categories WHERE code = $1`, code)
	})
	dup := e.do("POST", "/admin/member-categories", super, map[string]any{"code": code, "name": "Lain " + suffix})
	e.expect(dup, 422, "VALIDATION_FAILED")
	dupName := e.do("POST", "/admin/member-categories", super, map[string]any{"code": "UJB_" + suffix, "name": strings.ToUpper(name)})
	e.expect(dupName, 422, "VALIDATION_FAILED")
	e.expect(e.do("POST", "/admin/member-categories", super, map[string]any{"code": "1X", "name": "Salah"}), 422, "VALIDATION_FAILED")
	e.expect(e.do("PATCH", "/admin/member-categories/"+code, super, map[string]any{"code": "UJI_LAIN"}), 422, "VALIDATION_FAILED")

	// Pindahkan member ke kategori baru; kategori dipakai tidak bisa dihapus.
	e.expect(e.do("POST", "/admin/members/"+xPub+"/category", viewer,
		map[string]any{"category": code, "reason": "uji kategori"}), 200, "")
	inUse := e.do("DELETE", "/admin/member-categories/"+code, super, nil)
	e.expect(inUse, 409, "CATEGORY_IN_USE")

	// Ringkasan: revenue = nilai neto faktur dalam periode; poin = total diperoleh.
	day := e.base.Format("2006-01-02")
	q := "/admin/member-summary?q=" + sName + "&from=" + day + "&to=" + day
	s := e.do("GET", q, viewer, nil)
	e.expect(s, 200, "")
	if len(s.list()) != 1 {
		t.Fatalf("ringkasan: %s", s.Raw)
	}
	row := s.list()[0].(map[string]any)
	earned := e.one(`SELECT lifetime_earned FROM point_balances WHERE membership_id = $1 AND point_type = 'REWARD'`, x)
	if row["category"] != code || row["revenue"] != "100000.00" || row["invoice_count"].(float64) != 1 ||
		int64(row["points_earned"].(float64)) != earned || earned == 0 {
		t.Fatalf("baris ringkasan (poin %d): %s", earned, s.Raw)
	}
	found := false
	for _, k := range s.meta()["categories"].([]any) {
		k := k.(map[string]any)
		if k["code"] == code {
			found = k["member_count"].(float64) == 1 && k["revenue"] == "100000.00"
		}
	}
	if !found || s.meta()["totals"].(map[string]any)["revenue"] != "100000.00" {
		t.Fatalf("kartu kategori: %s", s.Raw)
	}
	other := e.base.AddDate(0, 0, 1).Format("2006-01-02")
	s2 := e.do("GET", "/admin/member-summary?q="+sName+"&from="+other+"&to="+other, viewer, nil)
	e.expect(s2, 200, "")
	if s2.list()[0].(map[string]any)["revenue"] != "0.00" {
		t.Fatalf("revenue di luar periode: %s", s2.Raw)
	}
	s3 := e.do("GET", q+"&category=CUSTOMER", viewer, nil)
	e.expect(s3, 200, "")
	if len(s3.list()) != 0 {
		t.Fatalf("saringan kategori: %s", s3.Raw)
	}
	s4 := e.do("GET", q, onlyB, nil)
	e.expect(s4, 200, "")
	if len(s4.list()) != 0 {
		t.Fatalf("data scope ringkasan: %s", s4.Raw)
	}
	e.expect(e.do("GET", "/admin/member-summary?from=salah", viewer, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/member-summary?from="+other+"&to="+day, viewer, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/member-summary?sort=acak", viewer, nil), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/member-summary?sort=points_desc&category="+code, viewer, nil), 200, "")

	// Nonaktifkan: kategori tidak bisa dipilih lagi, member lama tetap.
	off := e.do("PATCH", "/admin/member-categories/"+code, super, map[string]any{"is_active": false, "description": "uji"})
	e.expect(off, 200, "")
	if off.data()["is_active"] != false || off.data()["member_count"].(float64) != 1 {
		t.Fatalf("nonaktif: %s", off.Raw)
	}
	e.expect(e.do("POST", "/admin/members/"+xPub+"/category", viewer,
		map[string]any{"category": code, "reason": "uji kategori"}), 422, "VALIDATION_FAILED")
	e.expect(e.do("PATCH", "/admin/member-categories/"+code, super, map[string]any{"is_default": true}), 422, "VALIDATION_FAILED")

	// Bawaan: tidak bisa dimatikan, dinonaktifkan, atau dihapus.
	var def string
	e.must(e.pool.QueryRow(e.ctx, `SELECT code FROM member_categories WHERE is_default`).Scan(&def))
	e.expect(e.do("PATCH", "/admin/member-categories/"+def, super, map[string]any{"is_default": false}), 422, "VALIDATION_FAILED")
	e.expect(e.do("PATCH", "/admin/member-categories/"+def, super, map[string]any{"is_active": false}), 409, "DEFAULT_CATEGORY")
	e.expect(e.do("DELETE", "/admin/member-categories/"+def, super, nil), 409, "DEFAULT_CATEGORY")

	// Kategori tanpa pemakai bisa dihapus.
	code2 := "UJC_" + suffix
	e.expect(e.do("POST", "/admin/member-categories", super, map[string]any{"code": code2, "name": "Hapus " + suffix}), 201, "")
	e.expect(e.do("DELETE", "/admin/member-categories/"+code2, viewer, nil), 403, "FORBIDDEN")
	e.expect(e.do("DELETE", "/admin/member-categories/"+code2, super, nil), 204, "")
	e.expect(e.do("PATCH", "/admin/member-categories/"+code2, super, map[string]any{"name": "x"}), 404, "NOT_FOUND")

	if n := e.one(`SELECT count(*) FROM audit_logs WHERE entity_type = 'member_category' AND entity_id IN ($1, $2)`,
		code, code2); n != 4 {
		t.Fatalf("audit kategori: %d", n)
	}
}
