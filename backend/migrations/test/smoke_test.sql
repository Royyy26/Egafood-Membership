-- Uji asap skema 3.2: dijalankan sebagai role membership_app pada database kosong setelah 0001–0009.
-- Data uji hanya di sini (bukan di migrasi). Setiap uji negatif harus gagal dengan SQLSTATE yang diharapkan.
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

-- ---------- Data dasar (Contoh 2, Phase 1 B §B7.3) ----------
INSERT INTO admin_users (public_id, email, name, password_hash, all_databases)
VALUES ('00000000-0000-7000-8000-000000000001', 'maker@uji.local', 'Maker Uji', 'x', true),
       ('00000000-0000-7000-8000-000000000002', 'checker@uji.local', 'Checker Uji', 'x', true);
INSERT INTO accurate_accounts (public_id, auth_type, accurate_user_id)
VALUES ('00000000-0000-7000-8000-000000000010', 'OAUTH', 'u-uji');
INSERT INTO accurate_databases (public_id, accurate_account_id, accurate_db_id, alias, integration_status,
                                connection_status, point_processing_status, sync_interval_minutes)
VALUES ('00000000-0000-7000-8000-000000000020', 1, 900001, 'DB UJI A', 'ACTIVE', 'CONNECTED', 'RUNNING', 15);
INSERT INTO accurate_raw_documents (accurate_database_id, entity, accurate_id, payload, payload_hash, source)
VALUES (1, 'DELIVERY_ORDER', 5001, '{"uji":1}', sha256('r1'), 'FIXTURE');
INSERT INTO delivery_orders (public_id, accurate_database_id, accurate_do_id, do_number, trans_date,
                             accurate_customer_id, header_cash_discount, current_revision_no)
VALUES ('00000000-0000-7000-8000-000000000030', 1, 5001, 'DO-UJI-001', '2026-10-01', 7001, 300000.00, 1);
INSERT INTO delivery_order_revisions (delivery_order_id, revision_no, raw_document_id, payload_hash, change_type, accurate_customer_id)
VALUES (1, 1, 1, sha256('r1'), 'CREATED', 7001);
INSERT INTO delivery_order_lines (revision_id, line_no, accurate_item_id, quantity, unit_price, disc_percent,
                                  gross_amount, net_amount, header_disc_alloc, is_eligible, eligible_amount)
VALUES (1, 1, 8001, 500, 10000, 5, 5000000, 4750000, 211111.11, true, 4538888.89),
       (1, 2, 8002, 100, 20000, 0, 2000000, 2000000, 88888.89, false, 0);

INSERT INTO loyalty_programs (public_id, code, name, effective_from, claim_window_days, activation_basis,
                              value_source, expiry_policy)
VALUES ('00000000-0000-7000-8000-000000000040', 'PROGRAM_UJI', 'Program Uji', '2026-01-01', 90,
        'INVOICE_PAID', 'DELIVERY_ORDER', 'NONE');
INSERT INTO point_rule_versions (program_id, version_no, percentage, effective_from, created_by_admin_id)
VALUES (1, 1, 10.0000, '2026-01-01', 1);

INSERT INTO member_users (public_id, name, phone_e164, account_status)
VALUES ('00000000-0000-7000-8000-000000000050', 'Member Uji', '+6281200000001', 'VERIFIED'),
       ('00000000-0000-7000-8000-000000000051', 'Member Lain', '+6281200000002', 'VERIFIED');
INSERT INTO memberships (public_id, member_user_id, membership_number, category)
VALUES ('00000000-0000-7000-8000-000000000060', 1, 'M-UJI-1', 'CUSTOMER'),
       ('00000000-0000-7000-8000-000000000061', 2, 'M-UJI-2', 'CUSTOMER');
INSERT INTO membership_customer_mappings (public_id, membership_id, accurate_database_id, accurate_customer_id,
                                          status, match_method, linked_at)
VALUES ('00000000-0000-7000-8000-000000000070', 1, 1, 7001, 'LINKED', 'AUTO_PHONE', now());

-- Target Contoh 2: floor(4.538.888,89 × 10%) = 453.888
INSERT INTO point_accruals (public_id, delivery_order_id, program_id, accurate_database_id, membership_id, mapping_id,
                            rule_version_id, value_source, eligible_amount, target_points, posted_pending, state)
SELECT '00000000-0000-7000-8000-000000000080', 1, 1, 1, 1, 1, 1, 'DELIVERY_ORDER',
       SUM(eligible_amount), floor(SUM(eligible_amount) * 10.0000 / 100), floor(SUM(eligible_amount) * 10.0000 / 100), 'PENDING'
FROM delivery_order_lines WHERE revision_id = 1;

INSERT INTO point_balances (membership_id) VALUES (1), (2);
INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points, bucket_balance_before, bucket_balance_after,
                          source_type, point_accrual_id, accurate_database_id, delivery_order_id, idempotency_key, created_by_type)
VALUES ('00000000-0000-7000-8000-000000000090', 1, 'EARNING', 'PENDING', 453888, 0, 453888,
        'ACCRUAL', 1, 1, 1, 'ACCRUAL:1:REV:1:PENDING', 'SYSTEM');
UPDATE point_balances SET pending = 453888, lifetime_earned = 453888, version = version + 1 WHERE membership_id = 1;

INSERT INTO results
SELECT 0, 'Contoh 2: target 453.888 poin', target_points = 453888, target_points::text FROM point_accruals WHERE id = 1;

-- ---------- Uji negatif ----------
SELECT pg_temp.expect_error(1, 'L1: DO ganda per database',
  $q$INSERT INTO delivery_orders (public_id, accurate_database_id, accurate_do_id, do_number, trans_date)
     VALUES ('00000000-0000-7000-8000-0000000000a1', 1, 5001, 'X', '2026-10-01')$q$, '23505');
SELECT pg_temp.expect_error(2, 'L2: payload revisi sama',
  $q$INSERT INTO delivery_order_revisions (delivery_order_id, revision_no, payload_hash, change_type)
     VALUES (1, 2, sha256('r1'), 'UPDATED')$q$, '23505');
SELECT pg_temp.expect_error(3, 'L3: accrual ganda per DO dan program',
  $q$INSERT INTO point_accruals (public_id, delivery_order_id, program_id, accurate_database_id, value_source, state, claim_deadline)
     VALUES ('00000000-0000-7000-8000-0000000000a3', 1, 1, 1, 'DELIVERY_ORDER', 'UNCLAIMED', '2027-01-01')$q$, '23505');
SELECT pg_temp.expect_error(4, 'L4: idempotency key ledger ganda',
  $q$INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points, bucket_balance_before, bucket_balance_after,
       source_type, point_accrual_id, accurate_database_id, delivery_order_id, idempotency_key, created_by_type)
     VALUES ('00000000-0000-7000-8000-0000000000a4', 1, 'EARNING', 'PENDING', 1, 453888, 453889,
       'ACCRUAL', 1, 1, 1, 'ACCRUAL:1:REV:1:PENDING', 'SYSTEM')$q$, '23505');
SELECT pg_temp.expect_error(5, 'L7: accurate_db_id unik global',
  $q$INSERT INTO accurate_databases (public_id, accurate_account_id, accurate_db_id, alias)
     VALUES ('00000000-0000-7000-8000-0000000000a5', 1, 900001, 'DB SALINAN')$q$, '23505');
SELECT pg_temp.expect_error(6, 'Ledger tidak bisa diubah (trigger)',
  $q$UPDATE point_ledger SET points = 1 WHERE id = 1$q$, '42501');
SELECT pg_temp.expect_error(7, 'Ledger tidak bisa dihapus (hak akses)',
  $q$DELETE FROM point_ledger WHERE id = 1$q$, '42501');
SELECT pg_temp.expect_error(8, 'Audit log tidak bisa diubah',
  $q$UPDATE audit_logs SET action = 'x'$q$, '42501');
SELECT pg_temp.expect_error(9, 'Rule 16: saldo available tidak boleh negatif',
  $q$UPDATE point_balances SET available = -1 WHERE membership_id = 1$q$, '23514');
SELECT pg_temp.expect_error(10, 'Ledger: saldo sesudah = sebelum + poin',
  $q$INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points, bucket_balance_before, bucket_balance_after,
       source_type, point_accrual_id, accurate_database_id, delivery_order_id, idempotency_key, created_by_type)
     VALUES ('00000000-0000-7000-8000-0000000000aa', 1, 'ADJUSTMENT', 'PENDING', -10, 453888, 453888,
       'ACCRUAL', 1, 1, 1, 'UJI-10', 'SYSTEM')$q$, '23514');
SELECT pg_temp.expect_error(11, 'Ledger DO wajib membawa database sumber',
  $q$INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points, bucket_balance_before, bucket_balance_after,
       source_type, delivery_order_id, idempotency_key, created_by_type, created_by_id)
     VALUES ('00000000-0000-7000-8000-0000000000ab', 1, 'ADJUSTMENT', 'PENDING', -10, 453888, 453878,
       'MANUAL_ADJUSTMENT', 1, 'UJI-11', 'ADMIN', 1)$q$, '23514');
SELECT pg_temp.expect_error(12, 'Satu customer tidak boleh dimiliki dua mapping aktif',
  $q$INSERT INTO membership_customer_mappings (public_id, membership_id, accurate_database_id, accurate_customer_id, status, match_method)
     VALUES ('00000000-0000-7000-8000-0000000000ac', 2, 1, 7001, 'PENDING_VERIFICATION', 'MANUAL')$q$, '23505');
SELECT pg_temp.expect_error(13, 'Menunggu dokumen member wajib punya batas waktu',
  $q$INSERT INTO membership_customer_mappings (public_id, membership_id, accurate_database_id, accurate_customer_id, status, match_method)
     VALUES ('00000000-0000-7000-8000-0000000000ad', 2, 1, 7002, 'WAITING_MEMBER_DOCUMENT', 'MANUAL')$q$, '23514');
SELECT pg_temp.expect_error(14, 'Periode aturan poin tidak boleh tumpang tindih',
  $q$INSERT INTO point_rule_versions (program_id, version_no, percentage, effective_from, created_by_admin_id)
     VALUES (1, 2, 12.0000, '2026-06-01', 1)$q$, '23P01');
SELECT pg_temp.expect_error(15, 'Maker tidak boleh menjadi checker',
  $q$INSERT INTO approval_requests (public_id, action_type, status, payload, summary, maker_admin_id, checker_admin_id,
       idempotency_key, decided_at)
     VALUES ('00000000-0000-7000-8000-0000000000af', 'DO_POINT_ADJUSTMENT', 'EXECUTED', '{}', 'uji', 1, 1, 'k1', now())$q$, '23514');
SELECT pg_temp.expect_error(16, 'Program berlaku wajib memilih basis aktivasi (tanpa bawaan, PP-11)',
  $q$INSERT INTO loyalty_programs (public_id, code, name, status, effective_from, claim_window_days, value_source, expiry_policy)
     VALUES ('00000000-0000-7000-8000-0000000000b0', 'P2', 'P2', 'ACTIVE', '2026-01-01', 90, 'DELIVERY_ORDER', 'NONE')$q$, '23514');
SELECT pg_temp.expect_error(17, 'Tolak redemption wajib memilih kembalikan stok atau tidak (RX-4)',
  $q$WITH r AS (INSERT INTO rewards (public_id, name, required_points, stock, status)
                VALUES ('00000000-0000-7000-8000-0000000000b1', 'Reward Uji', 1000, 5, 'ACTIVE') RETURNING id)
     INSERT INTO redemptions (public_id, redemption_number, membership_id, reward_id, points_used, reward_snapshot,
       status, idempotency_key, rejected_at)
     SELECT '00000000-0000-7000-8000-0000000000b2', 'RDM-UJI-1', 1, id, 1000, '{}', 'REJECTED', 'k2', now() FROM r$q$, '23514');
SELECT pg_temp.expect_error(18, 'DB dijeda wajib punya alasan',
  $q$UPDATE accurate_databases SET point_processing_status = 'PAUSED', point_processing_pause_reason = NULL WHERE id = 1$q$, '23514');
SELECT pg_temp.expect_error(19, 'ON_HOLD wajib punya alasan (RDB-5)',
  $q$UPDATE point_accruals SET state = 'ON_HOLD' WHERE id = 1$q$, '23514');

-- Uji positif: dua pengajuan berbeda objek boleh; adjustment manual terikat DO tidak mengubah posted mesin (RD-3).
INSERT INTO approval_requests (public_id, action_type, payload, summary, entity_type, entity_id, maker_admin_id, idempotency_key)
VALUES ('00000000-0000-7000-8000-0000000000c1', 'DO_POINT_ADJUSTMENT', '{"points":-1000}', 'uji', 'delivery_order', 1, 1, 'k3');
SELECT pg_temp.expect_error(20, 'Satu pengajuan berjalan per objek dan aksi',
  $q$INSERT INTO approval_requests (public_id, action_type, payload, summary, entity_type, entity_id, maker_admin_id, idempotency_key)
     VALUES ('00000000-0000-7000-8000-0000000000c2', 'DO_POINT_ADJUSTMENT', '{}', 'uji', 'delivery_order', 1, 1, 'k4')$q$, '23505');
UPDATE approval_requests SET status = 'EXECUTED', checker_admin_id = 2, decided_at = now()
 WHERE public_id = '00000000-0000-7000-8000-0000000000c1';
INSERT INTO point_ledger (ledger_uid, membership_id, entry_type, bucket, points, bucket_balance_before, bucket_balance_after,
                          source_type, approval_request_id, accurate_database_id, delivery_order_id, idempotency_key,
                          created_by_type, created_by_id)
SELECT '00000000-0000-7000-8000-0000000000c3', 1, 'ADJUSTMENT', 'PENDING', -1000, 453888, 452888,
       'MANUAL_ADJUSTMENT', id, 1, 1, 'APPROVAL:' || id, 'ADMIN', 2
FROM approval_requests WHERE public_id = '00000000-0000-7000-8000-0000000000c1';
INSERT INTO results
SELECT 21, 'RD-3: posting mesin tetap 453.888 setelah adjustment manual',
       SUM(points) FILTER (WHERE source_type = 'ACCRUAL') = 453888
       AND SUM(points) = 452888,
       'mesin=' || SUM(points) FILTER (WHERE source_type = 'ACCRUAL') || ' total=' || SUM(points)
FROM point_ledger WHERE delivery_order_id = 1;

\pset tuples_only off
SELECT no, name, CASE WHEN ok THEN 'LULUS' ELSE 'GAGAL' END AS hasil, detail FROM results ORDER BY no;
SELECT count(*) FILTER (WHERE ok) || ' dari ' || count(*) || ' lulus' AS ringkasan FROM results;
