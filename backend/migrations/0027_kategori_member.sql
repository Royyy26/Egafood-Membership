-- 0027: kategori member bisa diatur Super Admin (dokumen 51 KM-3/KM-4, Q-2/Q-3).
-- Daftar kategori pindah dari CHECK tetap ke tabel member_categories. Tiga kategori lama menjadi data awal dengan
-- kode yang sama, sehingga data member, aturan poin, dan reward tidak berubah. Kode tidak bisa diubah sesudah dibuat;
-- kategori yang masih dipakai hanya bisa dinonaktifkan. Kategori tanpa aturan poin khusus memakai aturan umum
-- (baris point_rule_versions dengan membership_category NULL), seperti sebelumnya.

-- +goose Up
CREATE TABLE member_categories (
  code         TEXT        PRIMARY KEY CHECK (code ~ '^[A-Z][A-Z0-9_]{1,29}$'),
  name         TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
  description  TEXT        CHECK (description IS NULL OR char_length(description) <= 200),
  sort_order   INT         NOT NULL DEFAULT 0 CHECK (sort_order BETWEEN 0 AND 999),
  is_active    BOOLEAN     NOT NULL DEFAULT true,
  is_default   BOOLEAN     NOT NULL DEFAULT false,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  -- Kategori bawaan member baru harus aktif.
  CHECK (NOT is_default OR is_active)
);
CREATE UNIQUE INDEX member_categories_name_key ON member_categories (lower(name));
CREATE UNIQUE INDEX member_categories_one_default ON member_categories ((true)) WHERE is_default;

INSERT INTO member_categories (code, name, sort_order, is_default) VALUES
  ('DISTRIBUTOR', 'Distributor', 10, false),
  ('AGENT', 'Agen', 20, false),
  ('CUSTOMER', 'Pelanggan', 30, true);

ALTER TABLE memberships DROP CONSTRAINT memberships_category_check;
ALTER TABLE memberships ADD CONSTRAINT memberships_category_fkey
  FOREIGN KEY (category) REFERENCES member_categories (code);
CREATE INDEX memberships_category_idx ON memberships (category);

ALTER TABLE point_rule_versions DROP CONSTRAINT point_rule_versions_membership_category_check;
ALTER TABLE point_rule_versions ADD CONSTRAINT point_rule_versions_membership_category_fkey
  FOREIGN KEY (membership_category) REFERENCES member_categories (code);

-- Array tidak bisa memakai foreign key: aplikasi memvalidasi kode saat reward disimpan, dan kategori yang masih
-- menjadi target reward tidak bisa dihapus.
ALTER TABLE rewards DROP CONSTRAINT rewards_target_categories_check;

GRANT SELECT, INSERT, UPDATE, DELETE ON member_categories TO membership_app;

INSERT INTO permissions (code, description) VALUES
  ('member_categories:manage', 'Tambah, ubah, nonaktifkan, dan hapus kategori member')
ON CONFLICT (code) DO UPDATE SET description = EXCLUDED.description;

INSERT INTO role_permissions (role_id, permission_code)
SELECT r.id, 'member_categories:manage' FROM roles r WHERE r.code = 'SUPER_ADMIN'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions WHERE permission_code = 'member_categories:manage';
DELETE FROM permissions WHERE code = 'member_categories:manage';
ALTER TABLE rewards ADD CONSTRAINT rewards_target_categories_check
  CHECK (target_categories <@ ARRAY['DISTRIBUTOR','AGENT','CUSTOMER']::TEXT[]);
ALTER TABLE point_rule_versions DROP CONSTRAINT point_rule_versions_membership_category_fkey;
ALTER TABLE point_rule_versions ADD CONSTRAINT point_rule_versions_membership_category_check
  CHECK (membership_category IN ('DISTRIBUTOR','AGENT','CUSTOMER'));
DROP INDEX memberships_category_idx;
ALTER TABLE memberships DROP CONSTRAINT memberships_category_fkey;
ALTER TABLE memberships ADD CONSTRAINT memberships_category_check
  CHECK (category IN ('DISTRIBUTOR','AGENT','CUSTOMER'));
DROP TABLE member_categories;
