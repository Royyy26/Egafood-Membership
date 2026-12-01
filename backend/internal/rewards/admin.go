package rewards

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// ---- antrean A-05 ----

type memberRef struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Category string    `json:"category"`
}

type adminRedemption struct {
	ID         uuid.UUID `json:"id"`
	Number     string    `json:"redemption_number"`
	Member     memberRef `json:"member"`
	RewardName string    `json:"reward_name"`
	Points     int64     `json:"points_used"`
	Status     string    `json:"status"`
	Requested  time.Time `json:"requested_at"`
	Risks      []string  `json:"risk_flags"`

	id, membership, rewardID int64
	stock                    int
	debt, available          int64
}

type adminHistory struct {
	From  *string   `json:"from_status"`
	To    string    `json:"to_status"`
	Actor *string   `json:"actor_name"`
	Note  *string   `json:"note"`
	At    time.Time `json:"at"`
}

type adminRedemptionDetail struct {
	adminRedemption
	Stock     int              `json:"reward_stock"`
	Available int64            `json:"member_available_points"`
	Debt      int64            `json:"member_point_debt"`
	Address   *shippingAddress `json:"shipping_address"`
	Courier   *string          `json:"courier"`
	Tracking  *string          `json:"tracking_number"`
	Reason    *string          `json:"rejected_reason_label"`
	Restock   *bool            `json:"rejected_restock"`
	History   []adminHistory   `json:"history"`
}

// riskCfg: ambang RX-5 dari Konfigurasi sistem. Kunci yang belum diisi tidak menghasilkan penanda.
type riskCfg struct{ highValue, lowStock *int64 }

func loadRisk(ctx context.Context, q db.Q) (riskCfg, error) {
	hv, err := optSetting(ctx, q, "redemption.high_value_threshold_points")
	if err != nil {
		return riskCfg{}, err
	}
	ls, err := optSetting(ctx, q, "reward.low_stock_threshold")
	return riskCfg{hv, ls}, err
}

// flags: penanda hanya untuk penukaran yang masih menunggu keputusan atau pengiriman (Diajukan, Disetujui).
// ACCOUNT_RECENTLY_LINKED belum dihasilkan: belum ada kunci konfigurasi ambangnya (dokumen 38).
func (c riskCfg) flags(x *adminRedemption) []string {
	out := []string{}
	if x.Status != "REQUESTED" && x.Status != "APPROVED" {
		return out
	}
	if c.highValue != nil && x.Points >= *c.highValue {
		out = append(out, "HIGH_VALUE")
	}
	if c.lowStock != nil && int64(x.stock) <= *c.lowStock {
		out = append(out, "LOW_STOCK")
	}
	if x.debt > 0 {
		out = append(out, "PENDING_CORRECTION")
	}
	return out
}

const adminCols = `d.id, d.membership_id, d.reward_id, d.public_id, d.redemption_number, ms.public_id, u.name, ms.category,
	d.reward_snapshot->>'name', d.points_used, d.status, d.requested_at, r.stock, COALESCE(b.point_debt, 0),
	COALESCE(b.available, 0)`

const adminFrom = ` FROM redemptions d JOIN memberships ms ON ms.id = d.membership_id
	JOIN member_users u ON u.id = ms.member_user_id JOIN rewards r ON r.id = d.reward_id
	LEFT JOIN point_balances b ON b.membership_id = d.membership_id AND b.point_type = 'REWARD' `

// riskSQL: padanan SQL dari riskCfg.flags untuk filter "Ada catatan risiko" ($1 = nilai tinggi, $2 = stok rendah).
const riskSQL = `(d.status IN ('REQUESTED','APPROVED') AND (($1::bigint IS NOT NULL AND d.points_used >= $1)
	OR ($2::bigint IS NOT NULL AND r.stock <= $2) OR COALESCE(b.point_debt, 0) > 0))`

func scanAdmin(row pgx.Row) (*adminRedemption, error) {
	x := &adminRedemption{}
	err := row.Scan(&x.id, &x.membership, &x.rewardID, &x.ID, &x.Number, &x.Member.ID, &x.Member.Name, &x.Member.Category,
		&x.RewardName, &x.Points, &x.Status, &x.Requested, &x.stock, &x.debt, &x.available)
	return x, err
}

var allStatuses = append(append([]string{}, ongoing...), done...)

func (s *Service) handleAdminList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	qs := r.URL.Query()
	f := httpx.Fields{}
	var status *string
	if v := qs.Get("status"); v != "" {
		if !contains(allStatuses, v) {
			f.Add("status", "INVALID")
		}
		status = &v
	}
	var hasRisk *bool
	switch qs.Get("has_risk") {
	case "":
	case "true":
		t := true
		hasRisk = &t
	case "false":
		t := false
		hasRisk = &t
	default:
		f.Add("has_risk", "INVALID")
	}
	q := strings.TrimSpace(qs.Get("q"))
	if utf8.RuneCountInString(q) > 100 {
		f.Add("q", "TOO_LONG")
	}
	if err := f.Err(); err != nil {
		return err
	}
	rc, err := loadRisk(ctx, s.pool)
	if err != nil {
		return err
	}
	// $1 $2 ambang, $3 has_risk, $4 q. Jumlah per tab memakai filter yang sama kecuali status.
	where := `WHERE ($3::boolean IS NULL OR ` + riskSQL + ` = $3)
		AND ($4 = '' OR d.redemption_number ILIKE '%' || $4 || '%' OR u.name ILIKE '%' || $4 || '%'
		     OR d.reward_snapshot->>'name' ILIKE '%' || $4 || '%' OR ms.membership_number ILIKE '%' || $4 || '%')`
	args := []any{rc.highValue, rc.lowStock, hasRisk, q}
	counts := map[string]int{}
	for _, st := range allStatuses {
		counts[st] = 0
	}
	rows, err := s.pool.Query(ctx, `SELECT d.status, count(*)`+adminFrom+where+` GROUP BY d.status`, args...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return err
		}
		counts[st] = n
	}
	if err := rows.Err(); err != nil {
		return err
	}
	total := 0
	if status != nil {
		total = counts[*status]
	} else {
		for _, n := range counts {
			total += n
		}
	}
	order := `d.requested_at DESC, d.id DESC`
	if status != nil && *status == "REQUESTED" { // RX-1: Diajukan terlama dulu
		order = `d.requested_at, d.id`
	}
	rows, err = s.pool.Query(ctx, `SELECT `+adminCols+adminFrom+where+` AND ($5::text IS NULL OR d.status = $5)
		ORDER BY `+order+` OFFSET $6 LIMIT $7`, append(args, status, (page-1)*size, size)...)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*adminRedemption, error) { return scanAdmin(row) })
	if err != nil {
		return err
	}
	for _, x := range list {
		x.Risks = rc.flags(x)
	}
	httpx.Data(w, 200, list, map[string]any{"page": page, "page_size": size, "total": total, "counts_by_status": counts})
	return nil
}

func (s *Service) adminDetail(ctx context.Context, q db.Q, id int64) (*adminRedemptionDetail, error) {
	x, err := scanAdmin(q.QueryRow(ctx, `SELECT `+adminCols+adminFrom+`WHERE d.id = $1`, id))
	if err != nil {
		return nil, err
	}
	rc, err := loadRisk(ctx, q)
	if err != nil {
		return nil, err
	}
	x.Risks = rc.flags(x)
	out := &adminRedemptionDetail{adminRedemption: *x, Stock: x.stock, Available: x.available, Debt: x.debt}
	if err := q.QueryRow(ctx, `SELECT d.shipping_address_snapshot, d.courier, d.tracking_number, rc.label, d.rejected_restock
		FROM redemptions d LEFT JOIN reason_codes rc ON rc.id = d.rejected_reason_code_id WHERE d.id = $1`, id).
		Scan(&out.Address, &out.Courier, &out.Tracking, &out.Reason, &out.Restock); err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `SELECT h.from_status, h.to_status,
		  CASE h.actor_type WHEN 'ADMIN' THEN a.name WHEN 'MEMBER' THEN u.name END, h.note, h.created_at
		FROM redemption_status_history h
		LEFT JOIN admin_users a ON h.actor_type = 'ADMIN' AND a.id = h.actor_id
		LEFT JOIN member_users u ON h.actor_type = 'MEMBER' AND u.id = h.actor_id
		WHERE h.redemption_id = $1 ORDER BY h.created_at, h.id`, id)
	if err != nil {
		return nil, err
	}
	out.History, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (adminHistory, error) {
		var h adminHistory
		return h, r.Scan(&h.From, &h.To, &h.Actor, &h.Note, &h.At)
	})
	return out, err
}

// lookup: id internal dari parameter path, tanpa kunci.
func (s *Service) lookup(ctx context.Context, q db.Q, r *http.Request) (int64, int64, error) {
	pub, err := redemptionParam(r)
	if err != nil {
		return 0, 0, err
	}
	var id, membership int64
	err = q.QueryRow(ctx, `SELECT id, membership_id FROM redemptions WHERE public_id = $1`, pub).Scan(&id, &membership)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, httpx.ErrNotFound()
	}
	return id, membership, err
}

func (s *Service) handleAdminGet(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id, _, err := s.lookup(ctx, s.pool, r)
	if err != nil {
		return err
	}
	out, err := s.adminDetail(ctx, s.pool, id)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// ---- perpindahan status ----

// conflict: STATE_CONFLICT dengan status terkini, siapa, dan kapan (A-05.13, RX-6).
func conflict(ctx context.Context, tx pgx.Tx, id int64, status string) error {
	e := httpx.ErrConflict("status penukaran sudah berubah").With("reason", status).With("status", status)
	var actor *string
	var at time.Time
	err := tx.QueryRow(ctx, `SELECT CASE h.actor_type WHEN 'ADMIN' THEN a.name WHEN 'MEMBER' THEN u.name END, h.created_at
		FROM redemption_status_history h
		LEFT JOIN admin_users a ON h.actor_type = 'ADMIN' AND a.id = h.actor_id
		LEFT JOIN member_users u ON h.actor_type = 'MEMBER' AND u.id = h.actor_id
		WHERE h.redemption_id = $1 ORDER BY h.created_at DESC, h.id DESC LIMIT 1`, id).Scan(&actor, &at)
	if err == nil {
		e = e.With("changed_by", actor).With("changed_at", at)
	}
	return e
}

// locked: baris penukaran terkunci beserta status dan stoknya.
type locked struct {
	id, membership, reward int64
	pub                    uuid.UUID
	number, status         string
	points                 int64
}

func lockRedemption(ctx context.Context, tx pgx.Tx, id int64) (*locked, error) {
	x := &locked{id: id}
	err := tx.QueryRow(ctx, `SELECT membership_id, reward_id, public_id, redemption_number, status, points_used
		FROM redemptions WHERE id = $1 FOR UPDATE`, id).Scan(&x.membership, &x.reward, &x.pub, &x.number, &x.status, &x.points)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrNotFound()
	}
	return x, err
}

// step: satu perpindahan status oleh admin tanpa menyentuh poin (setujui, proses, kirim, selesai).
type step struct {
	from    string
	to      string
	action  string
	event   string
	set     string // kolom tambahan untuk UPDATE, memakai $3 dan seterusnya
	args    []any
	payload map[string]any
}

func (s *Service) move(ctx context.Context, tx pgx.Tx, id, adminID int64, st step) (*locked, error) {
	x, err := lockRedemption(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if x.status != st.from {
		return nil, conflict(ctx, tx, id, x.status)
	}
	now := s.now()
	q := `UPDATE redemptions SET status = '` + st.to + `'`
	if st.set != "" {
		q += `, ` + st.set
	}
	if _, err := tx.Exec(ctx, q+` WHERE id = $1 AND $2::timestamptz IS NOT NULL`, append([]any{id, now}, st.args...)...); err != nil {
		return nil, err
	}
	if err := history(ctx, tx, id, strp(x.status), st.to, "ADMIN", &adminID, nil, now); err != nil {
		return nil, err
	}
	payload := map[string]any{"redemption_id": x.pub, "number": x.number}
	for k, v := range st.payload {
		payload[k] = v
	}
	if err := outbox(ctx, tx, st.event, id, payload, now); err != nil {
		return nil, err
	}
	after := map[string]any{"status": st.to}
	for k, v := range st.payload {
		after[k] = v
	}
	return x, admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &adminID, Action: st.action,
		EntityType: entityRedemption, EntityID: x.pub.String(), Before: map[string]any{"status": x.status}, After: after})
}

func (s *Service) respond(w http.ResponseWriter, r *http.Request, id int64) error {
	out, err := s.adminDetail(r.Context(), s.pool, id)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) simple(w http.ResponseWriter, r *http.Request, st func() (step, error)) error {
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	id, _, err := s.lookup(ctx, s.pool, r)
	if err != nil {
		return err
	}
	x, err := st()
	if err != nil {
		return err
	}
	if err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := s.move(ctx, tx, id, p.AdminID, x)
		return err
	}); err != nil {
		return err
	}
	return s.respond(w, r, id)
}

func approveStep(adminID int64) step {
	return step{from: "REQUESTED", to: "APPROVED", action: "redemption.approve", event: "redemption.approved",
		set: `approved_at = $2, approved_by_admin_id = $3`, args: []any{adminID}}
}

// handleApprove: setujui satu. Item berpenanda risiko tetap boleh disetujui satu per satu (RX-2).
func (s *Service) handleApprove(w http.ResponseWriter, r *http.Request) error {
	p := admin.PrincipalFrom(r.Context())
	return s.simple(w, r, func() (step, error) { return approveStep(p.AdminID), nil })
}

func (s *Service) handleProcess(w http.ResponseWriter, r *http.Request) error {
	return s.simple(w, r, func() (step, error) {
		return step{from: "APPROVED", to: "PROCESSING", action: "redemption.process", event: "redemption.processing"}, nil
	})
}

// handleShip: kurir teks bebas sampai ada daftar kurir di Konfigurasi sistem; tanggal kirim = saat disimpan (dokumen 38).
func (s *Service) handleShip(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Courier  string `json:"courier"`
		Tracking string `json:"tracking_number"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	return s.simple(w, r, func() (step, error) {
		in.Courier, in.Tracking = strings.TrimSpace(in.Courier), strings.TrimSpace(in.Tracking)
		f := httpx.Fields{}
		if n := utf8.RuneCountInString(in.Courier); n < 1 || n > 100 {
			f.Add("courier", "LENGTH")
		}
		if n := utf8.RuneCountInString(in.Tracking); n < 1 || n > 100 {
			f.Add("tracking_number", "LENGTH")
		}
		return step{from: "PROCESSING", to: "SHIPPED", action: "redemption.ship", event: "redemption.shipped",
			set: `shipped_at = $2, courier = $3, tracking_number = $4`, args: []any{in.Courier, in.Tracking},
			payload: map[string]any{"courier": in.Courier, "tracking_number": in.Tracking}}, f.Err()
	})
}

func (s *Service) handleComplete(w http.ResponseWriter, r *http.Request) error {
	return s.simple(w, r, func() (step, error) {
		return step{from: "SHIPPED", to: "COMPLETED", action: "redemption.complete", event: "redemption.completed",
			set: `completed_at = $2`}, nil
	})
}

// handleApproveBatch: item berpenanda risiko tidak ikut (RX-2, RX-6). Satu transaksi; hanya baris penukaran yang dikunci.
func (s *Service) handleApproveBatch(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs []uuid.UUID `json:"redemption_ids"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if len(in.IDs) < 1 || len(in.IDs) > 100 {
		return httpx.Fields{"redemption_ids": "LENGTH"}.Err()
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	type skip struct {
		ID     uuid.UUID `json:"redemption_id"`
		Reason string    `json:"reason"`
	}
	out := struct {
		Approved []uuid.UUID `json:"approved"`
		Skipped  []skip      `json:"skipped"`
	}{[]uuid.UUID{}, []skip{}}
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		rc, err := loadRisk(ctx, tx)
		if err != nil {
			return err
		}
		seen := map[uuid.UUID]bool{}
		for _, pub := range in.IDs {
			if seen[pub] {
				continue
			}
			seen[pub] = true
			// Kunci baris dulu, baru baca penandanya.
			var id int64
			err := tx.QueryRow(ctx, `SELECT id FROM redemptions WHERE public_id = $1 FOR UPDATE`, pub).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				out.Skipped = append(out.Skipped, skip{pub, "NOT_FOUND"})
				continue
			}
			if err != nil {
				return err
			}
			x, err := scanAdmin(tx.QueryRow(ctx, `SELECT `+adminCols+adminFrom+`WHERE d.id = $1`, id))
			if err != nil {
				return err
			}
			switch {
			case x.Status != "REQUESTED":
				out.Skipped = append(out.Skipped, skip{pub, "STATUS_CHANGED"})
			case len(rc.flags(x)) > 0:
				out.Skipped = append(out.Skipped, skip{pub, "HAS_RISK"})
			default:
				if _, err := s.move(ctx, tx, id, p.AdminID, approveStep(p.AdminID)); err != nil {
					return err
				}
				out.Approved = append(out.Approved, pub)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// handleReject: dari Diajukan atau Disetujui (PRD). Poin dikembalikan; stok +1 hanya bila restock (RX-4).
// Urutan kunci sama dengan penukaran: saldo member, baris penukaran, lalu reward.
func (s *Service) handleReject(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Code    string  `json:"reason_code"`
		Note    *string `json:"note"`
		Restock *bool   `json:"restock"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	if in.Code == "" {
		f.Add("reason_code", "REQUIRED")
	}
	if in.Restock == nil {
		f.Add("restock", "REQUIRED")
	}
	var note *string
	if in.Note != nil {
		t := strings.TrimSpace(*in.Note)
		if utf8.RuneCountInString(t) > 500 {
			f.Add("note", "TOO_LONG")
		} else if t != "" {
			note = &t
		}
	}
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	id, membership, err := s.lookup(ctx, s.pool, r)
	if err != nil {
		return err
	}
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var codeID int64
		var needsNote bool
		var label string
		err := tx.QueryRow(ctx, `SELECT id, requires_note, label FROM reason_codes WHERE context = 'REDEMPTION_REJECTION'
			AND code = $1 AND active`, in.Code).Scan(&codeID, &needsNote, &label)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Fields{"reason_code": "INVALID"}.Err()
		}
		if err != nil {
			return err
		}
		if needsNote && (note == nil || utf8.RuneCountInString(*note) < 5) {
			return httpx.Fields{"note": "REQUIRED"}.Err()
		}
		wl, err := s.pts.OpenWallet(ctx, tx, membership)
		if err != nil {
			return err
		}
		x, err := lockRedemption(ctx, tx, id)
		if err != nil {
			return err
		}
		if x.status != "REQUESTED" && x.status != "APPROVED" {
			return conflict(ctx, tx, id, x.status)
		}
		now := s.now()
		refunded, err := refund(ctx, tx, wl, id)
		if err != nil {
			return err
		}
		if *in.Restock {
			if _, err := tx.Exec(ctx, `SELECT 1 FROM rewards WHERE id = $1 FOR UPDATE`, x.reward); err != nil {
				return err
			}
			if err := stockMove(ctx, tx, x.reward, 1, "REDEMPTION_REJECTED_RESTOCK", id, &p.AdminID, now); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE redemptions SET status = 'REJECTED', rejected_at = $2, rejected_by_admin_id = $3,
			rejected_reason_code_id = $4, rejected_note = $5, rejected_restock = $6 WHERE id = $1`,
			id, now, p.AdminID, codeID, note, *in.Restock); err != nil {
			return err
		}
		aid := p.AdminID
		if err := history(ctx, tx, id, strp(x.status), "REJECTED", "ADMIN", &aid, note, now); err != nil {
			return err
		}
		if err := outbox(ctx, tx, "redemption.rejected", id, map[string]any{"redemption_id": x.pub, "number": x.number,
			"reason_label": label, "points_refunded": refunded}, now); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &aid, Action: "redemption.reject",
			EntityType: entityRedemption, EntityID: x.pub.String(), Before: map[string]any{"status": x.status},
			After: map[string]any{"status": "REJECTED", "reason_code": in.Code, "note": note, "restock": *in.Restock,
				"points_refunded": refunded}})
	})
	if err != nil {
		return err
	}
	return s.respond(w, r, id)
}
