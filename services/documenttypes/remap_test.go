package documenttypes_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/documenttypes"
	"app/tests"
)

func TestRemapShiftsLegacyIDsAndRewritesDocuments(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if _, err := db.Exec(ctx, `UPDATE documents SET document_type_id = NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE draft_regulations SET document_type_id = NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `DELETE FROM document_types`); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(ctx, `
		INSERT INTO document_types (id, code, parent_id, name, abbreviation, is_integrated)
		VALUES (1, '1', NULL, 'PERATURAN PERUNDANG-UNDANGAN', 'PUU', true),
		       (62, '1:62', 1, 'PERATURAN BUPATI', 'PERBUP', true)
	`); err != nil {
		t.Fatal(err)
	}
	oldID := int64(62)
	doc := models.Document{DocumentTypeCode: 1, DocumentTypeID: &oldID, Title: "Perbup Contoh", IsPublished: true}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatal(err)
	}

	if err := documenttypes.Remap(ctx); err != nil {
		t.Fatal(err)
	}

	mapped, err := model.Find[models.DocumentType](ctx, 64)
	if err != nil {
		t.Fatal(err)
	}
	if mapped.Name != "PERATURAN BUPATI" {
		t.Fatalf("expected canonical PERATURAN BUPATI id 64, got %+v", mapped)
	}
	client.Refresh(&doc)
	if doc.DocumentTypeID == nil || *doc.DocumentTypeID != 64 {
		t.Fatalf("document_type_id = %v, want 64", doc.DocumentTypeID)
	}
	if doc.DocumentTypeCode != 1 {
		t.Fatalf("document_type_code = %d, want 1", doc.DocumentTypeCode)
	}
	if _, err := model.Query[models.DocumentType]().WhereEq("name", "NASKAH AKADEMIK KEMENKUMHAM").First(ctx); err == nil {
		t.Fatal("kemenkumham type must not remain")
	}
	program, err := model.Find[models.DocumentType](ctx, documenttypes.InternalProgramTypeID)
	if err != nil || program.Name != "PROGRAM PENYUSUNAN PUU" {
		t.Fatalf("expected internal program type, got %+v err=%v", program, err)
	}
}
