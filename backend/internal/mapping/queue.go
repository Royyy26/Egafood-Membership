package mapping

import (
	"context"
	"time"

	"egafood-membership/backend/internal/platform/db"
)

// PendingQueue: mapping menunggu verifikasi dan pengajuan terlama, filter sama dengan A-03 bawaan dan badge
// sidebar (GET /customer-mappings tanpa status). Dipakai Overview A-01 (I-6b).
func PendingQueue(ctx context.Context, q db.Q, scope []int64, dbID *int64) (int, *time.Time, error) {
	var n int
	var oldest *time.Time
	err := q.QueryRow(ctx, `SELECT count(*), min(m.submitted_at)`+rowFrom+`
		WHERE ($1::bigint[] IS NULL OR m.accurate_database_id = ANY($1)) AND ($2::bigint IS NULL OR m.accurate_database_id = $2)
		  AND m.status = 'PENDING_VERIFICATION'`, scope, dbID).Scan(&n, &oldest)
	return n, oldest, err
}
