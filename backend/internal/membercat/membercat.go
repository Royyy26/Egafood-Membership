// Package membercat membaca kategori member dari tabel member_categories (dokumen 51 KM-3/KM-4).
// Daftar kategori adalah data yang diatur Super Admin, bukan konstanta kode. Paket ini hanya membaca;
// tambah, ubah, dan hapus ada di adminview.
package membercat

import (
	"context"

	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/db"
)

// Category: satu kategori member.
type Category struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	SortOrder   int     `json:"sort_order"`
	Active      bool    `json:"is_active"`
	Default     bool    `json:"is_default"`
}

// List: semua kategori (aktif dan nonaktif) dalam urutan tampil.
func List(ctx context.Context, q db.Q) ([]Category, error) {
	rows, err := q.Query(ctx, `SELECT code, name, description, sort_order, is_active, is_default
		FROM member_categories ORDER BY sort_order, lower(name), code`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Category, error) {
		var c Category
		err := r.Scan(&c.Code, &c.Name, &c.Description, &c.SortOrder, &c.Active, &c.Default)
		return c, err
	})
}

// Codes: kode semua kategori dalam urutan tampil; activeOnly membatasi ke kategori aktif.
func Codes(cats []Category, activeOnly bool) []string {
	out := make([]string, 0, len(cats))
	for _, c := range cats {
		if !activeOnly || c.Active {
			out = append(out, c.Code)
		}
	}
	return out
}

// Names: kode → nama tampilan.
func Names(cats []Category) map[string]string {
	out := make(map[string]string, len(cats))
	for _, c := range cats {
		out[c.Code] = c.Name
	}
	return out
}

// Find: kategori dengan kode itu, atau nil.
func Find(cats []Category, code string) *Category {
	for i := range cats {
		if cats[i].Code == code {
			return &cats[i]
		}
	}
	return nil
}

// AllCodes: kode semua kategori (termasuk nonaktif) langsung dari database.
func AllCodes(ctx context.Context, q db.Q) ([]string, error) {
	cats, err := List(ctx, q)
	if err != nil {
		return nil, err
	}
	return Codes(cats, false), nil
}

// IsActive: true bila kode itu kategori yang aktif.
func IsActive(ctx context.Context, q db.Q, code string) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM member_categories WHERE code = $1 AND is_active)`, code).Scan(&ok)
	return ok, err
}

// Exists: true bila kode itu kategori (aktif atau nonaktif).
func Exists(ctx context.Context, q db.Q, code string) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM member_categories WHERE code = $1)`, code).Scan(&ok)
	return ok, err
}

// DefaultSQL: subkueri kode kategori bawaan member baru.
const DefaultSQL = `(SELECT code FROM member_categories WHERE is_default)`
