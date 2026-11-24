-- 0012: undangan admin dan kolom pendukung auth (tahap I-1, dokumen 21 I1-1 dan I1-2). USULAN, menunggu persetujuan.
-- Dasar: kontrak API (dokumen 19) memakai UUID untuk role_ids, dan POST /admin/users menyebut "kata sandi dan 2FA
-- diatur sendiri lewat tautan undangan", tetapi skema 0002 tidak punya roles.public_id maupun tempat token undangan.

-- +goose Up

-- I1-2: role keluar lewat API dengan UUID (TD-22), seperti entitas lain.
ALTER TABLE roles ADD COLUMN public_id UUID;
UPDATE roles SET public_id = gen_random_uuid() WHERE public_id IS NULL;
ALTER TABLE roles
  ALTER COLUMN public_id SET NOT NULL,
  ADD CONSTRAINT roles_public_id_key UNIQUE (public_id);

-- I1-2: token akses admin membawa ID sesi agar keluar/penangguhan berlaku seketika; ID internal tidak keluar.
ALTER TABLE admin_sessions ADD COLUMN public_id UUID;
UPDATE admin_sessions SET public_id = gen_random_uuid() WHERE public_id IS NULL;
ALTER TABLE admin_sessions
  ALTER COLUMN public_id SET NOT NULL,
  ADD CONSTRAINT admin_sessions_public_id_key UNIQUE (public_id);

-- I1-2: langkah waktu TOTP terakhir yang dipakai, agar satu kode tidak bisa dipakai dua kali (RFC 6238 §5.2),
-- juga bila API berjalan lebih dari satu instans.
ALTER TABLE admin_users ADD COLUMN totp_last_used_step BIGINT;

-- I1-1: admin yang diundang belum punya kata sandi sampai undangan diterima.
ALTER TABLE admin_users ALTER COLUMN password_hash DROP NOT NULL;

-- Hanya hash token yang disimpan. Satu undangan terbuka per admin; membuat ulang mencabut yang lama.
CREATE TABLE admin_invitations (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  admin_user_id         BIGINT      NOT NULL REFERENCES admin_users(id),
  token_hash            BYTEA       NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),   -- SHA-256
  created_by_admin_id   BIGINT      REFERENCES admin_users(id),   -- NULL = provisioning
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at            TIMESTAMPTZ NOT NULL,
  accepted_at           TIMESTAMPTZ,
  revoked_at            TIMESTAMPTZ,
  CHECK (expires_at > created_at),
  CHECK (accepted_at IS NULL OR revoked_at IS NULL)
);
CREATE UNIQUE INDEX admin_invitations_open_uq ON admin_invitations (admin_user_id)
  WHERE accepted_at IS NULL AND revoked_at IS NULL;

-- Undangan tidak dihapus (jejak siapa mengundang siapa).
GRANT SELECT, INSERT, UPDATE ON admin_invitations TO membership_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO membership_app;

-- +goose Down
DROP TABLE admin_invitations;
ALTER TABLE admin_users ALTER COLUMN password_hash SET NOT NULL;   -- gagal jika masih ada undangan belum diterima
ALTER TABLE admin_users DROP COLUMN totp_last_used_step;
ALTER TABLE admin_sessions DROP CONSTRAINT admin_sessions_public_id_key;
ALTER TABLE admin_sessions DROP COLUMN public_id;
ALTER TABLE roles DROP CONSTRAINT roles_public_id_key;
ALTER TABLE roles DROP COLUMN public_id;
