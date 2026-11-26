package points

import (
	"slices"
	"testing"
	"time"
)

// Klaim dan pelepasan mapping (I-4a, dokumen 34; MP-5, MP-6).

func (e *env) state(label string) (string, *int64, *time.Time) {
	e.t.Helper()
	a := e.accrual(label)
	if a == nil {
		e.t.Fatalf("accrual %s tidak ada", label)
	}
	return a.state, a.member, a.deadline
}

// Customer baru dihubungkan: DO yang tenggat klaimnya belum lewat pada tanggal link diklaim; yang lewat tidak.
func TestClaimWithinWindowOnly(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	line := []doLine{{item: "MZ100", eligible: true, qty: "10", price: "10000"}}
	e.deliveryOrder(doSpec{label: "DO-LAMA", customer: 1201, day: 0, lines: line})
	e.deliveryOrder(doSpec{label: "DO-BARU", customer: 1201, day: 1, status: "INVOICED", lines: line})
	e.invoice("DO-BARU", nil)
	e.eval("DO-LAMA")
	e.eval("DO-BARU")
	linkedOn := e.base.AddDate(0, 0, 91) // tenggat DO-LAMA = base+90, DO-BARU = base+91
	pre, err := ClaimPreview(e.ctx, e.pool, e.dbID, 1201, linkedOn)
	e.must(err)
	if !slices.Equal(pre.DOIDs, []int64{e.dos["DO-BARU"]}) || pre.Outside != 1 || pre.Points != 10000 {
		t.Fatalf("pratinjau %+v", pre)
	}
	mapID := e.link("M1", 1201, linkedOn)
	n, err := e.s.Claim(e.ctx, mapID, linkedOn)
	e.must(err)
	if n != 1 {
		t.Fatalf("harap 1 klaim, dapat %d", n)
	}
	st, owner, _ := e.state("DO-BARU")
	if st != "AVAILABLE" || owner == nil || *owner != e.member("M1") {
		t.Fatalf("DO-BARU harap AVAILABLE milik M1, dapat %s %v", st, owner)
	}
	if st, owner, _ := e.state("DO-LAMA"); st != "UNCLAIMED" || owner != nil {
		t.Fatalf("DO-LAMA harap tetap UNCLAIMED, dapat %s %v", st, owner)
	}
	if b := e.balances("M1"); b != [3]int64{0, 10000, 0} {
		t.Fatalf("saldo M1 %v", b)
	}
	// Evaluasi ulang tidak memindahkan poin hasil klaim; klaim kedua tidak mengubah apa pun.
	e.eval("DO-BARU")
	if n, err := e.s.Claim(e.ctx, mapID, linkedOn); err != nil || n != 0 {
		t.Fatalf("klaim kedua: %d %v", n, err)
	}
	if b := e.balances("M1"); b != [3]int64{0, 10000, 0} {
		t.Fatalf("saldo M1 setelah evaluasi ulang %v", b)
	}
	// Mapping bukan LINKED: tidak ada klaim.
	mapID2 := e.link("M2", 1202, linkedOn)
	e.deliveryOrder(doSpec{label: "DO-2", customer: 1202, lines: line})
	e.eval("DO-2")
	_, err = e.pool.Exec(e.ctx, `UPDATE membership_customer_mappings SET status = 'SUSPENDED' WHERE id = $1`, mapID2)
	e.must(err)
	if n, err := e.s.Claim(e.ctx, mapID2, linkedOn); err != nil || n != 0 {
		t.Fatalf("klaim mapping SUSPENDED: %d %v", n, err)
	}
	e.noInvariantBreak()
}

// Unmapping: accrual yang belum siap ditukar menjadi UNCLAIMED dengan tenggat baru dan tidak diklaim otomatis oleh
// member berikutnya (MP-6). Poin yang sudah siap ditukar tetap milik member lama.
func TestReleaseAfterUnmapping(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	line := []doLine{{item: "MZ100", eligible: true, qty: "5", price: "10000"}}
	mapID := e.link("M1", 1301, e.clock)
	e.deliveryOrder(doSpec{label: "DO-T", customer: 1301, lines: line}) // belum difakturkan → tertunda
	e.deliveryOrder(doSpec{label: "DO-S", customer: 1301, status: "INVOICED", lines: line})
	e.invoice("DO-S", nil)
	e.eval("DO-T")
	e.eval("DO-S")
	if b := e.balances("M1"); b != [3]int64{5000, 5000, 0} {
		t.Fatalf("saldo awal %v", b)
	}
	unmapped := e.base.AddDate(0, 0, 10)
	_, err := e.pool.Exec(e.ctx, `UPDATE membership_customer_mappings SET status = 'UNLINKED', unlinked_at = $2 WHERE id = $1`,
		mapID, unmapped)
	e.must(err)
	n, err := e.s.Release(e.ctx, mapID, unmapped)
	e.must(err)
	if n != 1 {
		t.Fatalf("harap 1 dilepas, dapat %d", n)
	}
	st, owner, deadline := e.state("DO-T")
	if st != "UNCLAIMED" || owner != nil || deadline == nil || !deadline.Equal(unmapped.AddDate(0, 0, 90)) {
		t.Fatalf("DO-T harap UNCLAIMED tenggat base+100, dapat %s %v %v", st, owner, deadline)
	}
	if st, owner, _ := e.state("DO-S"); st != "AVAILABLE" || owner == nil || *owner != e.member("M1") {
		t.Fatalf("DO-S harap tetap milik M1, dapat %s %v", st, owner)
	}
	if b := e.balances("M1"); b != [3]int64{0, 5000, 0} {
		t.Fatalf("saldo M1 setelah unmapping %v", b)
	}
	// Member baru untuk customer yang sama tidak mengklaim accrual yang pernah dimiliki.
	pre, err := ClaimPreview(e.ctx, e.pool, e.dbID, 1301, unmapped)
	e.must(err)
	if len(pre.DOIDs) != 0 {
		t.Fatalf("accrual pernah dimiliki ikut dipratinjau: %+v", pre)
	}
	mapID2 := e.link("M2", 1301, unmapped.AddDate(0, 0, 1))
	if n, err := e.s.Claim(e.ctx, mapID2, unmapped.AddDate(0, 0, 1)); err != nil || n != 0 {
		t.Fatalf("klaim otomatis setelah unmapping: %d %v", n, err)
	}
	// Evaluasi ulang DO-T tidak mengembalikannya ke M1.
	e.eval("DO-T")
	if st, owner, _ := e.state("DO-T"); st != "UNCLAIMED" || owner != nil {
		t.Fatalf("DO-T setelah evaluasi ulang: %s %v", st, owner)
	}
	e.noInvariantBreak()
}
