-- 0010: perubahan skema dari kontrak API (dokumen 19 §7, butir AP-1–AP-3)
-- Disetujui Product Owner 23 Nov 2026 bersama Bagian 3.3. Menambah 2 tabel (51 → 53).

-- +goose Up

-- AP-1: purpose OTP.
-- Aplikasi tidak tahu nomor sudah terdaftar atau belum sebelum OTP benar (RG-6), jadi REGISTER dan LOGIN
-- digabung menjadi AUTH. DELETE_ACCOUNT untuk hapus akun dengan OTP (RN-3).
-- otp_request_id dikirim ke aplikasi, jadi tabel butuh public_id (ID internal tidak keluar).
ALTER TABLE otp_requests DROP CONSTRAINT otp_requests_purpose_check;
ALTER TABLE otp_requests ADD CONSTRAINT otp_requests_purpose_check
  CHECK (purpose IN ('AUTH','CHANGE_PHONE','DELETE_ACCOUNT'));
ALTER TABLE otp_requests ADD COLUMN public_id UUID NOT NULL UNIQUE;

-- AP-2: jenis notifikasi untuk pengaturan per jenis (RN-1). Kolom wajib, tanpa nilai bawaan:
-- pembuat notifikasi harus menyebut jenisnya.
ALTER TABLE notifications ADD COLUMN category TEXT NOT NULL
  CHECK (category IN ('POINTS_TRANSACTIONS','REDEMPTION','PROGRAM_INFO'));

-- AP-2: pengaturan pemberitahuan per member. Tanpa nilai bawaan: baris dibuat saat daftar dari
-- persetujuan member (program_info = marketing_opt_in, RN-2).
CREATE TABLE member_notification_preferences (
  member_user_id        BIGINT      PRIMARY KEY REFERENCES member_users(id),
  points_transactions   BOOLEAN     NOT NULL,
  redemption            BOOLEAN     NOT NULL,
  program_info          BOOLEAN     NOT NULL,
  updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TRIGGER member_notification_preferences_updated BEFORE UPDATE ON member_notification_preferences
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- AP-3: tiket unggah. Foto bukti diunggah sebelum pengajuan mapping ada, padahal
-- mapping_evidence.mapping_id wajib. Tiket menyimpan unggahan sementara; saat pengajuan dibuat,
-- tiket dipakai (consumed) dan baris mapping_evidence dibuat. Tiket tak terpakai dihapus job
-- pembersih beserta file-nya.
CREATE TABLE upload_tickets (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id             UUID        NOT NULL UNIQUE,
  purpose               TEXT        NOT NULL CHECK (purpose IN ('MAPPING_EVIDENCE')),
  owner_type            TEXT        NOT NULL CHECK (owner_type IN ('MEMBER','ADMIN')),
  owner_id              BIGINT      NOT NULL,
  object_key            TEXT        NOT NULL UNIQUE,
  content_type          TEXT        NOT NULL CHECK (content_type IN ('image/jpeg','image/png','image/webp')),
  size_bytes            INTEGER     NOT NULL CHECK (size_bytes > 0),
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at            TIMESTAMPTZ NOT NULL,
  consumed_at           TIMESTAMPTZ,
  mapping_evidence_id   BIGINT      UNIQUE REFERENCES mapping_evidence(id),
  CHECK ((consumed_at IS NULL) = (mapping_evidence_id IS NULL))
);
CREATE INDEX upload_tickets_unconsumed_idx ON upload_tickets (expires_at) WHERE consumed_at IS NULL;

-- Hak akses tabel baru (pola 0009). upload_tickets boleh dihapus (data sementara).
GRANT SELECT, INSERT, UPDATE ON member_notification_preferences TO membership_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON upload_tickets TO membership_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO membership_app;

-- +goose Down
DROP TABLE upload_tickets;
DROP TABLE member_notification_preferences;
ALTER TABLE notifications DROP COLUMN category;
ALTER TABLE otp_requests DROP COLUMN public_id;
ALTER TABLE otp_requests DROP CONSTRAINT otp_requests_purpose_check;
ALTER TABLE otp_requests ADD CONSTRAINT otp_requests_purpose_check
  CHECK (purpose IN ('REGISTER','LOGIN','CHANGE_PHONE'));
