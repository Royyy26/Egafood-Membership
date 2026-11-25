-- Uji 0015, dijalankan sebagai membership_app setelah 0001–0015, smoke_test.sql, dan test_0011–test_0014.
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

-- SK-3, PP-11: program draf tanpa keputusan bisnis.
INSERT INTO loyalty_programs (public_id, code, name, effective_from)
VALUES ('00000000-0000-7000-8000-000000001501', 'DRAF_UJI_0015', 'Draf Uji', '2027-01-01');
INSERT INTO results VALUES (1, 'PP-11: program DRAFT tanpa kolom keputusan bisnis diterima', true, 'ok');

SELECT pg_temp.expect_error(2, 'PP-11: program draf tidak bisa diberlakukan selama kolom keputusan kosong',
  $q$UPDATE loyalty_programs SET status = 'ACTIVE' WHERE code = 'DRAF_UJI_0015'$q$, '23514');

UPDATE loyalty_programs SET status = 'ACTIVE', activation_basis = 'INVOICE_ISSUED', value_source = 'DELIVERY_ORDER',
  claim_window_days = 30, expiry_policy = 'NONE' WHERE code = 'DRAF_UJI_0015';
INSERT INTO results VALUES (3, 'PP-11: program diberlakukan setelah semua kolom keputusan diisi', true, 'ok');

SELECT pg_temp.expect_error(4, 'PP-11: kolom keputusan program berlaku tidak bisa dikosongkan',
  $q$UPDATE loyalty_programs SET value_source = NULL WHERE code = 'DRAF_UJI_0015'$q$, '23514');

-- PP-1: versi aturan.
SELECT pg_temp.expect_error(5, 'A-19: versi aturan tanpa version_no ditolak',
  $q$INSERT INTO point_rule_versions (program_id, percentage, effective_from, created_by_admin_id)
     SELECT id, 10, '2027-01-01', 1 FROM loyalty_programs WHERE code = 'DRAF_UJI_0015'$q$, '23502');

SELECT pg_temp.expect_error(6, 'A-19: alasan versi di bawah 5 karakter ditolak',
  $q$INSERT INTO point_rule_versions (program_id, version_no, percentage, effective_from, created_by_admin_id, change_reason)
     SELECT id, 1, 10, '2027-01-01', 1, 'ok' FROM loyalty_programs WHERE code = 'DRAF_UJI_0015'$q$, '23514');

INSERT INTO point_rule_versions (program_id, version_no, percentage, effective_from, created_by_admin_id, change_reason)
SELECT id, 1, 10, '2027-01-01', 1, 'versi pertama' FROM loyalty_programs WHERE code = 'DRAF_UJI_0015';
INSERT INTO results VALUES (7, 'A-19: versi aturan dengan version_no dan alasan diterima', true, 'ok');

SELECT (SELECT version_no FROM point_rule_versions WHERE program_id = 1 ORDER BY id LIMIT 1) = 1 AS ok \gset
INSERT INTO results VALUES (8, 'A-19: versi aturan lama mendapat version_no 1', :'ok'::boolean, 'program uji smoke');

-- PP-7: pengecualian diakhiri.
INSERT INTO excluded_customers (accurate_database_id, accurate_customer_id, reason, created_by_admin_id, effective_from)
VALUES (1, 7150, 'customer internal', 1, '2027-01-01');
SELECT pg_temp.expect_error(9, 'PP-7: mengakhiri pengecualian tanpa admin ditolak',
  $q$UPDATE excluded_customers SET effective_to = '2027-02-01', end_reason = 'tidak internal lagi'
     WHERE accurate_customer_id = 7150$q$, '23514');
UPDATE excluded_customers SET effective_to = '2027-02-01', end_reason = 'tidak internal lagi', ended_by_admin_id = 1
  WHERE accurate_customer_id = 7150;
INSERT INTO results VALUES (10, 'PP-7: pengecualian diakhiri dengan alasan dan admin diterima', true, 'ok');

SELECT pg_temp.expect_error(11, 'MP-7: produk program tidak bisa dihapus',
  $q$DELETE FROM eligible_products$q$, '42501');

-- PP-5, PP-9: jenis approval baru.
INSERT INTO approval_requests (public_id, action_type, payload, summary, entity_type, entity_id, maker_admin_id, idempotency_key)
VALUES ('00000000-0000-7000-8000-0000000015a1', 'PROGRAM_CHANGE', '{}', 'uji', 'loyalty_program', 1, 1, 'k-0015a'),
       ('00000000-0000-7000-8000-0000000015a2', 'ELIGIBLE_PRODUCTS_CHANGE', '{}', 'uji', 'accurate_database', 1, 1, 'k-0015b');
INSERT INTO results VALUES (12, 'PP-5, PP-9: approval PROGRAM_CHANGE dan ELIGIBLE_PRODUCTS_CHANGE diterima', true, 'ok');

-- AP-5, AP-6.
SELECT pg_temp.expect_error(13, 'AP-6: pengajuan CANCELLED tanpa cancelled_by ditolak',
  $q$UPDATE approval_requests SET status = 'CANCELLED', decided_at = now() WHERE idempotency_key = 'k-0015a'$q$, '23514');

UPDATE approval_requests SET status = 'CANCELLED', decided_at = now(), cancelled_by = 'SYSTEM',
  cancel_reason = 'Lewat tanggal berlaku', decision_diff = '[]' WHERE idempotency_key = 'k-0015a';
INSERT INTO results VALUES (14, 'AP-5, AP-6: pembatalan sistem dengan alasan dan salinan perbandingan diterima', true, 'ok');

SELECT pg_temp.expect_error(15, 'AP-6: cancelled_by di luar MAKER/SYSTEM ditolak',
  $q$UPDATE approval_requests SET cancelled_by = 'ADMIN' WHERE idempotency_key = 'k-0015a'$q$, '23514');

SELECT pg_temp.expect_error(16, 'AP-6: pengajuan menunggu tidak boleh punya cancelled_by',
  $q$UPDATE approval_requests SET cancelled_by = 'MAKER' WHERE idempotency_key = 'k-0015b'$q$, '23514');

SELECT pg_temp.expect_error(17, 'AP-5: salinan perbandingan harus array',
  $q$UPDATE approval_requests SET decision_diff = '{}' WHERE idempotency_key = 'k-0015a'$q$, '23514');

SELECT no, name, CASE WHEN ok THEN 'lulus' ELSE 'GAGAL' END, detail FROM results ORDER BY no;
SELECT count(*) FILTER (WHERE ok) || ' dari ' || count(*) || ' lulus' AS ringkasan FROM results;
