# ILDIS Yii 2 → Laravel for Go Migration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the complete digital-only Laravel for Go (`ildis-go`) replacement for legacy Yii 2 `ildis`, including an English-named PostgreSQL schema, dual-backend (`local`/`s3`) storage with unpublished-file protection, `COPY`-staged idempotent MySQL→PostgreSQL and file migration commands, scheduled jobs (JDIHN feed, visitor aggregation, slug tools), clean slug-based public pages, and the RBAC-protected admin CMS.

**Architecture:** Clean, idiomatic PostgreSQL schema managed by forward-only Laravel for Go migrations (`database/migrations/`), preserving legacy primary keys with sequence resets. All uploaded files live under relative keys on the configured Laravel for Go disk (`FILESYSTEM_DISK=local|s3`), with private access control enforced on `/common/dokumen/{filename}` and attachment downloads. Migration and background commands live in `commands/` (with reusable domain logic in `services/`), and web/admin endpoints follow resource-oriented handler packages under `handlers/` rendering Inertia v3 + React + TypeScript pages under `resources/js/pages/`.

**Tech Stack:** Go `1.27`, Laravel for Go `v0.4.0`, PostgreSQL (`pgx/v5`, `pg_trgm`, `tsvector`), MySQL source driver (`github.com/go-sql-driver/mysql` for `ildis:migrate-db` only), Inertia v3, React, TypeScript, Tailwind CSS, Vite.

**Spec:** [2026-12-20-ildis-go-migration-design.md](../specs/2026-12-20-ildis-go-migration-design.md)

## Global Constraints

- **English naming:** All new PostgreSQL table names and column names MUST be in English (`snake_case`). Indonesian names are kept only where required for external compatibility (JDIHN `document.json` field keys and `/common/dokumen/{filename}` route).
- **Dropped scope:** No physical library tables/features (`stock_opname*`, `eksemplar`, `pola_eksemplar`, `circulation`, `denda`, `peminjaman`, `detail_peminjaman`, `reservasi`, `detail_reservasi`, `item`, `lokasi`), no public member accounts (`member`, `member_type`, `user_member`, `user_member_profile`, `frontend/controllers/ProfileController.php`), no `-old.php` leftovers, no `pcounter_users`, no `auth_rule`, no dead zero-reference tables (`dasar_hukum`, `putusan_terkait`, `visi_misi`, `makna_logo`, `struktur_organisasi`, `update_log`, `audit_trail`, `log_user`, `sysparam`, `_new_konfigurasi_frontend`, `gmd_`, `rekaman_aktif`, `report`, `role`, `previleges`, `role_previleges`, `schema_migration`, `dokumen_data_subyek` view).
- **Schema hygiene:** Class-Table Inheritance splitting legacy `documents` into a lean `documents` core (~24 shared columns) plus 3 1:1 subtype tables (`document_regulations`, `document_publications`, `document_court_decisions`) with `document_id PRIMARY KEY REFERENCES documents(id) ON DELETE CASCADE`; normalized FKs across core and subtype tables; drop physical-library columns; unify `document_terkait` + `peraturan_terkait` into `document_relations`; real booleans (`is_published`, `is_featured`, `is_hidden`); `TIMESTAMPTZ` everywhere; `BIGINT REFERENCES users(id) ON DELETE SET NULL` audit FKs; `ON DELETE CASCADE` on owned document children; `UNIQUE NULLS NOT DISTINCT` on `visitor_stats`.
- **Admin/staff-only auth:** Single `users` table with unique `username` (primary login identifier matching legacy `LoginForm.php`), bcrypt `password_hash` preserved, static RBAC (`roles`, `permissions`, `role_permissions`, `user_roles`).
- **Dual storage backend:** Must work identically on `FILESYSTEM_DISK=local` and `FILESYSTEM_DISK=s3` (including custom `AWS_ENDPOINT` for MinIO/R2). DB stores relative keys only (`dokumen/<file>`, `uploads/backend/<path>`, `uploads/frontend/<path>`, `images/<path>`).
- **Unpublished attachment privacy:** Files belonging to unpublished documents (`is_published = false`) or internal verification notes MUST be blocked from anonymous public access (`403`/`404`). Never emit public S3 redirects for unpublished files; assume a private S3 bucket by default.
- **Migration idempotency & throughput:** `ildis:migrate-db` uses PostgreSQL `COPY` staging (`pgx.CopyFrom` → temp table → `INSERT ... SELECT ... ON CONFLICT (id) DO UPDATE`), resets all sequences, and supports `--dry-run` and `--truncate`. `ildis:migrate-files` skips identical-size existing files unless `--overwrite` is passed.
- **Clean modern URLs:** Public routes use clean slug-based paths (`/dokumen/{slug}`, `/peraturan/{slug}`, `/monografi/{slug}`, `/artikel/{slug}`, `/putusan/{slug}`, `/berita/{slug}`, `/pembentukan-puu/{slug}`). `feed:generate-document` preserves all legacy JDIHN JSON field names and emits the new canonical `urlDetailPeraturan`.
- **Verification commands:** `go test ./...`, `go vet ./...`, `npm run types:check`, `npm run build`.

## Review Focus

- **Unpublished file accessed via `/common/dokumen/{filename}` or path traversal (`../`)**: must return `403`/`404` when linked to `is_published = false` (without auth) and reject any traversal or absolute path before touching storage.
- **Zero/invalid MySQL dates (`0000-00-00`), Unix integer timestamps, and `$2y$` bcrypt hashes**: must convert cleanly to `NULL` / `timestamptz` without aborting `ildis:migrate-db`, and migrated staff passwords must authenticate via Go's bcrypt verifier.
- **Empty JDIHN feed generation**: when zero documents are published, `feed:generate-document` must return non-zero and leave any existing `feed/document.json` untouched.
- **Sequence collision after legacy PK import**: inserting a new document/user/news row immediately after `ildis:migrate-db` must succeed without duplicate primary key errors.
- **Duplicate/missing filenames & broken FKs during cutover**: `ildis:migrate-db` and `ildis:migrate-files --verify-db` must record every orphaned FK and missing file in their report rather than silently dropping them or crashing mid-run.

---

## File Structure

- `database/migrations/` — Ordered forward-only migrations for Auth/RBAC, Reference/Taxonomy, Core Documents (plus `pg_trgm` & `search_vector` GIN index), Legislation Formation, Public/CMS, and Analytics.
- `models/` — Go models, constants (`DocumentTypePeraturan=1`..`Putusan=4`), relationships, and authorization policies (`policies/` or alongside models).
- `services/storage/` — Storage key resolution, safe filename validation, S3/local disk access helper, and access-controlled document file serving.
- `services/search/` — `documents.search_vector` rebuild helper and full-text + trigram search query builder.
- `services/slug/` — Slug generation and WAF-safe normalization (`<= 60` chars, unique collision suffixing).
- `services/migration/` — Legacy MySQL value converters, `COPY`-staged table importer registry (in FK dependency order), sequence resetter, report formatter, and file sync/verifier.
- `services/feed/` — JDIHN `document.json` query, enrichment, filter struct, and atomic writer.
- `services/visitor/` — `visitor_stats` rollup aggregation logic (daily/weekly/monthly/yearly/all-time).
- `commands/` — CLI commands registered in `commands/commands.go` and scheduled in `commands/schedule.go`:
  - `migrate_db.go` (`ildis:migrate-db`)
  - `migrate_files.go` (`ildis:migrate-files`)
  - `migrate_all.go` (`ildis:migrate`)
  - `feed_generate.go` (`feed:generate-document`)
  - `feed_export.go` (`feed:export-document`)
  - `visitor_aggregate.go` (`visitor:aggregate`)
  - `document_slugs.go` (`document:backfill-slugs`, `document:normalize-slugs`)
  - `user_create.go` (`user:create`)
- `handlers/` — Lean resource-oriented handlers for `auth`, `files` (`/common/dokumen/{filename}`, `/feed/document.json`), `public/*`, and `admin/*`.
- `routes/web.go` — Public, compatibility, auth, and RBAC-protected `/admin/*` route definitions.
- `resources/js/pages/` — Inertia React + TypeScript pages split into `auth/`, `public/`, and `admin/`.
- `tests/feature/` & `services/**/*_test.go` — Feature tests using `tests.New(t)` and unit tests for migration converters, slugs, feeds, visitor rollups, and storage access rules.

---

### Task 1: Users & RBAC Schema, Models, Username Auth & Policies

**Files:**
- Modify: `database/migrations/0001_01_01_000000_create_users_table.go` (or add forward migration adding `username`, `status`, `suspended_until`, `avatar_path`, `updated_by`)
- Create: `database/migrations/2026_12_20_000001_create_rbac_tables.go`
- Modify: `database/migrations/migrations.go`
- Modify: `models/user.go`
- Create: `models/rbac.go` (Role, Permission, RolePermission, UserRole + policy helper `User.HasPermission(ctx, name)`)
- Create: `handlers/auth/login.go`
- Create: `resources/js/pages/auth/Login.tsx`
- Modify: `routes/web.go`
- Test: `tests/feature/auth_rbac_test.go`

**Interfaces:**
- Produces: `models.User` (with `Username`, `Email`, `Password`, `Status`, `SuspendedUntil`, `AvatarPath`), `models.Role`, `models.Permission`, `models.HasPermission(ctx, userID, permission string) (bool, error)`, `auth.RequirePermission(permission string)` middleware.

- [ ] **Step 1: Write failing feature test for username login, disabled/suspended user rejection, `$2y$` bcrypt compatibility, and RBAC permission middleware**
  In `tests/feature/auth_rbac_test.go`, test:
  - `TestLoginWithUsernameSucceeds` (verifies a user with a legacy `$2y$` bcrypt hash can log in via `POST /login` with `username` + `password`).
  - `TestDisabledOrSuspendedUserCannotLogin` (`status = 0` or future `suspended_until` rejected with 422/redirect error).
  - `TestRequirePermissionBlocksUnauthorizedUser` (user without `documents.manage` gets `403`, user with role granting `documents.manage` gets `200`).
- [ ] **Step 2: Run test to verify it fails**
  Run: `go test ./tests/feature -run "TestLoginWithUsername|TestDisabledOrSuspended|TestRequirePermission"`
  Expected: FAIL (missing columns, tables, routes, or helpers).
- [ ] **Step 3: Check installed `go.laravel.com` auth/schema docs (via `writing-laravel-go-apps` skill) and implement migrations, models, RBAC helper/middleware, login handler, and `Login.tsx`**
  - Keep `users.username` unique, `users.email` nullable/unique when non-empty, `users.status` smallint default `10`.
  - Create `roles`, `permissions`, `role_permissions`, `user_roles` with composite PKs and FKs.
  - Register login routes (`GET /login`, `POST /login`, `POST /logout`) in `routes/web.go`.
- [ ] **Step 4: Run tests to verify they pass**
  Run: `go test ./tests/feature -run "TestLoginWithUsername|TestDisabledOrSuspended|TestRequirePermission"`
  Expected: PASS.
- [ ] **Step 5: Commit**
  `git add -- database/migrations models handlers/auth resources/js/pages/auth routes/web.go tests/feature/auth_rbac_test.go`
  `git commit -m "feat: add users username auth and RBAC schema"`

---

### Task 2: Reference & Taxonomy Schema & Models (English Naming)

**Files:**
- Create: `database/migrations/2026_12_20_000002_create_reference_tables.go`
- Modify: `database/migrations/migrations.go`
- Create: `models/reference.go`
- Test: `tests/feature/reference_schema_test.go`

**Interfaces:**
- Produces: All 19 English-named reference tables & Go models:
  `document_types`, `languages`, `legal_fields`, `regions`, `provinces`, `regencies`, `districts`, `government_affairs`, `publishers`, `authors`, `author_types`, `author_categories`, `collection_types`, `keyword_types`, `classifications`, `material_designations`, `publication_frequencies`, `initiators`, `legal_statuses`.

- [ ] **Step 1: Write failing test verifying all 19 reference tables migrate cleanly, enforce hierarchy FKs (`provinces` → `regencies` → `districts`, `document_types.parent_id`), and have English column names**
- [ ] **Step 2: Run test to verify it fails**
  Run: `go test ./tests/feature -run TestReferenceSchema`
  Expected: FAIL.
- [ ] **Step 3: Implement `2026_12_20_000002_create_reference_tables.go`, register in `migrations.go`, and create `models/reference.go`**
  - Verify legacy columns for `document_type`, `bahasa`, `bidang_hukum`, `daerah`, `provinsi`, `kabupaten`, `kecamatan`, `urusan_pemerintahan`, `penerbit`, `pengarang`, `jenis_pengarang`, `tipe_pengarang`, `tipe_koleksi`, `tipe_kata_kunci`, `klasifikasi`, `gmd`, `kala_terbit`, `pemrakarsa`, `status` directly in `/Users/finnarc/Repo/ildis/console/migrations/` before writing the blueprint.
- [ ] **Step 4: Run test to verify it passes**
  Run: `go test ./tests/feature -run TestReferenceSchema`
  Expected: PASS.
- [ ] **Step 5: Commit**
  `git add -- database/migrations models/reference.go tests/feature/reference_schema_test.go`
  `git commit -m "feat: add English reference and taxonomy tables"`

---

### Task 3: Core Documents Schema, Models, Slug Service & Search Vector

**Files:**
- Create: `database/migrations/2026_12_20_000003_create_documents_tables.go`
- Modify: `database/migrations/migrations.go`
- Create: `models/document.go`
- Create: `services/slug/slug.go`
- Create: `services/search/search.go`
- Test: `services/slug/slug_test.go`
- Test: `tests/feature/document_search_test.go`

- **Interfaces / Produces:**
  - Tables: `documents` (lean shared core, normalized FKs, `is_published`/`is_featured`/`is_hidden` booleans, `CHECK (document_type_code IN (1,2,3,4))`, partial browse index on `(document_type_code, publication_year DESC) WHERE is_published = true`, unique partial index on `(slug) WHERE slug IS NOT NULL`, regular `search_vector tsvector` + GIN index, `pg_trgm` GIN index on `title`), `document_regulations` (`document_id PK/FK`, `pg_trgm` GIN index on `regulation_number`, regulation-specific FKs), `document_publications` (`document_id PK/FK`, monograph/article-specific FKs), `document_court_decisions` (`document_id PK/FK`), `document_attachments`, `document_abstracts`, `document_subjects`, `document_authors` (`author_id`, `author_category_id`, `author_type_id`, `TIMESTAMPTZ`), `document_statuses` (`target_document_id BIGINT REFERENCES documents(id) ON DELETE SET NULL` + `target_reference_text TEXT`), `document_relations` (unified `document_terkait` + `peraturan_terkait` with `relation_type` `CHECK`), `judicial_reviews` (indexed `document_id`), `verification_notes`, `activity_logs`. All subtype and owned child tables enforce `ON DELETE CASCADE`.
  - Constants: `models.DocumentTypeRegulation = 1`, `DocumentTypeMonograph = 2`, `DocumentTypeArticle = 3`, `DocumentTypeCourtDecision = 4`.
  - `slug.Build(title, abbr, number, year string, maxLen int) string` and `slug.EnsureUnique(ctx, db, table, base string, excludeID int64) (string, error)`.
  - `search.RebuildDocumentVector(ctx, db, documentID int64) error`, `search.RebuildAllVectors(ctx, db) error`, and `search.QueryDocuments(ctx, db, filter search.Filter) (search.Result, error)`.

- [ ] **Step 1: Write failing tests for slug generation/truncation (`<= 60` chars, WAF-safe, collision suffixing) and PostgreSQL full-text + trigram search across title, regulation number, subject, and abstract text**
- [ ] **Step 2: Run tests to verify they fail**
  Run: `go test ./services/slug/... ./tests/feature -run "TestSlug|TestDocumentSearch"`
  Expected: FAIL.
- [ ] **Step 3: Implement `2026_12_20_000003_create_documents_tables.go` (including `CREATE EXTENSION IF NOT EXISTS pg_trgm`), `models/document.go`, `services/slug/slug.go`, and `services/search/search.go`**
- [ ] **Step 4: Run tests to verify they pass**
  Run: `go test ./services/slug/... ./tests/feature -run "TestSlug|TestDocumentSearch"`
  Expected: PASS.
- [ ] **Step 5: Commit**
  `git add -- database/migrations models/document.go services/slug services/search tests/feature/document_search_test.go`
  `git commit -m "feat: add core documents schema, slug service, and search vector"`

---

### Task 4: Legislation Formation, Public/CMS & Analytics Schema & Models

**Files:**
- Create: `database/migrations/2026_12_20_000004_create_cms_and_analytics_tables.go`
- Modify: `database/migrations/migrations.go`
- Create: `models/legislation.go` (`draft_statuses`, `draft_regulations`, `draft_requests`)
- Create: `models/cms.go` (`news_categories`, `news`, `guestbook_entries`, `public_feedback`, `suggestions`, `satisfaction_options`, `satisfaction_surveys`, `site_settings`, `footer_sections`, `footer_links`)
- Create: `models/analytics.go` (`visitor_logs`, `visitor_stats`)
- Test: `tests/feature/cms_analytics_schema_test.go`

**Interfaces:**
- Produces: English-named schema tables and Go models for legislation formation, public/CMS content, and visitor analytics.

- [ ] **Step 1: Write failing test verifying creation, FK integrity, `CHECK` constraints, `UNIQUE NULLS NOT DISTINCT` on `visitor_stats(stat_type, stat_date, document_id)` (inserting two site-wide rows with `NULL document_id` conflicts), and unique `news.slug`**
- [ ] **Step 2: Run test to verify it fails**
  Run: `go test ./tests/feature -run TestCmsAnalyticsSchema`
  Expected: FAIL.
- [ ] **Step 3: Inspect legacy columns for `rancangan`, `status_rancangan`, `permohonan`, `berita`, `kategori`, `buku_tamu`, `masukan_masyarakat`, `saran`, `master_kepuasan`, `survey_kepuasan`, `frontend_config`, `inisialisasi`, `footer_section`, `footer_link`, `visitor_log`, `visitor_stats` and implement migration + models**
- [ ] **Step 4: Run test to verify it passes**
  Run: `go test ./tests/feature -run TestCmsAnalyticsSchema`
  Expected: PASS.
- [ ] **Step 5: Commit**
  `git add -- database/migrations models/legislation.go models/cms.go models/analytics.go tests/feature/cms_analytics_schema_test.go`
  `git commit -m "feat: add legislation, CMS, and analytics tables"`

---

### Task 5: Dual-Backend Storage Abstraction (`local` & `s3`) + Access-Controlled File Serving

**Files:**
- Modify: `.env.example` (document `AWS_ENDPOINT` for S3-compatible providers like MinIO/R2)
- Create: `services/storage/files.go`
- Create: `handlers/files/dokumen.go` (`GET /common/dokumen/{filename}`, `GET /feed/document.json`)
- Modify: `routes/web.go`
- Test: `services/storage/files_test.go`
- Test: `tests/feature/file_access_test.go`

**Interfaces:**
- Produces:
  - `storage.SafeKey(prefix, name string) (string, error)` (rejects `..`, null bytes, absolute paths).
  - `storage.Put(ctx, disk, key string, r io.Reader, contentType string) error`
  - `storage.Open(ctx, disk, key string) (io.ReadCloser, string, error)`
  - `storage.Exists(ctx, disk, key string) (bool, int64, error)`
  - `storage.CanAccessDocumentFile(ctx, filename string, user *models.User) (allowed bool, found bool, err error)`

- [ ] **Step 1: Write failing tests covering:**
  - `SafeKey` rejects `../secret`, `/etc/passwd`, `a/../b`, empty string.
  - `GET /common/dokumen/{filename}` returns `200` for published document attachments/abstracts.
  - `GET /common/dokumen/{filename}` returns `403`/`404` for anonymous access to unpublished document files, and `200` for authenticated staff with `documents.view`/`documents.manage`.
  - `GET /common/dokumen/..%2F..%2F.env` returns `400`/`404`.
  - Disk abstraction works identically against a temp local disk and an alternate configured disk stub.
- [ ] **Step 2: Run tests to verify they fail**
  Run: `go test ./services/storage/... ./tests/feature -run "TestSafeKey|TestDokumenFileAccess"`
  Expected: FAIL.
- [ ] **Step 3: Implement `services/storage/files.go`, `handlers/files/dokumen.go`, and register routes in `routes/web.go`**
  - Always stream through the app when serving unpublished/protected files; never emit raw public S3 redirects for unpublished documents.
- [ ] **Step 4: Run tests to verify they pass**
  Run: `go test ./services/storage/... ./tests/feature -run "TestSafeKey|TestDokumenFileAccess"`
  Expected: PASS.
- [ ] **Step 5: Commit**
  `git add -- .env.example services/storage handlers/files routes/web.go tests/feature/file_access_test.go`
  `git commit -m "feat: add dual storage helper and protected document file routes"`

---

### Task 6: Legacy MySQL → PostgreSQL `COPY`-Staged Migration Command (`ildis:migrate-db`)

**Files:**
- Modify: `go.mod` / `go.sum` (add `github.com/go-sql-driver/mysql`)
- Create: `services/migration/convert.go` (MySQL zero-date → `nil`, Unix int → `time.Time`, tinyint → `bool`, UTF-8 sanitize)
- Create: `services/migration/tables.go` (ordered table specs mapping legacy MySQL tables/columns → new English PostgreSQL tables/columns)
- Create: `services/migration/db_importer.go` (`pgx.CopyFrom` staging table → `INSERT ... SELECT ... ON CONFLICT (id) DO UPDATE`, sequence reset, FK-orphan warning log, `--dry-run`, `--only`, `--skip`, `--truncate`)
- Create: `commands/migrate_db.go`
- Modify: `commands/commands.go`
- Test: `services/migration/convert_test.go`
- Test: `services/migration/db_importer_test.go`

**Interfaces:**
- Produces: `migration.RunDB(ctx, pgPool, mysqlDB, opts migration.DBOptions) (migration.Report, error)` and CLI command `ildis:migrate-db --source-dsn=... [--dry-run] [--only=...] [--skip=...] [--batch-size=500] [--truncate]`.

- [ ] **Step 1: Write failing tests covering:**
  - `convert.go`: `0000-00-00`, `0000-00-00 00:00:00`, empty string → `nil`; Unix epoch int → UTC `time.Time`; `1`/`0` → `true`/`false`; `$2y$` hash preserved verbatim.
  - `db_importer.go`: `COPY`-staged upsert runs twice without duplicating rows, logs orphaned FK warning without aborting, resets PostgreSQL sequence so the next `INSERT` without explicit ID succeeds, and `--dry-run` rolls back leaving target tables unchanged.
- [ ] **Step 2: Run tests to verify they fail**
  Run: `go test ./services/migration/...`
  Expected: FAIL.
- [ ] **Step 3: Implement `convert.go`, `tables.go` (strict FK order: users/RBAC → reference → `documents` → subtype tables `document_regulations`/`document_publications`/`document_court_decisions` → document children → legislation formation → CMS → analytics), `db_importer.go`, and `commands/migrate_db.go`**
  - Explicitly skip dropped physical library tables, `member*`, `user_member`, `pcounter_users`, and `auth_rule`.
  - Rebuild `documents.search_vector` after document + subject + abstract import completes.
- [ ] **Step 4: Run tests to verify they pass**
  Run: `go test ./services/migration/...`
  Expected: PASS.
- [ ] **Step 5: Commit**
  `git add -- go.mod go.sum services/migration commands/migrate_db.go commands/commands.go`
  `git commit -m "feat: add COPY-staged idempotent ildis:migrate-db command"`

---

### Task 7: Legacy File Migration Command (`ildis:migrate-files`) & Orchestrator (`ildis:migrate`)

**Files:**
- Create: `services/migration/file_sync.go`
- Create: `commands/migrate_files.go`
- Create: `commands/migrate_all.go`
- Modify: `commands/commands.go`
- Test: `services/migration/file_sync_test.go`

**Interfaces:**
- Produces:
  - `migration.RunFiles(ctx, opts migration.FileOptions) (migration.FileReport, error)` mapping `common/dokumen` → `dokumen/`, `backend/web/uploads` → `uploads/backend/`, `frontend/web/uploads` → `uploads/frontend/`, `images` → `images/`.
  - `ildis:migrate-files --source-root=... [--disk=local|s3] [--dry-run] [--overwrite] [--concurrency=4] [--verify-db]`
  - `ildis:migrate --source-dsn=... --source-root=... [--disk=local|s3] [--dry-run]`

- [ ] **Step 1: Write failing tests covering:**
  - Copies all 4 legacy directories to mapped storage keys on the target disk.
  - Re-running without `--overwrite` skips files of identical size.
  - `--dry-run` reports planned copies without writing any files.
  - `--verify-db` flags DB-referenced filenames (`document_attachments`, `document_abstracts`, `news`, `users.avatar_path`) that are missing from disk without failing the sync step.
- [ ] **Step 2: Run test to verify it fails**
  Run: `go test ./services/migration/... -run TestFileSync`
  Expected: FAIL.
- [ ] **Step 3: Implement `services/migration/file_sync.go`, `commands/migrate_files.go`, `commands/migrate_all.go`, and register both commands**
- [ ] **Step 4: Run tests to verify they pass**
  Run: `go test ./services/migration/... -run TestFileSync`
  Expected: PASS.
- [ ] **Step 5: Commit**
  `git add -- services/migration/file_sync.go services/migration/file_sync_test.go commands/migrate_files.go commands/migrate_all.go commands/commands.go`
  `git commit -m "feat: add ildis:migrate-files and ildis:migrate commands"`

---

### Task 8: Background & Scheduled Jobs (JDIHN Feed, Visitor Stats, Slugs, User Create)

**Files:**
- Create: `services/feed/jdihn.go`
- Create: `services/visitor/aggregate.go`
- Create: `commands/feed_generate.go` (`feed:generate-document`)
- Create: `commands/feed_export.go` (`feed:export-document`)
- Create: `commands/visitor_aggregate.go` (`visitor:aggregate`)
- Create: `commands/document_slugs.go` (`document:backfill-slugs`, `document:normalize-slugs`)
- Create: `commands/user_create.go` (`user:create`)
- Modify: `commands/commands.go` & `commands/schedule.go`
- Test: `services/feed/jdihn_test.go`
- Test: `services/visitor/aggregate_test.go`

**Interfaces:**
- Produces: Scheduled `feed:generate-document` (hourly) and `visitor:aggregate` (daily), plus CLI commands `feed:export-document`, `document:backfill-slugs`, `document:normalize-slugs`, and `user:create`.

- [ ] **Step 1: Write failing tests covering:**
  - `feed.Generate`: emits exact legacy JDIHN JSON keys (`idData`, `tahun_pengundangan`, `tanggal_penetapan`, `tanggal_pengundangan`, `jenis`, `noPeraturan`, `judul`, `noPanggil`, `singkatanJenis`, `tempatTerbit`, `penerbit`, `deskripsiFisik`, `sumber`, `isbn`, `status`, `bahasa`, `bidangHukum`, `teuBadan`, `nomorIndukBuku`, `abstrak`, `urlAbstrak`, `urlDetailPeraturan`, `fileDownload`, `urlDownload`, `subjek`, `operasi`, `display`, `last_updated`), uses the new canonical `urlDetailPeraturan`, and refuses to overwrite an existing feed file when zero documents are published.
  - `visitor.Aggregate`: rebuilds daily/weekly/monthly/yearly/all-time rollups accurately without wiping unrelated historical periods.
- [ ] **Step 2: Run tests to verify they fail**
  Run: `go test ./services/feed/... ./services/visitor/...`
  Expected: FAIL.
- [ ] **Step 3: Implement `services/feed/jdihn.go`, `services/visitor/aggregate.go`, all 5 command files, and wire `commands/commands.go` + `commands/schedule.go`**
- [ ] **Step 4: Run tests to verify they pass**
  Run: `go test ./services/feed/... ./services/visitor/...`
  Expected: PASS.
- [ ] **Step 5: Commit**
  `git add -- services/feed services/visitor commands/`
  `git commit -m "feat: add JDIHN feed, visitor stats, slug, and user commands"`

---

### Task 9: Public Website Routes, Handlers & Inertia Pages

**Files:**
- Create: `handlers/public/home/`
- Create: `handlers/public/documents/` (browse, search, detail for `/dokumen`, `/peraturan`, `/monografi`, `/artikel`, `/putusan`)
- Create: `handlers/public/legislation/` (`/pembentukan-puu`, `/pembentukan-puu/{slug}`)
- Create: `handlers/public/news/` (`/berita`, `/berita/{slug}`)
- Create: `handlers/public/community/` (guestbook, public feedback, satisfaction survey)
- Create: `handlers/public/pages/` (profile/static pages, statistics, `/sitemap.xml`)
- Create: `resources/js/pages/public/*.tsx`
- Modify: `routes/web.go`
- Test: `tests/feature/public_site_test.go`

**Interfaces:**
- Consumes: `search.QueryDocuments`, `models.Document*`, `models.News`, `models.DraftRegulation`, `storage.CanAccessDocumentFile`.

- [ ] **Step 1: Write failing feature tests covering:**
  - `GET /` renders home with published document counts & latest news.
  - `GET /dokumen`, `/peraturan/{slug}`, `/monografi/{slug}`, `/artikel/{slug}`, `/putusan/{slug}` return `200` for published docs and `404` for unpublished docs.
  - `GET /pembentukan-puu` and `/pembentukan-puu/{slug}` return `200`.
  - `GET /sitemap.xml` returns valid XML listing published documents only.
  - `POST` submissions for guestbook, public feedback, and satisfaction survey validate inputs and persist records.
- [ ] **Step 2: Run test to verify it fails**
  Run: `go test ./tests/feature -run TestPublicSite`
  Expected: FAIL.
- [ ] **Step 3: Implement public handlers, routes, and Inertia React pages**
- [ ] **Step 4: Run tests and frontend typecheck/build**
  Run: `go test ./tests/feature -run TestPublicSite && npm run types:check && npm run build`
  Expected: PASS.
- [ ] **Step 5: Commit**
  `git add -- handlers/public resources/js/pages/public routes/web.go tests/feature/public_site_test.go`
  `git commit -m "feat: add public legal catalog, PUU, news, and community pages"`

---

### Task 10: Admin CMS Routes, Handlers & Inertia Pages

**Files:**
- Create: `handlers/admin/dashboard/`
- Create: `handlers/admin/documents/` (CRUD, attachment upload/delete to active disk, verification & publish/unpublish transactional workflow)
- Create: `handlers/admin/legislation/` (`pembentukan PUU` CRUD)
- Create: `handlers/admin/reference/` (taxonomy/reference CRUD)
- Create: `handlers/admin/cms/` (news, categories, site settings, footer sections/links, public submissions moderation)
- Create: `handlers/admin/users/` (users, roles & permissions management)
- Create: `handlers/admin/reports/` (verification notes, activity logs, visitor reports, manual feed regeneration trigger)
- Create: `resources/js/pages/admin/**/*.tsx`
- Modify: `routes/web.go`
- Test: `tests/feature/admin_cms_test.go`

**Interfaces:**
- Consumes: `auth.RequirePermission`, `storage.Put`, `slug.EnsureUnique`, `search.RebuildDocumentVector`, `feed.Generate`.

- [ ] **Step 1: Write failing feature tests covering:**
  - Unauthenticated requests to `/admin/*` redirect to `/login`; unauthorized roles get `403`.
  - Creating/updating a document generates a unique slug, updates `search_vector`, and records `activity_logs`.
  - Uploading an attachment stores under `dokumen/<file>` via active disk abstraction.
  - Verifying & publishing a document creates a `verification_notes` record and flips `is_published = true` atomically.
  - Manual feed trigger returns `200` and regenerates `feed/document.json`.
- [ ] **Step 2: Run test to verify it fails**
  Run: `go test ./tests/feature -run TestAdminCms`
  Expected: FAIL.
- [ ] **Step 3: Implement admin handlers, RBAC-protected `/admin/*` route group, and Inertia React pages**
- [ ] **Step 4: Run tests and frontend typecheck/build**
  Run: `go test ./tests/feature -run TestAdminCms && npm run types:check && npm run build`
  Expected: PASS.
- [ ] **Step 5: Commit**
  `git add -- handlers/admin resources/js/pages/admin routes/web.go tests/feature/admin_cms_test.go`
  `git commit -m "feat: add RBAC-protected admin CMS and workflows"`

---

### Task 11: Full Verification & Cutover Runbook

**Files:**
- Create: `docs/migration-runbook.md` (exact step-by-step freeze → `ildis:migrate` → verify report → `feed:generate-document` → `visitor:aggregate` → smoke check → DNS/proxy cutover → rollback notes)

- [ ] **Step 1: Write `docs/migration-runbook.md`** covering local-disk and S3-compatible env configurations, dry-run commands, cutover sequence, and rollback plan.
- [ ] **Step 2: Run full backend & frontend verification suite**
  Run: `go vet ./... && go test ./... && npm run types:check && npm run build`
  Expected: All exit 0 with no failures.
- [ ] **Step 3: Commit**
  `git add -- docs/migration-runbook.md`
  `git commit -m "docs: add ILDIS migration cutover runbook"`
