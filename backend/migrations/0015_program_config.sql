-- 0015: program poin, versi aturan, produk program, customer dikecualikan (hi-fi A-19–A-21, dokumen 28 §4.3,
-- disetujui 24 Nov 2026 termasuk PP-1–PP-12) dan perluasan approval (hi-fi A-29, dokumen 31 §4.2, disetujui
-- 25 Nov 2026 termasuk AP-1–AP-12). Rencana I-3b2: dokumen 29 §3.

-- +goose Up

-- PP-1, A-19: versi aturan = kelompok baris dengan version_no yang sama; alasan perubahan (5–500 karakter).
ALTER TABLE point_rule_versions
  ADD COLUMN version_no    INTEGER CHECK (version_no > 0),
  ADD COLUMN change_reason TEXT    CHECK (change_reason IS NULL OR char_length(change_reason) BETWEEN 5 AND 500);
-- Baris lama (data contoh I3-2): satu versi per tanggal mulai, urut tanggal.
UPDATE point_rule_versions v SET version_no = x.n
  FROM (SELECT id, dense_rank() OVER (PARTITION BY program_id ORDER BY effective_from) AS n FROM point_rule_versions) x
  WHERE x.id = v.id;
ALTER TABLE point_rule_versions ALTER COLUMN version_no SET NOT NULL;
CREATE INDEX point_rule_versions_program_idx ON point_rule_versions (program_id, version_no);

-- PP-5, MP-7: produk program lewat maker-checker; menghentikan = mengakhiri periode.
ALTER TABLE eligible_products
  ADD COLUMN approval_request_id BIGINT REFERENCES approval_requests(id),
  ADD COLUMN ended_by_admin_id   BIGINT REFERENCES admin_users(id);

-- PP-7: pengecualian diakhiri dengan alasan.
ALTER TABLE excluded_customers
  ADD COLUMN ended_by_admin_id BIGINT REFERENCES admin_users(id),
  ADD COLUMN end_reason        TEXT   CHECK (end_reason IS NULL OR char_length(end_reason) BETWEEN 5 AND 500),
  ADD CONSTRAINT excluded_customers_end CHECK ((end_reason IS NULL) = (ended_by_admin_id IS NULL));

-- SK-3, PP-11: kolom keputusan bisnis boleh kosong selama DRAFT, wajib saat ACTIVE/ENDED. Mesin hanya membaca
-- ACTIVE dan ENDED, jadi tidak pernah melihat nilai kosong.
ALTER TABLE loyalty_programs
  ADD COLUMN activated_by_approval_id BIGINT REFERENCES approval_requests(id),
  ALTER COLUMN claim_window_days DROP NOT NULL,
  ALTER COLUMN activation_basis  DROP NOT NULL,
  ALTER COLUMN value_source      DROP NOT NULL,
  ALTER COLUMN expiry_policy     DROP NOT NULL,
  ADD CONSTRAINT loyalty_programs_decided CHECK (status = 'DRAFT' OR (activation_basis IS NOT NULL
    AND value_source IS NOT NULL AND claim_window_days IS NOT NULL AND expiry_policy IS NOT NULL));

-- PP-5, PP-9 (dokumen 28) dan AP-5, AP-6 (dokumen 31).
ALTER TABLE approval_requests DROP CONSTRAINT approval_requests_action_type_check;
ALTER TABLE approval_requests ADD CONSTRAINT approval_requests_action_type_check CHECK (action_type IN (
  'POINT_ADJUSTMENT', 'DO_POINT_ADJUSTMENT', 'UNMAPPING', 'POINT_RULE_CHANGE', 'BULK_PENDING_REVERSAL',
  'MAPPING_CLAIM_ABOVE_THRESHOLD', 'DATABASE_ACTIVATION', 'DATABASE_DEACTIVATION', 'DATABASE_RESYNC_RANGE',
  'ACCURATE_ACCOUNT_DISCONNECT', 'DO_REVIEW_IGNORE', 'RETURN_LINK', 'PROGRAM_CHANGE', 'ELIGIBLE_PRODUCTS_CHANGE'));
ALTER TABLE approval_requests
  ADD COLUMN decision_diff JSONB CHECK (decision_diff IS NULL OR jsonb_typeof(decision_diff) = 'array'),
  ADD COLUMN cancelled_by  TEXT  CHECK (cancelled_by IN ('MAKER','SYSTEM')),
  ADD COLUMN cancel_reason TEXT  CHECK (cancel_reason IS NULL OR char_length(cancel_reason) BETWEEN 1 AND 500);
-- Pembatalan sebelum 0015 hanya bisa dilakukan pengaju.
UPDATE approval_requests SET cancelled_by = 'MAKER' WHERE status = 'CANCELLED';
ALTER TABLE approval_requests
  ADD CONSTRAINT approval_requests_cancel CHECK ((status = 'CANCELLED') = (cancelled_by IS NOT NULL));
CREATE INDEX approval_requests_decided_idx ON approval_requests (decided_at DESC, id DESC) WHERE status <> 'PENDING';

-- +goose Down
DROP INDEX approval_requests_decided_idx;
ALTER TABLE approval_requests
  DROP CONSTRAINT approval_requests_cancel,
  DROP COLUMN cancel_reason,
  DROP COLUMN cancelled_by,
  DROP COLUMN decision_diff;
ALTER TABLE approval_requests DROP CONSTRAINT approval_requests_action_type_check;
ALTER TABLE approval_requests ADD CONSTRAINT approval_requests_action_type_check CHECK (action_type IN (
  'POINT_ADJUSTMENT', 'DO_POINT_ADJUSTMENT', 'UNMAPPING', 'POINT_RULE_CHANGE', 'BULK_PENDING_REVERSAL',
  'MAPPING_CLAIM_ABOVE_THRESHOLD', 'DATABASE_ACTIVATION', 'DATABASE_DEACTIVATION', 'DATABASE_RESYNC_RANGE',
  'ACCURATE_ACCOUNT_DISCONNECT', 'DO_REVIEW_IGNORE', 'RETURN_LINK'));
ALTER TABLE loyalty_programs
  DROP CONSTRAINT loyalty_programs_decided,
  ALTER COLUMN expiry_policy     SET NOT NULL,
  ALTER COLUMN value_source      SET NOT NULL,
  ALTER COLUMN activation_basis  SET NOT NULL,
  ALTER COLUMN claim_window_days SET NOT NULL,
  DROP COLUMN activated_by_approval_id;
ALTER TABLE excluded_customers
  DROP CONSTRAINT excluded_customers_end,
  DROP COLUMN end_reason,
  DROP COLUMN ended_by_admin_id;
ALTER TABLE eligible_products
  DROP COLUMN ended_by_admin_id,
  DROP COLUMN approval_request_id;
DROP INDEX point_rule_versions_program_idx;
ALTER TABLE point_rule_versions
  DROP COLUMN change_reason,
  DROP COLUMN version_no;
