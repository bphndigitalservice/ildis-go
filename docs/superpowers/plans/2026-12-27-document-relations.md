# Document Relations & Change History Tabs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add 1:1 feature parity with `jdihn-studio` for both **Relasi Dokumen** (`DocumentRelationsRelationManager`) and **Relasi Perubahan** (`RiwayatRelationManager` + `ApplyRiwayatRevokeStatus`) as tabs on the admin document edit page, plus surface `context_detail` on the public document page.

**Architecture:** Extend `document_relations` via a forward-only migration to allow the 6 `DocumentRelationType` values alongside legacy `'document'`/`'regulation'` and add `context_detail TEXT`. Reuse `document_statuses` for `Relasi Perubahan` with inverse-row synchronization and `Tidak Berlaku` status propagation. Expose mirrored CRUD + published-document search endpoints under `/admin/documents` and `/admin/legislation/documents`, and add a tabbed UI (`Detail Dokumen`, `Relasi Dokumen`, `Relasi Perubahan`) on `resources/js/pages/admin/documents/Form.tsx` using shadcn/ui (`@base-ui/react`) components.

**Tech Stack:** Go (`go.laravel.com` / Inertia / PostgreSQL), React 19, TypeScript, Tailwind CSS, shadcn/ui (`@base-ui/react`), `vp check`, `tsc --noEmit`, `go test`.

**Spec:** `docs/superpowers/specs/2026-12-27-document-relations-design.md`

## Global Constraints

- **UI Library (`AGENTS.md`):** Build all UI with shadcn/ui components in `@/components/ui` (`@base-ui/react`). Do NOT import ReUI `Frame`, `Badge`, `Alert`, or any ReUI component other than `@/components/reui/data-grid`.
- **Database:** Forward-only migrations registered in `database/migrations/migrations.go`. Keep `'document'` and `'regulation'` in `document_relations_type_check` alongside the 6 new types (`MENGINGAT`, `MEMPERHATIKAN`, `MENDELEGASIKAN`, `MENGEVALUASI`, `MENGUJI`, `MELANDASI`) so legacy imports succeed.
- **Permissions & Scoping:** Both tabs appear on all document types in `Form.tsx` when `isEdit === true`. Endpoints are mirrored under `/admin/documents/{id}/...` (`documents.manage`) and `/admin/legislation/documents/{id}/...` (`legislation.manage` + `legsvc.IsLegislationTypeID`).
- **Validation & Copy:** Exact Indonesian validation/error messages from `jdihn-studio`:
  - Self-relation: `"Dokumen tidak dapat berelasi dengan dirinya sendiri."`
  - Duplicate relation: `"Relasi dokumen dengan tujuan dan jenis relasi yang sama sudah ada."`
  - Edit incoming relation: `"Relasi masuk hanya dapat diedit dari dokumen sumber."`
  - Duplicate change history: `"Relasi perubahan dengan dokumen dan jenis perubahan yang sama sudah ada."`

## Review Focus

- Legacy `'document'`/`'regulation'` rows in `document_relations` (where `target_document_id` may be `NULL`, `note` is populated, and `context_detail` is `NULL`) render in `Relasi Dokumen` with a neutral badge, `target_title` fallback, and disabled `Edit`.
- Legacy lowercase `regulation_status` rows in `document_statuses` (e.g. `'mencabut'`, `'dicabut'`, `'mengubah'`, `'diubah'`) normalize cleanly for badge display and inverse resolution on edit/delete.
- Deleting or updating a `Relasi Perubahan` row removes/updates only the matching inverse row `(target_document_id, document_id, inverse_type)` without affecting unrelated status rows.
- Target document search returns only `is_published = true` documents and handles empty or special-character queries safely.
- Bulk delete with empty `ids` or IDs belonging to another document does not delete unrelated records or panic.

---

### Task 1: Migration & Domain Constants/Models

**Files:**
- Create: `database/migrations/2026_12_27_210000_update_document_relations_for_context_and_types.go`
- Modify: `database/migrations/migrations.go`
- Modify: `models/document.go`
- Test: `tests/feature/admin_document_relations_migration_test.go`

**Interfaces:**
- Consumes: `database/migrations/2026_12_20_000003_create_documents_tables.go`, `models.DocumentRelation`, `models.DocumentStatus`
- Produces:
  - `models.DocumentRelation.ContextDetail *string` (`json:"context_detail"`)
  - `models.DocumentRelationTypeOption` (`Value`, `Label`, `Description`, `Color`) and `models.DocumentRelationTypeOptions() []DocumentRelationTypeOption`
  - `models.IsValidDocumentRelationType(value string) bool`
  - `models.DocumentRelationTypeLabel(value string) string`
  - `models.DocumentChangeTypeOption` (`Value`, `Label`, `Color`) and `models.DocumentChangeTypeOptions() []DocumentChangeTypeOption`
  - `models.NormalizeDocumentChangeType(value string) (canonical string, ok bool)`
  - `models.InverseDocumentChangeType(value string) (inverse string, ok bool)`

- [ ] **Step 1: Write the failing test**

Create `tests/feature/admin_document_relations_migration_test.go`:
```go
package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDocumentRelationsMigrationSupportsLegacyAndNewTypes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	src := client.Create(factories.Document)
	dst := client.Create(factories.Document)

	for _, relType := range []string{
		"document", "regulation",
		"MENGINGAT", "MEMPERHATIKAN", "MENDELEGASIKAN", "MENGEVALUASI", "MENGUJI", "MELANDASI",
	} {
		detail := "Pasal 1"
		rel := models.DocumentRelation{
			SourceDocumentID: src.ID,
			TargetDocumentID: &dst.ID,
			RelationType:     relType,
			ContextDetail:    &detail,
			IsIntegrated:     true,
		}
		if err := model.Create(ctx, &rel); err != nil {
			t.Fatalf("expected relation_type %q to succeed, got %v", relType, err)
		}
	}

	if _, err := db.Exec(ctx, `INSERT INTO document_relations (source_document_id, relation_type) VALUES (?, ?)`, src.ID, "INVALID"); err == nil {
		t.Fatal("expected invalid relation_type to violate check constraint")
	}

	if _, ok := models.InverseDocumentChangeType("Mencabut"); !ok {
		t.Fatal("expected Mencabut to have an inverse")
	}
	if canon, ok := models.NormalizeDocumentChangeType("dicabut"); !ok || canon != "Dicabut Dengan" {
		t.Fatalf("expected legacy 'dicabut' to normalize to 'Dicabut Dengan', got %q (%v)", canon, ok)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestDocumentRelationsMigrationSupportsLegacyAndNewTypes`
Expected: FAIL (compile error: `ContextDetail`, `InverseDocumentChangeType`, `NormalizeDocumentChangeType` undefined).

- [ ] **Step 3: Create migration `2026_12_27_210000_update_document_relations_for_context_and_types.go` and register in `migrations.go`**

In `database/migrations/2026_12_27_210000_update_document_relations_for_context_and_types.go`, define `updateDocumentRelationsForContextAndTypes(ctx context.Context) error` that:
1. Executes `ALTER TABLE document_relations DROP CONSTRAINT IF EXISTS document_relations_type_check`
2. Executes `ALTER TABLE document_relations ADD CONSTRAINT document_relations_type_check CHECK (relation_type IN ('document', 'regulation', 'MENGINGAT', 'MEMPERHATIKAN', 'MENDELEGASIKAN', 'MENGEVALUASI', 'MENGUJI', 'MELANDASI'))`
3. Executes `ALTER TABLE document_relations ADD COLUMN IF NOT EXISTS context_detail TEXT`

Register `{Name: "2026_12_27_210000_update_document_relations_for_context_and_types", Run: updateDocumentRelationsForContextAndTypes}` in `database/migrations/migrations.go`.

- [ ] **Step 4: Update `models/document.go`**

Add `ContextDetail *string` (`json:"context_detail"`) to `DocumentRelation`, and add the `DocumentRelationType` and `DocumentChangeType` constants, option helpers, `IsValidDocumentRelationType`, `DocumentRelationTypeLabel`, `NormalizeDocumentChangeType` (handling both canonical values `Mencabut`, `Dicabut Dengan`, `Menetapkan`, `Ditetapkan Dengan`, `Mengubah`, `Diubah Dengan`, `Mencabut Sebagian`, `Dicabut Sebagian` and legacy lowercase aliases `mencabut`, `dicabut`, `menetapkan`, `ditetapkan`, `mengubah`, `diubah`, `mencabut sebagian`, `dicabut sebagian`), and `InverseDocumentChangeType` (mapping the 4 bidirectional pairs).

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./tests/feature -run TestDocumentRelationsMigrationSupportsLegacyAndNewTypes`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add database/migrations/2026_12_27_210000_update_document_relations_for_context_and_types.go database/migrations/migrations.go models/document.go tests/feature/admin_document_relations_migration_test.go
git commit -m "feat(db): add context_detail and DocumentRelationType constraint to document_relations"
```

---

### Task 2: Published Document Search & `Relasi Dokumen` Backend Handlers + Routes

**Files:**
- Create: `handlers/admin/documents/relations.go`
- Modify: `handlers/admin/documents/documents.go`
- Modify: `handlers/admin/legislation/documents/documents.go`
- Modify: `routes/web.go`
- Test: `tests/feature/admin_document_relations_test.go`

**Interfaces:**
- Consumes: `models.DocumentRelation`, `models.DocumentRelationTypeOptions`, `models.IsValidDocumentRelationType`, `models.DocumentRelationTypeLabel`, `findGuardedDocument` in `handlers/admin/documents/documents.go`
- Produces:
  - `FormContext.RelationsBaseURL string` (`json:"relations_base_url"`)
  - `DocumentRelationItem` struct (`ID`, `SourceDocumentID`, `TargetDocumentID`, `RelationType`, `RelationLabel`, `Direction`, `RelatedDocumentTitle`, `ContextDetail`, `IsLegacy`, `CreatedAt`)
  - `LoadDocumentRelations(ctx context.Context, docID int64) ([]DocumentRelationItem, error)`
  - `HandleSearchRelationTargets(r *web.Request, guard TypeGuard) *web.Response` (plus `SearchRelationTargets(r *web.Request)`)
  - `HandleStoreRelation(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response` (plus `StoreRelation`)
  - `HandleUpdateRelation(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response` (plus `UpdateRelation`)
  - `HandleDestroyRelation(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response` (plus `DestroyRelation`)
  - `HandleBulkDestroyRelations(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response` (plus `BulkDestroyRelations`)

- [ ] **Step 1: Write the failing tests**

Create `tests/feature/admin_document_relations_test.go` testing:
1. `TestAdminDocumentRelationsSearchOnlyPublished`: `GET /admin/documents/{id}/relation-targets?q=...` returns only `is_published = true` documents (excluding drafts).
2. `TestAdminDocumentRelationsCRUDAndValidation`:
   - `POST /admin/documents/{id}/relations` creates relation with `relation_type = "MENGINGAT"`, `target_document_id`, `context_detail`, sets `target_title` and `relation_status = "Mengingat"`.
   - Self-relation (`target_document_id == source_document_id`) returns validation error `"Dokumen tidak dapat berelasi dengan dirinya sendiri."`.
   - Duplicate `(source_document_id, target_document_id, relation_type)` returns validation error `"Relasi dokumen dengan tujuan dan jenis relasi yang sama sudah ada."`.
   - `PUT` on outgoing relation updates `relation_type`, `target_document_id`, `context_detail`.
   - `PUT` from the target document (incoming relation) is rejected with `"Relasi masuk hanya dapat diedit dari dokumen sumber."`.
   - `DELETE /admin/documents/{id}/relations/{relationId}` deletes the relation; `POST /admin/documents/{id}/relations/bulk-delete` with `ids` deletes only relations belonging to `{id}` (ignoring empty `ids` or other documents' IDs).
3. `TestAdminDocumentRelationsLegacyAndLegislationScoping`:
   - Legacy `'document'` row with `target_document_id = NULL` and `target_title = "Dokumen Lama"` renders in `Edit` props and rejects `PUT` edits.
   - A user with only `legislation.manage` can search/create/delete relations on `/admin/legislation/documents/{id}/relations` for a legislation document, and gets `403`/`404` on non-legislation documents.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./tests/feature -run TestAdminDocumentRelations`
Expected: FAIL (routes/handlers do not exist).

- [ ] **Step 3: Implement `handlers/admin/documents/relations.go`**

Implement `LoadDocumentRelations`, `HandleSearchRelationTargets`, `HandleStoreRelation`, `HandleUpdateRelation`, `HandleDestroyRelation`, `HandleBulkDestroyRelations`, plus non-guarded wrappers (`SearchRelationTargets`, `StoreRelation`, `UpdateRelation`, `DestroyRelation`, `BulkDestroyRelations`).
- Use `web.Invalid("target_document_id", ...)` / `web.Invalid("relation_type", ...)` for validation errors so Inertia forms display field-level errors cleanly.
- Escape `LIKE` wildcards or use `ILIKE '%' || ? || '%'` with parameterized queries for `HandleSearchRelationTargets` (limit 20, `is_published = true`).

- [ ] **Step 4: Wire `FormContext.RelationsBaseURL`, `RenderEdit` props, `legislation/documents.go`, and `routes/web.go`**

- In `handlers/admin/documents/documents.go`: add `RelationsBaseURL` to `FormContext` (default `"/admin/documents"`), and pass `document_relations`, `relation_type_options` (`models.DocumentRelationTypeOptions()`), and `change_type_options` (`models.DocumentChangeTypeOptions()`) in `RenderEdit`.
- In `handlers/admin/legislation/documents/documents.go`: set `RelationsBaseURL: "/admin/legislation/documents"` in `Edit`, and add `SearchRelationTargets`, `StoreRelation`, `UpdateRelation`, `DestroyRelation`, `BulkDestroyRelations` delegating with `legsvc.IsLegislationTypeID` and `"/admin/legislation/documents/%d/edit"`.
- In `routes/web.go`: register under `/admin/documents`:
  - `GET /{id}/relation-targets`
  - `POST /{id}/relations`
  - `PUT /{id}/relations/{relationId}`
  - `DELETE /{id}/relations/{relationId}`
  - `POST /{id}/relations/bulk-delete`
  And mirror the same 5 routes under `/admin/legislation/documents/{id}/...`.

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./tests/feature -run TestAdminDocumentRelations`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add handlers/admin/documents/relations.go handlers/admin/documents/documents.go handlers/admin/legislation/documents/documents.go routes/web.go tests/feature/admin_document_relations_test.go
git commit -m "feat(admin): add Relasi Dokumen CRUD and published target search endpoints"
```

---

### Task 3: `Relasi Perubahan` (`document_statuses`) Backend Handlers + Inverse Sync + Revoke Status

**Files:**
- Create: `handlers/admin/documents/statuses.go`
- Modify: `handlers/admin/documents/documents.go`
- Modify: `handlers/admin/legislation/documents/documents.go`
- Modify: `routes/web.go`
- Test: `tests/feature/admin_document_statuses_test.go`

**Interfaces:**
- Consumes: `models.DocumentStatus`, `models.DocumentChangeTypeOptions`, `models.NormalizeDocumentChangeType`, `models.InverseDocumentChangeType`, `findGuardedDocument`, `search.Service` (for re-indexing revoked document)
- Produces:
  - `DocumentStatusItem` struct (`ID`, `DocumentID`, `TargetDocumentID`, `RegulationStatus`, `TargetTitle`, `Note`, `CreatedAt`)
  - `LoadDocumentStatuses(ctx context.Context, docID int64) ([]DocumentStatusItem, error)`
  - `HandleStoreStatus(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response` (plus `StoreStatus`)
  - `HandleUpdateStatus(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response` (plus `UpdateStatus`)
  - `HandleDestroyStatus(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response` (plus `DestroyStatus`)
  - `HandleBulkDestroyStatuses(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response` (plus `BulkDestroyStatuses`)

- [ ] **Step 1: Write the failing tests**

Create `tests/feature/admin_document_statuses_test.go` testing:
1. `TestAdminDocumentStatusesCRUDAndInverseSync`:
   - `POST /admin/documents/{id}/statuses` with `regulation_status = "Mencabut"`, `target_document_id = target.ID`, `note = "Pasal 10"` creates the row on `source` AND automatically creates the inverse row (`"Dicabut Dengan"`, `target_document_id = source.ID`, `note = "Pasal 10"`) on `target`.
   - Duplicate `(document_id, target_document_id, regulation_status)` returns validation error `"Relasi perubahan dengan dokumen dan jenis perubahan yang sama sudah ada."`.
   - `PUT /admin/documents/{id}/statuses/{statusId}` updating `regulation_status` from `"Mengubah"` to `"Menetapkan"` or updating `note` updates the inverse row accordingly (and removes old inverse if type changed).
   - `DELETE /admin/documents/{id}/statuses/{statusId}` deletes both the row and its matching inverse row on `target_document_id` (leaving any unrelated status rows on `target` intact).
   - `POST /admin/documents/{id}/statuses/bulk-delete` deletes selected rows and their inverses, ignoring empty/foreign IDs.
2. `TestAdminDocumentStatusesRevokeAppliesTidakBerlaku`:
   - Seed a `LegalStatus{Name: "Tidak Berlaku"}`.
   - Creating `Mencabut` on `source` targeting `target` updates `target.LegalStatusID` to `Tidak Berlaku` (and `document_regulations.last_status` to `"Tidak Berlaku"` if a regulation row exists).
   - Creating `Dicabut Dengan` on `source` targeting `target` updates `source.LegalStatusID` to `Tidak Berlaku`.
   - Deleting the `Mencabut` row does NOT revert `target.LegalStatusID`.
3. `TestAdminDocumentStatusesLegacyLowercaseNormalization`:
   - A legacy `document_statuses` row with `regulation_status = "dicabut"` and `target_document_id = target.ID` is returned normalized as `"Dicabut Dengan"` and deleting it removes the matching inverse (`"Mencabut"` / `"mencabut"`) if present.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./tests/feature -run TestAdminDocumentStatuses`
Expected: FAIL (handlers/routes do not exist).

- [ ] **Step 3: Implement `handlers/admin/documents/statuses.go`**

Implement `LoadDocumentStatuses`, `HandleStoreStatus`, `HandleUpdateStatus`, `HandleDestroyStatus`, `HandleBulkDestroyStatuses`, `syncInverseStatus`, `deleteInverseStatus`, and `applyRevokeStatus` (looking up `legal_statuses` where `LOWER(name) = 'tidak berlaku'`, updating `documents.legal_status_id`, `document_regulations.last_status`, and refreshing search index if `search.From` / `services.From(ctx).Search` is available).

- [ ] **Step 4: Wire `RenderEdit`, `legislation/documents.go`, and `routes/web.go`**

- In `handlers/admin/documents/documents.go`: pass `document_statuses` from `LoadDocumentStatuses(ctx, doc.ID)` in `RenderEdit`.
- In `handlers/admin/legislation/documents/documents.go`: add `StoreStatus`, `UpdateStatus`, `DestroyStatus`, `BulkDestroyStatuses`.
- In `routes/web.go`: register under `/admin/documents` and `/admin/legislation/documents`:
  - `POST /{id}/statuses`
  - `PUT /{id}/statuses/{statusId}`
  - `DELETE /{id}/statuses/{statusId}`
  - `POST /{id}/statuses/bulk-delete`

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./tests/feature -run TestAdminDocumentStatuses`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add handlers/admin/documents/statuses.go handlers/admin/documents/documents.go handlers/admin/legislation/documents/documents.go routes/web.go tests/feature/admin_document_statuses_test.go
git commit -m "feat(admin): add Relasi Perubahan CRUD with inverse sync and revoke status"
```

---

### Task 4: Admin Edit Tabs, Relation Modals, & Public `DocumentShow.tsx`

**Files:**
- Create: `resources/js/components/ui/tabs.tsx`
- Create: `resources/js/components/ui/dialog.tsx`
- Create: `resources/js/components/documents/DocumentRelationsTab.tsx`
- Create: `resources/js/components/documents/DocumentStatusesTab.tsx`
- Create: `resources/js/components/documents/PublishedDocumentCombobox.tsx`
- Modify: `resources/js/pages/admin/documents/Form.tsx`
- Modify: `resources/js/pages/public/DocumentShow.tsx`

**Interfaces:**
- Consumes: Inertia props `document_relations`, `document_statuses`, `relation_type_options`, `change_type_options`, `form_context.relations_base_url`; endpoints from Tasks 2 & 3.
- Produces:
  - Tabbed document edit UI (`Detail Dokumen`, `Relasi Dokumen`, `Relasi Perubahan`)
  - Searchable published document selector (`PublishedDocumentCombobox`) querying `${baseUrl}/${documentId}/relation-targets?q=...`
  - `DocumentShow.tsx` rendering `context_detail ?? note` in *Dokumen terkait*

- [ ] **Step 1: Add shadcn/ui `tabs.tsx` and `dialog.tsx`**

Check `resources/js/components/ui/alert-dialog.tsx` and `package.json` (`@base-ui/react`) and add `resources/js/components/ui/tabs.tsx` and `resources/js/components/ui/dialog.tsx` using `@base-ui/react/tabs` and `@base-ui/react/dialog` matching the repo's existing `@/components/ui/*` styling (no ReUI imports).

- [ ] **Step 2: Create `PublishedDocumentCombobox.tsx`**

Create `resources/js/components/documents/PublishedDocumentCombobox.tsx`:
- Debounced async search against `${relationsBaseUrl}/${documentId}/relation-targets?q=${encodeURIComponent(query)}`.
- Displays options formatted as `[✅][${item.id}] - ${item.title}` (using existing `@/components/ui/popover` + `input` or `combobox` primitives).
- Supports pre-selected value label on Edit.

- [ ] **Step 3: Create `DocumentRelationsTab.tsx` and `DocumentStatusesTab.tsx`**

- `DocumentRelationsTab.tsx`:
  - Header with `Tambah Relasi` button and `Jenis Relasi` filter `Select`.
  - Table with checkbox selection, `Arah` badge (`outgoing` / `incoming`), `Jenis Relasi` badge (6 types + neutral legacy badge for `'document'`/`'regulation'`), `Dokumen Terkait`, `Detail` (`context_detail` with `note` fallback, truncated/wrapped), `Dibuat`, and row actions (`Edit` disabled/hidden for `incoming` or legacy rows, `Hapus` via `ConfirmDelete`).
  - Bulk delete bar when rows are selected.
  - Create/Edit `Dialog` with 2-column grid (`Jenis Relasi` select with helper description text + `PublishedDocumentCombobox`) and `Detail / Pasal / Catatan` `Textarea`.
- `DocumentStatusesTab.tsx`:
  - Header with `Tambah Relasi Perubahan` button.
  - Table with checkbox selection, `Jenis Perubahan` colored badge (8 types), `Judul`, `Remarks` (`note`), and row actions (`Edit`, `Hapus` via `ConfirmDelete`), plus bulk delete bar.
  - Create/Edit `Dialog` with 2-column grid (`Jenis Perubahan` select + `PublishedDocumentCombobox`) and `Remarks` `Textarea`.

- [ ] **Step 4: Wire tabs into `Form.tsx` and update `DocumentShow.tsx`**

- In `resources/js/pages/admin/documents/Form.tsx`: when `isEdit && document` is true, wrap the existing form + Lampiran card in `Tabs` (`Detail Dokumen`) and add `Relasi Dokumen` and `Relasi Perubahan` `TabsContent` panels. Keep create mode (`!isEdit`) unchanged.
- In `resources/js/pages/public/DocumentShow.tsx`: add `context_detail?: string | null` to `RelationItem` and display `clean(item.context_detail) || clean(item.note)` under *Dokumen terkait*.

- [ ] **Step 5: Verify frontend types, lint, build, and full Go test suite**

Run:
`npm run types:check && npm run check && npm run build && go test ./...`
Expected: All checks pass with zero TypeScript, lint, build, or Go test errors.

- [ ] **Step 6: Commit**

```bash
git add resources/js/components/ui/tabs.tsx resources/js/components/ui/dialog.tsx resources/js/components/documents/ resources/js/pages/admin/documents/Form.tsx resources/js/pages/public/DocumentShow.tsx
git commit -m "feat(ui): add Relasi Dokumen and Relasi Perubahan tabs on document edit page"
```
