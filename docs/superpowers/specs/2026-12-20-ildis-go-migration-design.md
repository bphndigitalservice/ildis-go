# ILDIS Yii 2 → Laravel for Go Migration Design

**Date:** 2026-12-20  
**Source:** `/Users/finnarc/Repo/ildis` (Yii 2 Advanced Template, PHP 8.3+, MySQL/MariaDB)  
**Target:** `/Users/finnarc/Repo/ildis-go` (Laravel for Go `v0.4.0`, PostgreSQL, Inertia v3 + React + TypeScript + Tailwind)

---

## 1. Intent & Why

Retire the legacy Yii 2 `ildis` application completely and replace it with a single, maintainable Laravel for Go application (`ildis-go`) backed by PostgreSQL and Inertia/React. The new system must preserve all digital legal documentation data, uploaded files, JDIHN feed compatibility, admin/staff accounts, and scheduled background jobs, with repeatable migration commands built directly into the Go app so test migrations and final cutover are deterministic and verifiable.

## 2. Scope: Goals, Non-Goals, and Anti-Goals

### Goals
- **Complete digital legal documentation parity:** Regulations (`peraturan`), Monographs (`monografi`), Articles (`artikel`), and Court Decisions (`putusan`), sharing a unified `documents` table discriminated by type (`1`–`4`), plus attachments, abstracts, subjects, authors/TEU, legal status history, related documents/regulations, judicial review results (`hasil uji materi`), verification notes, and librarian/activity logs.
- **Public website parity:** Document browse/search/detail, berita (news), profile/static pages, visitor and document statistics, XML sitemap, guestbook (`buku tamu`), public feedback (`masukan masyarakat`), suggestions (`saran`), and satisfaction surveys (`survey kepuasan`).
- **Admin CMS parity:** CRUD and workflows for documents, attachments, verification/publish actions, reference/taxonomy tables, legislation formation (`pembentukan PUU`), news/categories, public submissions, frontend config, footer sections/links, users & RBAC, and visitor/activity reports.
- **Admin/staff-only authentication:** Single `users` table with database-backed RBAC (roles and permissions), preserving legacy bcrypt password hashes so existing staff can log in immediately after migration.
- **Dual-backend file storage:** Support both **local disk** and **S3-compatible object storage** (AWS S3, MinIO, Cloudflare R2) via Laravel for Go's filesystem disk abstraction (`FILESYSTEM_DISK=local` or `s3`), used identically by runtime uploads/downloads and the file migration command.
- **URL strategy & JDIHN compatibility:** Use **clean, modern, slug-based public URLs** across the new app (e.g., `/dokumen/{slug}`, `/peraturan/{slug}`, `/monografi/{slug}`, `/artikel/{slug}`, `/putusan/{slug}`, `/berita/{slug}`, `/pembentukan-puu/{slug}`), and update `feed:generate-document`'s `urlDetailPeraturan` to emit the new canonical URLs. Keep `/common/dokumen/{filename}` and `/feed/document.json` resolving so external JDIHN consumers and existing file links keep working.
- **Unpublished attachment privacy:** Attachments and abstracts belonging to unpublished/draft documents (`is_published = false`) or internal verification notes MUST be blocked from public access. Only published document files may be served anonymously; unpublished files require an authenticated admin/staff user with appropriate permission.
- **Built-in migration tooling:** Repeatable, idempotent Go CLI commands inside `ildis-go` to migrate the legacy MySQL database and legacy files into PostgreSQL and the configured storage disk, with `--dry-run`, batching, sequence resets, and an integrity report.
- **Background & scheduled jobs:** Port all non-library console jobs (`feed:generate-document`, `feed:export-document`, `visitor:aggregate`, `document:backfill-slugs`, `document:normalize-slugs`, `user:create`) into `commands/` and `jobs/` using Laravel for Go's scheduler and queue.

### Non-Goals (Explicitly Dropped)
- **Physical library management:** No stock opname (`stock_opname_tahun`, `stock_opname_monografi`, `stock_opname_eksemplar`), no physical copy tracking (`eksemplar`, `pola_eksemplar`), and no circulation/loans/returns/fines (`circulation`).
- **Public member accounts:** No `member`, `member_type`, or `user_member` tables, login flows, or member profile pages (including legacy `frontend/controllers/ProfileController.php`, which only serves member borrowing/profile).
- **Legacy dead code & unused tables:** Skip `-old.php` controllers (`MonografiController-old.php`, `VerifikasiController-old.php`), `pcounter_users`, `auth_rule`, zero-reference legacy tables (`dasar_hukum`, `putusan_terkait`, `visi_misi`, `makna_logo`, `struktur_organisasi`, `update_log`, `audit_trail`, `log_user`, `sysparam`, `_new_konfigurasi_frontend`), duplicate/legacy-RBAC/physical-library tables (`gmd_`, `item`, `lokasi`, `denda`, `peminjaman`, `detail_peminjaman`, `reservasi`, `detail_reservasi`, `stock_opname`, `stock_search_result`, `rekaman_aktif`, `report`, `role`, `previleges`, `role_previleges`, `user_member_profile`, `schema_migration`), and the `dokumen_data_subyek` SQL view.
- **The previous Next.js/Hono/Drizzle plan** (`ildis/migration_plan.md`) is treated as domain reference only, not followed.

### Anti-Goals (Failure Modes to Avoid)
- **Breaking JDIHN consumers:** Changing `idData` values, dropping required JSON keys in `feed/document.json`, or breaking `/common/dokumen/{filename}` links.
- **Non-idempotent migrations:** Running the DB or file migration twice must never duplicate rows, overwrite newer files unintentionally without a flag, or leave PostgreSQL serial/identity sequences behind `MAX(id)`.
- **Hardcoding storage backend:** Neither handlers nor migration commands may assume local filesystem paths when `FILESYSTEM_DISK=s3`, nor assume S3 when `FILESYSTEM_DISK=local`.
- **Silent data loss:** Missing legacy files, unmapped foreign keys, or invalid UTF-8/zero-dates from MySQL (`0000-00-00`) must be logged and summarized in the migration report rather than silently dropped.

---

## 3. Constraints

- **Framework & stack:** Laravel for Go `v0.4.0`, Go `1.27`, PostgreSQL (`pgx/v5`), Inertia v3 + React + TypeScript + Tailwind, Vite.
- **Database transition:** Source is MySQL/MariaDB; target is PostgreSQL. Connecting to MySQL from the migration command requires a Go MySQL driver (e.g., `github.com/go-sql-driver/mysql`) or scoped importer package.
- **Legacy timestamps & dates:** Yii 2 stores some timestamps as integer Unix epochs (`created_at`, `updated_at`) and some MySQL dates may be `0000-00-00` or empty strings. Convert Unix integers to `timestamptz` and invalid/zero dates to `NULL`.
- **Auth & RBAC (`ildis` parity):** Legacy `LoginForm.php` authenticates staff by **`username`** (not email), and legacy `auth_rule` is unused (static role → permission grants only). The `users` table must include a unique `username` column, and the login form must accept `username`.
- **Passwords:** Legacy Yii 2 `user.password_hash` uses standard bcrypt (`$2y$`/`$2a$`). Normalize `$2y$` prefix compatibility if needed by Go's `golang.org/x/crypto/bcrypt` (which natively handles `$2a$` and `$2y$` in recent versions—verify in tests).
- **Cutover model (our call):** Single maintenance-window freeze for final cutover (with `--truncate` available for clean test re-runs), rather than dual-write delta sync.
- **Concurrency & atomic feeds:** Feed generation (`document.json`) must write atomically (temp file + rename / atomic put) and refuse to overwrite an existing valid feed with an empty result.

---

## 4. Approaches Considered

| Approach | Summary | Trade-offs | Decision |
|---|---|---|---|
| **1. Clean PostgreSQL schema + built-in Go migration commands** | Idiomatic PostgreSQL schema in `ildis-go` migrations preserving legacy PKs; idempotent Go CLI commands migrate MySQL → PostgreSQL and legacy files → configured disk (`local` or `s3`) with dry-run & verification report. | More up-front table/column mapping work, requires verifying JDIHN feed parity. Yields a clean, maintainable Go codebase, repeatable cutover, and full reuse of the app's storage abstraction. | **Chosen by user** |
| **2. Mirror legacy MySQL tables verbatim in PostgreSQL** | Recreate legacy Indonesian/mixed table and column names (`document`, `data_lampiran`, etc.) in PostgreSQL and bulk-copy rows. | Faster initial port, lower risk of missing a column. Carries Yii 2 naming inconsistencies, loose types, and Unix integer timestamps into every Go model and React page forever. | Rejected |
| **3. External ETL (`pgloader` + `rclone`) outside `ildis-go`** | Use external shell tools for DB and file migration, keeping `ildis-go` purely as the web app. | Less migration code inside the repo. Harder to test end-to-end, cannot reuse Laravel for Go's `local`/`s3` disk abstraction, and splits transformation rules from app code. | Rejected |

---

## 5. Architecture & Design

### 5.1 Database Schema (PostgreSQL)

All legacy primary keys are preserved as `BIGINT`/`INTEGER` identity columns during migration, followed by `setval(...)` sequence resets so subsequent inserts never collide.

| Domain | New PostgreSQL Tables | Legacy MySQL Source Tables |
|---|---|---|
| **Auth & RBAC** | `users`, `roles`, `permissions`, `role_permissions`, `user_roles` | `user`, `auth_item`, `auth_item_child`, `auth_assignment` (`auth_rule` unused and dropped) |
| **Core Documents** | `documents`, `document_regulations`, `document_publications`, `document_court_decisions`, `document_attachments`, `document_abstracts`, `document_subjects`, `document_authors`, `document_statuses`, `document_relations`, `judicial_reviews`, `verification_notes`, `activity_logs` | `document`, `data_lampiran`, `abstrak`, `data_subyek`, `data_pengarang`, `data_status`, `document_terkait`, `peraturan_terkait`, `hasil_uji_materi`, `catatan_verifikasi`, `log_pustakawan` |
| **Reference & Taxonomy** | `document_types`, `languages`, `legal_fields`, `regions`, `provinces`, `regencies`, `districts`, `government_affairs`, `publishers`, `authors`, `author_types`, `author_categories`, `collection_types`, `keyword_types`, `classifications`, `material_designations`, `publication_frequencies`, `initiators`, `legal_statuses` | `document_type`, `bahasa`, `bidang_hukum`, `daerah`, `provinsi`, `kabupaten`, `kecamatan`, `urusan_pemerintahan`, `penerbit`, `pengarang`, `jenis_pengarang`, `tipe_pengarang`, `tipe_koleksi`, `tipe_kata_kunci`, `klasifikasi`, `gmd`, `kala_terbit`, `pemrakarsa`, `status` |
| **Legislation Formation** | `draft_regulations`, `draft_statuses`, `draft_requests` | `rancangan`, `status_rancangan`, `permohonan` |
| **Public & CMS** | `news`, `news_categories`, `guestbook_entries`, `public_feedback`, `suggestions`, `satisfaction_options`, `satisfaction_surveys`, `site_settings`, `footer_sections`, `footer_links` | `berita`, `kategori`, `buku_tamu`, `masukan_masyarakat`, `saran`, `master_kepuasan`, `survey_kepuasan`, `frontend_config`, `inisialisasi`, `footer_section`, `footer_link` |
| **Analytics** | `visitor_logs`, `visitor_stats` | `visitor_log`, `visitor_stats` |

Key schema conventions (builder calls unless overridden):
- **English naming:** All new PostgreSQL table names and column names MUST be in English (`snake_case`). Indonesian names are kept only where required for external compatibility (e.g., JDIHN `document.json` field keys and the `/common/dokumen/{filename}` compatibility route).
- **Class-Table Inheritance for `documents` (replacing the legacy 64-column God Table):** Keep `documents` lean (~24 shared columns: `id`, `document_type_code`, `document_type_id`, `title`, `slug`, `teu`, `publication_year`, `publication_place`, `publisher_id`, `language_id`, `legal_field_id`, `legal_status_id`, `source`, `abstract`, `cover_image`, `label`, `is_published`, `is_featured`, `is_hidden`, `view_count`, `download_count`, `search_vector`, timestamps/audit), drop the 3 physical-library columns (`tipe_koleksi_nomor_eksemplar`, `pola_nomor_eksemplar`, `jumlah_eksemplar`), and split type-specific fields into 1:1 subtype tables whose PK is `document_id BIGINT PRIMARY KEY REFERENCES documents(id) ON DELETE CASCADE`:
  - `document_regulations` (`tipe_dokumen = 1`: `regulation_number`, `enacted_date`, `promulgated_date`, `read_date`, `initiative`, `initiator_id`, `signatory`, `government_affair_id`, `region_id`, `status_note`, `last_status`).
  - `document_publications` (`tipe_dokumen IN (2, 3)`: `call_number`, `edition`, `printing`, `isbn`, `physical_description`, `series_title`, `specific_detail_info`, `book_registration_number`, `classification_id`, `material_designation_id`, `publication_frequency_id`, `acquisition_source`, `responsibility_statement`).
  - `document_court_decisions` (`tipe_dokumen = 4`: `court_institution`, `applicant`, `respondent`, `case_type`, `sub_classification`, `verdict_status`, `final_and_binding`).
- **Normalized foreign keys:** All reference columns on `documents` and its subtype tables use real FK columns (`document_type_id`, `language_id`, `legal_field_id`, `publisher_id`, `government_affair_id`, `initiator_id`, `legal_status_id`, `classification_id`, `material_designation_id`, `publication_frequency_id`, `region_id`). Map legacy text values to reference IDs during `ildis:migrate-db` (upserting missing reference rows or logging unmapped values).
- **Unified document relations:** Replace `document_terkait` and `peraturan_terkait` with a single `document_relations` table (`source_document_id`, `target_document_id`, `relation_type` with `CHECK` constraint, `note`, `sort_order`).
- **Typed `document_statuses`:** Use nullable `target_document_id BIGINT REFERENCES documents(id) ON DELETE SET NULL` plus `target_reference_text TEXT` fallback for non-numeric legacy `id_dokumen_target` values.
- **Real booleans & audit FKs:** Convert `is_publish`, `promosikan_ke_beranda`, and `sembunyikan_di_opac` to booleans (`is_published`, `is_featured`, `is_hidden`). Standardize `created_at` / `updated_at` to `TIMESTAMPTZ` everywhere (fixing `data_pengarang`'s `DATE`) and `created_by` / `updated_by` to nullable `BIGINT REFERENCES users(id) ON DELETE SET NULL`.
- **Strict FKs & cascades:** Add `FOREIGN KEY (document_id) REFERENCES documents(id) ON DELETE CASCADE` and explicit indexes on all owned child tables (`document_attachments`, `document_abstracts`, `document_subjects`, `document_authors`, `document_statuses`, `document_relations`, `judicial_reviews`, `verification_notes`).
- **`documents` constraints & partial indexes:** `document_type_code` (`smallint` with `CHECK (document_type_code IN (1,2,3,4))`), unique partial index on `(slug) WHERE slug IS NOT NULL`, partial browse index on `(document_type_code, publication_year DESC) WHERE is_published = true`.
- **`visitor_stats` uniqueness:** Use `VARCHAR` + `CHECK` instead of PostgreSQL `ENUM`, and `UNIQUE NULLS NOT DISTINCT (stat_type, stat_date, document_id)` (PostgreSQL 15+) so site-wide rollups with `document_id IS NULL` never duplicate.
- **Full-text search (our call):** Maintain `documents.search_vector` as a **regular `tsvector` column** (not a generated column, since PostgreSQL generated columns cannot reference child/subtype tables) updated by application code on document/subtype/subject/abstract writes and backfilled by `ildis:migrate-db` / a rebuild command. Enable `pg_trgm` and `unaccent`, pairing a GIN index on `documents.search_vector` with `pg_trgm` GIN indexes on `documents.title` and `document_regulations.regulation_number` for exact/substring regulation lookups.
- `users` includes unique `username` (primary login identifier), nullable/indexed `email`, `status` (`smallint`: `10` active, `0` disabled/deleted), `suspended_until`, `avatar_path`, and bcrypt `password_hash`.
- Store **relative storage keys** (e.g., `dokumen/<filename>`, `news/<filename>`, `avatars/<filename>`) in DB columns rather than full URLs or OS paths, so switching between `local` and `s3` disks requires zero database updates.

### 5.2 Storage Abstraction & Legacy URL Compatibility

- Configure Laravel for Go filesystem disks driven by environment variables (`FILESYSTEM_DISK=local|s3`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_DEFAULT_REGION`, `AWS_BUCKET`, `AWS_ENDPOINT`, `AWS_USE_PATH_STYLE_ENDPOINT`). Note: add `AWS_ENDPOINT` to `.env.example` / config if S3-compatible providers (MinIO, R2) need custom endpoints.
- **Key layout on the configured disk:**
  - `dokumen/<filename>` — legacy `common/dokumen/` (attachments, abstracts, PDFs)
  - `uploads/backend/<relative-path>` — legacy `backend/web/uploads/`
  - `uploads/frontend/<relative-path>` — legacy `frontend/web/uploads/`
  - `images/<relative-path>` — legacy `images/` site assets
  - `feed/document.json` — generated JDIHN feed (written atomically)
- **Compatibility & access-controlled routes:**
  - `GET /common/dokumen/{filename}` looks up the file's owning document(s) in `document_attachments` / `document_abstracts`. If linked to an **unpublished** document (and caller lacks authenticated admin/staff permission), return `403`/`404` and **never** expose a public S3 redirect. For published documents, stream from the active disk (`local` or `s3`) with appropriate `Content-Type` and caching headers—or redirect only to a short-lived signed/public URL when confirmed published.
  - `GET /feed/document.json` serves the generated feed from the active disk (or local feed volume).
  - Path traversal protection (`filepath.Clean` / reject `..` and absolute paths) on all file-serving routes.
  - Use a private S3 bucket by default so unpublished files can never be accessed directly via bucket URLs.

### 5.3 Built-In Migration Commands (`commands/`)

Three focused console commands (plus an orchestrator) built using Laravel for Go's command runner:

1. **`ildis:migrate-db`**
   - Flags: `--source-dsn=<mysql-dsn>`, `--dry-run`, `--only=<tables>`, `--skip=<tables>`, `--batch-size=500`, `--truncate` (optional, off by default).
   - Executes tables in strict foreign-key dependency order:
     1. Users & RBAC
     2. Reference/taxonomy tables
     3. Core `documents` + 1:1 subtype tables (`document_regulations`, `document_publications`, `document_court_decisions`, partitioned by `tipe_dokumen`)
     4. Document children (`document_attachments`, `document_abstracts`, `document_subjects`, `document_authors`, `document_statuses`, `related_documents`, `related_regulations`, `judicial_reviews`, `verification_notes`, `activity_logs`)
     5. Legislation formation (`draft_statuses`, `draft_regulations`, `draft_requests`)
     6. Public/CMS (`news_categories`, `news`, `site_settings`, `footer_sections`, `footer_links`, `guestbook_entries`, `public_feedback`, `suggestions`, `satisfaction_options`, `satisfaction_surveys`)
     7. Analytics (`visitor_logs`, `visitor_stats`)
   - Uses **PostgreSQL `COPY` staging** (`pgx.CopyFrom` into a temp staging table, then `INSERT ... SELECT ... ON CONFLICT (id) DO UPDATE`) for high-throughput bulk loading on large tables (such as `documents`, `visitor_logs`, and `visitor_stats`) while keeping re-runs idempotent.
   - Handles MySQL quirks: `0000-00-00` / zero timestamps → `NULL`, Unix int epochs → `timestamptz`, integer booleans (`0`/`1`) → `bool`, orphaned FKs logged and nulled/skipped based on column nullability.
   - Rebuilds `documents.search_vector` and resets all PostgreSQL sequences (`setval(pg_get_serial_sequence(...), COALESCE(MAX(id), 1))`) after import.
   - Outputs a summary table: source count, inserted/updated count, skipped count, and warnings/errors. Returns non-zero exit code on unrecoverable errors.

2. **`ildis:migrate-files`**
   - Flags: `--source-root=<path-to-ildis>`, `--disk=local|s3` (defaults to `FILESYSTEM_DISK`), `--dry-run`, `--overwrite`, `--concurrency=4`, `--verify-db`.
   - Walks legacy directories (`common/dokumen`, `backend/web/uploads`, `frontend/web/uploads`, `images`) and streams each file to the mapped key on the target disk.
   - Skips existing files of identical size unless `--overwrite` is passed (idempotent).
   - With `--verify-db`, cross-checks `document_attachments`, `document_abstracts`, `news`, and `users.avatar_path` against keys on the target disk and prints a missing-file report (without failing the copy step).
   - Can also be dispatched as a queued job for very large attachment sets.

3. **`ildis:migrate`**
   - Orchestrates `ildis:migrate-db` followed by `ildis:migrate-files --verify-db`, passing through `--dry-run`, `--source-dsn`, `--source-root`, and `--disk`.

### 5.4 Scheduled & Console Jobs (`commands/` & `jobs/`)

| Command / Job | Schedule | Purpose |
|---|---|---|
| `feed:generate-document` | Periodic (e.g., hourly / on publish event) | Builds JDIHN `document.json` from published documents with exact legacy JSON field names (`idData`, `tahun_pengundangan`, `tanggal_penetapan`, `tanggal_pengundangan`, `jenis`, `noPeraturan`, `judul`, `noPanggil`, `singkatanJenis`, `tempatTerbit`, `penerbit`, `deskripsiFisik`, `sumber`, `isbn`, `status`, `bahasa`, `bidangHukum`, `teuBadan`, `nomorIndukBuku`, `abstrak`, `urlAbstrak`, `urlDetailPeraturan`, `fileDownload`, `urlDownload`, `subjek`, `operasi`, `display`, `last_updated`). Refuses to overwrite with empty output. |
| `feed:export-document` | On-demand CLI | Filtered export (`--tipe`, `--type-id`, `--date-field`, `--from`, `--to`, `--output`, `--yes`) matching legacy `FeedController::actionExportDocument`. |
| `visitor:aggregate` | Daily / periodic | Rebuilds daily, weekly, monthly, yearly, and all-time rollups in `visitor_stats` from `visitor_logs` inside a lock. |
| `document:backfill-slugs` | On-demand / post-migration | Populates missing `documents.slug` values. |
| `document:normalize-slugs` | On-demand | Regenerates missing or overly long (`>60` char) slugs for WAF safety. |
| `user:create` | On-demand CLI | Creates an admin/staff user non-interactively (`--username`, `--email`, `--password`, `--role`). |

### 5.5 Web Application Structure (Laravel for Go + Inertia React)

- **Public routes (`routes/web.go`, `resources/js/pages/public/`):** Clean, modern slug-based URLs: Home (`/`), document listing & full-text search (`/dokumen`, `/peraturan`, `/monografi`, `/artikel`, `/putusan`, filtered by type, year, status, legal field, subject), document detail (`/dokumen/{slug}`, `/peraturan/{slug}`, `/monografi/{slug}`, `/artikel/{slug}`, `/putusan/{slug}`), attachment download, **legislation formation (`/pembentukan-puu`, `/pembentukan-puu/{slug}`)**, news (`/berita`, `/berita/{slug}`), profile/static pages, statistics dashboard, sitemap XML (`/sitemap.xml`), guestbook, public feedback, satisfaction survey.
- **Admin routes (`/admin/*`, auth + RBAC policy middleware, `resources/js/pages/admin/`):** Dashboard, documents CRUD (peraturan/monografi/artikel/putusan) with attachment uploads & verification/publish workflow, legislation formation (`pembentukan PUU`) CRUD, news & categories, reference/taxonomy CRUD, public submissions moderation, site settings & footer management, users & roles/permissions management, verification logs, activity logs, visitor reports, and manual feed regeneration trigger.
- **Handlers:** Lean, resource-oriented handler packages under `handlers/` following `AGENTS.md` conventions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`).

### 5.6 Testing Strategy

- Feature tests under `tests/feature/` using `tests.New(t)` covering auth/RBAC, document CRUD & publishing, attachment upload/download on local disk (and disk abstraction), `/common/dokumen/{filename}` compatibility route (including path-traversal rejection), public search, and admin submission workflows.
- Direct tests for `feed:generate-document` (asserting exact JDIHN JSON field parity and empty-result safety), `visitor:aggregate`, `document:backfill-slugs`, `document:normalize-slugs`, and migration transformation helpers (zero dates, Unix timestamps, bcrypt hashes, idempotent upserts, sequence resets).
- Run `go test ./...`, `go vet ./...`, `npm run types:check`, and `npm run build` as verification gates during implementation.

---

## 6. Left to the Builder

- Exact column-by-column inspection of every legacy table via `mysqldump`/migrations during migration writing (specifically checking whether `gmd` or `permohonan` contain active digital-document data worth migrating).
- Exact RBAC role names and permission matrix extracted from legacy `auth_item` / `auth_item_child` seeds.
- Visual design and component library choices for the Inertia/React public and admin pages (matching existing Tailwind setup in `ildis-go`).
- Whether to also expose a queued admin UI trigger for `ildis:migrate-files` / `feed:generate-document` after the core CLI commands are working.
- Choosing the exact S3-compatible test double/mock used in automated tests (e.g., in-memory disk or local disk fake vs MinIO in CI).
