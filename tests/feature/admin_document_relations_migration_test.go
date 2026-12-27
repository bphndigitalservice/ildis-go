package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDocumentRelationsMigrationSupportsLegacyAndNewTypes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	src := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Dokumen Sumber Relasi",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &src); err != nil {
		t.Fatal(err)
	}

	dst := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Dokumen Tujuan Relasi",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &dst); err != nil {
		t.Fatal(err)
	}

	for _, relType := range []string{
		"document", "regulation",
		"MENGINGAT", "MEMPERHATIKAN", "MENDELEGASIKAN", "MENGEVALUASI", "MENGUJI", "MELANDASI",
	} {
		detail := "Pasal 1"
		rel := models.DocumentRelation{
			SourceDocumentID: src.ID,
			TargetDocumentID: &dst.ID,
			RelationType:     relType,
			ContextDetail:    &detail,
			IsIntegrated:     true,
		}
		if err := model.Create(ctx, &rel); err != nil {
			t.Fatalf("expected relation_type %q to succeed, got %v", relType, err)
		}
	}

	if _, err := db.Exec(ctx, `INSERT INTO document_relations (source_document_id, relation_type) VALUES (?, ?)`, src.ID, "INVALID"); err == nil {
		t.Fatal("expected invalid relation_type to violate check constraint")
	}

	if _, ok := models.InverseDocumentChangeType("Mencabut"); !ok {
		t.Fatal("expected Mencabut to have an inverse")
	}
	if canon, ok := models.NormalizeDocumentChangeType("dicabut"); !ok || canon != "Dicabut Dengan" {
		t.Fatalf("expected legacy 'dicabut' to normalize to 'Dicabut Dengan', got %q (%v)", canon, ok)
	}

	relOpts := models.DocumentRelationTypeOptions()
	if len(relOpts) != 6 {
		t.Fatalf("expected 6 relation type options, got %d", len(relOpts))
	}
	for _, opt := range relOpts {
		if !models.IsValidDocumentRelationType(opt.Value) {
			t.Fatalf("expected %q to be valid", opt.Value)
		}
		if models.DocumentRelationTypeLabel(opt.Value) != opt.Label {
			t.Fatalf("expected label %q for %q, got %q", opt.Label, opt.Value, models.DocumentRelationTypeLabel(opt.Value))
		}
	}
	if models.IsValidDocumentRelationType("document") || models.IsValidDocumentRelationType("INVALID") {
		t.Fatal("expected legacy/invalid relation types to fail IsValidDocumentRelationType")
	}
	if models.DocumentRelationTypeLabel("document") != "Dokumen Terkait" || models.DocumentRelationTypeLabel("regulation") != "Peraturan Terkait" {
		t.Fatal("expected legacy relation type labels")
	}

	changeOpts := models.DocumentChangeTypeOptions()
	if len(changeOpts) != 8 {
		t.Fatalf("expected 8 change type options, got %d", len(changeOpts))
	}
	for _, tc := range []struct {
		input   string
		canon   string
		inverse string
	}{
		{"mencabut", "Mencabut", "Dicabut Dengan"},
		{"dicabut", "Dicabut Dengan", "Mencabut"},
		{"Dicabut Dengan", "Dicabut Dengan", "Mencabut"},
		{"menetapkan", "Menetapkan", "Ditetapkan Dengan"},
		{"ditetapkan", "Ditetapkan Dengan", "Menetapkan"},
		{"mengubah", "Mengubah", "Diubah Dengan"},
		{"diubah", "Diubah Dengan", "Mengubah"},
		{"mencabut sebagian", "Mencabut Sebagian", "Dicabut Sebagian"},
		{"dicabut sebagian", "Dicabut Sebagian", "Mencabut Sebagian"},
	} {
		canon, ok := models.NormalizeDocumentChangeType(tc.input)
		if !ok || canon != tc.canon {
			t.Fatalf("NormalizeDocumentChangeType(%q) = (%q, %v), want (%q, true)", tc.input, canon, ok, tc.canon)
		}
		inv, ok := models.InverseDocumentChangeType(tc.input)
		if !ok || inv != tc.inverse {
			t.Fatalf("InverseDocumentChangeType(%q) = (%q, %v), want (%q, true)", tc.input, inv, ok, tc.inverse)
		}
	}
	if _, ok := models.NormalizeDocumentChangeType("unknown"); ok {
		t.Fatal("expected unknown change type to return ok=false")
	}
	if _, ok := models.InverseDocumentChangeType("unknown"); ok {
		t.Fatal("expected unknown inverse change type to return ok=false")
	}
}
