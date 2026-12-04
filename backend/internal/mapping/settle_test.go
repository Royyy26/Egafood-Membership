package mapping

import "testing"

// AU-2 (dokumen 49): akun kembali "Terdaftar" setelah pengajuan terakhir ditolak; tetap "Menunggu verifikasi" selama
// masih ada pengajuan lain yang berjalan.
func TestRejectLastReturnsRegistered(t *testing.T) {
	e := newEnv(t)
	e.database("A", "ACTIVE")
	m := e.member()
	c1 := e.customer("A", cust{name: "Toko Satu"})
	c2 := e.customer("A", cust{name: "Toko Dua"})
	id1 := e.pendingLink(m, "A", c1)
	id2 := e.pendingLink(m, "A", c2)
	if s := e.accountStatus(m); s != "PENDING_VERIFICATION" {
		t.Fatalf("status awal %s", s)
	}
	_, tok := e.seedAdmin(makerPerms, "A")
	reject := func(id string) {
		t.Helper()
		e.expect(e.do("POST", "/admin/customer-mappings/"+id+"/reject", tok, map[string]any{"reason_code": "DATA_TIDAK_COCOK"}), 200, "")
	}
	reject(id1)
	if s := e.accountStatus(m); s != "PENDING_VERIFICATION" {
		t.Fatalf("masih ada pengajuan lain, status %s", s)
	}
	reject(id2)
	if s := e.accountStatus(m); s != "REGISTERED" {
		t.Fatalf("pengajuan terakhir ditolak, status %s", s)
	}
}
