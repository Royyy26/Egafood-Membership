-- 0025: catatan internal admin per member (dokumen 49 P-2, DP-3). Hanya terlihat admin, tidak bisa diubah atau
-- dihapus (koreksi = catatan baru), maks. 500 karakter.

-- +goose Up
CREATE TABLE member_notes (
  id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  public_id           UUID        NOT NULL UNIQUE,
  membership_id       BIGINT      NOT NULL REFERENCES memberships(id),
  body                TEXT        NOT NULL CHECK (char_length(btrim(body)) BETWEEN 1 AND 500),
  created_by_admin_id BIGINT      NOT NULL REFERENCES admin_users(id),
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX member_notes_membership_idx ON member_notes (membership_id, created_at DESC);
CREATE TRIGGER member_notes_append_only BEFORE UPDATE OR DELETE ON member_notes
  FOR EACH ROW EXECUTE FUNCTION forbid_mutation();

GRANT SELECT, INSERT ON member_notes TO membership_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO membership_app;

-- +goose Down
DROP TABLE member_notes;
