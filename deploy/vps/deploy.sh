#!/bin/bash
# Deploy atau perbarui staging di VPS (dokumen 50 §8). Dijalankan dari mesin pengembang (Git Bash/Linux), dari root repo:
#   deploy/vps/deploy.sh dev-local/staging/vps.env
# File env (tidak di-commit) berisi VPS_HOST, ADMIN_HOST, APP_HOST, API_HOST, DB_OWNER_PASSWORD, DB_APP_PASSWORD,
# JWT_SIGNING_KEY, DATA_ENCRYPTION_KEY, dan BFF_SESSION_KEY. Kunci SSH: <folder file env>/ssh/egafood_vps.
#
# Langkah: build backend (Linux) dan web member di sini, kirim ke server bersama sumber web admin, tulis file env
# server (tidak pernah dicetak), jalankan server-setup.sh, build admin di server (nice), migrasi sebagai pemilik skema,
# lalu restart layanan. File situs nginx hanya dipasang bila belum ada (certbot menambahkan blok HTTPS ke file itu).
# SKIP_MEMBER_BUILD=1 memakai build web member yang sudah ada di mobile/build/web.
set -euo pipefail

ENV_FILE=${1:?pakai: deploy/vps/deploy.sh FILE_ENV}
ENV_DIR=$(cd "$(dirname "$ENV_FILE")" && pwd)
set -a; . "$ENV_FILE"; set +a
: "${VPS_HOST:?}" "${ADMIN_HOST:?}" "${APP_HOST:?}" "${API_HOST:?}" "${DB_OWNER_PASSWORD:?}" "${DB_APP_PASSWORD:?}"
: "${JWT_SIGNING_KEY:?}" "${DATA_ENCRYPTION_KEY:?}" "${BFF_SESSION_KEY:?}"

ROOT=$(git rev-parse --show-toplevel)
OUT="$ENV_DIR/vps-build"
SSH=(ssh -i "$ENV_DIR/ssh/egafood_vps" -o BatchMode=yes -o UserKnownHostsFile="$ENV_DIR/ssh/known_hosts" "root@$VPS_HOST")
mkdir -p "$OUT"

echo "== build backend (linux/amd64)"
(cd "$ROOT/backend" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "$OUT/membership" ./cmd/membership)

if [ "${SKIP_MEMBER_BUILD:-}" != "1" ]; then
  echo "== build web member"
  (cd "$ROOT/mobile" && flutter build web --release --dart-define-from-file=config/staging-vps.json)
fi

echo "== kirim file ke server"
"${SSH[@]}" 'rm -rf /root/emb-upload && mkdir -p /root/emb-upload'
tar -C "$ROOT" -czf - \
  --exclude=admin/node_modules --exclude=admin/.next --exclude=admin/tsconfig.tsbuildinfo \
  --exclude=admin/.env.local --exclude='admin/.env*.local' --exclude=admin/.env \
  admin design deploy/vps backend/testdata/fixtures/staging-demo.json \
  | "${SSH[@]}" 'tar -C /root/emb-upload -xzf -'
tar -C "$OUT" -czf - membership | "${SSH[@]}" 'tar -C /root/emb-upload -xzf -'
tar -C "$ROOT/mobile/build" -czf - web | "${SSH[@]}" 'tar -C /root/emb-upload -xzf -'

echo "== file env server"
DB=egafood_membership
{
  echo 'umask 027; mkdir -p /etc/egafood-membership'
  echo "cat > /etc/egafood-membership/db.env <<'E'"
  echo "DB_OWNER_PASSWORD=$DB_OWNER_PASSWORD"
  echo "DB_APP_PASSWORD=$DB_APP_PASSWORD"
  echo 'E'
  echo "cat > /etc/egafood-membership/migrate.env <<'E'"
  echo "MIGRATE_DATABASE_URL=postgres://membership_owner:$DB_OWNER_PASSWORD@127.0.0.1:5432/$DB?sslmode=disable"
  echo 'E'
  echo "cat > /etc/egafood-membership/backend.env <<'E'"
  echo "APP_ENV=staging"
  echo "HTTP_ADDR=127.0.0.1:8095"
  echo "DATABASE_URL=postgres://membership_app:$DB_APP_PASSWORD@127.0.0.1:5432/$DB?sslmode=disable"
  echo "JWT_SIGNING_KEY=$JWT_SIGNING_KEY"
  echo "DATA_ENCRYPTION_KEY=$DATA_ENCRYPTION_KEY"
  echo "ADMIN_WEB_BASE_URL=https://$ADMIN_HOST"
  echo "ACCURATE_MODE=fixture"
  echo "ACCURATE_FIXTURE_FILE=/opt/egafood-membership/fixtures/staging-demo.json"
  echo "OTP_SENDER=log"
  echo "PUSH_SENDER=log"
  echo "BLOB_DIR=/var/lib/egafood-membership/blob"
  echo "BLOB_BASE_URL=https://$API_HOST/api/v1/blob"
  echo "TRUST_PROXY=true"
  echo 'E'
  echo "cat > /etc/egafood-membership/admin.env <<'E'"
  echo "NODE_ENV=production"
  echo "API_BASE_URL=http://127.0.0.1:8095"
  echo "BFF_SESSION_KEY=$BFF_SESSION_KEY"
  echo "ADMIN_ORIGIN=https://$ADMIN_HOST"
  echo 'E'
  echo 'chmod 600 /etc/egafood-membership/db.env /etc/egafood-membership/migrate.env'
  echo 'chmod 640 /etc/egafood-membership/backend.env /etc/egafood-membership/admin.env'
} | "${SSH[@]}" 'bash -s' >/dev/null

echo "== pasang di server"
"${SSH[@]}" 'bash -s' <<'REMOTE'
set -euo pipefail
U=/root/emb-upload
sh "$U/deploy/vps/server-setup.sh"
chown root:membership /etc/egafood-membership/backend.env /etc/egafood-membership/admin.env

install -m 755 "$U/membership" /opt/egafood-membership/bin/membership.new
install -m 755 "$U/deploy/vps/backup.sh" /opt/egafood-membership/bin/backup.sh
install -m 644 "$U/backend/testdata/fixtures/staging-demo.json" /opt/egafood-membership/fixtures/staging-demo.json
rm -rf /opt/egafood-membership/member-web.new
cp -r "$U/web" /opt/egafood-membership/member-web.new
find /opt/egafood-membership/member-web.new -name '*.map' -delete

echo "-- build web admin (nice)"
rm -rf /opt/egafood-membership/admin-src
mkdir -p /opt/egafood-membership/admin-src
cp -r "$U/admin" "$U/design" /opt/egafood-membership/admin-src/
chown -R membership:membership /opt/egafood-membership/admin-src
runuser -u membership -- env HOME=/opt/egafood-membership/admin-src NODE_ENV= sh -c \
  'cd /opt/egafood-membership/admin-src/admin && npm ci --no-audit --no-fund --loglevel=error && nice -n 15 npm run build' \
  | tail -n 25

echo "-- migrasi"
mv /opt/egafood-membership/bin/membership.new /opt/egafood-membership/bin/membership
( set -a; . /etc/egafood-membership/migrate.env; set +a
  runuser -u membership -- /opt/egafood-membership/bin/membership migrate up )

echo "-- tukar versi dan restart"
rm -rf /opt/egafood-membership/member-web.old
mv /opt/egafood-membership/member-web /opt/egafood-membership/member-web.old
mv /opt/egafood-membership/member-web.new /opt/egafood-membership/member-web
rm -rf /opt/egafood-membership/member-web.old
rm -rf /opt/egafood-membership/admin.old
mv /opt/egafood-membership/admin /opt/egafood-membership/admin.old
mv /opt/egafood-membership/admin-src/admin /opt/egafood-membership/admin
mkdir -p /opt/egafood-membership/admin/.next/cache
chown -R membership:membership /opt/egafood-membership/admin
rm -rf /opt/egafood-membership/admin.old /opt/egafood-membership/admin-src

install -m 644 "$U"/deploy/vps/systemd/membership-*.service /etc/systemd/system/
printf '30 2 * * * root /opt/egafood-membership/bin/backup.sh\n' > /etc/cron.d/egafood-membership-backup
chmod 644 /etc/cron.d/egafood-membership-backup
systemctl daemon-reload
systemctl enable --quiet membership-api membership-worker membership-admin
systemctl restart membership-api membership-worker membership-admin

# Situs nginx dipasang/diperbarui hanya bila sertifikat ketiga nama sudah ada (lihat komentar di file nginx).
# Bila nginx -t gagal, file lama dikembalikan sehingga situs lain tidak terganggu.
N=/etc/nginx/sites-available/egafood-membership
if ls /etc/letsencrypt/live/{admin,app,api}.egafood.tech/fullchain.pem >/dev/null 2>&1; then
  if ! cmp -s "$U/deploy/vps/nginx/egafood-membership" "$N"; then
    [ -e "$N" ] && cp "$N" "$N.bak"
    install -m 644 "$U/deploy/vps/nginx/egafood-membership" "$N"
    ln -sf "$N" /etc/nginx/sites-enabled/egafood-membership
    if nginx -t 2>/dev/null; then systemctl reload nginx; echo "nginx: situs diperbarui"
    else
      if [ -e "$N.bak" ]; then mv "$N.bak" "$N"; else rm -f "$N" /etc/nginx/sites-enabled/egafood-membership; fi
      nginx -t; exit 1
    fi
  fi
else
  echo "nginx: sertifikat belum ada; jalankan dulu: certbot certonly --nginx -d <nama> (admin, app, api)"
fi
rm -rf "$U"
sleep 3
systemctl --no-pager --lines=0 status membership-api membership-worker membership-admin | grep -E '●|Active:'
REMOTE
echo "== selesai"
