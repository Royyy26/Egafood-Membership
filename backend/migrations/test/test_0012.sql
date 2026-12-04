-- Uji 0012, dijalankan sebagai membership_app setelah 0001–0012, smoke_test.sql, dan test_0011.sql.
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

-- Positif: admin undangan tanpa kata sandi, undangan terbuka, role dengan public_id, sesi dengan public_id
INSERT INTO admin_users (public_id, email, name, password_hash) VALUES
  ('00000000-0000-7000-8000-0000000012a1', 'undangan@uji.local', 'Admin Undangan', NULL);
INSERT INTO admin_invitations (admin_user_id, token_hash, expires_at)
  SELECT id, sha256('token-uji-1'), now() + interval '1 day' FROM admin_users WHERE email = 'undangan@uji.local';
INSERT INTO results VALUES (1, 'I1-1: admin tanpa password_hash dan undangan terbuka diterima', true, 'ok');

INSERT INTO roles (public_id, code, name) VALUES ('00000000-0000-7000-8000-0000000012b1', 'UJI_0012', 'Uji 0012');
INSERT INTO results VALUES (2, 'I1-2: role dengan public_id diterima', true, 'ok');

SELECT pg_temp.expect_error(3, 'I1-2: role tanpa public_id ditolak',
  $q$INSERT INTO roles (code, name) VALUES ('UJI_TANPA_ID', 'x')$q$, '23502');

SELECT pg_temp.expect_error(4, 'I1-2: public_id role ganda ditolak',
  $q$INSERT INTO roles (public_id, code, name) VALUES ('00000000-0000-7000-8000-0000000012b1', 'UJI_GANDA', 'x')$q$, '23505');

SELECT pg_temp.expect_error(5, 'I1-1: dua undangan terbuka untuk admin yang sama ditolak',
  $q$INSERT INTO admin_invitations (admin_user_id, token_hash, expires_at)
     SELECT id, sha256('token-uji-2'), now() + interval '1 day' FROM admin_users WHERE email = 'undangan@uji.local'$q$, '23505');

-- Undangan lama dicabut, lalu yang baru boleh dibuat
UPDATE admin_invitations SET revoked_at = now()
  WHERE admin_user_id = (SELECT id FROM admin_users WHERE email = 'undangan@uji.local') AND revoked_at IS NULL;
INSERT INTO admin_invitations (admin_user_id, token_hash, expires_at)
  SELECT id, sha256('token-uji-3'), now() + interval '1 day' FROM admin_users WHERE email = 'undangan@uji.local';
INSERT INTO results VALUES (6, 'I1-1: undangan baru setelah yang lama dicabut diterima', true, 'ok');

SELECT pg_temp.expect_error(7, 'I1-1: hash token bukan 32 byte ditolak',
  $q$INSERT INTO admin_invitations (admin_user_id, token_hash, expires_at)
     SELECT id, '\x01'::bytea, now() + interval '1 day' FROM admin_users WHERE email = 'undangan@uji.local'$q$, '23514');

SELECT pg_temp.expect_error(8, 'I1-1: kedaluwarsa sebelum dibuat ditolak',
  $q$INSERT INTO admin_invitations (admin_user_id, token_hash, created_at, expires_at)
     SELECT id, sha256('token-uji-4'), now(), now() - interval '1 minute' FROM admin_users WHERE email = 'undangan@uji.local'$q$, '23514');

SELECT pg_temp.expect_error(9, 'I1-1: diterima sekaligus dicabut ditolak',
  $q$UPDATE admin_invitations SET accepted_at = now(), revoked_at = now() WHERE token_hash = sha256('token-uji-3')$q$, '23514');

SELECT pg_temp.expect_error(10, 'I1-1: undangan tidak bisa dihapus role aplikasi',
  $q$DELETE FROM admin_invitations$q$, '42501');

SELECT pg_temp.expect_error(11, 'I1-1: hash token ganda ditolak',
  $q$INSERT INTO admin_invitations (admin_user_id, token_hash, expires_at, accepted_at)
     SELECT id, sha256('token-uji-3'), now() + interval '1 day', now() FROM admin_users WHERE email = 'undangan@uji.local'$q$, '23505');

INSERT INTO admin_sessions (public_id, admin_user_id, refresh_token_hash, expires_at)
  SELECT '00000000-0000-7000-8000-0000000012c1', id, sha256('refresh-uji'), now() + interval '1 hour'
  FROM admin_users WHERE email = 'undangan@uji.local';
INSERT INTO results VALUES (12, 'I1-2: sesi dengan public_id diterima', true, 'ok');

SELECT pg_temp.expect_error(13, 'I1-2: sesi tanpa public_id ditolak',
  $q$INSERT INTO admin_sessions (admin_user_id, refresh_token_hash, expires_at)
     SELECT id, sha256('refresh-uji-2'), now() + interval '1 hour' FROM admin_users WHERE email = 'undangan@uji.local'$q$, '23502');

-- V-2 (0024): kolom TOTP dihapus; undangan punya tujuan INVITE/PASSWORD_RESET.
INSERT INTO results SELECT 14, 'V-2: kolom TOTP admin sudah dihapus', NOT EXISTS (SELECT 1 FROM information_schema.columns
  WHERE table_name = 'admin_users' AND column_name LIKE 'totp%'), 'ok';
SELECT pg_temp.expect_error(15, 'V-2: tujuan undangan di luar daftar ditolak',
  $q$UPDATE admin_invitations SET purpose = 'LAIN'$q$, '23514');

SELECT no, name, CASE WHEN ok THEN 'lulus' ELSE 'GAGAL' END, detail FROM results ORDER BY no;
SELECT count(*) FILTER (WHERE ok) || ' dari ' || count(*) || ' lulus' AS ringkasan FROM results;
