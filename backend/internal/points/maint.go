package points

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Pekerjaan berkala mesin poin (dokumen 20 §4.5, §4.7, §6).

// ExpireLot: §4.5 satu lot kedaluwarsa → EXPIRATION sebesar sisa lot (kunci EXPIRY:{lot_id}).
func (s *Service) ExpireLot(ctx context.Context, lotID int64) (int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	n, err := s.expireLotTx(ctx, tx, lotID)
	if err != nil {
		return 0, err
	}
	return n, tx.Commit(ctx)
}

func (s *Service) expireLotTx(ctx context.Context, tx pgx.Tx, lotID int64) (int64, error) {
	now := s.now()
	var member int64
	if err := tx.QueryRow(ctx, `SELECT membership_id FROM point_lots WHERE id = $1`, lotID).Scan(&member); err != nil {
		return 0, err
	}
	b := newBook(tx, now)
	if err := b.lockMembers(ctx, member); err != nil { // urutan kunci §4.6: saldo sebelum lot
		return 0, err
	}
	var rem int64
	var acc, doID, dbID *int64
	if err := tx.QueryRow(ctx, `SELECT l.remaining_points, s.point_accrual_id, s.delivery_order_id, s.accurate_database_id
		FROM point_lots l JOIN point_ledger s ON s.id = l.source_ledger_id WHERE l.id = $1 FOR UPDATE OF l`,
		lotID).Scan(&rem, &acc, &doID, &dbID); err != nil {
		return 0, err
	}
	if rem == 0 {
		return 0, nil
	}
	bal := b.bal[member]
	var id int64
	err := tx.QueryRow(ctx, `INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points,
		  bucket_balance_before, bucket_balance_after, source_type, point_accrual_id, accurate_database_id, delivery_order_id,
		  idempotency_key, created_by_type, created_at)
		VALUES ($1, $2, 'EXPIRATION', 'AVAILABLE', $3, $4, $5, 'EXPIRY', $6, $7, $8, $9, 'SYSTEM', $10)
		ON CONFLICT (idempotency_key) DO NOTHING RETURNING id`,
		uuid.New(), member, -rem, bal.available, bal.available-rem, acc, dbID, doID, fmt.Sprintf("EXPIRY:%d", lotID),
		now).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil // sudah pernah kedaluwarsa (L4)
	}
	if err != nil {
		return 0, err
	}
	bal.add(AVAILABLE, -rem)
	bal.expired += rem
	if _, err := tx.Exec(ctx, `UPDATE point_lots SET remaining_points = 0 WHERE id = $1`, lotID); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO point_lot_consumptions (lot_id, ledger_id, points, created_at) VALUES ($1, $2, $3, $4)`,
		lotID, id, rem, now); err != nil {
		return 0, err
	}
	return rem, b.flush(ctx)
}

// ExpireDue: points.expire_lots. Tidak melakukan apa pun bila tidak ada lot berbatas waktu (semua program NONE).
func (s *Service) ExpireDue(ctx context.Context, limit int) (int, error) {
	rows, err := s.pool.Query(ctx, `SELECT id FROM point_lots WHERE expires_at <= $1 AND remaining_points > 0
		ORDER BY expires_at, id LIMIT $2`, s.now(), limit)
	if err != nil {
		return 0, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		if _, err := s.ExpireLot(ctx, id); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}

// ExpireUnclaimed: unclaimed.expire. UNCLAIMED yang lewat tenggat → EXPIRED_UNCLAIMED, tanpa ledger. Tenggat
// adalah hari terakhir yang masih bisa diklaim (Contoh 5).
func (s *Service) ExpireUnclaimed(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE point_accruals SET state = 'EXPIRED_UNCLAIMED', updated_at = $2
		WHERE state = 'UNCLAIMED' AND claim_deadline < $1`, s.today(), s.now())
	return tag.RowsAffected(), err
}

// DueForActivation: points.activation_sweep. DO dengan accrual PENDING yang masa tunggunya sudah selesai.
func (s *Service) DueForActivation(ctx context.Context, limit int) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `SELECT a.delivery_order_id FROM point_accruals a JOIN loyalty_programs p ON p.id = a.program_id
		WHERE a.state = 'PENDING' AND a.activation_eligible_since IS NOT NULL
		  AND a.activation_eligible_since + make_interval(days => p.redemption_hold_days) <= $1
		ORDER BY a.activation_eligible_since LIMIT $2`, s.now(), limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

// Discrepancy: satu temuan rekonsiliasi saldo (§4.7). Tidak diperbaiki otomatis.
type Discrepancy struct {
	Check  string
	Member *int64
	Detail string
}

// Reconcile: balance.reconcile, empat pemeriksaan §4.7 untuk semua member.
func (s *Service) Reconcile(ctx context.Context) ([]Discrepancy, error) { return s.reconcile(ctx, nil) }

// reconcile: members nil = semua member; selain itu hanya member itu (uji).
func (s *Service) reconcile(ctx context.Context, members []int64) ([]Discrepancy, error) {
	var out []Discrepancy
	collect := func(check, sql string) error {
		rows, err := s.pool.Query(ctx, `SELECT * FROM (`+sql+`) q (m, detail) WHERE $1::bigint[] IS NULL OR m = ANY($1)`, members)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var m *int64
			var detail string
			if err := rows.Scan(&m, &detail); err != nil {
				return err
			}
			out = append(out, Discrepancy{Check: check, Member: m, Detail: detail})
		}
		return rows.Err()
	}
	// 1. Saldo = Σ ledger per member dan bucket.
	if err := collect("BALANCE_LEDGER", `
		WITH l AS (SELECT membership_id,
		    COALESCE(sum(points) FILTER (WHERE bucket = 'PENDING'), 0) AS p,
		    COALESCE(sum(points) FILTER (WHERE bucket = 'AVAILABLE'), 0) AS a,
		    COALESCE(sum(points) FILTER (WHERE bucket = 'DEBT'), 0) AS d
		  FROM point_ledger GROUP BY membership_id)
		SELECT COALESCE(b.membership_id, l.membership_id),
		  format('saldo %s/%s/%s, ledger %s/%s/%s', b.pending, b.available, b.point_debt, l.p, l.a, l.d)
		FROM point_balances b FULL JOIN l ON l.membership_id = b.membership_id
		WHERE (COALESCE(b.pending, 0), COALESCE(b.available, 0), COALESCE(b.point_debt, 0))
		      IS DISTINCT FROM (COALESCE(l.p, 0), COALESCE(l.a, 0), COALESCE(l.d, 0))`); err != nil {
		return nil, err
	}
	// 2. Σ sisa lot = saldo siap ditukar.
	if err := collect("LOTS_AVAILABLE", `
		SELECT b.membership_id, format('available %s, sisa lot %s', b.available, COALESCE(sum(l.remaining_points), 0))
		FROM point_balances b LEFT JOIN point_lots l ON l.membership_id = b.membership_id
		GROUP BY b.membership_id, b.available HAVING b.available <> COALESCE(sum(l.remaining_points), 0)`); err != nil {
		return nil, err
	}
	// 3. Counter accrual = Σ ledger mesin pemilik saat ini.
	if err := collect("ACCRUAL_COUNTERS", `
		SELECT a.membership_id, format('accrual %s: counter %s/%s/%s, ledger %s/%s/%s', a.id, a.posted_pending,
		  a.posted_available, a.posted_debt, COALESCE(l.p, 0), COALESCE(l.a, 0), COALESCE(l.d, 0))
		FROM point_accruals a LEFT JOIN LATERAL (SELECT
		    sum(points) FILTER (WHERE bucket = 'PENDING') AS p, sum(points) FILTER (WHERE bucket = 'AVAILABLE') AS a,
		    sum(points) FILTER (WHERE bucket = 'DEBT') AS d
		  FROM point_ledger WHERE point_accrual_id = a.id AND membership_id = a.membership_id AND source_type = 'ACCRUAL') l ON true
		WHERE a.membership_id IS NOT NULL
		  AND (a.posted_pending, a.posted_available, a.posted_debt)
		      IS DISTINCT FROM (COALESCE(l.p, 0), COALESCE(l.a, 0), COALESCE(l.d, 0))`); err != nil {
		return nil, err
	}
	// 4. P + A − D − W = target untuk accrual yang punya pemilik (REVERSED: target 0).
	if err := collect("ACCRUAL_TARGET", `
		SELECT membership_id, format('accrual %s: P+A-D-W %s, target %s', id,
		  posted_pending + posted_available - posted_debt - posted_absorbed, target_points)
		FROM point_accruals WHERE membership_id IS NOT NULL AND state NOT IN ('UNCLAIMED', 'EXPIRED_UNCLAIMED')
		  AND posted_pending + posted_available - posted_debt - posted_absorbed
		      <> CASE WHEN state = 'REVERSED' THEN 0 ELSE target_points END`); err != nil {
		return nil, err
	}
	for _, d := range out {
		// Peringatan untuk Finance dan Super Admin; saluran notifikasi dibangun di I-6 (outbox).
		slog.Warn("rekonsiliasi saldo poin menemukan selisih", "pemeriksaan", d.Check, "member", d.Member, "rincian", d.Detail)
	}
	return out, nil
}
