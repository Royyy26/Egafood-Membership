-- 0006: program, aturan poin, accrual, ledger, saldo, lot
-- Dasar: Phase 1 A §2.3–2.5, §4.9 (L3–L6), §6.2 (Poin), §6.3; TD-07–TD-10, TD-12, TD-23, TD-25, TD-29, TD-30; B §B7;
--        RD-3 (adjustment manual tidak dihitung sebagai posting mesin), RDB-5 (ON_HOLD), RO-3 (asal poin per lot).

-- +goose Up

-- Program loyalti. Kolom keputusan bisnis SENGAJA tanpa nilai bawaan: harus diisi eksplisit (SK-3).
CREATE TABLE loyalty_programs (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id             UUID        NOT NULL UNIQUE,
  code                  TEXT        NOT NULL UNIQUE CHECK (code ~ '^[A-Z0-9_]+$'),
  name                  TEXT        NOT NULL,
  status                TEXT        NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT','ACTIVE','ENDED')),
  effective_from        DATE        NOT NULL,                          -- OBD-15
  effective_to          DATE,
  claim_window_days     INTEGER     NOT NULL CHECK (claim_window_days >= 0),   -- OBD-06
  activation_basis      TEXT        NOT NULL CHECK (activation_basis IN ('INVOICE_ISSUED','INVOICE_PAID','MANUAL')),  -- OBD-04
  value_source          TEXT        NOT NULL CHECK (value_source IN ('DELIVERY_ORDER','SALES_INVOICE')),             -- OBD-05b
  expiry_policy         TEXT        NOT NULL CHECK (expiry_policy IN ('NONE','MONTHS_FROM_ACTIVATION')),             -- OBD-09
  expiry_months         INTEGER     CHECK (expiry_months > 0),
  redemption_hold_days  INTEGER     NOT NULL DEFAULT 0 CHECK (redemption_hold_days >= 0),  -- masa tunggu, OBD-13 (dokumen 17 §1.2)
  created_by_admin_id   BIGINT      REFERENCES admin_users(id),
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (effective_to IS NULL OR effective_to >= effective_from),
  CHECK ((expiry_policy = 'NONE') = (expiry_months IS NULL))
);
CREATE TRIGGER loyalty_programs_updated BEFORE UPDATE ON loyalty_programs
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Produk program per (database, item) (TD-12, OBD-03). Periode tidak boleh tumpang tindih.
CREATE TABLE eligible_products (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  program_id            BIGINT      NOT NULL REFERENCES loyalty_programs(id),
  accurate_database_id  BIGINT      NOT NULL REFERENCES accurate_databases(id),
  accurate_item_id      BIGINT      NOT NULL,
  effective_from        DATE        NOT NULL,
  effective_to          DATE,                       -- eksklusif
  created_by_admin_id   BIGINT      NOT NULL REFERENCES admin_users(id),
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  EXCLUDE USING gist (program_id WITH =, accurate_database_id WITH =, accurate_item_id WITH =,
                      daterange(effective_from, effective_to, '[)') WITH &&)
);

-- Versi aturan persentase. percentage dalam persen (10.0000 = 10%). NULL kategori = berlaku umum.
-- FK approval_request_id ditambahkan di 0008 (perubahan aturan lewat maker-checker).
CREATE TABLE point_rule_versions (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  program_id            BIGINT       NOT NULL REFERENCES loyalty_programs(id),
  membership_category   TEXT         CHECK (membership_category IN ('DISTRIBUTOR','AGENT','CUSTOMER')),
  percentage            NUMERIC(7,4) NOT NULL CHECK (percentage > 0 AND percentage <= 100),
  effective_from        DATE         NOT NULL,      -- acuan transDate DO (TD-10)
  effective_to          DATE,                       -- eksklusif
  approval_request_id   BIGINT,
  created_by_admin_id   BIGINT       NOT NULL REFERENCES admin_users(id),
  created_at            TIMESTAMPTZ  NOT NULL DEFAULT now(),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  EXCLUDE USING gist (program_id WITH =, (COALESCE(membership_category, '*')) WITH =,
                      daterange(effective_from, effective_to, '[)') WITH &&)
);

-- Satu accrual per (DO, program) (L3). Menyimpan target dan jumlah yang sudah diposting MESIN (RD-3).
-- membership_id NULL = UNCLAIMED (Contoh 5: belum ada liabilitas atas nama member).
CREATE TABLE point_accruals (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id             UUID          NOT NULL UNIQUE,
  delivery_order_id     BIGINT        NOT NULL REFERENCES delivery_orders(id),
  program_id            BIGINT        NOT NULL REFERENCES loyalty_programs(id),
  accurate_database_id  BIGINT        NOT NULL REFERENCES accurate_databases(id),
  membership_id         BIGINT        REFERENCES memberships(id),
  mapping_id            BIGINT        REFERENCES membership_customer_mappings(id),
  rule_version_id       BIGINT        REFERENCES point_rule_versions(id),   -- snapshot (TD-10)
  value_source          TEXT          NOT NULL CHECK (value_source IN ('DELIVERY_ORDER','SALES_INVOICE')),
  eligible_amount       NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (eligible_amount >= 0),
  target_points         BIGINT        NOT NULL DEFAULT 0 CHECK (target_points >= 0),
  posted_pending        BIGINT        NOT NULL DEFAULT 0,
  posted_available      BIGINT        NOT NULL DEFAULT 0,
  posted_debt           BIGINT        NOT NULL DEFAULT 0 CHECK (posted_debt >= 0),   -- Contoh 4 (OBD-13 opsi a)
  state                 TEXT          NOT NULL
                        CHECK (state IN ('UNCLAIMED','PENDING','AVAILABLE','ADJUSTED','REVERSED','ON_HOLD','EXPIRED_UNCLAIMED')),
  hold_reason           TEXT          CHECK (hold_reason IN ('DATABASE_DEACTIVATED','MAPPING_CONFLICT')),
  claim_deadline        DATE,
  activated_at          TIMESTAMPTZ,
  last_processed_revision_no INTEGER  NOT NULL DEFAULT 0,
  created_at            TIMESTAMPTZ   NOT NULL DEFAULT now(),
  updated_at            TIMESTAMPTZ   NOT NULL DEFAULT now(),
  UNIQUE (delivery_order_id, program_id),                              -- L3
  CHECK ((state = 'UNCLAIMED' OR state = 'EXPIRED_UNCLAIMED') = (membership_id IS NULL) OR state = 'REVERSED'),
  CHECK ((state = 'ON_HOLD') = (hold_reason IS NOT NULL)),
  CHECK (state <> 'UNCLAIMED' OR claim_deadline IS NOT NULL)
);
CREATE INDEX point_accruals_membership_idx ON point_accruals (membership_id, created_at DESC) WHERE membership_id IS NOT NULL;
CREATE INDEX point_accruals_state_idx      ON point_accruals (accurate_database_id, state);
CREATE INDEX point_accruals_unclaimed_idx  ON point_accruals (claim_deadline) WHERE state = 'UNCLAIMED';
CREATE TRIGGER point_accruals_updated BEFORE UPDATE ON point_accruals
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Ledger immutable (TD-08). Satu baris = satu perubahan satu bucket.
-- source_type menentukan asal; posting mesin poin = source_type 'ACCRUAL' (RD-3, SK-2).
-- FK redemption_id dan approval_request_id ditambahkan di 0007/0008.
CREATE TABLE point_ledger (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  ledger_uid            UUID        NOT NULL UNIQUE,
  membership_id         BIGINT      NOT NULL REFERENCES memberships(id),
  point_type            TEXT        NOT NULL DEFAULT 'REWARD' CHECK (point_type IN ('REWARD')),   -- TD-23
  entry_type            TEXT        NOT NULL
                        CHECK (entry_type IN ('EARNING','ACTIVATION','DEACTIVATION','REDEMPTION','REDEMPTION_REVERSAL',
                                              'BONUS','ADJUSTMENT','REVERSAL','EXPIRATION','DEBT_RECORDED','DEBT_OFFSET')),  -- TD-29
  bucket                TEXT        NOT NULL CHECK (bucket IN ('PENDING','AVAILABLE','DEBT')),
  points                BIGINT      NOT NULL CHECK (points <> 0),
  bucket_balance_before BIGINT      NOT NULL,
  bucket_balance_after  BIGINT      NOT NULL,
  source_type           TEXT        NOT NULL
                        CHECK (source_type IN ('ACCRUAL','REDEMPTION','MANUAL_ADJUSTMENT','EXPIRY','BONUS')),
  point_accrual_id      BIGINT      REFERENCES point_accruals(id),
  redemption_id         BIGINT,
  approval_request_id   BIGINT,
  accurate_database_id  BIGINT      REFERENCES accurate_databases(id),
  delivery_order_id     BIGINT      REFERENCES delivery_orders(id),
  related_document_no   TEXT,       -- mis. No. Retur pada ADJUSTMENT (Contoh 3)
  reason                TEXT,
  idempotency_key       TEXT        NOT NULL UNIQUE,                 -- L4
  created_by_type       TEXT        NOT NULL CHECK (created_by_type IN ('SYSTEM','ADMIN','MEMBER')),
  created_by_id         BIGINT,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (bucket_balance_after = bucket_balance_before + points),
  CHECK (source_type <> 'ACCRUAL' OR (point_accrual_id IS NOT NULL AND delivery_order_id IS NOT NULL
                                      AND accurate_database_id IS NOT NULL)),
  CHECK (source_type <> 'REDEMPTION' OR redemption_id IS NOT NULL),
  CHECK (source_type <> 'MANUAL_ADJUSTMENT' OR (approval_request_id IS NOT NULL OR created_by_type = 'ADMIN')),
  CHECK (delivery_order_id IS NULL OR accurate_database_id IS NOT NULL)  -- setiap transaksi membawa DB sumber
);
CREATE INDEX point_ledger_membership_idx ON point_ledger (membership_id, created_at DESC);
CREATE INDEX point_ledger_accrual_idx    ON point_ledger (point_accrual_id) WHERE point_accrual_id IS NOT NULL;
CREATE INDEX point_ledger_do_idx         ON point_ledger (delivery_order_id) WHERE delivery_order_id IS NOT NULL;
CREATE TRIGGER point_ledger_append_only BEFORE UPDATE OR DELETE ON point_ledger
  FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
CREATE TRIGGER point_ledger_no_truncate BEFORE TRUNCATE ON point_ledger
  FOR EACH STATEMENT EXECUTE FUNCTION forbid_mutation();

-- Proyeksi saldo dari ledger, diperbarui di transaksi yang sama (A §6.3). Rule 16: available ≥ 0.
CREATE TABLE point_balances (
  membership_id         BIGINT      NOT NULL REFERENCES memberships(id),
  point_type            TEXT        NOT NULL DEFAULT 'REWARD' CHECK (point_type IN ('REWARD')),
  pending               BIGINT      NOT NULL DEFAULT 0 CHECK (pending >= 0),
  available             BIGINT      NOT NULL DEFAULT 0 CHECK (available >= 0),
  point_debt            BIGINT      NOT NULL DEFAULT 0 CHECK (point_debt >= 0),
  lifetime_earned       BIGINT      NOT NULL DEFAULT 0,
  lifetime_redeemed     BIGINT      NOT NULL DEFAULT 0,
  lifetime_expired      BIGINT      NOT NULL DEFAULT 0,
  lifetime_reversed     BIGINT      NOT NULL DEFAULT 0,
  version               BIGINT      NOT NULL DEFAULT 0,
  updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (membership_id, point_type)
);

-- Lot untuk FIFO kedaluwarsa (TD-09) dan asal poin per perusahaan (RO-3).
CREATE TABLE point_lots (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  membership_id         BIGINT      NOT NULL REFERENCES memberships(id),
  point_type            TEXT        NOT NULL DEFAULT 'REWARD' CHECK (point_type IN ('REWARD')),
  source_ledger_id      BIGINT      NOT NULL UNIQUE REFERENCES point_ledger(id),
  accurate_database_id  BIGINT      REFERENCES accurate_databases(id),   -- NULL untuk bonus/adjustment tanpa DO
  original_points       BIGINT      NOT NULL CHECK (original_points > 0),
  remaining_points      BIGINT      NOT NULL CHECK (remaining_points >= 0),
  earned_at             TIMESTAMPTZ NOT NULL,
  expires_at            TIMESTAMPTZ,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (remaining_points <= original_points)
);
CREATE INDEX point_lots_fifo_idx ON point_lots (membership_id, point_type, expires_at NULLS LAST, earned_at)
  WHERE remaining_points > 0;
CREATE INDEX point_lots_expiry_idx ON point_lots (expires_at) WHERE remaining_points > 0 AND expires_at IS NOT NULL;

CREATE TABLE point_lot_consumptions (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  lot_id                BIGINT      NOT NULL REFERENCES point_lots(id),
  ledger_id             BIGINT      NOT NULL REFERENCES point_ledger(id),
  points                BIGINT      NOT NULL CHECK (points <> 0),   -- negatif = pengembalian ke lot (refund)
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (lot_id, ledger_id)
);
CREATE INDEX point_lot_consumptions_ledger_idx ON point_lot_consumptions (ledger_id);
CREATE TRIGGER point_lot_consumptions_append_only BEFORE UPDATE OR DELETE ON point_lot_consumptions
  FOR EACH ROW EXECUTE FUNCTION forbid_mutation();
