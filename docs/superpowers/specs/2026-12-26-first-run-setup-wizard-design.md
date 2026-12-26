# First-Run Setup Wizard & Institution-Driven Regulation Naming

**Date:** 2026-12-26
**Status:** Draft (pending approval)

## Intent & Why

Fresh installations of ILDIS Go (whether via Docker or native binary) currently boot into an empty database with no onboarding flow—requiring either manual database seeding or running CLI migration commands before the app is usable.

In addition, JDIH institutions publishing to the national JDIHN hub must name every local regulation consistently (for example, `Peraturan Bupati Bogor Nomor 12 Tahun 2026 tentang ...` rather than generic `Peraturan Kabupaten` or manually re-typing the full prefix on every document).

This feature introduces:
1. A web-based **first-run setup wizard** (`/setup`) supporting both **Fresh Installation** and **Migration Installation** (from legacy Yii 2 / MySQL ILDIS), where **both** modes require selecting the institution's JDIHN `member_type`.
2. **Institution-aware regulation seeding and document title auto-generation**, so staff immediately get the right standard regulation types pinned at the top of the document form and have institution-level regulation titles pre-filled accurately for JDIHN—while keeping JDIHN's `jenis` field standardized and leaving national-level documents untouched.

## Goals

- Work identically for Docker and native deployments with zero interactive CLI prompts.
- Support two installation modes in the `/setup` wizard:
  - **Fresh Installation (`fresh`):** Create the first `superadmin` user, choose `member_type` and `institution_name`, enter contact details and address, and seed baseline data (RBAC roles & permissions, Indonesian language, standard legal statuses, 4 root document types, institution regulation types, and common national regulation types).
  - **Migration Installation (`migration`):** Connect to a legacy Yii 2 MySQL database (and optional legacy files directory), test the connection, choose `member_type` and confirm `institution_name`, import legacy data via the existing `services/migration` importer, save `member_type`, and ensure the institution's regulation types are available without disrupting migrated data.
- Use **English** for all tables, columns, new setting keys, catalog keys, request/form attributes, and Inertia props.
- Keep `document_types.name` standardized for JDIHN feed compatibility (`PERATURAN BUPATI`, `PERATURAN DAERAH KABUPATEN`, etc.) while automatically composing institution-specific document titles (`Peraturan Bupati Bogor Nomor ... Tahun ... tentang ...`).
- Pin the institution's own regulation types at the top of the regulation type selector in the admin document form, followed by national-level regulation types.
- **Never** auto-generate titles for national-level regulations (e.g., *Undang-Undang*, *Peraturan Pemerintah*, *Peraturan Presiden*) or non-regulation document types (Monografi, Artikel, Putusan).
- Leave already-initialized databases (that already have users) completely uninterrupted, while allowing admins to configure `member_type` later in Admin Site Settings.

## Non-Goals

- Multi-tenant / multi-institution support within a single app instance.
- Retroactively renaming existing documents when an admin later changes `member_type` or `institution_name` in Site Settings.
- Automatically modifying or deleting existing `document_types` rows when `member_type` is changed later in Site Settings (admins manage custom types in `/admin/document-types`).
- PostgreSQL database connection configuration in the web wizard (Postgres env vars and migrations are still handled before app boot).

## Anti-Goals

- **No hardcoded default admin credentials** on fresh installs.
- **No non-standard `jenis` values in the JDIHN feed** (e.g., sending `Peraturan Bupati Bogor` as `jenis` instead of `PERATURAN BUPATI`).
- **No hijacking of existing installations** or health-check endpoints (`/up`).
- **No ReUI components** (must use installed shadcn/ui components in `@/components/ui`, per workspace rules).

## Constraints

- **Stack:** Laravel for Go (`go.laravel.com`), PostgreSQL, Inertia v3 + React + TypeScript + Tailwind, shadcn/ui (`@/components/ui`).
- **Naming Convention:** All tables, columns, Go types/fields, JSON/form attributes, Inertia props, catalog keys, and new `site_settings` keys must be in **English**. Existing legacy `site_settings.key` values (`instansi`, `kontak-alamat-footer`, `kontak-nomor-footer`, `kontak-email-footer`) remain supported for backward compatibility with legacy imports and existing pages, while new keys (`member_type`, `website`, `install_mode`) use English.
- **Schema:** Minimize schema churn—reuse `site_settings` and `document_types` without adding new tables.
- **Concurrency & Security:** `/setup` and `/setup/test-mysql` must only be accessible when `users` count is `0`. Once a user exists, all `/setup*` routes must reject/redirect so a third party cannot re-run setup, probe MySQL connections, or create another superadmin. Concurrent `POST /setup` requests must not create duplicate admins or fail mid-seed.
- **Docker Healthcheck:** `/up` must continue returning 200 OK even before setup is completed so container orchestrators do not kill the container during onboarding.

## Approaches Considered

### Approach A: Code-Defined Institution Catalog + Existing `site_settings` & `document_types` (Selected)
- Maintain a declarative Go catalog of the 15 JDIHN member types (with English keys), each specifying its institution-specific regulation types, name-normalization rules, and title prefix templates, plus a shared list of national-level regulation types marked `IsNational: true`.
- Store `member_type`, `website`, and `install_mode` in `site_settings` alongside the existing institution/contact settings.
- Reuse the existing `services/migration` package (`migration.RunDB` and `migration.SyncFiles`) for the Migration Installation path.
- Pass computed pinning and title-prefix rules from Go to the admin document form as Inertia props.
- **Tradeoffs:** Zero new tables or migrations, single source of truth shared across the wizard, Site Settings, and Document Form, and editing the institution name in Site Settings immediately updates future title suggestions. Custom regulation types added manually later won't have auto-title templates unless extended later.

### Approach B: Database-Backed `title_template`, `is_national`, and `sort_order` Columns on `document_types`
- Add columns to `document_types` via migration, populate them during the wizard, and expose them in `/admin/document-types` CRUD.
- **Tradeoffs:** Allows admins to customize auto-title templates per manually added regulation type, but adds schema migration + CRUD surface area and requires syncing templates whenever the institution name changes in Site Settings.

### Rejected: Interactive CLI Installer (`laravel install`)
- Ruled out because interactive stdin prompts are awkward in Docker containers and do not provide the requested web wizard experience.

**Why Approach A was selected:** It keeps the schema lean, guarantees consistent JDIHN naming across all 15 member types, reuses the existing migration engine directly, and keeps Site Settings and Document Form title suggestions automatically in sync.

---

## Detailed Design

### 1. Fresh-Install Detection & Setup Middleware

- **Setup state:** The app is considered "uninitialized" when the `users` table has `0` rows.
- **Middleware:** Add a web middleware registered in `bootstrap/app.go`:
  - Fast path: once setup is confirmed complete (at least 1 user exists), cache that boolean in memory (atomic bool) so normal requests incur zero DB queries, with a reset helper for tests.
  - When uninitialized:
    - Allow `/setup` (`GET` and `POST`), `/setup/test-mysql` (`POST`), `/up` (healthcheck), and static assets (`/build/`, `/images/`, `/favicon.ico`, etc.).
    - Redirect all other `GET` web requests (including `/`, `/login`, `/admin`, etc.) to `/setup` (`302 Found`).
  - When initialized (1+ users exist):
    - `GET /setup`, `POST /setup`, and `POST /setup/test-mysql` redirect to `/login` (if guest) or `/admin` (if authenticated) — never allowing re-submission or MySQL probing.

### 2. Multi-Step Setup Wizard (`/setup`)

Rendered as a standalone Inertia page (`resources/js/pages/setup/Wizard.tsx`) with a step indicator and Next / Back navigation, using installed shadcn/ui components (`Card`, `Field`, `Input`, `Textarea`, `Select`/`Combobox`, `Button`, `RadioGroup` or selectable cards).

All form attributes use English names:

#### Step 1 — Installation Mode (Both Paths)
- `install_mode`: `"fresh"` | `"migration"`
  - **Fresh Installation:** Start a brand-new JDIH portal from scratch.
  - **Migration Installation:** Import data from an existing legacy ILDIS (Yii 2 / MySQL) installation.

#### Path A: Fresh Installation (`install_mode = "fresh"`)

- **Step 2 — Administrator Account:**
  - `name` (required, max 255)
  - `username` (required, max 100, alphanumeric/underscore/dash)
  - `email` (required, valid email, max 255)
  - `password` (required, min 8)
  - `password_confirmation` (must match `password`)

- **Step 3 — Member Type & Institution Identity:**
  - `member_type` (required, one of the 15 English catalog keys)
  - `institution_name` (required, max 255; contextual placeholder/helper based on selected `member_type`, e.g., *"Example: Bogor or Kabupaten Bogor"* for Regency Government)
  - **Live Preview panel:** Displays the resolved portal display name (e.g., `JDIH Pemerintah Kabupaten Bogor`) and sample generated regulation title prefixes (e.g., `Peraturan Daerah Kabupaten Bogor`, `Peraturan Bupati Bogor`, `Keputusan Bupati Bogor`).

- **Step 4 — Contact & Address:**
  - `address` (required, textarea)
  - `phone` (optional, max 100)
  - `institution_email` (optional, valid email, max 255)
  - `website` (optional, valid `http`/`https` URL, max 500)

- **Atomic Completion (`POST /setup` with `install_mode = "fresh"`):**
  Runs inside a single PostgreSQL transaction (re-checking `COUNT(*) FROM users == 0` under a lock to prevent races):
  1. Seed RBAC roles and permissions (`models.RolePermissions` / `models.AppPermissions`).
  2. Create the first active user via `actions.CreateUser` with role `superadmin`.
  3. Upsert `site_settings`:
     - `install_mode` → `"fresh"`
     - `member_type` → selected English catalog key (e.g. `regency_government`)
     - `instansi` → formatted institution display name
     - `kontak-alamat-footer` → `address`
     - `kontak-nomor-footer` → `phone`
     - `kontak-email-footer` → `institution_email`
     - `website` → `website`
  4. Seed baseline reference data (idempotently):
     - `languages`: `Indonesia`
     - `legal_statuses`: `Berlaku`, `Tidak Berlaku`
     - `document_types` root rows (IDs 1–4):
       - `1`: `PERATURAN PERUNDANG-UNDANGAN`
       - `2`: `MONOGRAFI HUKUM`
       - `3`: `ARTIKEL/MAJALAH HUKUM`
       - `4`: `PUTUSAN`
     - `document_types` child rows under root `1`:
       - All institution-specific regulation types for the selected `member_type`.
       - All common national regulation types (Section 3).
  5. Authenticate the newly created `superadmin` into the current session and redirect to `/admin`.

#### Path B: Migration Installation (`install_mode = "migration"`)

- **Step 2 — Legacy MySQL Source:**
  - `mysql_host` (required, e.g. `127.0.0.1` or Docker service hostname)
  - `mysql_port` (required, default `3306`)
  - `mysql_database` (required)
  - `mysql_username` (required)
  - `mysql_password` (optional)
  - `legacy_files_path` (optional filesystem path to legacy Yii 2 repo root for document/image file sync)
  - **Test Connection (`POST /setup/test-mysql`):** Opens a short-timeout MySQL connection, verifies required legacy tables exist, and returns JSON with `{ ok, summary: { users_count, documents_count, detected_institution_name } }` so Step 3 can pre-fill `institution_name` when detected from legacy `frontend_config`.

- **Step 3 — Member Type & Institution Identity (Required):**
  - `member_type` (required, one of the 15 English catalog keys)
  - `institution_name` (required, pre-filled from legacy `frontend_config` if detected, editable)
  - **Live Preview panel:** Same preview of portal name and sample generated regulation title prefixes.

- **Step 4 — Administrator Account & Review:**
  - Toggle/option `create_admin` (boolean):
    - If legacy DB has `0` users, creating a new `superadmin` is required.
    - If legacy DB already has users, the installer can either sign in with their migrated account after setup or opt to create a new `superadmin` account (`name`, `username`, `email`, `password`, `password_confirmation`) as part of migration.
  - Shows a summary of what will be migrated (MySQL host/database, optional files path, selected `member_type`, `institution_name`).

- **Completion (`POST /setup` with `install_mode = "migration"`):**
  1. Verify `COUNT(*) FROM users == 0` (guarded against concurrent setup runs).
  2. Run `migration.RunDB` using the provided MySQL DSN (with `BatchSize: 500`, `Truncate: false`).
  3. If `legacy_files_path` is provided, run `migration.SyncFiles` against the configured storage disk.
  4. Upsert `site_settings`:
     - `install_mode` → `"migration"`
     - `member_type` → selected English catalog key
     - `instansi` → `institution_name` (if provided/edited)
  5. Ensure baseline RBAC roles/permissions and the selected `member_type`'s regulation types exist in `document_types` (insert only missing ones; never delete or overwrite migrated `document_types`).
  6. If `create_admin` is enabled (or migrated user count is 0), create the new `superadmin` via `actions.CreateUser`, log them in, and redirect to `/admin`. Otherwise, redirect to `/login` with a flash message confirming migration succeeded so they can sign in with their migrated credentials.

### 3. Institution Catalog (15 JDIHN Member Types) & Naming Rules

All 15 member types from the JDIHN standard, keyed in **English**:

| `member_type` Key | Display Label | Short-Name Normalization (strips redundant prefixes) | Institution Regulation Types (`document_types.name` / `abbreviation`) | Auto-Title Prefix Pattern |
|---|---|---|---|---|
| `ministry` | JDIH Kementerian | Strips `JDIH `, `Kementerian ` | `PERATURAN MENTERI` (`PERMEN`), `KEPUTUSAN MENTERI` (`KEPMEN`), `INSTRUKSI MENTERI` (`INMEN`), `PERATURAN BERSAMA MENTERI` (`PBM`), `PERATURAN ESELON 1` (`PERATURAN ESELON 1`), `KEPUTUSAN ESELON 1` (`KEPUTUSAN ESELON 1`) | `Peraturan Menteri {{short}}`, `Keputusan Menteri {{short}}`, `Instruksi Menteri {{short}}`, `Peraturan Bersama Menteri {{short}}`, `Peraturan Eselon 1 Kementerian {{short}}`, `Keputusan Eselon 1 Kementerian {{short}}` |
| `state_institution_secretariat` | JDIH Sekretariat Lembaga Negara | Strips `JDIH `, `Sekretariat Jenderal `, `Sekretariat ` | `PERATURAN LEMBAGA NEGARA` (`PERATURAN LEMBAGA NEGARA`), `KEPUTUSAN` (`KEPUTUSAN`), `PERATURAN SEKRETARIS JENDERAL` (`PERSEKJEN`) | `Peraturan {{short}}`, `Keputusan {{short}}`, `Peraturan Sekretaris Jenderal {{short}}` |
| `non_ministerial_agency` | JDIH Lembaga Pemerintah Non Kementerian | Strips `JDIH ` | `PERATURAN BADAN` (`PERBAN`), `PERATURAN LEMBAGA` (`PERLEM`), `PERATURAN KEPALA` (`PERKA`), `KEPUTUSAN` (`KEPUTUSAN`) | `Peraturan {{short}}`, `Peraturan {{short}}`, `Peraturan Kepala {{short}}`, `Keputusan Kepala {{short}}` |
| `provincial_government` | JDIH Pemerintah Provinsi | Strips `JDIH `, `Pemerintah `, `Provinsi ` | `PERATURAN DAERAH PROVINSI` (`PERDA`), `PERATURAN GUBERNUR` (`PERGUB`), `KEPUTUSAN GUBERNUR` (`KEPGUB`), `INSTRUKSI GUBERNUR` (`INGUB`) | `Peraturan Daerah Provinsi {{short}}`, `Peraturan Gubernur {{short}}`, `Keputusan Gubernur {{short}}`, `Instruksi Gubernur {{short}}` |
| `regency_government` | JDIH Pemerintah Kabupaten | Strips `JDIH `, `Pemerintah `, `Kabupaten `, `Kab. ` | `PERATURAN DAERAH KABUPATEN` (`PERDA`), `PERATURAN BUPATI` (`PERBUP`), `KEPUTUSAN BUPATI` (`KEPBUP`), `INSTRUKSI BUPATI` (`INBUP`) | `Peraturan Daerah Kabupaten {{short}}`, `Peraturan Bupati {{short}}`, `Keputusan Bupati {{short}}`, `Instruksi Bupati {{short}}` |
| `city_government` | JDIH Pemerintah Kota | Strips `JDIH `, `Pemerintah `, `Kota ` | `PERATURAN DAERAH KOTA` (`PERDA`), `PERATURAN WALIKOTA` (`PERWALI`), `KEPUTUSAN WALIKOTA` (`KEPWALI`), `INSTRUKSI WALIKOTA` (`INWALI`) | `Peraturan Daerah Kota {{short}}`, `Peraturan Walikota {{short}}`, `Keputusan Walikota {{short}}`, `Instruksi Walikota {{short}}` |
| `provincial_parliament` | JDIH DPRD Provinsi | Strips `JDIH `, `Sekretariat `, `DPRD `, `Provinsi ` | `PERATURAN DPRD PROVINSI` (`PERDPRD`), `KEPUTUSAN DPRD` (`KEPDPRD`), `KEPUTUSAN PIMPINAN DPRD` (`KEPPIM DPRD`) | `Peraturan DPRD Provinsi {{short}}`, `Keputusan DPRD Provinsi {{short}}`, `Keputusan Pimpinan DPRD Provinsi {{short}}` |
| `regency_parliament` | JDIH DPRD Kabupaten | Strips `JDIH `, `Sekretariat `, `DPRD `, `Kabupaten `, `Kab. ` | `PERATURAN DPRD KABUPATEN` (`PERDPRD`), `KEPUTUSAN DPRD` (`KEPDPRD`), `KEPUTUSAN PIMPINAN DPRD` (`KEPPIM DPRD`) | `Peraturan DPRD Kabupaten {{short}}`, `Keputusan DPRD Kabupaten {{short}}`, `Keputusan Pimpinan DPRD Kabupaten {{short}}` |
| `city_parliament` | JDIH DPRD Kota | Strips `JDIH `, `Sekretariat `, `DPRD `, `Kota ` | `PERATURAN DPRD KOTA` (`PERDPRD`), `KEPUTUSAN DPRD` (`KEPDPRD`), `KEPUTUSAN PIMPINAN DPRD` (`KEPPIM DPRD`) | `Peraturan DPRD Kota {{short}}`, `Keputusan DPRD Kota {{short}}`, `Keputusan Pimpinan DPRD Kota {{short}}` |
| `law_library` | JDIH Perpustakaan Hukum | Strips `JDIH `, `Perpustakaan Hukum ` | `PERATURAN REKTOR` (`PERREK`), `KEPUTUSAN REKTOR` (`KEPREK`), `PERATURAN SENAT` (`PERSENAT`) | `Peraturan Rektor {{short}}`, `Keputusan Rektor {{short}}`, `Peraturan Senat {{short}}` |
| `other_institution` | JDIH Lembaga Lain | Strips `JDIH ` | `PERATURAN LEMBAGA` (`PERLEM`), `KEPUTUSAN` (`KEPUTUSAN`), `INSTRUKSI` (`INSTRUKSI`) | `Peraturan {{short}}`, `Keputusan {{short}}`, `Instruksi {{short}}` |
| `ministry_law_echelon_1` | JDIH Unit Eselon 1 Kemenkumham | Strips `JDIH ` | `PERATURAN ESELON 1` (`PERATURAN ESELON 1`), `KEPUTUSAN ESELON 1` (`KEPUTUSAN ESELON 1`), `SURAT EDARAN` (`SE`) | `Peraturan {{short}}`, `Keputusan {{short}}`, `Surat Edaran {{short}}` |
| `ministry_law_regional_office` | JDIH Kantor Wilayah Kemenkumham | Strips `JDIH `, `Kantor Wilayah `, `Kanwil `, `Kemenkumham ` | `KEPUTUSAN KEPALA KANTOR WILAYAH` (`KEPKANWIL`), `SURAT EDARAN` (`SE`) | `Keputusan Kepala Kantor Wilayah Kemenkumham {{short}}`, `Surat Edaran Kepala Kantor Wilayah Kemenkumham {{short}}` |
| `non_structural_agency` | JDIH Lembaga Non Struktural | Strips `JDIH ` | `PERATURAN BADAN` (`PERBAN`), `PERATURAN KOMISI` (`PERKOM`), `PERATURAN DEWAN` (`PERWAN`), `PERATURAN LEMBAGA` (`PERLEM`), `PERATURAN KOMITE` (`PERKOMITE`), `KEPUTUSAN` (`KEPUTUSAN`) | `Peraturan {{short}}`, `Peraturan {{short}}`, `Peraturan {{short}}`, `Peraturan {{short}}`, `Peraturan {{short}}`, `Keputusan {{short}}` |
| `ministry_law_technical_unit` | JDIH Unit Pelaksana Teknis Kemenkumham | Strips `JDIH ` | `KEPUTUSAN KEPALA UPT` (`KEPKA UPT`), `SURAT EDARAN` (`SE`) | `Keputusan Kepala {{short}}`, `Surat Edaran Kepala {{short}}` |

**Common National-Level Regulation Types** (seeded below institution types for every member type; marked `IsNational: true`):
1. `UNDANG-UNDANG DASAR` (`UUD`)
2. `KETETAPAN MPR` (`TAP MPR`)
3. `UNDANG-UNDANG` (`UU`)
4. `PERATURAN PEMERINTAH PENGGANTI UNDANG-UNDANG` (`PERPPU`)
5. `PERATURAN PEMERINTAH` (`PP`)
6. `PERATURAN PRESIDEN` (`PERPRES`)
7. `KEPUTUSAN PRESIDEN` (`KEPPRES`)
8. `INSTRUKSI PRESIDEN` (`INPRES`)

> **Note on Indonesian regulation names:** While all table names, columns, setting keys, catalog keys, and attributes are in **English**, the `document_types.name` values and generated regulation titles themselves remain in official Indonesian legal terminology as required by JDIHN (e.g., `PERATURAN BUPATI`, `Peraturan Bupati Bogor Nomor 12 Tahun 2026 tentang ...`).

### 4. Document Form Pinning & Auto-Title Generation

- **Backend props (`handlers/admin/documents/documents.go`):**
  - Load `member_type` and `instansi` from `site_settings`.
  - Compute a lightweight `regulation_naming` Inertia prop (English attributes):
    - `pinned_names`: ordered slice of the institution's regulation type names, used to sort them at the top of the `Jenis Peraturan` dropdown ahead of national types.
    - `title_prefixes`: map of `document_types.name` → resolved title prefix (e.g. `"PERATURAN BUPATI": "Peraturan Bupati Bogor"`). **National-level regulation types are omitted from `title_prefixes`.**
- **Frontend behavior (`resources/js/components/DocumentFormFields.tsx`):**
  - **Pinning:** Sort `Jenis Peraturan` options using `regulation_naming.pinned_names` first, followed by the standard national types (`UNDANG-UNDANG`, `PERATURAN PEMERINTAH`, `PERATURAN PRESIDEN`, etc.), then alphabetical for any other custom types.
  - **Auto-title composition (Create mode only, non-national regulations only):**
    - Track whether the title has been manually edited (`titleDirty`, initialized to `true` in Edit mode or when `data.title` is already non-empty on mount, `false` on a blank Create form).
    - When `document_type_code === 1` (Peraturan) and `!titleDirty`:
      - Look up `prefix = regulation_naming.title_prefixes[selectedTypeName]`.
      - If no prefix exists (e.g. national-level regulation like *Undang-Undang*, *Peraturan Pemerintah*, *Peraturan Presiden*, or a custom type without a rule): **do nothing** — do not auto-generate or overwrite `title`.
      - If a prefix exists, compose:
        - `<prefix>`
        - + ` Nomor <regulation_number>` (if `regulation_number.trim()` is non-empty)
        - + ` Tahun <publication_year>` (if `publication_year.trim()` is non-empty)
        - + ` tentang `
      - As soon as the user manually edits the title textarea, set `titleDirty = true` so subsequent edits to number/year do not clobber their typed title. (If the user clears the title completely back to empty, `titleDirty` resets to `false`.)

### 5. Admin Site Settings Integration (`/admin/cms/settings`)

- Add two fields to `handlers/admin/cms/settings.go` (and render `select` kind in `resources/js/pages/admin/cms/Settings.tsx`):
  - `member_type` (under `identitas` group, select dropdown with the 15 JDIHN member types)
  - `website` (under `kontak` group, optional HTTP/HTTPS URL)
- Expose `website` in `services/site/site.go` `Props`.
- Changing `member_type` or `instansi` in Site Settings updates `site_settings` immediately, dynamically updating future document title prefixes without modifying existing documents.

## What's Left to the Builder

- Exact Go package/file organization (e.g. `services/institution/`, `handlers/setup/`, middleware placement in `bootstrap/app.go`) matching existing project conventions in `AGENTS.md`.
- Visual layout/polish of the 4-step wizard using installed `@/components/ui` components.
- How the in-memory setup-complete flag resets cleanly in tests (e.g. `setup.ResetCache()` or querying when `APP_ENV=testing`).
- Unit tests for all 15 member types' name normalization and title prefix generation, plus HTTP feature tests covering:
  - Fresh DB redirects `/` and `/login` to `/setup`, while `/up` stays 200.
  - Submitting `/setup` in `fresh` mode creates superadmin, seeds roles/permissions/reference data/institution+national regulation types, saves settings, and logs the user in.
  - Submitting `/setup` in `migration` mode validates MySQL inputs and requires `member_type` (with connection testing via `/setup/test-mysql`).
  - Re-visiting `GET /setup`, `POST /setup`, or `POST /setup/test-mysql` after initialization is blocked/redirected.
  - Document form props include `pinned_names` and `title_prefixes`, and exclude national-level types from `title_prefixes`.
