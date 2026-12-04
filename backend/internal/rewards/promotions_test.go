package rewards

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"egafood-membership/backend/internal/platform/blob"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/promotions"
)

// Uji Info & Promosi dan kontak layanan member (V-4, dokumen 48 §10). Memakai lingkungan uji paket ini karena
// sudah punya admin, member, dan penyimpanan gambar. Database uji dipakai bersama, jadi item dicari lewat judul unik.
func TestPromotions(t *testing.T) {
	e := newEnv(t)
	ps, err := promotions.New(e.pool, e.adm, e.mem, e.cfg)
	e.must(err)
	r := chi.NewRouter()
	r.Use(httpx.RequestContext(false), httpx.Recover)
	r.Route("/api/v1", func(r chi.Router) { e.adm.Mount(r); e.mem.Mount(r); ps.Mount(r) })
	e.srv = httptest.NewServer(r)
	t.Cleanup(e.srv.Close)
	d, err := blob.NewDisk(t.TempDir(), e.srv.URL+"/api/v1/blob", e.cfg.JWTSigningKey)
	e.must(err)
	ps.SetImages(d, e.srv.URL+"/api/v1/promotion-images/")

	_, ed := e.seedAdmin("Marketing", []string{"promotions:view", "promotions:edit"})
	_, ro := e.seedAdmin("Pembaca", []string{"promotions:view"})
	_, none := e.seedAdmin("Lain", []string{"dashboard:view"})
	m := e.member("CUSTOMER", true)

	// Validasi dan izin.
	e.expectField(e.do("POST", "/admin/promotions", ed, map[string]any{"kind": "IKLAN", "title": "x"}), "kind", "INVALID")
	e.expectField(e.do("POST", "/admin/promotions", ed, map[string]any{"kind": "INFO", "title": " "}), "title", "LENGTH")
	e.expectField(e.do("POST", "/admin/promotions", ed, map[string]any{"kind": "INFO", "title": "x",
		"start_at": "2026-12-10T00:00:00Z", "end_at": "2026-12-01T00:00:00Z"}), "end_at", "BEFORE_START")
	e.expectField(e.do("POST", "/admin/promotions", ed, map[string]any{"kind": "BANNER", "title": "x", "status": "ACTIVE"}),
		"status", "IMAGE_REQUIRED")
	e.expect(e.do("POST", "/admin/promotions", ro, map[string]any{"kind": "INFO", "title": "x"}), 403, "")
	e.expect(e.do("GET", "/admin/promotions", none, nil), 403, "")

	// Banner: draf → gambar → aktif.
	b := e.do("POST", "/admin/promotions", ed, map[string]any{"kind": "BANNER", "title": e.tag + " Banner", "sort_order": 1})
	e.expect(b, 201, "")
	bid := b.data()["id"].(string)
	if b.data()["status"] != "DRAFT" || b.data()["live"] != false {
		t.Fatalf("banner baru: %s", b.Raw)
	}
	upd := map[string]any{"title": e.tag + " Banner", "sort_order": 1, "status": "ACTIVE"}
	e.expectField(e.do("PATCH", "/admin/promotions/"+bid, ed, upd), "status", "IMAGE_REQUIRED")
	e.expectField(e.raw("PUT", "/admin/promotions/"+bid+"/image", ed, []byte("bukan gambar"), "image/png"), "body", "NOT_AN_IMAGE")
	e.expect(e.raw("PUT", "/admin/promotions/"+bid+"/image", ro, pngBytes, "image/png"), 403, "")
	e.expect(e.raw("PUT", "/admin/promotions/"+bid+"/image", ed, pngBytes, "image/png"), 200, "")
	e.expectField(e.do("PATCH", "/admin/promotions/"+bid, ed, map[string]any{"kind": "INFO", "title": "x"}), "kind", "NOT_ALLOWED")
	a := e.do("PATCH", "/admin/promotions/"+bid, ed, upd)
	e.expect(a, 200, "")
	if a.data()["live"] != true || a.data()["has_image"] != true {
		t.Fatalf("banner aktif: %s", a.Raw)
	}
	// Gambar banner aktif tidak bisa dihapus.
	e.expect(e.do("DELETE", "/admin/promotions/"+bid+"/image", ed, nil), 409, "STATE_CONFLICT")

	// Info: aktif tapi periodenya belum mulai → tidak tampil.
	future := time.Now().Add(48 * time.Hour).UTC().Format(time.RFC3339)
	i := e.do("POST", "/admin/promotions", ed, map[string]any{"kind": "INFO", "title": e.tag + " Info nanti",
		"body": "Isi info", "status": "ACTIVE", "start_at": future})
	e.expect(i, 201, "")
	if i.data()["live"] != false {
		t.Fatalf("info terjadwal: %s", i.Raw)
	}
	now := e.do("POST", "/admin/promotions", ed, map[string]any{"kind": "INFO", "title": e.tag + " Info", "status": "ACTIVE"})
	e.expect(now, 201, "")
	draft := e.do("POST", "/admin/promotions", ed, map[string]any{"kind": "INFO", "title": e.tag + " Draf"})
	e.expect(draft, 201, "")

	// Member hanya melihat item aktif dalam periode; gambar publik bisa dibuka tanpa login.
	ml := e.do("GET", "/membership/promotions", m.token, nil)
	e.expect(ml, 200, "")
	seen := map[string]map[string]any{}
	for _, x := range ml.list() {
		it := x.(map[string]any)
		seen[it["title"].(string)] = it
	}
	if seen[e.tag+" Banner"] == nil || seen[e.tag+" Info"] == nil || seen[e.tag+" Info nanti"] != nil || seen[e.tag+" Draf"] != nil {
		t.Fatalf("daftar member: %s", ml.Raw)
	}
	img, _ := seen[e.tag+" Banner"]["image_url"].(string)
	res, err := http.Get(img)
	e.must(err)
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || !bytes.Equal(body, pngBytes) || res.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("gambar publik: %d %s", res.StatusCode, img)
	}
	e.expect(e.do("GET", "/membership/promotions", "", nil), 401, "")

	// Nonaktif → gambar publik tidak dilayani lagi; perubahan tercatat di audit.
	upd["status"] = "INACTIVE"
	e.expect(e.do("PATCH", "/admin/promotions/"+bid, ed, upd), 200, "")
	res, err = http.Get(img)
	e.must(err)
	res.Body.Close()
	if res.StatusCode != 404 {
		t.Fatalf("gambar item nonaktif: %d", res.StatusCode)
	}
	if e.one(`SELECT count(*) FROM audit_logs WHERE entity_type = 'promotion' AND entity_id = $1`, bid) != 4 {
		t.Fatal("audit promosi tidak lengkap")
	}
	if l := e.do("GET", "/admin/promotions?kind=INFO&status=DRAFT", ro, nil); l.Status != 200 {
		t.Fatalf("daftar admin: %s", l.Raw)
	}
	e.expectField(e.do("GET", "/admin/promotions?kind=X", ro, nil), "kind", "INVALID")

	// Kontak layanan member: nomor dinormalkan saat disimpan lewat Konfigurasi.
	_, cfgAdmin := e.seedAdmin("Konfigurasi", []string{"settings:view", "settings:edit"})
	e.setSetting("support.cs_phone", "")
	e.setSetting("support.cs_hours", "")
	t.Cleanup(func() { e.exec(`DELETE FROM system_settings WHERE key LIKE 'support.%'`) })
	s := e.do("GET", "/membership/support", m.token, nil)
	e.expect(s, 200, "")
	if s.data()["cs_phone"] != nil {
		t.Fatalf("kontak kosong: %s", s.Raw)
	}
	e.expectField(e.do("PUT", "/admin/settings/support.cs_phone", cfgAdmin, map[string]any{"value": "021-555"}),
		"value", "INVALID_FORMAT")
	e.expect(e.do("PUT", "/admin/settings/support.cs_phone", cfgAdmin, map[string]any{"value": "0812-1111-2222"}), 200, "")
	e.expect(e.do("PUT", "/admin/settings/support.cs_hours", cfgAdmin, map[string]any{"value": "Senin–Jumat 08.00–17.00"}), 200, "")
	s = e.do("GET", "/membership/support", m.token, nil)
	if s.data()["cs_phone"] != "+6281211112222" || s.data()["cs_hours"] != "Senin–Jumat 08.00–17.00" {
		t.Fatalf("kontak: %s", s.Raw)
	}
}
