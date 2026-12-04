package rewards

// Katalog reward admin A-22/A-23 (I-5b, dokumen 39): kategori, reward, stok manual, dan gambar.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/membercat"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

const (
	imagePrefix   = "reward/"
	maxImageBytes = 5 << 20 // sama dengan batas foto bukti (RG-9)
	maxRewardPts  = 1_000_000_000_000
	maxStock      = 1_000_000
)

var (
	rewardStatuses = []string{"DRAFT", "ACTIVE", "INACTIVE"}
	imageTypes     = []string{"image/jpeg", "image/png", "image/webp"}
	imageName      = regexp.MustCompile(`^[a-f0-9]{32}$`)
)

// fieldErr: satu galat field yang masih bisa ditambah details.
func fieldErr(field, code string) *httpx.Error {
	return httpx.E(422, "VALIDATION_FAILED", "input tidak valid").With("fields", map[string]string{field: code})
}

// ---- kategori ----

type adminCategory struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	SortOrder   int       `json:"sort_order"`
	Active      bool      `json:"active"`
	RewardCount int       `json:"reward_count"`
	id          int64
}

const categoryCols = `c.id, c.public_id, c.name, c.sort_order, c.active,
	(SELECT count(*) FROM rewards r WHERE r.category_id = c.id AND r.deleted_at IS NULL)`

func scanCategory(row pgx.Row) (*adminCategory, error) {
	c := &adminCategory{}
	return c, row.Scan(&c.id, &c.ID, &c.Name, &c.SortOrder, &c.Active, &c.RewardCount)
}

func listCategories(ctx context.Context, q db.Q) ([]*adminCategory, error) {
	rows, err := q.Query(ctx, `SELECT `+categoryCols+` FROM reward_categories c ORDER BY c.sort_order, c.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (*adminCategory, error) { return scanCategory(r) })
}

func (s *Service) handleCategoryList(w http.ResponseWriter, r *http.Request) error {
	list, err := listCategories(r.Context(), s.pool)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, list, nil)
	return nil
}

// categoryName: 2–60 karakter, unik tanpa membedakan huruf besar. Dipanggil di dalam transaksi yang memegang kunci kategori.
func categoryName(ctx context.Context, tx pgx.Tx, name string, self int64) (string, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 2 || n > 60 {
		return "", httpx.Fields{"name": "LENGTH"}.Err()
	}
	var dup bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reward_categories WHERE lower(name) = lower($1) AND id <> $2)`,
		name, self).Scan(&dup); err != nil {
		return "", err
	}
	if dup {
		return "", httpx.Fields{"name": "DUPLICATE"}.Err()
	}
	return name, nil
}

// lockCategories: satu kunci untuk semua perubahan kategori (nama unik dan urutan).
func lockCategories(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('reward_categories'))`)
	return err
}

func (s *Service) handleCategoryCreate(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *adminCategory
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockCategories(ctx, tx); err != nil {
			return err
		}
		name, err := categoryName(ctx, tx, in.Name, 0)
		if err != nil {
			return err
		}
		var id int64
		if err := tx.QueryRow(ctx, `INSERT INTO reward_categories (public_id, name, sort_order)
			VALUES ($1, $2, (SELECT COALESCE(max(sort_order), 0) + 1 FROM reward_categories)) RETURNING id`,
			uuid.New(), name).Scan(&id); err != nil {
			return err
		}
		if out, err = scanCategory(tx.QueryRow(ctx, `SELECT `+categoryCols+` FROM reward_categories c WHERE c.id = $1`, id)); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "reward_category.create",
			EntityType: entityCategory, EntityID: out.ID.String(), After: map[string]any{"name": name}})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

func (s *Service) handleCategoryUpdate(w http.ResponseWriter, r *http.Request) error {
	pub, err := uuid.Parse(chi.URLParam(r, "category_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	var in struct {
		Name   *string `json:"name"`
		Active *bool   `json:"active"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Name == nil && in.Active == nil {
		return httpx.Fields{"body": "REQUIRED"}.Err()
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *adminCategory
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockCategories(ctx, tx); err != nil {
			return err
		}
		cur, err := scanCategory(tx.QueryRow(ctx, `SELECT `+categoryCols+` FROM reward_categories c WHERE c.public_id = $1`, pub))
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrNotFound()
		}
		if err != nil {
			return err
		}
		name, active := cur.Name, cur.Active
		if in.Name != nil {
			if name, err = categoryName(ctx, tx, *in.Name, cur.id); err != nil {
				return err
			}
		}
		if in.Active != nil {
			active = *in.Active
		}
		if name == cur.Name && active == cur.Active {
			out = cur
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE reward_categories SET name = $2, active = $3 WHERE id = $1`, cur.id, name, active); err != nil {
			return err
		}
		out = &adminCategory{ID: cur.ID, Name: name, SortOrder: cur.SortOrder, Active: active, RewardCount: cur.RewardCount}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "reward_category.update",
			EntityType: entityCategory, EntityID: cur.ID.String(),
			Before: map[string]any{"name": cur.Name, "active": cur.Active}, After: map[string]any{"name": name, "active": active}})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) handleCategoryReorder(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs []uuid.UUID `json:"category_ids"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out []*adminCategory
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockCategories(ctx, tx); err != nil {
			return err
		}
		all, err := listCategories(ctx, tx)
		if err != nil {
			return err
		}
		byPub := map[uuid.UUID]*adminCategory{}
		for _, c := range all {
			byPub[c.ID] = c
		}
		seen := map[uuid.UUID]bool{}
		for _, id := range in.IDs {
			if byPub[id] == nil || seen[id] {
				return httpx.Fields{"category_ids": "INVALID"}.Err()
			}
			seen[id] = true
		}
		if len(in.IDs) != len(all) { // harus berisi semua kategori; daftar lama berarti ada perubahan di tempat lain
			return httpx.Fields{"category_ids": "INCOMPLETE"}.Err()
		}
		before := make([]string, len(all))
		for i, c := range all {
			before[i] = c.ID.String()
		}
		for i, id := range in.IDs {
			if _, err := tx.Exec(ctx, `UPDATE reward_categories SET sort_order = $2 WHERE id = $1`, byPub[id].id, i+1); err != nil {
				return err
			}
		}
		if out, err = listCategories(ctx, tx); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "reward_category.reorder",
			EntityType: entityCategory, Before: map[string]any{"order": before}, After: map[string]any{"order": in.IDs}})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// ---- reward ----

type adminCatRef struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Active bool      `json:"active"`
}

type adminReward struct {
	ID        uuid.UUID    `json:"id"`
	Name      string       `json:"name"`
	Category  *adminCatRef `json:"category"`
	Points    int64        `json:"required_points"`
	Stock     int          `json:"stock"`
	LowStock  bool         `json:"low_stock"`
	Status    string       `json:"status"`
	StartAt   *time.Time   `json:"start_at"`
	EndAt     *time.Time   `json:"end_at"`
	Targets   []string     `json:"target_categories"`
	HasImage  bool         `json:"has_image"`
	Redeemed  int          `json:"redeemed_count"`
	UpdatedAt time.Time    `json:"updated_at"`

	id          int64
	catID       *int64
	image       *string
	description *string
	terms       *string
}

type stockMovement struct {
	Change     int       `json:"change"`
	StockAfter int       `json:"stock_after"`
	Reason     string    `json:"reason"`
	Number     *string   `json:"redemption_number"`
	AdminName  *string   `json:"admin_name"`
	Note       *string   `json:"note"`
	At         time.Time `json:"at"`
}

type adminRewardDetail struct {
	*adminReward
	Description *string         `json:"description"`
	Terms       *string         `json:"terms"`
	InProgress  int             `json:"in_progress_count"`
	CanDelete   bool            `json:"can_delete"`
	Movements   []stockMovement `json:"stock_movements"`
}

const adminRewardCols = `r.id, r.public_id, r.name, r.category_id, c.public_id, c.name, c.active, r.required_points, r.stock,
	r.status, r.start_at, r.end_at, r.target_categories, r.image_object_key, r.description, r.terms, r.updated_at,
	(SELECT count(*) FROM redemptions d WHERE d.reward_id = r.id AND d.status NOT IN ('REJECTED','CANCELLED'))`

const adminRewardFrom = ` FROM rewards r LEFT JOIN reward_categories c ON c.id = r.category_id `

func scanAdminReward(row pgx.Row, low *int64) (*adminReward, error) {
	x := &adminReward{}
	var catPub *uuid.UUID
	var catName *string
	var catActive *bool
	if err := row.Scan(&x.id, &x.ID, &x.Name, &x.catID, &catPub, &catName, &catActive, &x.Points, &x.Stock, &x.Status,
		&x.StartAt, &x.EndAt, &x.Targets, &x.image, &x.description, &x.terms, &x.UpdatedAt, &x.Redeemed); err != nil {
		return nil, err
	}
	if catPub != nil {
		x.Category = &adminCatRef{ID: *catPub, Name: *catName, Active: *catActive}
	}
	if x.Targets == nil {
		x.Targets = []string{}
	}
	x.HasImage = x.image != nil
	x.LowStock = low != nil && int64(x.Stock) <= *low
	return x, nil
}

func (s *Service) handleRewardList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	qs := r.URL.Query()
	f := httpx.Fields{}
	var status *string
	if v := qs.Get("status"); v != "" {
		if !contains(rewardStatuses, v) {
			f.Add("status", "INVALID")
		}
		status = &v
	}
	var cat *uuid.UUID
	if v := qs.Get("category_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			f.Add("category_id", "INVALID")
		}
		cat = &id
	}
	lowOnly := false
	switch qs.Get("low_stock") {
	case "", "false":
	case "true":
		lowOnly = true
	default:
		f.Add("low_stock", "INVALID")
	}
	q := strings.TrimSpace(qs.Get("q"))
	if utf8.RuneCountInString(q) > 100 {
		f.Add("q", "TOO_LONG")
	}
	if err := f.Err(); err != nil {
		return err
	}
	low, err := optSetting(ctx, s.pool, "reward.low_stock_threshold")
	if err != nil {
		return err
	}
	if lowOnly && low == nil { // ambang belum diisi: tidak ada reward yang dianggap stok rendah
		httpx.Data(w, 200, []*adminReward{}, map[string]any{"page": page, "page_size": size, "total": 0,
			"counts_by_status": map[string]int{"DRAFT": 0, "ACTIVE": 0, "INACTIVE": 0}, "low_stock_count": nil, "low_stock_threshold": nil})
		return nil
	}
	// $1 kategori, $2 q, $3 ambang stok rendah (dipakai bila $4), $4 hanya stok rendah, $5 status.
	base := `WHERE r.deleted_at IS NULL AND ($1::uuid IS NULL OR c.public_id = $1) AND ($2 = '' OR r.name ILIKE '%' || $2 || '%')`
	lowSQL := ` AND (NOT $4::boolean OR r.stock <= $3::bigint)`
	args := []any{cat, q, low, lowOnly}
	counts := map[string]int{"DRAFT": 0, "ACTIVE": 0, "INACTIVE": 0}
	rows, err := s.pool.Query(ctx, `SELECT r.status, count(*)`+adminRewardFrom+base+lowSQL+` GROUP BY r.status`, args...)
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
	var lowCount *int
	if low != nil {
		var n int
		if err := s.pool.QueryRow(ctx, `SELECT count(*)`+adminRewardFrom+base+` AND r.stock <= $3::bigint
			AND ($4::text IS NULL OR r.status = $4)`, cat, q, low, status).Scan(&n); err != nil {
			return err
		}
		lowCount = &n
	}
	total := 0
	for st, n := range counts {
		if status == nil || *status == st {
			total += n
		}
	}
	rows, err = s.pool.Query(ctx, `SELECT `+adminRewardCols+adminRewardFrom+base+lowSQL+` AND ($5::text IS NULL OR r.status = $5)
		ORDER BY lower(r.name), r.id OFFSET $6 LIMIT $7`, cat, q, low, lowOnly, status, (page-1)*size, size)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*adminReward, error) { return scanAdminReward(row, low) })
	if err != nil {
		return err
	}
	httpx.Data(w, 200, list, map[string]any{"page": page, "page_size": size, "total": total, "counts_by_status": counts,
		"low_stock_count": lowCount, "low_stock_threshold": low})
	return nil
}

func (s *Service) rewardDetail(ctx context.Context, q db.Q, id int64) (*adminRewardDetail, error) {
	low, err := optSetting(ctx, q, "reward.low_stock_threshold")
	if err != nil {
		return nil, err
	}
	x, err := scanAdminReward(q.QueryRow(ctx, `SELECT `+adminRewardCols+adminRewardFrom+`WHERE r.id = $1`, id), low)
	if err != nil {
		return nil, err
	}
	out := &adminRewardDetail{adminReward: x, Description: x.description, Terms: x.terms}
	var any bool
	if err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status IN ('REQUESTED','APPROVED','PROCESSING','SHIPPED')),
		count(*) > 0 FROM redemptions WHERE reward_id = $1`, id).Scan(&out.InProgress, &any); err != nil {
		return nil, err
	}
	out.CanDelete = !any
	rows, err := q.Query(ctx, `SELECT m.change, m.stock_after, m.reason, d.redemption_number, a.name, m.note, m.created_at
		FROM reward_stock_movements m LEFT JOIN redemptions d ON d.id = m.redemption_id
		LEFT JOIN admin_users a ON a.id = m.admin_user_id
		WHERE m.reward_id = $1 ORDER BY m.created_at DESC, m.id DESC LIMIT 20`, id)
	if err != nil {
		return nil, err
	}
	out.Movements, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (stockMovement, error) {
		var m stockMovement
		return m, r.Scan(&m.Change, &m.StockAfter, &m.Reason, &m.Number, &m.AdminName, &m.Note, &m.At)
	})
	return out, err
}

// rewardID: id internal reward yang belum dihapus.
func rewardID(ctx context.Context, q db.Q, r *http.Request, lock bool) (int64, error) {
	pub, err := uuid.Parse(chi.URLParam(r, "reward_id"))
	if err != nil {
		return 0, httpx.ErrNotFound()
	}
	sql := `SELECT id FROM rewards WHERE public_id = $1 AND deleted_at IS NULL`
	if lock {
		sql += ` FOR UPDATE`
	}
	var id int64
	err = q.QueryRow(ctx, sql, pub).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.ErrNotFound()
	}
	return id, err
}

func (s *Service) handleRewardGet(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id, err := rewardID(ctx, s.pool, r, false)
	if err != nil {
		return err
	}
	out, err := s.rewardDetail(ctx, s.pool, id)
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

type rewardInput struct {
	Name         string     `json:"name"`
	CategoryID   *uuid.UUID `json:"category_id"`
	Description  *string    `json:"description"`
	Terms        *string    `json:"terms"`
	Points       int64      `json:"required_points"`
	StartAt      *time.Time `json:"start_at"`
	EndAt        *time.Time `json:"end_at"`
	Targets      []string   `json:"target_categories"`
	Status       string     `json:"status"`
	InitialStock *int       `json:"initial_stock"`
	UpdatedAt    *time.Time `json:"updated_at"`

	catID *int64
}

func optText(v *string, max int, field string, f httpx.Fields) *string {
	if v == nil {
		return nil
	}
	t := strings.TrimSpace(*v)
	if t == "" {
		return nil
	}
	if utf8.RuneCountInString(t) > max {
		f.Add(field, "TOO_LONG")
	}
	return &t
}

// check memvalidasi isi dan menerjemahkan kategori. cur nil berarti membuat reward baru.
func (in *rewardInput) check(ctx context.Context, tx pgx.Tx, cur *adminReward) error {
	f := httpx.Fields{}
	in.Name = strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(in.Name); n < 2 || n > 120 {
		f.Add("name", "LENGTH")
	}
	in.Description = optText(in.Description, 2000, "description", f)
	in.Terms = optText(in.Terms, 2000, "terms", f)
	if in.Points < 1 || in.Points > maxRewardPts {
		f.Add("required_points", "OUT_OF_RANGE")
	}
	if in.StartAt != nil && in.EndAt != nil && !in.EndAt.After(*in.StartAt) {
		f.Add("end_at", "BEFORE_START")
	}
	if in.Targets == nil {
		f.Add("target_categories", "REQUIRED")
	}
	// Kategori dari member_categories (dokumen 51 KM-4). Kategori nonaktif tidak bisa ditambahkan sebagai target baru,
	// tetapi target lama yang sudah tersimpan tetap boleh dipertahankan.
	cats, err := membercat.List(ctx, tx)
	if err != nil {
		return err
	}
	for i, t := range in.Targets {
		c := membercat.Find(cats, t)
		switch {
		case c == nil || slices.Contains(in.Targets[:i], t):
			f.Add("target_categories", "INVALID")
		case !c.Active && (cur == nil || !slices.Contains(cur.Targets, t)):
			f.Add("target_categories", "CATEGORY_INACTIVE")
		}
	}
	slices.Sort(in.Targets)
	if !contains(rewardStatuses, in.Status) {
		f.Add("status", "INVALID")
	}
	if cur == nil {
		if in.InitialStock == nil {
			f.Add("initial_stock", "REQUIRED")
		} else if *in.InitialStock < 0 || *in.InitialStock > maxStock {
			f.Add("initial_stock", "OUT_OF_RANGE")
		}
		if in.UpdatedAt != nil {
			f.Add("updated_at", "NOT_ALLOWED")
		}
	} else {
		if in.UpdatedAt == nil {
			f.Add("updated_at", "REQUIRED")
		}
		if in.InitialStock != nil {
			f.Add("initial_stock", "NOT_ALLOWED")
		}
	}
	if in.CategoryID != nil {
		var id int64
		var active bool
		err := tx.QueryRow(ctx, `SELECT id, active FROM reward_categories WHERE public_id = $1`, *in.CategoryID).Scan(&id, &active)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			f.Add("category_id", "INVALID")
		case err != nil:
			return err
		default:
			in.catID = &id
			// Kategori nonaktif hanya boleh tetap dipakai reward yang memang sudah di sana.
			if !active && (cur == nil || cur.catID == nil || *cur.catID != id) {
				f.Add("category_id", "INACTIVE")
			}
		}
	}
	return f.Err()
}

func eqTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

func eqStr(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func eqID(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// snapshot untuk audit log.
func (x *adminReward) snapshot() map[string]any {
	var cat any
	if x.Category != nil {
		cat = x.Category.ID
	}
	return map[string]any{"name": x.Name, "category_id": cat, "required_points": x.Points, "status": x.Status,
		"start_at": x.StartAt, "end_at": x.EndAt, "target_categories": x.Targets, "description": x.description, "terms": x.terms}
}

func (s *Service) handleRewardCreate(w http.ResponseWriter, r *http.Request) error {
	var in rewardInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *adminRewardDetail
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := in.check(ctx, tx, nil); err != nil {
			return err
		}
		now := s.now()
		var id int64
		if err := tx.QueryRow(ctx, `INSERT INTO rewards (public_id, category_id, name, description, terms, required_points, stock,
			  status, start_at, end_at, target_categories, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12) RETURNING id`,
			uuid.New(), in.catID, in.Name, in.Description, in.Terms, in.Points, *in.InitialStock, in.Status, in.StartAt, in.EndAt,
			in.Targets, now).Scan(&id); err != nil {
			return err
		}
		if *in.InitialStock > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO reward_stock_movements (reward_id, change, stock_after, reason, admin_user_id, created_at)
				VALUES ($1, $2, $2, 'INITIAL', $3, $4)`, id, *in.InitialStock, p.AdminID, now); err != nil {
				return err
			}
		}
		var err error
		if out, err = s.rewardDetail(ctx, tx, id); err != nil {
			return err
		}
		after := out.snapshot()
		after["initial_stock"] = *in.InitialStock
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "reward.create",
			EntityType: entityReward, EntityID: out.ID.String(), After: after})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

func (s *Service) handleRewardUpdate(w http.ResponseWriter, r *http.Request) error {
	var in rewardInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *adminRewardDetail
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		id, err := rewardID(ctx, tx, r, true)
		if err != nil {
			return err
		}
		cur, err := s.rewardDetail(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := in.check(ctx, tx, cur.adminReward); err != nil {
			return err
		}
		if !in.UpdatedAt.Truncate(time.Microsecond).Equal(cur.UpdatedAt.Truncate(time.Microsecond)) {
			return httpx.ErrConflict("reward sudah diubah").With("reason", "MODIFIED").With("updated_at", cur.UpdatedAt)
		}
		// Field selain konten butuh rewards:edit (permissions.yaml: rewards:edit_content hanya teks dan gambar).
		locked := httpx.Fields{}
		if !eqID(in.catID, cur.catID) {
			locked.Add("category_id", "NOT_ALLOWED")
		}
		if in.Points != cur.Points {
			locked.Add("required_points", "NOT_ALLOWED")
		}
		if in.Status != cur.Status {
			locked.Add("status", "NOT_ALLOWED")
		}
		if !eqTime(in.StartAt, cur.StartAt) {
			locked.Add("start_at", "NOT_ALLOWED")
		}
		if !eqTime(in.EndAt, cur.EndAt) {
			locked.Add("end_at", "NOT_ALLOWED")
		}
		if !slices.Equal(in.Targets, cur.Targets) {
			locked.Add("target_categories", "NOT_ALLOWED")
		}
		if len(locked) > 0 && !p.Has("rewards:edit") {
			return httpx.ErrForbidden("hanya konten yang boleh diubah").With("fields", locked)
		}
		if len(locked) == 0 && in.Name == cur.Name && eqStr(in.Description, cur.description) && eqStr(in.Terms, cur.terms) {
			out = cur
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE rewards SET category_id = $2, name = $3, description = $4, terms = $5,
			required_points = $6, status = $7, start_at = $8, end_at = $9, target_categories = $10 WHERE id = $1`,
			id, in.catID, in.Name, in.Description, in.Terms, in.Points, in.Status, in.StartAt, in.EndAt, in.Targets); err != nil {
			return err
		}
		if out, err = s.rewardDetail(ctx, tx, id); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "reward.update",
			EntityType: entityReward, EntityID: out.ID.String(), Before: cur.snapshot(), After: out.snapshot()})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) handleRewardDelete(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var img *string
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		id, err := rewardID(ctx, tx, r, true)
		if err != nil {
			return err
		}
		cur, err := s.rewardDetail(ctx, tx, id)
		if err != nil {
			return err
		}
		if !cur.CanDelete { // PRD 11.6: yang sudah pernah ditukar hanya bisa dinonaktifkan
			return httpx.ErrConflict("reward sudah pernah ditukar").With("reason", "HAS_REDEMPTIONS")
		}
		if _, err := tx.Exec(ctx, `UPDATE rewards SET deleted_at = $2, image_object_key = NULL WHERE id = $1`, id, s.now()); err != nil {
			return err
		}
		img = cur.image
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "reward.delete",
			EntityType: entityReward, EntityID: cur.ID.String(), Before: cur.snapshot()})
	})
	if err != nil {
		return err
	}
	s.dropImage(ctx, img)
	httpx.NoContent(w)
	return nil
}

func (s *Service) handleStockAdjust(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Change int    `json:"change"`
		Note   string `json:"note"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	f := httpx.Fields{}
	if in.Change == 0 || in.Change < -maxStock || in.Change > maxStock {
		f.Add("change", "OUT_OF_RANGE")
	}
	in.Note = strings.TrimSpace(in.Note)
	if n := utf8.RuneCountInString(in.Note); n < 5 || n > 200 {
		f.Add("note", "LENGTH")
	}
	if err := f.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *adminRewardDetail
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		id, err := rewardID(ctx, tx, r, true)
		if err != nil {
			return err
		}
		var stock int
		var pub uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT stock, public_id FROM rewards WHERE id = $1`, id).Scan(&stock, &pub); err != nil {
			return err
		}
		after := stock + in.Change
		if after < 0 || after > maxStock {
			return fieldErr("change", "OUT_OF_RANGE").With("stock", stock)
		}
		now := s.now()
		if _, err := tx.Exec(ctx, `UPDATE rewards SET stock = $2 WHERE id = $1`, id, after); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO reward_stock_movements (reward_id, change, stock_after, reason, admin_user_id, note, created_at)
			VALUES ($1, $2, $3, 'MANUAL_ADJUST', $4, $5, $6)`, id, in.Change, after, p.AdminID, in.Note, now); err != nil {
			return err
		}
		if out, err = s.rewardDetail(ctx, tx, id); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "reward.stock_adjust",
			EntityType: entityReward, EntityID: pub.String(), Before: map[string]any{"stock": stock},
			After: map[string]any{"stock": after, "change": in.Change, "note": in.Note}})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// ---- gambar (I5-3) ----

var errNoStore = httpx.E(503, "INTERNAL_ERROR", "penyimpanan gambar belum diatur")

func (s *Service) dropImage(ctx context.Context, key *string) {
	if key == nil || s.store == nil {
		return
	}
	if err := s.store.Delete(*key); err != nil {
		slog.ErrorContext(ctx, "hapus gambar reward", "key", *key, "err", err)
	}
}

func (s *Service) handleImagePut(w http.ResponseWriter, r *http.Request) error {
	if s.store == nil {
		return errNoStore
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxImageBytes+1))
	if err != nil {
		return err
	}
	switch {
	case len(body) == 0:
		return httpx.Fields{"body": "REQUIRED"}.Err()
	case len(body) > maxImageBytes:
		return fieldErr("body", "TOO_LARGE").With("max_bytes", maxImageBytes)
	case !contains(imageTypes, http.DetectContentType(body)): // jenis dari isi berkas, bukan dari header
		return httpx.Fields{"body": "NOT_AN_IMAGE"}.Err()
	}
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	key := imagePrefix + hex.EncodeToString(b)
	if err := s.store.Write(key, body); err != nil {
		return err
	}
	var out *adminRewardDetail
	var old *string
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		id, err := rewardID(ctx, tx, r, true)
		if err != nil {
			return err
		}
		var pub uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT image_object_key, public_id FROM rewards WHERE id = $1`, id).Scan(&old, &pub); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE rewards SET image_object_key = $2 WHERE id = $1`, id, key); err != nil {
			return err
		}
		if out, err = s.rewardDetail(ctx, tx, id); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "reward.image_set",
			EntityType: entityReward, EntityID: pub.String(), Before: map[string]any{"image": old != nil},
			After: map[string]any{"image": true, "size_bytes": len(body), "content_type": http.DetectContentType(body)}})
	})
	if err != nil {
		s.dropImage(ctx, &key)
		return err
	}
	s.dropImage(ctx, old)
	httpx.Data(w, 200, out, nil)
	return nil
}

func (s *Service) handleImageDelete(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p := admin.PrincipalFrom(ctx)
	var out *adminRewardDetail
	var old *string
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		id, err := rewardID(ctx, tx, r, true)
		if err != nil {
			return err
		}
		var pub uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT image_object_key, public_id FROM rewards WHERE id = $1`, id).Scan(&old, &pub); err != nil {
			return err
		}
		if old != nil {
			if _, err := tx.Exec(ctx, `UPDATE rewards SET image_object_key = NULL WHERE id = $1`, id); err != nil {
				return err
			}
			if err := admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &p.AdminID, Action: "reward.image_delete",
				EntityType: entityReward, EntityID: pub.String(), Before: map[string]any{"image": true},
				After: map[string]any{"image": false}}); err != nil {
				return err
			}
		}
		out, err = s.rewardDetail(ctx, tx, id)
		return err
	})
	if err != nil {
		return err
	}
	s.dropImage(ctx, old)
	httpx.Data(w, 200, out, nil)
	return nil
}

// serveImage mengirim berkas; jenisnya dibaca dari isi berkas.
func (s *Service) serveImage(w http.ResponseWriter, key string, cache string) error {
	if s.store == nil {
		return httpx.ErrNotFound()
	}
	f, err := s.store.Open(key)
	if err != nil {
		return httpx.ErrNotFound()
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	ct := http.DetectContentType(head[:n])
	if !contains(imageTypes, ct) {
		return httpx.ErrNotFound()
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("Cache-Control", cache)
	h.Set("Content-Disposition", "inline")
	if strings.HasPrefix(cache, "public") {
		h.Set("Access-Control-Allow-Origin", "*") // gambar katalog bukan data pribadi (I5-3)
		h.Set("Cross-Origin-Resource-Policy", "cross-origin")
	}
	w.WriteHeader(200)
	_, _ = io.Copy(w, f)
	return nil
}

func (s *Service) handleAdminImage(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id, err := rewardID(ctx, s.pool, r, false)
	if err != nil {
		return err
	}
	var key *string
	if err := s.pool.QueryRow(ctx, `SELECT image_object_key FROM rewards WHERE id = $1`, id).Scan(&key); err != nil {
		return err
	}
	if key == nil {
		return httpx.ErrNotFound()
	}
	return s.serveImage(w, *key, "private, no-store")
}

// handlePublicImage: alamat tetap tanpa autentikasi. Nama berubah setiap gambar diganti, jadi boleh di-cache lama.
// Draf dan reward yang dihapus tidak disajikan (I5-3).
func (s *Service) handlePublicImage(w http.ResponseWriter, r *http.Request) error {
	name := chi.URLParam(r, "name")
	if !imageName.MatchString(name) {
		return httpx.ErrNotFound()
	}
	var ok bool
	if err := s.pool.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM rewards WHERE image_object_key = $1
		AND status IN ('ACTIVE','INACTIVE') AND deleted_at IS NULL)`, imagePrefix+name).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return httpx.ErrNotFound()
	}
	return s.serveImage(w, imagePrefix+name, "public, max-age=31536000, immutable")
}
