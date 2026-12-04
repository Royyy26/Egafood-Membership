-- 0024: V-2 (dokumen 48 §12, V2-4–V2-7).
-- Admin: masuk email + kata sandi tanpa TOTP; Super Admin membuat tautan reset kata sandi (memakai tabel undangan).
-- Member: masuk nomor HP + kata sandi; OTP tetap untuk daftar dan lupa kata sandi; kunci sementara setelah gagal berulang.

-- +goose Up
ALTER TABLE admin_invitations
  ADD COLUMN purpose TEXT NOT NULL DEFAULT 'INVITE' CHECK (purpose IN ('INVITE', 'PASSWORD_RESET'));

ALTER TABLE admin_users DROP COLUMN totp_secret_enc;
ALTER TABLE admin_users DROP COLUMN totp_enabled_at;
ALTER TABLE admin_users DROP COLUMN totp_last_used_step;

-- Member lama belum punya kata sandi: membuatnya lewat "Lupa kata sandi" (OTP).
ALTER TABLE member_users
  ADD COLUMN password_hash      TEXT,
  ADD COLUMN password_set_at    TIMESTAMPTZ,
  ADD COLUMN failed_login_count INT NOT NULL DEFAULT 0 CHECK (failed_login_count >= 0),
  ADD COLUMN locked_until       TIMESTAMPTZ;

-- +goose Down
ALTER TABLE member_users
  DROP COLUMN locked_until,
  DROP COLUMN failed_login_count,
  DROP COLUMN password_set_at,
  DROP COLUMN password_hash;

-- Rahasia TOTP lama tidak bisa dipulihkan; admin perlu menyiapkan ulang 2FA bila migrasi ini dibalik.
ALTER TABLE admin_users ADD COLUMN totp_last_used_step BIGINT;
ALTER TABLE admin_users ADD COLUMN totp_enabled_at TIMESTAMPTZ;
ALTER TABLE admin_users ADD COLUMN totp_secret_enc BYTEA;

DELETE FROM admin_invitations WHERE purpose = 'PASSWORD_RESET';
ALTER TABLE admin_invitations DROP COLUMN purpose;
