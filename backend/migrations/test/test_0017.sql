-- Uji 0017, dijalankan sebagai membership_app setelah 0001–0017, smoke_test.sql, dan test_0011–test_0016.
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

-- I4a-2: kanal kirim OTP wajib diisi aplikasi (tanpa nilai bawaan) dan hanya PRIMARY atau SMS.
SELECT pg_temp.expect_error(1, 'I4a-2: kanal OTP wajib diisi',
  $q$INSERT INTO otp_requests (public_id, phone_e164, purpose, code_hash, max_attempts, provider, expires_at)
     VALUES (gen_random_uuid(), '+6281200017001', 'AUTH', '\x01', 3, 'UJI', now() + interval '5 minutes')$q$, '23502');

SELECT pg_temp.expect_error(2, 'I4a-2: kanal OTP di luar daftar ditolak',
  $q$INSERT INTO otp_requests (public_id, phone_e164, purpose, code_hash, max_attempts, provider, expires_at, channel)
     VALUES (gen_random_uuid(), '+6281200017001', 'AUTH', '\x01', 3, 'UJI', now() + interval '5 minutes', 'EMAIL')$q$, '23514');

INSERT INTO otp_requests (public_id, phone_e164, purpose, code_hash, max_attempts, provider, expires_at, channel)
VALUES ('00000000-0000-4000-8000-000000017001', '+6281200017001', 'AUTH', '\x01', 3, 'UJI', now() + interval '5 minutes', 'SMS');
INSERT INTO results VALUES (3, 'I4a-2: OTP lewat SMS diterima', true, 'ok');

-- otp_token hanya bisa terpakai setelah kode benar (consumed_at).
SELECT pg_temp.expect_error(4, 'I4a-2: token terpakai sebelum kode benar ditolak',
  $q$UPDATE otp_requests SET token_used_at = now() WHERE public_id = '00000000-0000-4000-8000-000000017001'$q$, '23514');

UPDATE otp_requests SET consumed_at = now(), token_used_at = now() WHERE public_id = '00000000-0000-4000-8000-000000017001';
INSERT INTO results VALUES (5, 'I4a-2: token terpakai setelah kode benar diterima', true, 'ok');

UPDATE otp_requests SET locked_until = now() + interval '15 minutes' WHERE public_id = '00000000-0000-4000-8000-000000017001';
SELECT EXISTS (SELECT 1 FROM otp_requests WHERE phone_e164 = '+6281200017001' AND locked_until > now()) AS ok \gset
INSERT INTO results VALUES (6, 'RG-8: kunci OTP per nomor tersimpan', :'ok'::boolean, 'locked_until');

SELECT no, name, CASE WHEN ok THEN 'lulus' ELSE 'GAGAL' END, detail FROM results ORDER BY no;
SELECT count(*) FILTER (WHERE ok) || ' dari ' || count(*) || ' lulus' AS ringkasan FROM results;
