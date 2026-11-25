package points

import (
	"math/big"
	"testing"
)

func r(s string) *big.Rat { v, _ := new(big.Rat).SetString(s); return v }

// Dua kasus retur yang tidak tercakup model acuan (dokumen 26 I3a-2).
func TestComputeReturnEdgeCases(t *testing.T) {
	no := false
	d := Doc{InclusiveTax: &no, Lines: []Line{
		{No: 1, ItemID: 1, Qty: r("50"), UnitPrice: r("10000"), Eligible: true},
		{No: 2, ItemID: 2, Qty: r("10"), UnitPrice: r("5000")},
	}}
	// Retur produk bukan program tidak dianggap melebihi DO dan tidak mengurangi nilai.
	a := Compute(d, []ReturnLine{{ReturnNo: "RT-1", ItemID: 2, Qty: r("4")}})
	if len(a.Issues) != 0 || Dec2(a.Final) != "500000.00" {
		t.Fatalf("retur non-program: %v %s", a.Issues, Dec2(a.Final))
	}
	// Dua retur atas baris yang sama memakai sisa qty baris; total melebihi qty DO → NEEDS_REVIEW.
	a = Compute(d, []ReturnLine{{ReturnNo: "RT-1", ItemID: 1, Qty: r("30")}, {ReturnNo: "RT-2", ItemID: 1, Qty: r("30")}})
	if len(a.Issues) != 1 || a.Issues[0].Code != IssueReturnExceeds {
		t.Fatalf("dua retur: %v", a.Issues)
	}
	a = Compute(d, []ReturnLine{{ReturnNo: "RT-1", ItemID: 1, Qty: r("30")}, {ReturnNo: "RT-2", ItemID: 1, Qty: r("20")}})
	if len(a.Issues) != 0 || Dec2(a.Final) != "0.00" {
		t.Fatalf("dua retur penuh: %v %s", a.Issues, Dec2(a.Final))
	}
	// inclusive_tax kosong pada DO berproduk program → tidak ditebak.
	a = Compute(Doc{Lines: d.Lines}, nil)
	if len(a.Issues) != 1 || a.Issues[0].Detail != "inclusive_tax" {
		t.Fatalf("pajak tidak diketahui: %v", a.Issues)
	}
}

func TestMoneyHalfUp(t *testing.T) {
	for in, want := range map[string]string{"1.005": "1.01", "1.004": "1.00", "-1.005": "-1.01", "453888.885": "453888.89"} {
		if got := Dec2(Money(r(in))); got != want {
			t.Errorf("Money(%s) = %s, harap %s", in, got, want)
		}
	}
}
