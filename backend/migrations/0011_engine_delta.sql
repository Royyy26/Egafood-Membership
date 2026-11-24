-- 0011: perubahan skema dari rancangan mesin poin dan sinkron (dokumen 20 §9).
-- Disetujui Product Owner 23 November 2026 bersama Bagian 3.4 (MP-1, MP-2, MP-7, MP-10).
-- Dasar: dokumen 20 MP-1, MP-2, MP-7, MP-10; Phase 1 A §4.9 (L4–L6), B §B6.1–B6.3, EC-R8, EC-CF2.

-- +goose Up

-- MP-1, MP-10: nomor evaluasi untuk idempotency_key ledger, bagian kedaluwarsa yang terserap,
-- awal masa tunggu aktivasi, dan validasi manual (basis MANUAL, OBD-04).
ALTER TABLE point_accruals
  ADD COLUMN evaluation_no                  INTEGER     NOT NULL DEFAULT 0 CHECK (evaluation_no >= 0),
  ADD COLUMN posted_absorbed                BIGINT      NOT NULL DEFAULT 0 CHECK (posted_absorbed >= 0),  -- EC-R8, tanpa ledger
  ADD COLUMN activation_eligible_since      TIMESTAMPTZ,   -- semua syarat aktivasi terpenuhi sejak (masa tunggu)
  ADD COLUMN manually_validated_at          TIMESTAMPTZ,
  ADD COLUMN manually_validated_by_admin_id BIGINT      REFERENCES admin_users(id),
  ADD CONSTRAINT point_accruals_posted_nonneg CHECK (posted_pending >= 0 AND posted_available >= 0),
  ADD CONSTRAINT point_accruals_manual_validation
    CHECK ((manually_validated_at IS NULL) = (manually_validated_by_admin_id IS NULL));

-- MP-2: hasil validasi V1–V10 disimpan per DO (tidak semua DO punya accrual).
ALTER TABLE delivery_orders
  ADD COLUMN last_evaluation   JSONB,
  ADD COLUMN last_evaluated_at TIMESTAMPTZ,
  ADD CONSTRAINT delivery_orders_last_evaluation_object
    CHECK (last_evaluation IS NULL OR jsonb_typeof(last_evaluation) = 'object');
CREATE INDEX delivery_orders_unevaluated_idx ON delivery_orders (accurate_database_id, id)
  WHERE last_evaluated_at IS NULL;

-- MP-7: customer dikecualikan berperiode, seperti produk program. Evaluasi ulang DO lama memakai
-- konfigurasi yang berlaku pada tanggal DO, sehingga hasilnya tidak berubah karena konfigurasi baru.
ALTER TABLE excluded_customers
  ADD COLUMN effective_from DATE NOT NULL,
  ADD COLUMN effective_to   DATE,                       -- eksklusif
  ADD CONSTRAINT excluded_customers_period CHECK (effective_to IS NULL OR effective_to > effective_from),
  DROP CONSTRAINT excluded_customers_accurate_database_id_accurate_customer_i_key,  -- nama bawaan PostgreSQL dari 0003
  ADD CONSTRAINT excluded_customers_no_overlap
    EXCLUDE USING gist (accurate_database_id WITH =, accurate_customer_id WITH =,
                        daterange(effective_from, effective_to, '[)') WITH &&);

-- MP-7: riwayat konfigurasi tidak dihapus; perubahan = mengakhiri periode (effective_to).
REVOKE DELETE, TRUNCATE ON eligible_products, excluded_customers FROM membership_app;

-- +goose Down
GRANT DELETE ON eligible_products, excluded_customers TO membership_app;
ALTER TABLE excluded_customers
  DROP CONSTRAINT excluded_customers_no_overlap,
  DROP CONSTRAINT excluded_customers_period,
  DROP COLUMN effective_to,
  DROP COLUMN effective_from,
  ADD CONSTRAINT excluded_customers_accurate_database_id_accurate_customer_i_key
    UNIQUE (accurate_database_id, accurate_customer_id);
DROP INDEX delivery_orders_unevaluated_idx;
ALTER TABLE delivery_orders
  DROP CONSTRAINT delivery_orders_last_evaluation_object,
  DROP COLUMN last_evaluated_at,
  DROP COLUMN last_evaluation;
ALTER TABLE point_accruals
  DROP CONSTRAINT point_accruals_manual_validation,
  DROP CONSTRAINT point_accruals_posted_nonneg,
  DROP COLUMN manually_validated_by_admin_id,
  DROP COLUMN manually_validated_at,
  DROP COLUMN activation_eligible_since,
  DROP COLUMN posted_absorbed,
  DROP COLUMN evaluation_no;
