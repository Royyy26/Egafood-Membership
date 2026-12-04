package admin

import (
	"context"
	"net/http"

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

func setRolePermissions(ctx context.Context, tx pgx.Tx, roleID int64, perms []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, roleID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO role_permissions (role_id, permission_code) SELECT $1, unnest($2::text[])`,
		roleID, perms)
	return err
}
