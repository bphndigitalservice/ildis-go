# JDIHN Canonical Document Types Design

**Date:** 2026-12-27
**Status:** Approved

## Intent & Why

JDIHN feed `jenis` values must match the official document-type catalog. The current `document_types` tree is the older ILDIS four-root catalog (`PERATURAN PERUNDANG-UNDANGAN`, `MONOGRAFI HUKUM`, `ARTIKEL/MAJALAH HUKUM`, `PUTUSAN`) with local names, duplicate names, and institution-specific types that JDIHN will reject.

This change installs one locked JDIHN catalog, seeds only that catalog on a new installation, and remaps every existing `document_type_id` onto the new nodes so the feed can emit only accepted names.

## Goals

- Treat the attached JDIHN JSON as the only accepted document-type catalog for feed `jenis`.
- Omit `NASKAH AKADEMIK KEMENKUMHAM` (JSON id `78`) from seed, catalog, and feed.
- Seed a fresh installation with that catalog only, plus the internal `PROGRAM PENYUSUNAN PUU` type used by legislation formation.
- On migrate, map every existing document type onto a canonical node, collapse duplicate names, then delete non-canonical rows.
- Keep the four public catalogs and `document_type_code` values `1..4` (Peraturan, Monografi, Artikel, Putusan).
- Lock `/admin/document-types` to view-only so staff cannot create, rename, or delete catalog rows.

## Non-Goals

- Expanding public routes beyond `/peraturan`, `/monografi`, `/artikel`, and `/putusan`.
- Changing `document_type_code` to the ten JDIHN roots.
- Keeping custom local document types after migration.
- Emitting `PROGRAM PENYUSUNAN PUU` or `NASKAH AKADEMIK KEMENKUMHAM` in the feed.

## Catalog

Source of truth is the JDIHN JSON supplied for this change, stored as a Go catalog.

Rules:

- Use JSON `id` as `document_types.id`.
- Use JSON `second_id` as `document_types.code`.
- Treat `parent_id = 0` as a root (`parent_id` NULL).
- Skip JSON id `78` (`NASKAH AKADEMIK KEMENKUMHAM`).
- Default `abbreviation` to the type `name` when the JSON has no abbreviation.
- Persist JSON `status` (`master`).
- Insert `PROGRAM PENYUSUNAN PUU` as an internal child of `MONOGRAFI HUKUM` (id `4`) with reserved id `2000`, outside the JDIHN id set. Tag it `legislation_formation`. Exclude it from the feed.

Public catalog mapping from JDIHN roots:

| `document_type_code` | Public catalog | JDIHN roots |
| --- | --- | --- |
| 1 | Peraturan | 1 pusat, 2 daerah, 3 kolonial, 102 perjanjian, 1102 perguruan tinggi, 1294 sekjen DPR |
| 2 | Monografi | 4 monografi hukum |
| 3 | Artikel | 5 artikel hukum, 1109 instrumen internasional |
| 4 | Putusan | 6 putusan / yurisprudensi |

The document form lists jenis as children of every root in the selected catalog, then bentuk as children of the selected jenis.

## Duplicate Names

Same name under different JDIHN parents stays as separate catalog nodes. Migration chooses the node whose parent/root matches the old type.

Keep these as distinct nodes:

- `PERATURAN BERSAMA` 28 (pusat) and 66 (daerah)
- `PERJANJIAN KERJA SAMA` 104, 763 (daerah), 1147 (perguruan tinggi)
- `PERATURAN KETUA` 787 (LPNK) and 808 (LNS)
- `PERATURAN DEWAN` 51 (LNS) and 841 (LPNK)
- `PERATURAN KOMISI` 50 (lembaga negara) and 911 (LNS)
- `PERATURAN ESELON 1` 34 (kementerian) and 867 (LPNK); `PERATURAN ESELON I` 810 maps to 810
- `KEPUTUSAN ESELON 1` 35 and 868
- `KEPUTUSAN PIMPINAN DPRD` 696 (daerah) and 986 (pusat)
- `TREATY` 900 (artikel) and 1111 (instrumen internasional)
- `AGREEMENT` 899 (artikel) and 1115 (instrumen internasional)

Current duplicate-name rows collapse onto one new node each, using parent:

| Current name | Current parents | Target |
| --- | --- | --- |
| `KEPUTUSAN` | Lembaga Negara / LPNK / LNS | `KEPUTUSAN LEMBAGA NEGARA` 44, `KEPUTUSAN LEMBAGA PEMERINTAH NON KEMENTERIAN` 48, `KEPUTUSAN LEMBAGA NON STRUKTURAL` 56 |
| `PERATURAN LEMBAGA` | LPNK / LNS | `PERATURAN LEMBAGA` 46, then 52 |
| `PERATURAN BADAN` | LPNK / LNS | `PERATURAN LEMBAGA` 46, then 52 |
| `AGREEMENT` | Artikel (two rows) | `AGREEMENT` 899 under Artikel Hukum |

## Mapper

One mapper is used by the forward migration, legacy seeder, and MySQL importer.

Match order for each old type:

1. Name + parent/root.
2. Unique JDIHN name.
3. Alias.
4. Nearest JDIHN parent/jenis.
5. Catalog root for the old `document_type_code` if nothing else matches.

Aliases include at least:

- `PERATURAN MENTERI` → `PERATURAN KEMENTERIAN`
- `KEPUTUSAN MENTERI` → `KEPUTUSAN KEMENTERIAN`
- `INSTRUKSI MENTERI` → `INSTRUKSI KEMENTERIAN`
- `PERATURAN BERSAMA MENTERI` → `PERATURAN BERSAMA` (pusat)
- `KEPUTUSAN BERSAMA MENTERI` → `KEPUTUSAN BERSAMA`
- `INSTRUKSI BERSAMA MENTERI` → `INSTRUKSI BERSAMA`
- `PERJANJIAN KERJASAMA` / `PERJANJIAN` → `PERJANJIAN KERJA SAMA` (choose the node by parent/root)
- `NASKAH AKADEMIK KEMENKUM` / `NASKAH AKADEMIK KEMENKUMHAM` → `NASKAH AKADEMIK`
- `PERATURAN KOLONIAL` → `PERATURAN PERUNDANG-UNDANGAN TINGKAT KOLONIAL`
- `ARTIKEL/MAJALAH HUKUM` → `ARTIKEL HUKUM` root
- `PUTUSAN` → `PUTUSAN / YURISPRUDENSI`
- `PERATURAN PERUNDANG-UNDANGAN` → `PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT`
- `ARTIKEL ILMIAH` / `ARTIKEL HUKUM` (legacy leaf) → `ARTIKEL`
- `KONVENSI` → `CONVENTION` under instrumen internasional when the old parent is the international root; otherwise `KONVENSI` under artikel
- `PENELITIAN HUKUM DAN HAM` stays as JSON id `80`; legacy `PENELITIAN HUKUM` maps to JSON id `624` when present, otherwise `80`
- `RISALAH RAPAT` / `RISALAH PEMBAHASAN` → `RISALAH SIDANG`
- `SURAT EDARAN` → nearest surat edaran node by parent, otherwise `SURAT EDARAN KEMENTERIAN`
- `INSTRUKSI` under LPNK → `INSTRUKSI LEMBAGA PEMERINTAH NON KEMENTERIAN`
- `KEPUTUSAN SETINGKAT ESELON 1` → `KEPUTUSAN ESELON 1`
- Unmatched leftovers go to the nearest parent in the new tree, then the catalog root for that public catalog

ID collision handling:

1. Snapshot old types.
2. Shift old `document_types.id` values to `id + 100000`, and rewrite `parent_id`, `documents.document_type_id`, and `draft_regulations.document_type_id`.
3. Insert the canonical catalog with JDIHN ids.
4. Map each shifted old type to a canonical id and rewrite those FKs.
5. Recompute `documents.document_type_code` from the new root onto `1..4`.
6. Delete every non-canonical type except internal id `2000`.
7. Reset the `document_types` sequence to `MAX(id)`.

## Install Paths

- **Fresh setup:** `EnsureBaseReferenceData` inserts the canonical catalog and internal type. It no longer inserts the old four roots or member-type-only regulation subsets. Institution title pinning still uses names, updated to JDIHN names (`PERATURAN KEMENTERIAN` instead of `PERATURAN MENTERI`, and similar).
- **Legacy seeder:** import the old `document_type` rows first so documents keep their original type ids, then run the same mapper used by the forward migration.
- **MySQL migration install:** import as today, then run the same mapper.
- **Existing databases:** a forward migration runs the mapper. Fresh databases with an empty `document_types` table skip remapping and only seed the canonical catalog when setup runs.

## Feed

`QueryItems` includes a document only when its type is in the JDIHN catalog (not the internal program type). `jenis` is the canonical `document_types.name`.

## Admin UI

- Index and Show remain readable.
- Create, Store, Edit, Update, and Destroy are blocked.
- Index/Show hide create, edit, and delete actions.

## Legislation Formation

`TagFormationTypes` stops renaming a row to `NASKAH AKADEMIK KEMENKUM`. It tags the new ids for:

- `NASKAH AKADEMIK`
- `PENELITIAN HUKUM` / `PENELITIAN HUKUM DAN HAM`
- `PENGKAJIAN HUKUM`
- `PENGKAJIAN KONSTITUSI`
- `ANALISIS DAN EVALUASI`
- `RANCANGAN`
- `RISALAH SIDANG` / `RISALAH DPRD`
- internal `PROGRAM PENYUSUNAN PUU`

## Testing

- Mapper unit tests: duplicate `KEPUTUSAN` / `PERATURAN LEMBAGA` / `AGREEMENT`, parent-aware names, aliases, Kemenkumham → Naskah Akademik, parent fallback, ID shift.
- Setup test: fresh install seeds only the locked catalog plus the internal type, and does not seed `NASKAH AKADEMIK KEMENKUMHAM`.
- Feed test: canonical `jenis`; internal type omitted.
- Admin document-type tests: writes rejected; index/show still work.
- Document form still requires a leaf type and still scopes by public catalog.

## Files

- `services/documenttypes/` catalog, seed, and mapper
- `database/migrations/` forward remap migration
- `services/setup/setup.go` fresh seed
- `database/seeders/legacy.go` and `services/migration/` post-import map
- `services/feed/jdihn.go` catalog filter
- `services/legislation/tag.go` new formation ids
- `services/institution/catalog.go` JDIHN names
- `handlers/admin/documents/lookups.go` and document form jenis listing across catalog roots
- `handlers/admin/documenttypes/` view-only
- tests listed above
