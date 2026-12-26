#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}"

DOMAIN=""
ACME_EMAIL=""
ILDIS_VERSION="latest"
NON_INTERACTIVE=false

usage() {
  cat <<'EOF'
Penggunaan: ./install.sh [opsi]

Opsi:
  --domain <domain>       Domain publik (mis. jdih.instansi.go.id) atau :80 untuk HTTP lokal
  --email <email>         Email untuk sertifikat TLS Let's Encrypt (Caddy)
  --version <tag>         Tag image container (default: latest, mis. v0.1.0)
  --non-interactive       Jalankan tanpa prompt interaktif
  -h, --help              Tampilkan bantuan ini
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --domain) DOMAIN="$2"; shift 2 ;;
    --email) ACME_EMAIL="$2"; shift 2 ;;
    --version) ILDIS_VERSION="$2"; shift 2 ;;
    --non-interactive) NON_INTERACTIVE=true; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Opsi tidak dikenal: $1" >&2; usage; exit 1 ;;
  esac
done

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Error: perintah '$1' tidak ditemukan. Silakan pasang terlebih dahulu." >&2
    exit 1
  fi
}

require_cmd docker
if ! docker compose version >/dev/null 2>&1; then
  echo "Error: Docker Compose v2 ('docker compose') diperlukan." >&2
  exit 1
fi

generate_app_key() {
  if command -v openssl >/dev/null 2>&1; then
    echo "base64:$(openssl rand -base64 32 | tr -d '\n')"
  else
    echo "base64:$(head -c 32 /dev/urandom | base64 | tr -d '\n')"
  fi
}

generate_password() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex 24
  else
    head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n'
  fi
}

if [[ ! -f .env ]]; then
  if [[ "${NON_INTERACTIVE}" == "false" ]]; then
    if [[ -z "${DOMAIN}" ]]; then
      read -r -p "Domain publik (atau ':80' untuk HTTP lokal) [:80]: " DOMAIN
      DOMAIN="${DOMAIN:-:80}"
    fi
    if [[ "${DOMAIN}" != ":80" && -z "${ACME_EMAIL}" ]]; then
      read -r -p "Email untuk sertifikat TLS Let's Encrypt: " ACME_EMAIL
    fi
  else
    DOMAIN="${DOMAIN:-:80}"
  fi

  if [[ "${DOMAIN}" == ":80" ]]; then
    APP_URL="http://localhost"
  elif [[ "${DOMAIN}" == http://* || "${DOMAIN}" == https://* ]]; then
    APP_URL="${DOMAIN}"
  else
    APP_URL="https://${DOMAIN}"
  fi

  APP_KEY="$(generate_app_key)"
  POSTGRES_PASSWORD="$(generate_password)"

  cp .env.example .env
  chmod 600 .env

  if command -v python3 >/dev/null 2>&1; then
    python3 - "$DOMAIN" "$ACME_EMAIL" "$ILDIS_VERSION" "$APP_URL" "$APP_KEY" "$POSTGRES_PASSWORD" <<'PY'
import pathlib, sys
domain, email, ver, app_url, app_key, pg_pass = sys.argv[1:]
p = pathlib.Path(".env")
text = p.read_text()
repl = {
    "DOMAIN": domain,
    "ACME_EMAIL": email,
    "ILDIS_VERSION": ver,
    "APP_URL": app_url,
    "APP_KEY": app_key,
    "POSTGRES_PASSWORD": pg_pass,
}
lines = []
for line in text.splitlines():
    key = line.split("=", 1)[0]
    if key in repl:
        lines.append(f"{key}={repl[key]}")
    else:
        lines.append(line)
p.write_text("\n".join(lines) + "\n")
PY
  else
    sed -i.bak \
      -e "s|^DOMAIN=.*|DOMAIN=${DOMAIN}|" \
      -e "s|^ACME_EMAIL=.*|ACME_EMAIL=${ACME_EMAIL}|" \
      -e "s|^ILDIS_VERSION=.*|ILDIS_VERSION=${ILDIS_VERSION}|" \
      -e "s|^APP_URL=.*|APP_URL=${APP_URL}|" \
      -e "s|^APP_KEY=.*|APP_KEY=${APP_KEY}|" \
      -e "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=${POSTGRES_PASSWORD}|" \
      .env
    rm -f .env.bak
  fi
  echo "[OK] File .env dibuat dengan APP_KEY dan POSTGRES_PASSWORD acak."
else
  echo "[INFO] Menggunakan file .env yang sudah ada."
fi

echo "[1/4] Menarik image container terbaru..."
docker compose pull

echo "[2/4] Menyiapkan izin direktori storage untuk user distroless nonroot (65532:65532)..."
PROJECT_NAME="$(docker compose config --format json | sed -n 's/.*"name": *"\([^"]*\)".*/\1/p' | head -n 1)"
STORAGE_VOLUME="${PROJECT_NAME:-docker}_app_storage"
docker volume create "${STORAGE_VOLUME}" >/dev/null
docker run --rm -v "${STORAGE_VOLUME}:/storage" alpine:3.23 \
  sh -c 'mkdir -p /storage/app/public /storage/framework/sessions /storage/framework/cache /storage/logs && chown -R 65532:65532 /storage'

echo "[3/4] Menjalankan PostgreSQL dan migrasi database..."
docker compose up -d postgres
echo "Menunggu PostgreSQL siap..."
for _ in $(seq 1 30); do
  if docker compose exec -T postgres pg_isready -U "${POSTGRES_USER:-ildis}" >/dev/null 2>&1; then
    break
  fi
  sleep 2
done
docker compose run --rm app migrate

echo "[4/4] Menjalankan seluruh stack (app, queue, scheduler, postgres, caddy)..."
docker compose up -d

echo ""
echo "============================================================"
echo " ILDIS Go (Docker Compose) berhasil dipasang dan dijalankan!"
echo "============================================================"
echo " Status container : docker compose ps"
echo " Log aplikasi     : docker compose logs -f app"
echo " Wizard awal      : buka ${APP_URL:-<APP_URL>}/setup di browser"
