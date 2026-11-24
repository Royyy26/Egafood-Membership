package admin

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

// Principal adalah admin yang sedang masuk, dimuat ulang dari database di setiap permintaan sehingga perubahan
// role, izin, data scope, status, atau pencabutan sesi berlaku seketika.
type Principal struct {
	AdminID      int64
	PublicID     uuid.UUID
	Name         string
	Email        string
	SessionID    int64
	Perms        map[string]bool
	AllDatabases bool
	DBIDs        []int64 // data scope (ID internal accurate_databases) bila AllDatabases = false
}

func (p *Principal) Has(perm string) bool { return p.Perms[perm] }

// InScope: apakah database termasuk data scope admin (G-28).
func (p *Principal) InScope(dbID int64) bool {
	if p.AllDatabases {
		return true
	}
	for _, id := range p.DBIDs {
		if id == dbID {
			return true
		}
	}
	return false
}

// scopeFilter mengembalikan nil bila semua database, atau daftar ID (bisa kosong) untuk `= ANY($n)`.
func (p *Principal) scopeFilter() []int64 {
	if p.AllDatabases {
		return nil
	}
	if p.DBIDs == nil {
		return []int64{}
	}
	return p.DBIDs
}

func (p *Principal) permList() []string {
	out := make([]string, 0, len(p.Perms))
	for k := range p.Perms {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

type principalKey struct{}

func PrincipalFrom(ctx context.Context) *Principal {
	p, _ := ctx.Value(principalKey{}).(*Principal)
	return p
}

// WithPrincipal dipakai uji untuk menyuntikkan admin.
func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// Authenticate memeriksa token akses admin dan memuat Principal.
func (s *Service) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		tok, ok := strings.CutPrefix(h, "Bearer ")
		if !ok || tok == "" {
			httpx.Fail(w, r, httpx.ErrAuthRequired())
			return
		}
		adminID, sessionID, err := s.parseAccess(tok)
		if err != nil {
			httpx.Fail(w, r, httpx.ErrAuthInvalid("token akses tidak sah"))
			return
		}
		p, err := s.loadPrincipal(r.Context(), adminID, sessionID)
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
	})
}

func (s *Service) loadPrincipal(ctx context.Context, adminID, sessionID uuid.UUID) (*Principal, error) {
	p := &Principal{PublicID: adminID, Perms: map[string]bool{}}
	var status string
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.name, u.email, u.status, u.all_databases, s.id
		FROM admin_users u JOIN admin_sessions s ON s.admin_user_id = u.id
		WHERE u.public_id = $1 AND s.public_id = $2 AND s.revoked_at IS NULL AND s.expires_at > $3`,
		adminID, sessionID, s.now()).Scan(&p.AdminID, &p.Name, &p.Email, &status, &p.AllDatabases, &p.SessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, httpx.ErrAuthInvalid("sesi tidak aktif")
	}
	if err != nil {
		return nil, err
	}
	if status != "ACTIVE" {
		return nil, httpx.E(403, "ACCOUNT_BLOCKED", "akun admin tidak aktif")
	}
	perms, err := permissionsOf(ctx, s.pool, p.AdminID)
	if err != nil {
		return nil, err
	}
	for _, c := range perms {
		p.Perms[c] = true
	}
	if !p.AllDatabases {
		if p.DBIDs, err = scopeIDsOf(ctx, s.pool, p.AdminID); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func permissionsOf(ctx context.Context, q db.Q, adminID int64) ([]string, error) {
	rows, err := q.Query(ctx, `
		SELECT DISTINCT rp.permission_code FROM admin_user_roles ur
		JOIN role_permissions rp ON rp.role_id = ur.role_id
		WHERE ur.admin_user_id = $1 ORDER BY 1`, adminID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func scopeIDsOf(ctx context.Context, q db.Q, adminID int64) ([]int64, error) {
	rows, err := q.Query(ctx, `SELECT accurate_database_id FROM admin_data_scopes WHERE admin_user_id = $1 ORDER BY 1`, adminID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

// Require menolak permintaan tanpa izin (FORBIDDEN). Menu yang disembunyikan di UI tidak cukup (dokumen 17 §6.1).
func Require(perm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFrom(r.Context())
			if p == nil {
				httpx.Fail(w, r, httpx.ErrAuthRequired())
				return
			}
			if !p.Has(perm) {
				httpx.Fail(w, r, httpx.ErrForbidden("butuh izin "+perm))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAny: cukup salah satu izin. Dipakai bila satu data dibaca dua layar dengan izin berbeda.
func RequireAny(perms ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFrom(r.Context())
			if p == nil {
				httpx.Fail(w, r, httpx.ErrAuthRequired())
				return
			}
			for _, perm := range perms {
				if p.Has(perm) {
					next.ServeHTTP(w, r)
					return
				}
			}
			httpx.Fail(w, r, httpx.ErrForbidden("butuh salah satu izin "+strings.Join(perms, ", ")))
		})
	}
}

// ---------- bentuk JSON bersama ----------

type AdminRef struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type CompanyRef struct {
	DatabaseID uuid.UUID `json:"database_id"`
	Name       string    `json:"name"`
}

type DataScope struct {
	AllDatabases bool         `json:"all_databases"`
	Databases    []CompanyRef `json:"databases"`
}

// companiesOf mengubah ID internal database menjadi CompanyRef (nama = alias Accurate, tidak hardcode).
func companiesOf(ctx context.Context, q db.Q, ids []int64) ([]CompanyRef, error) {
	out := []CompanyRef{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := q.Query(ctx, `SELECT public_id, alias FROM accurate_databases WHERE id = ANY($1) ORDER BY alias, id`, ids)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var c CompanyRef
		if err := rows.Scan(&c.DatabaseID, &c.Name); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Service) handleMe(w http.ResponseWriter, r *http.Request) error {
	p := PrincipalFrom(r.Context())
	rows, err := s.pool.Query(r.Context(), `
		SELECT r.name FROM admin_user_roles ur JOIN roles r ON r.id = ur.role_id
		WHERE ur.admin_user_id = $1 ORDER BY r.name`, p.AdminID)
	if err != nil {
		return err
	}
	roles, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	scope := DataScope{AllDatabases: p.AllDatabases, Databases: []CompanyRef{}}
	ids := p.DBIDs
	if p.AllDatabases {
		// Pemilih cakupan di top bar (A-01): admin "semua perusahaan" bisa memilih database yang pernah
		// disinkronkan. Database yang baru ditemukan dan belum diaktifkan belum punya data (I2-5).
		if err := s.pool.QueryRow(r.Context(), `SELECT COALESCE(array_agg(id), '{}') FROM accurate_databases
			WHERE integration_status <> 'INACTIVE'`).Scan(&ids); err != nil {
			return err
		}
	}
	if scope.Databases, err = companiesOf(r.Context(), s.pool, ids); err != nil {
		return err
	}
	httpx.Data(w, 200, map[string]any{
		"id": p.PublicID, "name": p.Name, "email": p.Email,
		"roles": roles, "permissions": p.permList(), "data_scope": scope,
	}, nil)
	return nil
}
