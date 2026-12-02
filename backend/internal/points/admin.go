package points

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/db"
)

// Operasi mesin poin untuk layar admin I-3b (A-04, A-15): simulasi tanpa posting (A-04.3, RD-6), simulasi
// penautan retur (A-15.2), dan posting adjustment manual terikat DO (RD-2, RD-3, I3-7).

// ErrInsufficientBalance: adjustment manual negatif melebihi saldo bucket (I3-7). Adjustment manual tidak membuat
// utang poin.
var ErrInsufficientBalance = errors.New("saldo poin tidak cukup")

// Posted: counter posting mesin accrual DO untuk pemilik saat ini (RD-3: adjustment manual tidak termasuk).
type Posted struct {
	AccrualID    int64
	PublicID     uuid.UUID
	MembershipID *int64
	ProgramID    int64
	State        string
	Target       int64
	Pending      int64
	Available    int64
	Debt         int64
	Absorbed     int64
}

// Effective: poin yang sudah diposting mesin dan masih berlaku (§4.1: p + a − d − W).
func (p *Posted) Effective() int64 {
	if p == nil {
		return 0
	}
	return p.Pending + p.Available - p.Debt - p.Absorbed
}

// AccrualOf: accrual terbaru DO (MVP satu program per DO, I3-4). nil bila belum ada.
func AccrualOf(ctx context.Context, q db.Q, doID int64) (*Posted, error) {
	p := &Posted{}
	err := q.QueryRow(ctx, `SELECT id, public_id, membership_id, program_id, state, target_points, posted_pending,
		  posted_available, posted_debt, posted_absorbed
		FROM point_accruals WHERE delivery_order_id = $1 ORDER BY id DESC LIMIT 1`, doID).Scan(&p.AccrualID, &p.PublicID,
		&p.MembershipID, &p.ProgramID, &p.State, &p.Target, &p.Pending, &p.Available, &p.Debt, &p.Absorbed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

// Simulation: hasil hitung ulang tanpa posting.
type Simulation struct {
	Eval    *Evaluation
	Outcome string
	State   string
	Target  int64
	Posted  *Posted
	// Delta: selisih yang akan diposting evaluasi berikutnya. 0 bila ditinjau, dijeda, atau belum diklaim.
	Delta  int64
	Bucket string // bucket tujuan selisih: PENDING, AVAILABLE, atau kosong
}

// Simulate menghitung ulang DO tanpa menulis apa pun (A-04.3). Transaksi selalu dibatalkan.
func (s *Service) Simulate(ctx context.Context, doID int64) (*Simulation, error) {
	return s.simulate(ctx, doID, nil)
}

// SimulateReturnLink: dampak penautan retur ke DO (A-15.2), dihitung dengan mesin yang sama lalu dibatalkan.
func (s *Service) SimulateReturnLink(ctx context.Context, returnID, doID int64) (*Simulation, error) {
	return s.simulate(ctx, doID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE sales_returns SET linked_delivery_order_id = $2 WHERE id = $1`, returnID, doID)
		return err
	})
}

func (s *Service) simulate(ctx context.Context, doID int64, prepare func(pgx.Tx) error) (*Simulation, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	posted, err := AccrualOf(ctx, tx, doID)
	if err != nil {
		return nil, err
	}
	if prepare != nil {
		if err := prepare(tx); err != nil {
			return nil, err
		}
	}
	res, err := s.evaluateTx(ctx, tx, doID, true)
	if err != nil {
		return nil, err
	}
	sim := &Simulation{Eval: res.Eval, Outcome: res.Outcome, State: res.State, Target: res.Target, Posted: posted}
	switch res.Outcome {
	case OutcomeNeedsReview, OutcomeSkipped:
		return sim, nil
	}
	wp, wa := bucketsOf(res.State)
	var want int64
	switch {
	case wp:
		want, sim.Bucket = res.Target, PENDING
	case wa:
		want, sim.Bucket = res.Target, AVAILABLE
	case res.State == "UNCLAIMED" || res.State == "EXPIRED_UNCLAIMED":
		return sim, nil // tanpa pemilik tidak ada posting (Contoh 5)
	}
	sim.Delta = want - posted.Effective()
	if sim.Bucket == "" && posted != nil {
		sim.Bucket = AVAILABLE
		if posted.Pending != 0 {
			sim.Bucket = PENDING
		}
	}
	return sim, nil
}

// Balance: saldo member (proyeksi ledger).
type Balance struct {
	Pending, Available, Debt int64
}

func MemberBalance(ctx context.Context, q db.Q, membershipID int64) (Balance, error) {
	var b Balance
	err := q.QueryRow(ctx, `SELECT pending, available, point_debt FROM point_balances
		WHERE membership_id = $1 AND point_type = 'REWARD'`, membershipID).Scan(&b.Pending, &b.Available, &b.Debt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Balance{}, nil
	}
	return b, err
}

// ManualAdjustment: adjustment terikat DO yang sudah disetujui (DO_POINT_ADJUSTMENT).
type ManualAdjustment struct {
	ApprovalID   int64
	MakerID      int64
	MembershipID int64
	DOID         int64
	DBID         int64
	ProgramID    int64
	Points       int64 // bertanda
	Reason       string
}

// PostManualAdjustment memposting adjustment manual ke bucket AVAILABLE dalam transaksi pemanggil. Sumber
// MANUAL_ADJUSTMENT, tidak menyentuh counter accrual (RD-3). Negatif memakai lot FIFO dan ditolak bila melebihi
// saldo (I3-7); positif membentuk lot baru lalu melunasi utang (MP-3).
func (s *Service) PostManualAdjustment(ctx context.Context, tx pgx.Tx, m ManualAdjustment) error {
	if m.Points == 0 {
		return fmt.Errorf("adjustment 0 poin")
	}
	now := s.now()
	if err := lockDO(ctx, tx, m.DOID); err != nil { // berurutan dengan evaluasi DO yang sama (§4.6)
		return err
	}
	b := newBook(tx, now)
	if err := b.lockMembers(ctx, m.MembershipID); err != nil {
		return err
	}
	bal := b.bal[m.MembershipID]
	if bal.available+m.Points < 0 {
		return ErrInsufficientBalance
	}
	var prog program
	if err := tx.QueryRow(ctx, `SELECT id, expiry_policy, expiry_months FROM loyalty_programs WHERE id = $1`,
		m.ProgramID).Scan(&prog.id, &prog.expiryPolicy, &prog.expiryMonths); err != nil {
		return err
	}
	key := fmt.Sprintf("MANUAL:%d", m.ApprovalID)
	before := bal.available
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points,
		  bucket_balance_before, bucket_balance_after, source_type, approval_request_id, accurate_database_id,
		  delivery_order_id, reason, idempotency_key, created_by_type, created_by_id, created_at)
		VALUES ($1, $2, 'ADJUSTMENT', 'AVAILABLE', $3, $4, $5, 'MANUAL_ADJUSTMENT', $6, $7, $8, $9, $10, 'ADMIN', $11, $12)
		RETURNING id`, uuid.New(), m.MembershipID, m.Points, before, before+m.Points, m.ApprovalID, m.DBID, m.DOID,
		m.Reason, key, m.MakerID, now).Scan(&id); err != nil {
		return err
	}
	bal.add(AVAILABLE, m.Points)
	st := &step{prefix: key, seq: 1}
	if m.Points > 0 {
		bal.earned += m.Points
		if _, err := tx.Exec(ctx, `INSERT INTO point_lots (membership_id, source_ledger_id, accurate_database_id,
			original_points, remaining_points, earned_at, expires_at) VALUES ($1, $2, $3, $4, $4, $5, $6)`,
			m.MembershipID, id, m.DBID, m.Points, now, lotExpiry(&prog, now)); err != nil {
			return err
		}
		if err := b.offsetDebt(ctx, m.MembershipID, st); err != nil {
			return err
		}
	} else {
		bal.reversed -= m.Points
		if err := b.consume(ctx, m.MembershipID, -m.Points, 0, id); err != nil {
			return err
		}
	}
	if err := b.flush(ctx); err != nil {
		return err
	}
	if err := b.syncOthers(ctx, 0); err != nil {
		return err
	}
	// Notifikasi adjustment ke member (F-4, dokumen 47).
	_, err := tx.Exec(ctx, `INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, payload, created_at)
		SELECT 'points.adjusted', 'membership', $1, jsonb_build_object('points', $2::bigint, 'do_number', d.do_number,
		  'company', db.alias, 'transaction_id', (SELECT a.public_id FROM point_accruals a
		    WHERE a.delivery_order_id = d.id AND a.membership_id = $1 ORDER BY a.id LIMIT 1)), $4
		FROM delivery_orders d JOIN accurate_databases db ON db.id = d.accurate_database_id WHERE d.id = $3`,
		m.MembershipID, m.Points, m.DOID, now)
	return err
}
