package rewards

import (
	"context"
	"testing"
	"time"
)

// GET /membership/points (PointSummary) untuk header katalog dan konfirmasi penukaran (I-5b).
func TestPointSummary(t *testing.T) {
	e := newEnv(t)
	m := e.member("CUSTOMER", true)
	soon := time.Now().Add(5 * 24 * time.Hour)
	late := time.Now().Add(90 * 24 * time.Hour)
	e.grant(m, 200, &soon)
	e.grant(m, 300, &late)

	e.exec(`DELETE FROM system_settings WHERE key = 'points.expiry_reminder_days'`)
	r := e.do("GET", "/membership/points", m.token, nil)
	e.expect(r, 200, "")
	d := r.data()
	if num(d["available"]) != 500 || d["can_redeem"] != true || d["redeem_blocked_reason"] != nil {
		t.Fatalf("saldo: %s", r.Raw)
	}
	if l, _ := d["expiring_soon"].([]any); len(l) != 0 {
		t.Fatalf("tanpa jendela pengingat, expiring_soon harus kosong: %s", r.Raw)
	}

	e.exec(`INSERT INTO system_settings (key, value) VALUES ('points.expiry_reminder_days', '30'::jsonb)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`)
	t.Cleanup(func() {
		_, _ = e.pool.Exec(context.Background(), `DELETE FROM system_settings WHERE key = 'points.expiry_reminder_days'`)
	})
	r = e.do("GET", "/membership/points", m.token, nil)
	l, _ := r.data()["expiring_soon"].([]any)
	if len(l) != 1 || num(l[0].(map[string]any)["points"]) != 200 {
		t.Fatalf("expiring_soon: %s", r.Raw)
	}

	e.debt(m, 30)
	r = e.do("GET", "/membership/points", m.token, nil)
	if d := r.data(); d["can_redeem"] != false || d["redeem_blocked_reason"] != "PENDING_CORRECTION" || num(d["point_debt"]) == 0 {
		t.Fatalf("koreksi tertunda: %s", r.Raw)
	}
	unv := e.member("CUSTOMER", false)
	r = e.do("GET", "/membership/points", unv.token, nil)
	if d := r.data(); d["redeem_blocked_reason"] != "ACCOUNT_NOT_VERIFIED" || num(d["available"]) != 0 {
		t.Fatalf("belum terverifikasi: %s", r.Raw)
	}
	e.expect(e.do("GET", "/membership/points", "", nil), 401, "AUTH_REQUIRED")
}
