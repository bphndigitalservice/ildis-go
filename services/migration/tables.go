package migration

import (
	"fmt"
	"strings"
	"time"
)

type RowMap map[string]any

type TransformContext struct {
	UserIDs             map[int64]bool
	DocumentIDs         map[int64]bool
	DocumentTypeIDs     map[int64]bool
	LanguageByName      map[string]int64
	LegalFieldByName    map[string]int64
	PublisherByName     map[string]int64
	LegalStatusByName   map[string]int64
	AffairByName        map[string]int64
	InitiatorByName     map[string]int64
	ClassificationByName map[string]int64
	MaterialByName      map[string]int64
	FrequencyByName     map[string]int64
	RegionIDs           map[int64]bool
	RoleIDByName        map[string]int64
	PermissionIDByName  map[string]int64
	Warnings            *[]string
}

func (tc *TransformContext) Warn(format string, args ...any) {
	if tc != nil && tc.Warnings != nil {
		*tc.Warnings = append(*tc.Warnings, fmt.Sprintf(format, args...))
	}
}

func (tc *TransformContext) ValidUserID(v any) *int64 {
	id := NullableInt64(v)
	if id == nil || *id <= 0 {
		return nil
	}
	if len(tc.UserIDs) > 0 && !tc.UserIDs[*id] {
		return nil
	}
	return id
}

func (tc *TransformContext) LookupName(m map[string]int64, v any) *int64 {
	s := strings.ToLower(strings.TrimSpace(StringValue(v)))
	if s == "" || s == "-" {
		return nil
	}
	if id, ok := m[s]; ok {
		return &id
	}
	return nil
}

type TableSpec struct {
	Name         string
	SourceTable  string
	SourceQuery  string
	TargetTable  string
	Columns      []string
	ConflictCols []string
	SequenceCol  string
	Transform    func(row RowMap, tc *TransformContext) ([]any, bool)
}

func AllTableSpecs() []TableSpec {
	now := func(v any) time.Time {
		if ts := ParseTimestamp(v); ts != nil {
			return *ts
		}
		return time.Now().UTC()
	}

	return []TableSpec{
		// 1. Auth & RBAC
		{
			Name:         "users",
			SourceTable:  "user",
			TargetTable:  "users",
			Columns:      []string{"id", "username", "name", "email", "password", "status", "suspended_until", "avatar_path", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				username := strings.TrimSpace(StringValue(r["username"]))
				if id == nil || username == "" {
					return nil, false
				}
				status := int16(10)
				if st := NullableInt16(r["status"]); st != nil {
					status = *st
				}
				return []any{
					*id,
					username,
					username,
					NullableString(r["email"]),
					NormalizeBcryptHash(StringValue(r["password_hash"])),
					status,
					ParseTimestamp(r["suspended_until"]),
					RelativeKey("uploads/backend", StringValue(r["picture"])),
					now(r["created_at"]),
					now(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "roles",
			SourceTable:  "auth_item",
			SourceQuery:  "SELECT * FROM auth_item WHERE type = 1",
			TargetTable:  "roles",
			Columns:      []string{"name", "description", "created_at", "updated_at"},
			ConflictCols: []string{"name"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				name := strings.TrimSpace(StringValue(r["name"]))
				if name == "" {
					return nil, false
				}
				return []any{name, NullableString(r["description"]), now(r["created_at"]), now(r["updated_at"])}, true
			},
		},
		{
			Name:         "permissions",
			SourceTable:  "auth_item",
			SourceQuery:  "SELECT * FROM auth_item WHERE type = 2",
			TargetTable:  "permissions",
			Columns:      []string{"name", "description", "created_at", "updated_at"},
			ConflictCols: []string{"name"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				name := strings.TrimSpace(StringValue(r["name"]))
				if name == "" {
					return nil, false
				}
				return []any{name, NullableString(r["description"]), now(r["created_at"]), now(r["updated_at"])}, true
			},
		},
		{
			Name:         "role_permissions",
			SourceTable:  "auth_item_child",
			TargetTable:  "role_permissions",
			Columns:      []string{"role_id", "permission_id"},
			ConflictCols: []string{"role_id", "permission_id"},
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				roleID, ok1 := tc.RoleIDByName[strings.TrimSpace(StringValue(r["parent"]))]
				permID, ok2 := tc.PermissionIDByName[strings.TrimSpace(StringValue(r["child"]))]
				if !ok1 || !ok2 {
					return nil, false
				}
				return []any{roleID, permID}, true
			},
		},
		{
			Name:         "user_roles",
			SourceTable:  "auth_assignment",
			TargetTable:  "user_roles",
			Columns:      []string{"user_id", "role_id", "created_at"},
			ConflictCols: []string{"user_id", "role_id"},
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				uid := tc.ValidUserID(r["user_id"])
				roleID, ok := tc.RoleIDByName[strings.TrimSpace(StringValue(r["item_name"]))]
				if uid == nil || !ok {
					tc.Warn("user_roles: skipped orphaned assignment item=%q user=%v", StringValue(r["item_name"]), r["user_id"])
					return nil, false
				}
				return []any{*uid, roleID, ParseTimestamp(r["created_at"])}, true
			},
		},

		// 2. Reference & Taxonomy
		{
			Name:         "document_types",
			SourceTable:  "document_type",
			TargetTable:  "document_types",
			Columns:      []string{"id", "code", "parent_id", "name", "abbreviation", "status", "is_integrated", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				parentID := NullableInt64(r["parent_id"])
				if parentID != nil && (*parentID <= 0 || *parentID == *id) {
					parentID = nil
				}
				return []any{
					*id, StringValue(r["second_id"]), parentID, StringValue(r["name"]),
					StringValue(r["singkatan"]), NullableString(r["status"]),
					ParseBool(r["integrasi"], true), tc.ValidUserID(r["created_by"]), tc.ValidUserID(r["updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		simpleRefSpec("languages", "bahasa", false),
		{
			Name:         "legal_fields",
			SourceTable:  "bidang_hukum",
			TargetTable:  "legal_fields",
			Columns:      []string{"id", "name", "status", "is_integrated", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				return []any{
					*id, StringValue(r["name"]), NullableString(r["status"]), ParseBool(r["integrasi"], true),
					tc.ValidUserID(r["created_by"]), tc.ValidUserID(r["updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "regions",
			SourceTable:  "daerah",
			TargetTable:  "regions",
			Columns:      []string{"id", "name", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				return []any{*id, StringValue(r["nama"]), tc.ValidUserID(r["created_by"]), tc.ValidUserID(r["updated_by"]), ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"])}, true
			},
		},
		{
			Name:         "provinces",
			SourceTable:  "provinsi",
			TargetTable:  "provinces",
			Columns:      []string{"id", "name", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := strings.TrimSpace(StringValue(r["id"]))
				if id == "" {
					return nil, false
				}
				return []any{id, StringValue(r["name"]), ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"])}, true
			},
		},
		{
			Name:         "regencies",
			SourceTable:  "kabupaten",
			TargetTable:  "regencies",
			Columns:      []string{"id", "province_id", "name", "regency_code", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := strings.TrimSpace(StringValue(r["id"]))
				pid := strings.TrimSpace(StringValue(r["province_id"]))
				if id == "" || pid == "" {
					return nil, false
				}
				return []any{id, pid, StringValue(r["name"]), NullableString(r["id_kab"]), ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"])}, true
			},
		},
		{
			Name:         "districts",
			SourceTable:  "kecamatan",
			TargetTable:  "districts",
			Columns:      []string{"id", "regency_id", "name", "district_code", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := strings.TrimSpace(StringValue(r["id"]))
				rid := strings.TrimSpace(StringValue(r["regency_id"]))
				if id == "" || rid == "" {
					return nil, false
				}
				return []any{id, rid, StringValue(r["name"]), NullableString(r["id_kec"]), ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"])}, true
			},
		},
		simpleRefSpec("government_affairs", "urusan_pemerintahan", false),
		simpleRefSpec("publishers", "penerbit", false),
		simpleRefSpec("authors", "pengarang", false),
		simpleRefSpec("author_types", "jenis_pengarang", true),
		simpleRefSpec("author_categories", "tipe_pengarang", true),
		simpleRefSpec("collection_types", "tipe_koleksi", false),
		simpleRefSpec("keyword_types", "tipe_kata_kunci", true),
		simpleRefSpec("classifications", "klasifikasi", false),
		simpleRefSpec("material_designations", "gmd", false),
		simpleRefSpec("publication_frequencies", "kala_terbit", false),
		{
			Name:         "legal_statuses",
			SourceTable:  "status",
			TargetTable:  "legal_statuses",
			Columns:      []string{"id", "name", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				return []any{*id, StringValue(r["status"]), ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"])}, true
			},
		},

		// 3. Core Documents + Class-Table Inheritance Subtypes
		{
			Name:        "documents",
			SourceTable: "document",
			TargetTable: "documents",
			Columns: []string{
				"id", "document_type_code", "document_type_id", "title", "slug", "teu",
				"publication_year", "publication_place", "publisher_id", "language_id",
				"legal_field_id", "legal_status_id", "source", "abstract", "cover_image",
				"label", "is_published", "is_featured", "is_hidden", "is_integrated",
				"view_count", "download_count", "created_by", "updated_by", "created_at", "updated_at",
			},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				typeCode := int16(1)
				if tcVal := NullableInt16(r["tipe_dokumen"]); tcVal != nil && *tcVal >= 1 && *tcVal <= 4 {
					typeCode = *tcVal
				}
				docTypeID := NullableInt64(r["dokumen_type_id"])
				if docTypeID != nil && len(tc.DocumentTypeIDs) > 0 && !tc.DocumentTypeIDs[*docTypeID] {
					tc.Warn("documents[%d]: orphaned dokumen_type_id=%d set to NULL", *id, *docTypeID)
					docTypeID = nil
				}
				views := int32(0)
				if v := NullableInt32(r["hit_see"]); v != nil {
					views = *v
				}
				downloads := int32(0)
				if d := NullableInt32(r["hit_download"]); d != nil {
					downloads = *d
				}
				return []any{
					*id, typeCode, docTypeID, StringValue(r["judul"]), NullableString(r["slug"]), NullableString(r["teu"]),
					NullableString(r["tahun_terbit"]), NullableString(r["tempat_terbit"]),
					tc.LookupName(tc.PublisherByName, r["penerbit"]),
					tc.LookupName(tc.LanguageByName, r["bahasa"]),
					tc.LookupName(tc.LegalFieldByName, r["bidang_hukum"]),
					tc.LookupName(tc.LegalStatusByName, r["status"]),
					NullableString(r["sumber"]), NullableString(r["abstrak"]),
					RelativeKey("uploads/backend", StringValue(r["gambar_sampul"])),
					NullableString(r["label"]),
					ParseBool(r["is_publish"], false),
					ParseBool(r["promosikan_ke_beranda"], true),
					ParseBool(r["sembunyikan_di_opac"], false),
					ParseBool(r["integrasi"], true),
					views, downloads,
					tc.ValidUserID(r["_created_by"]), tc.ValidUserID(r["_updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:        "document_regulations",
			SourceTable: "document",
			SourceQuery: "SELECT * FROM document WHERE tipe_dokumen = 1",
			TargetTable: "document_regulations",
			Columns: []string{
				"document_id", "regulation_number", "enacted_date", "promulgated_date", "read_date",
				"initiative", "initiator_id", "signatory", "government_affair_id", "region_id",
				"status_note", "last_status",
			},
			ConflictCols: []string{"document_id"},
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				regionID := NullableInt64(r["daerah"])
				if regionID != nil && len(tc.RegionIDs) > 0 && !tc.RegionIDs[*regionID] {
					regionID = nil
				}
				return []any{
					*id, NullableString(r["nomor_peraturan"]),
					ParseDate(r["tanggal_penetapan"]), ParseDate(r["tanggal_pengundangan"]), ParseDate(r["tanggal_dibacakan"]),
					NullableString(r["inisiatif"]), tc.LookupName(tc.InitiatorByName, r["pemrakarsa"]),
					NullableString(r["penandatanganan"]), tc.LookupName(tc.AffairByName, r["urusan_pemerintahan"]),
					regionID, NullableString(r["catatan_status_peraturan"]), NullableString(r["status_terakhir"]),
				}, true
			},
		},
		{
			Name:        "document_publications",
			SourceTable: "document",
			SourceQuery: "SELECT * FROM document WHERE tipe_dokumen IN (2, 3)",
			TargetTable: "document_publications",
			Columns: []string{
				"document_id", "call_number", "edition", "printing", "isbn",
				"physical_description", "series_title", "specific_detail_info", "book_registration_number",
				"classification_id", "material_designation_id", "publication_frequency_id",
				"acquisition_source", "responsibility_statement",
			},
			ConflictCols: []string{"document_id"},
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				return []any{
					*id, NullableString(r["nomor_panggil"]), NullableString(r["edisi"]), NullableString(r["cetakan"]),
					NullableString(r["isbn"]), NullableString(r["deskripsi_fisik"]), NullableString(r["judul_seri"]),
					NullableString(r["info_detil_spesifik"]), NullableString(r["nomor_induk_buku"]),
					tc.LookupName(tc.ClassificationByName, r["klasifikasi"]),
					tc.LookupName(tc.MaterialByName, r["gmd"]),
					tc.LookupName(tc.FrequencyByName, r["kala_terbit"]),
					NullableString(r["sumber_perolehan"]), NullableString(r["pernyataan_tanggung_jawab"]),
				}, true
			},
		},
		{
			Name:        "document_court_decisions",
			SourceTable: "document",
			SourceQuery: "SELECT * FROM document WHERE tipe_dokumen = 4",
			TargetTable: "document_court_decisions",
			Columns: []string{
				"document_id", "court_institution", "applicant", "respondent",
				"case_type", "sub_classification", "verdict_status", "final_and_binding",
			},
			ConflictCols: []string{"document_id"},
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				return []any{
					*id, NullableString(r["lembaga_peradilan"]), NullableString(r["pemohon"]), NullableString(r["termohon"]),
					NullableString(r["jenis_perkara"]), NullableString(r["sub_klasifikasi"]),
					NullableString(r["amar_status"]), NullableString(r["berkekuatan_hukum_tetap"]),
				}, true
			},
		},

		// 4. Document Children
		{
			Name:        "document_attachments",
			SourceTable: "data_lampiran",
			TargetTable: "document_attachments",
			Columns: []string{
				"id", "document_id", "title", "file_path", "external_url", "description",
				"fulltext_path", "access_level", "restriction_note", "status", "is_integrated",
				"sort_order", "created_by", "updated_by", "created_at", "updated_at",
			},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				docID := NullableInt64(r["id_dokumen"])
				if id == nil || docID == nil || (len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*docID]) {
					tc.Warn("document_attachments: skipped orphaned row id=%v doc=%v", r["id"], r["id_dokumen"])
					return nil, false
				}
				status := int16(1)
				if st := NullableInt16(r["status"]); st != nil {
					status = *st
				}
				return []any{
					*id, *docID, StringValue(r["judul_lampiran"]),
					RelativeKey("dokumen", StringValue(r["dokumen_lampiran"])),
					NullableString(r["url_lampiran"]), NullableString(r["deskripsi_lampiran"]),
					RelativeKey("dokumen", StringValue(r["fulltext"])),
					NullableString(r["akses_lampiran"]), NullableString(r["pembatasan_lampiran"]),
					status, ParseBool(r["integrasi"], true), NullableInt32(r["urutan"]),
					tc.ValidUserID(r["_created_by"]), tc.ValidUserID(r["_updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:        "document_abstracts",
			SourceTable: "abstrak",
			TargetTable: "document_abstracts",
			Columns: []string{
				"id", "document_id", "subject", "year", "abbreviation", "title",
				"body_1", "body_2", "body_3", "note_1", "note_2", "note_3", "note_4", "note_5",
				"created_by", "updated_by", "created_at", "updated_at",
			},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				docID := NullableInt64(r["id_dokumen"])
				if id == nil || docID == nil || (len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*docID]) {
					tc.Warn("document_abstracts: skipped orphaned row id=%v doc=%v", r["id"], r["id_dokumen"])
					return nil, false
				}
				return []any{
					*id, *docID, NullableString(r["subjek"]), NullableInt16(r["tahun"]),
					NullableString(r["singkatan"]), NullableString(r["judul"]),
					NullableString(r["isi_abstrak_1"]), NullableString(r["isi_abstrak_2"]), NullableString(r["isi_abstrak_3"]),
					NullableString(r["catatan_1"]), NullableString(r["catatan_2"]), NullableString(r["catatan_3"]),
					NullableString(r["catatan_4"]), NullableString(r["catatan_5"]),
					tc.ValidUserID(r["created_by"]), tc.ValidUserID(r["updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "document_subjects",
			SourceTable:  "data_subyek",
			TargetTable:  "document_subjects",
			Columns:      []string{"id", "document_id", "subject", "subject_type", "subject_kind", "status", "is_integrated", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				docID := NullableInt64(r["id_dokumen"])
				if id == nil || docID == nil || (len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*docID]) {
					tc.Warn("document_subjects: skipped orphaned row id=%v doc=%v", r["id"], r["id_dokumen"])
					return nil, false
				}
				return []any{
					*id, *docID, StringValue(r["subyek"]), StringValue(r["tipe_subyek"]), StringValue(r["jenis_subyek"]),
					NullableString(r["status"]), ParseBool(r["integrasi"], true),
					tc.ValidUserID(r["_created_by"]), tc.ValidUserID(r["_updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "document_authors",
			SourceTable:  "data_pengarang",
			TargetTable:  "document_authors",
			Columns:      []string{"id", "document_id", "author_id", "author_category_id", "author_type_id", "status", "is_integrated", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				docID := NullableInt64(r["id_dokumen"])
				if id == nil || docID == nil || (len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*docID]) {
					return nil, false
				}
				return []any{
					*id, *docID, NullableInt64(r["nama_pengarang"]), NullableInt64(r["tipe_pengarang"]), NullableInt64(r["jenis_pengarang"]),
					NullableString(r["status"]), ParseBool(r["integrasi"], true),
					tc.ValidUserID(r["_created_by"]), tc.ValidUserID(r["_updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "document_statuses",
			SourceTable:  "data_status",
			TargetTable:  "document_statuses",
			Columns:      []string{"id", "document_id", "regulation_status", "target_document_id", "target_reference_text", "note", "effective_at", "status", "is_integrated", "sort_order", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				docID := NullableInt64(r["id_dokumen"])
				if id == nil || docID == nil || (len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*docID]) {
					return nil, false
				}
				var targetDocID *int64
				var targetText *string
				if rawTarget := NullableString(r["id_dokumen_target"]); rawTarget != nil {
					if parsed := NullableInt64(*rawTarget); parsed != nil && (len(tc.DocumentIDs) == 0 || tc.DocumentIDs[*parsed]) {
						targetDocID = parsed
					} else {
						targetText = rawTarget
					}
				}
				return []any{
					*id, *docID, NullableString(r["status_peraturan"]), targetDocID, targetText,
					NullableString(r["catatan_status_peraturan"]), ParseTimestamp(r["tanggal_perubahan"]),
					NullableString(r["status"]), ParseBool(r["integrasi"], true), NullableInt32(r["urutan"]),
					tc.ValidUserID(r["_created_by"]), tc.ValidUserID(r["_updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "document_relations_doc",
			SourceTable:  "document_terkait",
			TargetTable:  "document_relations",
			Columns:      []string{"source_document_id", "target_document_id", "relation_type", "target_title", "relation_status", "note", "is_integrated", "sort_order", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				srcID := NullableInt64(r["id_dokumen"])
				if srcID == nil || (len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*srcID]) {
					return nil, false
				}
				targetID := NullableInt64(r["id_dokumen_terkait"])
				if targetID != nil && len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*targetID] {
					targetID = nil
				}
				return []any{
					*srcID, targetID, "document", NullableString(r["document_terkait"]),
					NullableString(r["status_docter"]), NullableString(r["catatan_docter"]),
					ParseBool(r["integrasi"], true), NullableInt32(r["urutan"]),
					tc.ValidUserID(r["_created_by"]), tc.ValidUserID(r["_updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "document_relations_reg",
			SourceTable:  "peraturan_terkait",
			TargetTable:  "document_relations",
			Columns:      []string{"source_document_id", "target_document_id", "relation_type", "target_title", "relation_status", "note", "is_integrated", "sort_order", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				srcID := NullableInt64(r["id_dokumen"])
				if srcID == nil || (len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*srcID]) {
					return nil, false
				}
				return []any{
					*srcID, nil, "regulation", NullableString(r["peraturan_terkait"]),
					NullableString(r["status_perter"]), NullableString(r["catatan_perter"]),
					ParseBool(r["integrasi"], true), NullableInt32(r["urutan"]),
					tc.ValidUserID(r["_created_by"]), tc.ValidUserID(r["_updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "judicial_reviews",
			SourceTable:  "hasil_uji_materi",
			TargetTable:  "judicial_reviews",
			Columns:      []string{"id", "document_id", "decision_summary", "review_status", "note", "is_integrated", "sort_order", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				docID := NullableInt64(r["id_dokumen"])
				if id == nil || docID == nil || (len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*docID]) {
					return nil, false
				}
				return []any{
					*id, *docID, NullableString(r["hasil_uji_materi"]), NullableString(r["status_hasum"]),
					NullableString(r["catatan_hasum"]), ParseBool(r["integrasi"], true), NullableInt32(r["urutan"]),
					tc.ValidUserID(r["_created_by"]), tc.ValidUserID(r["_updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "verification_notes",
			SourceTable:  "catatan_verifikasi",
			TargetTable:  "verification_notes",
			Columns:      []string{"id", "document_id", "note", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				docID := NullableInt64(r["dokumen_id"])
				if id == nil || docID == nil || (len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*docID]) {
					return nil, false
				}
				return []any{
					*id, *docID, StringValue(r["catatan"]),
					tc.ValidUserID(r["created_by"]), tc.ValidUserID(r["updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "activity_logs",
			SourceTable:  "log_pustakawan",
			TargetTable:  "activity_logs",
			Columns:      []string{"id", "controller", "document_id", "description", "action", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				docID := NullableInt64(r["dokumen_id"])
				if docID != nil && len(tc.DocumentIDs) > 0 && !tc.DocumentIDs[*docID] {
					docID = nil
				}
				return []any{
					*id, NullableString(r["controller"]), docID, NullableString(r["keterangan"]), NullableString(r["aksi"]),
					tc.ValidUserID(r["created_by"]), tc.ValidUserID(r["updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},

		// 5. Public & CMS
		{
			Name:         "news_categories",
			SourceTable:  "kategori",
			TargetTable:  "news_categories",
			Columns:      []string{"id", "parent_id", "name", "status", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				parentID := NullableInt64(r["parent_id"])
				if parentID != nil && (*parentID <= 0 || *parentID == *id) {
					parentID = nil
				}
				return []any{
					*id, parentID, StringValue(r["nama_kategori"]), NullableString(r["status"]),
					tc.ValidUserID(r["_created_by"]), tc.ValidUserID(r["_updated_by"]),
					ParseTimestamp(r["_created_time"]), ParseTimestamp(r["_updated_time"]),
				}, true
			},
		},
		{
			Name:         "news",
			SourceTable:  "berita",
			TargetTable:  "news",
			Columns:      []string{"id", "published_date", "title", "body", "image_path", "is_published", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				pubDate := ParseDate(r["tanggal"])
				if pubDate == nil {
					t := time.Now().UTC()
					pubDate = &t
				}
				return []any{
					*id, *pubDate, StringValue(r["judul"]), StringValue(r["isi"]),
					RelativeKey("uploads/backend", StringValue(r["image"])),
					ParseBool(r["status"], true),
					tc.ValidUserID(r["created_by"]), tc.ValidUserID(r["updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "guestbook_entries",
			SourceTable:  "buku_tamu",
			TargetTable:  "guestbook_entries",
			Columns:      []string{"id", "guest_name", "institution", "visit_date", "membership", "phone", "email", "purpose", "created_by", "updated_by", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				return []any{
					*id, StringValue(r["nama_tamu"]), NullableString(r["institusi_tamu"]), ParseDate(r["tanggal_masuk"]),
					NullableString(r["anggota"]), NullableString(r["no_telp"]), NullableString(r["email"]), NullableString(r["keperluan"]),
					tc.ValidUserID(r["created_by"]), tc.ValidUserID(r["updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},
		{
			Name:         "suggestions",
			SourceTable:  "saran",
			TargetTable:  "suggestions",
			Columns:      []string{"id", "name", "email", "message", "submitted_date", "status"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				st := int16(0)
				if s := NullableInt16(r["status"]); s != nil {
					st = *s
				}
				return []any{*id, NullableString(r["nama"]), NullableString(r["email"]), NullableString(r["saran"]), ParseDate(r["tanggal"]), st}, true
			},
		},
		{
			Name:         "satisfaction_options",
			SourceTable:  "master_kepuasan",
			TargetTable:  "satisfaction_options",
			Columns:      []string{"id", "label"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				return []any{*id, StringValue(r["keterangan"])}, true
			},
		},
		{
			Name:         "satisfaction_surveys",
			SourceTable:  "survey_kepuasan",
			TargetTable:  "satisfaction_surveys",
			Columns:      []string{"id", "satisfaction_option_id", "ip_address", "comment", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				return []any{*id, NullableInt64(r["tingkat_kepuasan"]), NullableString(r["ip_address"]), NullableString(r["isi"]), ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"])}, true
			},
		},
		{
			Name:         "site_settings",
			SourceTable:  "frontend_config",
			TargetTable:  "site_settings",
			Columns:      []string{"id", "key", "value", "default_value", "kind"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				key := strings.TrimSpace(StringValue(r["nama_konfig"]))
				if id == nil || key == "" {
					return nil, false
				}
				return []any{*id, key, NullableString(r["isi_konfig"]), NullableString(r["default"]), NullableString(r["jenis"])}, true
			},
		},
		{
			Name:         "footer_sections",
			SourceTable:  "footer_section",
			TargetTable:  "footer_sections",
			Columns:      []string{"id", "title", "section_type", "sort_order", "is_active", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				if id == nil {
					return nil, false
				}
				order := int32(0)
				if o := NullableInt32(r["sort_order"]); o != nil {
					order = *o
				}
				secType := strings.TrimSpace(StringValue(r["type"]))
				if secType == "" {
					secType = "nav"
				}
				return []any{*id, StringValue(r["title"]), secType, order, ParseBool(r["status"], true), ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"])}, true
			},
		},
		{
			Name:         "footer_links",
			SourceTable:  "footer_link",
			TargetTable:  "footer_links",
			Columns:      []string{"id", "section_id", "label", "url", "icon_class", "sort_order", "is_active", "open_in_new_tab", "created_at", "updated_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				secID := NullableInt64(r["section_id"])
				if id == nil || secID == nil {
					return nil, false
				}
				order := int32(0)
				if o := NullableInt32(r["sort_order"]); o != nil {
					order = *o
				}
				return []any{
					*id, *secID, StringValue(r["label"]), StringValue(r["url"]), NullableString(r["icon_class"]),
					order, ParseBool(r["status"], true), ParseBool(r["open_in_new_tab"], false),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			},
		},

		// 6. Analytics
		{
			Name:         "visitor_logs",
			SourceTable:  "visitor_log",
			TargetTable:  "visitor_logs",
			Columns:      []string{"id", "visitor_fingerprint", "visitor_cookie_id", "document_id", "page_url", "visit_date", "visit_time", "is_unique", "created_at"},
			ConflictCols: []string{"id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				visitDate := ParseDate(r["visit_date"])
				visitTime := ParseTimestamp(r["visit_time"])
				if id == nil || visitDate == nil || visitTime == nil {
					return nil, false
				}
				return []any{
					*id, StringValue(r["visitor_fingerprint"]), StringValue(r["visitor_cookie_id"]),
					NullableString(r["document_id"]), StringValue(r["page_url"]),
					*visitDate, *visitTime, ParseBool(r["is_unique"], false), now(r["created_at"]),
				}, true
			},
		},
		{
			Name:         "visitor_stats",
			SourceTable:  "visitor_stats",
			TargetTable:  "visitor_stats",
			Columns:      []string{"id", "stat_type", "stat_date", "document_id", "total_visits", "unique_visits", "updated_at"},
			ConflictCols: []string{"stat_type", "stat_date", "document_id"},
			SequenceCol:  "id",
			Transform: func(r RowMap, _ *TransformContext) ([]any, bool) {
				id := NullableInt64(r["id"])
				statDate := ParseDate(r["stat_date"])
				statType := strings.TrimSpace(StringValue(r["stat_type"]))
				if id == nil || statDate == nil || statType == "" {
					return nil, false
				}
				total := int32(0)
				if v := NullableInt32(r["total_visits"]); v != nil {
					total = *v
				}
				unique := int32(0)
				if v := NullableInt32(r["unique_visits"]); v != nil {
					unique = *v
				}
				return []any{*id, statType, *statDate, NullableString(r["document_id"]), total, unique, now(r["updated_at"])}, true
			},
		},
	}
}

func simpleRefSpec(target, source string, withSortOrder bool) TableSpec {
	cols := []string{"id", "name", "status", "created_by", "updated_by", "created_at", "updated_at"}
	if withSortOrder {
		cols = []string{"id", "name", "status", "sort_order", "created_by", "updated_by", "created_at", "updated_at"}
	}
	return TableSpec{
		Name:         target,
		SourceTable:  source,
		TargetTable:  target,
		Columns:      cols,
		ConflictCols: []string{"id"},
		SequenceCol:  "id",
		Transform: func(r RowMap, tc *TransformContext) ([]any, bool) {
			id := NullableInt64(r["id"])
			if id == nil {
				return nil, false
			}
			if withSortOrder {
				return []any{
					*id, StringValue(r["name"]), NullableString(r["status"]), NullableString(r["orders"]),
					tc.ValidUserID(r["created_by"]), tc.ValidUserID(r["updated_by"]),
					ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
				}, true
			}
			return []any{
				*id, StringValue(r["name"]), NullableString(r["status"]),
				tc.ValidUserID(r["created_by"]), tc.ValidUserID(r["updated_by"]),
				ParseTimestamp(r["created_at"]), ParseTimestamp(r["updated_at"]),
			}, true
		},
	}
}
