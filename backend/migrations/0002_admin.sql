-- 0002: admin, RBAC, audit, konfigurasi
-- Dasar: Phase 1 A §5.3, §8 (matriks), TD-16 (tabel admin terpisah dari member), G-28 (data scope).

-- +goose Up

CREATE TABLE admin_users (
  id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id           UUID        NOT NULL UNIQUE,
  email               TEXT        NOT NULL,
  name                TEXT        NOT NULL,
  password_hash       TEXT        NOT NULL,              -- Argon2id (dokumen 17 §8.1)
  totp_secret_enc     BYTEA,                             -- terenkripsi (envelope)
  totp_enabled_at     TIMESTAMPTZ,
  status              TEXT        NOT NULL DEFAULT 'ACTIVE'
                      CHECK (status IN ('ACTIVE','SUSPENDED','DEACTIVATED')),
  all_databases       BOOLEAN     NOT NULL DEFAULT false, -- data scope "ALL" (G-28); jika false, lihat admin_data_scopes
  failed_login_count  INTEGER     NOT NULL DEFAULT 0 CHECK (failed_login_count >= 0),
  locked_until        TIMESTAMPTZ,
  last_login_at       TIMESTAMPTZ,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX admin_users_email_uq ON admin_users (lower(email));
CREATE TRIGGER admin_users_updated BEFORE UPDATE ON admin_users
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Sesi admin dipegang BFF Next.js (dokumen 17 §6.1, TA-4). Hanya hash refresh token yang disimpan.
CREATE TABLE admin_sessions (
  id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  admin_user_id       BIGINT      NOT NULL REFERENCES admin_users(id),
  refresh_token_hash  BYTEA       NOT NULL UNIQUE,
  rotated_from_id     BIGINT      REFERENCES admin_sessions(id),
  ip                  INET,
  user_agent          TEXT,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at          TIMESTAMPTZ NOT NULL,
  revoked_at          TIMESTAMPTZ,
  revoke_reason       TEXT
);
CREATE INDEX admin_sessions_user_idx ON admin_sessions (admin_user_id) WHERE revoked_at IS NULL;

-- Role kustom (PRD 13.7). Kode permission berformat module:action dan dipakai kode program;
-- role awal dari matriks Phase 1 diisi skrip setup, bukan migrasi (SK-11).
CREATE TABLE roles (
  id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  code                TEXT        NOT NULL UNIQUE,
  name                TEXT        NOT NULL,
  description         TEXT,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TRIGGER roles_updated BEFORE UPDATE ON roles
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE permissions (
  code                TEXT PRIMARY KEY CHECK (code ~ '^[a-z_.]+:[a-z_]+$'),
  description         TEXT NOT NULL
);

CREATE TABLE role_permissions (
  role_id             BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  permission_code     TEXT   NOT NULL REFERENCES permissions(code),
  PRIMARY KEY (role_id, permission_code)
);

CREATE TABLE admin_user_roles (
  admin_user_id       BIGINT NOT NULL REFERENCES admin_users(id) ON DELETE CASCADE,
  role_id             BIGINT NOT NULL REFERENCES roles(id),
  PRIMARY KEY (admin_user_id, role_id)
);

-- Audit log append-only (Phase 1 A §6.2). FK accurate_database_id ditambahkan di 0003.
CREATE TABLE audit_logs (
  id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  occurred_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  actor_type          TEXT        NOT NULL CHECK (actor_type IN ('ADMIN','MEMBER','SYSTEM')),
  actor_id            BIGINT,
  action              TEXT        NOT NULL,              -- mis. mapping.approve, redemption.reject, point.simulate (RD-6)
  entity_type         TEXT        NOT NULL,
  entity_id           TEXT,
  accurate_database_id BIGINT,
  before_data         JSONB,
  after_data          JSONB,
  ip                  INET,
  user_agent          TEXT,
  request_id          TEXT,
  correlation_id      TEXT
);
CREATE INDEX audit_logs_entity_idx ON audit_logs (entity_type, entity_id, occurred_at DESC);
CREATE INDEX audit_logs_actor_idx  ON audit_logs (actor_type, actor_id, occurred_at DESC);
CREATE INDEX audit_logs_time_idx   ON audit_logs (occurred_at DESC);
CREATE TRIGGER audit_logs_append_only BEFORE UPDATE OR DELETE ON audit_logs
  FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER audit_logs_no_truncate BEFORE TRUNCATE ON audit_logs
  FOR EACH STATEMENT EXECUTE FUNCTION forbid_mutation();

-- Konfigurasi bisnis yang diubah lewat admin (dokumen 17 §7). Nilai tidak diisi migrasi (SK-10).
CREATE TABLE system_settings (
  key                 TEXT PRIMARY KEY CHECK (key ~ '^[a-z_.]+$'),
  value               JSONB       NOT NULL,
  description         TEXT,
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by_admin_id BIGINT      REFERENCES admin_users(id)
);

-- Daftar alasan yang dikelola admin (RM-6 alasan tolak mapping, alasan tolak redemption, alasan adjustment).
CREATE TABLE reason_codes (
  id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  context             TEXT    NOT NULL CHECK (context IN ('MAPPING_REJECTION','REDEMPTION_REJECTION','MANUAL_ADJUSTMENT')),
  code                TEXT    NOT NULL CHECK (code ~ '^[A-Z_]+$'),
  label               TEXT    NOT NULL,
  requires_note       BOOLEAN NOT NULL DEFAULT false,   -- mis. "Lainnya"
  sort_order          INTEGER NOT NULL DEFAULT 0,
  active              BOOLEAN NOT NULL DEFAULT true,
  UNIQUE (context, code)
);
