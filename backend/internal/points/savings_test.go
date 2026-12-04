package points

import (
	"math/big"
	"testing"
	"time"
)

func ratS(s string) *big.Rat {
	r, _ := new(big.Rat).SetString(s)
	return r
}

// Allocate: urutan tanggal faktur lalu id; poin = selisih floor kumulatif; sisa = pecahan menuju poin berikutnya.
func TestAllocate(t *testing.T) {
	d0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	docs := []SavingsDoc{
		{DOID: 3, TransDate: d0.AddDate(0, 0, 2), Contrib: ratS("0.5")},
		{DOID: 2, TransDate: d0, Contrib: ratS("0.6")},
		{DOID: 1, TransDate: d0, Contrib: ratS("0.6")},
		{DOID: 4, TransDate: d0.AddDate(0, 0, 3), Contrib: ratS("2.75")},
	}
	got, rest := Allocate(docs)
	// Urutan 1 (0.6), 2 (1.2), 3 (1.7), 4 (4.45).
	want := map[int64]int64{1: 0, 2: 1, 3: 0, 4: 3}
	for id, w := range want {
		if got[id] != w {
			t.Fatalf("faktur %d: harap %d, dapat %d (%v)", id, w, got[id], got)
		}
	}
	if rest.Cmp(ratS("0.45")) != 0 {
		t.Fatalf("sisa %s", rest.FloatString(4))
	}
	if got, rest := Allocate(nil); len(got) != 0 || rest.Sign() != 0 {
		t.Fatalf("kosong: %v %s", got, rest.FloatString(2))
	}
	if Standalone(ratS("12000000"), ratS("5000000")) != 2 || Standalone(ratS("4999999.99"), ratS("5000000")) != 0 {
		t.Fatal("Standalone")
	}
	if Contribution(ratS("100"), nil).Sign() != 0 || Contribution(ratS("-1"), ratS("10")).Sign() != 0 {
		t.Fatal("Contribution kosong/negatif harus 0")
	}
}

// Pola tabungan lewat Evaluate (V1-6): faktur di bawah Rupiah per poin tetap tercatat dengan 0 poin, faktur
// berikutnya menggenapkan; retur faktur lama menggeser poin faktur sesudahnya dalam transaksi yang sama.
func TestSavingsAccumulates(t *testing.T) {
	e := newEnv(t)
	e.program("INVOICE_ISSUED", 0, nil, "10")
	_, err := e.pool.Exec(e.ctx, `UPDATE point_rule_versions SET rupiah_per_point = 5000000 WHERE program_id = $1`, e.progID)
	e.must(err)
	e.link("M1", 1401, e.clock)
	toward := func(want string) {
		t.Helper()
		s, err := MemberSavings(e.ctx, e.pool, e.member("M1"), e.base.AddDate(0, 0, 1)) // hari dalam periode program
		e.must(err)
		if s.RupiahPerPoint == nil || s.RupiahPerPoint.Cmp(ratS("5000000")) != 0 || s.Toward.Cmp(ratS(want)) != 0 {
			t.Fatalf("tabungan: harap %s, dapat %v %v", want, s.RupiahPerPoint, s.Toward)
		}
	}
	line := func(qty string) []doLine { return []doLine{{item: "MZ100", eligible: true, qty: qty, price: "10000"}} }

	// Faktur A Rp3 jt → 0 poin, tetap punya accrual AVAILABLE.
	e.deliveryOrder(doSpec{label: "A", customer: 1401, lines: line("300")})
	if r := e.eval("A"); r.State != "AVAILABLE" || r.Target != 0 || len(r.Rows) != 0 {
		t.Fatalf("A: %s %d %v", r.State, r.Target, rowsOf(e, r))
	}
	toward("3000000.00")
	// Faktur B Rp3 jt → kumulatif Rp6 jt → 1 poin.
	e.deliveryOrder(doSpec{label: "B", customer: 1401, day: 1, lines: line("300")})
	r := e.eval("B")
	if r.Target != 1 {
		t.Fatalf("B: target %d", r.Target)
	}
	sameRows(t, "B", rowsOf(e, r), []any{"M1", "EARNING", "AVAILABLE", int64(1)})
	toward("1000000.00")
	// Retur 150 unit faktur A → A Rp1,5 jt, kumulatif Rp4,5 jt → poin B ditarik lewat rebalance.
	e.salesReturn("A", "RT-A", "MZ100", "150")
	e.eval("A")
	if a := e.accrual("B"); a.target != 0 {
		t.Fatalf("B setelah retur A: %+v", a)
	}
	if b := e.balances("M1"); b != [3]int64{0, 0, 0} {
		t.Fatalf("saldo setelah retur %v", b)
	}
	toward("4500000.00")
	// Faktur C Rp5 jt → kumulatif Rp9,5 jt → 1 poin, sisa Rp4,5 jt.
	e.deliveryOrder(doSpec{label: "C", customer: 1401, day: 2, lines: line("500")})
	if r := e.eval("C"); r.Target != 1 {
		t.Fatalf("C: target %d", r.Target)
	}
	toward("4500000.00")
	if b := e.balances("M1"); b != [3]int64{0, 1, 0} {
		t.Fatalf("saldo akhir %v", b)
	}
	// Faktur belum diklaim: nilai berdiri sendiri (V1-7).
	e.deliveryOrder(doSpec{label: "U", customer: 1499, lines: line("1200")})
	if r := e.eval("U"); r.State != "UNCLAIMED" || r.Target != 2 {
		t.Fatalf("U: %s %d", r.State, r.Target)
	}
	e.noInvariantBreak()
}
