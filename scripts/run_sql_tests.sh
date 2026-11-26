#!/usr/bin/env bash
# Menjalankan uji SQL skema secara berurutan sebagai role aplikasi dan gagal bila ada baris GAGAL.
# Urutan penting: smoke_test.sql memakai data dari 0001–0009, test_0011, test_0012, test_0013, test_0014, test_0015, test_0016, dan test_0017 melanjutkannya.
#
# Pemakaian: scripts/run_sql_tests.sh "postgres://membership_app@localhost:5432/egafood_ci?sslmode=disable"
# Database harus baru dan sudah dimigrasi ke versi terakhir (membership migrate up sebagai pemilik skema).
set -euo pipefail

url="${1:?URL database role aplikasi wajib diisi}"
dir="$(cd "$(dirname "$0")/../backend/migrations/test" && pwd)"
fail=0

for f in smoke_test.sql test_0011.sql test_0012.sql test_0013.sql test_0014.sql test_0015.sql test_0016.sql test_0017.sql; do
  echo "== $f"
  out="$(psql "$url" -X -v ON_ERROR_STOP=1 -f "$dir/$f" 2>&1)" || { echo "$out"; echo "psql gagal pada $f"; exit 1; }
  echo "$out" | grep -E "lulus$" || true
  if echo "$out" | grep -qE "\| *GAGAL *\|"; then
    echo "$out" | grep -E "\| *GAGAL *\|"
    fail=1
  fi
done

if [ "$fail" -ne 0 ]; then
  echo "Ada uji SQL yang GAGAL"
  exit 1
fi
echo "Semua uji SQL lulus"
