#!/bin/sh
# Start staging (dokumen 50 §7): menyiapkan folder gambar, lalu menjalankan worker dan api. Bila salah satu berhenti, kontainer berhenti agar platform menyalakan ulang.
set -eu
export HTTP_ADDR=":${PORT:-8080}"
if [ -n "${BLOB_DIR:-}" ]; then
  mkdir -p "$BLOB_DIR"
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
