package points

import (
	"fmt"
	"math/big"
)

// Perhitungan nilai satu DO (dokumen 20 §3.3). Semua angka memakai bilangan rasional eksak; pembulatan ke
// 2 desimal memakai half-up (Phase 1 B §B7.7). Fungsi di file ini murni: tanpa database dan tanpa jam.

// Line: satu baris DO. Nilai nil berarti kosong di dokumen sumber.
type Line struct {
	No           int
	ItemID       int64
	Qty          *big.Rat
	UnitPrice    *big.Rat
	DiscPercent  *big.Rat
	CashDiscount *big.Rat
	Tax          *big.Rat
	Eligible     bool // produk program pada trans_date
}

// ReturnLine: satu baris retur yang menunjuk DO ini.
type ReturnLine struct {
	ReturnNo string
	ItemID   int64
	Qty      *big.Rat
}

// Doc: data DO yang dibutuhkan rumus.
type Doc struct {
	HeaderDiscount *big.Rat // nil = tidak ada diskon faktur
	InclusiveTax   *bool    // nil = tidak diketahui
	Lines          []Line
}

// Issue: alasan NEEDS_REVIEW. Rumus tidak menebak data yang tidak ada (R-02).
type Issue struct {
	Code   string `json:"code"`
	Line   int    `json:"line,omitempty"`
	ItemID int64  `json:"item_id,omitempty"`
	Detail string `json:"detail"`
}

const (
	IssueIncomplete    = "INCOMPLETE_DATA"
	IssueReturnExceeds = "RETURN_EXCEEDS_DO"
)

// LineResult: hasil per baris, disimpan ke delivery_order_lines.
type LineResult struct {
	No         int
	IsEligible bool
	Gross      *big.Rat
	Net        *big.Rat
	Alloc      *big.Rat
	Eligible   *big.Rat
}

// Amount: hasil §3.3. Issues tidak kosong → NEEDS_REVIEW dan angka lain tidak dipakai.
type Amount struct {
	Lines    []LineResult
	Gross    *big.Rat // Σ bruto semua baris
	Before   *big.Rat // nilai dihitung sebelum retur
	Returned *big.Rat
	Final    *big.Rat
	Issues   []Issue
}

var hundred = big.NewRat(100, 1)

// Money membulatkan ke 2 desimal, half-up (menjauhi nol pada .5).
func Money(r *big.Rat) *big.Rat {
	x := new(big.Rat).Mul(r, hundred)
	num, den := new(big.Int).Set(x.Num()), x.Denom()
	neg := num.Sign() < 0
	num.Abs(num)
	q, m := new(big.Int).QuoRem(num, den, new(big.Int))
	if new(big.Int).Mul(m, big.NewInt(2)).Cmp(den) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if neg {
		q.Neg(q)
	}
	return new(big.Rat).SetFrac(q, big.NewInt(100))
}

func zero() *big.Rat { return new(big.Rat) }

func minRat(a, b *big.Rat) *big.Rat {
	if a.Cmp(b) <= 0 {
		return new(big.Rat).Set(a)
	}
	return new(big.Rat).Set(b)
}

// Compute menjalankan rumus §3.3 untuk satu DO beserta returnya.
func Compute(d Doc, returns []ReturnLine) Amount {
	out := Amount{Gross: zero(), Before: zero(), Returned: zero(), Final: zero()}
	type work struct {
		LineResult
		qty      *big.Rat
		itemID   int64
		eligible bool
		tax      *big.Rat
	}
	ws := make([]*work, 0, len(d.Lines))
	for _, l := range d.Lines {
		if l.UnitPrice == nil {
			out.Issues = append(out.Issues, Issue{Code: IssueIncomplete, Line: l.No, ItemID: l.ItemID, Detail: "unit_price"})
			continue
		}
		gross := Money(new(big.Rat).Mul(l.Qty, l.UnitPrice))
		var disc *big.Rat
		switch {
		case l.CashDiscount != nil:
			disc = Money(l.CashDiscount)
		case l.DiscPercent != nil:
			disc = Money(new(big.Rat).Quo(new(big.Rat).Mul(gross, l.DiscPercent), hundred))
		default:
			disc = zero()
		}
		ws = append(ws, &work{LineResult: LineResult{No: l.No, IsEligible: l.Eligible, Gross: gross, Net: new(big.Rat).Sub(gross, disc), Alloc: zero(),
			Eligible: zero()}, qty: l.Qty, itemID: l.ItemID, eligible: l.Eligible, tax: l.Tax})
	}
	if len(out.Issues) > 0 {
		return out
	}
	header := zero()
	if d.HeaderDiscount != nil {
		header = Money(d.HeaderDiscount)
	}
	totalNet := zero()
	for _, w := range ws {
		totalNet.Add(totalNet, w.Net)
		out.Gross.Add(out.Gross, w.Gross)
	}
	if totalNet.Sign() != 0 && header.Sign() != 0 {
		allocated := zero()
		for _, w := range ws {
			w.Alloc = Money(new(big.Rat).Quo(new(big.Rat).Mul(header, w.Net), totalNet))
			allocated.Add(allocated, w.Alloc)
		}
		// MP-4: sisa pembulatan ke baris neto terbesar; jika sama besar, nomor baris terkecil.
		if rest := new(big.Rat).Sub(header, allocated); rest.Sign() != 0 {
			best := ws[0]
			for _, w := range ws[1:] {
				if w.Net.Cmp(best.Net) > 0 {
					best = w
				}
			}
			best.Alloc.Add(best.Alloc, rest)
		}
	}
	anyEligible := false
	for _, w := range ws {
		anyEligible = anyEligible || w.eligible
	}
	if anyEligible && d.InclusiveTax == nil {
		out.Issues = append(out.Issues, Issue{Code: IssueIncomplete, Detail: "inclusive_tax"})
		return out
	}
	for _, w := range ws {
		if !w.eligible {
			continue
		}
		base := new(big.Rat).Sub(w.Net, w.Alloc)
		if *d.InclusiveTax {
			if w.tax == nil {
				out.Issues = append(out.Issues, Issue{Code: IssueIncomplete, Line: w.No, ItemID: w.itemID, Detail: "tax_amount"})
				continue
			}
			base.Sub(base, Money(w.tax)) // TD-28: nilai pajak dari dokumen, tanpa tarif di kode
		}
		w.Eligible = base
	}
	if len(out.Issues) > 0 {
		return out
	}
	for _, w := range ws {
		out.Before.Add(out.Before, w.Eligible)
	}
	// Retur: qty dicocokkan ke baris DO dengan item sama, berurutan, dan sisa qty baris dibawa antarretur.
	// Baris bukan produk program ikut menampung qty retur (nilainya 0), agar retur produk lain tidak
	// dianggap melebihi DO.
	left := make([]*big.Rat, len(ws))
	for i, w := range ws {
		left[i] = new(big.Rat).Set(w.qty)
	}
	for _, r := range returns {
		remaining := new(big.Rat).Set(r.Qty)
		for i, w := range ws {
			if w.itemID != r.ItemID || remaining.Sign() <= 0 || left[i].Sign() <= 0 {
				continue
			}
			take := minRat(remaining, left[i])
			if w.eligible && w.qty.Sign() != 0 {
				out.Returned.Add(out.Returned, Money(new(big.Rat).Quo(new(big.Rat).Mul(w.Eligible, take), w.qty)))
			}
			left[i].Sub(left[i], take)
			remaining.Sub(remaining, take)
		}
		if remaining.Sign() > 0 {
			out.Issues = append(out.Issues, Issue{Code: IssueReturnExceeds, ItemID: r.ItemID,
				Detail: fmt.Sprintf("retur %s melebihi qty faktur sebanyak %s", r.ReturnNo, remaining.FloatString(4))})
		}
	}
	for _, w := range ws {
		out.Lines = append(out.Lines, w.LineResult)
	}
	if len(out.Issues) > 0 {
		return out
	}
	out.Final = new(big.Rat).Sub(out.Before, out.Returned)
	if out.Final.Sign() < 0 {
		out.Final = zero()
	}
	return out
}

// Target: floor(nilai × persen / 100), sekali per DO (OBD-16).
func Target(amount, percent *big.Rat) int64 {
	x := new(big.Rat).Quo(new(big.Rat).Mul(amount, percent), hundred)
	q := new(big.Int).Quo(x.Num(), x.Denom()) // nilai tidak negatif, jadi pembagian bulat = floor
	return q.Int64()
}

// ParseDecimal membaca angka desimal dari teks (NUMERIC PostgreSQL). Kosong → nil.
func ParseDecimal(s *string) (*big.Rat, error) {
	if s == nil {
		return nil, nil
	}
	r, ok := new(big.Rat).SetString(*s)
	if !ok {
		return nil, fmt.Errorf("angka tidak valid: %q", *s)
	}
	return r, nil
}

// Dec2 menulis angka dengan 2 desimal (untuk kolom NUMERIC(18,2) dan JSON).
func Dec2(r *big.Rat) string { return r.FloatString(2) }
