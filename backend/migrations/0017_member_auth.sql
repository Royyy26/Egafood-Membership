-- 0017: kolom OTP untuk I-4a (dokumen 34).
-- token_used_at: otp_token sekali pakai (daftar/masuk); consumed_at tetap menandai kode yang sudah benar.
-- locked_until: kunci sementara setelah salah kode melewati batas (RG-8, lama kunci dari konfigurasi otp.lock_seconds).
-- channel: saluran yang diminta (RG-3/I4-3: SMS dihitung sebagai kirim ulang).

-- +goose Up
ALTER TABLE otp_requests
  ADD COLUMN channel       TEXT        NOT NULL DEFAULT 'PRIMARY' CHECK (channel IN ('PRIMARY','SMS')),
  ADD COLUMN locked_until  TIMESTAMPTZ,
  ADD COLUMN token_used_at TIMESTAMPTZ,
  ADD CONSTRAINT otp_requests_token_after_code CHECK (token_used_at IS NULL OR consumed_at IS NOT NULL);
ALTER TABLE otp_requests ALTER COLUMN channel DROP DEFAULT;
CREATE INDEX otp_requests_locked_idx ON otp_requests (phone_e164, locked_until) WHERE locked_until IS NOT NULL;

-- +goose Down
DROP INDEX otp_requests_locked_idx;
ALTER TABLE otp_requests
  DROP CONSTRAINT otp_requests_token_after_code,
  DROP COLUMN token_used_at,
  DROP COLUMN locked_until,
  DROP COLUMN channel;
