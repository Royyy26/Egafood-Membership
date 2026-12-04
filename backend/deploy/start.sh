#!/bin/sh
# Start staging (dokumen 50 DS-3, Render Free): menyalin gambar seed demo ke volume bila belum ada, lalu menjalankan worker
# dan api. Bila salah satu berhenti, kontainer berhenti agar platform menyalakan ulang.
set -eu
export HTTP_ADDR=":${PORT:-8080}"
# Render mengisi RENDER_EXTERNAL_URL (alamat publik layanan); URL gambar bertanda tangan memakai alamat itu.
if [ -z "${BLOB_BASE_URL:-}" ] && [ -n "${RENDER_EXTERNAL_URL:-}" ]; then
  export BLOB_BASE_URL="${RENDER_EXTERNAL_URL%/}/api/v1/blob"
fi
if [ -n "${BLOB_DIR:-}" ]; then
  mkdir -p "$BLOB_DIR"
  cp -Rn /app/staging-blobs/. "$BLOB_DIR"/ 2>/dev/null || true
fi
membership worker &
W=$!
membership api &
A=$!
trap 'kill "$W" "$A" 2>/dev/null || true' TERM INT
while kill -0 "$W" 2>/dev/null && kill -0 "$A" 2>/dev/null; do
  sleep 5
done
kill "$W" "$A" 2>/dev/null || true
wait || true
exit 1
