package feed_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/services/documenttypes"
	"app/services/feed"
	appstorage "app/services/storage"
	"app/tests"
)

func TestFeedGenerateExactJDIHNKeysAndEmptySafety(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	// Seed an existing feed file, then verify empty DB refuses to overwrite it
	existing := []byte(`[{"idData":"keep-me"}]`)
	if err := appstorage.Put(ctx, "local", "feed/document.json", bytes.NewReader(existing), "application/json"); err != nil {
		t.Fatal(err)
	}

	_, err := feed.Generate(ctx, feed.Options{BaseURL: "https://jdih.example.go.id", Disk: "local"})
	if !errors.Is(err, feed.ErrEmptyFeed) {
		t.Fatalf("expected ErrEmptyFeed when no published docs exist, got %v", err)
	}
	stillThere, err := storage.Use("local").Get(ctx, "feed/document.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(stillThere) != string(existing) {
		t.Fatalf("existing feed was overwritten on empty generation: got %q", string(stillThere))
	}

	// Create a published regulation with subtype, attachment, subject, and abstract
	if err := documenttypes.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	dt, err := model.Find[models.DocumentType](ctx, 9)
	if err != nil {
		t.Fatal(err)
	}
	lang := models.Language{Name: "Indonesia"}
	if err := model.Create(ctx, &lang); err != nil {
		t.Fatal(err)
	}
	lf := models.LegalField{Name: "Hukum Tata Negara", IsIntegrated: true}
	if err := model.Create(ctx, &lf); err != nil {
		t.Fatal(err)
	}
	ls := models.LegalStatus{Name: "Berlaku"}
	if err := model.Create(ctx, &ls); err != nil {
		t.Fatal(err)
	}
	pub := models.Publisher{Name: "Sekretariat Negara"}
	if err := model.Create(ctx, &pub); err != nil {
		t.Fatal(err)
	}

	docSlug := "uu-27-2024-perlindungan-data"
	year := "2024"
	teu := "Indonesia, Pemerintah Pusat"
	doc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		DocumentTypeID:   &dt.ID,
		Title:            "Undang-Undang Perlindungan Data Pribadi",
		Slug:             &docSlug,
		TEU:              &teu,
		PublicationYear:  &year,
		PublisherID:      &pub.ID,
		LanguageID:       &lang.ID,
		LegalFieldID:     &lf.ID,
		LegalStatusID:    &ls.ID,
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatal(err)
	}

	enacted := time.Date(2024, 10, 17, 0, 0, 0, 0, time.UTC)
	if err := db.Table("document_regulations").Insert(ctx, db.Values{
		"document_id":       doc.ID,
		"regulation_number": "27",
		"enacted_date":      enacted,
		"promulgated_date":  enacted,
	}); err != nil {
		t.Fatal(err)
	}
	attPath := "dokumen/uu-27-2024.pdf"
	if err := db.Table("document_attachments").Insert(ctx, db.Values{
		"document_id": doc.ID,
		"title":       "Naskah UU",
		"file_path":   attPath,
		"status":      1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_subjects").Insert(ctx, db.Values{
		"document_id":  doc.ID,
		"subject":      "Data Pribadi",
		"subject_type": "Subjek",
		"subject_kind": "Umum",
	}); err != nil {
		t.Fatal(err)
	}

	count, err := feed.Generate(ctx, feed.Options{BaseURL: "https://jdih.example.go.id", Disk: "local"})
	if err != nil {
		t.Fatalf("feed.Generate failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 feed item, got %d", count)
	}

	raw, err := storage.Use("local").Get(ctx, "feed/document.json")
	if err != nil {
		t.Fatal(err)
	}

	var items []map[string]any
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 JSON item, got %d", len(items))
	}

	requiredKeys := []string{
		"idData", "tahun_pengundangan", "tanggal_penetapan", "tanggal_pengundangan",
		"jenis", "noPeraturan", "judul", "noPanggil", "singkatanJenis", "tempatTerbit",
		"penerbit", "deskripsiFisik", "sumber", "isbn", "status", "bahasa", "bidangHukum",
		"teuBadan", "nomorIndukBuku", "abstrak", "urlAbstrak", "urlDetailPeraturan",
		"fileDownload", "urlDownload", "subjek", "operasi", "display", "last_updated",
	}
	for _, k := range requiredKeys {
		if _, ok := items[0][k]; !ok {
			t.Errorf("missing required JDIHN key %q in generated JSON", k)
		}
	}

	detailURL, _ := items[0]["urlDetailPeraturan"].(string)
	if !strings.HasSuffix(detailURL, "/peraturan/"+docSlug) {
		t.Fatalf("expected canonical urlDetailPeraturan ending in /peraturan/%s, got %q", docSlug, detailURL)
	}
}

func TestFeedOmitsInternalAndNonCanonicalTypes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if err := documenttypes.Seed(ctx); err != nil {
		t.Fatal(err)
	}

	canonicalID := int64(9)
	internalID := documenttypes.InternalProgramTypeID
	canonical := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		DocumentTypeID:   &canonicalID,
		Title:            "Undang-Undang Canonical",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &canonical); err != nil {
		t.Fatal(err)
	}
	internal := models.Document{
		DocumentTypeCode: models.DocumentTypeMonograph,
		DocumentTypeID:   &internalID,
		Title:            "Program Penyusunan PUU",
		IsPublished:      true,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &internal); err != nil {
		t.Fatal(err)
	}

	items, err := feed.QueryItems(ctx, feed.Options{BaseURL: "https://jdih.example.go.id"})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("expected only the canonical document in the feed, got %d items", len(items))
	}
	if items[0].Judul != canonical.Title {
		t.Fatalf("expected canonical document %q, got %q", canonical.Title, items[0].Judul)
	}
	if items[0].Jenis != "UNDANG-UNDANG" {
		t.Fatalf("expected jenis UNDANG-UNDANG, got %q", items[0].Jenis)
	}
}
