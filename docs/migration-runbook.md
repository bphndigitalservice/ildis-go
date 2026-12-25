# ILDIS Yii 2 → Laravel for Go Migration & Cutover Runbook

This runbook documents the production cutover procedure from the legacy ILDIS Yii 2 (MySQL + local filesystem) installation to `ildis-go` (PostgreSQL 15+ + `local` or `s3` storage).

---

## 1. Prerequisites

- **PostgreSQL 15 or newer** (required for `UNIQUE NULLS NOT DISTINCT` on `visitor_stats`, `pg_trgm`, and `unaccent` extensions).
- **Read-only access** to the legacy MySQL database (`--mysql-dsn`).
- **Filesystem access** to the legacy Yii 2 `common/dokumen/` directory (`--source-dir`).
- Built Go binary (`go build -o ildis .`) and built frontend assets (`npm run build`).

### Storage Environment Configurations

#### Option A: Local Disk (`FILESYSTEM_DISK=local`)
```env
APP_ENV=production
APP_URL=https://jdih.example.go.id
DB_CONNECTION=postgres
DB_HOST=127.0.0.1
DB_PORT=5432
DB_DATABASE=ildis
DB_USERNAME=ildis
DB_PASSWORD=<secret>

FILESYSTEM_DISK=local
```

#### Option B: S3 / S3-Compatible Object Storage (MinIO, Cloudflare R2, AWS S3)
```env
APP_ENV=production
APP_URL=https://jdih.example.go.id
DB_CONNECTION=postgres
DB_HOST=127.0.0.1
DB_PORT=5432
DB_DATABASE=ildis
DB_USERNAME=ildis
DB_PASSWORD=<secret>

FILESYSTEM_DISK=s3
AWS_ACCESS_KEY_ID=<access-key>
AWS_SECRET_ACCESS_KEY=<secret-key>
AWS_DEFAULT_REGION=ap-southeast-1
AWS_BUCKET=ildis-dokumen
AWS_ENDPOINT=https://<minio-or-r2-endpoint>
```

---

## 2. Pre-Cutover Dry Run (Before Freeze)

Run a dry-run migration against a staging PostgreSQL database to validate row conversions and file counts without modifying production:

```bash
./ildis migrate
./ildis ildis:migrate \
  --mysql-dsn="readonly:pass@tcp(mysql-host:3306)/ildis_legacy?parseTime=true" \
  --source-dir="/var/www/ildis-legacy/common/dokumen" \
  --disk="${FILESYSTEM_DISK:-local}" \
  --dry-run
```

Verify that zero unexpected conversion errors are reported.

---

## 3. Production Cutover Steps

### Step 1: Freeze Legacy Writes
Put the legacy Yii 2 admin panel into maintenance mode (or revoke write access on the legacy MySQL app user) so no new documents, users, or attachments are created during the transfer window.

### Step 2: Apply PostgreSQL Migrations
```bash
./ildis migrate
```

### Step 3: Run Full Data & File Migration
```bash
./ildis ildis:migrate \
  --mysql-dsn="readonly:pass@tcp(mysql-host:3306)/ildis_legacy?parseTime=true" \
  --source-dir="/var/www/ildis-legacy/common/dokumen" \
  --disk="${FILESYSTEM_DISK:-local}"
```

`ildis:migrate` executes in strict order:
1. `ildis:migrate-db` — Streams legacy MySQL tables into PostgreSQL via `COPY` staging + idempotent `ON CONFLICT (id) DO UPDATE`, splits `document` into `documents` + 1:1 subtype tables (`document_regulations`, `document_publications`, `document_court_decisions`), excludes dropped physical library/member tables, resets `BIGSERIAL` sequences, backfills missing slugs, and rebuilds `search_vector` (`tsvector`).
2. `ildis:migrate-files` — Streams files from `common/dokumen/` to the configured storage disk (`local` or `s3`) under `dokumen/<filename>`, skipping unchanged files when size/existence matches.

Both commands are idempotent and safe to re-run if interrupted.

### Step 4: Verify Migration Report & Counts
Compare row counts between legacy MySQL and PostgreSQL for key tables (`users`, `documents`, `document_attachments`, `draft_regulations`, `news`, `visitor_logs`):

```bash
psql "$DATABASE_URL" -c "
SELECT 'users' AS tbl, COUNT(*) FROM users
UNION ALL SELECT 'documents', COUNT(*) FROM documents
UNION ALL SELECT 'document_attachments', COUNT(*) FROM document_attachments
UNION ALL SELECT 'draft_regulations', COUNT(*) FROM draft_regulations
UNION ALL SELECT 'news', COUNT(*) FROM news
UNION ALL SELECT 'missing_search_vector', COUNT(*) FROM documents WHERE search_vector IS NULL;
"
```

Confirm `missing_search_vector` is `0`.

### Step 5: Generate Initial JDIHN Feed & Visitor Rollups
```bash
./ildis feed:generate-document
./ildis visitor:aggregate
```

### Step 6: Smoke Checks (Pre-DNS Switch)
Test the new service directly on its internal port or staging hostname:
1. **Public Catalog & Detail**: `GET /`, `GET /peraturan`, `GET /monografi`, `GET /artikel`, `GET /putusan`, and a canonical slug detail page `/peraturan/<slug>`.
2. **Full-Text Search**: `GET /dokumen?q=<keyword>` returns ranked results.
3. **File Access Control**:
   - Published document attachment: `GET /common/dokumen/<published-file>.pdf` → `200 OK`.
   - Unpublished/restricted document attachment (as guest): `GET /common/dokumen/<draft-file>.pdf` → `403 Forbidden`.
   - Path traversal attempt: `GET /common/dokumen/..%2Fsecret` → `400 Bad Request`.
4. **JDIHN Feed & Sitemap**: `GET /feed/document.json` returns valid JSON array with all 28 legacy JDIHN keys; `GET /sitemap.xml` returns valid XML.
5. **Legacy Auth & RBAC**:
   - Log in at `/login` with a migrated staff `username` and existing Yii 2 `$2y$` bcrypt password.
   - Verify `/admin` dashboard, `/admin/documents`, and RBAC `403` enforcement for unprivileged accounts.

### Step 7: DNS / Reverse Proxy Cutover & Scheduler
1. Switch Nginx/Caddy/load-balancer upstream to the `ildis-go` service.
2. Enable the system cron / systemd timer to run the Laravel for Go scheduler every minute:
   ```cron
   * * * * * /opt/ildis/ildis schedule:run >> /var/log/ildis-schedule.log 2>&1
   ```
   This automatically runs `feed:generate-document` hourly and `visitor:aggregate` daily.

---

## 4. Rollback Plan

Because the legacy MySQL database and `common/dokumen/` directory are only read (never mutated) during migration:
1. Revert the reverse proxy / DNS upstream back to the legacy Yii 2 application.
2. Disable maintenance mode on the legacy Yii 2 application.
3. Keep the PostgreSQL database and `ildis-go` logs intact for post-mortem analysis before retrying cutover.
