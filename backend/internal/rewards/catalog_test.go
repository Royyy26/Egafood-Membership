package rewards

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"egafood-membership/backend/internal/platform/blob"
)

var (
	catalogPerms = []string{"rewards:view", "rewards:edit", "reward_stock:view", "reward_stock:edit"}
	contentPerms = []string{"rewards:view", "rewards:edit_content"}
	readPerms    = []string{"rewards:view", "reward_stock:view"}
)

// raw: permintaan dengan body bukan JSON (unggah gambar).
func (e *env) raw(method, path, token string, body []byte, ct string) resp {
	e.t.Helper()
	req, _ := http.NewRequest(method, e.srv.URL+"/api/v1"+path, bytes.NewReader(body))
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	e.must(err)
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	out := resp{Status: res.StatusCode, Raw: b}
	_ = json.Unmarshal(b, &out.Body)
	return out
}

func (e *env) get(url string) (*http.Response, []byte) {
	e.t.Helper()
	res, err := http.Get(url)
	e.must(err)
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, b
}

func rewardBody(name string, over map[string]any) map[string]any {
	b := map[string]any{"name": name, "category_id": nil, "description": "Deskripsi", "terms": nil,
		"required_points": 5000, "start_at": nil, "end_at": nil, "target_categories": []string{}, "status": "DRAFT"}
	for k, v := range over {
		b[k] = v
	}
	return b
}

// editBody: isi lengkap dari detail reward untuk PATCH.
func editBody(d map[string]any, over map[string]any) map[string]any {
	var cat any
	if c, ok := d["category"].(map[string]any); ok {
		cat = c["id"]
	}
	b := map[string]any{"name": d["name"], "category_id": cat, "description": d["description"], "terms": d["terms"],
		"required_points": d["required_points"], "start_at": d["start_at"], "end_at": d["end_at"],
		"target_categories": d["target_categories"], "status": d["status"], "updated_at": d["updated_at"]}
	for k, v := range over {
		b[k] = v
	}
	return b
}

// pngBytes: PNG 1×1 (DetectContentType mengenali tanda tangan PNG).
var pngBytes = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0x0d, 'I', 'H', 'D', 'R', 0, 0, 0, 1, 0, 0, 0, 1,
	8, 6, 0, 0, 0, 0x1f, 0x15, 0xc4, 0x89, 0, 0, 0, 0x0d, 'I', 'D', 'A', 'T', 0x78, 0x9c, 0x63, 0, 1, 0, 0, 5, 0, 1, 0x0d,
	0x0a, 0x2d, 0xb4, 0, 0, 0, 0, 'I', 'E', 'N', 'D', 0xae, 0x42, 0x60, 0x82}

func TestRewardCategories(t *testing.T) {
	e := newEnv(t)
	_, tok := e.seedAdmin("Admin Reward", catalogPerms)
	_, ro := e.seedAdmin("Finance", readPerms)

	r := e.do("POST", "/admin/reward-categories", tok, map[string]any{"name": " " + e.tag + " Elektronik "})
	e.expect(r, 201, "")
	a := r.data()
	if a["name"] != e.tag+" Elektronik" || a["active"] != true || num(a["reward_count"]) != 0 {
		t.Fatalf("kategori: %s", r.Raw)
	}
	e.expectField(e.do("POST", "/admin/reward-categories", tok, map[string]any{"name": strings.ToUpper(e.tag) + " ELEKTRONIK"}), "name", "DUPLICATE")
	e.expectField(e.do("POST", "/admin/reward-categories", tok, map[string]any{"name": "x"}), "name", "LENGTH")
	e.expect(e.do("POST", "/admin/reward-categories", ro, map[string]any{"name": e.tag + " Lain"}), 403, "")
	b := e.do("POST", "/admin/reward-categories", tok, map[string]any{"name": e.tag + " Voucher"}).data()

	// Ganti nama dan nonaktifkan.
	r = e.do("PATCH", "/admin/reward-categories/"+b["id"].(string), tok, map[string]any{"name": e.tag + " Voucher belanja", "active": false})
	e.expect(r, 200, "")
	if r.data()["active"] != false || r.data()["name"] != e.tag+" Voucher belanja" {
		t.Fatalf("ubah kategori: %s", r.Raw)
	}
	e.expectField(e.do("PATCH", "/admin/reward-categories/"+b["id"].(string), tok, map[string]any{"name": e.tag + " elektronik"}), "name", "DUPLICATE")
	e.expect(e.do("PATCH", "/admin/reward-categories/"+b["id"].(string), tok, map[string]any{}), 422, "")

	// Urutan: harus semua kategori; urutan lama dipulihkan di akhir.
	list := e.do("GET", "/admin/reward-categories", ro, nil).list()
	ids := make([]any, len(list))
	for i, x := range list {
		ids[i] = x.(map[string]any)["id"]
	}
	t.Cleanup(func() { e.do("POST", "/admin/reward-categories/reorder", tok, map[string]any{"category_ids": ids}) })
	rev := make([]any, len(ids))
	for i := range ids {
		rev[i] = ids[len(ids)-1-i]
	}
	e.expectField(e.do("POST", "/admin/reward-categories/reorder", tok, map[string]any{"category_ids": rev[1:]}), "category_ids", "INCOMPLETE")
	e.expectField(e.do("POST", "/admin/reward-categories/reorder", tok, map[string]any{"category_ids": append(rev[1:], rev[1])}), "category_ids", "INVALID")
	r = e.do("POST", "/admin/reward-categories/reorder", tok, map[string]any{"category_ids": rev})
	e.expect(r, 200, "")
	if r.list()[0].(map[string]any)["id"] != rev[0] {
		t.Fatalf("urutan: %s", r.Raw)
	}
	if n := e.one(`SELECT count(*) FROM audit_logs WHERE entity_type = 'reward_category' AND entity_id = $1`, a["id"]); n != 1 {
		t.Fatalf("audit kategori: %d", n)
	}
}

func TestRewardCrud(t *testing.T) {
	e := newEnv(t)
	_, tok := e.seedAdmin("Admin Reward", catalogPerms)
	_, mkt := e.seedAdmin("Marketing", contentPerms)
	_, ro := e.seedAdmin("Finance", readPerms)
	e.setSetting("reward.low_stock_threshold", "3")
	cat := e.do("POST", "/admin/reward-categories", tok, map[string]any{"name": e.tag + " Dapur"}).data()
	off := e.do("POST", "/admin/reward-categories", tok, map[string]any{"name": e.tag + " Lama"}).data()
	e.do("PATCH", "/admin/reward-categories/"+off["id"].(string), tok, map[string]any{"active": false})

	// Validasi.
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	e.expectField(e.do("POST", "/admin/rewards", tok, rewardBody("x", map[string]any{"initial_stock": 1})), "name", "LENGTH")
	e.expectField(e.do("POST", "/admin/rewards", tok, rewardBody(e.tag+" A", nil)), "initial_stock", "REQUIRED")
	e.expectField(e.do("POST", "/admin/rewards", tok, rewardBody(e.tag+" A", map[string]any{"initial_stock": 1,
		"start_at": start, "end_at": start})), "end_at", "BEFORE_START")
	e.expectField(e.do("POST", "/admin/rewards", tok, rewardBody(e.tag+" A", map[string]any{"initial_stock": 1,
		"target_categories": []string{"AGENT", "AGENT"}})), "target_categories", "INVALID")
	e.expectField(e.do("POST", "/admin/rewards", tok, rewardBody(e.tag+" A", map[string]any{"initial_stock": 1,
		"category_id": off["id"]})), "category_id", "INACTIVE")
	e.expectField(e.do("POST", "/admin/rewards", tok, rewardBody(e.tag+" A", map[string]any{"initial_stock": 1,
		"required_points": 0})), "required_points", "OUT_OF_RANGE")
	e.expect(e.do("POST", "/admin/rewards", mkt, rewardBody(e.tag+" A", map[string]any{"initial_stock": 1})), 403, "")

	// Buat: stok awal tercatat INITIAL.
	r := e.do("POST", "/admin/rewards", tok, rewardBody(e.tag+" Celemek", map[string]any{"initial_stock": 10,
		"category_id": cat["id"], "status": "ACTIVE", "target_categories": []string{"CUSTOMER", "AGENT"}, "terms": "  "}))
	e.expect(r, 201, "")
	x := r.data()
	id := x["id"].(string)
	if num(x["stock"]) != 10 || x["terms"] != nil || x["can_delete"] != true || len(x["stock_movements"].([]any)) != 1 ||
		x["target_categories"].([]any)[0] != "AGENT" {
		t.Fatalf("buat: %s", r.Raw)
	}
	e.do("POST", "/admin/rewards", tok, rewardBody(e.tag+" Draf", map[string]any{"initial_stock": 2}))

	// Daftar: jumlah per status, stok rendah, pencarian, kategori.
	r = e.do("GET", "/admin/rewards?q="+strings.ReplaceAll(e.tag, " ", "+"), ro, nil)
	e.expect(r, 200, "")
	c := r.meta()["counts_by_status"].(map[string]any)
	if num(c["ACTIVE"]) != 1 || num(c["DRAFT"]) != 1 || num(r.meta()["low_stock_count"]) != 1 || num(r.meta()["low_stock_threshold"]) != 3 {
		t.Fatalf("daftar: %s", r.Raw)
	}
	r = e.do("GET", "/admin/rewards?low_stock=true&q="+strings.ReplaceAll(e.tag, " ", "+"), ro, nil)
	if len(r.list()) != 1 || r.list()[0].(map[string]any)["low_stock"] != true {
		t.Fatalf("stok rendah: %s", r.Raw)
	}
	r = e.do("GET", "/admin/rewards?category_id="+cat["id"].(string), ro, nil)
	if len(r.list()) != 1 || r.list()[0].(map[string]any)["id"] != id {
		t.Fatalf("filter kategori: %s", r.Raw)
	}
	e.expectField(e.do("GET", "/admin/rewards?status=X", ro, nil), "status", "INVALID")

	// Ubah: konflik versi, batas izin konten, tanpa perubahan.
	r = e.do("PATCH", "/admin/rewards/"+id, tok, editBody(x, map[string]any{"required_points": 6000}))
	e.expect(r, 200, "")
	y := r.data()
	if num(y["required_points"]) != 6000 {
		t.Fatalf("ubah poin: %s", r.Raw)
	}
	r = e.do("PATCH", "/admin/rewards/"+id, tok, editBody(x, map[string]any{"name": e.tag + " Celemek baru"}))
	e.expect(r, 409, "STATE_CONFLICT")
	r = e.do("PATCH", "/admin/rewards/"+id, mkt, editBody(y, map[string]any{"required_points": 1}))
	if r.Status != 403 || r.detail("fields").(map[string]any)["required_points"] != "NOT_ALLOWED" {
		t.Fatalf("konten saja: %s", r.Raw)
	}
	r = e.do("PATCH", "/admin/rewards/"+id, mkt, editBody(y, map[string]any{"description": "Celemek katun, satu ukuran"}))
	e.expect(r, 200, "")
	z := r.data()
	r = e.do("PATCH", "/admin/rewards/"+id, tok, editBody(z, nil))
	e.expect(r, 200, "")
	if r.data()["updated_at"] != z["updated_at"] {
		t.Fatal("tanpa perubahan seharusnya tidak menulis")
	}
	e.expect(e.do("PATCH", "/admin/rewards/"+id, ro, editBody(z, nil)), 403, "")
	// Kategori yang dinonaktifkan tetap boleh dipakai reward yang sudah di sana.
	e.do("PATCH", "/admin/reward-categories/"+cat["id"].(string), tok, map[string]any{"active": false})
	r = e.do("PATCH", "/admin/rewards/"+id, tok, editBody(z, map[string]any{"name": e.tag + " Celemek katun"}))
	e.expect(r, 200, "")
	z = r.data()
	if z["category"].(map[string]any)["active"] != false {
		t.Fatalf("kategori nonaktif: %s", r.Raw)
	}
	e.do("PATCH", "/admin/reward-categories/"+cat["id"].(string), tok, map[string]any{"active": true})
	if n := e.one(`SELECT count(*) FROM audit_logs WHERE entity_type = 'reward' AND entity_id = $1 AND action = 'reward.update'`, id); n != 3 {
		t.Fatalf("audit ubah: %d", n)
	}

	// Stok manual.
	e.expectField(e.do("POST", "/admin/rewards/"+id+"/stock-adjustments", tok, map[string]any{"change": 5, "note": "ok"}), "note", "LENGTH")
	e.expectField(e.do("POST", "/admin/rewards/"+id+"/stock-adjustments", tok, map[string]any{"change": -11, "note": "Barang rusak"}), "change", "OUT_OF_RANGE")
	e.expect(e.do("POST", "/admin/rewards/"+id+"/stock-adjustments", mkt, map[string]any{"change": 5, "note": "Barang datang"}), 403, "")
	r = e.do("POST", "/admin/rewards/"+id+"/stock-adjustments", tok, map[string]any{"change": 5, "note": "Barang datang dari gudang"})
	e.expect(r, 200, "")
	mv := r.data()["stock_movements"].([]any)[0].(map[string]any)
	if num(r.data()["stock"]) != 15 || mv["reason"] != "MANUAL_ADJUST" || mv["admin_name"] != "Admin Reward" || num(mv["stock_after"]) != 15 {
		t.Fatalf("stok manual: %s", r.Raw)
	}

	// Hapus: setelah ditukar tidak bisa, yang lain bisa.
	m := e.member("CUSTOMER", true)
	e.grant(m, 10000, nil)
	e.expect(e.redeem(m, reward{pub: id, points: 6000}, "", nil), 201, "")
	if n := e.one(`SELECT stock FROM rewards WHERE public_id = $1`, id); n != 14 ||
		e.one(`SELECT sum(change) FROM reward_stock_movements m JOIN rewards r ON r.id = m.reward_id WHERE r.public_id = $1`, id) != 14 {
		t.Fatal("rekonsiliasi stok reward API")
	}
	r = e.do("DELETE", "/admin/rewards/"+id, tok, nil)
	if r.Status != 409 || r.detail("reason") != "HAS_REDEMPTIONS" {
		t.Fatalf("hapus setelah ditukar: %s", r.Raw)
	}
	d := e.do("GET", "/admin/rewards?status=DRAFT&q="+strings.ReplaceAll(e.tag, " ", "+"), ro, nil).list()[0].(map[string]any)
	e.expect(e.do("DELETE", "/admin/rewards/"+d["id"].(string), mkt, nil), 403, "")
	e.expect(e.do("DELETE", "/admin/rewards/"+d["id"].(string), tok, nil), 204, "")
	e.expect(e.do("GET", "/admin/rewards/"+d["id"].(string), ro, nil), 404, "NOT_FOUND")
	r = e.do("GET", "/admin/rewards/"+id, ro, nil)
	if num(r.data()["redeemed_count"]) != 1 || num(r.data()["in_progress_count"]) != 1 || r.data()["can_delete"] != false {
		t.Fatalf("detail setelah ditukar: %s", r.Raw)
	}
}

func TestRewardImage(t *testing.T) {
	e := newEnv(t)
	dir := t.TempDir()
	d, err := blob.NewDisk(dir, e.srv.URL+"/api/v1/blob", e.cfg.JWTSigningKey)
	e.must(err)
	e.s.SetImages(d, e.srv.URL+"/api/v1/reward-images/")
	_, tok := e.seedAdmin("Admin Reward", catalogPerms)
	_, mkt := e.seedAdmin("Marketing", contentPerms)
	_, ro := e.seedAdmin("Finance", readPerms)
	x := e.do("POST", "/admin/rewards", tok, rewardBody(e.tag+" Bergambar", map[string]any{"initial_stock": 3})).data()
	id := x["id"].(string)

	e.expectField(e.raw("PUT", "/admin/rewards/"+id+"/image", tok, []byte("bukan gambar"), "image/png"), "body", "NOT_AN_IMAGE")
	e.expectField(e.raw("PUT", "/admin/rewards/"+id+"/image", tok, nil, "image/png"), "body", "REQUIRED")
	big := append(append([]byte{}, pngBytes...), make([]byte, maxImageBytes)...)
	e.expectField(e.raw("PUT", "/admin/rewards/"+id+"/image", tok, big, "image/png"), "body", "TOO_LARGE")
	e.expect(e.raw("PUT", "/admin/rewards/"+id+"/image", ro, pngBytes, "image/png"), 403, "")
	r := e.raw("PUT", "/admin/rewards/"+id+"/image", mkt, pngBytes, "image/png") // konten boleh diubah Marketing
	e.expect(r, 200, "")
	if r.data()["has_image"] != true {
		t.Fatalf("unggah: %s", r.Raw)
	}
	key := e.text(`SELECT image_object_key FROM rewards WHERE public_id = $1`, id)
	name := strings.TrimPrefix(key, imagePrefix)
	pub := e.srv.URL + "/api/v1/reward-images/" + name

	// Admin bisa melihat gambar draf; publik tidak.
	r = e.raw("GET", "/admin/rewards/"+id+"/image", ro, nil, "")
	if r.Status != 200 || !bytes.Equal(r.Raw, pngBytes) {
		t.Fatalf("gambar admin: %d", r.Status)
	}
	if res, _ := e.get(pub); res.StatusCode != 404 {
		t.Fatalf("draf publik: %d", res.StatusCode)
	}
	e.exec(`UPDATE rewards SET status = 'ACTIVE' WHERE public_id = $1`, id)
	res, b := e.get(pub)
	if res.StatusCode != 200 || !bytes.Equal(b, pngBytes) || res.Header.Get("Content-Type") != "image/png" ||
		!strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("publik: %d %v", res.StatusCode, res.Header)
	}
	m := e.member("CUSTOMER", true)
	if got := e.do("GET", "/rewards/"+id, m.token, nil).data()["image_url"]; got != pub {
		t.Fatalf("image_url member: %v", got)
	}

	// Ganti: berkas lama dihapus, alamat lama 404.
	e.expect(e.raw("PUT", "/admin/rewards/"+id+"/image", tok, pngBytes, "image/png"), 200, "")
	if _, err := os.Stat(filepath.Join(dir, "reward", name)); !os.IsNotExist(err) {
		t.Fatalf("berkas lama masih ada: %v", err)
	}
	if res, _ := e.get(pub); res.StatusCode != 404 {
		t.Fatalf("alamat lama: %d", res.StatusCode)
	}
	if res, _ := e.get(e.srv.URL + "/api/v1/reward-images/" + strings.Repeat("g", 32)); res.StatusCode != 404 {
		t.Fatal("nama tidak sah")
	}
	r = e.do("DELETE", "/admin/rewards/"+id+"/image", tok, nil)
	e.expect(r, 200, "")
	if r.data()["has_image"] != false || e.do("GET", "/rewards/"+id, m.token, nil).data()["image_url"] != nil {
		t.Fatalf("hapus gambar: %s", r.Raw)
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "reward")); len(entries) != 0 {
		t.Fatalf("berkas tersisa: %d", len(entries))
	}
}
