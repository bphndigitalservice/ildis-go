#!/usr/bin/env bash
set -euo pipefail

REPO="${ILDIS_REPO:-bphndigitalservice/ildis-go}"
INSTALL_DIR="${INSTALL_DIR:-/opt/ildis}"
APP_USER="${APP_USER:-ildis}"
VERSION="latest"
ARCHIVE_PATH=""
FROM_SOURCE=""
DOMAIN=""
ACME_EMAIL=""
DB_NAME="ildis"
DB_USER="ildis"
DB_PASSWORD=""
SETUP_POSTGRES=false
SETUP_CADDY=false
NON_INTERACTIVE=false

SCRIPT_DIR=""
if [[ -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
  SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fi

usage() {
  cat <<'EOF'
Penggunaan: sudo ./install.sh [opsi]

Installer & updater produksi native Linux amd64 untuk ILDIS Go.

Opsi:
  --version <tag>         Versi GitHub Release yang diunduh (default: latest, mis. v0.1.0)
  --archive <path>        Pasang dari arsip lokal (.tar.gz) tanpa mengunduh dari GitHub
  --from-source <dir>     Build langsung dari source code lokal (Go 1.27+ & Node 22+)
  --install-dir <dir>     Direktori instalasi (default: /opt/ildis)
  --domain <domain>       Domain publik (mis. jdih.instansi.go.id) atau :80
  --email <email>         Email untuk sertifikat TLS Caddy
  --db-name <name>        Nama database PostgreSQL (default: ildis)
  --db-user <user>        Nama user PostgreSQL (default: ildis)
  --db-password <pass>    Password user PostgreSQL (otomatis dibuat jika kosong)
  --setup-postgres        Buat otomatis role & database PostgreSQL lokal (via sudo -u postgres)
  --setup-caddy           Tulis /etc/caddy/Caddyfile dan reload Caddy
  --non-interactive       Jalankan tanpa prompt interaktif
  -h, --help              Tampilkan bantuan ini
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version) VERSION="$2"; shift 2 ;;
    --archive) ARCHIVE_PATH="$2"; shift 2 ;;
    --from-source) FROM_SOURCE="$2"; shift 2 ;;
    --install-dir) INSTALL_DIR="$2"; shift 2 ;;
    --domain) DOMAIN="$2"; shift 2 ;;
    --email) ACME_EMAIL="$2"; shift 2 ;;
    --db-name) DB_NAME="$2"; shift 2 ;;
    --db-user) DB_USER="$2"; shift 2 ;;
    --db-password) DB_PASSWORD="$2"; shift 2 ;;
    --setup-postgres) SETUP_POSTGRES=true; shift ;;
    --setup-caddy) SETUP_CADDY=true; shift ;;
    --non-interactive) NON_INTERACTIVE=true; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Opsi tidak dikenal: $1" >&2; usage; exit 1 ;;
  esac
done

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Error: jalankan script ini sebagai root (mis. sudo ./install.sh)." >&2
  exit 1
fi

if [[ "$(uname -s)" != "Linux" ]]; then
  echo "Error: installer native ini ditujukan untuk Linux." >&2
  exit 1
fi

ARCH="$(uname -m)"
if [[ "${ARCH}" != "x86_64" && "${ARCH}" != "amd64" ]]; then
  echo "Error: arsitektur terdeteksi '${ARCH}'. Installer ini untuk Linux amd64 (x86_64)." >&2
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

echo "[1/6] Menyiapkan user sistem '${APP_USER}' dan direktori '${INSTALL_DIR}'..."
if ! id -u "${APP_USER}" >/dev/null 2>&1; then
  useradd --system --no-create-home --shell /usr/sbin/nologin "${APP_USER}"
fi

mkdir -p \
  "${INSTALL_DIR}/storage/app/public" \
  "${INSTALL_DIR}/storage/framework/sessions" \
  "${INSTALL_DIR}/storage/framework/cache" \
  "${INSTALL_DIR}/storage/logs"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT

echo "[2/6] Menyiapkan binary Linux amd64 dan aset frontend..."
if [[ -n "${FROM_SOURCE}" ]]; then
  (
    cd "${FROM_SOURCE}"
    HUSKY=0 npm ci
    npm run build
    rm -f public/hot
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "${TMP_DIR}/ildis" .
    cp -R public "${TMP_DIR}/public"
    cp .env.example "${TMP_DIR}/.env.example"
  )
else
  if [[ -z "${ARCHIVE_PATH}" ]]; then
    command -v curl >/dev/null 2>&1 || { echo "Error: curl diperlukan untuk mengunduh rilis." >&2; exit 1; }
    if [[ "${VERSION}" == "latest" ]]; then
      VERSION="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n 1)"
      if [[ -z "${VERSION}" ]]; then
        echo "Error: gagal menentukan versi terbaru dari GitHub Releases (${REPO})." >&2
        exit 1
      fi
    fi
    ARCHIVE_NAME="ildis-go-${VERSION}-linux-amd64.tar.gz"
    BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
    ARCHIVE_PATH="${TMP_DIR}/${ARCHIVE_NAME}"
    echo "Mengunduh ${BASE_URL}/${ARCHIVE_NAME}..."
    curl -fsSL "${BASE_URL}/${ARCHIVE_NAME}" -o "${ARCHIVE_PATH}"
    if curl -fsSL "${BASE_URL}/${ARCHIVE_NAME}.sha256" -o "${ARCHIVE_PATH}.sha256"; then
      (cd "${TMP_DIR}" && sha256sum -c "${ARCHIVE_NAME}.sha256")
    fi
  fi
  tar -xzf "${ARCHIVE_PATH}" -C "${TMP_DIR}"
fi

install -m 0755 "${TMP_DIR}/ildis" "${INSTALL_DIR}/ildis"
rm -rf "${INSTALL_DIR}/public"
cp -R "${TMP_DIR}/public" "${INSTALL_DIR}/public"
rm -f "${INSTALL_DIR}/public/hot"
if [[ -f "${TMP_DIR}/.env.example" ]]; then
  cp "${TMP_DIR}/.env.example" "${INSTALL_DIR}/.env.example"
fi

echo "[3/6] Menyiapkan konfigurasi .env dan PostgreSQL..."
if [[ ! -f "${INSTALL_DIR}/.env" ]]; then
  if [[ "${NON_INTERACTIVE}" == "false" && -r /dev/tty ]]; then
    if [[ -z "${DOMAIN}" ]]; then
      read -r -p "Domain publik (atau ':80' untuk HTTP lokal) [:80]: " DOMAIN </dev/tty
      DOMAIN="${DOMAIN:-:80}"
    fi
    if [[ "${DOMAIN}" != ":80" && -z "${ACME_EMAIL}" ]]; then
      read -r -p "Email untuk sertifikat TLS Caddy: " ACME_EMAIL </dev/tty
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
  DB_PASSWORD="${DB_PASSWORD:-$(generate_password)}"

  cat > "${INSTALL_DIR}/.env" <<EOF
APP_NAME="JDIH ILDIS"
APP_ENV=production
APP_DEBUG=false
APP_URL=${APP_URL}
APP_KEY=${APP_KEY}

SERVER_HOST=127.0.0.1
SERVER_PORT=8000

LOG_CHANNEL=stderr
LOG_LEVEL=info

DATABASE_URL=postgres://${DB_USER}:${DB_PASSWORD}@127.0.0.1:5432/${DB_NAME}?sslmode=disable

SESSION_DRIVER=database
SESSION_LIFETIME=120
CACHE_STORE=database
QUEUE_CONNECTION=database

FILESYSTEM_DISK=local
EOF
  chmod 600 "${INSTALL_DIR}/.env"
  echo "[OK] File ${INSTALL_DIR}/.env dibuat."
else
  echo "[INFO] Menggunakan ${INSTALL_DIR}/.env yang sudah ada."
fi

if [[ "${SETUP_POSTGRES}" == "true" ]]; then
  command -v psql >/dev/null 2>&1 || { echo "Error: PostgreSQL (psql) tidak ditemukan." >&2; exit 1; }
  if [[ -z "${DB_PASSWORD}" ]]; then
    echo "Error: --db-password wajib diisi jika .env sudah ada dan --setup-postgres digunakan." >&2
    exit 1
  fi
  sudo -u postgres psql -v ON_ERROR_STOP=1 <<SQL
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '${DB_USER}') THEN
    CREATE ROLE ${DB_USER} LOGIN PASSWORD '${DB_PASSWORD}';
  END IF;
END
\$\$;
SQL
  if ! sudo -u postgres psql -tAc "SELECT 1 FROM pg_database WHERE datname='${DB_NAME}'" | grep -q 1; then
    sudo -u postgres createdb -O "${DB_USER}" "${DB_NAME}"
  fi
  sudo -u postgres psql -d "${DB_NAME}" -c "CREATE EXTENSION IF NOT EXISTS pg_trgm; CREATE EXTENSION IF NOT EXISTS unaccent;"
  echo "[OK] Database PostgreSQL '${DB_NAME}' siap."
fi

chown -R "${APP_USER}:${APP_USER}" "${INSTALL_DIR}"

echo "[4/6] Menjalankan migrasi database..."
sudo -u "${APP_USER}" bash -c "cd '${INSTALL_DIR}' && set -a && source .env && set +a && ./ildis migrate"

echo "[5/6] Memasang unit systemd (web, queue, scheduler)..."
SYSTEMD_SRC=""
if [[ -n "${SCRIPT_DIR}" && -d "${SCRIPT_DIR}/systemd" ]]; then
  SYSTEMD_SRC="${SCRIPT_DIR}/systemd"
elif [[ -d "${TMP_DIR}/deploy/native/systemd" ]]; then
  SYSTEMD_SRC="${TMP_DIR}/deploy/native/systemd"
fi

for unit in ildis.service ildis-queue.service ildis-schedule.service ildis-schedule.timer; do
  if [[ -n "${SYSTEMD_SRC}" && -f "${SYSTEMD_SRC}/${unit}" ]]; then
    UNIT_SRC="${SYSTEMD_SRC}/${unit}"
  else
    UNIT_SRC="${TMP_DIR}/${unit}"
    curl -fsSL "https://raw.githubusercontent.com/${REPO}/main/deploy/native/systemd/${unit}" -o "${UNIT_SRC}"
  fi
  sed -e "s|/opt/ildis|${INSTALL_DIR}|g" -e "s|User=ildis|User=${APP_USER}|g" -e "s|Group=ildis|Group=${APP_USER}|g" \
    "${UNIT_SRC}" > "/etc/systemd/system/${unit}"
done

systemctl daemon-reload
systemctl enable --now ildis.service ildis-queue.service ildis-schedule.timer
systemctl restart ildis.service ildis-queue.service

echo "[6/6] Konfigurasi reverse proxy Caddy..."
if [[ "${SETUP_CADDY}" == "true" ]]; then
  command -v caddy >/dev/null 2>&1 || { echo "Error: caddy tidak ditemukan." >&2; exit 1; }
  CADDY_DOMAIN="${DOMAIN:-:80}"
  {
    if [[ -n "${ACME_EMAIL}" ]]; then
      printf "{\n\temail %s\n}\n\n" "${ACME_EMAIL}"
    fi
    cat <<EOF
${CADDY_DOMAIN} {
	encode zstd gzip

	header {
		X-Content-Type-Options nosniff
		X-Frame-Options SAMEORIGIN
		Referrer-Policy strict-origin-when-cross-origin
		-Server
	}

	request_body {
		max_size 32MB
	}

	reverse_proxy 127.0.0.1:8000 {
		header_up X-Real-IP {remote_host}
	}
}
EOF
  } > /etc/caddy/Caddyfile
  caddy validate --config /etc/caddy/Caddyfile
  systemctl enable --now caddy
  systemctl reload caddy
  echo "[OK] Caddy dikonfigurasi dan direload."
else
  echo "[INFO] Lewati setup Caddy otomatis (gunakan --setup-caddy atau salin deploy/native/Caddyfile.example ke /etc/caddy/Caddyfile)."
fi

echo ""
echo "============================================================"
echo " ILDIS Go (Native Linux amd64) berhasil dipasang!"
echo "============================================================"
echo " Status layanan : systemctl status ildis ildis-queue ildis-schedule.timer"
echo " Log aplikasi   : journalctl -u ildis -f"
echo " Wizard awal    : buka ${APP_URL:-<APP_URL>}/setup di browser"
