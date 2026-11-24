-- 0009: hak akses role aplikasi
-- Dasar: Phase 1 A §6.2 (ledger: role aplikasi hanya INSERT, SELECT), dokumen 17 §8.2.
-- Role dibuat saat provisioning lingkungan (bukan oleh migrasi), nama dari konfigurasi; di sini 'membership_app'.
-- Migrasi dijalankan oleh role pemilik skema yang terpisah dari role aplikasi.

-- +goose Up

-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'membership_app') THEN
    RAISE EXCEPTION 'role membership_app belum dibuat; buat saat provisioning sebelum migrasi';
  END IF;
END;
$$;
-- +goose StatementEnd

GRANT USAGE ON SCHEMA public TO membership_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO membership_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO membership_app;

-- Tabel append-only: hanya INSERT dan SELECT (lapis kedua selain trigger).
REVOKE UPDATE, DELETE, TRUNCATE ON
  point_ledger, audit_logs, mapping_history, redemption_status_history,
  reward_stock_movements, point_lot_consumptions, accurate_raw_documents, delivery_order_revisions
FROM membership_app;

-- Data transaksi dan keuangan tidak pernah dihapus (A §6.1).
REVOKE DELETE, TRUNCATE ON
  delivery_orders, delivery_order_lines, sales_invoices, sales_returns,
  point_accruals, point_balances, point_lots, redemptions, approval_requests,
  member_users, memberships, membership_customer_mappings
FROM membership_app;
