-- 0022: V-4 (dokumen 48 §10). Info & Promosi di Beranda aplikasi member, dikelola admin.
-- BANNER tampil di karusel, INFO di deretan kartu. Item hanya tampil bila ACTIVE dan dalam periode tayang.

-- +goose Up
CREATE TABLE promotions (
  id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id           UUID        NOT NULL UNIQUE,
  kind                TEXT        NOT NULL CHECK (kind IN ('BANNER','INFO')),
  title               TEXT        NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 120),
  body                TEXT        CHECK (body IS NULL OR length(body) <= 2000),
  image_object_key    TEXT        UNIQUE,
  start_at            TIMESTAMPTZ,
  end_at              TIMESTAMPTZ,
  sort_order          INTEGER     NOT NULL DEFAULT 0 CHECK (sort_order BETWEEN 0 AND 10000),
  status              TEXT        NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT','ACTIVE','INACTIVE')),
  created_by_admin_id BIGINT      REFERENCES admin_users(id),
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (end_at IS NULL OR start_at IS NULL OR end_at > start_at),
  -- Banner aktif wajib bergambar (karusel berbasis gambar).
  CHECK (kind <> 'BANNER' OR status <> 'ACTIVE' OR image_object_key IS NOT NULL)
);
CREATE INDEX promotions_active_idx ON promotions (kind, sort_order, id) WHERE status = 'ACTIVE';

GRANT SELECT, INSERT, UPDATE ON promotions TO membership_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO membership_app;

INSERT INTO permissions (code, description) VALUES
  ('promotions:view', 'Lihat Info & Promosi'),
  ('promotions:edit', 'Buat, ubah, aktifkan, dan nonaktifkan Info & Promosi')
ON CONFLICT (code) DO UPDATE SET description = EXCLUDED.description;

INSERT INTO role_permissions (role_id, permission_code)
SELECT r.id, p.code FROM roles r
CROSS JOIN permissions p
WHERE r.code IN ('SUPER_ADMIN', 'MARKETING') AND p.code IN ('promotions:view', 'promotions:edit')
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions WHERE permission_code IN ('promotions:view', 'promotions:edit');
DELETE FROM permissions WHERE code IN ('promotions:view', 'promotions:edit');
DROP TABLE promotions;
