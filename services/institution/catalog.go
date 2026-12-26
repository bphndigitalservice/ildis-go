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
