package rewards

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/members"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// ---- katalog (M-15, M-16) ----

type categoryRef struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type availability struct {
	State      string   `json:"state"`
	Shortfall  *int64   `json:"shortfall_points"`
	TargetCats []string `json:"target_categories"`
	// Nama tampilan target, urutan sama (dokumen 51 KM-4).
	TargetNames []string `json:"target_category_names"`
}

type memberReward struct {
	ID          uuid.UUID    `json:"id"`
	Name        string       `json:"name"`
	Category    *categoryRef `json:"category"`
	Points      int64        `json:"required_points"`
	ImageURL    *string      `json:"image_url"`
	StockStatus string       `json:"stock_status"`
	Avail       availability `json:"availability"`
}

type memberRewardDetail struct {
	memberReward
	Description *string `json:"description"`
	Terms       *string `json:"terms"`
}

// viewer: keadaan member yang menentukan bisa tidaknya menukar (dibaca tanpa kunci, untuk tampilan).
type viewer struct {
	category  string
	verified  bool
	available int64
	debt      int64
	lowStock  *int64
}

func (s *Service) viewer(ctx context.Context, q db.Q, m *members.Member) (*viewer, error) {
	v := &viewer{}
	var status string
	if err := q.QueryRow(ctx, `SELECT ms.category, u.account_status, COALESCE(b.available, 0), COALESCE(b.point_debt, 0)
		FROM memberships ms JOIN member_users u ON u.id = ms.member_user_id
		LEFT JOIN point_balances b ON b.membership_id = ms.id AND b.point_type = 'REWARD'
		WHERE ms.id = $1`, m.MembershipID).Scan(&v.category, &status, &v.available, &v.debt); err != nil {
		return nil, err
	}
	v.verified = status == "VERIFIED"
	low, err := optSetting(ctx, q, "reward.low_stock_threshold")
	if err != nil {
		return nil, err
	}
	v.lowStock = low
	return v, nil
}

// rewardRow: satu reward dengan kolom untuk member.
type rewardRow struct {
	id                  int64
	pub                 uuid.UUID
	name                string
	catPub              *uuid.UUID
	catName             *string
	points              int64
	stock               int
	targets             []string
	description, terms  *string
	status              string
	startAt, endAt      *time.Time
	catActive, notInCat bool
	image               *string
	targetNames         []string
}

const rewardCols = `r.id, r.public_id, r.name, c.public_id, c.name, r.required_points, r.stock, r.target_categories,
	r.description, r.terms, r.status, r.start_at, r.end_at, COALESCE(c.active, true), r.image_object_key,
	ARRAY(SELECT mc.name FROM unnest(r.target_categories) WITH ORDINALITY t(code, o)
	  JOIN member_categories mc ON mc.code = t.code ORDER BY t.o)`

func scanReward(row pgx.Row) (*rewardRow, error) {
	x := &rewardRow{}
	err := row.Scan(&x.id, &x.pub, &x.name, &x.catPub, &x.catName, &x.points, &x.stock, &x.targets, &x.description,
		&x.terms, &x.status, &x.startAt, &x.endAt, &x.catActive, &x.image, &x.targetNames)
	return x, err
}

// live: reward aktif, dalam periode, dan kategorinya aktif.
func (x *rewardRow) live(now time.Time) bool {
	return x.status == "ACTIVE" && x.catActive && (x.startAt == nil || !x.startAt.After(now)) &&
		(x.endAt == nil || x.endAt.After(now))
}

func forCategory(targets []string, cat string) bool {
	return len(targets) == 0 || contains(targets, cat)
}

func (s *Service) view(x *rewardRow, v *viewer) memberReward {
	out := memberReward{ID: x.pub, Name: x.name, Points: x.points, StockStatus: "IN_STOCK", ImageURL: s.imageURL(x.image),
		Avail: availability{State: "AVAILABLE", TargetCats: x.targets, TargetNames: x.targetNames}}
	if out.Avail.TargetCats == nil {
		out.Avail.TargetCats = []string{}
	}
	if out.Avail.TargetNames == nil {
		out.Avail.TargetNames = []string{}
	}
	if x.catPub != nil {
		out.Category = &categoryRef{ID: *x.catPub, Name: *x.catName}
	}
	switch {
	case x.stock <= 0:
		out.StockStatus = "OUT_OF_STOCK"
	case v.lowStock != nil && int64(x.stock) <= *v.lowStock:
		out.StockStatus = "LOW"
	}
	// Urutan alasan: yang tidak bisa diubah member lebih dulu (hi-fi 09: satu alasan per tombol nonaktif).
	switch {
	case !forCategory(x.targets, v.category):
		out.Avail.State = "NOT_FOR_CATEGORY"
	case !v.verified:
		out.Avail.State = "ACCOUNT_NOT_VERIFIED"
	case x.stock <= 0:
		out.Avail.State = "OUT_OF_STOCK"
	case v.debt > 0:
		out.Avail.State = "PENDING_CORRECTION"
	case v.available < x.points:
		out.Avail.State = "INSUFFICIENT_POINTS"
		short := x.points - v.available
		out.Avail.Shortfall = &short
	}
	return out
}

func (s *Service) handleCategories(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.pool.Query(r.Context(), `SELECT public_id, name FROM reward_categories WHERE active ORDER BY sort_order, name, id`)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (categoryRef, error) {
		var c categoryRef
		return c, r.Scan(&c.ID, &c.Name)
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, list, nil)
	return nil
}

// cursorOffset: kursor = offset terenkripsi (katalog dan daftar penukaran kecil per member).
func (s *Service) cursorOffset(r *http.Request) (int, int, error) {
	limit, err := httpx.IntQuery(r, "limit", 20, 1, 100)
	if err != nil {
		return 0, 0, err
	}
	off := 0
	if c := r.URL.Query().Get("cursor"); c != "" {
		v, err := s.cursors.Decode(c)
		if err != nil || v < 0 {
			return 0, 0, httpx.Fields{"cursor": "INVALID"}.Err()
		}
		off = int(v)
	}
	return off, limit, nil
}

func (s *Service) nextCursor(off, limit int, more bool) map[string]any {
	var next *string
	if more {
		c := s.cursors.Encode(int64(off + limit))
		next = &c
	}
	return map[string]any{"next_cursor": next}
}

// handleCatalog: M-15. Reward untuk kategori member lain tidak tampil (RR-1).
func (s *Service) handleCatalog(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	off, limit, err := s.cursorOffset(r)
	if err != nil {
		return err
	}
	var cat *uuid.UUID
	if c := r.URL.Query().Get("category_id"); c != "" {
		u, err := uuid.Parse(c)
		if err != nil {
			return httpx.Fields{"category_id": "INVALID"}.Err()
		}
		cat = &u
	}
	affordable := false
	if a := r.URL.Query().Get("affordable"); a != "" {
		b, err := strconv.ParseBool(a)
		if err != nil {
			return httpx.Fields{"affordable": "INVALID"}.Err()
		}
		affordable = b
	}
	v, err := s.viewer(ctx, s.pool, m)
	if err != nil {
		return err
	}
	var maxPts *int64
	if affordable {
		maxPts = &v.available
	}
	rows, err := s.pool.Query(ctx, `SELECT `+rewardCols+` FROM rewards r LEFT JOIN reward_categories c ON c.id = r.category_id
		WHERE r.deleted_at IS NULL AND r.status = 'ACTIVE' AND COALESCE(c.active, true)
		  AND (r.start_at IS NULL OR r.start_at <= $1) AND (r.end_at IS NULL OR r.end_at > $1)
		  AND (cardinality(r.target_categories) = 0 OR $2 = ANY(r.target_categories))
		  AND ($3::uuid IS NULL OR c.public_id = $3) AND ($4::bigint IS NULL OR r.required_points <= $4)
		ORDER BY r.required_points, r.id OFFSET $5 LIMIT $6`, s.now(), v.category, cat, maxPts, off, limit+1)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*rewardRow, error) { return scanReward(row) })
	if err != nil {
		return err
	}
	more := len(list) > limit
	if more {
		list = list[:limit]
	}
	out := make([]memberReward, 0, len(list))
	for _, x := range list {
		out = append(out, s.view(x, v))
	}
	httpx.Data(w, 200, out, s.nextCursor(off, limit, more))
	return nil
}

// handleReward: M-16. Reward kategori lain tetap bisa dibuka lewat tautan langsung dengan NOT_FOR_CATEGORY (RR-1).
func (s *Service) handleReward(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pub, err := uuid.Parse(chi.URLParam(r, "reward_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	x, err := scanReward(s.pool.QueryRow(ctx, `SELECT `+rewardCols+` FROM rewards r
		LEFT JOIN reward_categories c ON c.id = r.category_id WHERE r.public_id = $1 AND r.deleted_at IS NULL`, pub))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !x.live(s.now())) {
		return httpx.ErrNotFound()
	}
	if err != nil {
		return err
	}
	v, err := s.viewer(ctx, s.pool, members.MemberFrom(ctx))
	if err != nil {
		return err
	}
	httpx.Data(w, 200, memberRewardDetail{memberReward: s.view(x, v), Description: x.description, Terms: x.terms}, nil)
	return nil
}

// ---- tukar poin (M-17) ----

type shippingAddress struct {
	Recipient string  `json:"recipient_name"`
	Phone     string  `json:"phone_e164"`
	Line      string  `json:"address_line"`
	Notes     *string `json:"notes"`
}

var e164 = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

func (a *shippingAddress) check(f httpx.Fields) {
	a.Recipient, a.Line = strings.TrimSpace(a.Recipient), strings.TrimSpace(a.Line)
	if n := utf8.RuneCountInString(a.Recipient); n < 2 || n > 120 {
		f.Add("shipping_address.recipient_name", "LENGTH")
	}
	if !e164.MatchString(a.Phone) {
		f.Add("shipping_address.phone_e164", "INVALID")
	}
	if n := utf8.RuneCountInString(a.Line); n < 5 || n > 500 {
		f.Add("shipping_address.address_line", "LENGTH")
	}
	if a.Notes != nil {
		t := strings.TrimSpace(*a.Notes)
		if t == "" {
			a.Notes = nil
		} else if utf8.RuneCountInString(t) > 200 {
			f.Add("shipping_address.notes", "TOO_LONG")
		} else {
			a.Notes = &t
		}
	}
}

// handleRedeem: Phase 1 §B8 dalam satu transaksi. Kunci saldo member lalu reward (EC-RD1, EC-RD2).
func (s *Service) handleRedeem(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		RewardID uuid.UUID        `json:"reward_id"`
		Expected *int64           `json:"expected_points"`
		Address  *shippingAddress `json:"shipping_address"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if !admin.ValidIdempotencyKey(key) {
		f.Add("Idempotency-Key", "INVALID")
	}
	if in.RewardID == uuid.Nil {
		f.Add("reward_id", "REQUIRED")
	}
	if in.Expected == nil || *in.Expected < 0 {
		f.Add("expected_points", "REQUIRED")
	}
	if in.Address != nil {
		in.Address.check(f)
	}
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	var out *memberRedemption
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		wl, err := s.pts.OpenWallet(ctx, tx, m.MembershipID)
		if err != nil {
			return err
		}
		// Idempotensi (dokumen 19 §2): dicek setelah saldo terkunci, jadi permintaan kembar berjalan berurutan.
		var prevID int64
		var prevReward uuid.UUID
		var prevPts int64
		err = tx.QueryRow(ctx, `SELECT d.id, r.public_id, d.points_used FROM redemptions d JOIN rewards r ON r.id = d.reward_id
			WHERE d.membership_id = $1 AND d.idempotency_key = $2`, m.MembershipID, key).Scan(&prevID, &prevReward, &prevPts)
		if err == nil {
			if prevReward != in.RewardID || prevPts != *in.Expected {
				return httpx.E(422, "IDEMPOTENCY_KEY_REUSED", "kunci sama dengan isi berbeda")
			}
			out, err = s.memberRedemption(ctx, tx, `d.id = $1`, prevID)
			return err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		x, err := scanReward(tx.QueryRow(ctx, `SELECT `+rewardCols+` FROM rewards r
			LEFT JOIN reward_categories c ON c.id = r.category_id WHERE r.public_id = $1 AND r.deleted_at IS NULL
			FOR UPDATE OF r`, in.RewardID))
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		now := s.now()
		var cat, acct, name, phone string
		var addr *string
		if err := tx.QueryRow(ctx, `SELECT ms.category, u.account_status, u.name, u.phone_e164, ms.address
			FROM memberships ms JOIN member_users u ON u.id = ms.member_user_id WHERE ms.id = $1`, m.MembershipID).
			Scan(&cat, &acct, &name, &phone, &addr); err != nil {
			return err
		}
		switch {
		case !x.live(now):
			return httpx.E(409, "REWARD_NOT_AVAILABLE", "reward tidak aktif atau di luar periode")
		case !forCategory(x.targets, cat):
			return httpx.E(409, "NOT_FOR_CATEGORY", "reward bukan untuk kategori member")
		case acct != "VERIFIED":
			return httpx.E(409, "ACCOUNT_NOT_VERIFIED", "akun belum terverifikasi")
		case x.points != *in.Expected:
			return httpx.E(409, "PRICE_CHANGED", "harga poin berubah").With("current_points", x.points)
		case x.stock <= 0:
			return httpx.E(409, "OUT_OF_STOCK", "stok habis")
		case wl.Debt() > 0:
			return httpx.E(409, "PENDING_CORRECTION", "ada koreksi tertunda").With("point_debt", wl.Debt())
		case wl.Available() < x.points:
			return httpx.E(409, "POINTS_INSUFFICIENT", "poin tidak cukup").
				With("shortfall_points", x.points-wl.Available()).With("available_points", wl.Available())
		}
		ship := in.Address
		if ship == nil { // I5-7: alamat profil bila aplikasi tidak mengirim alamat lain
			if addr == nil || strings.TrimSpace(*addr) == "" {
				return httpx.Fields{"shipping_address": "REQUIRED"}.Err()
			}
			ship = &shippingAddress{Recipient: name, Phone: phone, Line: strings.TrimSpace(*addr)}
		}
		var format string
		if err := admin.RequireSetting(ctx, tx, "redemption.number_format", &format); err != nil {
			return err
		}
		number, err := members.FormatNumber(ctx, tx, format, "redemption_number_seq", "redemption.number_format")
		if err != nil {
			return err
		}
		snap := map[string]any{"name": x.name, "required_points": x.points, "reward_id": x.pub}
		if x.catName != nil {
			snap["category"] = *x.catName
		}
		var id int64
		var pub uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO redemptions (public_id, redemption_number, membership_id, reward_id, points_used,
			reward_snapshot, shipping_address_snapshot, status, idempotency_key, requested_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 'REQUESTED', $8, $9) RETURNING id, public_id`,
			uuid.New(), number, m.MembershipID, x.id, x.points, snap, ship, key, now).Scan(&id, &pub)
		if db.IsUniqueViolation(err, "redemptions_redemption_number_key") {
			return httpx.ErrConflict("nomor penukaran bentrok, coba lagi")
		}
		if err != nil {
			return err
		}
		if err := wl.Redeem(ctx, id, x.points, redeemKey(id)); err != nil {
			return err
		}
		if err := wl.Close(ctx); err != nil {
			return err
		}
		if err := stockMove(ctx, tx, x.id, -1, "REDEMPTION", id, nil, now); err != nil {
			return err
		}
		uid := m.UserID
		if err := history(ctx, tx, id, nil, "REQUESTED", "MEMBER", &uid, nil, now); err != nil {
			return err
		}
		if err := outbox(ctx, tx, "redemption.requested", id, map[string]any{"redemption_id": pub, "number": number,
			"reward_name": x.name, "points": x.points}, now); err != nil {
			return err
		}
		if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "MEMBER", ActorID: &uid, Action: "redemption.create",
			EntityType: entityRedemption, EntityID: pub.String(),
			After: map[string]any{"number": number, "reward": x.name, "points": x.points}}); err != nil {
			return err
		}
		out, err = s.memberRedemption(ctx, tx, `d.id = $1`, id)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

// ---- penukaran saya (M-19, M-20) ----

type historyItem struct {
	Status string    `json:"status"`
	At     time.Time `json:"at"`
}

type memberRedemption struct {
	ID         uuid.UUID `json:"id"`
	Number     string    `json:"redemption_number"`
	RewardName string    `json:"reward_name"`
	ImageURL   *string   `json:"reward_image_url"`
	Points     int64     `json:"points_used"`
	Status     string    `json:"status"`
	Requested  time.Time `json:"requested_at"`
	CanCancel  bool      `json:"can_cancel"`

	id         int64
	membership int64
	rewardID   int64
}

// memberRedemptionDetail: M-20.
type memberRedemptionDetail struct {
	*memberRedemption
	Address  *shippingAddress `json:"shipping_address"`
	Courier  *string          `json:"courier"`
	Tracking *string          `json:"tracking_number"`
	Reason   *string          `json:"rejected_reason_label"`
	Refunded *int64           `json:"points_refunded"`
	History  []historyItem    `json:"history"`
}

const redemptionCols = `d.id, d.membership_id, d.reward_id, d.public_id, d.redemption_number, d.reward_snapshot->>'name',
	d.points_used, d.status, d.requested_at,
	(SELECT r.image_object_key FROM rewards r WHERE r.id = d.reward_id AND r.status IN ('ACTIVE','INACTIVE') AND r.deleted_at IS NULL)`

const redemptionFrom = ` FROM redemptions d `

func (s *Service) scanRedemption(row pgx.Row) (*memberRedemption, error) {
	x := &memberRedemption{}
	var img *string
	err := row.Scan(&x.id, &x.membership, &x.rewardID, &x.ID, &x.Number, &x.RewardName, &x.Points, &x.Status, &x.Requested, &img)
	x.ImageURL = s.imageURL(img)
	x.CanCancel = x.Status == "REQUESTED"
	return x, err
}

// memberRedemption: satu penukaran (cond dengan $1).
func (s *Service) memberRedemption(ctx context.Context, q db.Q, cond string, args ...any) (*memberRedemption, error) {
	return s.scanRedemption(q.QueryRow(ctx, `SELECT `+redemptionCols+redemptionFrom+`WHERE `+cond, args...))
}

// memberDetail: M-20 dengan riwayat status dan poin yang dikembalikan.
func (s *Service) memberDetail(ctx context.Context, q db.Q, x *memberRedemption) (*memberRedemptionDetail, error) {
	out := &memberRedemptionDetail{memberRedemption: x}
	if err := q.QueryRow(ctx, `SELECT d.shipping_address_snapshot, d.courier, d.tracking_number, rc.label,
		  (SELECT l.points FROM point_ledger l WHERE l.redemption_id = d.id AND l.entry_type = 'REDEMPTION_REVERSAL')
		FROM redemptions d LEFT JOIN reason_codes rc ON rc.id = d.rejected_reason_code_id WHERE d.id = $1`, x.id).
		Scan(&out.Address, &out.Courier, &out.Tracking, &out.Reason, &out.Refunded); err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `SELECT to_status, created_at FROM redemption_status_history WHERE redemption_id = $1
		ORDER BY created_at, id`, x.id)
	if err != nil {
		return nil, err
	}
	out.History, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (historyItem, error) {
		var h historyItem
		return h, r.Scan(&h.Status, &h.At)
	})
	return out, err
}

func (s *Service) handleMyRedemptions(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	off, limit, err := s.cursorOffset(r)
	if err != nil {
		return err
	}
	var statuses []string
	switch g := r.URL.Query().Get("group"); g {
	case "":
	case "ONGOING":
		statuses = ongoing
	case "DONE":
		statuses = done
	default:
		return httpx.Fields{"group": "INVALID"}.Err()
	}
	rows, err := s.pool.Query(ctx, `SELECT `+redemptionCols+redemptionFrom+`WHERE d.membership_id = $1
		AND ($2::text[] IS NULL OR d.status = ANY($2)) ORDER BY d.requested_at DESC, d.id DESC OFFSET $3 LIMIT $4`,
		m.MembershipID, statuses, off, limit+1)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*memberRedemption, error) { return s.scanRedemption(row) })
	if err != nil {
		return err
	}
	more := len(list) > limit
	if more {
		list = list[:limit]
	}
	httpx.Data(w, 200, list, s.nextCursor(off, limit, more))
	return nil
}

func redemptionParam(r *http.Request) (uuid.UUID, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "redemption_id"))
	if err != nil {
		return uuid.Nil, httpx.ErrNotFound()
	}
	return pub, nil
}

func (s *Service) handleMyRedemption(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	pub, err := redemptionParam(r)
	if err != nil {
		return err
	}
	x, err := s.memberRedemption(ctx, s.pool, `d.public_id = $1 AND d.membership_id = $2`, pub, members.MemberFrom(ctx).MembershipID)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.ErrNotFound()
	}
	if err != nil {
		return err
	}
	out, err := s.memberDetail(ctx, s.pool, x)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// handleCancel: hanya saat Diajukan (I5-5, OBD-19). Poin dan stok dikembalikan.
func (s *Service) handleCancel(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	m := members.MemberFrom(ctx)
	pub, err := redemptionParam(r)
	if err != nil {
		return err
	}
	var out *memberRedemption
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		wl, err := s.pts.OpenWallet(ctx, tx, m.MembershipID)
		if err != nil {
			return err
		}
		x, err := s.scanRedemption(tx.QueryRow(ctx, `SELECT `+redemptionCols+redemptionFrom+`WHERE d.public_id = $1
			AND d.membership_id = $2 FOR UPDATE OF d`, pub, m.MembershipID))
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		if x.Status != "REQUESTED" {
			return httpx.ErrConflict("penukaran tidak bisa dibatalkan").With("reason", x.Status)
		}
		now := s.now()
		if _, err := refund(ctx, tx, wl, x.id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM rewards WHERE id = $1 FOR UPDATE`, x.rewardID); err != nil {
			return err
		}
		if err := stockMove(ctx, tx, x.rewardID, 1, "REDEMPTION_CANCELLED", x.id, nil, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE redemptions SET status = 'CANCELLED', cancelled_at = $2 WHERE id = $1`, x.id, now); err != nil {
			return err
		}
		uid := m.UserID
		if err := history(ctx, tx, x.id, strp(x.Status), "CANCELLED", "MEMBER", &uid, nil, now); err != nil {
			return err
		}
		if err := outbox(ctx, tx, "redemption.cancelled", x.id, map[string]any{"redemption_id": x.ID, "number": x.Number,
			"points_refunded": x.Points}, now); err != nil {
			return err
		}
		if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "MEMBER", ActorID: &uid, Action: "redemption.cancel",
			EntityType: entityRedemption, EntityID: x.ID.String(), Before: map[string]any{"status": x.Status},
			After: map[string]any{"status": "CANCELLED"}}); err != nil {
			return err
		}
		out, err = s.memberRedemption(ctx, tx, `d.id = $1`, x.id)
		return err
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}
