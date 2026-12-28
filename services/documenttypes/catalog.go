package documenttypes

import (
	"slices"
	"strings"
)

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

var (
	catalogEntries     []Entry
	catalogIDSet       map[int64]struct{}
	catalogNormNameSet map[string]struct{}

	rootsByPublicCode = map[int16][]int64{
		1: {1, 2, 3, 102, 1102, 1294},
		2: {4},
		3: {5, 1109},
		4: {6},
	}
	publicCodeByRoot map[int64]int16
)

func init() {
	catalogEntries = buildCatalog()
	catalogIDSet = make(map[int64]struct{}, len(catalogEntries))
	catalogNormNameSet = make(map[string]struct{}, len(catalogEntries))
	for _, e := range catalogEntries {
		catalogIDSet[e.ID] = struct{}{}
		catalogNormNameSet[strings.ToUpper(strings.TrimSpace(e.Name))] = struct{}{}
	}
	publicCodeByRoot = make(map[int64]int16, 12)
	for code, roots := range rootsByPublicCode {
		for _, rootID := range roots {
			publicCodeByRoot[rootID] = code
		}
	}
}

func Catalog() []Entry {
	return catalogEntries
}

func buildCatalog() []Entry {
	return []Entry{
		{ID: 1, Code: "1", Name: "PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT", Abbreviation: "PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT", Status: "master"},
		{ID: 2, Code: "2", Name: "PERATURAN PERUNDANG-UNDANGAN TINGKAT DAERAH", Abbreviation: "PERATURAN PERUNDANG-UNDANGAN TINGKAT DAERAH", Status: "master"},
		{ID: 3, Code: "3", Name: "PERATURAN PERUNDANG-UNDANGAN TINGKAT KOLONIAL", Abbreviation: "PERATURAN PERUNDANG-UNDANGAN TINGKAT KOLONIAL", Status: "master"},
		{ID: 4, Code: "4", Name: "MONOGRAFI HUKUM", Abbreviation: "MONOGRAFI HUKUM", Status: "master"},
		{ID: 5, Code: "5", Name: "ARTIKEL HUKUM", Abbreviation: "ARTIKEL HUKUM", Status: "master"},
		{ID: 6, Code: "6", Name: "PUTUSAN / YURISPRUDENSI", Abbreviation: "PUTUSAN / YURISPRUDENSI", Status: "master"},
		{ID: 7, Code: "1:7", ParentID: ptr(1), Name: "UNDANG-UNDANG DASAR", Abbreviation: "UNDANG-UNDANG DASAR", Status: "master"},
		{ID: 8, Code: "1:8", ParentID: ptr(1), Name: "KETETAPAN MPR", Abbreviation: "KETETAPAN MPR", Status: "master"},
		{ID: 9, Code: "1:9", ParentID: ptr(1), Name: "UNDANG-UNDANG", Abbreviation: "UNDANG-UNDANG", Status: "master"},
		{ID: 10, Code: "1:10", ParentID: ptr(1), Name: "PERATURAN PEMERINTAH PENGGANTI UNDANG-UNDANG", Abbreviation: "PERATURAN PEMERINTAH PENGGANTI UNDANG-UNDANG", Status: "master"},
		{ID: 11, Code: "1:11", ParentID: ptr(1), Name: "PERATURAN PEMERINTAH", Abbreviation: "PERATURAN PEMERINTAH", Status: "master"},
		{ID: 12, Code: "1:12", ParentID: ptr(1), Name: "PERATURAN PRESIDEN", Abbreviation: "PERATURAN PRESIDEN", Status: "master"},
		{ID: 13, Code: "1:13", ParentID: ptr(1), Name: "KEPUTUSAN PRESIDEN", Abbreviation: "KEPUTUSAN PRESIDEN", Status: "master"},
		{ID: 14, Code: "1:14", ParentID: ptr(1), Name: "INSTRUKSI PRESIDEN", Abbreviation: "INSTRUKSI PRESIDEN", Status: "master"},
		{ID: 15, Code: "1:15", ParentID: ptr(1), Name: "PENETAPAN PRESIDEN", Abbreviation: "PENETAPAN PRESIDEN", Status: "master"},
		{ID: 16, Code: "1:16", ParentID: ptr(1), Name: "UNDANG-UNDANG DARURAT", Abbreviation: "UNDANG-UNDANG DARURAT", Status: "master"},
		{ID: 17, Code: "1:17", ParentID: ptr(1), Name: "PENGATURAN PENGUASA PERANG TERTINGGI", Abbreviation: "PENGATURAN PENGUASA PERANG TERTINGGI", Status: "master"},
		{ID: 18, Code: "1:18", ParentID: ptr(1), Name: "KEMENTERIAN", Abbreviation: "KEMENTERIAN", Status: "master"},
		{ID: 19, Code: "1:19", ParentID: ptr(1), Name: "LEMBAGA NEGARA", Abbreviation: "LEMBAGA NEGARA", Status: "master"},
		{ID: 20, Code: "1:20", ParentID: ptr(1), Name: "LEMBAGA PEMERINTAH NON KEMENTERIAN", Abbreviation: "LEMBAGA PEMERINTAH NON KEMENTERIAN", Status: "master"},
		{ID: 21, Code: "1:21", ParentID: ptr(1), Name: "LEMBAGA NON STRUKTURAL", Abbreviation: "LEMBAGA NON STRUKTURAL", Status: "master"},
		{ID: 22, Code: "1:7:22", ParentID: ptr(7), Name: "UUD 1945", Abbreviation: "UUD 1945", Status: "master"},
		{ID: 23, Code: "1:7:23", ParentID: ptr(7), Name: "KONSTITUSI RIS", Abbreviation: "KONSTITUSI RIS", Status: "master"},
		{ID: 24, Code: "1:7:24", ParentID: ptr(7), Name: "UUD 1950", Abbreviation: "UUD 1950", Status: "master"},
		{ID: 25, Code: "1:7:25", ParentID: ptr(7), Name: "AMANDEMEN I – V", Abbreviation: "AMANDEMEN I – V", Status: "master"},
		{ID: 26, Code: "1:7:26", ParentID: ptr(7), Name: "UUD DALAM SATU NASKAH", Abbreviation: "UUD DALAM SATU NASKAH", Status: "master"},
		{ID: 27, Code: "1:18:27", ParentID: ptr(18), Name: "PERATURAN KEMENTERIAN", Abbreviation: "PERATURAN KEMENTERIAN", Status: "master"},
		{ID: 28, Code: "1:28", ParentID: ptr(1), Name: "PERATURAN BERSAMA", Abbreviation: "PERATURAN BERSAMA", Status: "master"},
		{ID: 29, Code: "1:18:29", ParentID: ptr(18), Name: "KEPUTUSAN KEMENTERIAN", Abbreviation: "KEPUTUSAN KEMENTERIAN", Status: "master"},
		{ID: 30, Code: "1:30", ParentID: ptr(1), Name: "KEPUTUSAN BERSAMA", Abbreviation: "KEPUTUSAN BERSAMA", Status: "master"},
		{ID: 31, Code: "1:18:31", ParentID: ptr(18), Name: "INSTRUKSI KEMENTERIAN", Abbreviation: "INSTRUKSI KEMENTERIAN", Status: "master"},
		{ID: 32, Code: "1:18:32", ParentID: ptr(18), Name: "INSTRUKSI BERSAMA", Abbreviation: "INSTRUKSI BERSAMA", Status: "master"},
		{ID: 33, Code: "1:18:33", ParentID: ptr(18), Name: "SURAT EDARAN KEMENTERIAN", Abbreviation: "SURAT EDARAN KEMENTERIAN", Status: "master"},
		{ID: 34, Code: "1:18:34", ParentID: ptr(18), Name: "PERATURAN ESELON 1", Abbreviation: "PERATURAN ESELON 1", Status: "master"},
		{ID: 35, Code: "1:18:35", ParentID: ptr(18), Name: "KEPUTUSAN ESELON 1", Abbreviation: "KEPUTUSAN ESELON 1", Status: "master"},
		{ID: 36, Code: "1:19:36", ParentID: ptr(19), Name: "PERATURAN LEMBAGA NEGARA", Abbreviation: "PERATURAN LEMBAGA NEGARA", Status: "master"},
		{ID: 37, Code: "1:19:37", ParentID: ptr(19), Name: "PERATURAN DPD", Abbreviation: "PERATURAN DPD", Status: "master"},
		{ID: 38, Code: "1:19:38", ParentID: ptr(19), Name: "PERATURAN MPR", Abbreviation: "PERATURAN MPR", Status: "master"},
		{ID: 39, Code: "1:19:39", ParentID: ptr(19), Name: "PERATURAN MK", Abbreviation: "PERATURAN MK", Status: "master"},
		{ID: 40, Code: "1:19:40", ParentID: ptr(19), Name: "PERATURAN MA", Abbreviation: "PERATURAN MA", Status: "master"},
		{ID: 41, Code: "1:19:41", ParentID: ptr(19), Name: "PERATURAN KY", Abbreviation: "PERATURAN KY", Status: "master"},
		{ID: 42, Code: "1:19:42", ParentID: ptr(19), Name: "PERATURAN BPK", Abbreviation: "PERATURAN BPK", Status: "master"},
		{ID: 43, Code: "1:19:43", ParentID: ptr(19), Name: "PERATURAN PANGLIMA TNI", Abbreviation: "PERATURAN PANGLIMA TNI", Status: "master"},
		{ID: 44, Code: "1:19:44", ParentID: ptr(19), Name: "KEPUTUSAN LEMBAGA NEGARA", Abbreviation: "KEPUTUSAN LEMBAGA NEGARA", Status: "master"},
		{ID: 45, Code: "1:20:45", ParentID: ptr(20), Name: "PERATURAN LEMBAGA PEMERINTAH NON KEMENTERIAN", Abbreviation: "PERATURAN LEMBAGA PEMERINTAH NON KEMENTERIAN", Status: "master"},
		{ID: 46, Code: "1:20:46", ParentID: ptr(20), Name: "PERATURAN LEMBAGA", Abbreviation: "PERATURAN LEMBAGA", Status: "master"},
		{ID: 47, Code: "1:20:47", ParentID: ptr(20), Name: "PERATURAN KEPALA", Abbreviation: "PERATURAN KEPALA", Status: "master"},
		{ID: 48, Code: "1:20:48", ParentID: ptr(20), Name: "KEPUTUSAN LEMBAGA PEMERINTAH NON KEMENTERIAN", Abbreviation: "KEPUTUSAN LEMBAGA PEMERINTAH NON KEMENTERIAN", Status: "master"},
		{ID: 49, Code: "1:21:49", ParentID: ptr(21), Name: "PERATURAN LEMBAGA NON STRUKTURAL", Abbreviation: "PERATURAN LEMBAGA NON STRUKTURAL", Status: "master"},
		{ID: 50, Code: "1:19:50", ParentID: ptr(19), Name: "PERATURAN KOMISI", Abbreviation: "PERATURAN KOMISI", Status: "master"},
		{ID: 51, Code: "1:21:51", ParentID: ptr(21), Name: "PERATURAN DEWAN", Abbreviation: "PERATURAN DEWAN", Status: "master"},
		{ID: 52, Code: "1:21:52", ParentID: ptr(21), Name: "PERATURAN LEMBAGA", Abbreviation: "PERATURAN LEMBAGA", Status: "master"},
		{ID: 53, Code: "1:21:53", ParentID: ptr(21), Name: "PERATURAN KOMITE", Abbreviation: "PERATURAN KOMITE", Status: "master"},
		{ID: 54, Code: "1:21:54", ParentID: ptr(21), Name: "PERATURAN OJK", Abbreviation: "PERATURAN OJK", Status: "master"},
		{ID: 55, Code: "1:21:55", ParentID: ptr(21), Name: "PERATURAN PPATK", Abbreviation: "PERATURAN PPATK", Status: "master"},
		{ID: 56, Code: "1:21:56", ParentID: ptr(21), Name: "KEPUTUSAN LEMBAGA NON STRUKTURAL", Abbreviation: "KEPUTUSAN LEMBAGA NON STRUKTURAL", Status: "master"},
		{ID: 57, Code: "2:57", ParentID: ptr(2), Name: "PERATURAN DAERAH PROVINSI", Abbreviation: "PERATURAN DAERAH PROVINSI", Status: "master"},
		{ID: 58, Code: "2:58", ParentID: ptr(2), Name: "PERATURAN DAERAH KABUPATEN", Abbreviation: "PERATURAN DAERAH KABUPATEN", Status: "master"},
		{ID: 59, Code: "2:59", ParentID: ptr(2), Name: "PERATURAN DAERAH KOTA", Abbreviation: "PERATURAN DAERAH KOTA", Status: "master"},
		{ID: 60, Code: "2:60", ParentID: ptr(2), Name: "PERATURAN DPRD PROVINSI", Abbreviation: "PERATURAN DPRD PROVINSI", Status: "master"},
		{ID: 61, Code: "2:61", ParentID: ptr(2), Name: "PERATURAN DPRD KABUPATEN", Abbreviation: "PERATURAN DPRD KABUPATEN", Status: "master"},
		{ID: 62, Code: "2:62", ParentID: ptr(2), Name: "PERATURAN DPRD KOTA", Abbreviation: "PERATURAN DPRD KOTA", Status: "master"},
		{ID: 63, Code: "2:63", ParentID: ptr(2), Name: "PERATURAN GUBERNUR", Abbreviation: "PERATURAN GUBERNUR", Status: "master"},
		{ID: 64, Code: "2:64", ParentID: ptr(2), Name: "PERATURAN BUPATI", Abbreviation: "PERATURAN BUPATI", Status: "master"},
		{ID: 65, Code: "2:65", ParentID: ptr(2), Name: "PERATURAN WALIKOTA", Abbreviation: "PERATURAN WALIKOTA", Status: "master"},
		{ID: 66, Code: "2:66", ParentID: ptr(2), Name: "PERATURAN BERSAMA", Abbreviation: "PERATURAN BERSAMA", Status: "master"},
		{ID: 67, Code: "2:67", ParentID: ptr(2), Name: "PERATURAN DESA", Abbreviation: "PERATURAN DESA", Status: "master"},
		{ID: 68, Code: "2:68", ParentID: ptr(2), Name: "KEPUTUSAN GUBERNUR", Abbreviation: "KEPUTUSAN GUBERNUR", Status: "master"},
		{ID: 69, Code: "2:69", ParentID: ptr(2), Name: "KEPUTUSAN BUPATI", Abbreviation: "KEPUTUSAN BUPATI", Status: "master"},
		{ID: 70, Code: "2:70", ParentID: ptr(2), Name: "KEPUTUSAN WALIKOTA", Abbreviation: "KEPUTUSAN WALIKOTA", Status: "master"},
		{ID: 71, Code: "2:71", ParentID: ptr(2), Name: "KEPUTUSAN DPRD", Abbreviation: "KEPUTUSAN DPRD", Status: "master"},
		{ID: 72, Code: "2:72", ParentID: ptr(2), Name: "INSTRUKSI GUBERNUR", Abbreviation: "INSTRUKSI GUBERNUR", Status: "master"},
		{ID: 73, Code: "2:73", ParentID: ptr(2), Name: "INSTRUKSI BUPATI", Abbreviation: "INSTRUKSI BUPATI", Status: "master"},
		{ID: 74, Code: "2:74", ParentID: ptr(2), Name: "INSTRUKSI WALIKOTA", Abbreviation: "INSTRUKSI WALIKOTA", Status: "master"},
		{ID: 75, Code: "2:75", ParentID: ptr(2), Name: "SURAT EDARAN PEMERINTAH DAERAH", Abbreviation: "SURAT EDARAN PEMERINTAH DAERAH", Status: "master"},
		{ID: 76, Code: "3:76", ParentID: ptr(3), Name: "STAATSBLAD", Abbreviation: "STAATSBLAD", Status: "master"},
		{ID: 77, Code: "4:77", ParentID: ptr(4), Name: "BUKU HUKUM", Abbreviation: "BUKU HUKUM", Status: "master"},
		{ID: 79, Code: "4:79", ParentID: ptr(4), Name: "NASKAH AKADEMIK", Abbreviation: "NASKAH AKADEMIK", Status: "master"},
		{ID: 80, Code: "4:80", ParentID: ptr(4), Name: "PENELITIAN HUKUM DAN HAM", Abbreviation: "PENELITIAN HUKUM DAN HAM", Status: "master"},
		{ID: 81, Code: "4:81", ParentID: ptr(4), Name: "PENGKAJIAN HUKUM", Abbreviation: "PENGKAJIAN HUKUM", Status: "master"},
		{ID: 82, Code: "4:82", ParentID: ptr(4), Name: "PENGKAJIAN KONSTITUSI", Abbreviation: "PENGKAJIAN KONSTITUSI", Status: "master"},
		{ID: 83, Code: "4:83", ParentID: ptr(4), Name: "PENULISAN KARYA ILMIAH", Abbreviation: "PENULISAN KARYA ILMIAH", Status: "master"},
		{ID: 84, Code: "4:84", ParentID: ptr(4), Name: "KOMPENDIUM HUKUM", Abbreviation: "KOMPENDIUM HUKUM", Status: "master"},
		{ID: 85, Code: "4:85", ParentID: ptr(4), Name: "ANALISIS DAN EVALUASI", Abbreviation: "ANALISIS DAN EVALUASI", Status: "master"},
		{ID: 86, Code: "5:86", ParentID: ptr(5), Name: "MAJALAH HUKUM NASIONAL", Abbreviation: "MAJALAH HUKUM NASIONAL", Status: "master"},
		{ID: 87, Code: "5:87", ParentID: ptr(5), Name: "MAJALAH HUKUM", Abbreviation: "MAJALAH HUKUM", Status: "master"},
		{ID: 88, Code: "5:88", ParentID: ptr(5), Name: "WARTA BPHN", Abbreviation: "WARTA BPHN", Status: "master"},
		{ID: 89, Code: "5:89", ParentID: ptr(5), Name: "KLIPING MAJALAH KORAN", Abbreviation: "KLIPING MAJALAH KORAN", Status: "master"},
		{ID: 90, Code: "5:90", ParentID: ptr(5), Name: "JURNAL HUKUM", Abbreviation: "JURNAL HUKUM", Status: "master"},
		{ID: 91, Code: "6:91", ParentID: ptr(6), Name: "YURISPRUDENSI", Abbreviation: "YURISPRUDENSI", Status: "master"},
		{ID: 92, Code: "6:92", ParentID: ptr(6), Name: "PUTUSAN MAHKAMAH AGUNG", Abbreviation: "PUTUSAN MAHKAMAH AGUNG", Status: "master"},
		{ID: 93, Code: "6:93", ParentID: ptr(6), Name: "PUTUSAN MAHKAMAH KONSTITUSI", Abbreviation: "PUTUSAN MAHKAMAH KONSTITUSI", Status: "master"},
		{ID: 94, Code: "4:94", ParentID: ptr(4), Name: "RANCANGAN", Abbreviation: "RANCANGAN", Status: "master"},
		{ID: 95, Code: "4:94:95", ParentID: ptr(94), Name: "RANCANGAN PERATURAN DAERAH", Abbreviation: "RANCANGAN PERATURAN DAERAH", Status: "master"},
		{ID: 96, Code: "4:94:96", ParentID: ptr(94), Name: "RANCANGAN PERATURAN DAERAH PROVINSI", Abbreviation: "RANCANGAN PERATURAN DAERAH PROVINSI", Status: "master"},
		{ID: 97, Code: "4:94:97", ParentID: ptr(94), Name: "RANCANGAN PERATURAN DAERAH KABUPATEN", Abbreviation: "RANCANGAN PERATURAN DAERAH KABUPATEN", Status: "master"},
		{ID: 98, Code: "4:94:98", ParentID: ptr(94), Name: "RANCANGAN PERATURAN DAERAH KOTA", Abbreviation: "RANCANGAN PERATURAN DAERAH KOTA", Status: "master"},
		{ID: 99, Code: "4:94:99", ParentID: ptr(94), Name: "RANCANGAN PERATURAN GUBERNUR", Abbreviation: "RANCANGAN PERATURAN GUBERNUR", Status: "master"},
		{ID: 100, Code: "4:94:100", ParentID: ptr(94), Name: "RANCANGAN PERATURAN BUPATI", Abbreviation: "RANCANGAN PERATURAN BUPATI", Status: "master"},
		{ID: 101, Code: "4:94:101", ParentID: ptr(94), Name: "RANCANGAN PERATURAN WALIKOTA", Abbreviation: "RANCANGAN PERATURAN WALIKOTA", Status: "master"},
		{ID: 102, Code: "102", Name: "PERJANJIAN KERJA SAMA", Abbreviation: "PERJANJIAN KERJA SAMA", Status: "master"},
		{ID: 103, Code: "102:103", ParentID: ptr(102), Name: "MEMORANDUM OF UNDERSTANDING", Abbreviation: "MEMORANDUM OF UNDERSTANDING", Status: "master"},
		{ID: 104, Code: "102:104", ParentID: ptr(102), Name: "PERJANJIAN KERJA SAMA", Abbreviation: "PERJANJIAN KERJA SAMA", Status: "master"},
		{ID: 105, Code: "5:105", ParentID: ptr(5), Name: "ARTIKEL", Abbreviation: "ARTIKEL", Status: "master"},
		{ID: 163, Code: "1:20:163", ParentID: ptr(20), Name: "INSTRUKSI LEMBAGA PEMERINTAH NON KEMENTERIAN", Abbreviation: "INSTRUKSI LEMBAGA PEMERINTAH NON KEMENTERIAN", Status: "master"},
		{ID: 213, Code: "5:213", ParentID: ptr(5), Name: "BULETIN", Abbreviation: "BULETIN", Status: "master"},
		{ID: 215, Code: "5:215", ParentID: ptr(5), Name: "SEMINAR", Abbreviation: "SEMINAR", Status: "master"},
		{ID: 217, Code: "5:217", ParentID: ptr(5), Name: "LOKAKARYA", Abbreviation: "LOKAKARYA", Status: "master"},
		{ID: 220, Code: "5:220", ParentID: ptr(5), Name: "WARTA", Abbreviation: "WARTA", Status: "master"},
		{ID: 446, Code: "2:446", ParentID: ptr(2), Name: "PERATURAN REKTOR", Abbreviation: "PERATURAN REKTOR", Status: "master"},
		{ID: 492, Code: "3:492", ParentID: ptr(3), Name: "OSAMU SEIREI", Abbreviation: "OSAMU SEIREI", Status: "master"},
		{ID: 493, Code: "3:493", ParentID: ptr(3), Name: "OSAMU KANREI", Abbreviation: "OSAMU KANREI", Status: "master"},
		{ID: 494, Code: "3:494", ParentID: ptr(3), Name: "INDONESIAN LAW JOURNAL", Abbreviation: "INDONESIAN LAW JOURNAL", Status: "master"},
		{ID: 624, Code: "4:624", ParentID: ptr(4), Name: "PENELITIAN HUKUM", Abbreviation: "PENELITIAN HUKUM", Status: "master"},
		{ID: 682, Code: "4:94:682", ParentID: ptr(94), Name: "RANCANGAN PERATURAN MENTERI", Abbreviation: "RANCANGAN PERATURAN MENTERI", Status: "master"},
		{ID: 683, Code: "4:94:683", ParentID: ptr(94), Name: "RANCANGAN PERATURAN BADAN", Abbreviation: "RANCANGAN PERATURAN BADAN", Status: "master"},
		{ID: 684, Code: "4:94:684", ParentID: ptr(94), Name: "RANCANGAN PERATURAN KEPALA", Abbreviation: "RANCANGAN PERATURAN KEPALA", Status: "master"},
		{ID: 685, Code: "1:19:685", ParentID: ptr(19), Name: "SURAT EDARAN LEMBAGA NEGARA", Abbreviation: "SURAT EDARAN LEMBAGA NEGARA", Status: "master"},
		{ID: 686, Code: "1:20:686", ParentID: ptr(20), Name: "SURAT EDARAN LEMBAGA PEMERINTAH NON KEMENTERIAN", Abbreviation: "SURAT EDARAN LEMBAGA PEMERINTAH NON KEMENTERIAN", Status: "master"},
		{ID: 687, Code: "1:21:687", ParentID: ptr(21), Name: "SURAT EDARAN LEMBAGA NON STRUKTURAL", Abbreviation: "SURAT EDARAN LEMBAGA NON STRUKTURAL", Status: "master"},
		{ID: 688, Code: "4:688", ParentID: ptr(4), Name: "RISALAH SIDANG", Abbreviation: "RISALAH SIDANG", Status: "master"},
		{ID: 696, Code: "2:696", ParentID: ptr(2), Name: "KEPUTUSAN PIMPINAN DPRD", Abbreviation: "KEPUTUSAN PIMPINAN DPRD", Status: "master"},
		{ID: 720, Code: "4:720", ParentID: ptr(4), Name: "RISALAH DPRD", Abbreviation: "RISALAH DPRD", Status: "master"},
		{ID: 763, Code: "2:763", ParentID: ptr(2), Name: "PERJANJIAN KERJA SAMA", Abbreviation: "PERJANJIAN KERJA SAMA", Status: "master"},
		{ID: 787, Code: "1:20:787", ParentID: ptr(20), Name: "PERATURAN KETUA", Abbreviation: "PERATURAN KETUA", Status: "master"},
		{ID: 794, Code: "2:794", ParentID: ptr(2), Name: "KEPUTUSAN REKTOR", Abbreviation: "KEPUTUSAN REKTOR", Status: "master"},
		{ID: 800, Code: "2:800", ParentID: ptr(2), Name: "KEPUTUSAN DEKAN", Abbreviation: "KEPUTUSAN DEKAN", Status: "master"},
		{ID: 804, Code: "2:804", ParentID: ptr(2), Name: "SURAT EDARAN KEPALA DESA", Abbreviation: "SURAT EDARAN KEPALA DESA", Status: "master"},
		{ID: 808, Code: "1:21:808", ParentID: ptr(21), Name: "PERATURAN KETUA", Abbreviation: "PERATURAN KETUA", Status: "master"},
		{ID: 809, Code: "1:21:809", ParentID: ptr(21), Name: "KEPUTUSAN KETUA", Abbreviation: "KEPUTUSAN KETUA", Status: "master"},
		{ID: 810, Code: "1:21:810", ParentID: ptr(21), Name: "PERATURAN ESELON I", Abbreviation: "PERATURAN ESELON I", Status: "master"},
		{ID: 815, Code: "2:815", ParentID: ptr(2), Name: "SURAT KEPUTUSAN DPRD KABUPATEN", Abbreviation: "SURAT KEPUTUSAN DPRD KABUPATEN", Status: "master"},
		{ID: 816, Code: "2:816", ParentID: ptr(2), Name: "KEPUTUSAN BERSAMA DPRD", Abbreviation: "KEPUTUSAN BERSAMA DPRD", Status: "master"},
		{ID: 817, Code: "2:817", ParentID: ptr(2), Name: "SURAT KEPUTUSAN", Abbreviation: "SURAT KEPUTUSAN", Status: "master"},
		{ID: 822, Code: "1:18:822", ParentID: ptr(18), Name: "PERATURAN ESELON II", Abbreviation: "PERATURAN ESELON II", Status: "master"},
		{ID: 823, Code: "1:18:823", ParentID: ptr(18), Name: "KEPUTUSAN ESELON II", Abbreviation: "KEPUTUSAN ESELON II", Status: "master"},
		{ID: 826, Code: "2:826", ParentID: ptr(2), Name: "PERATURAN KEPALA DESA", Abbreviation: "PERATURAN KEPALA DESA", Status: "master"},
		{ID: 831, Code: "4:831", ParentID: ptr(4), Name: "HIMPUNAN", Abbreviation: "HIMPUNAN", Status: "master"},
		{ID: 833, Code: "2:833", ParentID: ptr(2), Name: "KESEPAKATAN BERSAMA BUPATI", Abbreviation: "KESEPAKATAN BERSAMA BUPATI", Status: "master"},
		{ID: 834, Code: "2:834", ParentID: ptr(2), Name: "SURAT PERNYATAAN BUPATI", Abbreviation: "SURAT PERNYATAAN BUPATI", Status: "master"},
		{ID: 841, Code: "1:20:841", ParentID: ptr(20), Name: "PERATURAN DEWAN", Abbreviation: "PERATURAN DEWAN", Status: "master"},
		{ID: 842, Code: "1:20:842", ParentID: ptr(20), Name: "KEPUTUSAN DEWAN", Abbreviation: "KEPUTUSAN DEWAN", Status: "master"},
		{ID: 846, Code: "1:846", ParentID: ptr(1), Name: "JUKLAK/JUKNIS", Abbreviation: "JUKLAK/JUKNIS", Status: "master"},
		{ID: 867, Code: "1:20:867", ParentID: ptr(20), Name: "PERATURAN ESELON 1", Abbreviation: "PERATURAN ESELON 1", Status: "master"},
		{ID: 868, Code: "1:20:868", ParentID: ptr(20), Name: "KEPUTUSAN ESELON 1", Abbreviation: "KEPUTUSAN ESELON 1", Status: "master"},
		{ID: 888, Code: "4:888", ParentID: ptr(4), Name: "REFERENSI", Abbreviation: "REFERENSI", Status: "master"},
		{ID: 889, Code: "4:889", ParentID: ptr(4), Name: "HIMPUNAN PERATURAN", Abbreviation: "HIMPUNAN PERATURAN", Status: "master"},
		{ID: 890, Code: "4:890", ParentID: ptr(4), Name: "DOKUMEN PEMBANGUNAN HUKUM NASIONAL", Abbreviation: "DOKUMEN PEMBANGUNAN HUKUM NASIONAL", Status: "master"},
		{ID: 891, Code: "4:891", ParentID: ptr(4), Name: "KOLEKSI LANGKA", Abbreviation: "KOLEKSI LANGKA", Status: "master"},
		{ID: 892, Code: "3:892", ParentID: ptr(3), Name: "STATUTEN", Abbreviation: "STATUTEN", Status: "master"},
		{ID: 893, Code: "5:893", ParentID: ptr(5), Name: "KONVENSI", Abbreviation: "KONVENSI", Status: "master"},
		{ID: 894, Code: "5:894", ParentID: ptr(5), Name: "STATUTA", Abbreviation: "STATUTA", Status: "master"},
		{ID: 895, Code: "5:895", ParentID: ptr(5), Name: "PROTOKOL", Abbreviation: "PROTOKOL", Status: "master"},
		{ID: 896, Code: "5:896", ParentID: ptr(5), Name: "HUKUM TIDAK TERTULIS", Abbreviation: "HUKUM TIDAK TERTULIS", Status: "master"},
		{ID: 897, Code: "5:897", ParentID: ptr(5), Name: "KOVENAN", Abbreviation: "KOVENAN", Status: "master"},
		{ID: 898, Code: "5:898", ParentID: ptr(5), Name: "DEKLARASI", Abbreviation: "DEKLARASI", Status: "master"},
		{ID: 899, Code: "5:899", ParentID: ptr(5), Name: "AGREEMENT", Abbreviation: "AGREEMENT", Status: "master"},
		{ID: 900, Code: "5:900", ParentID: ptr(5), Name: "TREATY", Abbreviation: "TREATY", Status: "master"},
		{ID: 911, Code: "1:21:911", ParentID: ptr(21), Name: "PERATURAN KOMISI", Abbreviation: "PERATURAN KOMISI", Status: "master"},
		{ID: 912, Code: "1:21:912", ParentID: ptr(21), Name: "PERATURAN SEKRETARIS JENDERAL", Abbreviation: "PERATURAN SEKRETARIS JENDERAL", Status: "master"},
		{ID: 932, Code: "1:20:932", ParentID: ptr(20), Name: "PERATURAN PANGLIMA", Abbreviation: "PERATURAN PANGLIMA", Status: "master"},
		{ID: 961, Code: "1:20:961", ParentID: ptr(20), Name: "PERATURAN KAPOLRI", Abbreviation: "PERATURAN KAPOLRI", Status: "master"},
		{ID: 962, Code: "1:20:962", ParentID: ptr(20), Name: "PERATURAN KEPOLISIAN", Abbreviation: "PERATURAN KEPOLISIAN", Status: "master"},
		{ID: 973, Code: "2:973", ParentID: ptr(2), Name: "KEPUTUSAN BADAN MUSYAWARAH DPRD", Abbreviation: "KEPUTUSAN BADAN MUSYAWARAH DPRD", Status: "master"},
		{ID: 986, Code: "1:986", ParentID: ptr(1), Name: "KEPUTUSAN PIMPINAN DPRD", Abbreviation: "KEPUTUSAN PIMPINAN DPRD", Status: "master"},
		{ID: 1011, Code: "1:21:1011", ParentID: ptr(21), Name: "INSTRUKSI KETUA KOMISI", Abbreviation: "INSTRUKSI KETUA KOMISI", Status: "master"},
		{ID: 1012, Code: "6:1012", ParentID: ptr(6), Name: "PUTUSAN KOMISI INFORMASI PUSAT", Abbreviation: "PUTUSAN KOMISI INFORMASI PUSAT", Status: "master"},
		{ID: 1013, Code: "4:1013", ParentID: ptr(4), Name: "BERITA ACARA", Abbreviation: "BERITA ACARA", Status: "master"},
		{ID: 1014, Code: "4:1014", ParentID: ptr(4), Name: "LAPORAN KEGIATAN", Abbreviation: "LAPORAN KEGIATAN", Status: "master"},
		{ID: 1027, Code: "2:1027", ParentID: ptr(2), Name: "KEPUTUSAN KEPALA DESA", Abbreviation: "KEPUTUSAN KEPALA DESA", Status: "master"},
		{ID: 1031, Code: "4:94:1031", ParentID: ptr(94), Name: "RANCANGAN DPRD", Abbreviation: "RANCANGAN DPRD", Status: "master"},
		{ID: 1033, Code: "2:1033", ParentID: ptr(2), Name: "KEPUTUSAN SEKRETARIS DPRD", Abbreviation: "KEPUTUSAN SEKRETARIS DPRD", Status: "master"},
		{ID: 1035, Code: "4:1035", ParentID: ptr(4), Name: "KARYA TULIS", Abbreviation: "KARYA TULIS", Status: "master"},
		{ID: 1102, Code: "1102", Name: "DOKUMEN HUKUM PERGURUAN TINGGI", Abbreviation: "DOKUMEN HUKUM PERGURUAN TINGGI", Status: "master"},
		{ID: 1103, Code: "1102:1103", ParentID: ptr(1102), Name: "PERATURAN PERGURUAN TINGGI", Abbreviation: "PERATURAN PERGURUAN TINGGI", Status: "master"},
		{ID: 1104, Code: "1102:1104", ParentID: ptr(1102), Name: "KEPUTUSAN PERGURUAN TINGGI", Abbreviation: "KEPUTUSAN PERGURUAN TINGGI", Status: "master"},
		{ID: 1105, Code: "1102:1105", ParentID: ptr(1102), Name: "SURAT EDARAN PERGURUAN TINGGI", Abbreviation: "SURAT EDARAN PERGURUAN TINGGI", Status: "master"},
		{ID: 1106, Code: "1:19:1106", ParentID: ptr(19), Name: "INSTRUKSI LEMBAGA NEGARA", Abbreviation: "INSTRUKSI LEMBAGA NEGARA", Status: "master"},
		{ID: 1107, Code: "1:21:1107", ParentID: ptr(21), Name: "INSTRUKSI LEMBAGA NON STRUKTURAL", Abbreviation: "INSTRUKSI LEMBAGA NON STRUKTURAL", Status: "master"},
		{ID: 1108, Code: "1102:1108", ParentID: ptr(1102), Name: "INSTRUKSI PERGURUAN TINGGI", Abbreviation: "INSTRUKSI PERGURUAN TINGGI", Status: "master"},
		{ID: 1109, Code: "1109", Name: "INSTRUMEN INTERNASIONAL", Abbreviation: "INSTRUMEN INTERNASIONAL", Status: "master"},
		{ID: 1110, Code: "1109:1110", ParentID: ptr(1109), Name: "CONVENTION", Abbreviation: "CONVENTION", Status: "master"},
		{ID: 1111, Code: "1109:1111", ParentID: ptr(1109), Name: "TREATY", Abbreviation: "TREATY", Status: "master"},
		{ID: 1112, Code: "1109:1112", ParentID: ptr(1109), Name: "DECLARATION", Abbreviation: "DECLARATION", Status: "master"},
		{ID: 1113, Code: "1109:1113", ParentID: ptr(1109), Name: "PROTOCOL", Abbreviation: "PROTOCOL", Status: "master"},
		{ID: 1114, Code: "1109:1114", ParentID: ptr(1109), Name: "COVENANT", Abbreviation: "COVENANT", Status: "master"},
		{ID: 1115, Code: "1109:1115", ParentID: ptr(1109), Name: "AGREEMENT", Abbreviation: "AGREEMENT", Status: "master"},
		{ID: 1116, Code: "1109:1116", ParentID: ptr(1109), Name: "RESOLUTION", Abbreviation: "RESOLUTION", Status: "master"},
		{ID: 1147, Code: "1102:1147", ParentID: ptr(1102), Name: "PERJANJIAN KERJA SAMA PERGURUAN TINGGI", Abbreviation: "PERJANJIAN KERJA SAMA PERGURUAN TINGGI", Status: "master"},
		{ID: 1294, Code: "1294", Name: "PERATURAN SEKJEN DPR", Abbreviation: "PERATURAN SEKJEN DPR", Status: "master"},
		{ID: 1363, Code: "3:1363", ParentID: ptr(3), Name: "ZYOOREI", Abbreviation: "ZYOOREI", Status: "master"},
		{ID: 1364, Code: "3:1364", ParentID: ptr(3), Name: "SYUUREI", Abbreviation: "SYUUREI", Status: "master"},
		{ID: 1365, Code: "3:1365", ParentID: ptr(3), Name: "MAKLOEMAT GUNSEIKAN", Abbreviation: "MAKLOEMAT GUNSEIKAN", Status: "master"},
		{ID: 1366, Code: "3:1366", ParentID: ptr(3), Name: "OSAMU GUNREI", Abbreviation: "OSAMU GUNREI", Status: "master"},
	}
}

func InternalProgramType() Entry {
	parent := int64(4)
	return Entry{ID: InternalProgramTypeID, Code: "4:2000", ParentID: &parent, Name: "PROGRAM PENYUSUNAN PUU", Abbreviation: "PROGRAM PENYUSUNAN PUU", Status: "master"}
}

func IsFeedTypeID(id int64) bool {
	_, ok := catalogIDSet[id]
	return ok
}

func IsFeedTypeName(name string) bool {
	_, ok := catalogNormNameSet[strings.ToUpper(strings.TrimSpace(name))]
	return ok
}

func PublicCodeForRoot(rootID int64) int16 {
	if code, ok := publicCodeByRoot[rootID]; ok {
		return code
	}
	return 1
}

func RootsForPublicCode(code int16) []int64 {
	return slices.Clone(rootsByPublicCode[code])
}
