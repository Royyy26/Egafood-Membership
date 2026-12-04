#!/bin/sh
# Backup harian database (dokumen 50 §7, HV-5): pg_dump terkompresi, disimpan 7 hari.
# Cron (root): 30 2 * * * /opt/egafood/repo/deploy/vps/backup.sh
set -eu
cd "$(dirname "$0")"
DIR=/opt/egafood/backups
mkdir -p "$DIR"
chmod 700 "$DIR"
F="$DIR/egafood-$(date +%Y%m%d-%H%M).sql.gz"
docker compose exec -T db pg_dump -U egafood_owner -d egafood | gzip > "$F"
chmod 600 "$F"
find "$DIR" -name 'egafood-*.sql.gz' -mtime +7 -delete
