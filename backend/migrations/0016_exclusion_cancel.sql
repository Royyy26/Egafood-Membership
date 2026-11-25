-- 0016: pengecualian customer berstatus Terjadwal boleh dibatalkan (I3b2-9, dokumen 32 §10, disetujui 25 Nov 2026).
-- Pembatalan = periode kosong (effective_to = effective_from) dengan alasan dan admin. Baris tidak dihapus (MP-7),
-- dan periode kosong tidak pernah cocok dengan tanggal mana pun, jadi mesin poin (V5), tanda excluded_now, dan
-- larangan periode bertumpang tidak berubah.

-- +goose Up
ALTER TABLE excluded_customers
  DROP CONSTRAINT excluded_customers_period,
  ADD CONSTRAINT excluded_customers_period CHECK (effective_to IS NULL OR effective_to >= effective_from),
  ADD CONSTRAINT excluded_customers_cancel CHECK (effective_to IS DISTINCT FROM effective_from OR end_reason IS NOT NULL);

-- +goose Down
-- Pembatalan yang sudah tercatat tidak bisa diwakili skema lama; turun versi ditolak agar riwayat tidak hilang.
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM excluded_customers WHERE effective_to = effective_from) THEN
    RAISE EXCEPTION 'ada pengecualian yang dibatalkan; 0016 tidak bisa diturunkan tanpa kehilangan riwayat';
  END IF;
END;
$$;
-- +goose StatementEnd
ALTER TABLE excluded_customers
  DROP CONSTRAINT excluded_customers_cancel,
  DROP CONSTRAINT excluded_customers_period,
  ADD CONSTRAINT excluded_customers_period CHECK (effective_to IS NULL OR effective_to > effective_from);
