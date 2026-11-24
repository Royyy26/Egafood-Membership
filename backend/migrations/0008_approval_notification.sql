-- 0008: mesin approval (maker-checker), outbox, notifikasi member
-- Dasar: dokumen 17 §8.3 (satu mekanisme); Phase 1 A §8 + OBD-23; RM-2, RD-2, RDB-2; TD-14.

-- +goose Up

CREATE TABLE approval_requests (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id             UUID        NOT NULL UNIQUE,
  action_type           TEXT        NOT NULL CHECK (action_type IN (
                          'POINT_ADJUSTMENT',           -- adjustment di atas ambang, tidak terikat DO (OBD-23)
                          'DO_POINT_ADJUSTMENT',        -- adjustment terikat DO, selalu (RD-2)
                          'UNMAPPING',
                          'POINT_RULE_CHANGE',
                          'BULK_PENDING_REVERSAL',
                          'MAPPING_CLAIM_ABOVE_THRESHOLD',   -- RM-2
                          'DATABASE_ACTIVATION',             -- RDB-2
                          'DATABASE_DEACTIVATION',           -- RDB-2
                          'DATABASE_RESYNC_RANGE')),         -- RDB-2
  status                TEXT        NOT NULL DEFAULT 'PENDING'
                        CHECK (status IN ('PENDING','EXECUTED','REJECTED','CANCELLED')),
  payload               JSONB       NOT NULL,     -- data aksi; divalidasi ulang saat dieksekusi
  summary               TEXT        NOT NULL,     -- kalimat yang dilihat checker
  entity_type           TEXT,
  entity_id             BIGINT,
  accurate_database_id  BIGINT      REFERENCES accurate_databases(id),   -- data scope checker
  maker_admin_id        BIGINT      NOT NULL REFERENCES admin_users(id),
  maker_note            TEXT,
  checker_admin_id      BIGINT      REFERENCES admin_users(id),
  checker_note          TEXT,
  idempotency_key       TEXT        NOT NULL,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  decided_at            TIMESTAMPTZ,
  UNIQUE (maker_admin_id, idempotency_key),
  CHECK (checker_admin_id IS NULL OR checker_admin_id <> maker_admin_id),            -- maker ≠ checker
  CHECK ((status IN ('EXECUTED','REJECTED')) = (checker_admin_id IS NOT NULL AND decided_at IS NOT NULL))
);
CREATE INDEX approval_requests_pending_idx ON approval_requests (action_type, created_at) WHERE status = 'PENDING';
CREATE INDEX approval_requests_entity_idx  ON approval_requests (entity_type, entity_id);
-- Mencegah dua pengajuan berjalan untuk objek dan aksi yang sama.
CREATE UNIQUE INDEX approval_requests_one_pending_uq ON approval_requests (action_type, entity_type, entity_id)
  WHERE status = 'PENDING' AND entity_id IS NOT NULL;

ALTER TABLE point_ledger
  ADD CONSTRAINT point_ledger_approval_fk FOREIGN KEY (approval_request_id) REFERENCES approval_requests(id);
ALTER TABLE point_rule_versions
  ADD CONSTRAINT point_rule_versions_approval_fk FOREIGN KEY (approval_request_id) REFERENCES approval_requests(id);
ALTER TABLE membership_customer_mappings
  ADD CONSTRAINT mcm_override_approval_fk FOREIGN KEY (override_approval_id) REFERENCES approval_requests(id);

-- Outbox transaksional (TD-14): ditulis di transaksi yang sama dengan perubahan data.
CREATE TABLE outbox_events (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  event_type            TEXT        NOT NULL,      -- mis. points.activated, redemption.rejected
  aggregate_type        TEXT        NOT NULL,
  aggregate_id          BIGINT      NOT NULL,
  payload               JSONB       NOT NULL,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at          TIMESTAMPTZ,
  attempts              INTEGER     NOT NULL DEFAULT 0,
  last_error            TEXT
);
CREATE INDEX outbox_events_unpublished_idx ON outbox_events (id) WHERE published_at IS NULL;

CREATE TABLE notifications (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id             UUID        NOT NULL UNIQUE,
  member_user_id        BIGINT      NOT NULL REFERENCES member_users(id),
  type                  TEXT        NOT NULL,
  title                 TEXT        NOT NULL,
  body                  TEXT        NOT NULL,
  data                  JSONB       NOT NULL DEFAULT '{}',   -- tautan ke layar (ID publik saja)
  outbox_event_id       BIGINT      UNIQUE REFERENCES outbox_events(id),
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  read_at               TIMESTAMPTZ,
  push_status           TEXT        NOT NULL DEFAULT 'NOT_SENT'
                        CHECK (push_status IN ('NOT_SENT','SENT','FAILED','SKIPPED')),
  push_sent_at          TIMESTAMPTZ
);
CREATE INDEX notifications_member_idx ON notifications (member_user_id, created_at DESC);
CREATE INDEX notifications_unread_idx ON notifications (member_user_id) WHERE read_at IS NULL;
