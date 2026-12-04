package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"egafood-membership/backend/internal/platform/db"
)

// SyncPermissions menyamakan tabel permissions dengan katalog di kode. Dijalankan saat API mulai dan saat
// provisioning. Izin yang dihapus dari katalog tidak dihapus dari tabel (bisa masih dirujuk role).
func (s *Service) SyncPermissions(ctx context.Context) error {
	codes := s.cat.Codes()
	descs := make([]string, len(codes))
	for i, c := range codes {
		descs[i] = s.cat.Permissions[c]
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO permissions (code, description) SELECT * FROM unnest($1::text[], $2::text[])
		ON CONFLICT (code) DO UPDATE SET description = EXCLUDED.description
		WHERE permissions.description IS DISTINCT FROM EXCLUDED.description`, codes, descs)
	return err
}

// ProvisionResult dicetak perintah `membership provision`.
type ProvisionResult struct {
	RolesCreated   []string
	AdminCreated   bool
	InvitationURL  string
	InvitationNote string
}

// Provision menyiapkan lingkungan baru (SK-11): sinkron izin, membuat template role SEKALI bila tabel role masih
// kosong, dan membuat Super Admin pertama bila belum ada admin. Aman dijalankan berulang (idempoten).
func (s *Service) Provision(ctx context.Context, email, name string) (*ProvisionResult, error) {
	if err := s.SyncPermissions(ctx); err != nil {
		return nil, err
	}
	res := &ProvisionResult{}
	err := db.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		// Kunci agar dua provisioning bersamaan tidak membuat ganda.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('membership.provision'))`); err != nil {
			return err
		}
		// Template role dibuat per kode yang belum ada. Di database baru migrasi 0023 sudah membuat role ADMIN sebelum
		// katalog izin tersinkron, sehingga role itu belum punya izin: izin template diisi bila masih kosong. Role yang
		// sudah punya izin tidak diubah (bisa sudah diatur Super Admin).
		for _, code := range s.cat.TemplateCodes() {
			var id int64
			var perms int
			err := tx.QueryRow(ctx, `SELECT r.id, (SELECT count(*) FROM role_permissions p WHERE p.role_id = r.id)
				FROM roles r WHERE r.code = $1`, code).Scan(&id, &perms)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				if err := tx.QueryRow(ctx, `INSERT INTO roles (public_id, code, name) VALUES ($1, $2, $3) RETURNING id`,
					newID(), code, s.cat.RoleTemplateNames[code]).Scan(&id); err != nil {
					return err
				}
			case err != nil:
				return err
			case perms > 0:
				continue
			}
			if err := setRolePermissions(ctx, tx, id, s.cat.RoleTemplates[code]); err != nil {
				return err
			}
			res.RolesCreated = append(res.RolesCreated, code)
		}
		if len(res.RolesCreated) > 0 {
			if err := Audit(ctx, tx, AuditEntry{ActorType: "SYSTEM", Action: "provision.roles", EntityType: "role",
				After: map[string]any{"roles": res.RolesCreated}}); err != nil {
				return err
			}
		}
		var admins int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM admin_users`).Scan(&admins); err != nil {
			return err
		}
		if admins > 0 {
			res.InvitationNote = "admin sudah ada; tidak ada admin yang dibuat"
			return nil
		}
		email, name = strings.TrimSpace(email), strings.TrimSpace(name)
		if !emailPattern.MatchString(email) || !validName(name) {
			return fmt.Errorf("belum ada admin: isi --email dan --name (2–120 karakter) untuk Super Admin pertama")
		}
		var superRole int64
		if err := tx.QueryRow(ctx, `SELECT id FROM roles WHERE code = 'SUPER_ADMIN'`).Scan(&superRole); err != nil {
			return fmt.Errorf("role SUPER_ADMIN tidak ditemukan: %w", err)
		}
		pub := newID()
		var id int64
		if err := tx.QueryRow(ctx, `INSERT INTO admin_users (public_id, email, name, password_hash, all_databases)
			VALUES ($1, $2, $3, NULL, true) RETURNING id`, pub, email, name).Scan(&id); err != nil {
			return err
		}
		if err := setGrant(ctx, tx, id, resolvedGrant{roleIDs: []int64{superRole}, all: true}); err != nil {
			return err
		}
		inv, err := s.issueInvitation(ctx, tx, id, nil, purposeInvite)
		if err != nil {
			return err
		}
		res.AdminCreated, res.InvitationURL = true, inv.URL
		res.InvitationNote = "berlaku sampai " + inv.ExpiresAt.Format("2006-01-02 15:04 MST") + "; hanya ditampilkan sekali"
		return Audit(ctx, tx, AuditEntry{ActorType: "SYSTEM", Action: "provision.first_admin", EntityType: "admin_user",
			EntityID: pub.String(), After: map[string]any{"email": email, "name": name, "role": "SUPER_ADMIN"}})
	})
	return res, err
}
