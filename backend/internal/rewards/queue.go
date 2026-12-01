package rewards

import (
	"context"
	"time"

	"egafood-membership/backend/internal/platform/db"
)

// RequestedQueue: penukaran berstatus Diajukan dan yang terlama. Tanpa data scope (I5a-9), sama dengan badge
// sidebar (GET /redemptions?status=REQUESTED). Dipakai Overview A-01 (I-6b).
func RequestedQueue(ctx context.Context, q db.Q) (int, *time.Time, error) {
	var n int
	var oldest *time.Time
	err := q.QueryRow(ctx, `SELECT count(*), min(d.requested_at)`+adminFrom+`WHERE d.status = 'REQUESTED'`).Scan(&n, &oldest)
	return n, oldest, err
}
