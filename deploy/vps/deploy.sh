#!/bin/sh
# Deploy atau perbarui staging di VPS (dokumen 50 §7). Jalankan di /opt/egafood/repo/deploy/vps.
# Mengambil kode terbaru, build image, menjalankan migrasi sebagai pemilik skema (kunci pemilik tidak disimpan
# di kontainer backend), lalu menyalakan semua layanan.
set -eu
cd "$(dirname "$0")"
[ -f .env ] || { echo ".env belum ada (lihat .env.example)"; exit 1; }
. ./.env
git -C ../.. pull --ff-only
docker compose build
docker compose up -d db
docker compose run --rm --no-deps \
  -e MIGRATE_DATABASE_URL="postgres://egafood_owner:${DB_OWNER_PASSWORD}@db:5432/egafood?sslmode=disable" \
  backend membership migrate up
docker compose up -d
docker compose ps
