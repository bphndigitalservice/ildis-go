# JDIHN Canonical Document Types Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the legacy four-root document-type tree with the locked JDIHN catalog, seed only that catalog on fresh installs, remap every existing type onto it, and emit only canonical `jenis` values in the feed.

**Architecture:** Store the JDIHN JSON as a Go catalog in `services/documenttypes`. One mapper matches old types by name+parent, unique name, alias, then parent fallback. Fresh setup seeds the catalog. The forward migration, legacy seeder, and MySQL importer all call `documenttypes.Remap`. Public `document_type_code` stays `1..4`. Feed and admin writes are restricted to the locked catalog.

**Tech Stack:** Go (`go.laravel.com` / PostgreSQL), React/Inertia document form, `go test`.

**Spec:** `docs/superpowers/specs/2026-12-27-jdihn-document-types-design.md`

## Global Constraints

- JDIHN JSON is the only accepted feed catalog, minus id `78` (`NASKAH AKADEMIK KEMENKUMHAM`).
- Fresh install seeds that catalog plus internal `PROGRAM PENYUSUNAN PUU` id `2000`.
- Keep public catalogs and `document_type_code` `1..4`.
- Same name under different JDIHN parents stays as separate nodes; migration picks by parent/root.
- Duplicate current names collapse using parent (`KEPUTUSAN`, `PERATURAN LEMBAGA`, `PERATURAN BADAN`, `AGREEMENT`).
- `/admin/document-types` is view-only.
- UI stays on shadcn/ui. Do not import ReUI except data-grid.
- Follow Laravel for Go docs from `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`. Do not guess APIs.
- Do not commit unless the user asks.

## File Structure

- Create: `services/documenttypes/catalog.go` — canonical rows, skip id 78, internal type 2000, catalog membership, public-code mapping
- Create: `services/documenttypes/map.go` — `MapType(old, catalog) int64`
- Create: `services/documenttypes/seed.go` — `Seed(ctx)`
- Create: `services/documenttypes/remap.go` — `Remap(ctx)` ID shift, FK rewrite, delete leftovers
- Create: `services/documenttypes/catalog_test.go`, `map_test.go`, `remap_test.go`
- Create: `database/migrations/2026_12_27_231800_remap_document_types_to_jdihn.go`
- Modify: `database/migrations/migrations.go`
- Modify: `services/setup/setup.go`, `services/setup/setup_test.go`
- Modify: `database/seeders/legacy.go`
- Modify: `services/migration/db_importer.go`
- Modify: `services/feed/jdihn.go`, `services/feed/jdihn_test.go`
- Modify: `services/legislation/tag.go`, `services/legislation/cluster.go`
- Modify: `services/institution/catalog.go`, `services/institution/catalog_test.go`
- Modify: `handlers/admin/documents/lookups.go`
- Modify: `resources/js/components/documents/form/types.ts`, `DocumentMetaFields.tsx`
- Modify: `handlers/admin/documenttypes/documenttypes.go`
- Modify: `resources/js/pages/admin/document-types/Index.tsx`, `Show.tsx`, `Form.tsx`
- Modify: `tests/feature/admin_document_types_test.go`, `tests/feature/admin_documents_subtype_test.go`

---

### Task 1: Canonical catalog

**Files:**
- Create: `services/documenttypes/catalog.go`
- Test: `services/documenttypes/catalog_test.go`

**Interfaces:**
- Produces:
  - `type Entry struct { ID int64; Code string; ParentID *int64; Name string; Abbreviation string; Status string }`
  - `func Catalog() []Entry`
  - `func InternalProgramType() Entry`
  - `func IsFeedTypeID(id int64) bool`
  - `func IsFeedTypeName(name string) bool`
  - `func PublicCodeForRoot(rootID int64) int16`
  - `func RootsForPublicCode(code int16) []int64`
  - `const InternalProgramTypeID int64 = 2000`
  - `const IDShift int64 = 100000`

- [ ] **Step 1: Write the failing catalog test**

```go
package documenttypes_test

import (
	"testing"

	"app/services/documenttypes"
)

func TestCatalogOmitsKemenkumhamAndKeepsJDIHNIDs(t *testing.T) {
	entries := documenttypes.Catalog()
	if len(entries) == 0 {
		t.Fatal("expected canonical catalog")
	}
	byID := map[int64]documenttypes.Entry{}
	for _, entry := range entries {
		byID[entry.ID] = entry
		if entry.ID == 78 || entry.Name == "NASKAH AKADEMIK KEMENKUMHAM" {
			t.Fatalf("catalog must omit NASKAH AKADEMIK KEMENKUMHAM, got %+v", entry)
		}
	}
	if _, ok := byID[9]; !ok || byID[9].Name != "UNDANG-UNDANG" {
		t.Fatalf("expected UNDANG-UNDANG id 9, got %+v", byID[9])
	}
	if byID[2].Name != "PERATURAN PERUNDANG-UNDANGAN TINGKAT DAERAH" {
		t.Fatalf("expected daerah root id 2, got %+v", byID[2])
	}
	if documenttypes.IsFeedTypeID(78) || documenttypes.IsFeedTypeID(documenttypes.InternalProgramTypeID) {
		t.Fatal("feed must reject omitted and internal types")
	}
	if !documenttypes.IsFeedTypeName("PERATURAN BUPATI") {
		t.Fatal("expected PERATURAN BUPATI to be a feed type")
	}
	if documenttypes.PublicCodeForRoot(2) != 1 || documenttypes.PublicCodeForRoot(4) != 2 {
		t.Fatalf("unexpected public codes: daerah=%d monografi=%d", documenttypes.PublicCodeForRoot(2), documenttypes.PublicCodeForRoot(4))
	}
	if documenttypes.PublicCodeForRoot(1109) != 3 || documenttypes.PublicCodeForRoot(6) != 4 {
		t.Fatal("instrumen internasional must map to artikel; putusan root must map to putusan")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./services/documenttypes -run TestCatalogOmitsKemenkumhamAndKeepsJDIHNIDs -v`
Expected: FAIL with package or function not found

- [ ] **Step 3: Write the catalog**

Create `services/documenttypes/catalog.go` with every JSON object from the approved catalog except id `78`. Use JSON `id`, `second_id` as `Code`, `parent_id` `0` as nil parent, `name`, abbreviation defaulting to name, status `master`.

```go
package documenttypes

import "strings"

const (
	InternalProgramTypeID int64 = 2000
	IDShift               int64 = 100000
)

type Entry struct {
	ID           int64
	Code         string
	ParentID     *int64
	Name         string
	Abbreviation string
	Status       string
}

func ptr(id int64) *int64 { return &id }

func Catalog() []Entry {
	return []Entry{
		{ID: 1, Code: "1", Name: "PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT", Abbreviation: "PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT", Status: "master"},
		{ID: 2, Code: "2", Name: "PERATURAN PERUNDANG-UNDANGAN TINGKAT DAERAH", Abbreviation: "PERATURAN PERUNDANG-UNDANGAN TINGKAT DAERAH", Status: "master"},
		// remaining JSON rows except id 78, with ParentID set from parent_id
	}
}

func InternalProgramType() Entry {
	parent := int64(4)
	return Entry{ID: InternalProgramTypeID, Code: "4:2000", ParentID: &parent, Name: "PROGRAM PENYUSUNAN PUU", Abbreviation: "PROGRAM PENYUSUNAN PUU", Status: "master"}
}

func IsFeedTypeID(id int64) bool {
	for _, entry := range Catalog() {
		if entry.ID == id {
			return true
		}
	}
	return false
}

func IsFeedTypeName(name string) bool {
	want := strings.ToUpper(strings.TrimSpace(name))
	for _, entry := range Catalog() {
		if strings.ToUpper(entry.Name) == want {
			return true
		}
	}
	return false
}

func PublicCodeForRoot(rootID int64) int16 {
	switch rootID {
	case 1, 2, 3, 102, 1102, 1294:
		return 1
	case 4:
		return 2
	case 5, 1109:
		return 3
	case 6:
		return 4
	default:
		return 1
	}
}

func RootsForPublicCode(code int16) []int64 {
	switch code {
	case 1:
		return []int64{1, 2, 3, 102, 1102, 1294}
	case 2:
		return []int64{4}
	case 3:
		return []int64{5, 1109}
	case 4:
		return []int64{6}
	default:
		return nil
	}
}
```

Fill every remaining JSON row from the user-supplied catalog. After writing, catalog length must be 194: 195 JSON objects minus omitted id `78`.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./services/documenttypes -run TestCatalogOmitsKemenkumhamAndKeepsJDIHNIDs -v`
Expected: PASS

---

### Task 2: Type mapper

**Files:**
- Create: `services/documenttypes/map.go`
- Test: `services/documenttypes/map_test.go`

**Interfaces:**
- Consumes: `Catalog()`, `PublicCodeForRoot`
- Produces:
  - `type LegacyType struct { ID int64; ParentID *int64; ParentName string; RootID int64; RootName string; Name string }`
  - `func MapType(old LegacyType) int64`

- [ ] **Step 1: Write the failing mapper tests**

```go
package documenttypes_test

import (
	"testing"

	"app/services/documenttypes"
)

func legacy(id int64, name, parentName, rootName string, parentID, rootID int64) documenttypes.LegacyType {
	var parent *int64
	if parentID > 0 {
		parent = &parentID
	}
	return documenttypes.LegacyType{ID: id, ParentID: parent, ParentName: parentName, RootID: rootID, RootName: rootName, Name: name}
}

func TestMapTypeResolvesDuplicatesAliasesAndFallback(t *testing.T) {
	cases := []struct {
		name string
		old  documenttypes.LegacyType
		want int64
	}{
		{"keputusan lembaga negara", legacy(41, "KEPUTUSAN", "PERATURAN LEMBAGA NEGARA", "PERATURAN PERUNDANG-UNDANGAN", 17, 1), 44},
		{"keputusan lpnk", legacy(46, "KEPUTUSAN", "PERATURAN LEMBAGA PEMERINTAH NON KEMENTERIAN", "PERATURAN PERUNDANG-UNDANGAN", 18, 1), 48},
		{"keputusan lns", legacy(54, "KEPUTUSAN", "PERATURAN LEMBAGA NON STRUKTURAL", "PERATURAN PERUNDANG-UNDANGAN", 19, 1), 56},
		{"peraturan lembaga lpnk", legacy(44, "PERATURAN LEMBAGA", "PERATURAN LEMBAGA PEMERINTAH NON KEMENTERIAN", "PERATURAN PERUNDANG-UNDANGAN", 18, 1), 46},
		{"peraturan lembaga lns", legacy(50, "PERATURAN LEMBAGA", "PERATURAN LEMBAGA NON STRUKTURAL", "PERATURAN PERUNDANG-UNDANGAN", 19, 1), 52},
		{"peraturan badan lpnk", legacy(43, "PERATURAN BADAN", "PERATURAN LEMBAGA PEMERINTAH NON KEMENTERIAN", "PERATURAN PERUNDANG-UNDANGAN", 18, 1), 46},
		{"agreement artikel", legacy(130, "AGREEMENT", "ARTIKEL/MAJALAH HUKUM", "ARTIKEL/MAJALAH HUKUM", 3, 3), 899},
		{"menteri alias", legacy(25, "PERATURAN MENTERI", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 27},
		{"kemenkumham alias", legacy(76, "NASKAH AKADEMIK KEMENKUMHAM", "MONOGRAFI HUKUM", "MONOGRAFI HUKUM", 2, 2), 79},
		{"perda kabupaten", legacy(56, "PERATURAN DAERAH KABUPATEN", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 58},
		{"uud 1945", legacy(20, "UUD 1945", "UNDANG-UNDANG DASAR", "PERATURAN PERUNDANG-UNDANGAN", 5, 1), 22},
	}
	for _, tc := range cases {
		if got := documenttypes.MapType(tc.old); got != tc.want {
			t.Errorf("%s: MapType() = %d, want %d", tc.name, got, tc.want)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./services/documenttypes -run TestMapTypeResolvesDuplicatesAliasesAndFallback -v`
Expected: FAIL with `MapType` not defined

- [ ] **Step 3: Implement MapType**

```go
package documenttypes

import "strings"

type LegacyType struct {
	ID         int64
	ParentID   *int64
	ParentName string
	RootID     int64
	RootName   string
	Name       string
}

func MapType(old LegacyType) int64 {
	name := normalize(old.Name)
	parent := normalize(old.ParentName)
	root := normalize(old.RootName)

	if id, ok := matchNameParent(name, parent, root); ok {
		return id
	}
	if alias, ok := aliases[name]; ok {
		if id, ok := matchNameParent(alias, parent, root); ok {
			return id
		}
		if id, ok := uniqueName(alias); ok {
			return id
		}
	}
	if id, ok := uniqueName(name); ok {
		return id
	}
	if id, ok := parentFallback(parent, root); ok {
		return id
	}
	return fallbackRoot(root)
}

func normalize(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}
```

Implement `aliases` with every alias in the spec. `matchNameParent` prefers a catalog node whose name matches and whose parent name or root maps onto the old parent/root (`PERATURAN LEMBAGA NEGARA` → `LEMBAGA NEGARA`, `MONOGRAFI HUKUM` stays, `ARTIKEL/MAJALAH HUKUM` → `ARTIKEL HUKUM`). Duplicate names such as `PERATURAN LEMBAGA` must not use `uniqueName`. `parentFallback` maps unmatched names to the nearest new parent/jenis. `fallbackRoot` returns `1`, `4`, `5`, or `6` from the old root name.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./services/documenttypes -run TestMapTypeResolvesDuplicatesAliasesAndFallback -v`
Expected: PASS

---

### Task 3: Seed and remap

**Files:**
- Create: `services/documenttypes/seed.go`
- Create: `services/documenttypes/remap.go`
- Test: `services/documenttypes/remap_test.go`

**Interfaces:**
- Consumes: `Catalog()`, `InternalProgramType()`, `MapType`, `IDShift`, `PublicCodeForRoot`
- Produces:
  - `func Seed(ctx context.Context) error`
  - `func Remap(ctx context.Context) error`

- [ ] **Step 1: Write the failing remap test**

```go
package documenttypes_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/documenttypes"
	"app/tests"
)

func TestRemapShiftsLegacyIDsAndRewritesDocuments(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	root := models.DocumentType{ID: 1, Code: "1", Name: "PERATURAN PERUNDANG-UNDANGAN", Abbreviation: "PUU", IsIntegrated: true}
	if err := model.Create(ctx, &root); err != nil {
		t.Fatal(err)
	}
	parentID := int64(1)
	old := models.DocumentType{ID: 62, Code: "1:62", ParentID: &parentID, Name: "PERATURAN BUPATI", Abbreviation: "PERBUP", IsIntegrated: true}
	if _, err := db.Exec(ctx, `
		INSERT INTO document_types (id, code, parent_id, name, abbreviation, is_integrated)
		VALUES (1, '1', NULL, 'PERATURAN PERUNDANG-UNDANGAN', 'PUU', true),
		       (62, '1:62', 1, 'PERATURAN BUPATI', 'PERBUP', true)
	`); err != nil {
		t.Fatal(err)
	}
	doc := models.Document{DocumentTypeCode: 1, DocumentTypeID: &old.ID, Title: "Perbup Contoh", IsPublished: true}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatal(err)
	}

	if err := documenttypes.Remap(ctx); err != nil {
		t.Fatal(err)
	}

	mapped, err := model.Find[models.DocumentType](ctx, 64)
	if err != nil {
		t.Fatal(err)
	}
	if mapped.Name != "PERATURAN BUPATI" {
		t.Fatalf("expected canonical PERATURAN BUPATI id 64, got %+v", mapped)
	}
	if err := client.Refresh(&doc); err != nil {
		t.Fatal(err)
	}
	if doc.DocumentTypeID == nil || *doc.DocumentTypeID != 64 {
		t.Fatalf("document_type_id = %v, want 64", doc.DocumentTypeID)
	}
	if doc.DocumentTypeCode != 1 {
		t.Fatalf("document_type_code = %d, want 1", doc.DocumentTypeCode)
	}
	if _, err := model.Query[models.DocumentType]().WhereEq("name", "NASKAH AKADEMIK KEMENKUMHAM").First(ctx); err == nil {
		t.Fatal("kemenkumham type must not remain")
	}
	program, err := model.Find[models.DocumentType](ctx, documenttypes.InternalProgramTypeID)
	if err != nil || program.Name != "PROGRAM PENYUSUNAN PUU" {
		t.Fatalf("expected internal program type, got %+v err=%v", program, err)
	}
}
```

If inserting explicit ids is blocked by the model layer, keep the raw SQL insert shown above and drop the unused `model.Create` for types.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./services/documenttypes -run TestRemapShiftsLegacyIDsAndRewritesDocuments -v`
Expected: FAIL with `Remap` not defined

- [ ] **Step 3: Implement Seed and Remap**

`Seed` inserts every `Catalog()` row plus `InternalProgramType()` with `ON CONFLICT (id) DO UPDATE` of code, parent, name, abbreviation, status. Then reset the sequence to `MAX(id)`.

`Remap`:
1. If `document_types` is empty, call `Seed` and return.
2. If every row id is already in the catalog or id `2000`, call `Seed` and return.
3. Snapshot old types with parent/root names.
4. `UPDATE document_types SET id = id + 100000`; rewrite `parent_id`, `documents.document_type_id`, `draft_regulations.document_type_id` by the same shift. Drop/recreate the self-FK if PostgreSQL blocks the id update, or update parent_id first to NULL, shift ids, then restore parents using the snapshot.
5. `Seed`.
6. For each snapshot row, `MapType`, then rewrite documents and drafts from `oldID+100000` to the mapped id.
7. Recompute `documents.document_type_code` by walking to the new root and calling `PublicCodeForRoot`.
8. Delete types whose id is not in the catalog and not `2000`.
9. Reset the sequence.

Use `go.laravel.com/db` and pass `ctx` through every query.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./services/documenttypes -run TestRemapShiftsLegacyIDsAndRewritesDocuments -v`
Expected: PASS

---

### Task 4: Migration and install paths

**Files:**
- Create: `database/migrations/2026_12_27_231800_remap_document_types_to_jdihn.go`
- Modify: `database/migrations/migrations.go`
- Modify: `services/setup/setup.go`
- Modify: `services/setup/setup_test.go`
- Modify: `database/seeders/legacy.go`
- Modify: `services/migration/db_importer.go`

**Interfaces:**
- Consumes: `documenttypes.Seed`, `documenttypes.Remap`
- Produces: fresh setup and import paths that leave only the canonical catalog

- [ ] **Step 1: Write the failing setup assertions**

In `services/setup/setup_test.go`, replace the parent-id `1` regulation checks with:

```go
	types, err := model.Query[models.DocumentType]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, dt := range types {
		names[dt.Name] = true
		if dt.Name == "NASKAH AKADEMIK KEMENKUMHAM" || dt.Name == "PERATURAN MENTERI" {
			t.Errorf("fresh install seeded non-canonical type %q", dt.Name)
		}
	}
	for _, mustHave := range []string{
		"PERATURAN DAERAH KABUPATEN",
		"PERATURAN BUPATI",
		"PERATURAN KEMENTERIAN",
		"UNDANG-UNDANG",
		"PROGRAM PENYUSUNAN PUU",
	} {
		if !names[mustHave] {
			t.Errorf("expected seeded document_type %q", mustHave)
		}
	}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./services/setup -run TestCompleteFreshSeedsAdminSettingsAndRegulationTypes -v`
Expected: FAIL because fresh setup still seeds the old four roots and member-type subset

- [ ] **Step 3: Wire Seed/Remap into install paths**

Generate or add migration `2026_12_27_231800_remap_document_types_to_jdihn` that calls `documenttypes.Remap(ctx)` and register it in `migrations.All`.

In `EnsureBaseReferenceData`, replace the four-root insert and member-type regulation insert with `documenttypes.Seed(ctx)` then `legislation.TagFormationTypes(ctx)`.

In `legacy.go`, after all tables including `document_types` and `documents` are seeded, call `documenttypes.Remap(ctx)` before `legislation.TagFormationTypes`.

In `migration.RunDB`, after the import loop finishes, call `documenttypes.Remap(ctx)`.

- [ ] **Step 4: Run setup test**

Run: `go test ./services/setup -run TestCompleteFreshSeedsAdminSettingsAndRegulationTypes -v`
Expected: PASS

---

### Task 5: Feed filter

**Files:**
- Modify: `services/feed/jdihn.go`
- Modify: `services/feed/jdihn_test.go`

**Interfaces:**
- Consumes: `documenttypes.IsFeedTypeID`
- Produces: feed rows only for canonical types

- [ ] **Step 1: Write the failing feed test**

Add to `services/feed/jdihn_test.go` a test that creates one published document on canonical `UNDANG-UNDANG` and one on internal program type `2000`, then asserts `QueryItems` returns only the canonical document and `jenis == "UNDANG-UNDANG"`. Seed those two types with `documenttypes.Seed`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./services/feed -run TestFeedOmitsInternalAndNonCanonicalTypes -v`
Expected: FAIL because the current query includes every published integrated document

- [ ] **Step 3: Filter QueryItems**

After loading rows, skip any row whose `document_type_id` is nil or `!documenttypes.IsFeedTypeID(*id)`. Keep `jenis` as the canonical type name.

- [ ] **Step 4: Run feed tests**

Run: `go test ./services/feed -v`
Expected: PASS

---

### Task 6: Legislation tags and institution names

**Files:**
- Modify: `services/legislation/tag.go`
- Modify: `services/legislation/cluster.go`
- Modify: `services/institution/catalog.go`
- Modify: `services/institution/catalog_test.go`

**Interfaces:**
- Consumes: canonical ids `79`, `624`, `80`, `81`, `82`, `85`, `94`, `688`, `720`, `2000`
- Produces: formation tags on the new tree; pinned institution names that exist in the catalog

- [ ] **Step 1: Write the failing institution test**

```go
func TestMinistryPinsUseJDIHNNames(t *testing.T) {
	mt, ok := institution.FindMemberType("ministry")
	if !ok {
		t.Fatal("missing ministry member type")
	}
	if mt.Regulations[0].Name != "PERATURAN KEMENTERIAN" {
		t.Fatalf("expected PERATURAN KEMENTERIAN, got %q", mt.Regulations[0].Name)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./services/institution -run TestMinistryPinsUseJDIHNNames -v`
Expected: FAIL with `PERATURAN MENTERI`

- [ ] **Step 3: Update names and tags**

Institution catalog replacements:
- `PERATURAN MENTERI` → `PERATURAN KEMENTERIAN`
- `KEPUTUSAN MENTERI` → `KEPUTUSAN KEMENTERIAN`
- `INSTRUKSI MENTERI` → `INSTRUKSI KEMENTERIAN`
- `PERATURAN BERSAMA MENTERI` → `PERATURAN BERSAMA`
- `KEPUTUSAN` → `KEPUTUSAN LEMBAGA NEGARA` / `KEPUTUSAN LEMBAGA PEMERINTAH NON KEMENTERIAN` / `KEPUTUSAN LEMBAGA NON STRUKTURAL` by member type
- `PERATURAN BADAN` → `PERATURAN LEMBAGA`
- `PERATURAN SENAT` → `PERATURAN PERGURUAN TINGGI`
- `KEPUTUSAN REKTOR` → `KEPUTUSAN PERGURUAN TINGGI`
- `SURAT EDARAN` → `SURAT EDARAN KEMENTERIAN` or `SURAT EDARAN LEMBAGA NEGARA` by member type
- `INSTRUKSI` → `INSTRUKSI LEMBAGA NON STRUKTURAL` or the matching JDIHN instruksi
- `KEPUTUSAN KEPALA KANTOR WILAYAH` / `KEPUTUSAN KEPALA UPT` → `KEPUTUSAN KEMENTERIAN`

`TagFormationTypes` must not rename any row to `NASKAH AKADEMIK KEMENKUM`. Tag by name:
`NASKAH AKADEMIK`, `PENELITIAN HUKUM`, `PENELITIAN HUKUM DAN HAM`, `PENGKAJIAN HUKUM`, `PENGKAJIAN KONSTITUSI`, `ANALISIS DAN EVALUASI`, `RANCANGAN`, `RISALAH SIDANG`, `RISALAH DPRD`, `PROGRAM PENYUSUNAN PUU`.
Ensure id `2000` exists under parent `4`. Do not insert under old parent `2`.

`ResolveRootDocumentTypeCode` must use `documenttypes.PublicCodeForRoot` after walking to the root.

- [ ] **Step 4: Run tests**

Run: `go test ./services/institution ./services/legislation -v`
Expected: PASS

---

### Task 7: Document form catalog roots

**Files:**
- Modify: `handlers/admin/documents/lookups.go`
- Modify: `resources/js/components/documents/form/types.ts`
- Modify: `resources/js/components/documents/form/DocumentMetaFields.tsx`
- Modify: `tests/feature/admin_documents_subtype_test.go`

**Interfaces:**
- Consumes: `documenttypes.RootsForPublicCode`, `PublicCodeForRoot`
- Produces: jenis lists from every root in the selected public catalog; leaf-type validation against those roots

- [ ] **Step 1: Write the failing subtype test**

Update `TestAdminDocumentsRequireSubtypeAfterType` to seed canonical roots with `documenttypes.Seed`, then assert a peraturan create without `document_type_id` is invalid, a monografi id is rejected for code 1, and `PERATURAN BUPATI` id `64` is accepted for code 1.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestAdminDocumentsRequireSubtypeAfterType -v`
Expected: FAIL because `rootTypeID` still treats id `1` as the only peraturan root

- [ ] **Step 3: Accept any catalog root for the public code**

In `lookups.go`, replace `rootTypeID` / `typeBelongsToRoot` so a selected type is valid when walking to its root yields a root whose `PublicCodeForRoot` equals `document_type_code`. Require a leaf: if the selected type has children, return `"Pilih bentuk dokumen."`

In `types.ts`:

```ts
const ROOTS_BY_CODE: Record<number, number[]> = {
    1: [1, 2, 3, 102, 1102, 1294],
    2: [4],
    3: [5, 1109],
    4: [6],
};

export function rootsForCode(types: DocumentTypeOption[], code: number): number[] {
    const allowed = new Set(ROOTS_BY_CODE[code] ?? []);
    return types.filter((type) => type.parent_id == null && allowed.has(type.id)).map((type) => type.id);
}

export function jenisOptionsForCode(types: DocumentTypeOption[], code: number): DocumentTypeOption[] {
    const roots = new Set(rootsForCode(types, code));
    return types.filter((type) => type.parent_id != null && roots.has(type.parent_id));
}
```

Update `selectionFromTypeId` to treat a node as jenis when its parent is one of those roots. In `DocumentMetaFields.tsx`, build jenis options with `jenisOptionsForCode`.

- [ ] **Step 4: Run tests and typecheck**

Run: `go test ./tests/feature -run TestAdminDocumentsRequireSubtypeAfterType -v`
Run: `npm run types:check`
Expected: PASS

---

### Task 8: Lock admin document types

**Files:**
- Modify: `handlers/admin/documenttypes/documenttypes.go`
- Modify: `resources/js/pages/admin/document-types/Index.tsx`
- Modify: `resources/js/pages/admin/document-types/Show.tsx`
- Modify: `resources/js/pages/admin/document-types/Form.tsx`
- Modify: `tests/feature/admin_document_types_test.go`

**Interfaces:**
- Produces: GET index/show still 200; create/store/edit/update/destroy return 403 or redirect with an error and do not change rows

- [ ] **Step 1: Rewrite the failing admin tests**

Replace create/update/delete success assertions with:

```go
	client.ActingAs(&adminUser).Get("/admin/document-types").AssertOK()
	client.ActingAs(&adminUser).Post("/admin/document-types", url.Values{
		"code": {"UU"}, "name": {"Undang-Undang"}, "abbreviation": {"UU"},
	}).AssertStatus(http.StatusForbidden)
	client.AssertDatabaseMissing("document_types", db.Values{"name": "Undang-Undang"})
```

Keep auth/permission tests. Drop tests that require successful writes.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestAdminDocumentTypes -v`
Expected: FAIL because writes still succeed

- [ ] **Step 3: Block writes and hide actions**

`Create`, `Store`, `Edit`, `Update`, and `Destroy` return `web.Abort(http.StatusForbidden)`.
Hide Tambah/Ubah/Hapus controls on Index and Show. Leave Index and Show readable.

- [ ] **Step 4: Run admin type tests**

Run: `go test ./tests/feature -run TestAdminDocumentTypes -v`
Expected: PASS

---

### Task 9: Full verification

**Files:**
- Modify: any remaining tests that create ad-hoc document types and expect writes or old ids

- [ ] **Step 1: Run Go tests**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 2: Vet and format**

Run: `go vet ./...`
Run: `gofmt -w .`
Expected: no vet errors

- [ ] **Step 3: Frontend checks**

Run: `npm run types:check`
Run: `npm run check`
Expected: PASS

- [ ] **Step 4: Browser check**

Open `/admin/document-types` and confirm the JDIHN tree is visible and create/edit/delete are gone. Open `/admin/documents/create`, choose Peraturan, and confirm jenis includes `PERATURAN BUPATI` and `UNDANG-UNDANG`. Confirm `/admin/documents/create` for Monografi still lists `NASKAH AKADEMIK` and does not list `NASKAH AKADEMIK KEMENKUMHAM`.

## Self-review

- Catalog, omit kemenkumham, internal type 2000: Task 1
- Duplicate/parent mapping and aliases: Task 2
- ID shift remap: Task 3
- Fresh seed, legacy seed, MySQL import, forward migration: Task 4
- Feed filter: Task 5
- Legislation tags and institution names: Task 6
- Four public catalogs and multi-root jenis: Task 7
- View-only admin: Task 8
- No TBD/TODO placeholders remain in task steps
- `MapType`, `Seed`, `Remap`, `PublicCodeForRoot`, and `RootsForPublicCode` names are consistent across tasks
