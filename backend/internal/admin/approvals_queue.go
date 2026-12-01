package admin

import (
	"context"
	"time"
)

// ApprovalQueue: approval yang menunggu untuk Overview A-01 (I-6b). Admin yang boleh memutuskan minimal satu jenis
// mendapat jumlah tab TO_DECIDE (sama dengan badge sidebar; pengajuan sendiri tidak dihitung, maker ≠ checker) dan
// actionable = true. Admin hanya lihat (mis. Manajemen) mendapat semua pengajuan PENDING dalam data scope sebagai
// "Antrean tim". dbID membatasi ke satu perusahaan; pengajuan tanpa perusahaan tetap dihitung.
func (s *Service) ApprovalQueue(ctx context.Context, p *Principal, dbID *int64) (n int, oldest *time.Time, actionable bool, err error) {
	types := s.cat.ActionTypesFor(p.Has)
	actionable = len(types) > 0
	if types == nil {
		types = []string{}
	}
	err = s.pool.QueryRow(ctx, `SELECT count(*), min(a.created_at) FROM approval_requests a
		WHERE a.status = 'PENDING'
		  AND ($3::bigint[] IS NULL OR a.accurate_database_id IS NULL OR a.accurate_database_id = ANY($3))
		  AND ($4::bigint IS NULL OR a.accurate_database_id IS NULL OR a.accurate_database_id = $4)
		  AND (NOT $5 OR (a.maker_admin_id <> $1 AND a.action_type = ANY($2)))`,
		p.AdminID, types, p.scopeFilter(), dbID, actionable).Scan(&n, &oldest)
	return n, oldest, actionable, err
}

// ScopeIDs: data scope admin sebagai argumen SQL ($n::bigint[] IS NULL OR x = ANY($n)); nil = semua database.
func (p *Principal) ScopeIDs() []int64 { return p.scopeFilter() }
