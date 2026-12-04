package mapping

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Hapus akun member (M-27; dokumen 49 P-4, HA-1–HA-8; TD-15, OBD-38). Ada di paket mapping karena penghapusan
// melepas akun pelanggan (HA-3) dan menghapus foto bukti klaim (HA-4).

// activeRedemption: penukaran yang masih berjalan menahan penghapusan (EC-A2).
const activeRedemption = `status IN ('REQUESTED', 'APPROVED', 'PROCESSING', 'SHIPPED')`

// deletedName: pengganti nama di data yang disimpan (HA-4). Tampil sebagai nama member di riwayat admin.
const deletedName = "Akun dihapus"

type deactivationPreview struct {
	Available     int64 `json:"available_points"`
	Pending       int64 `json:"pending_points"`
	Linked        int   `json:"linked_accounts_count"`
	Redemptions   int   `json:"active_redemptions_count"`
	CanDeactivate bool  `json:"can_deactivate"`
}

func loadPreview(ctx context.Context, q db.Q, membershipID int64) (*deactivationPreview, error) {
	p := &deactivationPreview{}
	if err := q.QueryRow(ctx, `SELECT
		  COALESCE((SELECT available FROM point_balances WHERE membership_id = $1 AND point_type = 'REWARD'), 0),
		  COALESCE((SELECT pending FROM point_balances WHERE membership_id = $1 AND point_type = 'REWARD'), 0),
		  (SELECT count(*) FROM membership_customer_mappings WHERE membership_id = $1 AND status IN ('LINKED', 'SUSPENDED')),
		  (SELECT count(*) FROM redemptions WHERE membership_id = $1 AND `+activeRedemption+`)`, membershipID).
		Scan(&p.Available, &p.Pending, &p.Linked, &p.Redemptions); err != nil {
		return nil, err
	}
	p.CanDeactivate = p.Redemptions == 0
	return p, nil
}

func (s *Service) handleDeactivationPreview(w http.ResponseWriter, r *http.Request) error {
	p, err := loadPreview(r.Context(), s.pool, members.MemberFrom(r.Context()).MembershipID)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, p, nil)
	return nil
}

func (s *Service) handleDeactivate(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		OTPToken     string `json:"otp_token"`
		Acknowledged bool   `json:"acknowledged"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	if in.OTPToken == "" {
		f.Add("otp_token", "REQUIRED")
	}
	if !in.Acknowledged {
		f.Add("acknowledged", "REQUIRED")
	}
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	now := s.now()
	var files []string
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var phone string
		if err := tx.QueryRow(ctx, `SELECT phone_e164 FROM member_users WHERE id = $1 AND anonymized_at IS NULL FOR UPDATE`,
			m.UserID).Scan(&phone); err != nil {
			return err
		}
		// Kode verifikasi harus dikirim ke nomor akun ini (RN-3).
		tokPhone, err := s.mem.UseOTPToken(ctx, tx, in.OTPToken, "DELETE_ACCOUNT")
		if err != nil {
			return err
		}
		if tokPhone != phone {
			return httpx.E(400, "OTP_TOKEN_INVALID", "otp_token tidak sah")
		}
		// HA-2: poin siap ditukar hangus. ForfeitAll mengunci saldo poin lebih dulu, sama seperti pengajuan penukaran,
		// sehingga pemeriksaan penukaran berjalan di bawah ini melihat penukaran yang baru saja dibuat.
		forfeited, err := s.pts.ForfeitAll(ctx, tx, m.MembershipID, m.UserID)
		if err != nil {
			return err
		}
		var active int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM redemptions WHERE membership_id = $1 AND `+activeRedemption,
			m.MembershipID).Scan(&active); err != nil {
			return err
		}
		if active > 0 {
			return httpx.ErrConflict("selesaikan penukaran yang berjalan dulu").With("reason", "ACTIVE_REDEMPTION")
		}
		// HA-3: lepas semua akun pelanggan; pengajuan yang masih diperiksa ditutup.
		unlinked, err := s.releaseAll(ctx, tx, m, now)
		if err != nil {
			return err
		}
		// HA-4: foto bukti klaim dihapus dari penyimpanan setelah transaksi berhasil.
		rows, err := tx.Query(ctx, `SELECT e.object_key FROM mapping_evidence e
			JOIN membership_customer_mappings mm ON mm.id = e.mapping_id WHERE mm.membership_id = $1`, m.MembershipID)
		if err != nil {
			return err
		}
		if files, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		for _, q := range []string{
			`UPDATE redemptions SET shipping_address_snapshot = NULL WHERE membership_id = $1 AND shipping_address_snapshot IS NOT NULL`,
			`UPDATE memberships SET company_name = NULL, pic_name = NULL, address = NULL, distribution_area = NULL WHERE id = $1`,
		} {
			if _, err := tx.Exec(ctx, q, m.MembershipID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE member_users SET name = $2, phone_e164 = '', email = NULL, password_hash = NULL,
			password_set_at = NULL, failed_login_count = 0, locked_until = NULL, account_status = 'INACTIVE',
			deactivated_at = $3, anonymized_at = $3 WHERE id = $1`, m.UserID, deletedName, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE member_devices SET fcm_token = NULL, revoked_at = COALESCE(revoked_at, $2)
			WHERE member_user_id = $1`, m.UserID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE member_sessions SET revoked_at = $2, revoke_reason = 'ACCOUNT_DELETED'
			WHERE member_user_id = $1 AND revoked_at IS NULL`, m.UserID, now); err != nil {
			return err
		}
		uid := m.UserID
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "MEMBER", ActorID: &uid, Action: "member.account_delete",
			EntityType: "member", EntityID: m.PublicID.String(),
			After: map[string]any{"forfeited_points": forfeited, "released_mappings": unlinked}})
	})
	if err != nil {
		return err
	}
	if s.store != nil {
		for _, k := range files {
			if err := s.store.Delete(k); err != nil {
				slog.WarnContext(ctx, "hapus foto bukti klaim gagal", "err", err)
			}
		}
	}
	httpx.NoContent(w)
	return nil
}

// releaseAll melepas mapping member yang masih berjalan. LINKED/SUSPENDED mengikuti aturan "Lepas" admin
// (TD-27, poin tertunda kembali Belum diklaim lewat mapping.reassign RELEASE); pengajuan yang masih diperiksa
// ditutup. Riwayat ditulis langsung tanpa notifikasi ke member yang sudah dihapus.
func (s *Service) releaseAll(ctx context.Context, tx pgx.Tx, m *members.Member, now time.Time) (int, error) {
	rows, err := tx.Query(ctx, `SELECT id, status, linked_at FROM membership_customer_mappings WHERE membership_id = $1
		AND status IN ('PENDING_VERIFICATION', 'WAITING_MEMBER_DOCUMENT', 'LINKED', 'SUSPENDED') ORDER BY id FOR UPDATE`,
		m.MembershipID)
	if err != nil {
		return 0, err
	}
	type link struct {
		id       int64
		status   string
		linkedAt *time.Time
	}
	ls, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (link, error) {
		var x link
		return x, r.Scan(&x.id, &x.status, &x.linkedAt)
	})
	if err != nil {
		return 0, err
	}
	note := "Akun dihapus member"
	uid := m.UserID
	for _, x := range ls {
		at := now
		if x.linkedAt != nil && at.Before(*x.linkedAt) {
			at = *x.linkedAt
		}
		if _, err := tx.Exec(ctx, `UPDATE membership_customer_mappings SET status = 'UNLINKED', unlinked_at = $2 WHERE id = $1`,
			x.id, at); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO mapping_history (mapping_id, from_status, to_status, actor_type, actor_id, note,
			created_at) VALUES ($1, $2, 'UNLINKED', 'MEMBER', $3, $4, $5)`, x.id, x.status, uid, note, at); err != nil {
			return 0, err
		}
		if x.status == "LINKED" || x.status == "SUSPENDED" {
			if err := s.pts.QueueReassign(ctx, tx, x.id, "RELEASE", at); err != nil {
				return 0, err
			}
		}
	}
	return len(ls), nil
}
