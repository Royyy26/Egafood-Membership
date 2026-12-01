-- 0019: snapshot review pemenang leaderboard poin tahunan.

-- +goose Up
CREATE INDEX point_ledger_leaderboard_year_idx ON point_ledger (created_at, membership_id)
  WHERE source_type IN ('ACCRUAL', 'BONUS')
    AND entry_type IN ('EARNING', 'BONUS', 'ADJUSTMENT', 'REVERSAL');

INSERT INTO permissions (code, description) VALUES
  ('leaderboard:view', 'Lihat peringkat poin tahunan'),
  ('leaderboard:review', 'Konfirmasi pemenang peringkat poin tahunan')
ON CONFLICT (code) DO UPDATE SET description = EXCLUDED.description;

-- Hanya Super Admin yang mendapat izin review global dari template. Izin membaca juga diperlukan
-- untuk menampilkan daftar kandidat yang menjadi dasar konfirmasi.
INSERT INTO role_permissions (role_id, permission_code)
SELECT r.id, p.code FROM roles r
CROSS JOIN permissions p
WHERE r.code = 'SUPER_ADMIN' AND p.code IN ('leaderboard:view', 'leaderboard:review')
ON CONFLICT DO NOTHING;

CREATE TABLE leaderboard_year_reviews (
  year               INTEGER PRIMARY KEY CHECK (year BETWEEN 2000 AND 9998),
  winners            JSONB       NOT NULL CHECK (jsonb_typeof(winners) = 'array' AND jsonb_array_length(winners) = 5),
  note               TEXT        NOT NULL CHECK (length(btrim(note)) BETWEEN 5 AND 500),
  idempotency_key    TEXT        NOT NULL UNIQUE,
  reviewed_by_admin_id BIGINT    NOT NULL REFERENCES admin_users(id),
  reviewed_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

GRANT SELECT, INSERT ON leaderboard_year_reviews TO membership_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO membership_app;

-- +goose Down
DROP TABLE leaderboard_year_reviews;
DROP INDEX point_ledger_leaderboard_year_idx;
DELETE FROM role_permissions WHERE permission_code IN ('leaderboard:view', 'leaderboard:review');
DELETE FROM permissions WHERE code IN ('leaderboard:view', 'leaderboard:review');
