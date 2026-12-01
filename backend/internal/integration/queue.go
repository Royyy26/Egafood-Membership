package integration

import (
	"context"
	"time"

	"egafood-membership/backend/internal/platform/db"
)

// OpenSyncErrors: jumlah error sinkron berstatus OPEN dan yang terlama, filter sama dengan A-28.3 dan badge
// sidebar (GET /integrations/accurate/sync-errors tanpa status). scope nil = semua database; dbID = satu database.
// Dipakai Overview A-01 (I-6b).
func OpenSyncErrors(ctx context.Context, q db.Q, scope []int64, dbID *int64) (int, *time.Time, error) {
	var n int
	var oldest *time.Time
	err := q.QueryRow(ctx, `SELECT count(*), min(e.created_at) FROM sync_record_errors e
		JOIN accurate_databases d ON d.id = e.accurate_database_id`+errorWhere+`
		  AND ($8::bigint IS NULL OR d.id = $8)`,
		scope, nil, nil, "OPEN", nil, nil, nil, dbID).Scan(&n, &oldest)
	return n, oldest, err
}

// DisplayStatus: satu kolom Status A-02 (SK-4), dipakai ulang Overview.
func DisplayStatus(integration, discovery, connection, processing string) string {
	return displayStatus(integration, discovery, connection, processing)
}
