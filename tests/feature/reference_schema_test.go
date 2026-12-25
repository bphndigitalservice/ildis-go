package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestReferenceSchema(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	expectedTables := []string{
		"document_types",
		"languages",
		"legal_fields",
		"regions",
		"provinces",
		"regencies",
		"districts",
		"government_affairs",
		"publishers",
		"authors",
		"author_types",
		"author_categories",
		"collection_types",
		"keyword_types",
		"classifications",
		"material_designations",
		"publication_frequencies",
		"initiators",
		"legal_statuses",
	}

	for _, table := range expectedTables {
		exists, err := db.SelectOne[bool](ctx, `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.tables
				WHERE table_schema = 'public' AND table_name = ?
			)
		`, table)
		if err != nil {
			t.Fatalf("checking table %s: %v", table, err)
		}
		if !exists {
			t.Fatalf("expected reference table %q to exist", table)
		}
	}

	// Verify provinces -> regencies -> districts FK hierarchy
	if err := db.Table("provinces").Insert(ctx, db.Values{
		"id":   "31",
		"name": "DKI Jakarta",
	}); err != nil {
		t.Fatalf("insert province: %v", err)
	}

	if err := db.Table("regencies").Insert(ctx, db.Values{
		"id":           "3171",
		"province_id":  "31",
		"name":         "Jakarta Selatan",
		"regency_code": "71",
	}); err != nil {
		t.Fatalf("insert regency: %v", err)
	}

	if err := db.Table("districts").Insert(ctx, db.Values{
		"id":            "3171010",
		"regency_id":    "3171",
		"name":          "Jagakarsa",
		"district_code": "010",
	}); err != nil {
		t.Fatalf("insert district: %v", err)
	}

	// Inserting a district with a non-existent regency_id must fail FK check (in a savepoint)
	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		return db.Table("districts").Insert(txCtx, db.Values{
			"id":         "9999999",
			"regency_id": "9999",
			"name":       "Invalid",
		})
	}); err == nil {
		t.Fatal("expected FK violation for invalid regency_id on districts")
	}

	// Verify document_types self-referencing parent_id FK
	root := models.DocumentType{
		Code:         "PERATURAN",
		Name:         "Peraturan Perundang-undangan",
		Abbreviation: "PUU",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &root); err != nil {
		t.Fatalf("create root document_type: %v", err)
	}

	child := models.DocumentType{
		Code:         "UU",
		ParentID:     &root.ID,
		Name:         "Undang-Undang",
		Abbreviation: "UU",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &child); err != nil {
		t.Fatalf("create child document_type: %v", err)
	}

	// Invalid parent_id must fail FK check
	invalidParent := int64(999999)
	badChild := models.DocumentType{
		Code:         "BAD",
		ParentID:     &invalidParent,
		Name:         "Invalid",
		Abbreviation: "BAD",
	}
	if err := model.Create(ctx, &badChild); err == nil {
		t.Fatal("expected FK violation for invalid parent_id on document_types")
	}
}
