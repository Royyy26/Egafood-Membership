package adminview

// Kategori member (dokumen 51 KM-3, Q-2/Q-3). Daftar dibaca semua admin yang boleh melihat member; tambah, ubah,
// nonaktifkan, dan hapus hanya dengan izin member_categories:manage (Super Admin). Kode tetap sesudah dibuat.
// Kategori yang masih dipakai member, aturan poin, atau reward tidak bisa dihapus, hanya dinonaktifkan.
// Kategori bawaan member baru selalu tepat satu dan harus aktif.

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/admin"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

var categoryCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,29}$`)

// categoryReaders: izin yang cukup untuk membaca daftar kategori (bukan data sensitif).
var categoryReaders = []string{"members:view", "mappings:view", "point_rules:view", "rewards:view", "reports:view",
	"dashboard:view", "member_categories:manage"}

type categoryView struct {
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	SortOrder   int       `json:"sort_order"`
	Active      bool      `json:"is_active"`
	Default     bool      `json:"is_default"`
	Members     int       `json:"member_count"`
	Rules       int       `json:"rule_count"`
	Rewards     int       `json:"reward_count"`
	InUse       bool      `json:"in_use"`
	UpdatedAt   time.Time `json:"updated_at"`
}

const categorySelect = `SELECT c.code, c.name, c.description, c.sort_order, c.is_active, c.is_default, c.updated_at,
	  (SELECT count(*) FROM memberships ms WHERE ms.category = c.code)::int,
	  (SELECT count(*) FROM point_rule_versions p WHERE p.membership_category = c.code)::int,
	  (SELECT count(*) FROM rewards r WHERE c.code = ANY(r.target_categories))::int
	FROM member_categories c`

func scanCategory(r pgx.Row) (categoryView, error) {
	var c categoryView
	err := r.Scan(&c.Code, &c.Name, &c.Description, &c.SortOrder, &c.Active, &c.Default, &c.UpdatedAt,
		&c.Members, &c.Rules, &c.Rewards)
	c.InUse = c.Members+c.Rules+c.Rewards > 0
	return c, err
}

func loadCategory(ctx context.Context, q db.Q, code string, lock bool) (*categoryView, error) {
	sql := categorySelect + ` WHERE c.code = $1`
	if lock {
		sql += ` FOR UPDATE OF c`
	}
	c, err := scanCategory(q.QueryRow(ctx, sql, code))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrNotFound()
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Service) handleCategories(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.pool.Query(r.Context(), categorySelect+` ORDER BY c.sort_order, lower(c.name), c.code`)
	if err != nil {
		return err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (categoryView, error) { return scanCategory(r) })
	if err != nil {
		return err
	}
	if out == nil {
		out = []categoryView{}
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// categoryInput: kolom yang tidak dikirim tidak berubah. description "" mengosongkan deskripsi.
type categoryInput struct {
	Code        *string `json:"code"`
	Name        *string `json:"name"`
	Description *string `json:"description"`
	SortOrder   *int    `json:"sort_order"`
	Active      *bool   `json:"is_active"`
	Default     *bool   `json:"is_default"`
}

// clean memvalidasi isi; create mewajibkan kode dan nama.
func (in *categoryInput) clean(create bool) error {
	f := httpx.Fields{}
	if create {
		if in.Code == nil {
			f.Add("code", "REQUIRED")
		} else if v := strings.ToUpper(strings.TrimSpace(*in.Code)); !categoryCode.MatchString(v) {
			f.Add("code", "FORMAT")
		} else {
			in.Code = &v
		}
		if in.Name == nil {
			f.Add("name", "REQUIRED")
		}
	} else if in.Code != nil {
		f.Add("code", "NOT_ALLOWED")
	}
	if in.Name != nil {
		v := strings.Join(strings.Fields(*in.Name), " ")
		if n := utf8.RuneCountInString(v); n < 1 || n > 60 {
			f.Add("name", "LENGTH")
		}
		in.Name = &v
	}
	if in.Description != nil {
		v := strings.TrimSpace(*in.Description)
		if utf8.RuneCountInString(v) > 200 {
			f.Add("description", "LENGTH")
		}
		in.Description = &v
	}
	if in.SortOrder != nil && (*in.SortOrder < 0 || *in.SortOrder > 999) {
		f.Add("sort_order", "OUT_OF_RANGE")
	}
	return f.Err()
}

// uniqueErr menerjemahkan pelanggaran unik menjadi kesalahan kolom.
func uniqueErr(err error) error {
	switch {
	case db.IsUniqueViolation(err, "member_categories_pkey"):
		return httpx.Fields{"code": "DUPLICATE"}.Err()
	case db.IsUniqueViolation(err, "member_categories_name_key"):
		return httpx.Fields{"name": "DUPLICATE"}.Err()
	}
	return err
}

func nullIfEmpty(p *string) *string {
	if p == nil || *p == "" {
		return nil
	}
	return p
}

func (s *Service) handleCreateCategory(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var in categoryInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := in.clean(true); err != nil {
		return err
	}
	if in.Active != nil && !*in.Active && in.Default != nil && *in.Default {
		return httpx.Fields{"is_default": "INACTIVE"}.Err()
	}
	aid := admin.PrincipalFrom(ctx).AdminID
	var out *categoryView
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		order := 0
		if in.SortOrder != nil {
			order = *in.SortOrder
		} else if err := tx.QueryRow(ctx, `SELECT LEAST(999, COALESCE(max(sort_order), 0) + 10) FROM member_categories`).
			Scan(&order); err != nil {
			return err
		}
		active := in.Active == nil || *in.Active
		def := in.Default != nil && *in.Default
		if def {
			if _, err := tx.Exec(ctx, `UPDATE member_categories SET is_default = false, updated_at = now() WHERE is_default`); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO member_categories (code, name, description, sort_order, is_active, is_default)
			VALUES ($1, $2, $3, $4, $5, $6)`, *in.Code, *in.Name, nullIfEmpty(in.Description), order, active, def); err != nil {
			return uniqueErr(err)
		}
		c, err := loadCategory(ctx, tx, *in.Code, false)
		if err != nil {
			return err
		}
		out = c
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &aid, Action: "member_category.create",
			EntityType: "member_category", EntityID: c.Code, After: categoryAudit(c)})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

func categoryAudit(c *categoryView) map[string]any {
	return map[string]any{"name": c.Name, "description": c.Description, "sort_order": c.SortOrder,
		"is_active": c.Active, "is_default": c.Default}
}

func (s *Service) handleUpdateCategory(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	code := chi.URLParam(r, "code")
	var in categoryInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := in.clean(false); err != nil {
		return err
	}
	aid := admin.PrincipalFrom(ctx).AdminID
	var out *categoryView
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		cur, err := loadCategory(ctx, tx, code, true)
		if err != nil {
			return err
		}
		name, desc, order, active, def := cur.Name, cur.Description, cur.SortOrder, cur.Active, cur.Default
		if in.Name != nil {
			name = *in.Name
		}
		if in.Description != nil {
			desc = nullIfEmpty(in.Description)
		}
		if in.SortOrder != nil {
			order = *in.SortOrder
		}
		if in.Active != nil {
			active = *in.Active
		}
		if in.Default != nil {
			def = *in.Default
		}
		switch {
		case cur.Default && !def:
			// Bawaan dipindah dengan menjadikan kategori lain bawaan, bukan dengan mematikannya di sini.
			return httpx.Fields{"is_default": "DEFAULT_REQUIRED"}.Err()
		case def && !active:
			if cur.Default {
				return httpx.E(409, "DEFAULT_CATEGORY", "kategori bawaan member baru tidak bisa dinonaktifkan")
			}
			return httpx.Fields{"is_default": "INACTIVE"}.Err()
		}
		if def && !cur.Default {
			if _, err := tx.Exec(ctx, `UPDATE member_categories SET is_default = false, updated_at = now() WHERE is_default`); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE member_categories SET name = $2, description = $3, sort_order = $4, is_active = $5,
			is_default = $6, updated_at = now() WHERE code = $1`, code, name, desc, order, active, def); err != nil {
			return uniqueErr(err)
		}
		after, err := loadCategory(ctx, tx, code, false)
		if err != nil {
			return err
		}
		out = after
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &aid, Action: "member_category.update",
			EntityType: "member_category", EntityID: code, Before: categoryAudit(cur), After: categoryAudit(after)})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

// handleDeleteCategory: hanya kategori yang tidak dipakai dan bukan bawaan (Q-3).
func (s *Service) handleDeleteCategory(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	code := chi.URLParam(r, "code")
	aid := admin.PrincipalFrom(ctx).AdminID
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		cur, err := loadCategory(ctx, tx, code, true)
		if err != nil {
			return err
		}
		if cur.Default {
			return httpx.E(409, "DEFAULT_CATEGORY", "kategori bawaan member baru tidak bisa dihapus")
		}
		if cur.InUse {
			return httpx.E(409, "CATEGORY_IN_USE", "kategori masih dipakai; nonaktifkan saja").
				With("member_count", cur.Members).With("rule_count", cur.Rules).With("reward_count", cur.Rewards)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM member_categories WHERE code = $1`, code); err != nil {
			if db.IsForeignKeyViolation(err) {
				return httpx.E(409, "CATEGORY_IN_USE", "kategori masih dipakai; nonaktifkan saja")
			}
			return err
		}
		return admin.Audit(ctx, tx, admin.AuditEntry{ActorType: "ADMIN", ActorID: &aid, Action: "member_category.delete",
			EntityType: "member_category", EntityID: code, Before: categoryAudit(cur)})
	})
	if err != nil {
		return err
	}
	httpx.NoContent(w)
	return nil
}
