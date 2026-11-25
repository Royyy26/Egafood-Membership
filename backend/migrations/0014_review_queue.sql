-- 0014: antrean Perlu ditinjau, abaikan DO, dan penautan retur (hi-fi A-13/A-15, dokumen 27 §4.3; disetujui
-- 24 Nov 2026 termasuk RV-2, RV-3, RV-4). Rencana I-3b (dokumen 29): I3b-7 (review_since untuk baris lama).

-- +goose Up

-- DO: sejak kapan ditinjau (urutan antrean, RX-1), siapa yang mengabaikan (RV-2), dan penyelesaian terakhir
-- (filter Selesai di A-15).
ALTER TABLE delivery_orders
  ADD COLUMN review_since           TIMESTAMPTZ,
  ADD COLUMN review_resolved_at     TIMESTAMPTZ,
  ADD COLUMN review_resolved_reason TEXT,
  ADD COLUMN ignored_by_admin_id    BIGINT      REFERENCES admin_users(id),
  ADD COLUMN ignored_at             TIMESTAMPTZ,
  ADD COLUMN ignore_reason          TEXT
    CHECK (ignore_reason IS NULL OR char_length(ignore_reason) BETWEEN 5 AND 500);

-- I3b-7: perkiraan untuk baris lama.
UPDATE delivery_orders SET review_since = COALESCE(last_evaluated_at, updated_at, first_seen_at)
  WHERE processing_status = 'NEEDS_REVIEW';

ALTER TABLE delivery_orders
  ADD CONSTRAINT delivery_orders_review_since
    CHECK (processing_status <> 'NEEDS_REVIEW' OR review_since IS NOT NULL),
  ADD CONSTRAINT delivery_orders_ignored
    CHECK ((processing_status = 'IGNORED') = (ignored_at IS NOT NULL AND ignore_reason IS NOT NULL));
CREATE INDEX delivery_orders_review_since_idx ON delivery_orders (review_since, id) WHERE processing_status = 'NEEDS_REVIEW';
CREATE INDEX delivery_orders_review_resolved_idx ON delivery_orders (review_resolved_at DESC)
  WHERE review_resolved_at IS NOT NULL;

-- Retur: penautan admin disimpan terpisah dari referensi Accurate agar bertahan saat sinkron ulang (RV-3).
-- DO efektif = delivery_order_id (referensi Accurate) bila ada, selain itu linked_delivery_order_id.
ALTER TABLE sales_returns
  ADD COLUMN review_since             TIMESTAMPTZ,
  ADD COLUMN linked_delivery_order_id BIGINT      REFERENCES delivery_orders(id),
  ADD COLUMN reviewed_by_admin_id     BIGINT      REFERENCES admin_users(id),
  ADD COLUMN reviewed_at              TIMESTAMPTZ,
  ADD COLUMN review_note              TEXT
    CHECK (review_note IS NULL OR char_length(review_note) BETWEEN 5 AND 500);

ALTER TABLE sales_returns DROP CONSTRAINT sales_returns_review_status_check;
ALTER TABLE sales_returns ADD CONSTRAINT sales_returns_review_status_check
  CHECK (review_status IN ('NOT_REQUIRED','PENDING_REVIEW','REVIEWED','IGNORED'));

-- I3b-7.
UPDATE sales_returns SET review_since = synced_at WHERE review_status = 'PENDING_REVIEW';

ALTER TABLE sales_returns
  ADD CONSTRAINT sales_returns_review_since
    CHECK (review_status <> 'PENDING_REVIEW' OR review_since IS NOT NULL),
  ADD CONSTRAINT sales_returns_reviewed
    CHECK (review_status NOT IN ('REVIEWED','IGNORED') OR reviewed_at IS NOT NULL);
CREATE INDEX sales_returns_review_idx ON sales_returns (review_since, id) WHERE review_status = 'PENDING_REVIEW';
CREATE INDEX sales_returns_linked_do_idx ON sales_returns (linked_delivery_order_id)
  WHERE linked_delivery_order_id IS NOT NULL;

-- RV-2, RV-3: dua jenis approval baru (checker points.adjustment:approve, permissions.yaml).
ALTER TABLE approval_requests DROP CONSTRAINT approval_requests_action_type_check;
ALTER TABLE approval_requests ADD CONSTRAINT approval_requests_action_type_check CHECK (action_type IN (
  'POINT_ADJUSTMENT', 'DO_POINT_ADJUSTMENT', 'UNMAPPING', 'POINT_RULE_CHANGE', 'BULK_PENDING_REVERSAL',
  'MAPPING_CLAIM_ABOVE_THRESHOLD', 'DATABASE_ACTIVATION', 'DATABASE_DEACTIVATION', 'DATABASE_RESYNC_RANGE',
  'ACCURATE_ACCOUNT_DISCONNECT', 'DO_REVIEW_IGNORE', 'RETURN_LINK'));

-- +goose Down
ALTER TABLE approval_requests DROP CONSTRAINT approval_requests_action_type_check;
ALTER TABLE approval_requests ADD CONSTRAINT approval_requests_action_type_check CHECK (action_type IN (
  'POINT_ADJUSTMENT', 'DO_POINT_ADJUSTMENT', 'UNMAPPING', 'POINT_RULE_CHANGE', 'BULK_PENDING_REVERSAL',
  'MAPPING_CLAIM_ABOVE_THRESHOLD', 'DATABASE_ACTIVATION', 'DATABASE_DEACTIVATION', 'DATABASE_RESYNC_RANGE',
  'ACCURATE_ACCOUNT_DISCONNECT'));
DROP INDEX sales_returns_linked_do_idx;
DROP INDEX sales_returns_review_idx;
ALTER TABLE sales_returns
  DROP CONSTRAINT sales_returns_reviewed,
  DROP CONSTRAINT sales_returns_review_since;
UPDATE sales_returns SET review_status = 'PENDING_REVIEW', review_since = COALESCE(review_since, synced_at)
  WHERE review_status = 'IGNORED';
ALTER TABLE sales_returns DROP CONSTRAINT sales_returns_review_status_check;
ALTER TABLE sales_returns ADD CONSTRAINT sales_returns_review_status_check
  CHECK (review_status IN ('NOT_REQUIRED','PENDING_REVIEW','REVIEWED'));
ALTER TABLE sales_returns
  DROP COLUMN review_note,
  DROP COLUMN reviewed_at,
  DROP COLUMN reviewed_by_admin_id,
  DROP COLUMN linked_delivery_order_id,
  DROP COLUMN review_since;
DROP INDEX delivery_orders_review_resolved_idx;
DROP INDEX delivery_orders_review_since_idx;
ALTER TABLE delivery_orders
  DROP CONSTRAINT delivery_orders_ignored,
  DROP CONSTRAINT delivery_orders_review_since,
  DROP COLUMN ignore_reason,
  DROP COLUMN ignored_at,
  DROP COLUMN ignored_by_admin_id,
  DROP COLUMN review_resolved_reason,
  DROP COLUMN review_resolved_at,
  DROP COLUMN review_since;
