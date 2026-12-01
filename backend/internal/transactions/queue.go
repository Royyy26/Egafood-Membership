package transactions

import (
	"context"
	"time"

	"egafood-membership/backend/internal/platform/db"
)

// OpenReviews: DO dan retur yang masih perlu ditinjau (status OPEN) dan sejak kapan yang terlama. Sama dengan
// counts.ALL GET /review-items yang dipakai badge sidebar. Dipakai Overview A-01 (I-6b).
func OpenReviews(ctx context.Context, q db.Q, scope []int64, dbID *int64) (int, *time.Time, error) {
	var n int
	var oldest *time.Time
	err := q.QueryRow(ctx, `SELECT count(*), min(u.since) FROM (`+reviewUnion+`) u
		WHERE ($1::bigint[] IS NULL OR u.dbid = ANY($1)) AND ($2::bigint IS NULL OR u.dbid = $2) AND u.st = 'OPEN'`,
		scope, dbID).Scan(&n, &oldest)
	return n, oldest, err
}
