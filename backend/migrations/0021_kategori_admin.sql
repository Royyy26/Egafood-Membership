-- 0021: V-3 (dokumen 48 §8). Member baru tidak memilih kategori; sistem mengisi CUSTOMER dengan sumber DEFAULT
-- sampai admin menetapkannya (sumber ADMIN). Data lama (SELF_DECLARED) tidak diubah.

-- +goose Up
ALTER TABLE memberships DROP CONSTRAINT memberships_category_source_check;
ALTER TABLE memberships ADD CONSTRAINT memberships_category_source_check
  CHECK (category_source IN ('SELF_DECLARED','ADMIN','DEFAULT'));

-- +goose Down
UPDATE memberships SET category_source = 'SELF_DECLARED' WHERE category_source = 'DEFAULT';
ALTER TABLE memberships DROP CONSTRAINT memberships_category_source_check;
ALTER TABLE memberships ADD CONSTRAINT memberships_category_source_check
  CHECK (category_source IN ('SELF_DECLARED','ADMIN'));
