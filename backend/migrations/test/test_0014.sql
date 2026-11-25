-- Uji 0014, dijalankan sebagai membership_app setelah 0001–0014, smoke_test.sql, dan test_0011–test_0013.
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

-- DO uji dari smoke_test.sql (id 1, DO-UJI-001).
SELECT pg_temp.expect_error(1, 'A-15: DO masuk Perlu ditinjau tanpa review_since ditolak',
  $q$UPDATE delivery_orders SET processing_status = 'NEEDS_REVIEW', review_reason = 'INCOMPLETE_DATA',
     review_since = NULL WHERE id = 1$q$, '23514');

UPDATE delivery_orders SET processing_status = 'NEEDS_REVIEW', review_reason = 'INCOMPLETE_DATA', review_since = now()
  WHERE id = 1;
INSERT INTO results VALUES (2, 'A-15: DO Perlu ditinjau dengan review_since diterima', true, 'ok');

SELECT pg_temp.expect_error(3, 'RV-2: DO diabaikan tanpa alasan ditolak',
  $q$UPDATE delivery_orders SET processing_status = 'IGNORED', ignored_at = now() WHERE id = 1$q$, '23514');

SELECT pg_temp.expect_error(4, 'RV-2: alasan abaikan di bawah 5 karakter ditolak',
  $q$UPDATE delivery_orders SET processing_status = 'IGNORED', ignored_at = now(), ignore_reason = 'ok',
     ignored_by_admin_id = 1 WHERE id = 1$q$, '23514');

UPDATE delivery_orders SET processing_status = 'IGNORED', ignored_at = now(), ignore_reason = 'data uji internal',
  ignored_by_admin_id = 1, review_resolved_at = now(), review_resolved_reason = review_reason WHERE id = 1;
INSERT INTO results VALUES (5, 'RV-2: DO diabaikan dengan alasan dan admin diterima', true, 'ok');

SELECT pg_temp.expect_error(6, 'RV-2: DO kembali OK tanpa mengosongkan data abaikan ditolak',
  $q$UPDATE delivery_orders SET processing_status = 'OK' WHERE id = 1$q$, '23514');

UPDATE delivery_orders SET processing_status = 'OK', ignored_at = NULL, ignore_reason = NULL, ignored_by_admin_id = NULL
  WHERE id = 1;
INSERT INTO results VALUES (7, 'RV-2: DO dikembalikan ke OK diterima', true, 'ok');

-- Retur tanpa referensi DO.
INSERT INTO sales_returns (accurate_database_id, accurate_return_id, return_number, trans_date, accurate_customer_id,
                           review_status, review_since)
VALUES (1, 6014, 'RT-UJI-0014', '2026-10-05', 7001, 'PENDING_REVIEW', now());
INSERT INTO results VALUES (8, 'RV-3: retur PENDING_REVIEW dengan review_since diterima', true, 'ok');

SELECT pg_temp.expect_error(9, 'RV-3: retur PENDING_REVIEW tanpa review_since ditolak',
  $q$INSERT INTO sales_returns (accurate_database_id, accurate_return_id, return_number, trans_date, review_status)
     VALUES (1, 6015, 'RT-UJI-0015', '2026-10-05', 'PENDING_REVIEW')$q$, '23514');

SELECT pg_temp.expect_error(10, 'RV-3: retur REVIEWED tanpa reviewed_at ditolak',
  $q$UPDATE sales_returns SET review_status = 'REVIEWED', review_since = NULL WHERE accurate_return_id = 6014$q$, '23514');

SELECT pg_temp.expect_error(11, 'RV-3: penautan ke DO yang tidak ada ditolak',
  $q$UPDATE sales_returns SET linked_delivery_order_id = 999999 WHERE accurate_return_id = 6014$q$, '23503');

UPDATE sales_returns SET linked_delivery_order_id = 1, review_status = 'REVIEWED', reviewed_at = now(),
  reviewed_by_admin_id = 1, review_note = 'retur dari DO-UJI-001', review_since = NULL WHERE accurate_return_id = 6014;
INSERT INTO results VALUES (12, 'RV-3: retur ditautkan admin dan REVIEWED diterima', true, 'ok');

UPDATE sales_returns SET review_status = 'IGNORED' WHERE accurate_return_id = 6014;
INSERT INTO results VALUES (13, 'A-15.3: status retur IGNORED diterima', true, 'ok');

SELECT pg_temp.expect_error(14, 'A-15.3: catatan tinjau di bawah 5 karakter ditolak',
  $q$UPDATE sales_returns SET review_note = 'ok' WHERE accurate_return_id = 6014$q$, '23514');

SELECT pg_temp.expect_error(15, 'Status retur di luar daftar ditolak',
  $q$UPDATE sales_returns SET review_status = 'LINKED' WHERE accurate_return_id = 6014$q$, '23514');

INSERT INTO approval_requests (public_id, action_type, payload, summary, entity_type, entity_id, maker_admin_id, idempotency_key)
VALUES ('00000000-0000-7000-8000-0000000014a1', 'DO_REVIEW_IGNORE', '{}', 'uji', 'delivery_order', 1, 1, 'k-0014a'),
       ('00000000-0000-7000-8000-0000000014a2', 'RETURN_LINK', '{}', 'uji', 'sales_return', 1, 1, 'k-0014b');
INSERT INTO results VALUES (16, 'RV-2, RV-3: approval DO_REVIEW_IGNORE dan RETURN_LINK diterima', true, 'ok');

SELECT pg_temp.expect_error(17, 'RV-2: pengajuan DO_REVIEW_IGNORE kedua yang aktif untuk DO yang sama ditolak',
  $q$INSERT INTO approval_requests (public_id, action_type, payload, summary, entity_type, entity_id, maker_admin_id,
     idempotency_key) VALUES ('00000000-0000-7000-8000-0000000014a3', 'DO_REVIEW_IGNORE', '{}', 'uji', 'delivery_order',
     1, 1, 'k-0014c')$q$, '23505');

SELECT no, name, CASE WHEN ok THEN 'lulus' ELSE 'GAGAL' END, detail FROM results ORDER BY no;
SELECT count(*) FILTER (WHERE ok) || ' dari ' || count(*) || ' lulus' AS ringkasan FROM results;
