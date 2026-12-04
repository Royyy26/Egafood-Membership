package rewards

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/httpx"
	"egafood-membership/backend/internal/points"
)

// Saldo poin member (GET /membership/points, skema PointSummary). Dipakai header katalog reward dan konfirmasi
// penukaran di I-5b (rencana dokumen 37 §5); Beranda dan riwayat poin lengkap menyusul di I-6. Ditaruh di modul
// reward karena can_redeem dan redeem_blocked_reason memakai aturan yang sama dengan penukaran (viewer).
type pointSummary struct {
	Available        int64          `json:"available"`
	Pending          int64          `json:"pending"`
	OnHold           int64          `json:"on_hold"`
	PointDebt        int64          `json:"point_debt"`
	ExpiringSoon     []expiringLots `json:"expiring_soon"`
	LifetimeEarned   int64          `json:"lifetime_earned"`
	LifetimeRedeemed int64          `json:"lifetime_redeemed"`
	CanRedeem        bool           `json:"can_redeem"`
	BlockedReason    *string        `json:"redeem_blocked_reason"`
	Savings          *savingsView   `json:"savings"`
	DataAsOf         time.Time      `json:"data_as_of"`
}

// savingsView: tabungan menuju poin berikutnya (V1-8, dokumen 48 §6). null bila belum ada program/aturan aktif.
type savingsView struct {
	TowardNext     string `json:"toward_next"`      // Rupiah yang sudah terkumpul
	RupiahPerPoint string `json:"rupiah_per_point"` // Rupiah per 1 poin yang berlaku hari ini
}

type expiringLots struct {
	Points    int64     `json:"points"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Service) handlePoints(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	now := s.now()
	v, err := s.viewer(ctx, s.pool, m)
	if err != nil {
		return err
	}
	out := pointSummary{Available: v.available, PointDebt: v.debt, ExpiringSoon: []expiringLots{}, DataAsOf: now}
	if err := s.pool.QueryRow(ctx, `SELECT COALESCE(b.pending, 0), COALESCE(b.lifetime_earned, 0), COALESCE(b.lifetime_redeemed, 0),
		COALESCE((SELECT sum(a.posted_pending) FROM point_accruals a WHERE a.membership_id = $1 AND a.state = 'ON_HOLD'), 0)::bigint
		FROM memberships ms LEFT JOIN point_balances b ON b.membership_id = ms.id AND b.point_type = 'REWARD'
		WHERE ms.id = $1`, m.MembershipID).Scan(&out.Pending, &out.LifetimeEarned, &out.LifetimeRedeemed, &out.OnHold); err != nil {
		return err
	}
	// Poin yang akan kedaluwarsa: hanya bila jendela pengingat diatur (points.expiry_reminder_days); tanpa angka di kode.
	days, err := optSetting(ctx, s.pool, "points.expiry_reminder_days")
	if err != nil {
		return err
	}
	if days != nil {
		rows, err := s.pool.Query(ctx, `SELECT sum(remaining_points)::bigint, expires_at FROM point_lots
			WHERE membership_id = $1 AND point_type = 'REWARD' AND remaining_points > 0
			  AND expires_at > $2 AND expires_at <= $2 + make_interval(days => $3::int)
			GROUP BY expires_at ORDER BY expires_at`, m.MembershipID, now, *days)
		if err != nil {
			return err
		}
		out.ExpiringSoon, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (expiringLots, error) {
			var x expiringLots
			return x, r.Scan(&x.Points, &x.ExpiresAt)
		})
		if err != nil {
			return err
		}
	}
	sv, err := points.MemberSavings(ctx, s.pool, m.MembershipID, now)
	if err != nil {
		return err
	}
	if sv.RupiahPerPoint != nil {
		out.Savings = &savingsView{TowardNext: points.Dec2(sv.Toward), RupiahPerPoint: points.Dec2(sv.RupiahPerPoint)}
	}
	switch {
	case !v.verified:
		out.BlockedReason = ptrStr("ACCOUNT_NOT_VERIFIED")
	case v.debt > 0:
		out.BlockedReason = ptrStr("PENDING_CORRECTION")
	}
	out.CanRedeem = out.BlockedReason == nil
	httpx.Data(w, 200, out, nil)
	return nil
}

func ptrStr(s string) *string { return &s }
