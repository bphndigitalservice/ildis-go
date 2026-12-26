# First-Run Setup Wizard & Institution-Driven Regulation Naming Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a web-based first-run setup wizard (`/setup`) supporting both Fresh Installation and Legacy Migration Installation (both requiring JDIHN `member_type` selection), plus institution-aware regulation seeding, Site Settings support, and Document Form regulation pinning and auto-title generation (excluding national-level documents).

**Architecture:** A declarative Go catalog (`services/institution`) defines all 15 JDIHN member types (with English keys), name normalization, institution regulation types, and common national regulation types (`IsNational: true`). A setup service (`services/setup`) and middleware/handler package (`handlers/setup`) gate uninitialized installs (`users` count == 0), run atomic fresh-install seeding or reuse `services/migration` for legacy MySQL imports, and store `member_type`, `website`, and `install_mode` in `site_settings`. The admin document handler computes `regulation_naming` (`pinned_names`, `title_prefixes` excluding national types) from `site_settings` and passes it to `DocumentFormFields.tsx`.

**Tech Stack:** Go 1.27 (`go.laravel.com` / Laravel for Go), PostgreSQL (`pgx/v5`), MySQL driver (`github.com/go-sql-driver/mysql`), Inertia v3 + React + TypeScript + Tailwind, shadcn/ui (`@/components/ui`).

**Spec:** `docs/superpowers/specs/2026-12-26-first-run-setup-wizard-design.md`

## Current Status

Tasks 1–5 are already implemented and committed on this branch (`717cba0` through `5bc0ccf`). Remaining work is Task 6 (the wizard UI, currently a stub that returns `null`) and Task 7 (HTTP tests for inputs the earlier tasks did not pin).

## Global Constraints

- **English naming:** All table names, column names, Go types/fields, JSON/form attributes, Inertia props, catalog keys, and new `site_settings` keys (`member_type`, `website`, `install_mode`) must be in English. Existing legacy `site_settings.key` values (`instansi`, `kontak-alamat-footer`, `kontak-nomor-footer`, `kontak-email-footer`) remain supported for backward compatibility.
- **JDIHN terminology:** `document_types.name` values and generated regulation titles remain in official Indonesian legal terminology (e.g., `PERATURAN BUPATI`, `Peraturan Bupati Bogor Nomor 12 Tahun 2026 tentang ...`).
- **No national auto-generation:** National-level regulation types (`IsNational: true`) must never appear in `title_prefixes` and must never auto-generate or overwrite document titles.
- **No ReUI components:** Frontend pages must use only installed shadcn/ui components in `@/components/ui` (no ReUI Frame, Badge, Alert, etc.).
- **Healthcheck & existing installs:** `/up` must always return 200 OK; once 1+ users exist, `/setup` and `/setup/test-mysql` must redirect/block; existing test suite (`APP_ENV=testing` without `APP_SETUP_WIZARD=true`) must remain green.

## Review Focus

These inputs are implied by the spec, not already covered by Tasks 1–5 tests, and would surprise a person using the wizard:

1. Fresh `POST /setup` with a missing `address` or mismatched `password_confirmation` must fail validation and create no user.
2. `POST /setup/test-mysql` against an unreachable host must return JSON `{ ok: false }` and leave `users` empty so the wizard can stay on Step 2.
3. Migration with `create_admin=false` must not finish uninitialized if the imported legacy database has zero users; the installer is required to create a superadmin.
4. After setup, a guest `POST /setup/test-mysql` must be blocked (403 or redirect) so a third party cannot probe MySQL.
5. Typing `Kabupaten Bogor` for `regency_government` must preview and store `JDIH Pemerintah Kabupaten Bogor` / `Peraturan Bupati Bogor`, never `Kabupaten Kabupaten Bogor`. (Catalog unit tests already cover this; Task 6 must use the same `strip_prefixes` / `display_prefix` / `preview_templates` props, not a second client-side rule.)

---

### Task 1: Institution Catalog & Naming Service (`services/institution`)

**Status:** Complete (`717cba0`)

**Files:**
- Create: `services/institution/catalog.go`
- Test: `services/institution/catalog_test.go`

**Interfaces:**
- Consumes: none (pure Go domain package)
- Produces:
  - `type RegulationTypeSpec struct { Name, Abbreviation, TitleTemplate string; IsNational bool }`
  - `type MemberType struct { Key, Label, DisplayPrefix, ExamplePlaceholder string; StripPrefixes []string; Regulations []RegulationTypeSpec }`
  - `type RegulationNaming struct { PinnedNames []string; TitlePrefixes map[string]string }`
  - `type MemberTypeOption struct { Key, Label, DisplayPrefix, ExamplePlaceholder string; StripPrefixes []string; PreviewTemplates []string }`
  - `func AllMemberTypes() []MemberType`
  - `func FindMemberType(key string) (MemberType, bool)`
  - `func IsValidMemberType(key string) bool`
  - `func NationalRegulations() []RegulationTypeSpec`
  - `func ShortName(memberTypeKey, rawName string) string`
  - `func DisplayName(memberTypeKey, rawName string) string`
  - `func BuildRegulationNaming(memberTypeKey, institutionName string) RegulationNaming`
  - `func MemberTypeOptions() []MemberTypeOption`

- [ ] **Step 1: Write the failing unit tests**

Create `services/institution/catalog_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./services/institution -v`
Expected: FAIL (`no Go files` / `package app/services/institution is not in std`)

- [ ] **Step 3: Implement `services/institution/catalog.go`**

Create `services/institution/catalog.go`:

```go
package institution

import "strings"

type RegulationTypeSpec struct {
	Name          string
	Abbreviation  string
	TitleTemplate string
	IsNational    bool
}

type MemberType struct {
	Key                string
	Label              string
	DisplayPrefix      string
	ExamplePlaceholder string
	StripPrefixes      []string
	Regulations        []RegulationTypeSpec
}

type RegulationNaming struct {
	PinnedNames   []string          `json:"pinned_names"`
	TitlePrefixes map[string]string `json:"title_prefixes"`
}

type MemberTypeOption struct {
	Key                string   `json:"key"`
	Label              string   `json:"label"`
	DisplayPrefix      string   `json:"display_prefix"`
	ExamplePlaceholder string   `json:"example_placeholder"`
	StripPrefixes      []string `json:"strip_prefixes"`
	PreviewTemplates   []string `json:"preview_templates"`
}

var nationalRegulations = []RegulationTypeSpec{
	{Name: "UNDANG-UNDANG DASAR", Abbreviation: "UUD", IsNational: true},
	{Name: "KETETAPAN MPR", Abbreviation: "TAP MPR", IsNational: true},
	{Name: "UNDANG-UNDANG", Abbreviation: "UU", IsNational: true},
	{Name: "PERATURAN PEMERINTAH PENGGANTI UNDANG-UNDANG", Abbreviation: "PERPPU", IsNational: true},
	{Name: "PERATURAN PEMERINTAH", Abbreviation: "PP", IsNational: true},
	{Name: "PERATURAN PRESIDEN", Abbreviation: "PERPRES", IsNational: true},
	{Name: "KEPUTUSAN PRESIDEN", Abbreviation: "KEPPRES", IsNational: true},
	{Name: "INSTRUKSI PRESIDEN", Abbreviation: "INPRES", IsNational: true},
}

var memberTypes = []MemberType{
	{
		Key:                "ministry",
		Label:              "JDIH Kementerian",
		DisplayPrefix:      "JDIH Kementerian",
		ExamplePlaceholder: "Contoh: Hukum atau Kementerian Hukum",
		StripPrefixes:      []string{"JDIH ", "Kementerian "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN MENTERI", Abbreviation: "PERMEN", TitleTemplate: "Peraturan Menteri {{short}}"},
			{Name: "KEPUTUSAN MENTERI", Abbreviation: "KEPMEN", TitleTemplate: "Keputusan Menteri {{short}}"},
			{Name: "INSTRUKSI MENTERI", Abbreviation: "INMEN", TitleTemplate: "Instruksi Menteri {{short}}"},
			{Name: "PERATURAN BERSAMA MENTERI", Abbreviation: "PBM", TitleTemplate: "Peraturan Bersama Menteri {{short}}"},
			{Name: "PERATURAN ESELON 1", Abbreviation: "PERATURAN ESELON 1", TitleTemplate: "Peraturan Eselon 1 Kementerian {{short}}"},
			{Name: "KEPUTUSAN ESELON 1", Abbreviation: "KEPUTUSAN ESELON 1", TitleTemplate: "Keputusan Eselon 1 Kementerian {{short}}"},
		},
	},
	{
		Key:                "state_institution_secretariat",
		Label:              "JDIH Sekretariat Lembaga Negara",
		DisplayPrefix:      "JDIH Sekretariat",
		ExamplePlaceholder: "Contoh: Mahkamah Konstitusi",
		StripPrefixes:      []string{"JDIH ", "Sekretariat Jenderal ", "Sekretariat "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN LEMBAGA NEGARA", Abbreviation: "PERATURAN LEMBAGA NEGARA", TitleTemplate: "Peraturan {{short}}"},
			{Name: "KEPUTUSAN", Abbreviation: "KEPUTUSAN", TitleTemplate: "Keputusan {{short}}"},
			{Name: "PERATURAN SEKRETARIS JENDERAL", Abbreviation: "PERSEKJEN", TitleTemplate: "Peraturan Sekretaris Jenderal {{short}}"},
		},
	},
	{
		Key:                "non_ministerial_agency",
		Label:              "JDIH Lembaga Pemerintah Non Kementerian",
		DisplayPrefix:      "JDIH",
		ExamplePlaceholder: "Contoh: Badan Kepegawaian Negara",
		StripPrefixes:      []string{"JDIH "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN BADAN", Abbreviation: "PERBAN", TitleTemplate: "Peraturan {{short}}"},
			{Name: "PERATURAN LEMBAGA", Abbreviation: "PERLEM", TitleTemplate: "Peraturan {{short}}"},
			{Name: "PERATURAN KEPALA", Abbreviation: "PERKA", TitleTemplate: "Peraturan Kepala {{short}}"},
			{Name: "KEPUTUSAN", Abbreviation: "KEPUTUSAN", TitleTemplate: "Keputusan Kepala {{short}}"},
		},
	},
	{
		Key:                "provincial_government",
		Label:              "JDIH Pemerintah Provinsi",
		DisplayPrefix:      "JDIH Pemerintah Provinsi",
		ExamplePlaceholder: "Contoh: Jawa Barat atau Provinsi Jawa Barat",
		StripPrefixes:      []string{"JDIH ", "Pemerintah ", "Provinsi "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN DAERAH PROVINSI", Abbreviation: "PERDA", TitleTemplate: "Peraturan Daerah Provinsi {{short}}"},
			{Name: "PERATURAN GUBERNUR", Abbreviation: "PERGUB", TitleTemplate: "Peraturan Gubernur {{short}}"},
			{Name: "KEPUTUSAN GUBERNUR", Abbreviation: "KEPGUB", TitleTemplate: "Keputusan Gubernur {{short}}"},
			{Name: "INSTRUKSI GUBERNUR", Abbreviation: "INGUB", TitleTemplate: "Instruksi Gubernur {{short}}"},
		},
	},
	{
		Key:                "regency_government",
		Label:              "JDIH Pemerintah Kabupaten",
		DisplayPrefix:      "JDIH Pemerintah Kabupaten",
		ExamplePlaceholder: "Contoh: Bogor atau Kabupaten Bogor",
		StripPrefixes:      []string{"JDIH ", "Pemerintah ", "Kabupaten ", "Kab. "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN DAERAH KABUPATEN", Abbreviation: "PERDA", TitleTemplate: "Peraturan Daerah Kabupaten {{short}}"},
			{Name: "PERATURAN BUPATI", Abbreviation: "PERBUP", TitleTemplate: "Peraturan Bupati {{short}}"},
			{Name: "KEPUTUSAN BUPATI", Abbreviation: "KEPBUP", TitleTemplate: "Keputusan Bupati {{short}}"},
			{Name: "INSTRUKSI BUPATI", Abbreviation: "INBUP", TitleTemplate: "Instruksi Bupati {{short}}"},
		},
	},
	{
		Key:                "city_government",
		Label:              "JDIH Pemerintah Kota",
		DisplayPrefix:      "JDIH Pemerintah Kota",
		ExamplePlaceholder: "Contoh: Bandung atau Kota Bandung",
		StripPrefixes:      []string{"JDIH ", "Pemerintah ", "Kota "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN DAERAH KOTA", Abbreviation: "PERDA", TitleTemplate: "Peraturan Daerah Kota {{short}}"},
			{Name: "PERATURAN WALIKOTA", Abbreviation: "PERWALI", TitleTemplate: "Peraturan Walikota {{short}}"},
			{Name: "KEPUTUSAN WALIKOTA", Abbreviation: "KEPWALI", TitleTemplate: "Keputusan Walikota {{short}}"},
			{Name: "INSTRUKSI WALIKOTA", Abbreviation: "INWALI", TitleTemplate: "Instruksi Walikota {{short}}"},
		},
	},
	{
		Key:                "provincial_parliament",
		Label:              "JDIH DPRD Provinsi",
		DisplayPrefix:      "JDIH DPRD Provinsi",
		ExamplePlaceholder: "Contoh: Jawa Barat atau DPRD Provinsi Jawa Barat",
		StripPrefixes:      []string{"JDIH ", "Sekretariat ", "DPRD ", "Provinsi "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN DPRD PROVINSI", Abbreviation: "PERDPRD", TitleTemplate: "Peraturan DPRD Provinsi {{short}}"},
			{Name: "KEPUTUSAN DPRD", Abbreviation: "KEPDPRD", TitleTemplate: "Keputusan DPRD Provinsi {{short}}"},
			{Name: "KEPUTUSAN PIMPINAN DPRD", Abbreviation: "KEPPIM DPRD", TitleTemplate: "Keputusan Pimpinan DPRD Provinsi {{short}}"},
		},
	},
	{
		Key:                "regency_parliament",
		Label:              "JDIH DPRD Kabupaten",
		DisplayPrefix:      "JDIH DPRD Kabupaten",
		ExamplePlaceholder: "Contoh: Bogor atau DPRD Kabupaten Bogor",
		StripPrefixes:      []string{"JDIH ", "Sekretariat ", "DPRD ", "Kabupaten ", "Kab. "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN DPRD KABUPATEN", Abbreviation: "PERDPRD", TitleTemplate: "Peraturan DPRD Kabupaten {{short}}"},
			{Name: "KEPUTUSAN DPRD", Abbreviation: "KEPDPRD", TitleTemplate: "Keputusan DPRD Kabupaten {{short}}"},
			{Name: "KEPUTUSAN PIMPINAN DPRD", Abbreviation: "KEPPIM DPRD", TitleTemplate: "Keputusan Pimpinan DPRD Kabupaten {{short}}"},
		},
	},
	{
		Key:                "city_parliament",
		Label:              "JDIH DPRD Kota",
		DisplayPrefix:      "JDIH DPRD Kota",
		ExamplePlaceholder: "Contoh: Bandung atau DPRD Kota Bandung",
		StripPrefixes:      []string{"JDIH ", "Sekretariat ", "DPRD ", "Kota "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN DPRD KOTA", Abbreviation: "PERDPRD", TitleTemplate: "Peraturan DPRD Kota {{short}}"},
			{Name: "KEPUTUSAN DPRD", Abbreviation: "KEPDPRD", TitleTemplate: "Keputusan DPRD Kota {{short}}"},
			{Name: "KEPUTUSAN PIMPINAN DPRD", Abbreviation: "KEPPIM DPRD", TitleTemplate: "Keputusan Pimpinan DPRD Kota {{short}}"},
		},
	},
	{
		Key:                "law_library",
		Label:              "JDIH Perpustakaan Hukum",
		DisplayPrefix:      "JDIH",
		ExamplePlaceholder: "Contoh: Universitas Indonesia",
		StripPrefixes:      []string{"JDIH ", "Perpustakaan Hukum "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN REKTOR", Abbreviation: "PERREK", TitleTemplate: "Peraturan Rektor {{short}}"},
			{Name: "KEPUTUSAN REKTOR", Abbreviation: "KEPREK", TitleTemplate: "Keputusan Rektor {{short}}"},
			{Name: "PERATURAN SENAT", Abbreviation: "PERSENAT", TitleTemplate: "Peraturan Senat {{short}}"},
		},
	},
	{
		Key:                "other_institution",
		Label:              "JDIH Lembaga Lain",
		DisplayPrefix:      "JDIH",
		ExamplePlaceholder: "Contoh: Bank Indonesia",
		StripPrefixes:      []string{"JDIH "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN LEMBAGA", Abbreviation: "PERLEM", TitleTemplate: "Peraturan {{short}}"},
			{Name: "KEPUTUSAN", Abbreviation: "KEPUTUSAN", TitleTemplate: "Keputusan {{short}}"},
			{Name: "INSTRUKSI", Abbreviation: "INSTRUKSI", TitleTemplate: "Instruksi {{short}}"},
		},
	},
	{
		Key:                "ministry_law_echelon_1",
		Label:              "JDIH Unit Eselon 1 Kemenkumham",
		DisplayPrefix:      "JDIH",
		ExamplePlaceholder: "Contoh: Direktorat Jenderal Peraturan Perundang-undangan",
		StripPrefixes:      []string{"JDIH "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN ESELON 1", Abbreviation: "PERATURAN ESELON 1", TitleTemplate: "Peraturan {{short}}"},
			{Name: "KEPUTUSAN ESELON 1", Abbreviation: "KEPUTUSAN ESELON 1", TitleTemplate: "Keputusan {{short}}"},
			{Name: "SURAT EDARAN", Abbreviation: "SE", TitleTemplate: "Surat Edaran {{short}}"},
		},
	},
	{
		Key:                "ministry_law_regional_office",
		Label:              "JDIH Kantor Wilayah Kemenkumham",
		DisplayPrefix:      "JDIH Kantor Wilayah Kemenkumham",
		ExamplePlaceholder: "Contoh: Jawa Barat",
		StripPrefixes:      []string{"JDIH ", "Kantor Wilayah ", "Kanwil ", "Kemenkumham "},
		Regulations: []RegulationTypeSpec{
			{Name: "KEPUTUSAN KEPALA KANTOR WILAYAH", Abbreviation: "KEPKANWIL", TitleTemplate: "Keputusan Kepala Kantor Wilayah Kemenkumham {{short}}"},
			{Name: "SURAT EDARAN", Abbreviation: "SE", TitleTemplate: "Surat Edaran Kepala Kantor Wilayah Kemenkumham {{short}}"},
		},
	},
	{
		Key:                "non_structural_agency",
		Label:              "JDIH Lembaga Non Struktural",
		DisplayPrefix:      "JDIH",
		ExamplePlaceholder: "Contoh: Komisi Pemilihan Umum",
		StripPrefixes:      []string{"JDIH "},
		Regulations: []RegulationTypeSpec{
			{Name: "PERATURAN BADAN", Abbreviation: "PERBAN", TitleTemplate: "Peraturan {{short}}"},
			{Name: "PERATURAN KOMISI", Abbreviation: "PERKOM", TitleTemplate: "Peraturan {{short}}"},
			{Name: "PERATURAN DEWAN", Abbreviation: "PERWAN", TitleTemplate: "Peraturan {{short}}"},
			{Name: "PERATURAN LEMBAGA", Abbreviation: "PERLEM", TitleTemplate: "Peraturan {{short}}"},
			{Name: "PERATURAN KOMITE", Abbreviation: "PERKOMITE", TitleTemplate: "Peraturan {{short}}"},
			{Name: "KEPUTUSAN", Abbreviation: "KEPUTUSAN", TitleTemplate: "Keputusan {{short}}"},
		},
	},
	{
		Key:                "ministry_law_technical_unit",
		Label:              "JDIH Unit Pelaksana Teknis Kemenkumham",
		DisplayPrefix:      "JDIH",
		ExamplePlaceholder: "Contoh: Kantor Imigrasi Kelas I Khusus TPI Soekarno-Hatta",
		StripPrefixes:      []string{"JDIH "},
		Regulations: []RegulationTypeSpec{
			{Name: "KEPUTUSAN KEPALA UPT", Abbreviation: "KEPKA UPT", TitleTemplate: "Keputusan Kepala {{short}}"},
			{Name: "SURAT EDARAN", Abbreviation: "SE", TitleTemplate: "Surat Edaran Kepala {{short}}"},
		},
	},
}

func AllMemberTypes() []MemberType {
	out := make([]MemberType, len(memberTypes))
	copy(out, memberTypes)
	return out
}

func FindMemberType(key string) (MemberType, bool) {
	key = strings.TrimSpace(key)
	for _, mt := range memberTypes {
		if mt.Key == key {
			return mt, true
		}
	}
	return MemberType{}, false
}

func IsValidMemberType(key string) bool {
	_, ok := FindMemberType(key)
	return ok
}

func NationalRegulations() []RegulationTypeSpec {
	out := make([]RegulationTypeSpec, len(nationalRegulations))
	copy(out, nationalRegulations)
	return out
}

func ShortName(memberTypeKey, rawName string) string {
	clean := strings.TrimSpace(rawName)
	if clean == "" {
		return ""
	}
	mt, ok := FindMemberType(memberTypeKey)
	if !ok {
		return clean
	}

	// Repeatedly strip matching prefixes (case-insensitive) in order.
	changed := true
	for changed {
		changed = false
		lower := strings.ToLower(clean)
		for _, prefix := range mt.StripPrefixes {
			if strings.HasPrefix(lower, strings.ToLower(prefix)) {
				clean = strings.TrimSpace(clean[len(prefix):])
				changed = true
				break
			}
		}
	}
	return clean
}

func DisplayName(memberTypeKey, rawName string) string {
	short := ShortName(memberTypeKey, rawName)
	if short == "" {
		return strings.TrimSpace(rawName)
	}
	mt, ok := FindMemberType(memberTypeKey)
	if !ok {
		return short
	}
	return strings.TrimSpace(mt.DisplayPrefix + " " + short)
}

func BuildRegulationNaming(memberTypeKey, institutionName string) RegulationNaming {
	mt, ok := FindMemberType(memberTypeKey)
	if !ok {
		return RegulationNaming{
			PinnedNames:   []string{},
			TitlePrefixes: map[string]string{},
		}
	}

	pinned := make([]string, 0, len(mt.Regulations))
	prefixes := make(map[string]string, len(mt.Regulations))
	short := ShortName(memberTypeKey, institutionName)

	for _, reg := range mt.Regulations {
		pinned = append(pinned, reg.Name)
		if !reg.IsNational && short != "" && reg.TitleTemplate != "" {
			prefixes[reg.Name] = strings.ReplaceAll(reg.TitleTemplate, "{{short}}", short)
		}
	}

	return RegulationNaming{
		PinnedNames:   pinned,
		TitlePrefixes: prefixes,
	}
}

func MemberTypeOptions() []MemberTypeOption {
	out := make([]MemberTypeOption, 0, len(memberTypes))
	for _, mt := range memberTypes {
		templates := make([]string, 0, len(mt.Regulations))
		for _, reg := range mt.Regulations {
			if reg.TitleTemplate != "" {
				templates = append(templates, reg.TitleTemplate)
			}
		}
		out = append(out, MemberTypeOption{
			Key:                mt.Key,
			Label:              mt.Label,
			DisplayPrefix:      mt.DisplayPrefix,
			ExamplePlaceholder: mt.ExamplePlaceholder,
			StripPrefixes:      mt.StripPrefixes,
			PreviewTemplates:   templates,
		})
	}
	return out
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./services/institution -v`
Expected: PASS (all 5 tests pass)

- [ ] **Step 5: Commit**

```bash
git add services/institution/catalog.go services/institution/catalog_test.go
git commit -m "feat: add JDIHN institution member type catalog and regulation naming service"
```

---

### Task 2: Setup Bootstrap Service (`services/setup`)

**Status:** Complete (`546cf99`)

**Files:**
- Create: `services/setup/setup.go`
- Test: `services/setup/setup_test.go`

**Interfaces:**
- Consumes:
  - `app/actions.CreateUser`
  - `app/models` (`User`, `SiteSetting`, `DocumentType`, `Language`, `LegalStatus`, `RolePermissions`, `AppPermissions`, `PermissionGuard`, `RenameLegacyRoles`)
  - `app/services/institution` (`FindMemberType`, `DisplayName`, `NationalRegulations`)
  - `app/services/migration` (`RunDB`, `SyncFiles`, `DBOptions`, `FileSyncOptions`)
- Produces:
  - `var ErrAlreadyInitialized = errors.New("setup: application is already initialized")`
  - `type FreshInput struct { Name, Username, Email, Password, MemberType, InstitutionName, Address, Phone, InstitutionEmail, Website string }`
  - `type MySQLConfig struct { Host string; Port int; Database, Username, Password string }`
  - `type MySQLSummary struct { UsersCount, DocumentsCount int; DetectedInstitutionName string }`
  - `type MigrationInput struct { MySQL MySQLConfig; LegacyFilesPath, MemberType, InstitutionName string; CreateAdmin bool; AdminName, AdminUsername, AdminEmail, AdminPassword string }`
  - `func IsInitialized(ctx context.Context) (bool, error)`
  - `func ResetCache()`
  - `func CompleteFresh(ctx context.Context, in FreshInput) (*models.User, error)`
  - `func TestMySQL(ctx context.Context, cfg MySQLConfig) (MySQLSummary, error)`
  - `func CompleteMigration(ctx context.Context, in MigrationInput) (*models.User, error)`

- [ ] **Step 1: Write the failing unit/integration test for `CompleteFresh` and `IsInitialized`**

Create `services/setup/setup_test.go`:

```go
package setup_test

import (
	"errors"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/services/setup"
	"app/tests"
)

func TestCompleteFreshSeedsAdminSettingsAndRegulationTypes(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t)
	ctx := client.Context()

	initialized, err := setup.IsInitialized(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if initialized {
		t.Fatal("expected fresh DB to be uninitialized")
	}

	user, err := setup.CompleteFresh(ctx, setup.FreshInput{
		Name:             "Super Admin",
		Username:         "superadmin",
		Email:            "admin@bogorkab.go.id",
		Password:         "secret1234",
		MemberType:       "regency_government",
		InstitutionName:  "Kabupaten Bogor",
		Address:          "Jl. Tegar Beriman, Cibinong",
		Phone:            "021-8754565",
		InstitutionEmail: "jdih@bogorkab.go.id",
		Website:          "https://jdih.bogorkab.go.id",
	})
	if err != nil {
		t.Fatal(err)
	}
	if user == nil || user.Username != "superadmin" {
		t.Fatalf("expected created superadmin user, got %+v", user)
	}

	initialized, err = setup.IsInitialized(ctx)
	if err != nil || !initialized {
		t.Fatalf("expected initialized=true after CompleteFresh, got initialized=%v err=%v", initialized, err)
	}

	// Second call must fail with ErrAlreadyInitialized.
	_, err = setup.CompleteFresh(ctx, setup.FreshInput{
		Name:            "Another",
		Username:        "another",
		Email:           "another@example.com",
		Password:        "secret1234",
		MemberType:      "regency_government",
		InstitutionName: "Bogor",
		Address:         "Jl. Lain",
	})
	if !errors.Is(err, setup.ErrAlreadyInitialized) {
		t.Fatalf("expected ErrAlreadyInitialized, got %v", err)
	}

	// Verify site_settings
	for key, want := range map[string]string{
		"install_mode":         "fresh",
		"member_type":          "regency_government",
		"instansi":             "JDIH Pemerintah Kabupaten Bogor",
		"kontak-alamat-footer": "Jl. Tegar Beriman, Cibinong",
		"kontak-nomor-footer":  "021-8754565",
		"kontak-email-footer":  "jdih@bogorkab.go.id",
		"website":              "https://jdih.bogorkab.go.id",
	} {
		setting, err := model.Query[models.SiteSetting]().WhereEq("key", key).First(ctx)
		if err != nil {
			t.Fatalf("missing site_setting %q: %v", key, err)
		}
		if setting.Value == nil || *setting.Value != want {
			t.Fatalf("site_setting %q = %v, want %q", key, setting.Value, want)
		}
	}

	// Verify institution + national regulation types exist under root 1
	types, err := model.Query[models.DocumentType]().WhereEq("parent_id", 1).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, dt := range types {
		names[dt.Name] = true
	}
	for _, mustHave := range []string{
		"PERATURAN DAERAH KABUPATEN",
		"PERATURAN BUPATI",
		"KEPUTUSAN BUPATI",
		"INSTRUKSI BUPATI",
		"UNDANG-UNDANG",
		"PERATURAN PEMERINTAH",
		"PERATURAN PRESIDEN",
	} {
		if !names[mustHave] {
			t.Errorf("expected seeded document_type %q, got %v", mustHave, names)
		}
	}
	if names["PERATURAN WALIKOTA"] || names["PERATURAN GUBERNUR"] {
		t.Errorf("unexpected unrelated regulation type seeded: %v", names)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./services/setup -v`
Expected: FAIL (`package app/services/setup is not in std`)

- [ ] **Step 3: Implement `services/setup/setup.go`**

Create `services/setup/setup.go`:

```go
package setup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/services/institution"
	"app/services/migration"
)

var ErrAlreadyInitialized = errors.New("setup: application is already initialized")

const setupAdvisoryLockID int64 = 748291042

var initializedCache atomic.Bool

type FreshInput struct {
	Name             string
	Username         string
	Email            string
	Password         string
	MemberType       string
	InstitutionName  string
	Address          string
	Phone            string
	InstitutionEmail string
	Website          string
}

type MySQLConfig struct {
	Host     string
	Port     int
	Database string
	Username string
	Password string
}

type MySQLSummary struct {
	UsersCount              int    `json:"users_count"`
	DocumentsCount          int    `json:"documents_count"`
	DetectedInstitutionName string `json:"detected_institution_name"`
}

type MigrationInput struct {
	MySQL           MySQLConfig
	LegacyFilesPath string
	MemberType      string
	InstitutionName string
	CreateAdmin     bool
	AdminName       string
	AdminUsername   string
	AdminEmail      string
	AdminPassword   string
}

func ResetCache() {
	initializedCache.Store(false)
}

func IsInitialized(ctx context.Context) (bool, error) {
	if cfg := config.From(ctx); cfg == nil || cfg.App.Env != "testing" {
		if initializedCache.Load() {
			return true, nil
		}
	}

	count, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		return false, err
	}
	if count > 0 {
		initializedCache.Store(true)
		return true, nil
	}
	return false, nil
}

func CompleteFresh(ctx context.Context, in FreshInput) (*models.User, error) {
	if !institution.IsValidMemberType(in.MemberType) {
		return nil, fmt.Errorf("setup: invalid member_type %q", in.MemberType)
	}

	var created *models.User
	err := db.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx, `SELECT pg_advisory_xact_lock(?)`, setupAdvisoryLockID); err != nil {
			return err
		}

		count, err := model.Query[models.User]().Count(txCtx)
		if err != nil {
			return err
		}
		if count > 0 {
			return ErrAlreadyInitialized
		}

		if err := SeedRolesAndPermissions(txCtx); err != nil {
			return err
		}

		user, err := actions.CreateUser(txCtx, actions.NewUser{
			Username: in.Username,
			Name:     in.Name,
			Email:    in.Email,
			Password: in.Password,
			RoleName: "superadmin",
		})
		if err != nil {
			return err
		}
		created = user

		displayName := institution.DisplayName(in.MemberType, in.InstitutionName)
		settings := []struct {
			key, value, kind string
		}{
			{"install_mode", "fresh", "setup"},
			{"member_type", in.MemberType, "index"},
			{"instansi", displayName, "index"},
			{"kontak-alamat-footer", strings.TrimSpace(in.Address), "footer"},
			{"kontak-nomor-footer", strings.TrimSpace(in.Phone), "footer"},
			{"kontak-email-footer", strings.TrimSpace(in.InstitutionEmail), "footer"},
			{"website", strings.TrimSpace(in.Website), "footer"},
		}
		for _, s := range settings {
			if err := upsertSetting(txCtx, s.key, s.value, s.kind); err != nil {
				return err
			}
		}

		return EnsureBaseReferenceData(txCtx, in.MemberType, &user.ID)
	})
	if err != nil {
		return nil, err
	}

	initializedCache.Store(true)
	return created, nil
}

func (c MySQLConfig) DSN() string {
	port := c.Port
	if port <= 0 {
		port = 3306
	}
	cfg := mysql.NewConfig()
	cfg.User = strings.TrimSpace(c.Username)
	cfg.Passwd = c.Password
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(strings.TrimSpace(c.Host), strconv.Itoa(port))
	cfg.DBName = strings.TrimSpace(c.Database)
	cfg.ParseTime = true
	cfg.Timeout = 8 * time.Second
	cfg.ReadTimeout = 15 * time.Second
	return cfg.FormatDSN()
}

func TestMySQL(ctx context.Context, cfg MySQLConfig) (MySQLSummary, error) {
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	mysqlDB, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		return MySQLSummary{}, fmt.Errorf("open mysql: %w", err)
	}
	defer mysqlDB.Close()

	if err := mysqlDB.PingContext(pingCtx); err != nil {
		return MySQLSummary{}, fmt.Errorf("connect mysql: %w", err)
	}

	var summary MySQLSummary
	_ = mysqlDB.QueryRowContext(pingCtx, `SELECT COUNT(*) FROM user`).Scan(&summary.UsersCount)
	_ = mysqlDB.QueryRowContext(pingCtx, `SELECT COUNT(*) FROM document`).Scan(&summary.DocumentsCount)

	var instansi sql.NullString
	if err := mysqlDB.QueryRowContext(pingCtx, `SELECT isi_konfig FROM frontend_config WHERE nama_konfig = 'instansi' LIMIT 1`).Scan(&instansi); err == nil && instansi.Valid {
		summary.DetectedInstitutionName = strings.TrimSpace(instansi.String)
	}

	return summary, nil
}

func CompleteMigration(ctx context.Context, in MigrationInput) (*models.User, error) {
	if !institution.IsValidMemberType(in.MemberType) {
		return nil, fmt.Errorf("setup: invalid member_type %q", in.MemberType)
	}

	count, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrAlreadyInitialized
	}

	mysqlDB, err := sql.Open("mysql", in.MySQL.DSN())
	if err != nil {
		return nil, fmt.Errorf("open mysql source: %w", err)
	}
	defer mysqlDB.Close()

	if err := mysqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("connect mysql source: %w", err)
	}

	pgDSN := config.From(ctx).Database.URL
	pgPool, err := pgxpool.New(ctx, pgDSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres target: %w", err)
	}
	defer pgPool.Close()

	if _, err := migration.RunDB(ctx, pgPool, mysqlDB, migration.DBOptions{
		BatchSize: 500,
	}); err != nil {
		return nil, fmt.Errorf("migrate legacy database: %w", err)
	}

	if path := strings.TrimSpace(in.LegacyFilesPath); path != "" {
		if _, err := migration.SyncFiles(ctx, pgPool, migration.FileSyncOptions{
			SourceRoot:  path,
			Concurrency: 4,
			VerifyDB:    true,
		}); err != nil {
			return nil, fmt.Errorf("migrate legacy files: %w", err)
		}
	}

	var created *models.User
	err = db.Transaction(ctx, func(txCtx context.Context) error {
		if err := SeedRolesAndPermissions(txCtx); err != nil {
			return err
		}

		if err := upsertSetting(txCtx, "install_mode", "migration", "setup"); err != nil {
			return err
		}
		if err := upsertSetting(txCtx, "member_type", in.MemberType, "index"); err != nil {
			return err
		}
		if name := strings.TrimSpace(in.InstitutionName); name != "" {
			if err := upsertSetting(txCtx, "instansi", institution.DisplayName(in.MemberType, name), "index"); err != nil {
				return err
			}
		}

		migratedUsers, err := model.Query[models.User]().Count(txCtx)
		if err != nil {
			return err
		}
		if in.CreateAdmin || migratedUsers == 0 {
			user, err := actions.CreateUser(txCtx, actions.NewUser{
				Username: in.AdminUsername,
				Name:     in.AdminName,
				Email:    in.AdminEmail,
				Password: in.AdminPassword,
				RoleName: "superadmin",
			})
			if err != nil {
				return err
			}
			created = user
		}

		var actorID *int64
		if created != nil {
			actorID = &created.ID
		}
		return EnsureBaseReferenceData(txCtx, in.MemberType, actorID)
	})
	if err != nil {
		return nil, err
	}

	initializedCache.Store(true)
	return created, nil
}

func SeedRolesAndPermissions(ctx context.Context) error {
	if err := models.RenameLegacyRoles(ctx); err != nil {
		return err
	}

	registrar := permission.From(ctx)
	for name := range models.RolePermissions {
		if _, err := registrar.FindOrCreateRole(ctx, name, models.PermissionGuard); err != nil {
			return err
		}
	}
	for _, name := range models.AppPermissions {
		if _, err := registrar.FindOrCreatePermission(ctx, name, models.PermissionGuard); err != nil {
			return err
		}
	}
	for role, perms := range models.RolePermissions {
		refs := make([]permission.Ref, 0, len(perms))
		for _, perm := range perms {
			refs = append(refs, permission.Name(perm))
		}
		if err := registrar.SyncRolePermissions(ctx, permission.Name(role), models.PermissionGuard, refs...); err != nil {
			return err
		}
	}
	return nil
}

func EnsureBaseReferenceData(ctx context.Context, memberTypeKey string, actorID *int64) error {
	now := time.Now()

	// Ensure Indonesian language exists.
	if _, err := model.Query[models.Language]().WhereEq("name", "Indonesia").First(ctx); err != nil {
		if !db.IsNotFound(err) {
			return err
		}
		lang := models.Language{Name: "Indonesia", CreatedBy: actorID, UpdatedBy: actorID, CreatedAt: &now, UpdatedAt: &now}
		if err := model.Create(ctx, &lang); err != nil {
			return err
		}
	}

	// Ensure standard legal statuses exist.
	for _, statusName := range []string{"Berlaku", "Tidak Berlaku"} {
		if _, err := model.Query[models.LegalStatus]().WhereEq("name", statusName).First(ctx); err != nil {
			if !db.IsNotFound(err) {
				return err
			}
			st := models.LegalStatus{Name: statusName, CreatedAt: &now, UpdatedAt: &now}
			if err := model.Create(ctx, &st); err != nil {
				return err
			}
		}
	}

	// Ensure the 4 root document_types (IDs 1..4) exist.
	roots := []struct {
		id   int64
		code string
		name string
	}{
		{1, "1", "PERATURAN PERUNDANG-UNDANGAN"},
		{2, "2", "MONOGRAFI HUKUM"},
		{3, "3", "ARTIKEL/MAJALAH HUKUM"},
		{4, "4", "PUTUSAN"},
	}
	for _, root := range roots {
		if _, err := db.Exec(ctx, `
			INSERT INTO document_types (id, code, parent_id, name, abbreviation, is_integrated, created_by, updated_by, created_at, updated_at)
			VALUES (?, ?, NULL, ?, ?, true, ?, ?, ?, ?)
			ON CONFLICT (id) DO NOTHING
		`, root.id, root.code, root.name, root.name, actorID, actorID, now, now); err != nil {
			return err
		}
	}
	if _, err := db.Exec(ctx, `
		SELECT setval(pg_get_serial_sequence('document_types', 'id'), COALESCE((SELECT MAX(id) FROM document_types), 4), true)
	`); err != nil {
		return err
	}

	mt, ok := institution.FindMemberType(memberTypeKey)
	if !ok {
		return nil
	}

	rootID := int64(1)
	specs := make([]institution.RegulationTypeSpec, 0, len(mt.Regulations)+len(institution.NationalRegulations()))
	specs = append(specs, mt.Regulations...)
	specs = append(specs, institution.NationalRegulations()...)

	for _, spec := range specs {
		existing, err := model.Query[models.DocumentType]().
			WhereEq("parent_id", rootID).
			WhereEq("name", spec.Name).
			First(ctx)
		if err == nil && existing.ID > 0 {
			continue
		}
		if err != nil && !db.IsNotFound(err) {
			return err
		}

		dt := models.DocumentType{
			Code:         "1",
			ParentID:     &rootID,
			Name:         spec.Name,
			Abbreviation: spec.Abbreviation,
			IsIntegrated: true,
			CreatedBy:    actorID,
			UpdatedBy:    actorID,
			CreatedAt:    &now,
			UpdatedAt:    &now,
		}
		if err := model.Create(ctx, &dt); err != nil {
			return err
		}
		dt.Code = fmt.Sprintf("1:%d", dt.ID)
		if err := model.Save(ctx, &dt); err != nil {
			return err
		}
	}

	return nil
}

func upsertSetting(ctx context.Context, key, value, kind string) error {
	now := time.Now()
	existing, err := model.Query[models.SiteSetting]().WhereEq("key", key).First(ctx)
	if err == nil {
		existing.Value = &value
		existing.UpdatedAt = &now
		if existing.Kind == nil || *existing.Kind == "" {
			existing.Kind = &kind
		}
		return model.Save(ctx, &existing)
	}
	if !db.IsNotFound(err) {
		return err
	}

	item := models.SiteSetting{
		Key:       key,
		Value:     &value,
		Kind:      &kind,
		CreatedAt: &now,
		UpdatedAt: &now,
	}
	return model.Create(ctx, &item)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./services/setup -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add services/setup/setup.go services/setup/setup_test.go
git commit -m "feat: add setup bootstrap service for fresh and migration installations"
```

---

### Task 3: Setup Middleware, Routes, and HTTP Handlers (`handlers/setup`)

**Status:** Complete (`2f49518`)

**Files:**
- Create: `handlers/setup/middleware.go`
- Create: `handlers/setup/setup.go`
- Modify: `bootstrap/app.go:36-45`
- Modify: `routes/web.go:70-85`
- Test: `tests/feature/setup_wizard_test.go`

**Interfaces:**
- Consumes:
  - `app/services/setup` (`IsInitialized`, `ResetCache`, `CompleteFresh`, `TestMySQL`, `CompleteMigration`, `ErrAlreadyInitialized`, `FreshInput`, `MigrationInput`, `MySQLConfig`)
  - `app/services/institution` (`IsValidMemberType`, `MemberTypeOptions`)
  - `go.laravel.com/auth.Login`
- Produces:
  - `handlers/setup.RequireSetup` (`web.Middleware`)
  - `GET /setup` → `handlers/setup.Create` (renders Inertia `setup/Wizard` with prop `member_types`)
  - `POST /setup` → `handlers/setup.Store`
  - `POST /setup/test-mysql` → `handlers/setup.TestMySQL`

- [ ] **Step 1: Write failing HTTP feature tests**

Create `tests/feature/setup_wizard_test.go`:

```go
package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/services/setup"
	"app/tests"
)

func TestFreshInstallRedirectsToSetupWhileHealthcheckStaysOpen(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_SETUP_WIZARD": "true",
	}))

	client.Get("/up").AssertOK()
	client.Get("/").AssertRedirect("/setup")
	client.Get("/login").AssertRedirect("/setup")

	client.Get("/setup").
		AssertOK().
		AssertInertia("setup/Wizard").
		AssertPropCount("member_types", 15)
}

func TestFreshSetupWizardCreatesSuperadminSeedsDataAndLocksSetup(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_SETUP_WIZARD": "true",
	}))

	client.Post("/setup", url.Values{
		"install_mode":          {"fresh"},
		"name":                  {"Admin Bogor"},
		"username":              {"adminbogor"},
		"email":                 {"admin@bogorkab.go.id"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
		"member_type":           {"regency_government"},
		"institution_name":      {"Kabupaten Bogor"},
		"address":               {"Jl. Tegar Beriman"},
		"phone":                 {"021-8754565"},
		"institution_email":     {"jdih@bogorkab.go.id"},
		"website":               {"https://jdih.bogorkab.go.id"},
	}).AssertRedirect("/admin")

	client.AssertDatabaseHas("users", db.Values{"username": "adminbogor"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "member_type", "value": "regency_government"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "instansi", "value": "JDIH Pemerintah Kabupaten Bogor"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "website", "value": "https://jdih.bogorkab.go.id"})

	// Now authenticated as superadmin, /admin works and /setup is locked.
	client.Get("/admin").AssertOK()
	client.Get("/setup").AssertRedirect("/admin")
	client.Post("/setup", url.Values{"install_mode": {"fresh"}}).AssertRedirect("/admin")
	client.Post("/setup/test-mysql", url.Values{"mysql_host": {"127.0.0.1"}}).AssertStatus(http.StatusForbidden)
}

func TestSetupWizardValidatesMemberTypeForBothModes(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_SETUP_WIZARD": "true",
	}))

	client.Post("/setup", url.Values{
		"install_mode":          {"fresh"},
		"name":                  {"Admin"},
		"username":              {"admin"},
		"email":                 {"admin@example.com"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
		"member_type":           {"invalid_type"},
		"institution_name":      {"Bogor"},
		"address":               {"Jl. Contoh"},
	}).AssertInvalid("member_type")

	client.Post("/setup", url.Values{
		"install_mode":     {"migration"},
		"mysql_host":       {"127.0.0.1"},
		"mysql_port":       {"3306"},
		"mysql_database":   {"ildis"},
		"mysql_username":   {"root"},
		"member_type":      {""},
		"institution_name": {"Bogor"},
	}).AssertInvalid("member_type")
}

func TestExistingInstallWithUsersNeverRedirectsToSetup(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_SETUP_WIZARD": "true",
	}))

	_ = client.Create(factories.User)

	client.Get("/").AssertOK().AssertInertia("public/Home")
	client.Get("/setup").AssertRedirect("/login")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestFreshInstallRedirectsToSetupWhileHealthcheckStaysOpen -v`
Expected: FAIL (`GET /` returns 200 instead of redirect `/setup`)

- [ ] **Step 3: Create `handlers/setup/middleware.go` and `handlers/setup/setup.go`**

Create `handlers/setup/middleware.go`:

```go
package setup

import (
	"net/http"
	"os"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	appsetup "app/services/setup"
)

type RequireSetup struct{}

func (RequireSetup) Handle(r *web.Request, next web.Next) *web.Response {
	if cfg := config.From(r); cfg != nil && cfg.App.Env == "testing" && os.Getenv("APP_SETUP_WIZARD") != "true" {
		return next(r)
	}

	path := r.URL.Path
	if isBypassPath(path) {
		return next(r)
	}

	initialized, err := appsetup.IsInitialized(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	if !initialized {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			return web.Redirect("/setup")
		}
		return web.Redirect("/setup")
	}

	return next(r)
}

func isBypassPath(path string) bool {
	if path == "/setup" || path == "/setup/test-mysql" || path == "/up" || path == "/favicon.ico" {
		return true
	}
	for _, prefix := range []string{"/build/", "/images/", "/assets/", "/storage/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
```

Create `handlers/setup/setup.go`:

```go
package setup

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/institution"
	appsetup "app/services/setup"
)

type SetupForm struct {
	InstallMode          string `json:"install_mode"`
	Name                 string `json:"name"`
	Username             string `json:"username"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	MemberType           string `json:"member_type"`
	InstitutionName      string `json:"institution_name"`
	Address              string `json:"address"`
	Phone                string `json:"phone"`
	InstitutionEmail     string `json:"institution_email"`
	Website              string `json:"website"`
	MySQLHost            string `json:"mysql_host"`
	MySQLPort            int    `json:"mysql_port"`
	MySQLDatabase        string `json:"mysql_database"`
	MySQLUsername        string `json:"mysql_username"`
	MySQLPassword        string `json:"mysql_password"`
	LegacyFilesPath      string `json:"legacy_files_path"`
	CreateAdmin          bool   `json:"create_admin"`
}

func (f *SetupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.InstallMode, rule.Required, rule.In("fresh", "migration")),
		rule.Field(&f.MemberType, rule.Required, rule.Func(validMemberType)),
		rule.Field(&f.InstitutionName, rule.Required, rule.Max(255)),
		rule.Field(&f.Website, rule.Max(500), rule.Func(optionalHTTPURL)),
		rule.Field(&f.InstitutionEmail, rule.Email, rule.Max(255)),
	)
}

type TestMySQLForm struct {
	MySQLHost     string `json:"mysql_host"`
	MySQLPort     int    `json:"mysql_port"`
	MySQLDatabase string `json:"mysql_database"`
	MySQLUsername string `json:"mysql_username"`
	MySQLPassword string `json:"mysql_password"`
}

func (f *TestMySQLForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MySQLHost, rule.Required, rule.Max(255)),
		rule.Field(&f.MySQLDatabase, rule.Required, rule.Max(255)),
		rule.Field(&f.MySQLUsername, rule.Required, rule.Max(255)),
	)
}

func Create(r *web.Request) *web.Response {
	if resp := redirectIfInitialized(r); resp != nil {
		return resp
	}

	return inertia.Render("setup/Wizard", inertia.Props{
		"member_types": institution.MemberTypeOptions(),
	})
}

func TestMySQL(r *web.Request) *web.Response {
	initialized, err := appsetup.IsInitialized(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	if initialized {
		return web.Abort(http.StatusForbidden)
	}

	in, err := r.Validate[TestMySQLForm]()
	if err != nil {
		return web.Fail(err)
	}

	summary, err := appsetup.TestMySQL(r.Context(), appsetup.MySQLConfig{
		Host:     in.MySQLHost,
		Port:     in.MySQLPort,
		Database: in.MySQLDatabase,
		Username: in.MySQLUsername,
		Password: in.MySQLPassword,
	})
	if err != nil {
		return web.JSON(map[string]any{
			"ok":    false,
			"error": err.Error(),
		}).Status(http.StatusUnprocessableEntity)
	}

	return web.JSON(map[string]any{
		"ok":      true,
		"summary": summary,
	})
}

func Store(r *web.Request) *web.Response {
	if resp := redirectIfInitialized(r); resp != nil {
		return resp
	}

	in, err := r.Validate[SetupForm]()
	if err != nil {
		return web.Fail(err)
	}

	if in.InstallMode == "fresh" {
		if invalid := validateFreshAdminAndContact(in); invalid != nil {
			return invalid
		}
		user, err := appsetup.CompleteFresh(r.Context(), appsetup.FreshInput{
			Name:             in.Name,
			Username:         in.Username,
			Email:            in.Email,
			Password:         in.Password,
			MemberType:       in.MemberType,
			InstitutionName:  in.InstitutionName,
			Address:          in.Address,
			Phone:            in.Phone,
			InstitutionEmail: in.InstitutionEmail,
			Website:          in.Website,
		})
		if err != nil {
			if errors.Is(err, appsetup.ErrAlreadyInitialized) {
				return redirectIfInitialized(r)
			}
			return web.Fail(err)
		}
		if err := laravelauth.Login(r, user, false); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", "Setup completed. Welcome to your JDIH portal.")
		return web.Redirect("/admin")
	}

	if invalid := validateMigrationInputs(in); invalid != nil {
		return invalid
	}

	user, err := appsetup.CompleteMigration(r.Context(), appsetup.MigrationInput{
		MySQL: appsetup.MySQLConfig{
			Host:     in.MySQLHost,
			Port:     in.MySQLPort,
			Database: in.MySQLDatabase,
			Username: in.MySQLUsername,
			Password: in.MySQLPassword,
		},
		LegacyFilesPath: in.LegacyFilesPath,
		MemberType:      in.MemberType,
		InstitutionName: in.InstitutionName,
		CreateAdmin:     in.CreateAdmin,
		AdminName:       in.Name,
		AdminUsername:   in.Username,
		AdminEmail:      in.Email,
		AdminPassword:   in.Password,
	})
	if err != nil {
		if errors.Is(err, appsetup.ErrAlreadyInitialized) {
			return redirectIfInitialized(r)
		}
		return web.Invalid("mysql_host", err.Error())
	}

	if user != nil {
		if err := laravelauth.Login(r, user, false); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", "Migration completed. Welcome to your JDIH portal.")
		return web.Redirect("/admin")
	}

	inertia.Flash(r, "toast", "Migration completed. Please sign in with your migrated account.")
	return web.Redirect("/login")
}

func redirectIfInitialized(r *web.Request) *web.Response {
	initialized, err := appsetup.IsInitialized(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	if !initialized {
		return nil
	}
	if models.CurrentUser(r) != nil {
		return web.Redirect("/admin")
	}
	return web.Redirect("/login")
}

func validateFreshAdminAndContact(in SetupForm) *web.Response {
	if invalid := validateAdminFields(in); invalid != nil {
		return invalid
	}
	if strings.TrimSpace(in.Address) == "" {
		return web.Invalid("address", "Address is required.")
	}
	return nil
}

func validateMigrationInputs(in SetupForm) *web.Response {
	if strings.TrimSpace(in.MySQLHost) == "" {
		return web.Invalid("mysql_host", "MySQL host is required.")
	}
	if strings.TrimSpace(in.MySQLDatabase) == "" {
		return web.Invalid("mysql_database", "MySQL database is required.")
	}
	if strings.TrimSpace(in.MySQLUsername) == "" {
		return web.Invalid("mysql_username", "MySQL username is required.")
	}
	if in.CreateAdmin {
		return validateAdminFields(in)
	}
	return nil
}

func validateAdminFields(in SetupForm) *web.Response {
	if strings.TrimSpace(in.Name) == "" {
		return web.Invalid("name", "Full name is required.")
	}
	if strings.TrimSpace(in.Username) == "" {
		return web.Invalid("username", "Username is required.")
	}
	if strings.TrimSpace(in.Email) == "" || !strings.Contains(in.Email, "@") {
		return web.Invalid("email", "A valid email address is required.")
	}
	if len(in.Password) < 8 {
		return web.Invalid("password", "Password must be at least 8 characters.")
	}
	if in.Password != in.PasswordConfirmation {
		return web.Invalid("password_confirmation", "Password confirmation does not match.")
	}
	return nil
}

func validMemberType(_ context.Context, field validation.Field) error {
	if !institution.IsValidMemberType(field.String()) {
		return field.Fail("Select a valid JDIH member type.")
	}
	return nil
}

func optionalHTTPURL(_ context.Context, field validation.Field) error {
	value := strings.TrimSpace(field.String())
	if value == "" || value == "#" {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return field.Fail("Enter a valid http or https URL.")
	}
	return nil
}
```

- [ ] **Step 4: Register middleware in `bootstrap/app.go` and routes in `routes/web.go`**

In `bootstrap/app.go`, import `appsetup "app/handlers/setup"` and append `appsetup.RequireSetup{}` after `auth.Session` and `inertia.Middleware`:

```go
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{Username: "username"})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})

			m.Web.Append(appsetup.RequireSetup{})
		},
```

In `routes/web.go`, import `appsetup "app/handlers/setup"` and register the setup routes:

```go
	// First-run setup wizard (locked once users exist)
	route.Get("/setup", appsetup.Create).Name("setup.create")
	route.Post("/setup", appsetup.Store).Name("setup.store")
	route.Post("/setup/test-mysql", appsetup.TestMySQL).Name("setup.test_mysql")
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./tests/feature -run "TestFreshInstall|TestFreshSetupWizard|TestSetupWizardValidates|TestExistingInstallWithUsers|TestTheWelcomePageRenders" -v`
Expected: PASS (all 5 tests pass)

- [ ] **Step 6: Commit**

```bash
git add handlers/setup/middleware.go handlers/setup/setup.go bootstrap/app.go routes/web.go tests/feature/setup_wizard_test.go
git commit -m "feat: add setup wizard middleware, routes, and fresh/migration handlers"
```

---

### Task 4: Admin Site Settings (`member_type` & `website`)

**Status:** Complete (`0d38810`)

**Files:**
- Modify: `handlers/admin/cms/settings.go`
- Modify: `services/site/site.go`
- Modify: `resources/js/pages/admin/cms/Settings.tsx`
- Modify: `tests/feature/admin_cms_settings_test.go`

**Interfaces:**
- Consumes: `app/services/institution` (`AllMemberTypes`, `IsValidMemberType`)
- Produces:
  - `site_settings` keys `member_type` and `website` editable in `/admin/cms/settings`
  - `settingFieldProps.Options []selectOption` for `kindSelect` fields
  - `site.Props.Website` and `site.Props.MemberType`

- [ ] **Step 1: Add failing test in `tests/feature/admin_cms_settings_test.go`**

Add to `tests/feature/admin_cms_settings_test.go`:

```go
func TestAdminCmsSettingsSavesMemberTypeAndWebsite(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Post("/admin/cms/settings", url.Values{
		"instansi":    {"JDIH Pemerintah Kabupaten Bogor"},
		"member_type": {"regency_government"},
		"website":     {"https://jdih.bogorkab.go.id"},
	}).AssertRedirect("/admin/cms/settings")

	client.AssertDatabaseHas("site_settings", db.Values{"key": "member_type", "value": "regency_government"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "website", "value": "https://jdih.bogorkab.go.id"})

	client.ActingAs(&admin).Post("/admin/cms/settings", url.Values{
		"instansi":    {"JDIH Pemerintah Kabupaten Bogor"},
		"member_type": {"not_a_member_type"},
	}).AssertInvalid("member_type")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestAdminCmsSettingsSavesMemberTypeAndWebsite -v`
Expected: FAIL (`site_settings` missing `member_type` and `website`)

- [ ] **Step 3: Update `handlers/admin/cms/settings.go`, `services/site/site.go`, and `resources/js/pages/admin/cms/Settings.tsx`**

In `handlers/admin/cms/settings.go`:
- Add `kindSelect settingKind = "select"` and `type selectOption struct { Value string `json:"value"`; Label string `json:"label"` }`.
- Add `Options []selectOption` to `settingField` and `settingFieldProps`.
- Add `member_type` to `settingFields` under `"identitas"` (after `instansi`, so existing `groups.0.fields.0.key == "instansi"` test assertion stays intact!) and `website` under `"kontak"`.
- Add `MemberType string `json:"member_type"`` and `Website string `json:"website"`` to `SettingsForm`, `Rules()` (with `optionalMemberType` and `optionalHTTPURL`), and `textValues()`.
- Populate `Options` for `member_type` from `institution.AllMemberTypes()` inside `groupedSettings`.

In `services/site/site.go`:
- Add `MemberType string `json:"member_type"`` and `Website string `json:"website"`` to `Props`, and include `"member_type"` and `"website"` in `WhereIn("key", ...)`.

In `resources/js/pages/admin/cms/Settings.tsx`:
- Add `'select'` to `SettingKind`, add `options?: { value: string; label: string }[]` to `SettingField`, import `Select`, `SelectContent`, `SelectGroup`, `SelectItem`, `SelectTrigger`, `SelectValue` from `@/components/ui/select`, and render a shadcn `<Select>` when `field.kind === 'select'`.

- [ ] **Step 4: Run Go tests and frontend typecheck**

Run: `go test ./tests/feature -run TestAdminCmsSettings -v && npm run types:check`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add handlers/admin/cms/settings.go services/site/site.go resources/js/pages/admin/cms/Settings.tsx tests/feature/admin_cms_settings_test.go
git commit -m "feat: add member_type and website fields to admin site settings"
```

---

### Task 5: Document Form Regulation Pinning & Auto-Title Generation

**Status:** Complete (`5bc0ccf`)

**Files:**
- Modify: `handlers/admin/documents/documents.go` (`Create`, `Edit`, `Index` + `loadRegulationNaming` helper)
- Modify: `resources/js/pages/admin/documents/Form.tsx`
- Modify: `resources/js/components/DocumentFormFields.tsx`
- Test: `tests/feature/admin_documents_naming_test.go`

**Interfaces:**
- Consumes: `app/services/institution.BuildRegulationNaming`
- Produces:
  - Inertia prop `regulation_naming: { pinned_names: string[], title_prefixes: Record<string, string> }` on `/admin/documents/create` and `/admin/documents/{id}/edit`
  - Auto-title composition on Create for non-national regulation types only (never for national-level types or Edit mode)

- [ ] **Step 1: Write failing feature test for `regulation_naming` prop**

Create `tests/feature/admin_documents_naming_test.go`:

```go
package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminDocumentCreateIncludesInstitutionRegulationNamingWithoutNationalPrefixes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	memberType := "regency_government"
	instansi := "JDIH Pemerintah Kabupaten Bogor"
	if err := model.Create(ctx, &models.SiteSetting{Key: "member_type", Value: &memberType}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.SiteSetting{Key: "instansi", Value: &instansi}); err != nil {
		t.Fatal(err)
	}

	res := client.ActingAs(&admin).Get("/admin/documents/create").
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertProp("regulation_naming.pinned_names.0", "PERATURAN DAERAH KABUPATEN").
		AssertProp("regulation_naming.pinned_names.1", "PERATURAN BUPATI").
		AssertProp("regulation_naming.title_prefixes.PERATURAN BUPATI", "Peraturan Bupati Bogor").
		AssertProp("regulation_naming.title_prefixes.PERATURAN DAERAH KABUPATEN", "Peraturan Daerah Kabupaten Bogor")

	res.AssertPropMissing("regulation_naming.title_prefixes.UNDANG-UNDANG")
	res.AssertPropMissing("regulation_naming.title_prefixes.PERATURAN PEMERINTAH")
	res.AssertPropMissing("regulation_naming.title_prefixes.PERATURAN PRESIDEN")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestAdminDocumentCreateIncludesInstitutionRegulationNamingWithoutNationalPrefixes -v`
Expected: FAIL (`regulation_naming` prop missing)

- [ ] **Step 3: Pass `regulation_naming` from `handlers/admin/documents/documents.go`**

Add helper in `handlers/admin/documents/documents.go`:

```go
func loadRegulationNaming(ctx context.Context) (institution.RegulationNaming, error) {
	settings, err := model.Query[models.SiteSetting]().
		WhereIn("key", []string{"member_type", "instansi"}).
		Get(ctx)
	if err != nil {
		return institution.RegulationNaming{}, err
	}
	values := make(map[string]string, len(settings))
	for _, s := range settings {
		if s.Value != nil {
			values[s.Key] = *s.Value
		}
	}
	return institution.BuildRegulationNaming(values["member_type"], values["instansi"]), nil
}
```

Include `"regulation_naming": naming` in `Create` and `Edit` Inertia props.

- [ ] **Step 4: Wire pinning & auto-title generation in `Form.tsx` and `DocumentFormFields.tsx`**

In `resources/js/components/DocumentFormFields.tsx`:
- Export `export interface RegulationNaming { pinned_names: string[]; title_prefixes: Record<string, string>; }` and `export const emptyRegulationNaming: RegulationNaming = { pinned_names: [], title_prefixes: {} };`.
- Accept optional `regulationNaming?: RegulationNaming` and `autoTitle?: boolean` props on `DocumentFormFields`.
- Sort `jenisItems` by checking `regulationNaming.pinned_names` first, then `pinnedJenis` (national defaults), then Indonesian alphabetical order.
- Track `const [titleDirty, setTitleDirty] = useState(!autoTitle || data.title.trim() !== '');`.
- Add helper `composeRegulationTitle(prefix: string, number: string, year: string): string`:
  ```ts
  function composeRegulationTitle(prefix: string, number: string, year: string): string {
      const parts = [prefix.trim()];
      const cleanNumber = number.trim();
      const cleanYear = year.trim();
      if (cleanNumber) parts.push(`Nomor ${cleanNumber}`);
      if (cleanYear) parts.push(`Tahun ${cleanYear}`);
      return `${parts.join(' ')} tentang `;
  }
  ```
- When `autoTitle && !titleDirty && data.document_type_code === 1` and the user changes `jenis`, `regulation_number`, or `publication_year`:
  - Look up `const prefix = regulationNaming.title_prefixes[selectedJenisName]`.
  - If `prefix` is defined (i.e. non-national institution regulation), include `title: composeRegulationTitle(prefix, nextNumber, nextYear)` in `onChange(...)`.
  - If `prefix` is undefined (national-level regulation like `UNDANG-UNDANG`, `PERATURAN PEMERINTAH`, `PERATURAN PRESIDEN`, etc.), do **not** touch `title`.
- When the user edits the title textarea directly:
  - Set `titleDirty` to `e.target.value.trim() !== ''`.

In `resources/js/pages/admin/documents/Form.tsx`:
- Accept `regulation_naming = emptyRegulationNaming` prop and pass `regulationNaming={regulation_naming}` and `autoTitle={!isEdit}` into `fieldProps`.

- [ ] **Step 5: Run Go tests and frontend checks**

Run: `go test ./tests/feature -run TestAdminDocument -v && npm run types:check`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add handlers/admin/documents/documents.go resources/js/pages/admin/documents/Form.tsx resources/js/components/DocumentFormFields.tsx tests/feature/admin_documents_naming_test.go
git commit -m "feat: pin institution regulation types and auto-compose non-national document titles"
```

---

### Task 6: Setup Wizard Frontend Page (`resources/js/pages/setup/Wizard.tsx`)

**Status:** Remaining. `resources/js/pages/setup/Wizard.tsx` currently exists only as a stub (`return null`).

**Files:**
- Modify: `resources/js/pages/setup/Wizard.tsx`

**Interfaces:**
- Consumes:
  - Inertia props `{ member_types: MemberTypeOption[] }` from `GET /setup`, where each option is `{ key, label, display_prefix, example_placeholder, strip_prefixes, preview_templates }`
  - `POST /setup` via Inertia `useForm` with English attributes matching `handlers/setup.SetupForm`
  - `POST /setup/test-mysql` returning JSON `{ ok: true, summary: { users_count, documents_count, detected_institution_name } }` or `{ ok: false, error }`
- Produces:
  - Standalone 4-step wizard UI built exclusively with installed shadcn/ui components (`@/components/ui/*`), zero ReUI components.

- [ ] **Step 1: Replace the stub `resources/js/pages/setup/Wizard.tsx`**

Match `resources/js/pages/auth/Login.tsx` (centered card, `BrandLogo`, shadcn `Card` / `Field` / `Input` / `Textarea` / `Select` / `Checkbox` / `Button` / `Alert` / `Spinner` / `RadioGroup`). Type `member_types` from the page props.

Form fields (all English): `install_mode`, `name`, `username`, `email`, `password`, `password_confirmation`, `member_type`, `institution_name`, `address`, `phone`, `institution_email`, `website`, `mysql_host`, `mysql_port` (default `3306`), `mysql_database`, `mysql_username`, `mysql_password`, `legacy_files_path`, `create_admin`.

Stepper labels:
- `fresh`: 1. Installation Mode → 2. Admin Account → 3. Member Type & Institution → 4. Contact & Address
- `migration`: 1. Installation Mode → 2. Legacy MySQL Source → 3. Member Type & Institution → 4. Admin & Review

Client-side Next rules: do not advance from a step until that step's required fields are filled. Server errors (`form.errors`) jump to the earliest step that owns the failing field.

Migration Step 2: **Test Connection** `fetch('/setup/test-mysql', { method: 'POST', headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-XSRF-TOKEN': decodeURIComponent(cookie XSRF-TOKEN) }, credentials: 'same-origin', body })`. On `{ ok: true }`, show `users_count` / `documents_count` and pre-fill `institution_name` from `detected_institution_name` when present. On failure, stay on Step 2 and show `error`. If `users_count === 0`, force `create_admin = true` on Step 4.

Step 3 live preview (both modes): strip `strip_prefixes` from `institution_name` the same way `institution.ShortName` does (repeat, case-insensitive), then show `display_prefix + ' ' + shortName` and each `preview_templates` entry with `{{short}}` replaced, plus the sample suffix ` Nomor 1 Tahun 2026 tentang ...`. Do not invent a second naming table in TypeScript.

- [ ] **Step 2: Run frontend typecheck, lint, and production build**

Run: `npm run types:check && npm run check && npm run build`
Expected: PASS with 0 TypeScript errors, 0 lint errors, and clean Vite build.

- [ ] **Step 3: Exercise the wizard in the browser**

With `APP_SETUP_WIZARD` effectively on (non-testing app, empty `users` table): open `/setup`, complete the fresh path as `regency_government` + `Kabupaten Bogor`, confirm the preview reads `JDIH Pemerintah Kabupaten Bogor` and `Peraturan Bupati Bogor`, submit, and land on `/admin`. Then open `/admin/documents/create` and confirm selecting `PERATURAN BUPATI` auto-fills the title prefix. Also confirm `/admin/cms/settings` shows the member type select.

- [ ] **Step 4: Run the entire Go test suite and `go vet`**

Run: `go vet ./... && go test ./...`
Expected: PASS across all packages and feature tests.

- [ ] **Step 5: Commit**

```bash
git add resources/js/pages/setup/Wizard.tsx
git commit -m "feat: add 4-step Inertia setup wizard UI for fresh and migration installs"
```

---

### Task 7: Review-Focus HTTP Coverage for Setup Inputs

**Files:**
- Modify: `tests/feature/setup_wizard_test.go`
- Modify if a test fails: `handlers/setup/setup.go`, `services/setup/setup.go`

**Interfaces:**
- Consumes: existing `POST /setup`, `POST /setup/test-mysql`, `setup.ResetCache()`, `laraveltest.Env({"APP_SETUP_WIZARD": "true"})`
- Produces: feature tests for Review Focus items 1–4

- [ ] **Step 1: Write the failing tests**

Add to `tests/feature/setup_wizard_test.go`:

```go
func TestFreshSetupRejectsMissingAddressAndPasswordMismatch(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	base := url.Values{
		"install_mode":          {"fresh"},
		"name":                  {"Admin"},
		"username":              {"admin"},
		"email":                 {"admin@example.com"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
		"member_type":           {"regency_government"},
		"institution_name":      {"Bogor"},
		"address":               {"Jl. Contoh"},
	}

	missingAddress := cloneValues(base)
	missingAddress.Set("address", "")
	client.Post("/setup", missingAddress).AssertInvalid("address")

	mismatch := cloneValues(base)
	mismatch.Set("password_confirmation", "different1")
	client.Post("/setup", mismatch).AssertInvalid("password_confirmation")

	client.AssertDatabaseMissing("users", db.Values{"username": "admin"})
}

func TestSetupTestMySQLUnreachableHostReturnsJSONError(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.PostJSON("/setup/test-mysql", map[string]any{
		"mysql_host":     "127.0.0.1",
		"mysql_port":     1,
		"mysql_database": "ildis",
		"mysql_username": "root",
	}).AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("ok", false)

	client.AssertDatabaseMissing("users", db.Values{"username": "root"})
}

func TestGuestCannotProbeMySQLAfterSetup(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))
	_ = client.Create(factories.User)

	client.PostJSON("/setup/test-mysql", map[string]any{
		"mysql_host":     "127.0.0.1",
		"mysql_database": "ildis",
		"mysql_username": "root",
	}).AssertStatus(http.StatusForbidden)
}
```

Add a small `cloneValues` helper in the same file that copies a `url.Values` map.

For Review Focus item 3, add this helper in `services/setup/setup.go` and call it from `CompleteMigration` after counting legacy `user` rows and **before** `migration.RunDB`:

```go
func AdminRequired(createAdmin bool, legacyUsers int) bool {
	return createAdmin || legacyUsers == 0
}
```

If `AdminRequired` is true, `CompleteMigration` must validate admin credentials and refuse to import when they are missing. Cover the helper in `services/setup/setup_test.go`:

```go
func TestAdminRequiredWhenCreateAdminOrZeroLegacyUsers(t *testing.T) {
	if !setup.AdminRequired(false, 0) {
		t.Fatal("zero legacy users must require a new superadmin")
	}
	if setup.AdminRequired(false, 3) {
		t.Fatal("migrated users may sign in without creating a new superadmin")
	}
	if !setup.AdminRequired(true, 3) {
		t.Fatal("create_admin=true must require admin credentials")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail (or expose the zero-user migration gap)**

Run: `go test ./tests/feature ./services/setup -run 'TestFreshSetupRejectsMissingAddressAndPasswordMismatch|TestSetupTestMySQLUnreachableHostReturnsJSONError|TestGuestCannotProbeMySQLAfterSetup|TestAdminRequiredWhenCreateAdminOrZeroLegacyUsers' -v`
Expected: FAIL (`undefined: cloneValues` / missing tests / `undefined: setup.AdminRequired`).

- [ ] **Step 3: Fix handler/service gaps only if a test fails**

Keep `POST /setup/test-mysql` returning 403 once initialized. In `CompleteMigration`, count legacy users before `RunDB` and, when `AdminRequired(in.CreateAdmin, legacyUsers)` is true, validate admin credentials first. Do not create users when fresh validation fails.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./tests/feature ./services/setup -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add tests/feature/setup_wizard_test.go services/setup/setup_test.go handlers/setup/setup.go services/setup/setup.go
git commit -m "test: cover setup validation, mysql probe lock, and zero-user migration admin"
```

---

## Self-Review Checklist

- **Spec coverage:**
  - Fresh install detection & middleware (`/up` open, existing installs unaffected, `/setup*` locked after init) → Task 2 & Task 3.
  - Both `fresh` and `migration` installation modes, both requiring `member_type` → Task 2, Task 3, Task 6.
  - All 15 JDIHN member types with English keys & smart prefix normalization → Task 1.
  - English table/column/key/attribute naming throughout → Tasks 1–6.
  - Standard JDIHN `document_types.name` + institution pinning + auto-title excluding national-level regulations → Task 1 & Task 5.
  - Admin Site Settings `member_type` and `website` → Task 4.
  - Review Focus items 1–4 → Task 7; item 5 → Task 1 catalog tests + Task 6 preview using server props.
- **Placeholder scan:** No `TBD`, `TODO`, or omitted signatures.
- **Type consistency:** `MemberTypeOption`, `RegulationNaming` (`pinned_names`, `title_prefixes`), `FreshInput`, `MigrationInput`, `MySQLConfig`, and `MySQLSummary` match across all tasks.
- **Review Focus:** All five lines have an owning task and a test or an explicit catalog+preview pairing.
