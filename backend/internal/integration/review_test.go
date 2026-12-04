package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"egafood-membership/backend/internal/integration/accurate"
	"egafood-membership/backend/internal/integration/accurate/fixture"
)

// Uji sinkron untuk antrean Perlu ditinjau (I-3b1, dokumen 27 §4.2): penautan retur bertahan (RV-3), retur tanpa
// produk program ditutup otomatis (RV-4, I3b-8), dan sinkron ulang DO menandai retur yang dihapus (RV-5).

const retNoRef = 502 // SR-2026-01002 di data contoh: tanpa faktur dan nomor DO, customer 103

func (e *env) syncAll(id int64) {
	e.t.Helper()
	for _, ent := range accurate.Entities {
		if err := e.s.SyncEntity(context.Background(), id, ent, "MANUAL", nil); err != nil {
			e.t.Fatalf("sinkron %s: %v", ent, err)
		}
	}
}

func (e *env) returnRow(dbID, accID int64) (status string, doID, linked *int64, deleted bool) {
	e.t.Helper()
	if err := e.pool.QueryRow(context.Background(), `SELECT review_status, delivery_order_id, linked_delivery_order_id,
		deleted_in_source FROM sales_returns WHERE accurate_database_id = $1 AND accurate_return_id = $2`, dbID, accID).
		Scan(&status, &doID, &linked, &deleted); err != nil {
		e.t.Fatal(err)
	}
	return
}

func (e *env) mutateReturn(accID int64, fn func(*accurate.SalesReturnDoc)) {
	e.fx.Mutate(func(d *fixture.Dataset) {
		for i := range d.Databases[0].SalesReturns {
			r := &d.Databases[0].SalesReturns[i]
			if r.ID == accID {
				fn(r)
				r.LastUpdate = r.LastUpdate.Add(time.Hour)
			}
		}
	})
}

func TestReturnLinkSurvivesResync(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, tok := e.seedAdmin(allPerms, true)
	e.connect(tok)
	id := e.activate(aCipta)
	e.syncAll(id)
	if st, doID, _, _ := e.returnRow(id, retNoRef); st != "PENDING_REVIEW" || doID != nil {
		t.Fatalf("retur tanpa referensi: %s %v", st, doID)
	}
	target := e.one(`SELECT id FROM delivery_orders WHERE accurate_database_id = $1 AND do_number = 'SI-2026-01233'`, id)
	// Penautan oleh admin (yang dilakukan executor RETURN_LINK).
	if _, err := e.pool.Exec(ctx, `UPDATE sales_returns SET linked_delivery_order_id = $3, review_status = 'REVIEWED',
		reviewed_at = now(), review_note = 'DO asal dari Finance', review_since = NULL
		WHERE accurate_database_id = $1 AND accurate_return_id = $2`, id, retNoRef, target); err != nil {
		t.Fatal(err)
	}
	// Retur berubah di Accurate tetapi tetap tanpa referensi: penautan dan status tinjau bertahan.
	e.mutateReturn(retNoRef, func(r *accurate.SalesReturnDoc) { r.Lines[0].Quantity = "2" })
	if err := e.s.SyncEntity(ctx, id, accurate.SalesReturn, "MANUAL", nil); err != nil {
		t.Fatal(err)
	}
	st, doID, linked, _ := e.returnRow(id, retNoRef)
	if st != "REVIEWED" || doID != nil || linked == nil || *linked != target {
		t.Fatalf("setelah sinkron ulang: %s %v %v", st, doID, linked)
	}
	if n := e.one(`SELECT count(*) FROM sales_return_lines l JOIN sales_returns r ON r.id = l.sales_return_id
		WHERE r.accurate_database_id = $1 AND r.accurate_return_id = $2 AND l.quantity = 2`, id, retNoRef); n != 1 {
		t.Fatal("baris retur tidak diperbarui")
	}
	// Accurate kini menyebut DO sendiri: referensi Accurate dipakai, penautan dicatat tidak berlaku.
	e.mutateReturn(retNoRef, func(r *accurate.SalesReturnDoc) { r.InvoiceNumber = "SI-2026-01234" })
	if err := e.s.SyncEntity(ctx, id, accurate.SalesReturn, "MANUAL", nil); err != nil {
		t.Fatal(err)
	}
	_, doID, linked, _ = e.returnRow(id, retNoRef)
	other := e.one(`SELECT id FROM delivery_orders WHERE accurate_database_id = $1 AND do_number = 'SI-2026-01234'`, id)
	if doID == nil || *doID != other || linked == nil {
		t.Fatalf("referensi Accurate: %v, tautan %v", doID, linked)
	}
	if n := e.one(`SELECT count(*) FROM audit_logs WHERE action = 'sales_return.link_superseded' AND accurate_database_id = $1`,
		id); n != 1 {
		t.Fatalf("audit link_superseded %d", n)
	}
}

func TestReturnWithoutProgramItemAutoCloses(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	adminID, tok := e.seedAdmin(allPerms, true)
	e.connect(tok)
	id := e.activate(aCipta)
	// Poin berjalan (I3b-8: tutup otomatis hanya saat produk program sudah dikonfigurasi dan poin berjalan).
	if _, err := e.pool.Exec(ctx, `UPDATE accurate_databases SET point_processing_status = 'RUNNING',
		point_processing_pause_reason = NULL WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	e.syncAll(id)
	if st, _, _, _ := e.returnRow(id, retNoRef); st != "NOT_REQUIRED" {
		t.Fatalf("retur tanpa produk program: %s, harap NOT_REQUIRED", st)
	}
	// Barang retur menjadi produk program: retur yang berubah masuk antrean lagi.
	var prog int64
	if err := e.pool.QueryRow(ctx, `INSERT INTO loyalty_programs (public_id, code, name, status, effective_from, effective_to,
		  claim_window_days, activation_basis, value_source, expiry_policy)
		VALUES ($1, $2, 'Program Uji Retur', 'ACTIVE', '2026-01-01', '2026-12-31', 90, 'INVOICE_ISSUED', 'SALES_INVOICE', 'NONE') RETURNING id`,
		uuid.New(), "UJI_RETUR_"+strings.ToUpper(uuid.NewString()[:8])).Scan(&prog); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO eligible_products (program_id, accurate_database_id, accurate_item_id,
		effective_from, created_by_admin_id) VALUES ($1, $2, 201, '2026-01-01', $3)`, prog, id, adminID); err != nil {
		t.Fatal(err)
	}
	e.mutateReturn(retNoRef, func(r *accurate.SalesReturnDoc) { r.Lines[0].Quantity = "3" })
	if err := e.s.SyncEntity(ctx, id, accurate.SalesReturn, "MANUAL", nil); err != nil {
		t.Fatal(err)
	}
	if st, _, _, _ := e.returnRow(id, retNoRef); st != "PENDING_REVIEW" {
		t.Fatalf("retur produk program: %s, harap PENDING_REVIEW", st)
	}
	if n := e.one(`SELECT count(*) FROM sales_returns WHERE accurate_database_id = $1 AND accurate_return_id = $2
		AND review_since IS NOT NULL`, id, retNoRef); n != 1 {
		t.Fatal("review_since tidak diisi")
	}
	// Admin mengabaikan retur: sinkron berikutnya tidak membukanya lagi.
	if _, err := e.pool.Exec(ctx, `UPDATE sales_returns SET review_status = 'IGNORED', reviewed_at = now(),
		review_note = 'bukan retur program', review_since = NULL WHERE accurate_database_id = $1 AND accurate_return_id = $2`,
		id, retNoRef); err != nil {
		t.Fatal(err)
	}
	e.mutateReturn(retNoRef, func(r *accurate.SalesReturnDoc) { r.Lines[0].Quantity = "4" })
	if err := e.s.SyncEntity(ctx, id, accurate.SalesReturn, "MANUAL", nil); err != nil {
		t.Fatal(err)
	}
	if st, _, _, _ := e.returnRow(id, retNoRef); st != "IGNORED" {
		t.Fatalf("retur diabaikan dibuka lagi: %s", st)
	}
}

func TestDOSyncMarksDeletedReturn(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	adminID, tok := e.seedAdmin(allPerms, true)
	e.connect(tok)
	id := e.activate(aCipta)
	e.syncAll(id)
	doID := e.one(`SELECT id FROM delivery_orders WHERE accurate_database_id = $1 AND do_number = 'SI-2026-00231'`, id)
	if _, doRef, _, deleted := e.returnRow(id, 501); doRef == nil || *doRef != doID || deleted {
		t.Fatal("retur SR-2026-01001 harus menunjuk DO-2026-00231")
	}
	// Retur dihapus di Accurate: sinkron biasa tidak mendeteksinya (P-15), sinkron ulang DO mendeteksinya (RV-5).
	e.fx.Mutate(func(d *fixture.Dataset) {
		rs := d.Databases[0].SalesReturns
		d.Databases[0].SalesReturns = rs[1:]
	})
	if err := e.s.SyncDeliveryOrder(ctx, doID, adminID); err != nil {
		t.Fatal(err)
	}
	if _, _, _, deleted := e.returnRow(id, 501); !deleted {
		t.Fatal("retur yang dihapus di Accurate tidak ditandai")
	}
	if n := e.one(`SELECT count(*) FROM audit_logs WHERE action = 'sales_return.deleted_in_source' AND accurate_database_id = $1`,
		id); n != 1 {
		t.Fatalf("audit retur terhapus %d", n)
	}
	if n := e.one(`SELECT count(*) FROM sync_runs WHERE accurate_database_id = $1 AND trigger_type = 'MANUAL'
		AND triggered_by_admin_id = $2 AND entity = 'SALES_INVOICE' AND status = 'SUCCEEDED'`, id, adminID); n != 1 {
		t.Fatalf("run sinkron ulang DO %d", n)
	}
	// DO ditandai belum dievaluasi agar mesin menghitung ulang tanpa retur itu.
	if n := e.one(`SELECT count(*) FROM delivery_orders WHERE id = $1 AND last_evaluated_at IS NULL`, doID); n != 1 {
		t.Fatal("DO tidak diantrekan ulang")
	}
	// Sinkron ulang kedua: retur sudah ditandai, tidak ada perubahan.
	if err := e.s.SyncDeliveryOrder(ctx, doID, adminID); err != nil {
		t.Fatal(err)
	}
	if n := e.one(`SELECT count(*) FROM audit_logs WHERE action = 'sales_return.deleted_in_source' AND accurate_database_id = $1`,
		id); n != 1 {
		t.Fatalf("audit retur terhapus ganda %d", n)
	}
}
