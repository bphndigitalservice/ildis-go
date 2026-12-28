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

var aliases = map[string]string{
	"PERATURAN MENTERI":            "PERATURAN KEMENTERIAN",
	"KEPUTUSAN MENTERI":            "KEPUTUSAN KEMENTERIAN",
	"INSTRUKSI MENTERI":            "INSTRUKSI KEMENTERIAN",
	"PERATURAN BERSAMA MENTERI":    "PERATURAN BERSAMA",
	"KEPUTUSAN BERSAMA MENTERI":    "KEPUTUSAN BERSAMA",
	"INSTRUKSI BERSAMA MENTERI":    "INSTRUKSI BERSAMA",
	"PERJANJIAN KERJASAMA":         "PERJANJIAN KERJA SAMA",
	"PERJANJIAN":                   "PERJANJIAN KERJA SAMA",
	"NASKAH AKADEMIK KEMENKUM":     "NASKAH AKADEMIK",
	"NASKAH AKADEMIK KEMENKUMHAM":  "NASKAH AKADEMIK",
	"PERATURAN KOLONIAL":           "PERATURAN PERUNDANG-UNDANGAN TINGKAT KOLONIAL",
	"ARTIKEL/MAJALAH HUKUM":        "ARTIKEL HUKUM",
	"PUTUSAN":                      "PUTUSAN / YURISPRUDENSI",
	"PERATURAN PERUNDANG-UNDANGAN": "PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT",
	"ARTIKEL ILMIAH":               "ARTIKEL",
	"RISALAH RAPAT":                "RISALAH SIDANG",
	"RISALAH PEMBAHASAN":           "RISALAH SIDANG",
	"KEPUTUSAN SETINGKAT ESELON 1": "KEPUTUSAN ESELON 1",
	"PERATURAN BADAN":              "PERATURAN LEMBAGA",
}

func MapType(old LegacyType) int64 {
	name := normalize(old.Name)
	parent := normalize(old.ParentName)
	root := normalize(old.RootName)

	if old.ID == InternalProgramTypeID || name == "PROGRAM PENYUSUNAN PUU" {
		return InternalProgramTypeID
	}

	if mapped := mapTreeName(name); mapped != name {
		if _, ok := uniqueName(name); !ok {
			name = mapped
		}
	}

	if id, ok := matchNameParent(name, parent, root); ok {
		return id
	}
	if alias, ok := resolveAlias(name, parent, root); ok {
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
	value = strings.ToUpper(strings.TrimSpace(value))
	return strings.ReplaceAll(value, "–", "-")
}

func resolveAlias(name, parent, root string) (string, bool) {
	switch name {
	case "ARTIKEL HUKUM":
		if isArtikelLeaf(parent, root) {
			return "ARTIKEL", true
		}
	case "KONVENSI":
		if isInternational(parent, root) {
			return "CONVENTION", true
		}
	case "INSTRUKSI":
		if mapTreeName(parent) == "LEMBAGA PEMERINTAH NON KEMENTERIAN" {
			return "INSTRUKSI LEMBAGA PEMERINTAH NON KEMENTERIAN", true
		}
	case "SURAT EDARAN":
		return suratEdaranAlias(parent), true
	case "PENELITIAN HUKUM":
		if _, ok := uniqueName("PENELITIAN HUKUM"); ok {
			return "PENELITIAN HUKUM", true
		}
		return "PENELITIAN HUKUM DAN HAM", true
	}
	alias, ok := aliases[name]
	return alias, ok
}

func matchNameParent(name, parent, root string) (int64, bool) {
	name = collapseName(name, parent)
	mappedParent := mapTreeName(parent)
	mappedRoot := mapTreeName(root)

	if id, ok := matchPerjanjian(name, mappedParent, mappedRoot); ok {
		return id, true
	}

	var parentHits, rootHits []Entry
	for _, entry := range Catalog() {
		if normalize(entry.Name) != name {
			continue
		}
		if entry.ParentID == nil && parent != "" && parent != name {
			continue
		}
		parentName := catalogParentName(entry)
		rootName := catalogRootName(entry)
		if parentMatches(parentName, parent, mappedParent, mappedRoot) {
			parentHits = append(parentHits, entry)
			continue
		}
		if rootMatches(rootName, parentName, root, mappedRoot) {
			rootHits = append(rootHits, entry)
		}
	}
	if id, ok := pickMatch(parentHits, mappedParent, mappedRoot); ok {
		return id, true
	}
	return pickMatch(rootHits, mappedParent, mappedRoot)
}

func collapseName(name, parent string) string {
	if name != "KEPUTUSAN" {
		return name
	}
	switch mapTreeName(parent) {
	case "LEMBAGA NEGARA":
		return "KEPUTUSAN LEMBAGA NEGARA"
	case "LEMBAGA PEMERINTAH NON KEMENTERIAN":
		return "KEPUTUSAN LEMBAGA PEMERINTAH NON KEMENTERIAN"
	case "LEMBAGA NON STRUKTURAL":
		return "KEPUTUSAN LEMBAGA NON STRUKTURAL"
	default:
		return name
	}
}

func matchPerjanjian(name, mappedParent, mappedRoot string) (int64, bool) {
	if name != "PERJANJIAN KERJA SAMA" {
		return 0, false
	}
	if mappedParent == "PERJANJIAN KERJA SAMA" || mappedRoot == "PERJANJIAN KERJA SAMA" {
		return 104, true
	}
	if mappedParent == "PERATURAN PERUNDANG-UNDANGAN TINGKAT DAERAH" || mappedRoot == "PERATURAN PERUNDANG-UNDANGAN TINGKAT DAERAH" {
		return 763, true
	}
	if mappedParent == "DOKUMEN HUKUM PERGURUAN TINGGI" || mappedRoot == "DOKUMEN HUKUM PERGURUAN TINGGI" {
		return 1147, true
	}
	if mappedParent == "PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT" || mappedRoot == "PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT" {
		return 104, true
	}
	return 0, false
}

func parentMatches(parentName, parent, mappedParent, mappedRoot string) bool {
	if mappedParent == "" && parent == "" {
		return false
	}
	if parentName == mappedParent || parentName == parent {
		return true
	}
	if mappedParent == "" || mappedParent == mappedRoot {
		if mappedRoot != "" && parentName == mappedRoot {
			return true
		}
	}
	return false
}

func rootMatches(rootName, parentName, root, mappedRoot string) bool {
	if mappedRoot == "" && root == "" {
		return false
	}
	return rootName == mappedRoot || rootName == root || parentName == mappedRoot
}

func pickMatch(hits []Entry, mappedParent, mappedRoot string) (int64, bool) {
	if len(hits) == 1 {
		return hits[0].ID, true
	}
	if len(hits) < 2 {
		return 0, false
	}
	if mappedParent == "PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT" || mappedRoot == "PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT" {
		for _, hit := range hits {
			if catalogParentName(hit) == "KEMENTERIAN" {
				return hit.ID, true
			}
		}
	}
	return 0, false
}

func uniqueName(name string) (int64, bool) {
	var found int64
	count := 0
	for _, entry := range Catalog() {
		if normalize(entry.Name) == name {
			count++
			found = entry.ID
		}
	}
	if count == 1 {
		return found, true
	}
	return 0, false
}

func parentFallback(parent, root string) (int64, bool) {
	if parent != "" {
		if id, ok := uniqueName(parent); ok {
			return id, true
		}
		if mapped := mapTreeName(parent); mapped != parent {
			if id, ok := uniqueName(mapped); ok {
				return id, true
			}
			if id, ok := matchNameParent(mapped, root, root); ok {
				return id, true
			}
		}
	}
	if root != "" {
		if id, ok := uniqueName(root); ok {
			return id, true
		}
		if mapped := mapTreeName(root); mapped != root {
			if id, ok := uniqueName(mapped); ok {
				return id, true
			}
		}
	}
	return 0, false
}

func fallbackRoot(root string) int64 {
	switch mapTreeName(root) {
	case "MONOGRAFI HUKUM":
		return 4
	case "ARTIKEL HUKUM":
		return 5
	case "PUTUSAN / YURISPRUDENSI":
		return 6
	default:
		return 1
	}
}

func mapTreeName(name string) string {
	switch name {
	case "PERATURAN LEMBAGA NEGARA":
		return "LEMBAGA NEGARA"
	case "PERATURAN LEMBAGA PEMERINTAH NON KEMENTERIAN":
		return "LEMBAGA PEMERINTAH NON KEMENTERIAN"
	case "PERATURAN LEMBAGA NON STRUKTURAL":
		return "LEMBAGA NON STRUKTURAL"
	case "PERATURAN KEMENTERIAN":
		return "KEMENTERIAN"
	case "ARTIKEL/MAJALAH HUKUM":
		return "ARTIKEL HUKUM"
	case "PUTUSAN":
		return "PUTUSAN / YURISPRUDENSI"
	case "PERATURAN PERUNDANG-UNDANGAN":
		return "PERATURAN PERUNDANG-UNDANGAN TINGKAT PUSAT"
	case "PERATURAN KOLONIAL":
		return "PERATURAN PERUNDANG-UNDANGAN TINGKAT KOLONIAL"
	case "RANCANGAN PERATURAN PERUNDANG-UNDANGAN":
		return "RANCANGAN"
	case "INSTRUMEN HUKUM INTERNASIONAL":
		return "INSTRUMEN INTERNASIONAL"
	default:
		return name
	}
}

func suratEdaranAlias(parent string) string {
	switch mapTreeName(parent) {
	case "KEMENTERIAN":
		return "SURAT EDARAN KEMENTERIAN"
	case "LEMBAGA NEGARA":
		return "SURAT EDARAN LEMBAGA NEGARA"
	case "LEMBAGA PEMERINTAH NON KEMENTERIAN":
		return "SURAT EDARAN LEMBAGA PEMERINTAH NON KEMENTERIAN"
	case "LEMBAGA NON STRUKTURAL":
		return "SURAT EDARAN LEMBAGA NON STRUKTURAL"
	case "PERATURAN PERUNDANG-UNDANGAN TINGKAT DAERAH":
		return "SURAT EDARAN PEMERINTAH DAERAH"
	case "DOKUMEN HUKUM PERGURUAN TINGGI":
		return "SURAT EDARAN PERGURUAN TINGGI"
	default:
		return "SURAT EDARAN KEMENTERIAN"
	}
}

func isArtikelLeaf(parent, root string) bool {
	mappedParent := mapTreeName(parent)
	mappedRoot := mapTreeName(root)
	return mappedParent == "ARTIKEL HUKUM" || mappedRoot == "ARTIKEL HUKUM"
}

func isInternational(parent, root string) bool {
	mappedParent := mapTreeName(parent)
	mappedRoot := mapTreeName(root)
	return mappedParent == "INSTRUMEN INTERNASIONAL" || mappedRoot == "INSTRUMEN INTERNASIONAL"
}

func catalogParentName(entry Entry) string {
	if entry.ParentID == nil {
		return ""
	}
	parent, ok := catalogByID(*entry.ParentID)
	if !ok {
		return ""
	}
	return normalize(parent.Name)
}

func catalogRootName(entry Entry) string {
	current := entry
	for current.ParentID != nil {
		parent, ok := catalogByID(*current.ParentID)
		if !ok {
			break
		}
		current = parent
	}
	return normalize(current.Name)
}

func catalogByID(id int64) (Entry, bool) {
	for _, entry := range Catalog() {
		if entry.ID == id {
			return entry, true
		}
	}
	return Entry{}, false
}
