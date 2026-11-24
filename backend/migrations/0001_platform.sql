-- Egafood Membership & Rewards — Bagian 3.2 (skema database)
-- 0001: ekstensi dan fungsi bersama
-- Konvensi: Phase 1 A §6.1. ID internal BIGINT identity; public_id UUIDv7 dibuat aplikasi (TD-22, SK-7).

-- +goose Up

-- Untuk exclusion constraint periode (aturan poin, produk program).
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- Menolak UPDATE/DELETE/TRUNCATE pada tabel append-only (ledger, audit, riwayat).
-- +goose StatementBegin
CREATE FUNCTION forbid_mutation() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'tabel % bersifat append-only: % tidak diizinkan', TG_TABLE_NAME, TG_OP
    USING ERRCODE = 'insufficient_privilege';
END;
$$;
-- +goose StatementEnd

-- Mengisi updated_at otomatis.
-- +goose StatementBegin
CREATE FUNCTION set_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at := now();
  RETURN NEW;
END;
$$;
-- +goose StatementEnd
