package points

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Wallet: saldo satu member untuk penukaran reward (Phase 1 §B8, dokumen 37). Dibuka di awal transaksi pemanggil:
// saldo member dikunci lebih dulu, baru baris lain (reward) dikunci pemanggil (urutan kunci dokumen 20 §4.6,
// EC-RD1, EC-RD2). Close menulis saldo yang berubah.
type Wallet struct {
	b *book
	m int64
}

// ErrNoRefundGrace: pengembalian menyentuh lot yang sudah kedaluwarsa, tetapi lama tenggangnya belum diatur
// (I5-6, kunci redemption.refund_grace_days).
var ErrNoRefundGrace = errors.New("lama tenggang pengembalian poin belum diatur")

// OpenWallet mengunci saldo member dalam tx.
func (s *Service) OpenWallet(ctx context.Context, tx pgx.Tx, membershipID int64) (*Wallet, error) {
	b := newBook(tx, s.now())
	if err := b.lockMembers(ctx, membershipID); err != nil {
		return nil, err
	}
	return &Wallet{b: b, m: membershipID}, nil
}

// Available: poin siap ditukar. Debt: koreksi tertunda (OBD-13).
func (w *Wallet) Available() int64 { return w.b.bal[w.m].available }
func (w *Wallet) Debt() int64      { return w.b.bal[w.m].debt }

// Redeem memotong poin siap ditukar untuk satu penukaran: ledger REDEMPTION lalu lot FIFO (kedaluwarsa paling
// dekat dulu). Pemanggil sudah memeriksa saldo; saldo kurang tetap ditolak di sini.
func (w *Wallet) Redeem(ctx context.Context, redemptionID, pts int64, key string) error {
	bal := w.b.bal[w.m]
	if pts <= 0 {
		return fmt.Errorf("penukaran %d poin", pts)
	}
	if bal.available < pts {
		return ErrInsufficientBalance
	}
	id, err := w.insert(ctx, "REDEMPTION", -pts, redemptionID, key)
	if err != nil {
		return err
	}
	bal.add(AVAILABLE, -pts)
	bal.redeemed += pts
	return w.b.consume(ctx, w.m, pts, 0, id)
}

// Refund mengembalikan seluruh poin satu penukaran (tolak atau batal): ledger REDEMPTION_REVERSAL, lalu poin
// kembali ke lot asalnya. Bagian dari lot yang sudah kedaluwarsa menjadi satu lot baru dengan masa tenggang
// graceDays hari (I5-6, rekomendasi OBD-32). Setelah itu utang dilunasi bila ada (MP-3). Mengembalikan jumlah poin.
func (w *Wallet) Refund(ctx context.Context, redemptionID int64, key string, graceDays *int64) (int64, error) {
	var spentLedger, spent int64
	if err := w.b.tx.QueryRow(ctx, `SELECT id, -points FROM point_ledger
		WHERE redemption_id = $1 AND entry_type = 'REDEMPTION'`, redemptionID).Scan(&spentLedger, &spent); err != nil {
		return 0, err
	}
	var refunded bool
	if err := w.b.tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM point_ledger WHERE redemption_id = $1
		AND entry_type = 'REDEMPTION_REVERSAL')`, redemptionID).Scan(&refunded); err != nil {
		return 0, err
	}
	if refunded {
		return 0, fmt.Errorf("penukaran %d sudah dikembalikan", redemptionID)
	}
	rows, err := w.b.tx.Query(ctx, `SELECT c.lot_id, sum(c.points)::bigint, l.expires_at FROM point_lot_consumptions c
		JOIN point_lots l ON l.id = c.lot_id WHERE c.ledger_id = $1 GROUP BY c.lot_id, l.expires_at ORDER BY c.lot_id`, spentLedger)
	if err != nil {
		return 0, err
	}
	type part struct {
		lot, pts int64
		exp      *time.Time
	}
	parts, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (part, error) {
		var p part
		return p, r.Scan(&p.lot, &p.pts, &p.exp)
	})
	if err != nil {
		return 0, err
	}
	now := w.b.now
	var lapsed int64
	for _, p := range parts {
		if p.exp != nil && !p.exp.After(now) {
			lapsed += p.pts
		}
	}
	var expires *time.Time
	if lapsed > 0 {
		if graceDays == nil {
			return 0, ErrNoRefundGrace
		}
		t := now.AddDate(0, 0, int(*graceDays))
		expires = &t
	}
	id, err := w.insert(ctx, "REDEMPTION_REVERSAL", spent, redemptionID, key)
	if err != nil {
		return 0, err
	}
	bal := w.b.bal[w.m]
	bal.add(AVAILABLE, spent)
	bal.redeemed -= spent
	for _, p := range parts {
		if p.exp != nil && !p.exp.After(now) {
			continue
		}
		if _, err := w.b.tx.Exec(ctx, `UPDATE point_lots SET remaining_points = remaining_points + $2 WHERE id = $1`,
			p.lot, p.pts); err != nil {
			return 0, err
		}
		if _, err := w.b.tx.Exec(ctx, `INSERT INTO point_lot_consumptions (lot_id, ledger_id, points, created_at)
			VALUES ($1, $2, $3, $4)`, p.lot, id, -p.pts, now); err != nil {
			return 0, err
		}
	}
	if lapsed > 0 {
		if _, err := w.b.tx.Exec(ctx, `INSERT INTO point_lots (membership_id, source_ledger_id, original_points,
			remaining_points, earned_at, expires_at) VALUES ($1, $2, $3, $3, $4, $5)`, w.m, id, lapsed, now, expires); err != nil {
			return 0, err
		}
	}
	if err := w.b.offsetDebt(ctx, w.m, &step{prefix: key, seq: 1}); err != nil {
		return 0, err
	}
	return spent, nil
}

func (w *Wallet) insert(ctx context.Context, entry string, pts, redemptionID int64, key string) (int64, error) {
	before := w.b.bal[w.m].available
	var id int64
	err := w.b.tx.QueryRow(ctx, `INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points,
		  bucket_balance_before, bucket_balance_after, source_type, redemption_id, idempotency_key, created_by_type, created_at)
		VALUES ($1, $2, $3, 'AVAILABLE', $4, $5, $6, 'REDEMPTION', $7, $8, 'SYSTEM', $9) RETURNING id`,
		uuid.New(), w.m, entry, pts, before, before+pts, redemptionID, key, w.b.now).Scan(&id)
	if err == nil {
		w.b.rows = append(w.b.rows, Row{ID: id, Member: w.m, Entry: entry, Bucket: AVAILABLE, Points: pts, Key: key})
	}
	return id, err
}

// Close menulis saldo dan counter accrual yang tersentuh pelunasan utang.
func (w *Wallet) Close(ctx context.Context) error {
	if err := w.b.flush(ctx); err != nil {
		return err
	}
	return w.b.syncOthers(ctx, 0)
}
