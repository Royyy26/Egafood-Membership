package admin

import (
	"context"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

type role struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Permissions []string  `json:"permissions"`

	internalID int64
}

var roleCodePattern = regexp.MustCompile(`^[A-Z_]+$`)

func loadRoles(ctx context.Context, q db.Q, where string, args ...any) ([]*role, error) {
	rows, err := q.Query(ctx, `
		SELECT r.id, r.public_id, r.code, r.name, r.description,
		       COALESCE(array_agg(rp.permission_code ORDER BY rp.permission_code)
		                FILTER (WHERE rp.permission_code IS NOT NULL), '{}')
		FROM roles r LEFT JOIN role_permissions rp ON rp.role_id = r.id `+where+`
		GROUP BY r.id ORDER BY r.name, r.id`, args...)
	if err != nil {
		return nil, err
	}
	out := []*role{}
	for rows.Next() {
		x := &role{}
		if err := rows.Scan(&x.internalID, &x.ID, &x.Code, &x.Name, &x.Description, &x.Permissions); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *Service) handleListRoles(w http.ResponseWriter, r *http.Request) error {
	rs, err := loadRoles(r.Context(), s.pool, "")
	if err != nil {
		return err
	}
	httpx.Data(w, 200, rs, nil)
	return nil
}

func (s *Service) handleListPermissions(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.pool.Query(r.Context(), `SELECT code, description FROM permissions ORDER BY code`)
	if err != nil {
		return err
	}
	type perm struct {
		Code        string `json:"code"`
		Description string `json:"description"`
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (perm, error) {
		var p perm
		return p, row.Scan(&p.Code, &p.Description)
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}

type roleInput struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	Permissions []string `json:"permissions"`
}

// validate memeriksa bentuk input dan anti-eskalasi: izin harus ada di katalog dan dimiliki pengubah.
func (s *Service) validateRole(p *Principal, in *roleInput) error {
	f := httpx.Fields{}
	in.Code = strings.TrimSpace(in.Code)
	if !roleCodePattern.MatchString(in.Code) || len(in.Code) > 60 {
		f.Add("code", "INVALID")
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(in.Name)); n < 2 || n > 80 {
		f.Add("name", "LENGTH")
	}
	if in.Description != nil {
		d := strings.TrimSpace(*in.Description)
		if utf8.RuneCountInString(d) > 300 {
			f.Add("description", "TOO_LONG")
		}
		if d == "" {
			in.Description = nil
		} else {
			in.Description = &d
		}
	}
	if in.Permissions == nil {
		f.Add("permissions", "REQUIRED")
	}
	seen := map[string]bool{}
	clean := []string{}
	for _, c := range in.Permissions {
		if _, ok := s.cat.Permissions[c]; !ok {
			f.Add("permissions", "UNKNOWN:"+c)
			continue
		}
		if !seen[c] {
			seen[c] = true
			clean = append(clean, c)
		}
	}
	sort.Strings(clean)
	in.Permissions = clean
	if err := f.Err(); err != nil {
		return err
	}
	for _, c := range in.Permissions {
		if !p.Has(c) {
			return httpx.ErrForbidden("tidak bisa memberi izin yang tidak dimiliki: " + c)
		}
	}
	return nil
}

func setRolePermissions(ctx context.Context, tx pgx.Tx, roleID int64, perms []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, roleID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO role_permissions (role_id, permission_code) SELECT $1, unnest($2::text[])`,
		roleID, perms)
	return err
}

func (s *Service) handleCreateRole(w http.ResponseWriter, r *http.Request) error {
	var in roleInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	p := PrincipalFrom(r.Context())
	if err := s.validateRole(p, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var out *role
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		pub := newID()
		var id int64
		err := tx.QueryRow(ctx, `INSERT INTO roles (public_id, code, name, description) VALUES ($1, $2, $3, $4) RETURNING id`,
			pub, in.Code, strings.TrimSpace(in.Name), in.Description).Scan(&id)
		if db.IsUniqueViolation(err, "roles_code_key") {
			return httpx.ErrConflict("kode role sudah dipakai").With("field", "code")
		}
		if err != nil {
			return err
		}
		if err := setRolePermissions(ctx, tx, id, in.Permissions); err != nil {
			return err
		}
		rs, err := loadRoles(ctx, tx, `WHERE r.id = $1`, id)
		if err != nil {
			return err
		}
		out = rs[0]
		t, actor := adminActor(p)
		return Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: actor, Action: "role.create", EntityType: "role",
			EntityID: pub.String(), After: out})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, out, nil)
	return nil
}

func (s *Service) handleUpdateRole(w http.ResponseWriter, r *http.Request) error {
	pub, err := uuid.Parse(chi.URLParam(r, "role_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	var in roleInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	p := PrincipalFrom(r.Context())
	if err := s.validateRole(p, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var out *role
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM roles WHERE public_id = $1 FOR UPDATE`, pub); err != nil {
			return err
		}
		rs, err := loadRoles(ctx, tx, `WHERE r.public_id = $1`, pub)
		if err != nil {
			return err
		}
		if len(rs) == 0 {
			return httpx.ErrNotFound()
		}
		before := rs[0]
		// Mencabut izin dari role juga butuh izin itu: mencegah melemahkan role yang lebih tinggi.
		for _, c := range before.Permissions {
			if !p.Has(c) {
				return httpx.ErrForbidden("role ini punya izin yang tidak Anda miliki: " + c)
			}
		}
		_, err = tx.Exec(ctx, `UPDATE roles SET code = $2, name = $3, description = $4 WHERE id = $1`,
			before.internalID, in.Code, strings.TrimSpace(in.Name), in.Description)
		if db.IsUniqueViolation(err, "roles_code_key") {
			return httpx.ErrConflict("kode role sudah dipakai").With("field", "code")
		}
		if err != nil {
			return err
		}
		if err := setRolePermissions(ctx, tx, before.internalID, in.Permissions); err != nil {
			return err
		}
		if rs, err = loadRoles(ctx, tx, `WHERE r.id = $1`, before.internalID); err != nil {
			return err
		}
		out = rs[0]
		t, actor := adminActor(p)
		return Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: actor, Action: "role.update", EntityType: "role",
			EntityID: pub.String(), Before: before, After: out})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, out, nil)
	return nil
}
