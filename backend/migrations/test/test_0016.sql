-- Uji 0016, dijalankan sebagai membership_app setelah 0001–0016, smoke_test.sql, dan test_0011–test_0015.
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

-- I3b2-9: pengecualian Terjadwal dibatalkan menjadi periode kosong.
INSERT INTO excluded_customers (accurate_database_id, accurate_customer_id, reason, created_by_admin_id, effective_from)
VALUES (1, 7160, 'salah pilih customer', 1, '2027-03-01');

SELECT pg_temp.expect_error(1, 'I3b2-9: pembatalan tanpa alasan dan admin ditolak',
  $q$UPDATE excluded_customers SET effective_to = effective_from WHERE accurate_customer_id = 7160$q$, '23514');

UPDATE excluded_customers SET effective_to = effective_from, end_reason = 'salah pilih customer', ended_by_admin_id = 1
  WHERE accurate_customer_id = 7160;
INSERT INTO results VALUES (2, 'I3b2-9: pembatalan dengan alasan dan admin diterima', true, 'ok');

SELECT pg_temp.expect_error(3, 'MP-7: tanggal akhir sebelum tanggal mulai tetap ditolak',
  $q$INSERT INTO excluded_customers (accurate_database_id, accurate_customer_id, reason, created_by_admin_id, effective_from, effective_to)
     VALUES (1, 7161, 'uji periode', 1, '2027-03-02', '2027-03-01')$q$, '23514');

SELECT NOT EXISTS (SELECT 1 FROM excluded_customers WHERE accurate_customer_id = 7160
  AND effective_from <= '2027-03-01' AND (effective_to IS NULL OR effective_to > '2027-03-01')) AS ok \gset
INSERT INTO results VALUES (4, 'I3b2-9: pengecualian yang dibatalkan tidak berlaku pada tanggal mulainya', :'ok'::boolean, 'kueri V5');

INSERT INTO excluded_customers (accurate_database_id, accurate_customer_id, reason, created_by_admin_id, effective_from)
VALUES (1, 7160, 'customer internal', 1, '2027-03-01');
INSERT INTO results VALUES (5, 'I3b2-9: customer bisa dikecualikan lagi pada periode yang dibatalkan', true, 'ok');

SELECT pg_temp.expect_error(6, 'MP-7: pengecualian yang dibatalkan tidak bisa dihapus',
  $q$DELETE FROM excluded_customers WHERE accurate_customer_id = 7160$q$, '42501');

SELECT no, name, CASE WHEN ok THEN 'lulus' ELSE 'GAGAL' END, detail FROM results ORDER BY no;
SELECT count(*) FILTER (WHERE ok) || ' dari ' || count(*) || ' lulus' AS ringkasan FROM results;
