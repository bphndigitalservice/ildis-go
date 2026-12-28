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

func TestMapTypeAliasesDuplicatesAndRootFallback(t *testing.T) {
	cases := []struct {
		name string
		old  documenttypes.LegacyType
		want int64
	}{
		{"keputusan menteri", legacy(27, "KEPUTUSAN MENTERI", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 29},
		{"instruksi menteri", legacy(29, "INSTRUKSI MENTERI", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 31},
		{"peraturan bersama menteri", legacy(26, "PERATURAN BERSAMA MENTERI", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 28},
		{"keputusan bersama menteri", legacy(28, "KEPUTUSAN BERSAMA MENTERI", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 30},
		{"instruksi bersama menteri", legacy(30, "INSTRUKSI BERSAMA MENTERI", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 32},
		{"perjanjian kerjasama", legacy(102, "PERJANJIAN KERJASAMA", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 104},
		{"perjanjian", legacy(100, "PERJANJIAN", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 104},
		{"naskah akademik kemenkum", legacy(76, "NASKAH AKADEMIK KEMENKUM", "MONOGRAFI HUKUM", "MONOGRAFI HUKUM", 2, 2), 79},
		{"peraturan kolonial", legacy(74, "PERATURAN KOLONIAL", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 3},
		{"artikel root", legacy(3, "ARTIKEL/MAJALAH HUKUM", "", "ARTIKEL/MAJALAH HUKUM", 0, 3), 5},
		{"putusan root", legacy(4, "PUTUSAN", "", "PUTUSAN", 0, 4), 6},
		{"puu root", legacy(1, "PERATURAN PERUNDANG-UNDANGAN", "", "PERATURAN PERUNDANG-UNDANGAN", 0, 1), 1},
		{"artikel ilmiah", legacy(85, "ARTIKEL ILMIAH", "ARTIKEL/MAJALAH HUKUM", "ARTIKEL/MAJALAH HUKUM", 3, 3), 105},
		{"artikel hukum leaf", legacy(89, "ARTIKEL HUKUM", "ARTIKEL/MAJALAH HUKUM", "ARTIKEL/MAJALAH HUKUM", 3, 3), 105},
		{"konvensi artikel", legacy(123, "KONVENSI", "ARTIKEL/MAJALAH HUKUM", "ARTIKEL/MAJALAH HUKUM", 3, 3), 893},
		{"konvensi internasional", legacy(123, "KONVENSI", "INSTRUMEN HUKUM INTERNASIONAL", "INSTRUMEN HUKUM INTERNASIONAL", 134, 134), 1110},
		{"penelitian hukum", legacy(78, "PENELITIAN HUKUM", "MONOGRAFI HUKUM", "MONOGRAFI HUKUM", 2, 2), 624},
		{"penelitian hukum dan ham", legacy(80, "PENELITIAN HUKUM DAN HAM", "MONOGRAFI HUKUM", "MONOGRAFI HUKUM", 2, 2), 80},
		{"risalah rapat", legacy(147, "Risalah Rapat", "MONOGRAFI HUKUM", "MONOGRAFI HUKUM", 2, 2), 688},
		{"risalah pembahasan", legacy(148, "RISALAH PEMBAHASAN", "MONOGRAFI HUKUM", "MONOGRAFI HUKUM", 2, 2), 688},
		{"surat edaran pusat", legacy(103, "SURAT EDARAN", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 33},
		{"surat edaran lpnk", legacy(103, "SURAT EDARAN", "PERATURAN LEMBAGA PEMERINTAH NON KEMENTERIAN", "PERATURAN PERUNDANG-UNDANGAN", 18, 1), 686},
		{"instruksi lpnk", legacy(104, "INSTRUKSI", "PERATURAN LEMBAGA PEMERINTAH NON KEMENTERIAN", "PERATURAN PERUNDANG-UNDANGAN", 18, 1), 163},
		{"keputusan setingkat eselon 1", legacy(107, "KEPUTUSAN SETINGKAT ESELON 1", "PERATURAN LEMBAGA PEMERINTAH NON KEMENTERIAN", "PERATURAN PERUNDANG-UNDANGAN", 18, 1), 868},
		{"peraturan badan lns", legacy(47, "PERATURAN BADAN", "PERATURAN LEMBAGA NON STRUKTURAL", "PERATURAN PERUNDANG-UNDANGAN", 19, 1), 52},
		{"peraturan komisi lns", legacy(48, "PERATURAN KOMISI", "PERATURAN LEMBAGA NON STRUKTURAL", "PERATURAN PERUNDANG-UNDANGAN", 19, 1), 911},
		{"peraturan dewan lns", legacy(49, "PERATURAN DEWAN", "PERATURAN LEMBAGA NON STRUKTURAL", "PERATURAN PERUNDANG-UNDANGAN", 19, 1), 51},
		{"agreement instrumen", legacy(140, "AGREEMENT", "INSTRUMEN HUKUM INTERNASIONAL", "ARTIKEL/MAJALAH HUKUM", 134, 3), 1115},
		{"treaty artikel", legacy(131, "TREATY", "ARTIKEL/MAJALAH HUKUM", "ARTIKEL/MAJALAH HUKUM", 3, 3), 900},
		{"treaty instrumen", legacy(131, "TREATY", "INSTRUMEN HUKUM INTERNASIONAL", "ARTIKEL/MAJALAH HUKUM", 134, 3), 1111},
		{"peraturan eselon 1 pusat", legacy(31, "PERATURAN ESELON 1", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 34},
		{"unmatched monografi child", legacy(999, "JENIS TIDAK DIKENAL", "MONOGRAFI HUKUM", "MONOGRAFI HUKUM", 2, 2), 4},
		{"unmatched artikel child", legacy(117, "OPINI PAKAR HUKUM", "ARTIKEL/MAJALAH HUKUM", "ARTIKEL/MAJALAH HUKUM", 3, 3), 5},
		{"unmatched putusan child", legacy(133, "REKOMENDASI", "PUTUSAN", "PUTUSAN", 4, 4), 6},
		{"trimmed lowercase alias", legacy(25, "  peraturan menteri  ", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 27},
		{"amandemen hyphen", legacy(23, "AMANDEMEN I - V", "UNDANG-UNDANG DASAR", "PERATURAN PERUNDANG-UNDANGAN", 5, 1), 25},
		{"internal program type", legacy(2000, "PROGRAM PENYUSUNAN PUU", "MONOGRAFI HUKUM", "MONOGRAFI HUKUM", 2, 2), 2000},
		{"rancangan dump type 84", legacy(84, "RANCANGAN PERATURAN PERUNDANG-UNDANGAN", "MONOGRAFI HUKUM", "MONOGRAFI HUKUM", 2, 2), 94},
		{"instrumen hukum internasional dump type 134", legacy(134, "INSTRUMEN HUKUM INTERNASIONAL", "PERATURAN PERUNDANG-UNDANGAN", "PERATURAN PERUNDANG-UNDANGAN", 1, 1), 1109},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := documenttypes.MapType(tc.old); got != tc.want {
				t.Errorf("MapType() = %d, want %d", got, tc.want)
			}
		})
	}
}
