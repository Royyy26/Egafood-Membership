-- Uji 0013, dijalankan sebagai membership_app setelah 0001–0013, smoke_test.sql, test_0011.sql, dan test_0012.sql.
\set ON_ERROR_STOP 1
\pset tuples_only on
SET client_min_messages = warning;

CREATE TEMP TABLE results (no INT, name TEXT, ok BOOLEAN, detail TEXT);
CREATE FUNCTION pg_temp.expect_error(p_no INT, p_name TEXT, p_sql TEXT, p_state TEXT) RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
  BEGIN
    EXECUTE p_sql;
    INSERT INTO results VALUES (p_no, p_name, false, 'tidak gagal');
  EXCEPTION WHEN OTHERS THEN
    INSERT INTO results VALUES (p_no, p_name, SQLSTATE = p_state, SQLSTATE || ' ' || SQLERRM);
  END;
END;
$$;

-- Data: satu run dan satu error dokumen pada database uji dari smoke_test.sql
INSERT INTO sync_runs (accurate_database_id, entity, trigger_type, status, failed_count)
VALUES (1, 'DELIVERY_ORDER', 'MANUAL', 'PARTIAL', 1);
INSERT INTO sync_record_errors (sync_run_id, accurate_database_id, entity, accurate_id, error_code, message, raw_document_id)
SELECT max(id), 1, 'DELIVERY_ORDER', 5001, 'INVALID_DATE', 'uji', 1 FROM sync_runs;

UPDATE sync_record_errors SET status = 'IGNORED', resolution_note = 'dokumen uji internal', resolved_at = now(), resolved_by_admin_id = 1
  WHERE error_code = 'INVALID_DATE' AND message = 'uji';
INSERT INTO results VALUES (1, 'A-28.4: error diabaikan dengan alasan 5–500 karakter diterima', true, 'ok');

SELECT pg_temp.expect_error(2, 'A-28.4: alasan di bawah 5 karakter ditolak',
  $q$UPDATE sync_record_errors SET resolution_note = 'ok' WHERE message = 'uji'$q$, '23514');

SELECT pg_temp.expect_error(3, 'A-28.4: alasan di atas 500 karakter ditolak',
  $q$UPDATE sync_record_errors SET resolution_note = repeat('x', 501) WHERE message = 'uji'$q$, '23514');

UPDATE accurate_accounts SET last_connected_by_admin_id = 2 WHERE accurate_user_id = 'u-uji';
INSERT INTO results VALUES (4, 'A-26.1: admin penghubung terakhir bisa diisi role aplikasi', true, 'ok');

SELECT pg_temp.expect_error(5, 'A-26.1: admin penghubung harus admin yang ada',
  $q$UPDATE accurate_accounts SET last_connected_by_admin_id = 999999 WHERE accurate_user_id = 'u-uji'$q$, '23503');

INSERT INTO approval_requests (public_id, action_type, payload, summary, entity_type, entity_id, maker_admin_id, idempotency_key)
VALUES ('00000000-0000-7000-8000-0000000013a1', 'ACCURATE_ACCOUNT_DISCONNECT', '{}', 'uji', 'accurate_account', 1, 1, 'k-0013');
INSERT INTO results VALUES (6, 'RAL-2: pengajuan ACCURATE_ACCOUNT_DISCONNECT diterima', true, 'ok');

SELECT pg_temp.expect_error(7, 'RAL-2: action_type di luar daftar tetap ditolak',
  $q$INSERT INTO approval_requests (public_id, action_type, payload, summary, maker_admin_id, idempotency_key)
     VALUES ('00000000-0000-7000-8000-0000000013a2', 'ACCOUNT_DELETE', '{}', 'uji', 1, 'k-0013b')$q$, '23514');

-- A-28.3: satu error terbuka per dokumen
INSERT INTO sync_record_errors (sync_run_id, accurate_database_id, entity, accurate_id, error_code, message)
SELECT max(id), 1, 'DELIVERY_ORDER', 5002, 'INVALID_DATE', 'uji-a' FROM sync_runs;
SELECT pg_temp.expect_error(8, 'A-28.3: error terbuka kedua untuk dokumen yang sama ditolak',
  $q$INSERT INTO sync_record_errors (sync_run_id, accurate_database_id, entity, accurate_id, error_code, message)
     SELECT max(id), 1, 'DELIVERY_ORDER', 5002, 'INVALID_DATE', 'uji-b' FROM sync_runs$q$, '23505');

UPDATE sync_record_errors SET status = 'RETRIED', resolved_at = now() WHERE message = 'uji-a';
INSERT INTO sync_record_errors (sync_run_id, accurate_database_id, entity, accurate_id, error_code, message)
SELECT max(id), 1, 'DELIVERY_ORDER', 5002, 'INVALID_DATE', 'uji-c' FROM sync_runs;
INSERT INTO sync_record_errors (sync_run_id, accurate_database_id, entity, accurate_id, error_code, message)
SELECT max(id), 1, 'SALES_INVOICE', 5002, 'INVALID_DATE', 'uji-d' FROM sync_runs;
INSERT INTO results VALUES (9, 'A-28.3: error baru boleh setelah yang lama RETRIED; jenis data lain terpisah', true, 'ok');

SELECT no, name, CASE WHEN ok THEN 'lulus' ELSE 'GAGAL' END, detail FROM results ORDER BY no;
SELECT count(*) FILTER (WHERE ok) || ' dari ' || count(*) || ' lulus' AS ringkasan FROM results;
