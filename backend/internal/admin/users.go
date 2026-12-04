package admin

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/crypto"
	"egafood-membership/backend/internal/platform/db"
	"egafood-membership/backend/internal/platform/httpx"
)

type adminUser struct {
	ID                uuid.UUID  `json:"id"`
	Email             string     `json:"email"`
	Name              string     `json:"name"`
	Status            string     `json:"status"`
	Roles             []AdminRef `json:"roles"`
	DataScope         DataScope  `json:"data_scope"`
	InvitationPending bool       `json:"invitation_pending"`
	LastLoginAt       *time.Time `json:"last_login_at"`

	internalID int64
	scopeIDs   []int64
}

type invitation struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

// loadUsers memuat admin beserta role dan data scope. where/args menyaring admin_users (alias u).
func loadUsers(ctx context.Context, q db.Q, where string, args ...any) ([]*adminUser, error) {
	rows, err := q.Query(ctx, `
		SELECT u.id, u.public_id, u.email, u.name, u.status, u.all_databases,
		       u.password_hash IS NULL, u.last_login_at
		FROM admin_users u `+where, args...)
	if err != nil {
		return nil, err
	}
	var out []*adminUser
	byID := map[int64]*adminUser{}
	for rows.Next() {
		u := &adminUser{Roles: []AdminRef{}}
		if err := rows.Scan(&u.internalID, &u.ID, &u.Email, &u.Name, &u.Status, &u.DataScope.AllDatabases,
			&u.InvitationPending, &u.LastLoginAt); err != nil {
			return nil, err
		}
		u.DataScope.Databases = []CompanyRef{}
		out = append(out, u)
		byID[u.internalID] = u
	}
	if err := rows.Err(); err != nil || len(out) == 0 {
		return out, err
	}
	ids := make([]int64, 0, len(out))
	for _, u := range out {
		ids = append(ids, u.internalID)
	}
	rows, err = q.Query(ctx, `SELECT ur.admin_user_id, r.public_id, r.name FROM admin_user_roles ur
		JOIN roles r ON r.id = ur.role_id WHERE ur.admin_user_id = ANY($1) ORDER BY r.name`, ids)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var uid int64
		var ref AdminRef
		if err := rows.Scan(&uid, &ref.ID, &ref.Name); err != nil {
			return nil, err
		}
		byID[uid].Roles = append(byID[uid].Roles, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = q.Query(ctx, `SELECT s.admin_user_id, s.accurate_database_id, d.public_id, d.alias
		FROM admin_data_scopes s JOIN accurate_databases d ON d.id = s.accurate_database_id
		WHERE s.admin_user_id = ANY($1) ORDER BY d.alias, d.id`, ids)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var uid, dbID int64
		var c CompanyRef
		if err := rows.Scan(&uid, &dbID, &c.DatabaseID, &c.Name); err != nil {
			return nil, err
		}
		u := byID[uid]
		u.scopeIDs = append(u.scopeIDs, dbID)
		if !u.DataScope.AllDatabases {
			u.DataScope.Databases = append(u.DataScope.Databases, c)
		}
	}
	return out, rows.Err()
}

func loadUser(ctx context.Context, q db.Q, pub uuid.UUID) (*adminUser, error) {
	us, err := loadUsers(ctx, q, `WHERE u.public_id = $1`, pub)
	if err != nil {
		return nil, err
	}
	if len(us) == 0 {
		return nil, httpx.ErrNotFound()
	}
	return us[0], nil
}

func (s *Service) handleListUsers(w http.ResponseWriter, r *http.Request) error {
	page, size, err := httpx.Page(r)
	if err != nil {
		return err
	}
	var total int
	if err := s.pool.QueryRow(r.Context(), `SELECT count(*) FROM admin_users`).Scan(&total); err != nil {
		return err
	}
	us, err := loadUsers(r.Context(), s.pool, `ORDER BY lower(u.name), u.id LIMIT $1 OFFSET $2`, size, (page-1)*size)
	if err != nil {
		return err
	}
	if us == nil {
		us = []*adminUser{}
	}
	httpx.Data(w, 200, us, httpx.PageMeta{Page: page, PageSize: size, Total: total})
	return nil
}

type scopeInput struct {
	AllDatabases *bool       `json:"all_databases"`
	DatabaseIDs  []uuid.UUID `json:"database_ids"`
}

// resolvedGrant adalah role dan data scope yang sudah diperiksa terhadap pengubah (anti-eskalasi).
type resolvedGrant struct {
	roleIDs []int64
	all     bool
	dbIDs   []int64
}

// resolveRoles mengubah UUID role menjadi ID internal dan memastikan pengubah memegang semua izin role itu:
// admin tidak bisa memberi orang lain (atau dirinya) izin yang tidak ia punya.
func resolveRoles(ctx context.Context, q db.Q, p *Principal, ids []uuid.UUID, f httpx.Fields) ([]int64, error) {
	if len(ids) == 0 {
		f.Add("role_ids", "REQUIRED")
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT r.id, COALESCE(array_agg(rp.permission_code) FILTER (WHERE rp.permission_code IS NOT NULL), '{}')
		FROM roles r LEFT JOIN role_permissions rp ON rp.role_id = r.id
		WHERE r.public_id = ANY($1) GROUP BY r.id`, uniqueUUIDs(ids))
	if err != nil {
		return nil, err
	}
	var out []int64
	for rows.Next() {
		var id int64
		var perms []string
		if err := rows.Scan(&id, &perms); err != nil {
			return nil, err
		}
		for _, perm := range perms {
			if !p.Has(perm) {
				return nil, httpx.ErrForbidden("tidak bisa memberi izin yang tidak dimiliki: " + perm)
			}
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) != len(uniqueUUIDs(ids)) {
		f.Add("role_ids", "NOT_FOUND")
	}
	return out, nil
}

// resolveScope memastikan data scope yang diberikan berada di dalam data scope pengubah.
func resolveScope(ctx context.Context, q db.Q, p *Principal, in *scopeInput, f httpx.Fields) (bool, []int64, error) {
	if in == nil || in.AllDatabases == nil {
		f.Add("data_scope", "REQUIRED")
		return false, nil, nil
	}
	if *in.AllDatabases {
		if !p.AllDatabases {
			return false, nil, httpx.ErrForbidden("tidak bisa memberi data scope semua database")
		}
		if len(in.DatabaseIDs) > 0 {
			f.Add("data_scope.database_ids", "MUST_BE_EMPTY")
		}
		return true, nil, nil
	}
	want := uniqueUUIDs(in.DatabaseIDs)
	if len(want) == 0 {
		return false, nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id FROM accurate_databases WHERE public_id = ANY($1)`, want)
	if err != nil {
		return false, nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return false, nil, err
	}
	if len(ids) != len(want) {
		f.Add("data_scope.database_ids", "NOT_FOUND")
		return false, nil, nil
	}
	for _, id := range ids {
		if !p.InScope(id) {
			// Sama seperti database yang tidak ada, agar keberadaannya tidak terungkap (RD-5).
			f.Add("data_scope.database_ids", "NOT_FOUND")
			return false, nil, nil
		}
	}
	return false, ids, nil
}

// canManage: pengubah hanya boleh mengelola admin yang izin dan data scope-nya tidak melebihi miliknya.
// Tanpa aturan ini, pemegang admin_users:edit bisa mengambil alih akun yang lebih tinggi (mis. lewat undangan ulang).
func canManage(ctx context.Context, q db.Q, p *Principal, target *adminUser) error {
	perms, err := permissionsOf(ctx, q, target.internalID)
	if err != nil {
		return err
	}
	for _, perm := range perms {
		if !p.Has(perm) {
			return httpx.ErrForbidden("admin ini punya izin yang tidak Anda miliki")
		}
	}
	if target.DataScope.AllDatabases && !p.AllDatabases {
		return httpx.ErrForbidden("admin ini punya data scope lebih luas")
	}
	for _, id := range target.scopeIDs {
		if !p.InScope(id) {
			return httpx.ErrForbidden("admin ini punya data scope lebih luas")
		}
	}
	return nil
}

func uniqueUUIDs(in []uuid.UUID) []uuid.UUID {
	seen := map[uuid.UUID]bool{}
	var out []uuid.UUID
	for _, id := range in {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func validName(name string) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(name))
	return n >= 2 && n <= 120
}

func (s *Service) handleCreateUser(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email     string      `json:"email"`
		Name      string      `json:"name"`
		RoleIDs   []uuid.UUID `json:"role_ids"`
		DataScope *scopeInput `json:"data_scope"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	p := PrincipalFrom(r.Context())
	ctx := r.Context()
	f := httpx.Fields{}
	in.Email = strings.TrimSpace(in.Email)
	if len(in.Email) > 254 || !emailPattern.MatchString(in.Email) {
		f.Add("email", "INVALID")
	}
	if !validName(in.Name) {
		f.Add("name", "LENGTH")
	}
	var (
		created *adminUser
		inv     invitation
	)
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		roleIDs, err := resolveRoles(ctx, tx, p, in.RoleIDs, f)
		if err != nil {
			return err
		}
		all, dbIDs, err := resolveScope(ctx, tx, p, in.DataScope, f)
		if err != nil {
			return err
		}
		if err := f.Err(); err != nil {
			return err
		}
		pub := newID()
		var id int64
		err = tx.QueryRow(ctx, `INSERT INTO admin_users (public_id, email, name, password_hash, all_databases)
			VALUES ($1, $2, $3, NULL, $4) RETURNING id`, pub, in.Email, strings.TrimSpace(in.Name), all).Scan(&id)
		if db.IsUniqueViolation(err, "admin_users_email_uq") {
			return httpx.Fields{"email": "TAKEN"}.Err()
		}
		if err != nil {
			return err
		}
		if err := setGrant(ctx, tx, id, resolvedGrant{roleIDs, all, dbIDs}); err != nil {
			return err
		}
		if inv, err = s.issueInvitation(ctx, tx, id, &p.AdminID, purposeInvite); err != nil {
			return err
		}
		if created, err = loadUser(ctx, tx, pub); err != nil {
			return err
		}
		t, actor := adminActor(p)
		return Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: actor, Action: "admin_user.create",
			EntityType: "admin_user", EntityID: pub.String(), After: auditView(created)})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, struct {
		*adminUser
		Invitation invitation `json:"invitation"`
	}{created, inv}, nil)
	return nil
}

func setGrant(ctx context.Context, tx pgx.Tx, adminID int64, g resolvedGrant) error {
	if g.roleIDs != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM admin_user_roles WHERE admin_user_id = $1`, adminID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO admin_user_roles (admin_user_id, role_id) SELECT $1, unnest($2::bigint[])`,
			adminID, g.roleIDs); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE admin_users SET all_databases = $2 WHERE id = $1`, adminID, g.all); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM admin_data_scopes WHERE admin_user_id = $1`, adminID); err != nil {
		return err
	}
	if len(g.dbIDs) > 0 {
		_, err := tx.Exec(ctx, `INSERT INTO admin_data_scopes (admin_user_id, accurate_database_id)
			SELECT $1, unnest($2::bigint[])`, adminID, g.dbIDs)
		return err
	}
	return nil
}

const (
	purposeInvite = "INVITE"
	purposeReset  = "PASSWORD_RESET" // V2-9: tautan reset kata sandi dibuat Super Admin (belum ada layanan email)
)

// issueInvitation mencabut tautan terbuka (undangan atau reset) dan membuat yang baru. Token hanya dikembalikan sekali.
func (s *Service) issueInvitation(ctx context.Context, tx pgx.Tx, adminID int64, by *int64, purpose string) (invitation, error) {
	now := s.now()
	if _, err := tx.Exec(ctx, `UPDATE admin_invitations SET revoked_at = $2
		WHERE admin_user_id = $1 AND accepted_at IS NULL AND revoked_at IS NULL`, adminID, now); err != nil {
		return invitation{}, err
	}
	token, err := crypto.RandomToken(32)
	if err != nil {
		return invitation{}, err
	}
	ttl, page := s.cfg.AdminInvitationTTL, "/undangan"
	if purpose == purposeReset {
		ttl, page = s.cfg.AdminPasswordResetTTL, "/reset-kata-sandi"
	}
	exp := now.Add(ttl)
	if _, err := tx.Exec(ctx, `INSERT INTO admin_invitations (admin_user_id, token_hash, created_by_admin_id, created_at, expires_at, purpose)
		VALUES ($1, $2, $3, $4, $5, $6)`, adminID, crypto.TokenHash(token), by, now, exp, purpose); err != nil {
		return invitation{}, err
	}
	// Token di fragmen (#), sehingga tidak terkirim ke server web maupun tercatat di log akses.
	return invitation{URL: s.cfg.AdminWebBaseURL + page + "#token=" + token, ExpiresAt: exp.UTC()}, nil
}

// handleIssuePasswordReset: Super Admin membuat tautan reset kata sandi untuk admin lain yang sudah aktif (V2-9).
func (s *Service) handleIssuePasswordReset(w http.ResponseWriter, r *http.Request) error {
	pub, err := uuid.Parse(chi.URLParam(r, "admin_user_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	p := PrincipalFrom(r.Context())
	ctx := r.Context()
	var inv invitation
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		target, err := loadUser(ctx, tx, pub)
		if err != nil {
			return err
		}
		if err := canManage(ctx, tx, p, target); err != nil {
			return err
		}
		if target.InvitationPending || target.Status != "ACTIVE" {
			return httpx.ErrConflict("admin belum menerima undangan atau tidak aktif")
		}
		if inv, err = s.issueInvitation(ctx, tx, target.internalID, &p.AdminID, purposeReset); err != nil {
			return err
		}
		t, actor := adminActor(p)
		return Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: actor, Action: "admin_user.password_reset_issue",
			EntityType: "admin_user", EntityID: pub.String(), After: map[string]any{"expires_at": inv.ExpiresAt}})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, inv, nil)
	return nil
}

func (s *Service) handleReissueInvitation(w http.ResponseWriter, r *http.Request) error {
	pub, err := uuid.Parse(chi.URLParam(r, "admin_user_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	p := PrincipalFrom(r.Context())
	ctx := r.Context()
	var inv invitation
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		target, err := loadUser(ctx, tx, pub)
		if err != nil {
			return err
		}
		if err := canManage(ctx, tx, p, target); err != nil {
			return err
		}
		if !target.InvitationPending || target.Status != "ACTIVE" {
			return httpx.ErrConflict("admin sudah menerima undangan atau tidak aktif")
		}
		if inv, err = s.issueInvitation(ctx, tx, target.internalID, &p.AdminID, purposeInvite); err != nil {
			return err
		}
		t, actor := adminActor(p)
		return Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: actor, Action: "admin_user.invitation_reissue",
			EntityType: "admin_user", EntityID: pub.String(), After: map[string]any{"expires_at": inv.ExpiresAt}})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 201, inv, nil)
	return nil
}

func (s *Service) handleUpdateUser(w http.ResponseWriter, r *http.Request) error {
	pub, err := uuid.Parse(chi.URLParam(r, "admin_user_id"))
	if err != nil {
		return httpx.ErrNotFound()
	}
	var in struct {
		Name      *string     `json:"name"`
		Status    *string     `json:"status"`
		RoleIDs   []uuid.UUID `json:"role_ids"`
		DataScope *scopeInput `json:"data_scope"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Name == nil && in.Status == nil && in.RoleIDs == nil && in.DataScope == nil {
		return httpx.Fields{"body": "EMPTY"}.Err()
	}
	p := PrincipalFrom(r.Context())
	ctx := r.Context()
	var updated *adminUser
	err = db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM admin_users WHERE public_id = $1 FOR UPDATE`, pub); err != nil {
			return err
		}
		before, err := loadUser(ctx, tx, pub)
		if err != nil {
			return err
		}
		self := before.internalID == p.AdminID
		if self && (in.Status != nil || in.RoleIDs != nil || in.DataScope != nil) {
			return httpx.ErrForbidden("tidak bisa mengubah status, role, atau data scope sendiri")
		}
		if !self {
			if err := canManage(ctx, tx, p, before); err != nil {
				return err
			}
		}
		f := httpx.Fields{}
		if in.Name != nil && !validName(*in.Name) {
			f.Add("name", "LENGTH")
		}
		if in.Status != nil {
			switch *in.Status {
			case "ACTIVE", "SUSPENDED", "DEACTIVATED":
			default:
				f.Add("status", "INVALID")
			}
		}
		g := resolvedGrant{all: before.DataScope.AllDatabases, dbIDs: before.scopeIDs}
		if in.RoleIDs != nil {
			if g.roleIDs, err = resolveRoles(ctx, tx, p, in.RoleIDs, f); err != nil {
				return err
			}
		}
		if in.DataScope != nil {
			if g.all, g.dbIDs, err = resolveScope(ctx, tx, p, in.DataScope, f); err != nil {
				return err
			}
		}
		if err := f.Err(); err != nil {
			return err
		}
		if in.Name != nil {
			if _, err := tx.Exec(ctx, `UPDATE admin_users SET name = $2 WHERE id = $1`, before.internalID,
				strings.TrimSpace(*in.Name)); err != nil {
				return err
			}
		}
		if in.RoleIDs != nil || in.DataScope != nil {
			if err := setGrant(ctx, tx, before.internalID, g); err != nil {
				return err
			}
		}
		if in.Status != nil && *in.Status != before.Status {
			if _, err := tx.Exec(ctx, `UPDATE admin_users SET status = $2 WHERE id = $1`, before.internalID, *in.Status); err != nil {
				return err
			}
			if *in.Status != "ACTIVE" {
				// Penangguhan berlaku seketika: sesi dan undangan terbuka dicabut.
				if err := revokeAllSessions(ctx, tx, before.internalID, "ADMIN_"+*in.Status, s.now()); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `UPDATE admin_invitations SET revoked_at = $2
					WHERE admin_user_id = $1 AND accepted_at IS NULL AND revoked_at IS NULL`, before.internalID, s.now()); err != nil {
					return err
				}
			}
		}
		if updated, err = loadUser(ctx, tx, pub); err != nil {
			return err
		}
		t, actor := adminActor(p)
		return Audit(ctx, tx, AuditEntry{ActorType: t, ActorID: actor, Action: "admin_user.update",
			EntityType: "admin_user", EntityID: pub.String(), Before: auditView(before), After: auditView(updated)})
	})
	if err != nil {
		return err
	}
	httpx.Data(w, 200, updated, nil)
	return nil
}

// auditView: data admin yang dicatat di audit (tanpa rahasia).
func auditView(u *adminUser) map[string]any {
	roles := make([]string, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, r.ID.String())
	}
	dbs := make([]string, 0, len(u.DataScope.Databases))
	for _, d := range u.DataScope.Databases {
		dbs = append(dbs, d.DatabaseID.String())
	}
	return map[string]any{"email": u.Email, "name": u.Name, "status": u.Status, "role_ids": roles,
		"all_databases": u.DataScope.AllDatabases, "database_ids": dbs}
}
