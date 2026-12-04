#!/usr/bin/env bash
# Build web member untuk Vercel (dokumen 50 DS-4). Root Directory proyek Vercel: mobile/.
# Env proyek: BACKEND_URL = alamat backend staging (https://…, tanpa garis miring akhir).
# Hasil memakai Build Output API: /api/* diteruskan ke backend sehingga aplikasi web dan API satu origin
# (backend tidak memakai CORS), rute lain jatuh ke index.html.
set -euo pipefail
: "${BACKEND_URL:?BACKEND_URL wajib diisi}"
BACKEND_URL="${BACKEND_URL%/}"
FLUTTER_VERSION="${FLUTTER_VERSION:-3.50.1}"
FLUTTER_HOME="${FLUTTER_HOME:-$HOME/flutter-sdk}"

command -v unzip >/dev/null 2>&1 || dnf install -y unzip >/dev/null
if [ ! -x "$FLUTTER_HOME/bin/flutter" ]; then
  git clone --depth 1 -b "$FLUTTER_VERSION" https://github.com/flutter/flutter.git "$FLUTTER_HOME"
fi
export PATH="$FLUTTER_HOME/bin:$PATH"
flutter --disable-analytics >/dev/null 2>&1 || true
flutter --version

CFG="$(mktemp)"
cat > "$CFG" <<EOF
{
  "API_BASE_URL": "",
  "DEV_REWRITE_ORIGIN": "$BACKEND_URL",
  "TNC_VERSION": "${TNC_VERSION:-draf-2026-11}",
  "PRIVACY_VERSION": "${PRIVACY_VERSION:-draf-2026-11}",
  "APP_VERSION": "${APP_VERSION:-1.0.0-staging}",
  "SUPPORT_CONTACT": "${SUPPORT_CONTACT:-}",
  "SUPPORT_HOURS": "${SUPPORT_HOURS:-}"
}
EOF
flutter pub get
flutter build web --release --dart-define-from-file="$CFG"

rm -rf .vercel/output
mkdir -p .vercel/output/static
cp -R build/web/. .vercel/output/static/
cat > .vercel/output/config.json <<EOF
{
  "version": 3,
  "routes": [
    { "src": "^/api/(.*)$", "dest": "$BACKEND_URL/api/\$1" },
    { "handle": "filesystem" },
    { "src": "^/(.*)$", "dest": "/index.html" }
  ]
}
EOF
echo "web member siap: /api -> $BACKEND_URL"
