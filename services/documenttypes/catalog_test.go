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

func TestCatalogHas194EntriesAndMapsJSONFields(t *testing.T) {
	entries := documenttypes.Catalog()
	if len(entries) != 194 {
		t.Fatalf("expected 194 catalog entries (195 JSON objects minus id 78), got %d", len(entries))
	}

	byID := map[int64]documenttypes.Entry{}
	for _, entry := range entries {
		if _, exists := byID[entry.ID]; exists {
			t.Fatalf("duplicate catalog id %d", entry.ID)
		}
		byID[entry.ID] = entry
		if entry.Abbreviation != entry.Name {
			t.Fatalf("abbreviation must default to name for id %d, got %+v", entry.ID, entry)
		}
		if entry.Status != "master" {
			t.Fatalf("expected status master for id %d, got %+v", entry.ID, entry)
		}
	}

	undang := byID[9]
	if undang.Code != "1:9" {
		t.Fatalf("expected UNDANG-UNDANG code 1:9, got %+v", undang)
	}
	if undang.ParentID == nil || *undang.ParentID != 1 {
		t.Fatalf("expected UNDANG-UNDANG parent 1, got %+v", undang)
	}

	daerah := byID[2]
	if daerah.ParentID != nil {
		t.Fatalf("expected daerah root parent nil, got %+v", daerah)
	}
	if daerah.Code != "2" {
		t.Fatalf("expected daerah root code 2, got %+v", daerah)
	}

	if byID[79].Name != "NASKAH AKADEMIK" {
		t.Fatalf("expected NASKAH AKADEMIK id 79 after omitting 78, got %+v", byID[79])
	}
}

func TestInternalProgramTypeIsNotInFeedCatalog(t *testing.T) {
	entry := documenttypes.InternalProgramType()
	if entry.ID != documenttypes.InternalProgramTypeID {
		t.Fatalf("expected internal program type id %d, got %+v", documenttypes.InternalProgramTypeID, entry)
	}
	if entry.Code != "4:2000" || entry.Name != "PROGRAM PENYUSUNAN PUU" || entry.Abbreviation != "PROGRAM PENYUSUNAN PUU" || entry.Status != "master" {
		t.Fatalf("unexpected internal program type: %+v", entry)
	}
	if entry.ParentID == nil || *entry.ParentID != 4 {
		t.Fatalf("expected internal program type parent 4, got %+v", entry)
	}
	if documenttypes.IsFeedTypeID(entry.ID) || documenttypes.IsFeedTypeName(entry.Name) {
		t.Fatal("internal program type must not be a feed type")
	}
	if documenttypes.IDShift != 100000 {
		t.Fatalf("expected IDShift 100000, got %d", documenttypes.IDShift)
	}
}

func TestRootsForPublicCodeRoundTrip(t *testing.T) {
	cases := []struct {
		code  int16
		roots []int64
	}{
		{1, []int64{1, 2, 3, 102, 1102, 1294}},
		{2, []int64{4}},
		{3, []int64{5, 1109}},
		{4, []int64{6}},
	}
	for _, tc := range cases {
		got := documenttypes.RootsForPublicCode(tc.code)
		if len(got) != len(tc.roots) {
			t.Fatalf("RootsForPublicCode(%d) = %v, want %v", tc.code, got, tc.roots)
		}
		for i, root := range tc.roots {
			if got[i] != root {
				t.Fatalf("RootsForPublicCode(%d) = %v, want %v", tc.code, got, tc.roots)
			}
			if documenttypes.PublicCodeForRoot(root) != tc.code {
				t.Fatalf("PublicCodeForRoot(%d) = %d, want %d", root, documenttypes.PublicCodeForRoot(root), tc.code)
			}
		}
	}
	if documenttypes.RootsForPublicCode(0) != nil || documenttypes.RootsForPublicCode(9) != nil {
		t.Fatal("unknown public codes must return nil roots")
	}
	if documenttypes.PublicCodeForRoot(999) != 1 {
		t.Fatal("unknown roots must default to public code 1")
	}
}

func TestIsFeedTypeNameNormalizesCaseAndSpace(t *testing.T) {
	if !documenttypes.IsFeedTypeName("  peraturan bupati  ") {
		t.Fatal("expected case-insensitive trimmed feed type name match")
	}
	if documenttypes.IsFeedTypeName("NASKAH AKADEMIK KEMENKUMHAM") {
		t.Fatal("omitted type name must not be a feed type")
	}
	if documenttypes.IsFeedTypeName("") {
		t.Fatal("empty name must not be a feed type")
	}
}
