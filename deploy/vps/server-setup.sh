#!/bin/sh
# Persiapan server sekali jalan, aman diulang (dokumen 50 §8). Dijalankan oleh deploy.sh sebagai root di VPS.
# Hanya membuat milik aplikasi ini: user `membership`, folder sendiri, role dan database `egafood_membership`.
# Aplikasi lain, database lain, situs nginx lain, dan firewall tidak disentuh.
# Kata sandi database dibaca dari /etc/egafood-membership/db.env (root saja) dan dikirim ke psql lewat stdin,
# bukan argumen, agar tidak terlihat di daftar proses.
set -eu

id membership >/dev/null 2>&1 || useradd --system --home-dir /opt/egafood-membership --no-create-home \
  --shell /usr/sbin/nologin membership

install -d -o root -g root -m 755 /opt/egafood-membership /opt/egafood-membership/bin \
  /opt/egafood-membership/fixtures /opt/egafood-membership/member-web
install -d -o membership -g membership -m 755 /opt/egafood-membership/admin
install -d -o membership -g membership -m 750 /var/lib/egafood-membership /var/lib/egafood-membership/blob
install -d -o root -g membership -m 750 /etc/egafood-membership
install -d -o root -g root -m 700 /var/backups/egafood-membership

. /etc/egafood-membership/db.env
{
  printf '\\set owner_pw %s\n\\set app_pw %s\n' "$DB_OWNER_PASSWORD" "$DB_APP_PASSWORD"
  cat <<'SQL'
\set ON_ERROR_STOP on
SELECT 'CREATE ROLE membership_owner LOGIN' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'membership_owner') \gexec
SELECT 'CREATE ROLE membership_app LOGIN' WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'membership_app') \gexec
SELECT format('ALTER ROLE membership_owner PASSWORD %L', :'owner_pw') \gexec
SELECT format('ALTER ROLE membership_app PASSWORD %L', :'app_pw') \gexec
SELECT 'CREATE DATABASE egafood_membership OWNER membership_owner'
  WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'egafood_membership') \gexec
REVOKE ALL ON DATABASE egafood_membership FROM PUBLIC;
GRANT CONNECT, TEMPORARY ON DATABASE egafood_membership TO membership_app;
\c egafood_membership
ALTER SCHEMA public OWNER TO membership_owner;
REVOKE ALL ON SCHEMA public FROM PUBLIC;
SQL
} | runuser -u postgres -- psql -q -X -d postgres

echo "server-setup selesai"
