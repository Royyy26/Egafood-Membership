package points

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"egafood-membership/backend/internal/platform/db"
)

// Klaim dan pelepasan poin mapping (dokumen 20 §3.5, MP-5, MP-6; dokumen 34 I-4a).

// ClaimSummary: dampak klaim untuk satu customer (A-03 "Dampak jika disetujui").
type ClaimSummary struct {
	DOIDs   []int64 // DO yang bisa diklaim
	Points  int64   // potensi poin (aturan umum, MP-5: bisa berubah setelah aturan kategori dipilih)
	Outside int     // DO belum diklaim yang lewat masa klaim
}

// ClaimPreview: accrual UNCLAIMED customer itu yang belum pernah dimiliki siapa pun (tanpa ledger) dan tenggat
// klaimnya belum lewat pada tanggal link. Accrual UNCLAIMED hasil unmapping (pernah dimiliki) tidak diklaim
// otomatis (MP-6) dan tidak dihitung.
func ClaimPreview(ctx context.Context, q db.Q, dbID, customerID int64, linkedOn time.Time) (*ClaimSummary, error) {
	return claimable(ctx, q, dbID, customerID, linkedOn, false)
}

func claimable(ctx context.Context, q db.Q, dbID, customerID int64, linkedOn time.Time, lock bool) (*ClaimSummary, error) {
	sql := `SELECT a.delivery_order_id, a.target_points, a.state, a.claim_deadline
		FROM point_accruals a JOIN delivery_orders d ON d.id = a.delivery_order_id
		WHERE a.accurate_database_id = $1 AND d.accurate_customer_id = $2 AND a.membership_id IS NULL
		  AND a.state IN ('UNCLAIMED', 'EXPIRED_UNCLAIMED')
		  AND NOT EXISTS (SELECT 1 FROM point_ledger l WHERE l.point_accrual_id = a.id)
		ORDER BY a.delivery_order_id`
	if lock {
		sql += ` FOR UPDATE OF a`
	}
	rows, err := q.Query(ctx, sql, dbID, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &ClaimSummary{}
	for rows.Next() {
		var do, pts int64
		var state string
		var deadline *time.Time
		if err := rows.Scan(&do, &pts, &state, &deadline); err != nil {
			return nil, err
		}
		if state == "UNCLAIMED" && deadline != nil && !deadline.Before(linkedOn) {
			out.DOIDs = append(out.DOIDs, do)
			out.Points += pts
		} else {
			out.Outside++
		}
	}
	return out, rows.Err()
}

// ReassignArgs: mapping.reassign (dokumen 20 §6). CLAIM setelah mapping LINKED; RELEASE setelah unmapping.
type ReassignArgs struct {
	MappingID int64  `json:"mapping_id"`
	Mode      string `json:"mode"`
	On        string `json:"on"` // tanggal link (CLAIM) atau tanggal unmapping (RELEASE), YYYY-MM-DD
}

func (ReassignArgs) Kind() string { return "mapping.reassign" }

// QueueReassign memasukkan mapping.reassign dalam transaksi pemanggil.
func (s *Service) QueueReassign(ctx context.Context, tx pgx.Tx, mappingID int64, mode string, on time.Time) error {
	if s.jobs == nil {
		return errors.New("antrean job belum dipasang")
	}
	_, err := s.jobs.InsertTx(ctx, tx, ReassignArgs{MappingID: mappingID, Mode: mode, On: dateOf(on).Format(time.DateOnly)},
		&river.InsertOpts{MaxAttempts: s.MaxAttempts})
	return err
}

type reassignWorker struct {
	river.WorkerDefaults[ReassignArgs]
	s *Service
}

func (w *reassignWorker) Work(ctx context.Context, j *river.Job[ReassignArgs]) error {
	on, err := time.Parse(time.DateOnly, j.Args.On)
	if err != nil {
		return river.JobCancel(err)
	}
	switch j.Args.Mode {
	case "CLAIM":
		_, err = w.s.Claim(ctx, j.Args.MappingID, on)
	case "RELEASE":
		_, err = w.s.Release(ctx, j.Args.MappingID, on)
	default:
		return river.JobCancel(fmt.Errorf("mode %q tidak dikenal", j.Args.Mode))
	}
	return err
}

// lockDOs: kunci advisory DO berurutan sebelum baris accrual dikunci, sama dengan urutan evaluasi (§4.6), agar
// tidak terjadi deadlock dengan worker evaluasi.
func lockDOs(ctx context.Context, tx pgx.Tx, ids []int64) error {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	for _, id := range ids {
		if err := lockDO(ctx, tx, id); err != nil {
			return err
		}
	}
	return nil
}

// Claim: accrual yang bisa diklaim dipindahkan ke member mapping (UPDATE … WHERE membership_id IS NULL, EC-P7), lalu
// DO dievaluasi ulang sehingga ledger diposting dan aturan dipilih ulang dengan kategori member (MP-5).
func (s *Service) Claim(ctx context.Context, mappingID int64, linkedOn time.Time) (int, error) {
	n := 0
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var dbID, cust, member int64
		var status string
		err := tx.QueryRow(ctx, `SELECT accurate_database_id, accurate_customer_id, membership_id, status
			FROM membership_customer_mappings WHERE id = $1`, mappingID).Scan(&dbID, &cust, &member, &status)
		if err != nil {
			return err
		}
		if status != "LINKED" {
			return nil // mapping sudah berubah lagi; tidak ada yang diklaim
		}
		pre, err := claimable(ctx, tx, dbID, cust, linkedOn, false)
		if err != nil {
			return err
		}
		if err := lockDOs(ctx, tx, pre.DOIDs); err != nil {
			return err
		}
		sum, err := claimable(ctx, tx, dbID, cust, linkedOn, true)
		if err != nil {
			return err
		}
		ids := slices.DeleteFunc(sum.DOIDs, func(id int64) bool { return !slices.Contains(pre.DOIDs, id) })
		if len(ids) == 0 {
			return nil
		}
		tag, err := tx.Exec(ctx, `UPDATE point_accruals SET membership_id = $2, mapping_id = $3, state = 'PENDING',
			rule_version_id = NULL, updated_at = $4
			WHERE delivery_order_id = ANY($1) AND membership_id IS NULL AND state = 'UNCLAIMED'`, ids, member, mappingID, s.now())
		if err != nil {
			return err
		}
		n = int(tag.RowsAffected())
		for _, id := range ids {
			if _, err := s.evaluateWith(ctx, tx, id, false, 0); err != nil {
				return fmt.Errorf("evaluasi DO %d setelah klaim: %w", id, err)
			}
		}
		return nil
	})
	return n, err
}

// Release: accrual mapping yang belum siap ditukar menjadi UNCLAIMED dengan tenggat
// max(trans_date, tanggal unmapping) + claim_window_days dan tidak diklaim otomatis (MP-6).
func (s *Service) Release(ctx context.Context, mappingID int64, unmappedOn time.Time) (int, error) {
	n := 0
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT delivery_order_id FROM point_accruals WHERE mapping_id = $1
			AND state IN ('PENDING', 'ON_HOLD')`, mappingID)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
		if err != nil {
			return err
		}
		if err := lockDOs(ctx, tx, ids); err != nil {
			return err
		}
		for _, id := range ids {
			if _, err := s.evaluateWith(ctx, tx, id, false, mappingID); err != nil {
				return fmt.Errorf("evaluasi DO %d setelah unmapping: %w", id, err)
			}
		}
		// Accrual yang baru menjadi UNCLAIMED dari pelepasan ini mendapat tenggat MP-6.
		tag, err := tx.Exec(ctx, `UPDATE point_accruals a SET claim_deadline = greatest(d.trans_date, $2::date) + p.claim_window_days
			FROM delivery_orders d, loyalty_programs p
			WHERE d.id = a.delivery_order_id AND p.id = a.program_id AND a.delivery_order_id = ANY($1)
			  AND a.state = 'UNCLAIMED' AND a.membership_id IS NULL
			  AND EXISTS (SELECT 1 FROM point_ledger l WHERE l.point_accrual_id = a.id)`, ids, unmappedOn)
		n = int(tag.RowsAffected())
		return err
	})
	return n, err
}
