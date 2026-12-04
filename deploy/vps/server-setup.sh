#!/bin/sh
# Persiapan VPS sekali jalan (dokumen 50 §7, HV-1). Jalankan sebagai root di Ubuntu/Debian.
# Memasang Docker dari repo resmi distro, git, dan firewall yang hanya membuka SSH, HTTP, dan HTTPS.
set -eu
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -y -q docker.io docker-compose-v2 git ufw
systemctl enable --now docker
ufw allow OpenSSH
ufw allow 80/tcp
ufw allow 443/tcp
ufw allow 443/udp
ufw --force enable
mkdir -p /opt/egafood
echo "server siap: $(docker --version), $(docker compose version)"
