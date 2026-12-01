-- 0018: daftar ekspor laporan A-25 "Ekspor saya" (I-7, dokumen 44 §3, I7-4).
-- File dibuat job worker reports.export ke penyimpanan blob; baris ini menyimpan pemilik, filter, status, dan kunci file.
-- Filter disimpan apa adanya agar file bisa dijelaskan di audit log dan daftar ekspor.

-- +goose Up
CREATE TABLE report_exports (
  id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id       UUID        NOT NULL UNIQUE,
  admin_user_id   BIGINT      NOT NULL REFERENCES admin_users(id),
  report_type     TEXT        NOT NULL,
  format          TEXT        NOT NULL CHECK (format IN ('XLSX','PDF')),
  filters         JSONB       NOT NULL,
  accurate_database_id BIGINT REFERENCES accurate_databases(id),  -- cakupan satu perusahaan; NULL = konsolidasi
  scope_database_ids   BIGINT[],  -- data scope saat diminta; NULL = semua database (admin tanpa data scope)
  status          TEXT        NOT NULL CHECK (status IN ('QUEUED','RUNNING','DONE','FAILED','EXPIRED')),
  idempotency_key TEXT        NOT NULL,
  row_count       INTEGER     CHECK (row_count >= 0),
  file_key        TEXT,
  file_name       TEXT,
  file_size       BIGINT      CHECK (file_size >= 0),
  error_code      TEXT,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  started_at      TIMESTAMPTZ,
  finished_at     TIMESTAMPTZ,
  expires_at      TIMESTAMPTZ,
  UNIQUE (admin_user_id, idempotency_key),
  CHECK (status <> 'DONE' OR (file_key IS NOT NULL AND file_name IS NOT NULL AND row_count IS NOT NULL AND expires_at IS NOT NULL)),
  CHECK (status <> 'FAILED' OR error_code IS NOT NULL)
);
CREATE INDEX report_exports_admin_idx ON report_exports (admin_user_id, created_at DESC);
CREATE INDEX report_exports_expiry_idx ON report_exports (expires_at) WHERE status = 'DONE';

GRANT SELECT, INSERT, UPDATE ON report_exports TO membership_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO membership_app;

-- +goose Down
DROP TABLE report_exports;
