package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminDocumentsIndexPaginatesSearchesNomorAndFlashes(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	for i := 1; i <= 21; i++ {
		title := fmt.Sprintf("Dokumen Katalog %02d", i)
		doc := models.Document{
			DocumentTypeCode: models.DocumentTypeRegulation,
			Title:            title,
			IsPublished:      i%2 == 0,
			IsIntegrated:     true,
		}
		if err := model.Create(ctx, &doc); err != nil {
			t.Fatal(err)
		}
		if err := db.Table("document_regulations").Insert(ctx, db.Values{
			"document_id":       doc.ID,
			"regulation_number": fmt.Sprintf("NOMOR-%02d", i),
		}); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&adminUser).Get("/admin/documents").
		AssertOK().
		AssertInertia("admin/documents/Index").
		AssertProp("documents.per_page", 20).
		AssertProp("documents.total", 21).
		AssertPropCount("documents.data", 20)

	client.ActingAs(&adminUser).Get("/admin/documents?page=2").
		AssertOK().
		AssertInertia("admin/documents/Index").
		AssertPropCount("documents.data", 1)

	client.ActingAs(&adminUser).Get("/admin/documents?q=NOMOR-21").
		AssertOK().
		AssertInertia("admin/documents/Index").
		AssertPropCount("documents.data", 1).
		AssertProp("documents.data.0.nomor", "NOMOR-21")

	client.ActingAs(&adminUser).Get("/admin/documents?status=draft").
		AssertOK().
		AssertInertia("admin/documents/Index").
		AssertProp("filters.status", "draft")

	client.ActingAs(&adminUser).Get("/admin/documents?sort=title_asc").
		AssertOK().
		AssertInertia("admin/documents/Index").
		AssertProp("filters.sort", "title_asc").
		AssertProp("documents.data.0.title", "Dokumen Katalog 01")

	client.ActingAs(&adminUser).Upload("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {"9"},
		"title":              {"Peraturan Uji Flash Draft"},
		"publication_year":   {"2026"},
		"regulation_number":  {"UJI-FLASH-1"},
		"enacted_date":       {"2026-01-15"},
		"legal_status":       {"Berlaku"},
	}, webtest.File{
		Field:   "file",
		Name:    "uji-flash.pdf",
		Content: []byte("%PDF-1.1\n1 0 obj<<>>endobj\ntrailer<>\n%%EOF\n"),
	}).AssertRedirect("/admin/documents").
		AssertInertia("admin/documents/Index").
		AssertFlash("toast", "Dokumen disimpan sebagai Draft. Berkas belum tampil di portal publik.")

	client.ActingAs(&adminUser).Get("/admin/documents?year=2026").
		AssertOK().
		AssertInertia("admin/documents/Index").
		AssertPropCount("documents.data", 1).
		AssertProp("documents.data.0.legal_status", "Berlaku").
		AssertProp("documents.data.0.attachment_count", 1)

	createdDoc, err := model.Query[models.Document]().WhereEq("title", "Peraturan Uji Flash Draft").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&adminUser).Post(fmt.Sprintf("/admin/documents/%d/toggle-publish", createdDoc.ID), url.Values{}).
		AssertRedirect("/admin/documents").
		AssertFlash("toast", "Dokumen berhasil diverifikasi dan dipublikasikan")
}
