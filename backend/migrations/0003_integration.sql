-- 0003: integrasi Accurate
-- Dasar: Phase 1 A §4.3–4.10, §5.1, §6.2 (Integrasi); TD-04, TD-06, TD-17, TD-19, TD-25; hi-fi A-02 (dokumen 15).
-- Kolom yang isinya berasal dari respons Accurate memakai nama internal; pemetaannya ditulis setelah POC (dokumen 17 §5).

-- +goose Up

CREATE TABLE accurate_accounts (
  id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id           UUID        NOT NULL UNIQUE,
  auth_type           TEXT        NOT NULL CHECK (auth_type IN ('OAUTH','API_TOKEN')),   -- TD-17
  accurate_user_id    TEXT,                                -- tipe pasti dari POC; disimpan sebagai teks
  accurate_user_email TEXT,
  access_token_enc    BYTEA,
  refresh_token_enc   BYTEA,                               -- rotasi: P-10
  token_expires_at    TIMESTAMPTZ,
  scopes              TEXT[]      NOT NULL DEFAULT '{}',   -- read-only saja (TD-18)
  connection_status   TEXT        NOT NULL DEFAULT 'CONNECTED'
                      CHECK (connection_status IN ('CONNECTED','AUTH_ERROR','SCOPE_ERROR','DISCONNECTED')),
  last_connected_at   TIMESTAMPTZ,
  last_error_at       TIMESTAMPTZ,
  last_error_code     TEXT,                                -- kode internal (A §4.10), bukan pesan Accurate
  created_by_admin_id BIGINT      REFERENCES admin_users(id),
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (auth_type, accurate_user_id)
);
CREATE TRIGGER accurate_accounts_updated BEFORE UPDATE ON accurate_accounts
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Satu baris per database Accurate. Nama perusahaan = alias dari Accurate, tidak pernah hardcode.
CREATE TABLE accurate_databases (
  id                      BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id               UUID        NOT NULL UNIQUE,
  accurate_account_id     BIGINT      NOT NULL REFERENCES accurate_accounts(id),
  accurate_db_id          BIGINT      NOT NULL UNIQUE,     -- unik global (TD-19, L7)
  alias                   TEXT        NOT NULL,
  is_admin                BOOLEAN,
  data_access_type        TEXT,
  is_sample               BOOLEAN     NOT NULL DEFAULT false,
  license_end             DATE,
  accessible_until        DATE,
  host_enc                BYTEA,
  session_enc             BYTEA,
  session_checked_at      TIMESTAMPTZ,
  discovery_status        TEXT        NOT NULL DEFAULT 'DISCOVERED'
                          CHECK (discovery_status IN ('DISCOVERED','DISCOVERY_MISSING')),        -- RDB-6
  integration_status      TEXT        NOT NULL DEFAULT 'INACTIVE'
                          CHECK (integration_status IN ('INACTIVE','ACTIVE','DEACTIVATED')),     -- SK-4
  connection_status       TEXT        NOT NULL DEFAULT 'NOT_OPENED'
                          CHECK (connection_status IN ('NOT_OPENED','CONNECTED','SESSION_ERROR','LICENSE_EXPIRED')),
  point_processing_status TEXT        NOT NULL DEFAULT 'PAUSED'
                          CHECK (point_processing_status IN ('RUNNING','PAUSED')),               -- TD-25
  point_processing_pause_reason TEXT        DEFAULT 'NOT_ACTIVATED'
                          CHECK (point_processing_pause_reason IN
                                 ('NOT_ACTIVATED','NO_ELIGIBLE_PRODUCTS','DEACTIVATED','MANUAL')),
  sync_interval_minutes   INTEGER     CHECK (sync_interval_minutes > 0),   -- jadwal per database, diisi saat aktivasi
  backfill_from_date      DATE,                                            -- OBD-15, input admin
  activated_at            TIMESTAMPTZ,
  activated_by_admin_id   BIGINT      REFERENCES admin_users(id),
  deactivated_at          TIMESTAMPTZ,
  last_discovered_at      TIMESTAMPTZ,
  last_success_sync_at    TIMESTAMPTZ,
  last_failed_sync_at     TIMESTAMPTZ,
  created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (point_processing_status = 'RUNNING' OR point_processing_pause_reason IS NOT NULL),
  CHECK (integration_status <> 'ACTIVE' OR sync_interval_minutes IS NOT NULL)
);
CREATE INDEX accurate_databases_integration_idx ON accurate_databases (integration_status);
CREATE TRIGGER accurate_databases_updated BEFORE UPDATE ON accurate_databases
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

ALTER TABLE audit_logs
  ADD CONSTRAINT audit_logs_db_fk FOREIGN KEY (accurate_database_id) REFERENCES accurate_databases(id);

-- Data scope admin per database (G-28). Dipakai juga untuk menolak cakupan di luar hak (dokumen 17 §6.1).
CREATE TABLE admin_data_scopes (
  admin_user_id        BIGINT NOT NULL REFERENCES admin_users(id) ON DELETE CASCADE,
  accurate_database_id BIGINT NOT NULL REFERENCES accurate_databases(id),
  PRIMARY KEY (admin_user_id, accurate_database_id)
);

CREATE TABLE sync_cursors (
  accurate_database_id  BIGINT      NOT NULL REFERENCES accurate_databases(id),
  entity                TEXT        NOT NULL
                        CHECK (entity IN ('CUSTOMER','ITEM','DELIVERY_ORDER','SALES_INVOICE','SALES_RETURN')),
  watermark_last_update TIMESTAMPTZ,      -- maju hanya setelah semua halaman ter-commit (A §4.6)
  last_run_id           BIGINT,
  updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (accurate_database_id, entity)
);

CREATE TABLE sync_runs (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  accurate_database_id  BIGINT      NOT NULL REFERENCES accurate_databases(id),
  entity                TEXT        NOT NULL
                        CHECK (entity IN ('CUSTOMER','ITEM','DELIVERY_ORDER','SALES_INVOICE','SALES_RETURN','RECONCILE_DELIVERY_ORDER')),
  trigger_type          TEXT        NOT NULL
                        CHECK (trigger_type IN ('SCHEDULED','MANUAL','WEBHOOK','RECONCILE','BACKFILL','RESYNC_RANGE')),
  triggered_by_admin_id BIGINT      REFERENCES admin_users(id),
  range_from            DATE,       -- untuk BACKFILL / RESYNC_RANGE (RDB-2)
  range_to              DATE,
  status                TEXT        NOT NULL DEFAULT 'RUNNING'
                        CHECK (status IN ('RUNNING','SUCCEEDED','PARTIAL','FAILED','CANCELLED')),
  started_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  finished_at           TIMESTAMPTZ,
  fetched_count         INTEGER     NOT NULL DEFAULT 0,
  created_count         INTEGER     NOT NULL DEFAULT 0,
  updated_count         INTEGER     NOT NULL DEFAULT 0,
  unchanged_count       INTEGER     NOT NULL DEFAULT 0,
  failed_count          INTEGER     NOT NULL DEFAULT 0,
  error_code            TEXT,
  error_summary         TEXT
);
CREATE INDEX sync_runs_db_time_idx ON sync_runs (accurate_database_id, started_at DESC);

ALTER TABLE sync_cursors
  ADD CONSTRAINT sync_cursors_run_fk FOREIGN KEY (last_run_id) REFERENCES sync_runs(id);

-- Payload mentah + hash (TD-06). Append-only. source = FIXTURE hanya di dev/uji (dokumen 17 §5.2).
CREATE TABLE accurate_raw_documents (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  accurate_database_id  BIGINT      NOT NULL REFERENCES accurate_databases(id),
  entity                TEXT        NOT NULL
                        CHECK (entity IN ('CUSTOMER','ITEM','DELIVERY_ORDER','SALES_INVOICE','SALES_RETURN')),
  accurate_id           BIGINT      NOT NULL,
  payload               JSONB       NOT NULL,
  payload_hash          BYTEA       NOT NULL CHECK (octet_length(payload_hash) = 32),  -- SHA-256 JSON kanonis
  source                TEXT        NOT NULL CHECK (source IN ('ACCURATE','FIXTURE')),
  fetched_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (accurate_database_id, entity, accurate_id, payload_hash)
);
CREATE TRIGGER accurate_raw_documents_append_only BEFORE UPDATE OR DELETE ON accurate_raw_documents
  FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

CREATE TABLE sync_record_errors (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  sync_run_id           BIGINT      NOT NULL REFERENCES sync_runs(id),
  accurate_database_id  BIGINT      NOT NULL REFERENCES accurate_databases(id),
  entity                TEXT        NOT NULL,
  accurate_id           BIGINT,
  error_code            TEXT        NOT NULL,
  message               TEXT        NOT NULL,
  raw_document_id       BIGINT      REFERENCES accurate_raw_documents(id),
  status                TEXT        NOT NULL DEFAULT 'OPEN'
                        CHECK (status IN ('OPEN','RETRIED','IGNORED','RESOLVED')),
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  resolved_at           TIMESTAMPTZ,
  resolved_by_admin_id  BIGINT      REFERENCES admin_users(id)
);
CREATE INDEX sync_record_errors_status_idx ON sync_record_errors (status, accurate_database_id);

-- Field customer mengikuti list.do fields yang VERIFIED (A §4.7).
CREATE TABLE accurate_customers (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  accurate_database_id  BIGINT      NOT NULL REFERENCES accurate_databases(id),
  accurate_customer_id  BIGINT      NOT NULL,       -- customer.id Accurate (imutabilitas dikonfirmasi di POC, A §4.11)
  customer_no           TEXT,
  name                  TEXT        NOT NULL,
  mobile_phone_raw      TEXT,
  mobile_phone_e164     TEXT,
  whatsapp_no_raw       TEXT,
  whatsapp_no_e164      TEXT,
  email                 TEXT,
  category_name         TEXT,
  suspended             BOOLEAN     NOT NULL DEFAULT false,
  address               TEXT,
  branch_name           TEXT,
  accurate_last_update  TIMESTAMPTZ,
  deleted_in_source     BOOLEAN     NOT NULL DEFAULT false,   -- tidak pernah dihapus di sisi Membership
  raw_document_id       BIGINT      REFERENCES accurate_raw_documents(id),
  synced_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (accurate_database_id, accurate_customer_id)
);
CREATE INDEX accurate_customers_no_idx    ON accurate_customers (accurate_database_id, customer_no);
CREATE INDEX accurate_customers_phone_idx ON accurate_customers (mobile_phone_e164);
CREATE INDEX accurate_customers_wa_idx    ON accurate_customers (whatsapp_no_e164);

CREATE TABLE accurate_items (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  accurate_database_id  BIGINT      NOT NULL REFERENCES accurate_databases(id),
  accurate_item_id      BIGINT      NOT NULL,
  item_no               TEXT,
  name                  TEXT        NOT NULL,
  category_name         TEXT,
  suspended             BOOLEAN     NOT NULL DEFAULT false,
  accurate_last_update  TIMESTAMPTZ,
  deleted_in_source     BOOLEAN     NOT NULL DEFAULT false,
  synced_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (accurate_database_id, accurate_item_id)
);

-- Customer dikecualikan (OBD-24, dikelola admin).
CREATE TABLE excluded_customers (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  accurate_database_id  BIGINT      NOT NULL REFERENCES accurate_databases(id),
  accurate_customer_id  BIGINT      NOT NULL,
  reason                TEXT        NOT NULL,
  created_by_admin_id   BIGINT      NOT NULL REFERENCES admin_users(id),
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (accurate_database_id, accurate_customer_id)
);
