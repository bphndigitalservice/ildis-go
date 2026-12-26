# First-Run Setup Wizard & Institution-Driven Regulation Naming

**Date:** 2026-12-26
**Status:** Draft (pending approval)

## Intent & Why

Fresh installations of ILDIS Go (whether via Docker or native binary) currently boot into an empty database with no onboarding flow—requiring either manual database seeding or the legacy MySQL dump importer that creates a hardcoded `admin`/`password` user and a sprawling generic list of regulation types.

In addition, JDIH institutions publishing to the national JDIHN hub must name every local regulation consistently (for example, `Peraturan Bupati Bogor Nomor 12 Tahun 2026 tentang ...` rather than generic `Peraturan Kabupaten` or manually re-typing the full prefix on every document).

This feature introduces:
1. A web-based **first-run setup wizard** (`/setup`) that runs automatically after a fresh Docker or native install to create the first superadmin user and configure the institution's JDIHN member type, name, contact details, and address.
2. **Institution-aware regulation seeding and document title auto-generation**, so staff immediately get the right standard regulation types pinned at the top of the document form and have institution-level regulation titles pre-filled accurately for JDIHN—while keeping JDIHN's `jenis` field standardized and leaving national-level documents untouched.

## Goals

- Work identically for Docker and native deployments with zero interactive CLI prompts.
- Guide a brand-new installation through creating the first `superadmin` account and setting the institution's JDIHN member type, name, contact info, and address in a multi-step wizard.
- Seed all baseline data required for an immediately usable app (RBAC roles & permissions, Indonesian language, standard legal statuses, the 4 root document types, the chosen institution's regulation types, and common national regulation types).
- Keep `document_types.name` standardized for JDIHN feed compatibility (`Peraturan Bupati`, `Peraturan Daerah Kabupaten`, etc.) while automatically composing institution-specific document titles (`Peraturan Bupati Bogor Nomor ... Tahun ... tentang ...`).
- Pin the institution's own regulation types at the top of the regulation type selector in the admin document form, followed by national-level regulation types.
- **Never** auto-generate titles for national-level regulations (e.g., *Undang-Undang*, *Peraturan Pemerintah*, *Peraturan Presiden*) or non-regulation document types (Monografi, Artikel, Putusan).
- Leave existing/migrated databases (that already have users) completely uninterrupted, while allowing them to configure `jenis-instansi` later in Admin Site Settings.

## Non-Goals

- Multi-tenant / multi-institution support within a single app instance.
- Retroactively renaming existing documents when an admin later changes the institution name or type in Site Settings.
- Automatically syncing or migrating existing `document_types` rows when `jenis-instansi` is changed later in Site Settings (admins manage custom types in `/admin/document-types`).
- Database connection configuration in the web wizard (database env vars and migrations are still handled before app boot).

## Anti-Goals

- **No hardcoded default admin credentials** on fresh installs.
- **No non-standard `jenis` values in the JDIHN feed** (e.g., sending `Peraturan Bupati Bogor` as `jenis` instead of `Peraturan Bupati`).
- **No hijacking of existing installations** or health-check endpoints (`/up`).
- **No ReUI components** (must use installed shadcn/ui components in `@/components/ui`, per workspace rules).

## Constraints

- **Stack:** Laravel for Go (`go.laravel.com`), PostgreSQL, Inertia v3 + React + TypeScript + Tailwind, shadcn/ui (`@/components/ui`).
- **Schema:** Minimize schema churn—reuse `site_settings` and `document_types` without adding new tables.
- **Concurrency & Security:** `/setup` must only be accessible when `users` count is `0`. Once a user exists, `GET /setup` and `POST /setup` must reject/redirect so a third party cannot re-run setup or create another superadmin. Concurrent `POST /setup` requests must not create duplicate admins or fail mid-seed.
- **Docker Healthcheck:** `/up` must continue returning 200 OK even before setup is completed so container orchestrators do not kill the container during onboarding.

## Approaches Considered

### Approach A: Code-Defined Institution Catalog + Existing `site_settings` & `document_types` (Selected)
- Maintain a declarative Go catalog of the 15 JDIHN member types, each specifying its institution-specific regulation types, name-normalization rules, and title prefix templates, plus a shared list of national-level regulation types marked `IsNational: true`.
- Store `jenis-instansi` and `kontak-website-footer` in `site_settings` alongside the existing `instansi`, `kontak-alamat-footer`, `kontak-nomor-footer`, and `kontak-email-footer`.
- Pass computed pinning and title-prefix rules from Go to the admin document form as Inertia props.
- **Tradeoffs:** Zero new tables or migrations, single source of truth shared across the wizard, Site Settings, and Document Form, and editing the institution name in Site Settings immediately updates future title suggestions. Custom regulation types added manually later won't have auto-title templates unless extended later.

### Approach B: Database-Backed `title_template`, `is_national`, and `sort_order` Columns on `document_types`
- Add columns to `document_types` via migration, populate them during the wizard, and expose them in `/admin/document-types` CRUD.
- **Tradeoffs:** Allows admins to customize auto-title templates per manually added regulation type, but adds schema migration + CRUD surface area and requires syncing templates whenever the institution name changes in Site Settings.

### Rejected: Interactive CLI Installer (`laravel install`)
- Ruled out because interactive stdin prompts are awkward in Docker containers and do not provide the requested web wizard experience.

**Why Approach A was selected:** It keeps the schema lean, guarantees consistent JDIHN naming across all 15 member types, and keeps Site Settings and Document Form title suggestions automatically in sync.

---

## Detailed Design

### 1. Fresh-Install Detection & Setup Middleware

- **Setup state:** The app is considered "uninitialized" when the `users` table has `0` rows.
- **Middleware:** Add a web middleware registered in `bootstrap/app.go` (before auth/protected routes):
  - Fast path: once setup is confirmed complete (at least 1 user exists), cache that boolean in memory (atomic bool) so normal requests incur zero DB queries. Note: tests that reset the DB between test cases should have a way to reset or bypass the in-memory flag (or only cache outside tests / expose a reset helper).
  - When uninitialized:
    - Allow `/setup` (`GET` and `POST`), `/up` (healthcheck), and static assets (`/build/`, `/images/`, `/favicon.ico`, etc.).
    - Redirect all other `GET` web requests (including `/`, `/login`, `/admin`, etc.) to `/setup` (`302 Found`).
  - When initialized (1+ users exist):
    - `GET /setup` and `POST /setup` redirect to `/login` (if guest) or `/admin` (if authenticated) — never allowing re-submission.

### 2. Three-Step Setup Wizard (`/setup`)

Rendered as a standalone, clean Inertia page (`resources/js/pages/setup/Wizard.tsx`) with a step indicator and Next / Back navigation, using installed shadcn/ui components (`Card`, `Field`, `Input`, `Textarea`, `Select`/`Combobox`, `Button`). All three steps submit together in one final `POST /setup` request (with client-side step validation before advancing, and server-side validation that jumps back to the first step with errors if anything fails).

- **Step 1 — Akun Administrator (First User):**
  - `name` (Nama Lengkap, required, max 255)
  - `username` (Username, required, max 100, alphanumeric/underscore/dash)
  - `email` (Surel, required, valid email, max 255)
  - `password` (Kata Sandi, required, min 8)
  - `password_confirmation` (Konfirmasi Kata Sandi, must match `password`)

- **Step 2 — Identitas Instansi:**
  - `jenis_instansi` (Jenis Instansi / JDIHN Member Type, required, one of the 15 catalog keys)
  - `nama_instansi` (Nama Instansi, required, max 255; contextual placeholder/helper based on selected type, e.g., *"Contoh: Bogor atau Kabupaten Bogor"* for Pemerintah Kabupaten)
  - **Live Preview panel:** As the user selects `jenis_instansi` and types `nama_instansi`, display:
    - Portal display name (e.g., `JDIH Pemerintah Kabupaten Bogor`)
    - Sample generated regulation title prefixes (e.g., `Peraturan Daerah Kabupaten Bogor`, `Peraturan Bupati Bogor`, `Keputusan Bupati Bogor`) so the admin can verify the exact phrasing before finishing.

- **Step 3 — Kontak & Alamat:**
  - `alamat` (Alamat, required, textarea)
  - `telepon` (Telepon, optional/recommended, max 100)
  - `email_instansi` (Surel Instansi, optional, valid email, max 255 — defaults to empty or lets admin enter official JDIH email)
  - `website` (Situs Web, optional, valid `http`/`https` URL, max 500)

- **Atomic Completion (`POST /setup`):**
  Runs inside a single PostgreSQL transaction (with an advisory lock or `users` count re-check inside the transaction to prevent race conditions):
  1. Re-check `COUNT(*) FROM users == 0`; if already > 0, abort/redirect without mutating anything.
  2. Seed RBAC roles and permissions (reusing the same role/permission definitions in `models.RolePermissions` / `models.AppPermissions`).
  3. Create the first active user via `actions.CreateUser` with role `superadmin`.
  4. Upsert `site_settings`:
     - `jenis-instansi` → selected member type key (e.g. `pemerintah-kabupaten`)
     - `instansi` → formatted institution display name
     - `kontak-alamat-footer` → `alamat`
     - `kontak-nomor-footer` → `telepon`
     - `kontak-email-footer` → `email_instansi`
     - `kontak-website-footer` → `website`
  5. Seed baseline reference data (idempotently, only inserting if missing):
     - `languages`: `Indonesia`
     - `legal_statuses`: `Berlaku`, `Tidak Berlaku`
     - `document_types` root rows (IDs 1–4):
       - `1`: `PERATURAN PERUNDANG-UNDANGAN`
       - `2`: `MONOGRAFI HUKUM`
       - `3`: `ARTIKEL/MAJALAH HUKUM`
       - `4`: `PUTUSAN`
     - `document_types` child rows under root `1` (`PERATURAN PERUNDANG-UNDANGAN`):
       - All institution-specific regulation types defined for the selected `jenis_instansi`.
       - All common national regulation types (see Section 3).
  6. Authenticate the newly created superadmin into the current session and redirect to `/admin` with a welcome flash toast.

### 3. Institution Catalog (15 JDIHN Member Types) & Naming Rules

All 15 member types from the JDIHN standard (matching the user's reference screenshot):

| Key | Label (`jenis_instansi`) | Short-Name Normalization (strips redundant prefixes) | Institution Regulation Types (`document_types.name` / `abbreviation`) | Auto-Title Prefix Pattern |
|---|---|---|---|---|
| `kementerian` | JDIH Kementerian | Strips `JDIH `, `Kementerian ` | `PERATURAN MENTERI` (`PERMEN`), `KEPUTUSAN MENTERI` (`KEPMEN`), `INSTRUKSI MENTERI` (`INMEN`), `PERATURAN BERSAMA MENTERI` (`PBM`), `PERATURAN ESELON 1` (`PERATURAN ESELON 1`), `KEPUTUSAN ESELON 1` (`KEPUTUSAN ESELON 1`) | `Peraturan Menteri {{short}}`, `Keputusan Menteri {{short}}`, `Instruksi Menteri {{short}}`, `Peraturan Bersama Menteri {{short}}`, `Peraturan Eselon 1 Kementerian {{short}}`, `Keputusan Eselon 1 Kementerian {{short}}` |
| `sekretariat-lembaga-negara` | JDIH Sekretariat Lembaga Negara | Strips `JDIH `, `Sekretariat Jenderal `, `Sekretariat ` | `PERATURAN LEMBAGA NEGARA` (`PERATURAN LEMBAGA NEGARA`), `KEPUTUSAN` (`KEPUTUSAN`), `PERATURAN SEKRETARIS JENDERAL` (`PERSEKJEN`) | `Peraturan {{short}}`, `Keputusan {{short}}`, `Peraturan Sekretaris Jenderal {{short}}` |
| `lpnk` | JDIH Lembaga Pemerintah Non Kementerian | Strips `JDIH ` | `PERATURAN BADAN` (`PERBAN`), `PERATURAN LEMBAGA` (`PERLEM`), `PERATURAN KEPALA` (`PERKA`), `KEPUTUSAN` (`KEPUTUSAN`) | `Peraturan {{short}}`, `Peraturan {{short}}`, `Peraturan Kepala {{short}}`, `Keputusan Kepala {{short}}` |
| `pemerintah-provinsi` | JDIH Pemerintah Provinsi | Strips `JDIH `, `Pemerintah `, `Provinsi ` | `PERATURAN DAERAH PROVINSI` (`PERDA`), `PERATURAN GUBERNUR` (`PERGUB`), `KEPUTUSAN GUBERNUR` (`KEPGUB`), `INSTRUKSI GUBERNUR` (`INGUB`) | `Peraturan Daerah Provinsi {{short}}`, `Peraturan Gubernur {{short}}`, `Keputusan Gubernur {{short}}`, `Instruksi Gubernur {{short}}` |
| `pemerintah-kabupaten` | JDIH Pemerintah Kabupaten | Strips `JDIH `, `Pemerintah `, `Kabupaten `, `Kab. ` | `PERATURAN DAERAH KABUPATEN` (`PERDA`), `PERATURAN BUPATI` (`PERBUP`), `KEPUTUSAN BUPATI` (`KEPBUP`), `INSTRUKSI BUPATI` (`INBUP`) | `Peraturan Daerah Kabupaten {{short}}`, `Peraturan Bupati {{short}}`, `Keputusan Bupati {{short}}`, `Instruksi Bupati {{short}}` |
| `pemerintah-kota` | JDIH Pemerintah Kota | Strips `JDIH `, `Pemerintah `, `Kota ` | `PERATURAN DAERAH KOTA` (`PERDA`), `PERATURAN WALIKOTA` (`PERWALI`), `KEPUTUSAN WALIKOTA` (`KEPWALI`), `INSTRUKSI WALIKOTA` (`INWALI`) | `Peraturan Daerah Kota {{short}}`, `Peraturan Walikota {{short}}`, `Keputusan Walikota {{short}}`, `Instruksi Walikota {{short}}` |
| `dprd-provinsi` | JDIH DPRD Provinsi | Strips `JDIH `, `Sekretariat `, `DPRD `, `Provinsi ` | `PERATURAN DPRD PROVINSI` (`PERDPRD`), `KEPUTUSAN DPRD` (`KEPDPRD`), `KEPUTUSAN PIMPINAN DPRD` (`KEPPIM DPRD`) | `Peraturan DPRD Provinsi {{short}}`, `Keputusan DPRD Provinsi {{short}}`, `Keputusan Pimpinan DPRD Provinsi {{short}}` |
| `dprd-kabupaten` | JDIH DPRD Kabupaten | Strips `JDIH `, `Sekretariat `, `DPRD `, `Kabupaten `, `Kab. ` | `PERATURAN DPRD KABUPATEN` (`PERDPRD`), `KEPUTUSAN DPRD` (`KEPDPRD`), `KEPUTUSAN PIMPINAN DPRD` (`KEPPIM DPRD`) | `Peraturan DPRD Kabupaten {{short}}`, `Keputusan DPRD Kabupaten {{short}}`, `Keputusan Pimpinan DPRD Kabupaten {{short}}` |
| `dprd-kota` | JDIH DPRD Kota | Strips `JDIH `, `Sekretariat `, `DPRD `, `Kota ` | `PERATURAN DPRD KOTA` (`PERDPRD`), `KEPUTUSAN DPRD` (`KEPDPRD`), `KEPUTUSAN PIMPINAN DPRD` (`KEPPIM DPRD`) | `Peraturan DPRD Kota {{short}}`, `Keputusan DPRD Kota {{short}}`, `Keputusan Pimpinan DPRD Kota {{short}}` |
| `perpustakaan-hukum` | JDIH Perpustakaan Hukum | Strips `JDIH `, `Perpustakaan Hukum ` | `PERATURAN REKTOR` (`PERREK`), `KEPUTUSAN REKTOR` (`KEPREK`), `PERATURAN SENAT` (`PERSENAT`) | `Peraturan Rektor {{short}}`, `Keputusan Rektor {{short}}`, `Peraturan Senat {{short}}` |
| `lembaga-lain` | JDIH Lembaga Lain | Strips `JDIH ` | `PERATURAN LEMBAGA` (`PERLEM`), `KEPUTUSAN` (`KEPUTUSAN`), `INSTRUKSI` (`INSTRUKSI`) | `Peraturan {{short}}`, `Keputusan {{short}}`, `Instruksi {{short}}` |
| `unit-eselon-1-kemenkumham` | JDIH Unit Eselon 1 Kemenkumham | Strips `JDIH ` | `PERATURAN ESELON 1` (`PERATURAN ESELON 1`), `KEPUTUSAN ESELON 1` (`KEPUTUSAN ESELON 1`), `SURAT EDARAN` (`SE`) | `Peraturan {{short}}`, `Keputusan {{short}}`, `Surat Edaran {{short}}` |
| `kanwil-kemenkumham` | JDIH Kantor Wilayah Kemenkumham | Strips `JDIH `, `Kantor Wilayah `, `Kanwil `, `Kemenkumham ` | `KEPUTUSAN KEPALA KANTOR WILAYAH` (`KEPKANWIL`), `SURAT EDARAN` (`SE`) | `Keputusan Kepala Kantor Wilayah Kemenkumham {{short}}`, `Surat Edaran Kepala Kantor Wilayah Kemenkumham {{short}}` |
| `lembaga-non-struktural` | JDIH Lembaga Non Struktural | Strips `JDIH ` | `PERATURAN BADAN` (`PERBAN`), `PERATURAN KOMISI` (`PERKOM`), `PERATURAN DEWAN` (`PERWAN`), `PERATURAN LEMBAGA` (`PERLEM`), `PERATURAN KOMITE` (`PERKOMITE`), `KEPUTUSAN` (`KEPUTUSAN`) | `Peraturan {{short}}`, `Peraturan {{short}}`, `Peraturan {{short}}`, `Peraturan {{short}}`, `Peraturan {{short}}`, `Keputusan {{short}}` |
| `upt-kemenkumham` | JDIH Unit Pelaksana Teknis Kemenkumham | Strips `JDIH ` | `KEPUTUSAN KEPALA UPT` (`KEPKA UPT`), `SURAT EDARAN` (`SE`) | `Keputusan Kepala {{short}}`, `Surat Edaran Kepala {{short}}` |

**Common National-Level Regulation Types** (seeded below institution types for every member type; marked `IsNational: true`):
1. `UNDANG-UNDANG DASAR` (`UUD`)
2. `KETETAPAN MPR` (`TAP MPR`)
3. `UNDANG-UNDANG` (`UU`)
4. `PERATURAN PEMERINTAH PENGGANTI UNDANG-UNDANG` (`PERPPU`)
5. `PERATURAN PEMERINTAH` (`PP`)
6. `PERATURAN PRESIDEN` (`PERPRES`)
7. `KEPUTUSAN PRESIDEN` (`KEPPRES`)
8. `INSTRUKSI PRESIDEN` (`INPRES`)

> **Builder note:** The exact portal display name formatting (e.g. turning `pemerintah-kabupaten` + `Bogor` into `JDIH Pemerintah Kabupaten Bogor`, while avoiding `JDIH Pemerintah Kabupaten Kabupaten Bogor` if the user already typed `Kabupaten Bogor`) should use the same normalization helper and be shown in the Step 2 live preview.

### 4. Document Form Pinning & Auto-Title Generation

- **Backend props (`handlers/admin/documents/documents.go`):**
  - Load `jenis-instansi` and `instansi` from `site_settings`.
  - Compute a lightweight `regulation_naming` prop containing:
    - `pinned_names`: ordered slice of the institution's regulation type names (e.g. `["PERATURAN DAERAH KABUPATEN", "PERATURAN BUPATI", "KEPUTUSAN BUPATI", "INSTRUKSI BUPATI"]`), used to sort them at the top of the `Jenis Peraturan` dropdown ahead of national types.
    - `title_prefixes`: map of `document_types.name` → resolved title prefix (e.g. `"PERATURAN BUPATI": "Peraturan Bupati Bogor"`). **National-level regulation types are omitted from `title_prefixes`.**
- **Frontend behavior (`resources/js/components/DocumentFormFields.tsx`):**
  - **Pinning:** Replace the static `pinnedJenis` list with `regulation_naming.pinned_names` first, followed by the standard national types (`UNDANG-UNDANG`, `PERATURAN PEMERINTAH`, `PERATURAN PRESIDEN`, etc.), then alphabetical for any other custom types.
  - **Auto-title composition (Create mode only, non-national regulations only):**
    - Track whether the title has been manually edited (`titleDirty`, initialized to `true` in Edit mode or when `data.title` is already non-empty on mount, `false` on a blank Create form).
    - When `document_type_code === 1` (Peraturan) and `!titleDirty`:
      - Look up `prefix = regulation_naming.title_prefixes[selectedJenisName]`.
      - If no prefix exists (e.g. national-level regulation like *Undang-Undang*, *Peraturan Pemerintah*, *Peraturan Presiden*, or a custom type without a rule): **do nothing** — do not auto-generate or overwrite `title`.
      - If a prefix exists, compose:
        - `<prefix>`
        - + ` Nomor <regulation_number>` (if `regulation_number.trim()` is non-empty)
        - + ` Tahun <publication_year>` (if `publication_year.trim()` is non-empty)
        - + ` tentang `
        - Example: selecting `PERATURAN BUPATI`, number `12`, year `2026` produces `Peraturan Bupati Bogor Nomor 12 Tahun 2026 tentang `.
      - As soon as the user manually edits the `Judul` textarea (to type the subject or change wording), set `titleDirty = true` so subsequent edits to number/year do not clobber their typed title. (If the user clears the title completely back to empty, `titleDirty` resets to `false`.)

### 5. Admin Site Settings Integration (`/admin/cms/settings`)

- Add two fields to `handlers/admin/cms/settings.go` (and render `select` kind in `resources/js/pages/admin/cms/Settings.tsx`):
  - `jenis-instansi` (under `identitas` group, select dropdown with the 15 JDIHN member types)
  - `kontak-website-footer` (under `kontak` group, optional HTTP/HTTPS URL)
- Expose `website` in `services/site/site.go` `Props` if useful for footer rendering.
- Changing `jenis-instansi` or `instansi` in Site Settings updates `site_settings` immediately, which dynamically updates future document title prefixes without modifying existing documents.

## What's Left to the Builder

- Exact Go package/file organization (e.g. `services/institution/`, `handlers/setup/`, middleware placement in `bootstrap/app.go`) matching existing project conventions in `AGENTS.md`.
- Exact validation messages in Indonesian and visual layout/polish of the 3-step wizard using installed `@/components/ui` components.
- How the in-memory setup-complete flag resets cleanly in tests (e.g. `setup.ResetCache()` or querying when `APP_ENV=testing`).
- Unit tests for all 15 member types' name normalization and title prefix generation, plus HTTP feature tests covering:
  - Fresh DB redirects `/` and `/login` to `/setup`, while `/up` stays 200.
  - Submitting `/setup` creates superadmin, seeds roles/permissions/reference data/institution+national regulation types, saves settings, and logs the user in.
  - Re-visiting `GET /setup` or `POST /setup` after initialization is blocked/redirected.
  - Document form props include pinned institution types and title prefixes, and exclude national-level types from `title_prefixes`.
