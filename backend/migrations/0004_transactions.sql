-- 0004: dokumen penjualan dari Accurate (DO, faktur, retur)
-- Dasar: Phase 1 A §4.8–4.9 (L1, L2), §6.2 (Transaksi); TD-28, TD-30, TD-31; B §B7.
-- Kolom bertanda [P-01]/[P-11]/[P-12] boleh NULL sampai POC memastikan sumbernya. Jika data wajib untuk
-- perhitungan tidak ada, DO berstatus NEEDS_REVIEW, bukan dihitung dengan tebakan (R-02).

-- +goose Up

CREATE TABLE delivery_orders (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id             UUID        NOT NULL UNIQUE,
  accurate_database_id  BIGINT      NOT NULL REFERENCES accurate_databases(id),
  accurate_do_id        BIGINT      NOT NULL,
  do_number             TEXT        NOT NULL,       -- tampilan dan pencarian saja (Rule 26)
  trans_date            DATE        NOT NULL,
  trans_date_raw        TEXT,
  accurate_customer_id  BIGINT,                     -- customer pada revisi terakhir
  customer_no           TEXT,
  status                TEXT,                       -- nilai status Accurate apa adanya
  approval_status       TEXT,
  currency_code         TEXT,
  inclusive_tax         BOOLEAN,                    -- [P-01]
  taxable               BOOLEAN,                    -- [P-01]
  header_cash_discount  NUMERIC(18,2),              -- [P-01]
  total_gross           NUMERIC(18,2),              -- dihitung dari baris (list.do tidak memuat total)
  total_eligible_amount NUMERIC(18,2),
  accurate_last_update  TIMESTAMPTZ,
  current_revision_no   INTEGER     NOT NULL DEFAULT 0,
  deleted_in_source     BOOLEAN     NOT NULL DEFAULT false,
  processing_status     TEXT        NOT NULL DEFAULT 'OK'
                        CHECK (processing_status IN ('OK','NEEDS_REVIEW','IGNORED')),
  review_reason         TEXT,
  fingerprint           TEXT,                       -- TD-31: do_number|trans_date|customer_no|total, lintas DB
  first_seen_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (accurate_database_id, accurate_do_id),                       -- L1
  CHECK (processing_status <> 'NEEDS_REVIEW' OR review_reason IS NOT NULL)
);
CREATE INDEX delivery_orders_customer_idx   ON delivery_orders (accurate_database_id, accurate_customer_id, trans_date);
CREATE INDEX delivery_orders_number_idx     ON delivery_orders (do_number);
CREATE INDEX delivery_orders_trans_date_idx ON delivery_orders (trans_date);
CREATE INDEX delivery_orders_fingerprint_idx ON delivery_orders (fingerprint) WHERE fingerprint IS NOT NULL;
CREATE INDEX delivery_orders_review_idx     ON delivery_orders (accurate_database_id) WHERE processing_status = 'NEEDS_REVIEW';
CREATE TRIGGER delivery_orders_updated BEFORE UPDATE ON delivery_orders
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Setiap payload berbeda = satu revisi (L2). Revisi tidak diubah setelah dibuat.
CREATE TABLE delivery_order_revisions (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  delivery_order_id     BIGINT      NOT NULL REFERENCES delivery_orders(id),
  revision_no           INTEGER     NOT NULL CHECK (revision_no >= 1),
  raw_document_id       BIGINT      REFERENCES accurate_raw_documents(id),   -- NULL untuk revisi DELETED
  payload_hash          BYTEA       NOT NULL,
  change_type           TEXT        NOT NULL CHECK (change_type IN ('CREATED','UPDATED','STATUS','DELETED')),
  accurate_customer_id  BIGINT,                     -- pemilik per revisi (TD-30, EC-C5)
  status                TEXT,
  approval_status       TEXT,
  detected_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (delivery_order_id, revision_no),
  UNIQUE (delivery_order_id, payload_hash)                             -- L2
);
CREATE TRIGGER delivery_order_revisions_append_only BEFORE UPDATE OR DELETE ON delivery_order_revisions
  FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- Baris per revisi. Kolom hasil hitung (header_disc_alloc, net_amount, eligible_amount) diisi mesin poin
-- saat revisi diproses, dalam transaksi yang sama dengan insert baris.
CREATE TABLE delivery_order_lines (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  revision_id           BIGINT        NOT NULL REFERENCES delivery_order_revisions(id),
  line_no               INTEGER       NOT NULL CHECK (line_no >= 1),
  accurate_line_id      BIGINT,
  accurate_item_id      BIGINT        NOT NULL,
  item_no               TEXT,
  item_name             TEXT,
  quantity              NUMERIC(18,4) NOT NULL,
  unit_name             TEXT,
  unit_price            NUMERIC(18,2),               -- [P-01] (lihat SK-9 soal presisi)
  disc_percent          NUMERIC(9,4),                -- [P-01]
  cash_discount         NUMERIC(18,2),               -- [P-01]
  tax_amount            NUMERIC(18,2),               -- [P-01] TD-28: dari dokumen, bukan tarif hardcode
  tax_base_amount       NUMERIC(18,2),               -- [P-01] DPP dari dokumen (TD-28)
  gross_amount          NUMERIC(18,2),
  net_amount            NUMERIC(18,2),
  header_disc_alloc     NUMERIC(18,2),               -- alokasi pro-rata diskon header (G-14)
  is_eligible           BOOLEAN       NOT NULL DEFAULT false,
  eligible_amount       NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (eligible_amount >= 0),
  UNIQUE (revision_id, line_no)
);
CREATE INDEX delivery_order_lines_item_idx ON delivery_order_lines (accurate_item_id);

-- Faktur: basis aktivasi (OBD-04) dan sumber nilai alternatif (OBD-05b).
CREATE TABLE sales_invoices (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  accurate_database_id  BIGINT        NOT NULL REFERENCES accurate_databases(id),
  accurate_invoice_id   BIGINT        NOT NULL,
  invoice_number        TEXT          NOT NULL,
  trans_date            DATE          NOT NULL,
  accurate_customer_id  BIGINT,
  status_name           TEXT,
  total_amount          NUMERIC(18,2),
  prime_owing           NUMERIC(18,2),               -- [P-12]
  is_paid               BOOLEAN,                     -- [P-12] turunan; NULL jika belum pasti
  last_payment_date     DATE,                        -- [P-12]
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
  delivery_order_number TEXT,                        -- [P-11] relasi faktur–DO
  delivery_order_id     BIGINT        REFERENCES delivery_orders(id),   -- hasil resolusi
  UNIQUE (sales_invoice_id, line_no)
);
CREATE INDEX sales_invoice_lines_do_idx ON sales_invoice_lines (delivery_order_id) WHERE delivery_order_id IS NOT NULL;

CREATE TABLE sales_returns (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  accurate_database_id  BIGINT        NOT NULL REFERENCES accurate_databases(id),
  accurate_return_id    BIGINT        NOT NULL,
  return_number         TEXT          NOT NULL,
  trans_date            DATE          NOT NULL,
  accurate_customer_id  BIGINT,
  return_type           TEXT,                        -- nilai Accurate apa adanya (mis. tanpa faktur)
  invoice_number        TEXT,
  delivery_order_number TEXT,
  delivery_order_id     BIGINT        REFERENCES delivery_orders(id),
  review_status         TEXT          NOT NULL DEFAULT 'NOT_REQUIRED'
                        CHECK (review_status IN ('NOT_REQUIRED','PENDING_REVIEW','REVIEWED')),  -- retur tanpa referensi → Finance
  accurate_last_update  TIMESTAMPTZ,
  deleted_in_source     BOOLEAN       NOT NULL DEFAULT false,
  raw_document_id       BIGINT        REFERENCES accurate_raw_documents(id),
  synced_at             TIMESTAMPTZ   NOT NULL DEFAULT now(),
  UNIQUE (accurate_database_id, accurate_return_id)
);
CREATE INDEX sales_returns_do_idx ON sales_returns (delivery_order_id) WHERE delivery_order_id IS NOT NULL;

CREATE TABLE sales_return_lines (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  sales_return_id       BIGINT        NOT NULL REFERENCES sales_returns(id) ON DELETE CASCADE,
  line_no               INTEGER       NOT NULL,
  accurate_item_id      BIGINT        NOT NULL,
  quantity              NUMERIC(18,4) NOT NULL,
  eligible_amount       NUMERIC(18,2),               -- dinilai dengan neto asli DO (OBD-31, Contoh 3)
  UNIQUE (sales_return_id, line_no)
);
