-- 0013: log dan error sinkron, koneksi akun Accurate (hi-fi A-26–A-28, dokumen 23 §4.3; disetujui 24 Nov 2026).

-- +goose Up

-- A-28.4: alasan saat error diabaikan (wajib 5–500 karakter di API).
ALTER TABLE sync_record_errors ADD COLUMN resolution_note TEXT
  CHECK (resolution_note IS NULL OR char_length(resolution_note) BETWEEN 5 AND 500);

-- A-26.1: admin yang terakhir menghubungkan akun. created_by_admin_id tetap berisi pembuat pertama.
ALTER TABLE accurate_accounts ADD COLUMN last_connected_by_admin_id BIGINT REFERENCES admin_users(id);
UPDATE accurate_accounts SET last_connected_by_admin_id = created_by_admin_id WHERE last_connected_by_admin_id IS NULL;

-- A-28: daftar run dan error terbaru lintas database.
CREATE INDEX sync_runs_started_idx ON sync_runs (started_at DESC, id DESC);
CREATE INDEX sync_record_errors_open_idx ON sync_record_errors (created_at DESC, id DESC) WHERE status = 'OPEN';

-- A-28.3: satu error terbuka per dokumen. Run yang menemui dokumen gagal yang sama menandai error lama RETRIED
-- (seperti Coba ulang yang gagal lagi, dokumen 23 butir 14). Error terbuka ganda dari run sebelum aturan ini
-- dirapikan dengan cara yang sama: yang terbaru tetap terbuka.
UPDATE sync_record_errors e SET status = 'RETRIED', resolved_at = now()
WHERE e.status = 'OPEN' AND e.accurate_id IS NOT NULL AND EXISTS (
  SELECT 1 FROM sync_record_errors n WHERE n.status = 'OPEN' AND n.accurate_database_id = e.accurate_database_id
    AND n.entity = e.entity AND n.accurate_id = e.accurate_id AND n.id > e.id);
CREATE UNIQUE INDEX sync_record_errors_one_open_idx ON sync_record_errors (accurate_database_id, entity, accurate_id)
  WHERE status = 'OPEN';

-- RAL-2: pemutusan akun Accurate lewat maker-checker.
ALTER TABLE approval_requests DROP CONSTRAINT approval_requests_action_type_check;
ALTER TABLE approval_requests ADD CONSTRAINT approval_requests_action_type_check CHECK (action_type IN (
  'POINT_ADJUSTMENT', 'DO_POINT_ADJUSTMENT', 'UNMAPPING', 'POINT_RULE_CHANGE', 'BULK_PENDING_REVERSAL',
  'MAPPING_CLAIM_ABOVE_THRESHOLD', 'DATABASE_ACTIVATION', 'DATABASE_DEACTIVATION', 'DATABASE_RESYNC_RANGE',
  'ACCURATE_ACCOUNT_DISCONNECT'));

-- +goose Down
ALTER TABLE approval_requests DROP CONSTRAINT approval_requests_action_type_check;
ALTER TABLE approval_requests ADD CONSTRAINT approval_requests_action_type_check CHECK (action_type IN (
  'POINT_ADJUSTMENT', 'DO_POINT_ADJUSTMENT', 'UNMAPPING', 'POINT_RULE_CHANGE', 'BULK_PENDING_REVERSAL',
  'MAPPING_CLAIM_ABOVE_THRESHOLD', 'DATABASE_ACTIVATION', 'DATABASE_DEACTIVATION', 'DATABASE_RESYNC_RANGE'));
DROP INDEX sync_record_errors_one_open_idx;
DROP INDEX sync_record_errors_open_idx;
DROP INDEX sync_runs_started_idx;
ALTER TABLE accurate_accounts DROP COLUMN last_connected_by_admin_id;
ALTER TABLE sync_record_errors DROP COLUMN resolution_note;
