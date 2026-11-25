package integration

import (
	"context"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Uji tahap 2 aktivasi (I3b-3, I3b-8, dokumen 32).

type fakeEval struct{ batches []int64 }

func (f *fakeEval) Enqueue(context.Context, pgx.Tx, string, ...int64) error { return nil }
func (f *fakeEval) QueueBatch(_ context.Context, _ pgx.Tx, dbID int64) error {
	f.batches = append(f.batches, dbID)
	return nil
}

func TestPointsStart(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ev := &fakeEval{}
	e.s.SetEvaluator(ev)
	_, tok := e.seedAdmin(allPerms, true)
	_, viewer := e.seedAdmin([]string{"accurate.databases:view"}, true)
	e.connect(tok)
	id := e.activate(aCipta)
	_, pub := e.db(aCipta)
	e.syncAll(id)
	if st, _, _, _ := e.returnRow(id, retNoRef); st != "PENDING_REVIEW" {
		t.Fatalf("retur tanpa referensi selama poin dijeda: %s", st)
	}
	path := "/admin/integrations/accurate/databases/" + pub.String() + "/points/start"
	idem := func() []string { return []string{"Idempotency-Key", uniq("idem-points-start-")} }

	e.expect(e.do("POST", path, viewer, nil, idem()...), 403, "FORBIDDEN")
	e.expect(e.do("POST", path, tok, nil), 422, "VALIDATION_FAILED")
	r := e.do("POST", path, tok, nil, idem()...)
	e.expect(r, 422, "NOT_READY")

	// Detail database memuat kesiapan.
	d := e.do("GET", "/admin/integrations/accurate/databases/"+pub.String(), tok, nil)
	e.expect(d, 200, "")
	rd, _ := d.data()["points_readiness"].(map[string]any)
	if rd == nil || rd["ready"] != false || rd["startable"] != true {
		t.Fatalf("kesiapan: %s", d.Raw)
	}

	// Program berlaku dengan satu produk program yang bukan barang di retur tanpa referensi.
	base := time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(rand.Int64N(300_000))*3)
	var prog, item int64
	if err := e.pool.QueryRow(ctx, `INSERT INTO loyalty_programs (public_id, code, name, status, effective_from, effective_to,
		  claim_window_days, activation_basis, value_source, expiry_policy)
		VALUES ($1, $2, 'Program Uji', 'ACTIVE', $3, $3, 90, 'INVOICE_ISSUED', 'DELIVERY_ORDER', 'NONE') RETURNING id`,
		uuid.New(), fmt.Sprintf("UJI_%d", rand.Int64N(1<<62)), base).Scan(&prog); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT i.accurate_item_id FROM accurate_items i WHERE i.accurate_database_id = $1
		AND i.accurate_item_id NOT IN (SELECT l.accurate_item_id FROM sales_return_lines l JOIN sales_returns r
		  ON r.id = l.sales_return_id WHERE r.accurate_database_id = $1) ORDER BY i.id LIMIT 1`, id).Scan(&item); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO eligible_products (program_id, accurate_database_id, accurate_item_id,
		effective_from, created_by_admin_id) VALUES ($1, $2, $3, '2026-01-01', (SELECT min(id) FROM admin_users))`,
		prog, id, item); err != nil {
		t.Fatal(err)
	}

	// Retur tanpa referensi yang memuat produk program tetap menunggu ditinjau.
	var kept int64
	if err := e.pool.QueryRow(ctx, `INSERT INTO sales_returns (accurate_database_id, accurate_return_id, return_number,
		trans_date, review_status, review_since) VALUES ($1, $2, $3, '2026-11-20', 'PENDING_REVIEW', now()) RETURNING id`,
		id, rand.Int64N(1<<40), uniq("SR-UJI-")).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO sales_return_lines (sales_return_id, line_no, accurate_item_id, quantity)
		VALUES ($1, 1, $2, 1)`, kept, item); err != nil {
		t.Fatal(err)
	}

	r = e.do("POST", path, tok, nil, idem()...)
	e.expect(r, 200, "")
	var keptStatus string
	if err := e.pool.QueryRow(ctx, `SELECT review_status FROM sales_returns WHERE id = $1`, kept).Scan(&keptStatus); err != nil ||
		keptStatus != "PENDING_REVIEW" {
		t.Fatalf("retur dengan produk program harus tetap ditinjau, dapat %s %v", keptStatus, err)
	}
	if r.data()["point_processing_status"] != "RUNNING" {
		t.Fatalf("status poin: %s", r.Raw)
	}
	if len(ev.batches) != 1 || ev.batches[0] != id {
		t.Fatalf("evaluate_batch: %v", ev.batches)
	}
	if st, _, _, _ := e.returnRow(id, retNoRef); st != "NOT_REQUIRED" {
		t.Fatalf("I3b-8: retur tanpa produk program harus ditutup saat poin dinyalakan, dapat %s", st)
	}
	if n := e.audits("accurate_database.points_start"); n < 1 {
		t.Fatal("audit tahap 2 tidak tercatat")
	}
	// Mengulang tidak mengantrekan dua kali.
	e.expect(e.do("POST", path, tok, nil, idem()...), 409, "STATE_CONFLICT")
	if len(ev.batches) != 1 {
		t.Fatalf("batch ganda: %v", ev.batches)
	}
	// Program dirapikan agar tidak menjadi program berlaku bagi uji lain.
	if _, err := e.pool.Exec(ctx, `UPDATE loyalty_programs SET status = 'ENDED' WHERE id = $1`, prog); err != nil {
		t.Fatal(err)
	}
}
