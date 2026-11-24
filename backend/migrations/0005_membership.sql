-- 0005: member, sesi, OTP, mapping Customer ID
-- Dasar: Phase 1 A §2.2, §2.5, §6.2 (Membership); TD-11, TD-15, TD-16, TD-24, TD-26, TD-27; RM-2–RM-4 (dokumen 13).
-- QR Member dihapus (03 §12): tidak ada kolom QR.

-- +goose Up

CREATE TABLE member_users (
  id                      BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id               UUID        NOT NULL UNIQUE,
  name                    TEXT        NOT NULL,
  phone_e164              TEXT        NOT NULL CHECK (phone_e164 ~ '^\+[1-9][0-9]{7,14}$'),
  email                   TEXT,
  account_status          TEXT        NOT NULL DEFAULT 'REGISTERED'
                          CHECK (account_status IN ('INVITED','REGISTERED','PENDING_VERIFICATION','VERIFIED',
                                                    'REJECTED','SUSPENDED','INACTIVE')),
  consent_tnc_version     TEXT,
  consent_privacy_version TEXT,
  consent_at              TIMESTAMPTZ,
  created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
  deactivated_at          TIMESTAMPTZ,
  anonymized_at           TIMESTAMPTZ                -- TD-15: PII dikosongkan, ledger tetap
);
CREATE UNIQUE INDEX member_users_phone_uq ON member_users (phone_e164) WHERE anonymized_at IS NULL;
CREATE TRIGGER member_users_updated BEFORE UPDATE ON member_users
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE SEQUENCE membership_number_seq;   -- format nomor dari konfigurasi (system_settings)

CREATE TABLE memberships (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id             UUID        NOT NULL UNIQUE,
  member_user_id        BIGINT      NOT NULL UNIQUE REFERENCES member_users(id),
  membership_number     TEXT        NOT NULL UNIQUE,
  category              TEXT        NOT NULL CHECK (category IN ('DISTRIBUTOR','AGENT','CUSTOMER')),
  category_source       TEXT        NOT NULL DEFAULT 'SELF_DECLARED'
                        CHECK (category_source IN ('SELF_DECLARED','ADMIN')),
  company_name          TEXT,
  pic_name              TEXT,
  address               TEXT,
  distribution_area     TEXT,
  joined_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
  verified_at           TIMESTAMPTZ,
  verified_by_admin_id  BIGINT      REFERENCES admin_users(id),
  updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TRIGGER memberships_updated BEFORE UPDATE ON memberships
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE member_devices (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  member_user_id        BIGINT      NOT NULL REFERENCES member_users(id),
  device_id             TEXT        NOT NULL,
  platform              TEXT        NOT NULL CHECK (platform IN ('ANDROID')),
  fcm_token             TEXT,
  app_version           TEXT,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_seen_at          TIMESTAMPTZ,
  revoked_at            TIMESTAMPTZ,
  UNIQUE (member_user_id, device_id)
);

-- Refresh token berotasi dan terikat perangkat (A §3.4). Hanya hash yang disimpan.
CREATE TABLE member_sessions (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  member_user_id        BIGINT      NOT NULL REFERENCES member_users(id),
  member_device_id      BIGINT      NOT NULL REFERENCES member_devices(id),
  refresh_token_hash    BYTEA       NOT NULL UNIQUE,
  rotated_from_id       BIGINT      REFERENCES member_sessions(id),
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at            TIMESTAMPTZ NOT NULL,
  revoked_at            TIMESTAMPTZ,
  revoke_reason         TEXT
);
CREATE INDEX member_sessions_user_idx ON member_sessions (member_user_id) WHERE revoked_at IS NULL;

-- OTP (provider: OBD-20). Kode disimpan sebagai hash.
CREATE TABLE otp_requests (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  phone_e164            TEXT        NOT NULL,
  purpose               TEXT        NOT NULL CHECK (purpose IN ('REGISTER','LOGIN','CHANGE_PHONE')),
  code_hash             BYTEA       NOT NULL,
  attempts              INTEGER     NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  max_attempts          INTEGER     NOT NULL CHECK (max_attempts > 0),
  provider              TEXT        NOT NULL,       -- mis. LOG_ONLY di dev/staging
  provider_message_id   TEXT,
  ip                    INET,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at            TIMESTAMPTZ NOT NULL,
  consumed_at           TIMESTAMPTZ
);
CREATE INDEX otp_requests_phone_idx ON otp_requests (phone_e164, created_at DESC);

-- Mapping membership ↔ customer Accurate per database (OBD-10: multi-mapping).
-- Status WAITING_MEMBER_DOCUMENT = "Menunggu dokumen member" (RM-3/RM-4, SK-5).
-- FK override_approval_id ditambahkan di 0008.
CREATE TABLE membership_customer_mappings (
  id                      BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id               UUID        NOT NULL UNIQUE,
  membership_id           BIGINT      NOT NULL REFERENCES memberships(id),
  accurate_database_id    BIGINT      NOT NULL REFERENCES accurate_databases(id),
  accurate_customer_id    BIGINT      NOT NULL,
  customer_no_snapshot    TEXT,
  status                  TEXT        NOT NULL
                          CHECK (status IN ('PENDING_VERIFICATION','WAITING_MEMBER_DOCUMENT','LINKED',
                                            'REJECTED','SUSPENDED','UNLINKED')),
  match_method            TEXT        NOT NULL CHECK (match_method IN ('AUTO_PHONE','MANUAL','ADMIN')),
  submitted_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
  document_requested_at   TIMESTAMPTZ,
  document_due_at         TIMESTAMPTZ,              -- batas dari konfigurasi (bawaan 7 hari, RM-3)
  document_request_note   TEXT,                     -- pesan admin yang dilihat member (M-09b)
  no_response             BOOLEAN     NOT NULL DEFAULT false,   -- penanda "Tidak ada balasan" (RM-3)
  verified_at             TIMESTAMPTZ,
  verified_by_admin_id    BIGINT      REFERENCES admin_users(id),
  linked_at               TIMESTAMPTZ,              -- TD-27: periode berlaku mapping
  unlinked_at             TIMESTAMPTZ,
  rejected_reason_code_id BIGINT      REFERENCES reason_codes(id),
  rejected_note           TEXT,
  override_approval_id    BIGINT,
  created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (status <> 'LINKED' OR linked_at IS NOT NULL),
  CHECK (status <> 'UNLINKED' OR unlinked_at IS NOT NULL),
  CHECK (status <> 'WAITING_MEMBER_DOCUMENT' OR (document_requested_at IS NOT NULL AND document_due_at IS NOT NULL)),
  CHECK (unlinked_at IS NULL OR linked_at IS NULL OR unlinked_at >= linked_at)
);
-- Satu customer hanya boleh dimiliki satu mapping yang sedang berjalan (A §6.2; SK-6 menambah dua status).
CREATE UNIQUE INDEX mcm_customer_active_uq ON membership_customer_mappings (accurate_database_id, accurate_customer_id)
  WHERE status IN ('PENDING_VERIFICATION','WAITING_MEMBER_DOCUMENT','LINKED','SUSPENDED');
CREATE INDEX mcm_membership_idx ON membership_customer_mappings (membership_id);
CREATE INDEX mcm_queue_idx      ON membership_customer_mappings (status, submitted_at)
  WHERE status IN ('PENDING_VERIFICATION','WAITING_MEMBER_DOCUMENT');
CREATE INDEX mcm_due_idx        ON membership_customer_mappings (document_due_at)
  WHERE status = 'WAITING_MEMBER_DOCUMENT';
CREATE TRIGGER mcm_updated BEFORE UPDATE ON membership_customer_mappings
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Bukti foto dari member atau admin. File di object storage privat (dokumen 17 §8.2).
CREATE TABLE mapping_evidence (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  mapping_id            BIGINT      NOT NULL REFERENCES membership_customer_mappings(id),
  object_key            TEXT        NOT NULL UNIQUE,
  content_type          TEXT        NOT NULL CHECK (content_type IN ('image/jpeg','image/png','image/webp')),
  size_bytes            INTEGER     NOT NULL CHECK (size_bytes > 0),
  submission_round      INTEGER     NOT NULL DEFAULT 1 CHECK (submission_round >= 1),  -- 2+ = dokumen tambahan
  uploaded_by_type      TEXT        NOT NULL CHECK (uploaded_by_type IN ('MEMBER','ADMIN')),
  uploaded_by_id        BIGINT      NOT NULL,
  uploaded_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX mapping_evidence_mapping_idx ON mapping_evidence (mapping_id);

CREATE TABLE mapping_history (
  id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  mapping_id            BIGINT      NOT NULL REFERENCES membership_customer_mappings(id),
  from_status           TEXT,
  to_status             TEXT        NOT NULL,
  actor_type            TEXT        NOT NULL CHECK (actor_type IN ('ADMIN','MEMBER','SYSTEM')),
  actor_id              BIGINT,
  note                  TEXT,
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX mapping_history_mapping_idx ON mapping_history (mapping_id, created_at);
CREATE TRIGGER mapping_history_append_only BEFORE UPDATE OR DELETE ON mapping_history
  FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

-- Relasi distributor–agen untuk laporan (OBD-07: satu distributor aktif per agen, [ASUMSI]).
CREATE TABLE distributor_agent_relations (
  id                        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  distributor_membership_id BIGINT      REFERENCES memberships(id),
  distributor_name_text     TEXT,          -- teks bebas dari member, direview admin
  agent_membership_id       BIGINT      NOT NULL REFERENCES memberships(id),
  effective_from            DATE        NOT NULL,
  effective_to              DATE,
  created_by_admin_id       BIGINT      REFERENCES admin_users(id),
  created_at                TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (distributor_membership_id IS NOT NULL OR distributor_name_text IS NOT NULL),
  CHECK (effective_to IS NULL OR effective_to >= effective_from)
);
CREATE UNIQUE INDEX dar_agent_active_uq ON distributor_agent_relations (agent_membership_id) WHERE effective_to IS NULL;
