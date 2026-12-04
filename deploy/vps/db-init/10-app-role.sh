#!/bin/sh
# Dijalankan sekali saat volume database masih kosong: membuat role aplikasi (README backend, "Menyiapkan
# lingkungan baru"). Migrasi berjalan sebagai egafood_owner; aplikasi memakai membership_app.
set -eu
psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v pw="$APP_DB_PASSWORD" <<'SQL'
CREATE ROLE membership_app LOGIN PASSWORD :'pw';
REVOKE ALL ON SCHEMA public FROM PUBLIC;
SQL
