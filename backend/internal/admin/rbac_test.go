package admin

import (
	"context"
	"slices"
	"testing"
)

func TestPermissionsAndAntiEscalation(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	viewer := e.seedAdmin([]string{"dashboard:view"}, true)
	vt, _ := e.login(viewer)
	e.expect(e.do("GET", "/admin/users", vt, nil), 403, "FORBIDDEN")
	e.expect(e.do("GET", "/admin/settings", vt, nil), 403, "FORBIDDEN")

	// Editor terbatas: boleh mengelola admin, tetapi tidak memegang settings:edit.
	editor := e.seedAdmin([]string{"admin_users:view", "admin_users:edit", "dashboard:view"}, true)
	et, _ := e.login(editor)
	e.expect(e.do("GET", "/admin/users", et, nil), 200, "")

	// Role berisi izin yang tidak dimiliki editor tidak bisa diberikan.
	var superRole string
	if err := e.svc.pool.QueryRow(ctx, `SELECT r.public_id::text FROM roles r JOIN role_permissions rp ON rp.role_id = r.id
		WHERE rp.permission_code = 'settings:edit' LIMIT 1`).Scan(&superRole); err != nil {
		t.Fatal(err)
	}
	e.expect(e.do("POST", "/admin/users", et, map[string]any{"email": uniq("x") + "@uji.local", "name": "Calon",
		"role_ids": []any{superRole}, "data_scope": map[string]any{"all_databases": true}}), 403, "FORBIDDEN")
	e.expect(e.do("POST", "/admin/roles", et, map[string]any{"code": "UJI_" + "ESKALASI", "name": "Eskalasi",
		"permissions": []any{"settings:edit"}}), 403, "FORBIDDEN")
	e.expect(e.do("POST", "/admin/roles", et, map[string]any{"code": "UJI_X", "name": "X",
		"permissions": []any{"tidak:ada"}}), 422, "VALIDATION_FAILED")

	// Admin yang izinnya lebih tinggi tidak bisa diubah atau diambil alih lewat undangan ulang.
	boss := e.seedAdmin(e.allPerms(), true)
	e.expect(e.do("PATCH", "/admin/users/"+boss.PublicID.String(), et, map[string]any{"status": "SUSPENDED"}), 403, "FORBIDDEN")
	e.expect(e.do("POST", "/admin/users/"+boss.PublicID.String()+"/invitation", et, nil), 403, "FORBIDDEN")

	// Tidak bisa mengubah status sendiri; nama sendiri boleh.
	e.expect(e.do("PATCH", "/admin/users/"+editor.PublicID.String(), et, map[string]any{"status": "DEACTIVATED"}), 403, "FORBIDDEN")
	e.expect(e.do("PATCH", "/admin/users/"+editor.PublicID.String(), et, map[string]any{"name": "Editor Uji"}), 200, "")

	// Penangguhan berlaku seketika: sesi target dicabut.
	bt, _ := e.login(boss)
	e.expect(e.do("PATCH", "/admin/users/"+viewer.PublicID.String(), bt, map[string]any{"status": "SUSPENDED"}), 200, "")
	e.expect(e.do("GET", "/admin/me", vt, nil), 401, "AUTH_INVALID")

	// Perubahan izin role berlaku di permintaan berikutnya tanpa masuk ulang.
	if _, err := e.svc.pool.Exec(ctx, `DELETE FROM role_permissions WHERE permission_code = 'admin_users:view'
		AND role_id IN (SELECT role_id FROM admin_user_roles WHERE admin_user_id = $1)`, editor.ID); err != nil {
		t.Fatal(err)
	}
	e.expect(e.do("GET", "/admin/users", et, nil), 403, "FORBIDDEN")

	// Undangan ulang untuk admin yang sudah menerima undangan → 409.
	e.expect(e.do("POST", "/admin/users/"+viewer.PublicID.String()+"/invitation", bt, nil), 409, "STATE_CONFLICT")

	// Email ganda.
	e.expect(e.do("POST", "/admin/users", bt, map[string]any{"email": boss.Email, "name": "Ganda",
		"role_ids": []any{superRole}, "data_scope": map[string]any{"all_databases": true}}), 422, "VALIDATION_FAILED")
}

func TestDataScope(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	dbA, pubA := e.seedDatabase()
	dbB, pubB := e.seedDatabase()

	scoped := e.seedAdmin([]string{"audit_logs:view", "admin_users:view", "admin_users:edit", "dashboard:view"}, false, dbA)
	st, _ := e.login(scoped)

	r := e.do("GET", "/admin/me", st, nil)
	e.expect(r, 200, "")
	dbs := r.data()["data_scope"].(map[string]any)["databases"].([]any)
	if len(dbs) != 1 || dbs[0].(map[string]any)["database_id"] != pubA.String() {
		t.Fatalf("data scope /me salah: %s", r.Raw)
	}

	// Audit: baris database A dan tanpa database terlihat; database B tidak.
	tag := uniq("scope")
	for _, d := range []*int64{&dbA, &dbB, nil} {
		if err := Audit(ctx, e.svc.pool, AuditEntry{ActorType: "SYSTEM", Action: "uji.scope", EntityType: tag, DBID: d}); err != nil {
			t.Fatal(err)
		}
	}
	r = e.do("GET", "/admin/audit-logs?entity_type="+tag, st, nil)
	e.expect(r, 200, "")
	if n := len(r.list()); n != 2 {
		t.Fatalf("harap 2 baris audit dalam cakupan, dapat %d: %s", n, r.Raw)
	}
	for _, row := range r.list() {
		if c, ok := row.(map[string]any)["company"].(map[string]any); ok && c["database_id"] == pubB.String() {
			t.Fatal("baris database di luar cakupan bocor")
		}
	}
	// Pilihan filter A-31 mengikuti data scope yang sama.
	r = e.do("GET", "/admin/audit-logs/facets", st, nil)
	e.expect(r, 200, "")
	if f := r.data(); !slices.Contains(f["entity_types"].([]any), any(tag)) || !slices.Contains(f["actions"].([]any), any("uji.scope")) {
		t.Fatalf("facets: %s", r.Raw)
	}

	// Tidak bisa memberi data scope di luar cakupan sendiri; diperlakukan seperti tidak ada (RD-5).
	var roleID string
	if err := e.svc.pool.QueryRow(ctx, `SELECT r.public_id::text FROM roles r JOIN admin_user_roles ur ON ur.role_id = r.id
		WHERE ur.admin_user_id = $1`, scoped.ID).Scan(&roleID); err != nil {
		t.Fatal(err)
	}
	e.expect(e.do("POST", "/admin/users", st, map[string]any{"email": uniq("s") + "@uji.local", "name": "Lingkup",
		"role_ids": []any{roleID}, "data_scope": map[string]any{"all_databases": false, "database_ids": []any{pubB.String()}}}), 422, "VALIDATION_FAILED")
	e.expect(e.do("POST", "/admin/users", st, map[string]any{"email": uniq("s") + "@uji.local", "name": "Lingkup",
		"role_ids": []any{roleID}, "data_scope": map[string]any{"all_databases": true}}), 403, "FORBIDDEN")
	r = e.do("POST", "/admin/users", st, map[string]any{"email": uniq("s") + "@uji.local", "name": "Lingkup",
		"role_ids": []any{roleID}, "data_scope": map[string]any{"all_databases": false, "database_ids": []any{pubA.String()}}})
	e.expect(r, 201, "")
}

func TestAuditCursor(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.seedAdmin([]string{"audit_logs:view"}, true)
	tok, _ := e.login(a)
	tag := uniq("kursor")
	for i := 0; i < 3; i++ {
		if err := Audit(ctx, e.svc.pool, AuditEntry{ActorType: "SYSTEM", Action: "uji.kursor", EntityType: tag}); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[string]bool{}
	cursor := ""
	for page := 0; page < 5; page++ {
		path := "/admin/audit-logs?limit=2&entity_type=" + tag
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		r := e.do("GET", path, tok, nil)
		e.expect(r, 200, "")
		for _, row := range r.list() {
			seen[row.(map[string]any)["id"].(string)] = true
		}
		next, _ := r.Body["meta"].(map[string]any)["next_cursor"].(string)
		if next == "" {
			break
		}
		cursor = next
	}
	if len(seen) != 3 {
		t.Fatalf("harap 3 baris unik lewat kursor, dapat %d", len(seen))
	}
	e.expect(e.do("GET", "/admin/audit-logs?cursor=palsu", tok, nil), 422, "VALIDATION_FAILED")
}

// I1-4 (dokumen 21 §6.2): admin dengan izin role Super Admin hasil provisioning bisa memberi setiap template
// role. Tanpa ini, anti-eskalasi membuat sebagian role (mis. Admin Membership) tidak pernah bisa dibuat.
func TestSuperAdminCanGrantEveryTemplate(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	var perms []string
	if err := e.svc.pool.QueryRow(ctx, `SELECT array_agg(rp.permission_code) FROM role_permissions rp
		JOIN roles r ON r.id = rp.role_id WHERE r.code = 'SUPER_ADMIN'`).Scan(&perms); err != nil {
		t.Fatal(err)
	}
	sa := e.seedAdmin(perms, true)
	st, _ := e.login(sa)

	for code := range e.svc.cat.RoleTemplates {
		var roleID string
		if err := e.svc.pool.QueryRow(ctx, `SELECT public_id::text FROM roles WHERE code = $1`, code).Scan(&roleID); err != nil {
			t.Fatalf("template %s tidak ada di database: %v", code, err)
		}
		r := e.do("POST", "/admin/users", st, map[string]any{"email": uniq("tpl") + "@uji.local", "name": "Uji " + code,
			"role_ids": []any{roleID}, "data_scope": map[string]any{"all_databases": true}})
		if r.Status != 201 {
			t.Errorf("Super Admin memberi role %s: status %d %s", code, r.Status, r.code())
		}
	}
}
