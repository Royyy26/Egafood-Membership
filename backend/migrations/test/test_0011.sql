-- Uji 0011, dijalankan sebagai membership_app setelah 0001–0011 dan smoke_test.sql (memakai datanya).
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

-- Positif: kunci ledger format baru dan nomor evaluasi
UPDATE point_accruals SET evaluation_no = 1 WHERE id = 1;
INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points, bucket_balance_before, bucket_balance_after,
                          source_type, point_accrual_id, accurate_database_id, delivery_order_id, idempotency_key, created_by_type)
VALUES ('00000000-0000-7000-8000-0000000001a0', 1, 'ADJUSTMENT', 'PENDING', -45388, 452888, 407500,
        'ACCRUAL', 1, 1, 1, 'ACCRUAL:1:E2:1', 'SYSTEM');
INSERT INTO results VALUES (1, 'Kunci ACCRUAL:{id}:E{n}:{seq} diterima', true, 'ok');

SELECT pg_temp.expect_error(2, 'L4: kunci evaluasi yang sama ditolak',
  $q$INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points, bucket_balance_before, bucket_balance_after,
       source_type, point_accrual_id, accurate_database_id, delivery_order_id, idempotency_key, created_by_type)
     VALUES ('00000000-0000-7000-8000-0000000001a1', 1, 'ADJUSTMENT', 'PENDING', -1, 407500, 407499,
       'ACCRUAL', 1, 1, 1, 'ACCRUAL:1:E2:1', 'SYSTEM')$q$, '23505');
SELECT pg_temp.expect_error(3, 'Counter posted_available tidak boleh negatif',
  $q$UPDATE point_accruals SET posted_available = -1 WHERE id = 1$q$, '23514');
SELECT pg_temp.expect_error(4, 'posted_absorbed tidak boleh negatif',
  $q$UPDATE point_accruals SET posted_absorbed = -1 WHERE id = 1$q$, '23514');
SELECT pg_temp.expect_error(5, 'Validasi manual wajib mencatat admin',
  $q$UPDATE point_accruals SET manually_validated_at = now() WHERE id = 1$q$, '23514');
UPDATE point_accruals SET manually_validated_at = now(), manually_validated_by_admin_id = 2 WHERE id = 1;
INSERT INTO results VALUES (6, 'Validasi manual dengan admin diterima', true, 'ok');

UPDATE delivery_orders SET last_evaluation = '{"program_id":1,"checks":[{"code":"V1","ok":true}],"target":408500}',
                           last_evaluated_at = now() WHERE id = 1;
INSERT INTO results VALUES (7, 'Hasil evaluasi tersimpan di DO', true, 'ok');
SELECT pg_temp.expect_error(8, 'last_evaluation harus objek JSON',
  $q$UPDATE delivery_orders SET last_evaluation = '[1,2]' WHERE id = 1$q$, '23514');

-- Customer dikecualikan berperiode
INSERT INTO excluded_customers (accurate_database_id, accurate_customer_id, reason, created_by_admin_id, effective_from, effective_to)
VALUES (1, 7999, 'Antar perusahaan grup', 1, '2026-01-01', '2026-07-01');
INSERT INTO excluded_customers (accurate_database_id, accurate_customer_id, reason, created_by_admin_id, effective_from)
VALUES (1, 7999, 'Antar perusahaan grup', 1, '2026-09-01');
INSERT INTO results VALUES (9, 'Dua periode tanpa tumpang tindih diterima', true, 'ok');
SELECT pg_temp.expect_error(10, 'Periode pengecualian tumpang tindih ditolak',
  $q$INSERT INTO excluded_customers (accurate_database_id, accurate_customer_id, reason, created_by_admin_id, effective_from)
     VALUES (1, 7999, 'x', 1, '2026-06-01')$q$, '23P01');
SELECT pg_temp.expect_error(11, 'Tanggal mulai pengecualian wajib',
  $q$INSERT INTO excluded_customers (accurate_database_id, accurate_customer_id, reason, created_by_admin_id)
     VALUES (1, 7998, 'x', 1)$q$, '23502');
SELECT pg_temp.expect_error(12, 'Pengecualian tidak bisa dihapus (diakhiri lewat effective_to)',
  $q$DELETE FROM excluded_customers WHERE accurate_customer_id = 7999$q$, '42501');
INSERT INTO eligible_products (program_id, accurate_database_id, accurate_item_id, effective_from, created_by_admin_id)
VALUES (1, 1, 8001, '2026-01-01', 1);
SELECT pg_temp.expect_error(13, 'Produk program tidak bisa dihapus',
  $q$DELETE FROM eligible_products WHERE accurate_item_id = 8001$q$, '42501');
UPDATE eligible_products SET effective_to = '2027-01-01' WHERE accurate_item_id = 8001;
INSERT INTO results VALUES (14, 'Produk program diakhiri lewat effective_to', true, 'ok');

\pset tuples_only off
SELECT no, name, CASE WHEN ok THEN 'LULUS' ELSE 'GAGAL' END AS hasil, detail FROM results ORDER BY no;
SELECT count(*) FILTER (WHERE ok) || ' dari ' || count(*) || ' lulus' AS ringkasan FROM results;
