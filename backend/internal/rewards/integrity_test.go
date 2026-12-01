package rewards

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// EC-RD2: penukaran bersamaan dengan koreksi poin. Koreksi memegang kunci baris saldo (urutan kunci sama dengan
// modul poin: saldo dulu); penukaran harus menunggu, lalu membaca keadaan sesudah koreksi. Di sini koreksi
// mencatat utang, jadi penukaran ditolak PENDING_CORRECTION (I5-4) tanpa memotong poin atau stok.
func TestRedeemDuringCorrection(t *testing.T) {
	e := newEnv(t)
	x := e.reward(reward{name: "Saat koreksi", points: 80, stock: 5})
	m := e.member("CUSTOMER", true)
	e.grant(m, 100, nil)

	tx, err := e.pool.Begin(e.ctx)
	e.must(err)
	defer func() { _ = tx.Rollback(e.ctx) }()
	var before int64
	e.must(tx.QueryRow(e.ctx, `SELECT point_debt FROM point_balances WHERE membership_id = $1 FOR UPDATE`, m.ms).Scan(&before))
	_, err = tx.Exec(e.ctx, `INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points,
		  bucket_balance_before, bucket_balance_after, source_type, reason, idempotency_key, created_by_type, created_by_id)
		VALUES ($1, $2, 'DEBT_RECORDED', 'DEBT', 30, $3::bigint, $3::bigint + 30, 'MANUAL_ADJUSTMENT', 'uji koreksi', $4, 'ADMIN', $5)`,
		uuid.New(), m.ms, before, uniq("UJI-KOREKSI-"), e.adminID)
	e.must(err)
	_, err = tx.Exec(e.ctx, `UPDATE point_balances SET point_debt = point_debt + 30 WHERE membership_id = $1`, m.ms)
	e.must(err)

	done := make(chan resp, 1)
	go func() { done <- e.redeem(m, x, "", nil) }()
	select {
	case r := <-done:
		t.Fatalf("penukaran tidak menunggu kunci saldo: %s", r.Raw)
	case <-time.After(400 * time.Millisecond):
	}
	e.must(tx.Commit(e.ctx))
	select {
	case r := <-done:
		e.expect(r, 409, "PENDING_CORRECTION")
	case <-time.After(10 * time.Second):
		t.Fatal("penukaran tidak selesai setelah koreksi")
	}
	if e.available(m) != 100 || e.stock(x) != 5 {
		t.Fatalf("poin %d, stok %d", e.available(m), e.stock(x))
	}
	e.reconciled(m)

	// Koreksi yang dibatalkan (rollback) tidak meninggalkan jejak: penukaran berikutnya berjalan.
	n := e.member("CUSTOMER", true)
	e.grant(n, 100, nil)
	tx2, err := e.pool.Begin(e.ctx)
	e.must(err)
	_, err = tx2.Exec(e.ctx, `SELECT 1 FROM point_balances WHERE membership_id = $1 FOR UPDATE`, n.ms)
	e.must(err)
	go func() { done <- e.redeem(n, x, "", nil) }()
	time.Sleep(200 * time.Millisecond)
	e.must(tx2.Rollback(e.ctx))
	r := <-done
	e.expect(r, 201, "")
	if e.available(n) != 20 || e.stock(x) != 4 {
		t.Fatalf("poin %d, stok %d", e.available(n), e.stock(x))
	}
	e.reconciled(n)
}

// Aturan tabel 0007: riwayat status dan pergerakan stok hanya bisa ditambah. Role aplikasi tidak punya hak UPDATE
// dan DELETE (0009); trigger forbid_mutation menjadi lapisan kedua untuk role lain. Keduanya SQLSTATE 42501.
func TestAppendOnly(t *testing.T) {
	e := newEnv(t)
	x := e.reward(reward{name: "Append-only", points: 10, stock: 2})
	m := e.member("CUSTOMER", true)
	e.grant(m, 50, nil)
	r := e.redeem(m, x, "", nil)
	e.expect(r, 201, "")
	id := r.data()["id"]
	for _, q := range []string{
		`UPDATE redemption_status_history SET note = 'ubah' WHERE redemption_id = (SELECT id FROM redemptions WHERE public_id = $1)`,
		`DELETE FROM redemption_status_history WHERE redemption_id = (SELECT id FROM redemptions WHERE public_id = $1)`,
		`UPDATE reward_stock_movements SET note = 'ubah' WHERE redemption_id = (SELECT id FROM redemptions WHERE public_id = $1)`,
		`DELETE FROM reward_stock_movements WHERE redemption_id = (SELECT id FROM redemptions WHERE public_id = $1)`,
	} {
		_, err := e.pool.Exec(e.ctx, q, id)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" {
			t.Fatalf("%s: harus ditolak 42501, dapat %v", q, err)
		}
	}
}
