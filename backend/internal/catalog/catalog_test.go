package catalog

import "testing"

func TestEmbeddedCatalogIsConsistent(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Permissions) != 62 {
		t.Errorf("jumlah izin %d, dokumen 19 §5.1 menyebut 62", len(c.Permissions))
	}
	if len(c.CheckerPermission) != 10 {
		t.Errorf("jumlah action_type %d, harap 10 (RAL-2 dokumen 23 menambah ACCURATE_ACCOUNT_DISCONNECT)", len(c.CheckerPermission))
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
}
