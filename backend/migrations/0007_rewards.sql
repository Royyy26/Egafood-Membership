-- 0007: katalog reward, stok, redemption
-- Dasar: Phase 1 A §2.6 (redemption atomik), §6.2; TD-13; OBD-08, OBD-19; RX-1, RX-4 (dokumen 12).

-- +goose Up

CREATE TABLE reward_categories (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id             UUID        NOT NULL UNIQUE,
  name                  TEXT        NOT NULL,
  sort_order            INTEGER     NOT NULL DEFAULT 0,
  active                BOOLEAN     NOT NULL DEFAULT true
);

CREATE TABLE rewards (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id             UUID        NOT NULL UNIQUE,
  category_id           BIGINT      REFERENCES reward_categories(id),
  name                  TEXT        NOT NULL,
  description           TEXT,
  terms                 TEXT,
  image_object_key      TEXT,
  required_points       BIGINT      NOT NULL CHECK (required_points > 0),
  stock                 INTEGER     NOT NULL DEFAULT 0 CHECK (stock >= 0),
  status                TEXT        NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT','ACTIVE','INACTIVE')),
  start_at              TIMESTAMPTZ,
  end_at                TIMESTAMPTZ,
  target_categories     TEXT[]      NOT NULL DEFAULT '{}',    -- kosong = semua kategori (OBD-08)
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  deleted_at            TIMESTAMPTZ,
  CHECK (end_at IS NULL OR start_at IS NULL OR end_at > start_at),
  CHECK (target_categories <@ ARRAY['DISTRIBUTOR','AGENT','CUSTOMER']::TEXT[])
);
CREATE INDEX rewards_catalog_idx ON rewards (status, category_id) WHERE deleted_at IS NULL;
CREATE TRIGGER rewards_updated BEFORE UPDATE ON rewards
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE SEQUENCE redemption_number_seq;   -- format nomor (mis. awalan) dari konfigurasi

CREATE TABLE redemptions (
  id                        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id                 UUID        NOT NULL UNIQUE,
  redemption_number         TEXT        NOT NULL UNIQUE,
  membership_id             BIGINT      NOT NULL REFERENCES memberships(id),
  reward_id                 BIGINT      NOT NULL REFERENCES rewards(id),
  points_used               BIGINT      NOT NULL CHECK (points_used > 0),
  reward_snapshot           JSONB       NOT NULL,        -- nama dan poin saat ditukar
  shipping_address_snapshot JSONB,
  status                    TEXT        NOT NULL DEFAULT 'REQUESTED'
                            CHECK (status IN ('REQUESTED','APPROVED','PROCESSING','SHIPPED','COMPLETED','REJECTED','CANCELLED')),
  idempotency_key           TEXT        NOT NULL,
  courier                   TEXT,
  tracking_number           TEXT,
  rejected_reason_code_id   BIGINT      REFERENCES reason_codes(id),
  rejected_note             TEXT,
  rejected_restock          BOOLEAN,                     -- RX-4: "Kembalikan 1 stok ke katalog"
  requested_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
  approved_at               TIMESTAMPTZ,
  approved_by_admin_id      BIGINT      REFERENCES admin_users(id),
  shipped_at                TIMESTAMPTZ,
  completed_at              TIMESTAMPTZ,
  rejected_at               TIMESTAMPTZ,
  rejected_by_admin_id      BIGINT      REFERENCES admin_users(id),
  cancelled_at              TIMESTAMPTZ,
  updated_at                TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (membership_id, idempotency_key),
  CHECK ((status = 'REJECTED') = (rejected_at IS NOT NULL AND rejected_restock IS NOT NULL)),
  CHECK (status <> 'SHIPPED' OR shipped_at IS NOT NULL)
);
CREATE INDEX redemptions_queue_idx      ON redemptions (status, requested_at);     -- RX-1: terlama dulu
CREATE INDEX redemptions_membership_idx ON redemptions (membership_id, requested_at DESC);
CREATE TRIGGER redemptions_updated BEFORE UPDATE ON redemptions
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

ALTER TABLE point_ledger
  ADD CONSTRAINT point_ledger_redemption_fk FOREIGN KEY (redemption_id) REFERENCES redemptions(id);

CREATE TABLE redemption_status_history (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  redemption_id         BIGINT      NOT NULL REFERENCES redemptions(id),
  from_status           TEXT,
  to_status             TEXT        NOT NULL,
  actor_type            TEXT        NOT NULL CHECK (actor_type IN ('ADMIN','MEMBER','SYSTEM')),
  actor_id              BIGINT,
  note                  TEXT,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX redemption_status_history_idx ON redemption_status_history (redemption_id, created_at);
CREATE TRIGGER redemption_status_history_append_only BEFORE UPDATE OR DELETE ON redemption_status_history
  FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- Setiap perubahan stok tercatat. Tolak tanpa kembalikan stok (RX-4) tidak membuat baris.
CREATE TABLE reward_stock_movements (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  reward_id             BIGINT      NOT NULL REFERENCES rewards(id),
  change                INTEGER     NOT NULL CHECK (change <> 0),
  stock_after           INTEGER     NOT NULL CHECK (stock_after >= 0),
  reason                TEXT        NOT NULL
                        CHECK (reason IN ('INITIAL','MANUAL_ADJUST','REDEMPTION','REDEMPTION_CANCELLED','REDEMPTION_REJECTED_RESTOCK')),
  redemption_id         BIGINT      REFERENCES redemptions(id),
  admin_user_id         BIGINT      REFERENCES admin_users(id),
  note                  TEXT,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (reason NOT IN ('REDEMPTION','REDEMPTION_CANCELLED','REDEMPTION_REJECTED_RESTOCK') OR redemption_id IS NOT NULL)
);
CREATE INDEX reward_stock_movements_idx ON reward_stock_movements (reward_id, created_at DESC);
CREATE TRIGGER reward_stock_movements_append_only BEFORE UPDATE OR DELETE ON reward_stock_movements
  FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
