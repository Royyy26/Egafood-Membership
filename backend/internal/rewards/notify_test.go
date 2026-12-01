package rewards

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"egafood-membership/backend/internal/notify"
)

// Uji notifikasi I-6a (dokumen 41 §2) di paket reward karena event penukaran ditulis di sini.

type pushCapture struct {
	mu   sync.Mutex
	sent []notify.Push
	fail map[string]error
}

func (p *pushCapture) Send(_ context.Context, x notify.Push) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.fail[x.Token]; err != nil {
		return err
	}
	p.sent = append(p.sent, x)
	return nil
}

func (p *pushCapture) to(token string) []notify.Push {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := []notify.Push{}
	for _, x := range p.sent {
		if x.Token == token {
			out = append(out, x)
		}
	}
	return out
}

func (e *env) dispatch() {
	e.t.Helper()
	_, err := e.ntf.Dispatch(e.ctx)
	e.must(err)
	_, err = e.ntf.SendPending(e.ctx)
	e.must(err)
}

func (e *env) inbox(m member) resp {
	e.t.Helper()
	r := e.do("GET", "/notifications", m.token, nil)
	e.expect(r, 200, "")
	return r
}

func TestNotifications(t *testing.T) {
	e := newEnv(t)
	push := &pushCapture{fail: map[string]error{}}
	e.ntf.SetPusher(push)
	m := e.member("CUSTOMER", true)
	other := e.member("CUSTOMER", true)
	token := uniq("fcm-uji-")
	e.expect(e.do("POST", "/devices/push-token", m.token, map[string]any{"fcm_token": token}), 204, "")
	e.grant(m, 1000, nil)
	x := e.reward(reward{name: "Kipas", points: 400, stock: 5})

	// Penukaran diajukan → satu notifikasi + push (jenis Penukaran menyala sejak daftar).
	r := e.redeem(m, x, "", nil)
	e.expect(r, 201, "")
	rid := r.data()["id"].(string)
	e.dispatch()
	r = e.inbox(m)
	if len(r.list()) != 1 || num(r.meta()["unread_count"]) != 1 {
		t.Fatalf("kotak setelah tukar: %s", r.Raw)
	}
	n := r.list()[0].(map[string]any)
	tg := n["target"].(map[string]any)
	if n["category"] != "REDEMPTION" || n["type"] != "REDEMPTION_REQUESTED" || n["read"] != false ||
		!strings.Contains(n["body"].(string), x.name) || tg["screen"] != "REDEMPTION" || tg["id"] != rid {
		t.Fatalf("notifikasi: %v", n)
	}
	if p := push.to(token); len(p) != 1 || p[0].Title != n["title"] || p[0].Data["id"] != rid {
		t.Fatalf("push: %+v", p)
	}
	// Dispatch ulang tidak menggandakan notifikasi maupun push.
	e.dispatch()
	if r := e.inbox(m); len(r.list()) != 1 || len(push.to(token)) != 1 {
		t.Fatalf("dispatch ulang: %s", r.Raw)
	}
	// Member lain tidak melihat notifikasi ini; menandai milik orang lain = 404.
	if r := e.inbox(other); len(r.list()) != 0 {
		t.Fatalf("kotak member lain: %s", r.Raw)
	}
	e.expect(e.do("POST", "/notifications/"+n["id"].(string)+"/read", other.token, nil), 404, "NOT_FOUND")
	e.expect(e.do("POST", "/notifications/"+n["id"].(string)+"/read", m.token, nil), 204, "")
	e.expect(e.do("POST", "/notifications/"+n["id"].(string)+"/read", m.token, nil), 204, "")
	if r := e.inbox(m); num(r.meta()["unread_count"]) != 0 || r.list()[0].(map[string]any)["read"] != true {
		t.Fatalf("setelah dibaca: %s", r.Raw)
	}

	// RN-1: jenis Penukaran dimatikan → kabar tetap masuk kotak, push dilewati.
	r = e.do("GET", "/notifications/preferences", m.token, nil)
	e.expect(r, 200, "")
	if d := r.data(); d["points_transactions"] != true || d["redemption"] != true || d["program_info"] != false {
		t.Fatalf("pengaturan awal (RN-2 promo mati): %s", r.Raw)
	}
	e.expectField(e.do("PUT", "/notifications/preferences", m.token, map[string]any{"redemption": false}), "points_transactions", "REQUIRED")
	e.expect(e.do("PUT", "/notifications/preferences", m.token, map[string]any{"points_transactions": true,
		"redemption": false, "program_info": false, "lainnya": true}), 422, "VALIDATION_FAILED")
	r = e.do("PUT", "/notifications/preferences", m.token, map[string]any{"points_transactions": true,
		"redemption": false, "program_info": true})
	e.expect(r, 200, "")
	_, adminTok := e.seedAdmin("Admin Notif", allPerms)
	e.expect(e.do("POST", "/admin/redemptions/"+rid+"/approve", adminTok, nil), 200, "")
	e.dispatch()
	r = e.inbox(m)
	if len(r.list()) != 2 || r.list()[0].(map[string]any)["type"] != "REDEMPTION_APPROVED" || num(r.meta()["unread_count"]) != 1 {
		t.Fatalf("kotak setelah disetujui: %s", r.Raw)
	}
	if len(push.to(token)) != 1 {
		t.Fatalf("push harus dilewati saat jenisnya dimatikan: %+v", push.to(token))
	}
	if st := e.text(`SELECT push_status FROM notifications WHERE public_id = $1`, r.list()[0].(map[string]any)["id"]); st != "SKIPPED" {
		t.Fatalf("push_status: %s", st)
	}

	// Token tidak berlaku dihapus; setelah keluar, perangkat tidak menerima push.
	e.expect(e.do("PUT", "/notifications/preferences", m.token, map[string]any{"points_transactions": true,
		"redemption": true, "program_info": false}), 200, "")
	push.fail[token] = notify.ErrTokenInvalid
	e.expect(e.do("POST", "/rewards/redemptions/"+e.redeemID(m, x)+"/cancel", m.token, nil), 200, "")
	e.dispatch()
	if n := e.one(`SELECT count(*) FROM member_devices WHERE member_user_id = $1 AND fcm_token IS NOT NULL`, m.userID); n != 0 {
		t.Fatalf("token tidak berlaku tidak dihapus")
	}
	r = e.inbox(m)
	if top := r.list()[0].(map[string]any); top["type"] != "REDEMPTION_CANCELLED" || !strings.Contains(top["body"].(string), "400 poin dikembalikan") {
		t.Fatalf("notifikasi batal: %v", top)
	}

	// Tandai semua dibaca dan paginasi.
	e.expect(e.do("POST", "/notifications/read-all", m.token, nil), 204, "")
	r = e.do("GET", "/notifications?limit=2", m.token, nil)
	if num(r.meta()["unread_count"]) != 0 || len(r.list()) != 2 || r.meta()["next_cursor"] == nil {
		t.Fatalf("baca semua/paginasi: %s", r.Raw)
	}
	r = e.do("GET", "/notifications?limit=2&cursor="+r.meta()["next_cursor"].(string), m.token, nil)
	if len(r.list()) != 2 || r.meta()["next_cursor"] != nil {
		t.Fatalf("halaman 2: %s", r.Raw)
	}
	e.expect(e.do("GET", "/notifications", "", nil), 401, "AUTH_REQUIRED")
}

// redeemID: penukaran terbaru member untuk reward (dibuat bila belum ada yang sedang berjalan).
func (e *env) redeemID(m member, x reward) string {
	e.t.Helper()
	r := e.redeem(m, x, "", nil)
	e.expect(r, 201, "")
	return r.data()["id"].(string)
}

func TestExpiryReminder(t *testing.T) {
	e := newEnv(t)
	m := e.member("CUSTOMER", true)
	soon := time.Now().Add(3 * 24 * time.Hour)
	late := time.Now().Add(200 * 24 * time.Hour)
	e.grant(m, 250, &soon)
	e.grant(m, 50, &soon)
	e.grant(m, 900, &late)

	// Tanpa points.expiry_reminder_days tidak ada pengingat.
	e.exec(`DELETE FROM system_settings WHERE key = 'points.expiry_reminder_days'`)
	_, err := e.ntf.QueueExpiryReminders(e.ctx)
	e.must(err)
	e.dispatch()
	if r := e.inbox(m); len(r.list()) != 0 {
		t.Fatalf("pengingat tanpa pengaturan: %s", r.Raw)
	}
	e.exec(`INSERT INTO system_settings (key, value) VALUES ('points.expiry_reminder_days', '7'::jsonb)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`)
	t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `DELETE FROM system_settings WHERE key = 'points.expiry_reminder_days'`)
	})
	for range 2 { // dijalankan dua kali: tetap satu pengingat per tanggal kedaluwarsa
		_, err = e.ntf.QueueExpiryReminders(e.ctx)
		e.must(err)
		e.dispatch()
	}
	r := e.inbox(m)
	if len(r.list()) != 1 {
		t.Fatalf("pengingat: %s", r.Raw)
	}
	n := r.list()[0].(map[string]any)
	if n["type"] != "POINTS_EXPIRING" || n["category"] != "POINTS_TRANSACTIONS" || n["title"] != "300 poin akan kedaluwarsa" ||
		!strings.Contains(n["body"].(string), "3 hari") || n["target"].(map[string]any)["screen"] != "POINTS" {
		t.Fatalf("isi pengingat: %v", n)
	}
}
