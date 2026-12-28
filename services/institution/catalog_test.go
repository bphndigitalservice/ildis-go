package institution_test

import (
	"strings"
	"testing"

	"app/services/documenttypes"
	"app/services/institution"
)

func TestAllFifteenMemberTypesArePresentAndValid(t *testing.T) {
	all := institution.AllMemberTypes()
	if len(all) != 15 {
		t.Fatalf("expected 15 JDIHN member types, got %d", len(all))
	}

	seen := map[string]bool{}
	for _, mt := range all {
		if mt.Key == "" || mt.Label == "" {
			t.Fatalf("member type missing key or label: %+v", mt)
		}
		if seen[mt.Key] {
			t.Fatalf("duplicate member type key: %s", mt.Key)
		}
		seen[mt.Key] = true
		if len(mt.Regulations) == 0 {
			t.Fatalf("member type %s must define at least one regulation type", mt.Key)
		}
		if !institution.IsValidMemberType(mt.Key) {
			t.Fatalf("IsValidMemberType(%q) returned false", mt.Key)
		}
	}
}

func TestShortNameAndDisplayNameNormalizeRedundantPrefixes(t *testing.T) {
	cases := []struct {
		key         string
		raw         string
		wantShort   string
		wantDisplay string
	}{
		{"regency_government", "Bogor", "Bogor", "JDIH Pemerintah Kabupaten Bogor"},
		{"regency_government", "Kabupaten Bogor", "Bogor", "JDIH Pemerintah Kabupaten Bogor"},
		{"regency_government", "Pemerintah Kabupaten Bogor", "Bogor", "JDIH Pemerintah Kabupaten Bogor"},
		{"regency_government", "JDIH Pemerintah Kabupaten Bogor", "Bogor", "JDIH Pemerintah Kabupaten Bogor"},
		{"city_government", "Kota Bandung", "Bandung", "JDIH Pemerintah Kota Bandung"},
		{"provincial_government", "Provinsi Jawa Barat", "Jawa Barat", "JDIH Pemerintah Provinsi Jawa Barat"},
		{"ministry", "Kementerian Hukum", "Hukum", "JDIH Kementerian Hukum"},
		{"ministry", "Hukum", "Hukum", "JDIH Kementerian Hukum"},
		{"regency_parliament", "DPRD Kabupaten Bogor", "Bogor", "JDIH DPRD Kabupaten Bogor"},
	}

	for _, tc := range cases {
		if got := institution.ShortName(tc.key, tc.raw); got != tc.wantShort {
			t.Errorf("ShortName(%q, %q) = %q, want %q", tc.key, tc.raw, got, tc.wantShort)
		}
		if got := institution.DisplayName(tc.key, tc.raw); got != tc.wantDisplay {
			t.Errorf("DisplayName(%q, %q) = %q, want %q", tc.key, tc.raw, got, tc.wantDisplay)
		}
	}
}

func TestBuildRegulationNamingBuildsPrefixesAndExcludesNationalRegulations(t *testing.T) {
	naming := institution.BuildRegulationNaming("regency_government", "Kabupaten Bogor")

	if len(naming.PinnedNames) != 4 {
		t.Fatalf("expected 4 pinned regulation types, got %v", naming.PinnedNames)
	}
	if naming.PinnedNames[0] != "PERATURAN DAERAH KABUPATEN" || naming.PinnedNames[1] != "PERATURAN BUPATI" {
		t.Fatalf("unexpected pinned order: %v", naming.PinnedNames)
	}

	if got := naming.TitlePrefixes["PERATURAN BUPATI"]; got != "Peraturan Bupati Bogor" {
		t.Fatalf("expected 'Peraturan Bupati Bogor', got %q", got)
	}
	if got := naming.TitlePrefixes["PERATURAN DAERAH KABUPATEN"]; got != "Peraturan Daerah Kabupaten Bogor" {
		t.Fatalf("expected 'Peraturan Daerah Kabupaten Bogor', got %q", got)
	}

	for _, nat := range institution.NationalRegulations() {
		if !nat.IsNational {
			t.Fatalf("national regulation %s must have IsNational=true", nat.Name)
		}
		if _, exists := naming.TitlePrefixes[nat.Name]; exists {
			t.Fatalf("national regulation %s must NOT have an auto-generated title prefix", nat.Name)
		}
	}
}

func TestBuildRegulationNamingReturnsEmptyWhenUnconfigured(t *testing.T) {
	naming := institution.BuildRegulationNaming("", "Bogor")
	if len(naming.PinnedNames) != 0 || len(naming.TitlePrefixes) != 0 {
		t.Fatalf("expected empty naming for blank member type, got %+v", naming)
	}

	naming = institution.BuildRegulationNaming("regency_government", "   ")
	if len(naming.PinnedNames) != 4 {
		t.Fatalf("expected pinned names even when institution name is blank, got %v", naming.PinnedNames)
	}
	if len(naming.TitlePrefixes) != 0 {
		t.Fatalf("expected no title prefixes when institution name is blank, got %v", naming.TitlePrefixes)
	}
}

func TestMinistryPinsUseJDIHNNames(t *testing.T) {
	mt, ok := institution.FindMemberType("ministry")
	if !ok {
		t.Fatal("missing ministry member type")
	}
	if mt.Regulations[0].Name != "PERATURAN KEMENTERIAN" {
		t.Fatalf("expected PERATURAN KEMENTERIAN, got %q", mt.Regulations[0].Name)
	}
}

func TestPinnedRegulationNamesExistInCatalog(t *testing.T) {
	catalogNames := map[string]bool{}
	for _, entry := range documenttypes.Catalog() {
		catalogNames[entry.Name] = true
	}
	for _, nat := range institution.NationalRegulations() {
		if !catalogNames[nat.Name] {
			t.Errorf("national pin %q is not in documenttypes.Catalog()", nat.Name)
		}
	}
	for _, mt := range institution.AllMemberTypes() {
		seen := map[string]bool{}
		for _, reg := range mt.Regulations {
			if !catalogNames[reg.Name] {
				t.Errorf("member type %s pin %q is not in documenttypes.Catalog()", mt.Key, reg.Name)
			}
			if seen[reg.Name] {
				t.Errorf("member type %s has duplicate pin %q", mt.Key, reg.Name)
			}
			seen[reg.Name] = true
		}
	}
}

func TestInstitutionPinsUseMemberTypeJDIHNNames(t *testing.T) {
	want := map[string][]string{
		"ministry": {
			"PERATURAN KEMENTERIAN",
			"KEPUTUSAN KEMENTERIAN",
			"INSTRUKSI KEMENTERIAN",
			"PERATURAN BERSAMA",
			"PERATURAN ESELON 1",
			"KEPUTUSAN ESELON 1",
		},
		"state_institution_secretariat": {
			"PERATURAN LEMBAGA NEGARA",
			"KEPUTUSAN LEMBAGA NEGARA",
			"PERATURAN SEKRETARIS JENDERAL",
		},
		"non_ministerial_agency": {
			"PERATURAN LEMBAGA",
			"PERATURAN KEPALA",
			"KEPUTUSAN LEMBAGA PEMERINTAH NON KEMENTERIAN",
		},
		"law_library": {
			"PERATURAN REKTOR",
			"KEPUTUSAN PERGURUAN TINGGI",
			"PERATURAN PERGURUAN TINGGI",
		},
		"other_institution": {
			"PERATURAN LEMBAGA",
			"KEPUTUSAN LEMBAGA NON STRUKTURAL",
			"INSTRUKSI LEMBAGA NON STRUKTURAL",
		},
		"ministry_law_echelon_1": {
			"PERATURAN ESELON 1",
			"KEPUTUSAN ESELON 1",
			"SURAT EDARAN KEMENTERIAN",
		},
		"ministry_law_regional_office": {
			"KEPUTUSAN KEMENTERIAN",
			"SURAT EDARAN KEMENTERIAN",
		},
		"non_structural_agency": {
			"PERATURAN LEMBAGA",
			"PERATURAN KOMISI",
			"PERATURAN DEWAN",
			"PERATURAN KOMITE",
			"KEPUTUSAN LEMBAGA NON STRUKTURAL",
		},
		"ministry_law_technical_unit": {
			"KEPUTUSAN KEMENTERIAN",
			"SURAT EDARAN KEMENTERIAN",
		},
	}

	for key, names := range want {
		mt, ok := institution.FindMemberType(key)
		if !ok {
			t.Fatalf("missing member type %s", key)
		}
		if len(mt.Regulations) != len(names) {
			t.Fatalf("%s pins = %d, want %d (%v)", key, len(mt.Regulations), len(names), regulationNames(mt))
		}
		for i, name := range names {
			if mt.Regulations[i].Name != name {
				t.Errorf("%s pin[%d] = %q, want %q", key, i, mt.Regulations[i].Name, name)
			}
		}
	}
}

func regulationNames(mt institution.MemberType) []string {
	names := make([]string, len(mt.Regulations))
	for i, reg := range mt.Regulations {
		names[i] = reg.Name
	}
	return names
}

func TestAllMemberTypesRenderNonEmptyPreviewTemplates(t *testing.T) {
	for _, opt := range institution.MemberTypeOptions() {
		if len(opt.PreviewTemplates) == 0 {
			t.Fatalf("member type %s has no preview templates", opt.Key)
		}
		for _, tpl := range opt.PreviewTemplates {
			if !strings.Contains(tpl, "{{short}}") {
				t.Fatalf("member type %s template %q missing {{short}} placeholder", opt.Key, tpl)
			}
		}
	}
}
