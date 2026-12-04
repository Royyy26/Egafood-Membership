package points

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
)

// Tabungan poin (V-1, dokumen 48 §6 V1-6). Nilai eligible tiap faktur dibagi Rupiah per poin aturannya menjadi
// kontribusi (bilangan rasional eksak). Faktur milik satu member dalam satu program diurutkan (tanggal faktur, id);
// poin faktur ke-i = floor(C_i) − floor(C_{i−1}), C = jumlah kontribusi berjalan. Jadi setiap kelipatan Rupiah per
// poin yang tercapai menjadi 1 poin, dan sisanya tetap tersimpan untuk faktur berikutnya.

// counted: state accrual yang ikut tabungan pemiliknya.
const countedStates = `('PENDING', 'AVAILABLE', 'ADJUSTED', 'ON_HOLD')`

// Contribution: nilai / Rupiah per poin. Nilai nol atau aturan kosong → 0.
func Contribution(amount, rupiahPerPoint *big.Rat) *big.Rat {
	if amount == nil || rupiahPerPoint == nil || amount.Sign() <= 0 || rupiahPerPoint.Sign() <= 0 {
		return new(big.Rat)
	}
	return new(big.Rat).Quo(amount, rupiahPerPoint)
}

// floorRat: pembulatan ke bawah untuk bilangan tidak negatif.
func floorRat(x *big.Rat) int64 {
	return new(big.Int).Quo(x.Num(), x.Denom()).Int64()
}

// Standalone: poin satu faktur tanpa tabungan (perkiraan faktur belum diklaim, V1-7).
func Standalone(amount, rupiahPerPoint *big.Rat) int64 {
	return floorRat(Contribution(amount, rupiahPerPoint))
}

// SavingsDoc: satu faktur dalam tabungan member.
type SavingsDoc struct {
	DOID      int64
	TransDate time.Time
	Contrib   *big.Rat
	Stored    int64 // target_points tersimpan
}

// Allocate menghitung poin tiap faktur (urutan tanggal faktur lalu id). Hasil: doID → poin, dan sisa kontribusi
// (pecahan menuju poin berikutnya).
func Allocate(docs []SavingsDoc) (map[int64]int64, *big.Rat) {
	sorted := append([]SavingsDoc(nil), docs...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if !sorted[i].TransDate.Equal(sorted[j].TransDate) {
			return sorted[i].TransDate.Before(sorted[j].TransDate)
		}
		return sorted[i].DOID < sorted[j].DOID
	})
	out := make(map[int64]int64, len(sorted))
	cum := new(big.Rat)
	var prev int64
	for _, d := range sorted {
		cum.Add(cum, d.Contrib)
		f := floorRat(cum)
		out[d.DOID] = f - prev
		prev = f
	}
	return out, new(big.Rat).Sub(cum, new(big.Rat).SetInt64(prev))
}

// savingsDocs: faktur yang ikut tabungan member pada program, kecuali skip (faktur yang sedang dievaluasi).
func savingsDocs(ctx context.Context, q pgx.Tx, member, programID, skip int64) ([]SavingsDoc, error) {
	rows, err := q.Query(ctx, `SELECT a.delivery_order_id, d.trans_date, a.eligible_amount::text, r.rupiah_per_point::text,
		  a.target_points
		FROM point_accruals a JOIN delivery_orders d ON d.id = a.delivery_order_id
		LEFT JOIN point_rule_versions r ON r.id = a.rule_version_id
		WHERE a.membership_id = $1 AND a.program_id = $2 AND a.state IN `+countedStates+` AND a.delivery_order_id <> $3`,
		member, programID, skip)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (SavingsDoc, error) {
		var v SavingsDoc
		var amt string
		var rate *string
		if err := r.Scan(&v.DOID, &v.TransDate, &amt, &rate, &v.Stored); err != nil {
			return v, err
		}
		a, err := ParseDecimal(&amt)
		if err != nil {
			return v, err
		}
		rp, err := ParseDecimal(rate)
		if err != nil {
			return v, err
		}
		v.Contrib = Contribution(a, rp)
		return v, nil
	})
}

// lockMember: kunci advisory per member selama evaluasi (V1-6). Dua faktur milik member yang sama tidak boleh
// menghitung tabungan bersamaan; kunci dilepas saat commit/rollback dan bisa diambil ulang di sesi yang sama.
func lockMember(ctx context.Context, tx pgx.Tx, ids ...int64) error {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i, id := range ids {
		if id == 0 || (i > 0 && ids[i-1] == id) {
			continue
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('points-member'), mod($1, 2147483647)::int)`, id); err != nil {
			return err
		}
	}
	return nil
}

type cascadeKey struct{}

// rebalance: faktur lain milik member yang poinnya bergeser karena faktur skip berubah dievaluasi ulang dalam
// transaksi yang sama. Faktur yang sedang dikunci evaluasi lain diantrekan ke points.evaluate_do.
func (s *Service) rebalance(ctx context.Context, tx pgx.Tx, member, programID int64) error {
	if member == 0 || ctx.Value(cascadeKey{}) != nil {
		return nil
	}
	docs, err := savingsDocs(ctx, tx, member, programID, 0)
	if err != nil {
		return err
	}
	want, _ := Allocate(docs)
	var stale []SavingsDoc
	for _, d := range docs {
		if want[d.DOID] != d.Stored {
			stale = append(stale, d)
		}
	}
	sort.Slice(stale, func(i, j int) bool {
		if !stale[i].TransDate.Equal(stale[j].TransDate) {
			return stale[i].TransDate.Before(stale[j].TransDate)
		}
		return stale[i].DOID < stale[j].DOID
	})
	inner := context.WithValue(ctx, cascadeKey{}, true)
	var queue []int64
	for _, d := range stale {
		var got bool
		if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtext('points-do'), mod($1, 2147483647)::int)`,
			d.DOID).Scan(&got); err != nil {
			return err
		}
		if !got {
			queue = append(queue, d.DOID)
			continue
		}
		if _, err := s.evaluateWith(inner, tx, d.DOID, false, 0); err != nil {
			return fmt.Errorf("tabungan: evaluasi ulang faktur %d: %w", d.DOID, err)
		}
	}
	if len(queue) == 0 {
		return nil
	}
	if s.jobs == nil {
		return errors.New("tabungan: faktur sedang dievaluasi dan antrean job belum dipasang")
	}
	return s.Enqueue(ctx, tx, "SAVINGS", queue...)
}

// Savings: ringkasan tabungan member untuk aplikasi (V1-8).
type Savings struct {
	RupiahPerPoint *big.Rat // aturan umum yang berlaku hari ini; nil = belum ada program/aturan
	Toward         *big.Rat // Rupiah yang sudah terkumpul menuju poin berikutnya
}

// MemberSavings: sisa tabungan menuju poin berikutnya pada program aktif hari ini.
func MemberSavings(ctx context.Context, pool interface {
	Begin(context.Context) (pgx.Tx, error)
}, member int64, today time.Time) (*Savings, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	out := &Savings{}
	progs, err := activePrograms(ctx, tx, today)
	if err != nil || len(progs) != 1 {
		return out, err
	}
	var cat *string
	if err := tx.QueryRow(ctx, `SELECT category FROM memberships WHERE id = $1`, member).Scan(&cat); err != nil {
		return nil, err
	}
	var rate string
	err = tx.QueryRow(ctx, `SELECT rupiah_per_point::text FROM point_rule_versions
		WHERE program_id = $1 AND (membership_category = $2 OR membership_category IS NULL)
		  AND effective_from <= $3 AND (effective_to IS NULL OR effective_to > $3)
		ORDER BY membership_category NULLS LAST LIMIT 1`, progs[0].id, cat, today).Scan(&rate)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if out.RupiahPerPoint, err = ParseDecimal(&rate); err != nil {
		return nil, err
	}
	docs, err := savingsDocs(ctx, tx, member, progs[0].id, 0)
	if err != nil {
		return nil, err
	}
	_, rest := Allocate(docs)
	out.Toward = Money(new(big.Rat).Mul(rest, out.RupiahPerPoint))
	return out, nil
}
