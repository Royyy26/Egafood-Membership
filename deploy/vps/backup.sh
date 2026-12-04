#!/bin/bash
# Backup harian database egafood_membership saja (dokumen 50 §8, HV-5'): pg_dump terkompresi, disimpan 7 hari.
# Dipasang di /opt/egafood-membership/bin/backup.sh; cron di /etc/cron.d/egafood-membership-backup.
set -euo pipefail
umask 077
DIR=/var/backups/egafood-membership
F="$DIR/egafood_membership-$(date +%Y%m%d-%H%M).sql.gz"
runuser -u postgres -- pg_dump -d egafood_membership | gzip > "$F"
find "$DIR" -name 'egafood_membership-*.sql.gz' -mtime +7 -delete
