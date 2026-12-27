package feature_test

import (
	"bytes"
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	appstorage "app/services/storage"
	"app/tests"
)

func TestDokumenFileAccessAndDiskAbstraction(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.FakeDisk("public"))
	ctx := client.Context()

	// Store files on active disk via storage helper
	if err := appstorage.Put(ctx, "local", "dokumen/published.pdf", bytes.NewReader([]byte("%PDF-pub")), "application/pdf"); err != nil {
		t.Fatal(err)
	}
	if err := appstorage.Put(ctx, "local", "dokumen/draft.pdf", bytes.NewReader([]byte("%PDF-draft")), "application/pdf"); err != nil {
		t.Fatal(err)
	}
	if err := appstorage.Put(ctx, "public", "images/logo.png", bytes.NewReader([]byte("PNGDATA")), "image/png"); err != nil {
		t.Fatal(err)
	}

	exists, size, err := appstorage.Exists(ctx, "public", "images/logo.png")
	if err != nil || !exists || size != 7 {
		t.Fatalf("expected public disk file to exist with size 7, got exists=%v size=%d err=%v", exists, size, err)
	}

	// Create published and unpublished documents with attachments
	pubDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Peraturan Publik",
		IsPublished:      true,
	}
	if err := model.Create(ctx, &pubDoc); err != nil {
		t.Fatal(err)
	}
	pubPath := "dokumen/published.pdf"
	pubAtt := models.DocumentAttachment{
		DocumentID: pubDoc.ID,
		Title:      "Lampiran Publik",
		FilePath:   &pubPath,
		Status:     1,
	}
	if err := model.Create(ctx, &pubAtt); err != nil {
		t.Fatal(err)
	}

	draftDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Peraturan Draft",
		IsPublished:      false,
	}
	if err := model.Create(ctx, &draftDoc); err != nil {
		t.Fatal(err)
	}
	draftPath := "dokumen/draft.pdf"
	draftAtt := models.DocumentAttachment{
		DocumentID: draftDoc.ID,
		Title:      "Lampiran Draft",
		FilePath:   &draftPath,
		Status:     1,
	}
	if err := model.Create(ctx, &draftAtt); err != nil {
		t.Fatal(err)
	}

	// Anonymous access to published file succeeds and increments download_count
	client.Get("/common/dokumen/published.pdf").AssertOK()
	updatedPub, err := model.Find[models.Document](ctx, pubDoc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedPub.DownloadCount != 1 {
		t.Fatalf("expected published document download_count to be 1, got %d", updatedPub.DownloadCount)
	}

	// Anonymous access to unpublished file is blocked (403 or 404)
	draftRes := client.Get("/common/dokumen/draft.pdf")
	if draftRes.Status != http.StatusForbidden && draftRes.Status != http.StatusNotFound {
		t.Fatalf("expected 403 or 404 for anonymous draft file access, got %d", draftRes.Status)
	}

	// Staff with documents.view can access unpublished file without incrementing download_count
	staff := client.Create(factories.User)
	tests.AssignRole(t, client, &staff, "reviewer", "documents.view")

	client.ActingAs(&staff).Get("/common/dokumen/draft.pdf").AssertOK()
	updatedDraft, err := model.Find[models.Document](ctx, draftDoc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedDraft.DownloadCount != 0 {
		t.Fatalf("expected draft document download_count to remain 0, got %d", updatedDraft.DownloadCount)
	}

	// Path traversal rejected
	travRes := client.Get("/common/dokumen/..%2F..%2F.env")
	if travRes.Status != http.StatusBadRequest && travRes.Status != http.StatusNotFound {
		t.Fatalf("expected 400 or 404 for traversal, got %d", travRes.Status)
	}

	// Feed endpoint serves from active disk
	if err := appstorage.Put(ctx, "local", "feed/document.json", bytes.NewReader([]byte(`[{"idData":"1"}]`)), "application/json"); err != nil {
		t.Fatal(err)
	}
	client.Get("/feed/document.json").AssertOK()
}

func TestPublicSiteLogoFileIsDownloadable(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	if err := appstorage.Put(ctx, "local", "dokumen/logo_jdihn.png", bytes.NewReader([]byte("PNGLOGO")), "image/png"); err != nil {
		t.Fatal(err)
	}

	logo := "logo_jdihn.png"
	setting := models.SiteSetting{Key: "logo-header", Value: &logo}
	if err := model.Create(ctx, &setting); err != nil {
		t.Fatal(err)
	}

	client.Get("/common/dokumen/logo_jdihn.png").AssertOK()
}

func TestUnpublishedAttachmentMatchingLogoFilenameStaysPrivate(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	logo := "logo_jdihn.png"
	if err := appstorage.Put(ctx, "local", "dokumen/"+logo, bytes.NewReader([]byte("SECRET")), "image/png"); err != nil {
		t.Fatal(err)
	}

	setting := models.SiteSetting{Key: "logo-header", Value: &logo}
	if err := model.Create(ctx, &setting); err != nil {
		t.Fatal(err)
	}

	draftDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Draft With Logo Filename",
		IsPublished:      false,
	}
	if err := model.Create(ctx, &draftDoc); err != nil {
		t.Fatal(err)
	}
	draftPath := "dokumen/" + logo
	draftAtt := models.DocumentAttachment{
		DocumentID: draftDoc.ID,
		Title:      "Lampiran Draft",
		FilePath:   &draftPath,
		Status:     1,
	}
	if err := model.Create(ctx, &draftAtt); err != nil {
		t.Fatal(err)
	}

	res := client.Get("/common/dokumen/" + logo)
	if res.Status != http.StatusForbidden && res.Status != http.StatusNotFound {
		t.Fatalf("expected 403 or 404 for unpublished attachment named like the site logo, got %d", res.Status)
	}
}

func TestPublicProfileImagesAreDownloadableAndReportedWhenPresent(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	if err := appstorage.Put(ctx, "local", "dokumen/sto_pusjdihn.png", bytes.NewReader([]byte("PNGSTO")), "image/png"); err != nil {
		t.Fatal(err)
	}

	present := "sto_pusjdihn.png"
	missing := "sop.png"
	for _, item := range []models.SiteSetting{
		{Key: "strukturjdih", Value: &present},
		{Key: "sop", Value: &missing},
	} {
		if err := model.Create(ctx, &item); err != nil {
			t.Fatal(err)
		}
	}

	client.Get("/common/dokumen/sto_pusjdihn.png").AssertOK()
	client.Get("/tentang-kami").AssertOK().AssertInertia("public/Profile").
		AssertPropCount("availableFiles", 1).
		AssertProp("availableFiles.0", "sto_pusjdihn.png")
}
