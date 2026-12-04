package catalog

import "testing"

func TestEmbeddedCatalogIsConsistent(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Permissions) != 67 {
		t.Errorf("jumlah izin %d, harap 67 setelah penambahan kategori member (dokumen 51)", len(c.Permissions))
	}
	// RAL-2 dokumen 23 menambah ACCURATE_ACCOUNT_DISCONNECT; RV-2 dan RV-3 dokumen 27 menambah DO_REVIEW_IGNORE dan
	// RETURN_LINK; PP-5 dan PP-9 dokumen 28 menambah ELIGIBLE_PRODUCTS_CHANGE dan PROGRAM_CHANGE. Daftar ini harus
	// sama dengan CHECK approval_requests.action_type (migrasi 0015).
	if len(c.CheckerPermission) != 14 {
		t.Errorf("jumlah action_type %d, harap 14", len(c.CheckerPermission))
	}
	sa, ok := c.RoleTemplates["SUPER_ADMIN"]
	if !ok {
		t.Fatal("template SUPER_ADMIN wajib ada untuk provisioning admin pertama")
	}
	// I1-4: Super Admin memegang semua izin, agar anti-eskalasi tidak menghalanginya memberi role mana pun.
	held := map[string]bool{}
	for _, p := range sa {
		held[p] = true
	}
	for _, p := range c.Codes() {
		if !held[p] {
			t.Errorf("template SUPER_ADMIN tidak memuat %s (I1-4)", p)
		}
	}
	for _, p := range []string{"leaderboard:view", "leaderboard:review"} {
		if !held[p] {
			t.Errorf("template SUPER_ADMIN tidak memuat %s", p)
		}
	}
}
