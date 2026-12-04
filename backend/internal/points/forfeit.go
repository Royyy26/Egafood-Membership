package points

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ForfeitAll: poin siap ditukar member hangus karena akun dihapus (dokumen 49 HA-2, OBD-38). Satu baris ledger
// FORFEITURE/ACCOUNT_DELETION sebesar seluruh saldo siap ditukar; lot dihabiskan FIFO. Berjalan di transaksi
// pemanggil; mengembalikan jumlah poin yang hangus (0 bila saldo kosong). Poin tertunda tidak disentuh di sini:
// accrual-nya dilepas lewat mapping.reassign RELEASE (HA-3).
func (s *Service) ForfeitAll(ctx context.Context, tx pgx.Tx, membershipID, memberUserID int64) (int64, error) {
	b := newBook(tx, s.now())
	if err := b.lockMembers(ctx, membershipID); err != nil {
		return 0, err
	}
	bal := b.bal[membershipID]
	n := bal.available
	if n <= 0 {
		return 0, nil
	}
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points,
		  bucket_balance_before, bucket_balance_after, source_type, reason, idempotency_key, created_by_type, created_by_id,
		  created_at)
		VALUES ($1, $2, 'FORFEITURE', 'AVAILABLE', $3, $4, 0, 'ACCOUNT_DELETION', 'Akun dihapus member', $5, 'MEMBER', $6, $7)
		RETURNING id`, uuid.New(), membershipID, -n, n, fmt.Sprintf("FORFEIT:%d", membershipID), memberUserID, b.now).Scan(&id); err != nil {
		return 0, err
	}
	bal.add(AVAILABLE, -n)
	if err := b.consume(ctx, membershipID, n, 0, id); err != nil {
		return 0, err
	}
	return n, b.flush(ctx)
}
