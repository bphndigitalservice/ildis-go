package institution_test

import (
	"strings"
	"testing"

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
