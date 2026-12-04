package admin

import (
	"context"
	"testing"
)

// Alur penuh (V-2): undang → terima undangan → masuk (email + kata sandi, tanpa TOTP) → /me → refresh →
// pemakaian ulang refresh token mencabut semua sesi → keluar.
func TestInvitationLoginRefreshLogout(t *testing.T) {
	e := newEnv(t)
	boss := e.seedAdmin(e.allPerms(), true)
	bossTok, _ := e.login(boss)

	r := e.do("GET", "/admin/roles", bossTok, nil)
	e.expect(r, 200, "")
	roleID := r.list()[0].(map[string]any)["id"]
	email := uniq("baru") + "@uji.local"
	r = e.do("POST", "/admin/users", bossTok, map[string]any{
		"email": email, "name": "Admin Baru", "role_ids": []any{roleID},
		"data_scope": map[string]any{"all_databases": true}})
	e.expect(r, 201, "")
	if r.data()["invitation_pending"] != true {
		t.Fatalf("admin baru harus invitation_pending: %s", r.Raw)
	}
	token := fragmentToken(t, r.data()["invitation"].(map[string]any)["url"].(string))

	// Sebelum menerima undangan, masuk ditolak dengan pesan umum.
	e.expect(e.do("POST", "/admin/auth/login", "", map[string]any{"email": email, "password": "apa saja 12345"}), 401, "AUTH_INVALID")
	// Token undangan tidak bisa dipakai sebagai tautan reset.
	e.expect(e.do("POST", "/admin/auth/password-reset", "", map[string]any{"token": token, "password": "kata sandi baru 2026"}), 401, "AUTH_INVALID")
	e.expect(e.do("POST", "/admin/auth/invitations/accept", "", map[string]any{"token": token, "password": "pendek"}), 422, "VALIDATION_FAILED")
	e.expect(e.do("POST", "/admin/auth/invitations/accept", "", map[string]any{"token": token, "password": "kata sandi baru 2026"}), 204, "")
	// Token undangan hanya sekali pakai.
	e.expect(e.do("POST", "/admin/auth/invitations/accept", "", map[string]any{"token": token, "password": "kata sandi lain 2026"}), 401, "AUTH_INVALID")

	e.tick()
	r = e.do("POST", "/admin/auth/login", "", map[string]any{"email": email, "password": "kata sandi baru 2026"})
	e.expect(r, 200, "")
	access, ok1 := r.data()["access_token"].(string)
	refresh, ok2 := r.data()["refresh_token"].(string)
	if !ok1 || !ok2 {
		t.Fatalf("masuk harus langsung membuka sesi: %s", r.Raw)
	}
	if _, has := r.data()["challenge_token"]; has {
		t.Fatalf("tidak boleh ada tantangan 2FA: %s", r.Raw)
	}

	r = e.do("GET", "/admin/me", access, nil)
	e.expect(r, 200, "")
	if r.data()["email"] != email || len(r.data()["permissions"].([]any)) == 0 {
		t.Fatalf("/me tidak sesuai: %s", r.Raw)
	}

	r = e.do("POST", "/admin/auth/refresh", "", map[string]any{"refresh_token": refresh})
	e.expect(r, 200, "")
	access2 := r.data()["access_token"].(string)
	e.expect(e.do("GET", "/admin/me", access2, nil), 200, "")
	// Token akses lama terikat sesi lama yang sudah diputar.
	e.expect(e.do("GET", "/admin/me", access, nil), 401, "AUTH_INVALID")
	// Refresh token lama dipakai ulang → semua sesi dicabut.
	e.expect(e.do("POST", "/admin/auth/refresh", "", map[string]any{"refresh_token": refresh}), 401, "AUTH_INVALID")
	e.expect(e.do("GET", "/admin/me", access2, nil), 401, "AUTH_INVALID")

	// Masuk lagi lalu keluar.
	e.tick()
	r = e.do("POST", "/admin/auth/login", "", map[string]any{"email": email, "password": "kata sandi baru 2026"})
	e.expect(r, 200, "")
	access3 := r.data()["access_token"].(string)
	e.expect(e.do("POST", "/admin/auth/logout", access3, nil), 204, "")
	e.expect(e.do("GET", "/admin/me", access3, nil), 401, "AUTH_INVALID")

	// Jejak di audit log.
	var n int
	if err := e.svc.pool.QueryRow(context.Background(), `SELECT count(*) FROM audit_logs l JOIN admin_users u ON u.id = l.actor_id
		WHERE u.email = $1 AND l.action IN ('admin_user.invitation_accept','admin.login','admin.logout')`, email).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n < 4 {
		t.Errorf("audit masuk/keluar kurang: %d", n)
	}
}

// Lupa kata sandi admin (V2-5): Super Admin membuat tautan sekali pakai; sesi lama dicabut setelah reset.
func TestAdminPasswordReset(t *testing.T) {
	e := newEnv(t)
	boss := e.seedAdmin(e.allPerms(), true)
	bossTok, _ := e.login(boss)
	a := e.seedAdmin([]string{"dashboard:view"}, true)
	aTok, _ := e.login(a)

	// Tanpa izin admin_users:edit → ditolak.
	e.expect(e.do("POST", "/admin/users/"+boss.PublicID.String()+"/password-reset", aTok, nil), 403, "FORBIDDEN")

	r := e.do("POST", "/admin/users/"+a.PublicID.String()+"/password-reset", bossTok, nil)
	e.expect(r, 201, "")
	link := r.data()["url"].(string)
	token := fragmentToken(t, link)
	// Tautan baru mencabut tautan sebelumnya.
	r = e.do("POST", "/admin/users/"+a.PublicID.String()+"/password-reset", bossTok, nil)
	e.expect(r, 201, "")
	e.expect(e.do("POST", "/admin/auth/password-reset", "", map[string]any{"token": token, "password": "kata sandi baru 2026"}), 401, "AUTH_INVALID")
	token = fragmentToken(t, r.data()["url"].(string))

	e.expect(e.do("POST", "/admin/auth/password-reset", "", map[string]any{"token": token, "password": "pendek"}), 422, "VALIDATION_FAILED")
	e.expect(e.do("POST", "/admin/auth/password-reset", "", map[string]any{"token": token, "password": "kata sandi baru 2026"}), 204, "")
	// Sekali pakai.
	e.expect(e.do("POST", "/admin/auth/password-reset", "", map[string]any{"token": token, "password": "kata sandi lain 2026"}), 401, "AUTH_INVALID")
	// Sesi lama dicabut; kata sandi lama tidak berlaku; yang baru berlaku.
	e.expect(e.do("GET", "/admin/me", aTok, nil), 401, "AUTH_INVALID")
	e.expect(e.do("POST", "/admin/auth/login", "", map[string]any{"email": a.Email, "password": a.Password}), 401, "AUTH_INVALID")
	a.Password = "kata sandi baru 2026"
	e.login(a)

	// Token reset tidak bisa dipakai menerima undangan.
	r = e.do("POST", "/admin/users/"+a.PublicID.String()+"/password-reset", bossTok, nil)
	e.expect(r, 201, "")
	e.expect(e.do("POST", "/admin/auth/invitations/accept", "", map[string]any{"token": fragmentToken(t, r.data()["url"].(string)),
		"password": "kata sandi lain 2026"}), 401, "AUTH_INVALID")
}

func TestLoginFailuresAndLockout(t *testing.T) {
	e := newEnv(t)
	a := e.seedAdmin([]string{"dashboard:view"}, true)

	unknown := e.do("POST", "/admin/auth/login", "", map[string]any{"email": uniq("tidakada") + "@uji.local", "password": "x"})
	wrong := e.do("POST", "/admin/auth/login", "", map[string]any{"email": a.Email, "password": "salah"})
	e.expect(unknown, 401, "AUTH_INVALID")
	e.expect(wrong, 401, "AUTH_INVALID")
	if unknown.Body["error"].(map[string]any)["message"] != wrong.Body["error"].(map[string]any)["message"] {
		t.Error("pesan email tidak dikenal dan kata sandi salah harus sama")
	}

	for i := 0; i < 4; i++ { // total 5 gagal
		e.do("POST", "/admin/auth/login", "", map[string]any{"email": a.Email, "password": "salah"})
	}
	r := e.do("POST", "/admin/auth/login", "", map[string]any{"email": a.Email, "password": a.Password})
	e.expect(r, 429, "RATE_LIMITED")
	if r.Raw == nil {
		t.Fatal("respons kosong")
	}

	// Admin yang ditangguhkan: kata sandi benar tetap ditolak dengan pesan umum.
	b := e.seedAdmin([]string{"dashboard:view"}, true)
	if _, err := e.svc.pool.Exec(context.Background(), `UPDATE admin_users SET status = 'SUSPENDED' WHERE id = $1`, b.ID); err != nil {
		t.Fatal(err)
	}
	e.expect(e.do("POST", "/admin/auth/login", "", map[string]any{"email": b.Email, "password": b.Password}), 401, "AUTH_INVALID")

	// Kolom tak dikenal ditolak (additionalProperties: false).
	e.expect(e.do("POST", "/admin/auth/login", "", map[string]any{"email": a.Email, "password": "x", "role": "SUPER"}), 422, "VALIDATION_FAILED")
	e.expect(e.do("GET", "/admin/me", "", nil), 401, "AUTH_REQUIRED")
	e.expect(e.do("GET", "/admin/me", "bukan.token.sah", nil), 401, "AUTH_INVALID")
	// Endpoint lama sudah tidak ada.
	e.expect(e.do("POST", "/admin/auth/2fa/verify", "", map[string]any{"challenge_token": "x", "code": "000000"}), 404, "")
}
