package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	appstorage "app/services/storage"
	"app/tests"
)

func TestAdminCmsAuthCrudUploadPublishAndFeedTrigger(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	// Unauthenticated requests redirect to /login
	client.Get("/admin").AssertRedirect("/login")
	client.Get("/admin/documents").AssertRedirect("/login")

	// User without permissions gets 403 on protected admin resources
	plainUser := client.Create(factories.User)
	client.ActingAs(&plainUser).Get("/admin/documents").AssertStatus(http.StatusForbidden)
	client.ActingAs(&plainUser).Get("/admin/users").AssertStatus(http.StatusForbidden)

	// Create superadmin user
	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	// Admin dashboard & section index pages render
	client.ActingAs(&adminUser).Get("/admin").AssertOK().AssertInertia("admin/Dashboard")
	client.ActingAs(&adminUser).Get("/admin/documents").AssertOK().AssertInertia("admin/documents/Index")
	client.ActingAs(&adminUser).Get("/admin/legislation").AssertOK().AssertInertia("admin/legislation/Index")
	client.ActingAs(&adminUser).Get("/admin/reference").AssertRedirect("/admin/reference/taxonomy")
	client.ActingAs(&adminUser).Get("/admin/reference/taxonomy").AssertOK().AssertInertia("admin/reference/Taxonomy")
	client.ActingAs(&adminUser).Get("/admin/reference/legal-fields").AssertOK().AssertInertia("admin/reference/LegalFields")
	client.ActingAs(&adminUser).Get("/admin/cms").AssertRedirect("/admin/cms/news")
	client.ActingAs(&adminUser).Get("/admin/cms/news").AssertOK().AssertInertia("admin/cms/News")
	client.ActingAs(&adminUser).Get("/admin/cms/settings").AssertOK().AssertInertia("admin/cms/Settings")
	client.ActingAs(&adminUser).Get("/admin/users").AssertOK().AssertInertia("admin/users/Index")
	client.ActingAs(&adminUser).Get("/admin/reports").AssertOK().AssertInertia("admin/reports/Index")

	// Create document via POST /admin/documents -> generates slug, search_vector, and activity_logs
	client.ActingAs(&adminUser).Upload("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"title":              {"Peraturan Menteri Keuangan Tentang Audit Digital"},
		"publication_year":   {"2026"},
		"regulation_number":  {"PMK-10/2026"},
		"enacted_date":       {"2026-01-15"},
		"legal_status":       {"Berlaku"},
	}, webtest.File{
		Field:   "file",
		Name:    "pmk-10-2026.pdf",
		Content: []byte("%PDF-1.1\n1 0 obj<<>>endobj\ntrailer<>\n%%EOF\n"),
	}).AssertRedirect("/admin/documents")

	doc, err := model.Query[models.Document]().WhereEq("title", "Peraturan Menteri Keuangan Tentang Audit Digital").First(ctx)
	if err != nil {
		t.Fatalf("created document not found: %v", err)
	}
	if doc.Slug == nil || *doc.Slug == "" {
		t.Fatal("expected generated slug on created document")
	}
	createdAtt, err := model.Query[models.DocumentAttachment]().WhereEq("document_id", doc.ID).First(ctx)
	if err != nil {
		t.Fatalf("expected required dokumen hukum file on create: %v", err)
	}
	if createdAtt.FilePath == nil || *createdAtt.FilePath == "" {
		t.Fatal("expected created document attachment file_path")
	}

	hasVector, err := db.SelectOne[bool](ctx, `SELECT search_vector IS NOT NULL FROM documents WHERE id = ?`, doc.ID)
	if err != nil || !hasVector {
		t.Fatalf("expected search_vector populated on create, hasVector=%v err=%v", hasVector, err)
	}
	client.AssertDatabaseHas("activity_logs", db.Values{"document_id": doc.ID, "action": "create"})

	// Upload attachment -> stores under dokumen/<file> via active disk
	client.ActingAs(&adminUser).Upload(fmt.Sprintf("/admin/documents/%d/attachments", doc.ID),
		url.Values{"title": {"Salinan Resmi PMK"}},
		webtest.FakeFile("file", "pmk-10-2026.pdf", 128),
	).AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", doc.ID))

	att, err := model.Query[models.DocumentAttachment]().WhereEq("document_id", doc.ID).First(ctx)
	if err != nil {
		t.Fatalf("attachment record not created: %v", err)
	}
	if att.FilePath == nil || *att.FilePath == "" {
		t.Fatal("expected attachment file_path to be set")
	}
	exists, _, err := appstorage.Exists(ctx, "local", *att.FilePath)
	if err != nil || !exists {
		t.Fatalf("expected uploaded file %q to exist on active disk", *att.FilePath)
	}

	client.ActingAs(&adminUser).Put(fmt.Sprintf("/admin/documents/%d", doc.ID), url.Values{
		"document_type_code": {"1"},
		"title":              {"Peraturan Menteri Keuangan Tentang Audit Digital"},
		"publication_year":   {"2026"},
		"regulation_number":  {"PMK-10/2026"},
		"enacted_date":       {"2026-01-15"},
		"legal_status":       {"Berlaku"},
		"is_published":       {"1"},
	}).AssertRedirect(fmt.Sprintf("/admin/documents/%d/edit", doc.ID))

	client.Refresh(&doc)
	if !doc.IsPublished {
		t.Fatal("expected document is_published=true after update")
	}

	// Manual feed trigger regenerates feed/document.json
	client.ActingAs(&adminUser).Post("/admin/reports/feed", nil).AssertOK()
	feedExists, _, err := appstorage.Exists(ctx, "local", "feed/document.json")
	if err != nil || !feedExists {
		t.Fatalf("expected feed/document.json to exist after manual trigger, exists=%v err=%v", feedExists, err)
	}
}

func TestAdminDocumentsCanBeSearchedByKeyword(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	teslaTEU := "Badan Tesla"
	otherTEU := "Lainnya"
	tesla := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Tesla Regulation",
		TEU:              &teslaTEU,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &tesla); err != nil {
		t.Fatal(err)
	}
	other := models.Document{
		DocumentTypeCode: models.DocumentTypeMonograph,
		Title:            "Unrelated Monograph",
		TEU:              &otherTEU,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &other); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Get("/admin/documents?q=tesla").
		AssertOK().
		AssertInertia("admin/documents/Index").
		AssertProp("filters.q", "tesla").
		AssertPropCount("documents.data", 1).
		AssertProp("documents.data.0.title", "Tesla Regulation")
}
