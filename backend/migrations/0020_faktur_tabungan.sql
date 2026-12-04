-- 0020: V-1 (dokumen 48 §6). Dokumen poin = Faktur Penjualan; aturan poin = Rupiah per poin (pola tabungan).
-- Nama tabel delivery_orders* sementara tetap (V1-1): isinya kini faktur. Tabel faktur ringan dihapus (V1-2).
-- Migrasi ditolak bila sudah ada dokumen: data DO lama tidak bisa diubah menjadi faktur secara otomatis.

-- +goose Up

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM delivery_orders) OR EXISTS (SELECT 1 FROM point_accruals) THEN
    RAISE EXCEPTION 'V-1: masih ada dokumen DO/accrual; kosongkan data transaksi lingkungan ini dulu (dokumen 48 §6)';
  END IF;
END;
$$;
-- +goose StatementEnd

COMMENT ON TABLE delivery_orders IS 'Dokumen poin. Sejak V-1 (dokumen 48) berisi Faktur Penjualan Accurate; do_number = nomor faktur.';

-- Status bayar faktur (basis aktivasi INVOICE_PAID), dulu di sales_invoices.
ALTER TABLE delivery_orders
  ADD COLUMN prime_owing       NUMERIC(18,2),   -- [P-12]
  ADD COLUMN is_paid           BOOLEAN,         -- [P-12] turunan; NULL jika belum pasti
  ADD COLUMN last_payment_date DATE;           -- [P-12]

DROP TABLE sales_invoice_lines;
DROP TABLE sales_invoices;

-- Aturan: Rupiah per 1 poin (V1-5). floor(nilai × p / 100) = floor(nilai / (100 / p)).
ALTER TABLE point_rule_versions ADD COLUMN rupiah_per_point NUMERIC(18,2);
UPDATE point_rule_versions SET rupiah_per_point = round(100 / percentage, 2);
ALTER TABLE point_rule_versions
  ALTER COLUMN rupiah_per_point SET NOT NULL,
  ADD CONSTRAINT point_rule_versions_rupiah_check CHECK (rupiah_per_point > 0),
  DROP COLUMN percentage;

UPDATE loyalty_programs SET value_source = 'SALES_INVOICE' WHERE value_source = 'DELIVERY_ORDER';

-- +goose Down
UPDATE loyalty_programs SET value_source = 'DELIVERY_ORDER' WHERE value_source = 'SALES_INVOICE';

ALTER TABLE point_rule_versions ADD COLUMN percentage NUMERIC(7,4);
UPDATE point_rule_versions SET percentage = LEAST(100, GREATEST(0.0001, round(100 / rupiah_per_point, 4)));
ALTER TABLE point_rule_versions
  ALTER COLUMN percentage SET NOT NULL,
  ADD CONSTRAINT point_rule_versions_percentage_check CHECK (percentage > 0 AND percentage <= 100),
  DROP COLUMN rupiah_per_point;

CREATE TABLE sales_invoices (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  accurate_database_id  BIGINT        NOT NULL REFERENCES accurate_databases(id),
  accurate_invoice_id   BIGINT        NOT NULL,
  invoice_number        TEXT          NOT NULL,
  trans_date            DATE          NOT NULL,
  accurate_customer_id  BIGINT,
  status_name           TEXT,
  total_amount          NUMERIC(18,2),
  prime_owing           NUMERIC(18,2),
  is_paid               BOOLEAN,
  last_payment_date     DATE,
  accurate_last_update  TIMESTAMPTZ,
  deleted_in_source     BOOLEAN       NOT NULL DEFAULT false,
  raw_document_id       BIGINT        REFERENCES accurate_raw_documents(id),
  synced_at             TIMESTAMPTZ   NOT NULL DEFAULT now(),
  UNIQUE (accurate_database_id, accurate_invoice_id)
);
CREATE INDEX sales_invoices_number_idx ON sales_invoices (accurate_database_id, invoice_number);
CREATE TABLE sales_invoice_lines (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  sales_invoice_id      BIGINT        NOT NULL REFERENCES sales_invoices(id) ON DELETE CASCADE,
  line_no               INTEGER       NOT NULL,
  accurate_item_id      BIGINT,
  quantity              NUMERIC(18,4),
  amount                NUMERIC(18,2),
  delivery_order_number TEXT,
  delivery_order_id     BIGINT        REFERENCES delivery_orders(id),
  UNIQUE (sales_invoice_id, line_no)
);
CREATE INDEX sales_invoice_lines_do_idx ON sales_invoice_lines (delivery_order_id) WHERE delivery_order_id IS NOT NULL;
GRANT SELECT, INSERT, UPDATE ON sales_invoices, sales_invoice_lines TO membership_app;
GRANT DELETE ON sales_invoice_lines TO membership_app;

ALTER TABLE delivery_orders DROP COLUMN prime_owing, DROP COLUMN is_paid, DROP COLUMN last_payment_date;
COMMENT ON TABLE delivery_orders IS NULL;
