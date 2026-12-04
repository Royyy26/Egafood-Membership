-- 0023: V-2 (dokumen 48 §12, V2-1–V2-3). Role dipangkas menjadi dua: SUPER_ADMIN (semua izin) dan ADMIN (operasional).
-- ADMIN tidak memegang ubah aturan poin/program/produk program/customer dikecualikan, pengguna, ubah konfigurasi,
-- koneksi dan aktivasi Accurate, izin checker maker-checker, dan konfirmasi pemenang peringkat. Admin yang memegang
-- role lain (template lama atau role kustom) dipindah ke ADMIN, kecuali yang sudah Super Admin; role lain dihapus.

-- +goose Up
INSERT INTO roles (public_id, code, name, description)
VALUES (gen_random_uuid(), 'ADMIN', 'Admin', 'Operasional harian: member, transaksi, reward, laporan')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_code)
SELECT r.id, p.code FROM roles r CROSS JOIN permissions p
WHERE r.code = 'ADMIN' AND p.code NOT IN (
  'point_rules:edit', 'point_rules:approve', 'eligible_products:edit', 'eligible_products:approve',
  'excluded_customers:edit', 'admin_users:view', 'admin_users:edit', 'settings:edit',
  'accurate.account:configure', 'accurate.databases:configure', 'accurate.databases:approve',
  'points.adjustment:approve', 'points.bonus:approve', 'mappings.unlink:approve', 'mappings.claim:approve',
  'leaderboard:review')
ON CONFLICT DO NOTHING;

INSERT INTO admin_user_roles (admin_user_id, role_id)
SELECT DISTINCT ur.admin_user_id, (SELECT id FROM roles WHERE code = 'ADMIN')
FROM admin_user_roles ur JOIN roles r ON r.id = ur.role_id
WHERE r.code NOT IN ('SUPER_ADMIN', 'ADMIN')
  AND NOT EXISTS (SELECT 1 FROM admin_user_roles x JOIN roles y ON y.id = x.role_id
                  WHERE x.admin_user_id = ur.admin_user_id AND y.code = 'SUPER_ADMIN')
ON CONFLICT DO NOTHING;

DELETE FROM admin_user_roles WHERE role_id IN (SELECT id FROM roles WHERE code NOT IN ('SUPER_ADMIN', 'ADMIN'));
DELETE FROM roles WHERE code NOT IN ('SUPER_ADMIN', 'ADMIN');

-- +goose Down
-- Penggabungan role tidak bisa dikembalikan apa adanya (role lama dan penugasannya sudah dihapus).
DO $$ BEGIN RAISE EXCEPTION '0023_dua_role tidak bisa dibalik; pulihkan dari cadangan bila perlu'; END $$;
