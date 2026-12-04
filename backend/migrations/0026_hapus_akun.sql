-- 0026: hapus akun member (dokumen 49 P-4, HA-2/HA-4; TD-15, OBD-38).
-- Poin siap ditukar yang hangus dicatat sebagai FORFEITURE (sumber ACCOUNT_DELETION), terpisah dari kedaluwarsa.
-- Akun yang dianonimkan boleh tanpa nomor HP (dikosongkan); akun aktif tetap wajib E.164.

-- +goose Up
ALTER TABLE point_ledger DROP CONSTRAINT point_ledger_entry_type_check;
ALTER TABLE point_ledger ADD CONSTRAINT point_ledger_entry_type_check
  CHECK (entry_type IN ('EARNING','ACTIVATION','DEACTIVATION','REDEMPTION','REDEMPTION_REVERSAL',
                        'BONUS','ADJUSTMENT','REVERSAL','EXPIRATION','DEBT_RECORDED','DEBT_OFFSET','FORFEITURE'));
ALTER TABLE point_ledger DROP CONSTRAINT point_ledger_source_type_check;
ALTER TABLE point_ledger ADD CONSTRAINT point_ledger_source_type_check
  CHECK (source_type IN ('ACCRUAL','REDEMPTION','MANUAL_ADJUSTMENT','EXPIRY','BONUS','ACCOUNT_DELETION'));
ALTER TABLE point_ledger ADD CONSTRAINT point_ledger_forfeiture_check
  CHECK ((entry_type = 'FORFEITURE') = (source_type = 'ACCOUNT_DELETION'));

ALTER TABLE member_users DROP CONSTRAINT member_users_phone_e164_check;
ALTER TABLE member_users ADD CONSTRAINT member_users_phone_e164_check
  CHECK (phone_e164 ~ '^\+[1-9][0-9]{7,14}$' OR (anonymized_at IS NOT NULL AND phone_e164 = ''));

-- +goose Down
ALTER TABLE member_users DROP CONSTRAINT member_users_phone_e164_check;
ALTER TABLE member_users ADD CONSTRAINT member_users_phone_e164_check CHECK (phone_e164 ~ '^\+[1-9][0-9]{7,14}$');
ALTER TABLE point_ledger DROP CONSTRAINT point_ledger_forfeiture_check;
ALTER TABLE point_ledger DROP CONSTRAINT point_ledger_source_type_check;
ALTER TABLE point_ledger ADD CONSTRAINT point_ledger_source_type_check
  CHECK (source_type IN ('ACCRUAL','REDEMPTION','MANUAL_ADJUSTMENT','EXPIRY','BONUS'));
ALTER TABLE point_ledger DROP CONSTRAINT point_ledger_entry_type_check;
ALTER TABLE point_ledger ADD CONSTRAINT point_ledger_entry_type_check
  CHECK (entry_type IN ('EARNING','ACTIVATION','DEACTIVATION','REDEMPTION','REDEMPTION_REVERSAL',
                        'BONUS','ADJUSTMENT','REVERSAL','EXPIRATION','DEBT_RECORDED','DEBT_OFFSET'));
