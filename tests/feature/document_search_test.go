package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/search"
	"app/services/slug"
	"app/tests"
)

func TestDocumentSearchAndSlugUniqueness(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	docType := models.DocumentType{
		Code:         "UU",
		Name:         "Undang-Undang",
		Abbreviation: "UU",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &docType); err != nil {
		t.Fatal(err)
	}

	s1, err := slug.EnsureUnique(ctx, "documents", "uu-12-2024-perlindungan-data", 0)
	if err != nil {
		t.Fatal(err)
	}

	year := "2024"
	doc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		DocumentTypeID:   &docType.ID,
		Title:            "Undang-Undang Perlindungan Data Pribadi",
		Slug:             &s1,
		PublicationYear:  &year,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatal(err)
	}

	// EnsureUnique appends suffix on collision
	s2, err := slug.EnsureUnique(ctx, "documents", "uu-12-2024-perlindungan-data", 0)
	if err != nil {
		t.Fatal(err)
	}
	if s2 == s1 {
		t.Fatalf("expected unique slug different from %q, got %q", s1, s2)
	}

	regNum := "Nomor 27 Tahun 2024"
	if err := db.Table("document_regulations").Insert(ctx, db.Values{
		"document_id":       doc.ID,
		"regulation_number": regNum,
	}); err != nil {
		t.Fatal(err)
	}

	if err := db.Table("document_subjects").Insert(ctx, db.Values{
		"document_id":  doc.ID,
		"subject":      "Privasi Digital",
		"subject_type": "Subjek",
		"subject_kind": "Umum",
	}); err != nil {
		t.Fatal(err)
	}

	if err := db.Table("document_abstracts").Insert(ctx, db.Values{
		"document_id": doc.ID,
		"body_1":      "Mengatur kedaulatan siber dan hak subjek data pribadi.",
	}); err != nil {
		t.Fatal(err)
	}

	if err := search.RebuildDocumentVector(ctx, doc.ID); err != nil {
		t.Fatalf("rebuild vector: %v", err)
	}

	// Search by title
	res, err := search.QueryDocuments(ctx, search.Filter{Query: "Perlindungan", PublishedOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 1 || len(res.Items) != 1 || res.Items[0].ID != doc.ID {
		t.Fatalf("expected 1 match for title search, got total=%d len=%d", res.Total, len(res.Items))
	}

	// Search by regulation number substring (trigram)
	res, err = search.QueryDocuments(ctx, search.Filter{Query: "27 Tahun 2024", PublishedOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 1 {
		t.Fatalf("expected 1 match for regulation number search, got %d", res.Total)
	}

	// Search by subject
	res, err = search.QueryDocuments(ctx, search.Filter{Query: "Privasi", PublishedOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 1 {
		t.Fatalf("expected 1 match for subject search, got %d", res.Total)
	}

	// Search by abstract text
	res, err = search.QueryDocuments(ctx, search.Filter{Query: "kedaulatan", PublishedOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 1 {
		t.Fatalf("expected 1 match for abstract search, got %d", res.Total)
	}

	// Verify ON DELETE CASCADE removes subtype and children
	if err := model.Delete(ctx, &doc); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("document_regulations", db.Values{"document_id": doc.ID})
	client.AssertDatabaseMissing("document_subjects", db.Values{"document_id": doc.ID})
	client.AssertDatabaseMissing("document_abstracts", db.Values{"document_id": doc.ID})
}
