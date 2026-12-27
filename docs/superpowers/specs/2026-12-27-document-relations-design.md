# Document Relations & Change History Tabs Design

**Date:** 2026-12-27
**Status:** Draft (pending user approval)
**Reference:** `/Users/finnarc/Herd/jdihn-studio/app/Filament/Resources/Documents/RelationManagers/` (`DocumentRelationsRelationManager.php`, `RiwayatRelationManager.php`, `DocumentRelationType.php`, `JenisRiwayatPerubahan.php`, `ApplyRiwayatRevokeStatus.php`)

---

## Intent & Why

Legal editors in `ildis-go` need the same cross-document relationship and regulation change-history workflows they use in `jdihn-studio`. Currently, `ildis-go` has `document_relations` and `document_statuses` tables in PostgreSQL (and renders them on the public `DocumentShow` page), but the admin document edit page (`resources/js/pages/admin/documents/Form.tsx`) has no UI or backend endpoints to manage them.

This design brings **1:1 feature parity** for two tabs on the admin document edit page:
1. **Relasi Dokumen** (`DocumentRelationsRelationManager`) — semantic legal cross-references (`MENGINGAT`, `MEMPERHATIKAN`, `MENDELEGASIKAN`, `MENGEVALUASI`, `MENGUJI`, `MELANDASI`) with contextual notes (`context_detail`).
2. **Relasi Perubahan** (`RiwayatRelationManager`) — legislative change history (`Mencabut`, `Dicabut Dengan`, `Menetapkan`, `Ditetapkan Dengan`, `Mengubah`, `Diubah Dengan`, `Mencabut Sebagian`, `Dicabut Sebagian`) with automatic inverse-relation synchronization and automatic `Tidak Berlaku` status updates.

---

## Goals, Non-Goals, and Anti-Goals

### Goals
- Add tabs (`Detail Dokumen`, `Relasi Dokumen`, `Relasi Perubahan`) on the document edit page (`isEdit === true`). Create mode remains a single form without relation tabs.
- Achieve 1:1 behavioral parity with `jdihn-studio` for both **Relasi Dokumen** and **Relasi Perubahan**.
- Store **Relasi Perubahan** in the existing `document_statuses` table so legacy seeded status rows and newly managed change-history rows live in one place and appear on the public `DocumentShow` page.
- Add a dedicated `context_detail` column to `document_relations` so it matches `jdihn-studio` 1:1, and surface it on `DocumentShow.tsx`.
- Keep `Form.tsx` working seamlessly for both `/admin/documents` and `/admin/legislation/documents` (Pembentukan PUU), which both use `RenderEdit` and `FormContext`.

### Non-Goals
- Implementing the other Filament relation managers from `jdihn-studio` (`RelasiRelationManager` / Relasi Pelaksanaan, `AbstractRelationManager`, `PutusanRelationManager`, `AnevRelationManager`).
- Migrating or rewriting historical `document_statuses` rows from the legacy seeder.
- Supporting structured JSON key-value editing in `context_detail` (it is a plain `Textarea` labeled `Detail / Pasal / Catatan`, matching `jdihn-studio`).

### Anti-Goals
- Importing any ReUI component other than `@/components/reui/data-grid` (prohibited by `AGENTS.md`). All tabs, badges, dialogs, tables, and form controls must use `@/components/ui/*` (shadcn/ui).
- Breaking existing `document_statuses` display on `public/DocumentShow.tsx` for legacy rows that lack `target_document_id`.

---

## Constraints

- **UI Library (`AGENTS.md`):** Use installed shadcn/ui components in `@/components/ui` (no ReUI `Frame`, `Badge`, `Alert`, etc.).
- **Database (`database/migrations/`):** Forward-only Go migrations registered in `database/migrations/migrations.go`. `document_relations` currently has `CHECK (relation_type IN ('document', 'regulation'))`, which blocks the 6 `DocumentRelationType` values and must be replaced.
- **Shared Handler/Page:** `handlers/admin/legislation/documents/documents.go` delegates `RenderEdit` to `handlers/admin/documents/documents.go` using `FormContext`. Relation endpoints and URLs must either work for both or be derived from `FormContext` (or a shared `/admin/documents/{id}/...` route if permission-compatible — note `legislation.manage` vs `documents.manage` middleware).

---

## Approaches Considered

### Approach A: Reuse `document_relations.note` for context
Keep `document_relations` schema as-is (only updating the `relation_type` check constraint) and store `context_detail` in the existing `note` column.
- *Tradeoff:* Minimal migration and `DocumentShow.tsx` already reads `note`, but diverges from `jdihn-studio`'s `context_detail` column name.

### Approach B: Add a dedicated `context_detail` column to `document_relations` *(Selected)*
Migrate `document_relations` to replace the `relation_type` check constraint with the 6 `DocumentRelationType` values **and** add `context_detail` (`TEXT`, nullable). Update `models.DocumentRelation`, admin handlers, and `public/DocumentShow.tsx` to read/write `context_detail` (with `DocumentShow.tsx` falling back to `note` if `context_detail` is empty).
- *Tradeoff:* Requires a small update to `DocumentShow.tsx` and leaves `note` as a legacy/optional column, but gives 1:1 schema and naming parity with `jdihn-studio`.

---

## Detailed Design

### 1. Database Migration (Forward-Only)
Create a new migration in `database/migrations/` and register it in `database/migrations/migrations.go`:
- **`document_relations`:**
  - Drop `document_relations_type_check`.
  - Add `document_relations_type_check`: `relation_type IN ('document', 'regulation', 'MENGINGAT', 'MEMPERHATIKAN', 'MENDELEGASIKAN', 'MENGEVALUASI', 'MENGUJI', 'MELANDASI')` — keeping `'document'` and `'regulation'` so existing legacy rows and `services/migration` imports continue to succeed.
  - Add column `context_detail TEXT NULL`.
- **`document_statuses`:**
  - No schema change required; existing columns (`document_id`, `target_document_id`, `regulation_status`, `target_reference_text`, `note`, `status`, `is_integrated`, `sort_order`, audit columns) support all `Relasi Perubahan` fields.

### 2. Models & Domain Constants (`models/document.go`)
- Add `ContextDetail *string` (`json:"context_detail"`) to `models.DocumentRelation`.
- Define `DocumentRelationType` constants/metadata matching `jdihn-studio/app/Filament/Resources/DocumentRelationType.php`:
  - `MENGINGAT` (`Mengingat`), `MEMPERHATIKAN` (`Memperhatikan`), `MENDELEGASIKAN` (`Mendelegasikan`), `MENGEVALUASI` (`Mengevaluasi`), `MENGUJI` (`Menguji`), `MELANDASI` (`Melandasi`), each with its Indonesian label, helper description, and badge variant/color.
- Define `JenisRiwayatPerubahan` mapping matching `jdihn-studio/app/Filament/Resources/JenisRiwayatPerubahan.php` and `document_statuses.regulation_status`:
  - Values/keys:
    1. `Mencabut` ↔ `Dicabut Dengan`
    2. `Menetapkan` ↔ `Ditetapkan Dengan`
    3. `Mengubah` ↔ `Diubah Dengan`
    4. `Mencabut Sebagian` ↔ `Dicabut Sebagian`
  - Store a canonical string in `document_statuses.regulation_status` (e.g., `'Mencabut'`, `'Dicabut Dengan'`, `'Menetapkan'`, `'Ditetapkan Dengan'`, `'Mengubah'`, `'Diubah Dengan'`, `'Mencabut Sebagian'`, `'Dicabut Sebagian'`), and recognize legacy lowercase values (`'mencabut'`, `'dicabut'`, `'mengubah'`, `'diubah'`, etc.) case-insensitively when displaying badges or resolving inverses.

### 3. Backend Endpoints & Business Rules
Mirror relation + search endpoints under both `/admin/documents/{id}/...` (using `documents.manage`) and `/admin/legislation/documents/{id}/...` (using `legislation.manage` + `legsvc.IsLegislationTypeID`), driven by `FormContext` (matching the existing `AttachmentsBaseURL` pattern):

1. **Published Document Search (`GET`):**
   - Searches all `documents` where `is_published = true` (across all `document_type_code` values, matching `Documents::search($search)->where('status_publish', 1)` in `jdihn-studio`) by title or ID, returning `id`, `title`, `is_published` so the UI formats `[✅][id] - {title}`.
2. **`Relasi Dokumen` CRUD:**
   - **List (in `RenderEdit` props):** Query `document_relations` where `source_document_id = doc.ID OR target_document_id = doc.ID`, joined with `documents` for source/target titles. Compute `direction` (`outgoing` when `source_document_id == doc.ID`, else `incoming`) and `related_document_title` (falling back to `target_title` for legacy `'document'`/`'regulation'` rows where `target_document_id` may be null).
   - **Create (`POST`):** Validate `relation_type` (must be one of the 6 `DocumentRelationType` values; `'document'`/`'regulation'` are legacy-only and not selectable in new relations) and `target_document_id` (must exist and not equal `doc.ID` — `"Dokumen tidak dapat berelasi dengan dirinya sendiri."`). Enforce uniqueness on `(source_document_id, target_document_id, relation_type)` (`"Relasi dokumen dengan tujuan dan jenis relasi yang sama sudah ada."`). Populate `source_document_id = doc.ID`, `target_title` (from target document's `title`), `relation_status` (the Indonesian label of `relation_type`), `context_detail`, and `created_by`.
   - **Update (`PUT`):** Reject if `record.SourceDocumentID != doc.ID` (`"Relasi masuk hanya dapat diedit dari dokumen sumber."`). Re-run self-relation and duplicate checks (excluding `record.ID`). Update `relation_type`, `target_document_id`, `target_title`, `relation_status`, `context_detail`, `updated_by`.
   - **Delete & Bulk Delete (`DELETE`):** Delete selected relation record(s) belonging to `doc.ID` (either source or target, matching `DeleteAction` / `DeleteBulkAction` in `DocumentRelationsRelationManager`).
3. **`Relasi Perubahan` CRUD (on `document_statuses`):**
   - **List (in `RenderEdit` props):** Query `document_statuses` where `document_id = doc.ID`, joined with `documents` (for `target_document_id` title, falling back to `target_reference_text`).
   - **Create (`POST`):** Validate `regulation_status` (one of the 8 types) and `target_document_id` (must exist). Enforce uniqueness on `(document_id, target_document_id, regulation_status)` (`"Relasi perubahan dengan dokumen dan jenis perubahan yang sama sudah ada."`). Save row (`target_reference_text` = target document's `title`, `note` = `remarks`), then:
     - **Inverse sync:** Create (if not already present) the inverse row on `target_document_id` pointing back to `doc.ID` with the inverse `regulation_status` and same `note`.
     - **Revoke status (`ApplyRiwayatRevokeStatus`):** If type is `Mencabut`, update target document's `legal_status_id` to `Tidak Berlaku` (looked up from `legal_statuses`), sync `document_regulations.last_status` if a row exists, and refresh its search index. If type is `Dicabut Dengan`, apply the same update to `doc.ID`.
   - **Update (`PUT`):** Enforce uniqueness excluding current `record.ID`. Update row, upsert/sync inverse row on `target_document_id`, and re-run `ApplyRiwayatRevokeStatus`.
   - **Delete & Bulk Delete (`DELETE`):** On single delete (and bulk delete), delete the record and delete the matching inverse row on `(target_document_id, document_id, inverse_regulation_status)`. Matching `jdihn-studio`, deleting a revocation row does not automatically revert `legal_status_id`.

### 4. Frontend UI (`resources/js/pages/admin/documents/Form.tsx`)
When `isEdit` is true (for all document types, including Pembentukan PUU), render a tab bar at the top of the page using shadcn/ui primitives:
- **Tab 1: Detail Dokumen** — the existing document metadata + publish + Lampiran cards.
- **Tab 2: Relasi Dokumen** —
  - Header with `Tambah Relasi` button (opens modal/dialog) and `Jenis Relasi` filter dropdown.
  - Table with columns: `Arah` (`outgoing` / `incoming` badge), `Jenis Relasi` (colored badge; legacy `'document'`/`'regulation'` rows render with a neutral/legacy badge), `Dokumen Terkait`, `Detail` (`context_detail`, falling back to `note` for legacy rows, truncated/wrapped), `Dibuat` (`created_at` formatted `d M Y H:i`), and row actions (`Edit` only when `direction === 'outgoing'` and not a legacy `'document'`/`'regulation'` type, `Hapus`).
  - Checkbox selection + bulk delete action bar.
  - Create/Edit dialog: 2-column grid (`Jenis Relasi` select with helper description text + searchable `Dokumen Tujuan` combobox) and `Detail / Pasal / Catatan` textarea (`context_detail`).
- **Tab 3: Relasi Perubahan** —
  - Header with `Tambah Relasi Perubahan` button.
  - Table with columns: `Jenis Perubahan` (colored badge), `Judul` (related document title), `Remarks` (`note`), and row actions (`Edit`, `Hapus`), plus checkbox selection + bulk delete.
  - Create/Edit dialog: 2-column grid (`Jenis Perubahan` select + searchable `Peraturan Tujuan` combobox) and `Remarks` textarea.

### 5. Public Page (`resources/js/pages/public/DocumentShow.tsx`)
- Update `RelationItem` and the *Dokumen terkait* section so it displays `context_detail` when present (falling back to `note` for any legacy rows).

---

## What's Left to the Builder
- Exact shadcn/ui component additions (e.g., `tabs.tsx`, `dialog.tsx` if not yet installed under `resources/js/components/ui/`).
- Exact Go package/file split under `handlers/admin/documents/` and route registration for both `/admin/documents` and `/admin/legislation/documents`.
- Feature tests under `tests/feature/` covering validation, bidirectional `Relasi Dokumen`, inverse sync + `Tidak Berlaku` status propagation for `Relasi Perubahan`, and bulk delete.
