package points

import (
	"fmt"
	"math/big"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// Uji emas: 21 skenario dokumen 20 (docs/20-mesin-poin/skenario.yaml) dijalankan terhadap mesin Go dan
// PostgreSQL nyata. Langkah "amount" menguji rumus §3.3; langkah evaluate/redeem/expire menguji posting §4.
// Angka yang diharapkan sama dengan yang diperiksa model_acuan.py.

const scenarioFile = "../../../docs/20-mesin-poin/skenario.yaml"

type scLine struct {
	Item         string   `yaml:"item"`
	Qty          float64  `yaml:"qty"`
	UnitPrice    *float64 `yaml:"unit_price"`
	DiscPercent  *float64 `yaml:"disc_percent"`
	CashDiscount *float64 `yaml:"cash_discount"`
	TaxAmount    *float64 `yaml:"tax_amount"`
	Eligible     bool     `yaml:"eligible"`
}

type scStep struct {
	Op      string  `yaml:"op"`
	Percent float64 `yaml:"percent"`
	Do      struct {
		HeaderDiscount *float64 `yaml:"header_discount"`
		InclusiveTax   bool     `yaml:"inclusive_tax"`
		Lines          []scLine `yaml:"lines"`
	} `yaml:"do"`
	Returns []struct {
		Item string  `yaml:"item"`
		Qty  float64 `yaml:"qty"`
	} `yaml:"returns"`
	Accrual   string    `yaml:"accrual"`
	Owner     string    `yaml:"owner"`
	Target    int64     `yaml:"target"`
	State     string    `yaml:"state"`
	Member    string    `yaml:"member"`
	Points    int64     `yaml:"points"`
	TransDate time.Time `yaml:"trans_date"`
	LinkedOn  time.Time `yaml:"linked_on"`
	Window    int       `yaml:"window_days"`
	Expect    struct {
		Eligible       *string            `yaml:"eligible"`
		EligibleBefore *string            `yaml:"eligible_before_returns"`
		Returned       *string            `yaml:"returned"`
		Target         *int64             `yaml:"target"`
		Review         string             `yaml:"review"`
		Days           *int               `yaml:"days"`
		Deadline       *time.Time         `yaml:"deadline"`
		Claimable      *bool              `yaml:"claimable"`
		Ledger         *[][]any           `yaml:"ledger"`
		Balances       map[string][]int64 `yaml:"balances"`
	} `yaml:"expect"`
}

type scenario struct {
	ID    string   `yaml:"id"`
	Title string   `yaml:"title"`
	Steps []scStep `yaml:"steps"`
}

func loadScenarios(t *testing.T) []scenario {
	t.Helper()
	raw, err := os.ReadFile(scenarioFile)
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Scenarios []scenario `yaml:"scenarios"`
	}
	if err := yaml.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Scenarios) != 21 {
		t.Fatalf("harap 21 skenario, dapat %d", len(f.Scenarios))
	}
	return f.Scenarios
}

// rat dari angka YAML. Angka uji punya paling banyak 2 desimal, jadi teks %.4f eksak.
func rat(f float64) *big.Rat {
	r, _ := new(big.Rat).SetString(fmt.Sprintf("%.4f", f))
	return r
}

func ratp(f *float64) *big.Rat {
	if f == nil {
		return nil
	}
	return rat(*f)
}

// amountDoc: langkah "amount" → masukan Compute. ID item diturunkan dari nama.
func amountDoc(st scStep) (Doc, []ReturnLine) {
	ids := map[string]int64{}
	id := func(n string) int64 {
		if _, ok := ids[n]; !ok {
			ids[n] = int64(len(ids) + 1)
		}
		return ids[n]
	}
	d := Doc{HeaderDiscount: ratp(st.Do.HeaderDiscount), InclusiveTax: ptr(st.Do.InclusiveTax)}
	for i, l := range st.Do.Lines {
		d.Lines = append(d.Lines, Line{No: i + 1, ItemID: id(l.Item), Qty: rat(l.Qty), UnitPrice: ratp(l.UnitPrice),
			DiscPercent: ratp(l.DiscPercent), CashDiscount: ratp(l.CashDiscount), Tax: ratp(l.TaxAmount), Eligible: l.Eligible})
	}
	var rs []ReturnLine
	for _, r := range st.Returns {
		rs = append(rs, ReturnLine{ReturnNo: "RT", ItemID: id(r.Item), Qty: rat(r.Qty)})
	}
	return d, rs
}

func TestGoldenScenarios(t *testing.T) {
	for _, sc := range loadScenarios(t) {
		t.Run(sc.ID, func(t *testing.T) {
			needsDB := false
			for _, st := range sc.Steps {
				needsDB = needsDB || st.Op == "evaluate" || st.Op == "redeem" || st.Op == "expire"
			}
			var e *env
			if needsDB {
				e = newEnv(t)
				e.program("INVOICE_ISSUED", 0, nil, "10")
			}
			for i, st := range sc.Steps {
				where := fmt.Sprintf("%s langkah %d (%s)", sc.ID, i+1, st.Op)
				switch st.Op {
				case "amount":
					checkAmount(t, where, st)
					continue
				case "claim":
					days := int(st.LinkedOn.Sub(st.TransDate).Hours() / 24)
					dl := ClaimDeadline(st.TransDate, st.Window)
					got := Claimable(st.TransDate, st.LinkedOn, st.Window)
					if days != *st.Expect.Days || !dl.Equal(*st.Expect.Deadline) || got != *st.Expect.Claimable {
						t.Errorf("%s: dapat hari %d tenggat %s bisa diklaim %v", where, days, dl.Format(time.DateOnly), got)
					}
					continue
				case "evaluate":
					rows := e.apply(st.Accrual, st.Owner, st.Target, st.State)
					if st.Expect.Ledger != nil {
						got := [][]any{}
						for _, r := range rows {
							got = append(got, []any{e.names[r.Member], r.Entry, r.Bucket, int(r.Points)})
						}
						want := *st.Expect.Ledger
						if want == nil {
							want = [][]any{}
						}
						if !reflect.DeepEqual(got, want) {
							t.Errorf("%s: ledger\n  harap %v\n  dapat %v", where, want, got)
						}
					}
				case "redeem":
					e.redeem(st.Member, st.Points)
				case "expire":
					e.expireAccrual(st.Member, st.Accrual)
				default:
					t.Fatalf("%s: op tidak dikenal", where)
				}
				for who, want := range st.Expect.Balances {
					got := e.balances(who)
					if !reflect.DeepEqual(got[:], want) {
						t.Errorf("%s: saldo %s [pending, available, debt] harap %v, dapat %v", where, who, want, got)
					}
				}
				for _, p := range e.invariants() {
					t.Errorf("%s: invarian: %s", where, p)
				}
			}
		})
	}
}

func checkAmount(t *testing.T, where string, st scStep) {
	t.Helper()
	d, rs := amountDoc(st)
	a := Compute(d, rs)
	if st.Expect.Review != "" {
		for _, i := range a.Issues {
			if i.Code == st.Expect.Review {
				return
			}
		}
		t.Errorf("%s: harap %s, dapat %v", where, st.Expect.Review, a.Issues)
		return
	}
	if len(a.Issues) > 0 {
		t.Errorf("%s: tidak harap perlu ditinjau, dapat %v", where, a.Issues)
		return
	}
	for name, p := range map[string]*string{"eligible": st.Expect.Eligible, "eligible_before_returns": st.Expect.EligibleBefore,
		"returned": st.Expect.Returned} {
		if p == nil {
			continue
		}
		got := map[string]*big.Rat{"eligible": a.Final, "eligible_before_returns": a.Before, "returned": a.Returned}[name]
		if Dec2(got) != *p {
			t.Errorf("%s: %s harap %s, dapat %s", where, name, *p, Dec2(got))
		}
	}
	if st.Expect.Target != nil {
		if got := Target(a.Final, rat(st.Percent)); got != *st.Expect.Target {
			t.Errorf("%s: target harap %d, dapat %d", where, *st.Expect.Target, got)
		}
	}
}

// apply memposting target dan state yang diberikan skenario langsung ke lapis posting (§4.2), melewati
// validasi §3. Validasi dan state diuji terpisah lewat Evaluate (engine_test.go).
func (e *env) apply(label, ownerName string, target int64, state string) []Row {
	e.t.Helper()
	if _, ok := e.dos[label]; !ok {
		e.deliveryOrder(doSpec{label: label})
	}
	doID := e.dos[label]
	tx, err := e.pool.Begin(e.ctx)
	e.must(err)
	defer func() { _ = tx.Rollback(e.ctx) }()
	e.must(lockDO(e.ctx, tx, doID))
	var acc *accrualRow
	if a, err := scanAccrual(tx.QueryRow(e.ctx, `SELECT `+accrualCols+` FROM point_accruals WHERE delivery_order_id = $1`, doID)); err == nil {
		acc = a
	} else if !strings.Contains(err.Error(), "no rows") {
		e.t.Fatal(err)
	}
	o := &owner{}
	if ownerName != "" {
		o.member = ptr(e.member(ownerName))
	}
	dc := &decision{state: state}
	switch state {
	case "UNCLAIMED":
		dc.claimDeadline = ptr(e.base.AddDate(0, 0, 90))
	case "ON_HOLD":
		dc.holdReason = ptr("DATABASE_DEACTIVATED")
	}
	prog := &program{id: e.progID, valueSource: "DELIVERY_ORDER", expiryPolicy: "NONE"}
	d := doRow{id: doID, dbID: e.dbID, revisionNo: 1}
	rows, err := e.s.post(e.ctx, tx, d, prog, acc, o, nil, dc, target, nil, nil, e.clock)
	if err != nil {
		e.t.Fatalf("posting %s: %v", label, err)
	}
	e.must(tx.Commit(e.ctx))
	e.clock = e.clock.Add(time.Minute) // urutan lot FIFO mengikuti waktu
	return rows
}

func (e *env) expireAccrual(member, label string) {
	e.t.Helper()
	rows, err := e.pool.Query(e.ctx, `SELECT l.id FROM point_lots l JOIN point_ledger s ON s.id = l.source_ledger_id
		JOIN point_accruals a ON a.id = s.point_accrual_id
		WHERE l.membership_id = $1 AND a.delivery_order_id = $2 AND l.remaining_points > 0`, e.member(member), e.dos[label])
	e.must(err)
	var ids []int64
	for rows.Next() {
		var id int64
		e.must(rows.Scan(&id))
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		_, err := e.s.ExpireLot(e.ctx, id)
		e.must(err)
	}
}
