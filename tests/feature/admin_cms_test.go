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
	client.ActingAs(&adminUser).Get("/admin/reference").AssertRedirect("/admin/reference/legal-fields")
	client.ActingAs(&adminUser).Get("/admin/reference/legal-fields").AssertOK().AssertInertia("admin/reference/LegalFields")
	client.ActingAs(&adminUser).Get("/admin/cms").AssertRedirect("/admin/cms/news")
	client.ActingAs(&adminUser).Get("/admin/cms/news").AssertOK().AssertInertia("admin/cms/News")
	client.ActingAs(&adminUser).Get("/admin/cms/settings").AssertRedirect("/admin/cms/settings/identitas")
	client.ActingAs(&adminUser).Get("/admin/cms/settings/identitas").AssertOK().AssertInertia("admin/cms/Settings")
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

func TestAdminLegislationFormationParity(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	monoRoot := models.DocumentType{
		Code:         "2",
		Name:         "MONOGRAFI HUKUM",
		Abbreviation: "MONOGRAFI",
	}
	if err := model.Create(ctx, &monoRoot); err != nil {
		t.Fatal(err)
	}

	group := models.DocumentGroupLegislationFormation
	slugNA := "naskah-akademik"
	slugRancangan := "rancangan-puu"

	naType := models.DocumentType{
		Code:               "2:77",
		ParentID:           &monoRoot.ID,
		Name:               "NASKAH AKADEMIK",
		Abbreviation:       "NASKAH AKADEMIK",
		DocumentGroupLabel: &group,
		Slug:               &slugNA,
	}
	if err := model.Create(ctx, &naType); err != nil {
		t.Fatal(err)
	}
	rancanganType := models.DocumentType{
		Code:               "1:84",
		ParentID:           &monoRoot.ID,
		Name:               "RANCANGAN PERATURAN PERUNDANG-UNDANGAN",
		Abbreviation:       "RANCANGAN",
		DocumentGroupLabel: &group,
		Slug:               &slugRancangan,
	}
	if err := model.Create(ctx, &rancanganType); err != nil {
		t.Fatal(err)
	}
	rancanganChild := models.DocumentType{
		Code:         "2:84:93",
		ParentID:     &rancanganType.ID,
		Name:         "RANCANGAN PERATURAN DAERAH",
		Abbreviation: "RAPERDA",
	}
	if err := model.Create(ctx, &rancanganChild); err != nil {
		t.Fatal(err)
	}
	otherType := models.DocumentType{
		Code:         "2:75",
		Name:         "BUKU HUKUM",
		Abbreviation: "BUKU HUKUM",
	}
	if err := model.Create(ctx, &otherType); err != nil {
		t.Fatal(err)
	}

	year2026 := "2026"
	year2025 := "2025"
	naDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeMonograph,
		DocumentTypeID:   &naType.ID,
		Title:            "NA RUU Keamanan Siber",
		PublicationYear:  &year2026,
		IsPublished:      false,
	}
	if err := model.Create(ctx, &naDoc); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_publications").Insert(ctx, db.Values{
		"document_id":        naDoc.ID,
		"acquisition_source": "BPHN",
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_subjects").Insert(ctx, db.Values{
		"document_id":  naDoc.ID,
		"subject":      "Keamanan Siber",
		"subject_type": "Subjek",
		"subject_kind": "Umum",
	}); err != nil {
		t.Fatal(err)
	}

	raperdaDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeMonograph,
		DocumentTypeID:   &rancanganChild.ID,
		Title:            "Raperda Ruang Terbuka Hijau",
		PublicationYear:  &year2025,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &raperdaDoc); err != nil {
		t.Fatal(err)
	}

	otherDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeMonograph,
		DocumentTypeID:   &otherType.ID,
		Title:            "Buku Hukum Dagang",
		PublicationYear:  &year2026,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &otherDoc); err != nil {
		t.Fatal(err)
	}

	// Admin index lists only clustered documents (unverified first), exposes sidebar legislationTypes & clustered_types
	client.ActingAs(&adminUser).Get("/admin/legislation").
		AssertOK().
		AssertInertia("admin/legislation/Index").
		AssertPropCount("legislationTypes", 2).
		AssertPropCount("clustered_types", 2).
		AssertProp("draft_count", float64(1)).
		AssertProp("published_count", float64(1)).
		AssertProp("documents.total", float64(2)).
		AssertProp("documents.data.0.title", "NA RUU Keamanan Siber").
		AssertProp("documents.data.0.acquisition_source", "BPHN").
		AssertProp("documents.data.0.subjects", "Keamanan Siber")

	// Filter by type_id (parent includes child type documents)
	client.ActingAs(&adminUser).Get(fmt.Sprintf("/admin/legislation?type_id=%d", rancanganType.ID)).
		AssertOK().
		AssertInertia("admin/legislation/Index").
		AssertProp("active_type.slug", "rancangan-puu").
		AssertProp("documents.total", float64(1)).
		AssertProp("documents.data.0.title", "Raperda Ruang Terbuka Hijau")

	// Filter by status=draft & subject search
	client.ActingAs(&adminUser).Get("/admin/legislation?status=draft&q=Siber").
		AssertOK().
		AssertInertia("admin/legislation/Index").
		AssertProp("documents.total", float64(1))

	// Toggle publish (verify)
	client.ActingAs(&adminUser).Post(fmt.Sprintf("/admin/legislation/documents/%d/toggle-publish", naDoc.ID), nil).
		AssertRedirect("/admin/legislation")
	client.Refresh(&naDoc)
	if !naDoc.IsPublished {
		t.Fatal("expected document to be published after toggle")
	}

	// Delete clustered document
	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/legislation/documents/%d", naDoc.ID)).
		AssertRedirect("/admin/legislation")
	client.AssertDatabaseMissing("documents", db.Values{"id": naDoc.ID})

	// Create form under /admin/legislation/create auto-selects document type from ?type_id
	client.ActingAs(&adminUser).Get(fmt.Sprintf("/admin/legislation/create?type_id=%d", naType.ID)).
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertProp("form_context.default_type_code", float64(models.DocumentTypeMonograph)).
		AssertProp("form_context.default_document_type_id", float64(naType.ID)).
		AssertProp("form_context.back_href", fmt.Sprintf("/admin/legislation?type_id=%d", naType.ID)).
		AssertProp("form_context.submit_url", fmt.Sprintf("/admin/legislation/documents?type_id=%d", naType.ID))

	// Store under /admin/legislation/documents reuses document validation & redirects back to filtered type
	client.ActingAs(&adminUser).Upload(fmt.Sprintf("/admin/legislation/documents?type_id=%d", naType.ID), url.Values{
		"document_type_code": {"2"},
		"document_type_id":   {fmt.Sprintf("%d", naType.ID)},
		"title":              {"NA RUU Perlindungan Konsumen"},
		"publication_year":   {"2026"},
		"publication_place":  {"Jakarta"},
		"publisher":          {"BPHN"},
		"acquisition_source": {"Hibah"},
		"teu":                {"BPHN"},
	}, webtest.File{
		Field:   "file",
		Name:    "na-konsumen.pdf",
		Content: []byte("%PDF-1.1\n1 0 obj<<>>endobj\ntrailer<>\n%%EOF\n"),
	}).AssertRedirect(fmt.Sprintf("/admin/legislation?type_id=%d", naType.ID))

	createdNA, err := model.Query[models.Document]().WhereEq("title", "NA RUU Perlindungan Konsumen").First(ctx)
	if err != nil {
		t.Fatalf("expected created PUU document: %v", err)
	}

	// Edit under /admin/legislation/documents/{id}/edit reuses Form with Pembentukan PUU context
	client.ActingAs(&adminUser).Get(fmt.Sprintf("/admin/legislation/documents/%d/edit?type_id=%d", createdNA.ID, naType.ID)).
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertProp("form_context.back_href", fmt.Sprintf("/admin/legislation?type_id=%d", naType.ID)).
		AssertProp("form_context.attachments_base_url", "/admin/legislation/documents")

	// Non-legislation documents must not be accessible through /admin/legislation/documents/*
	client.ActingAs(&adminUser).Get(fmt.Sprintf("/admin/legislation/documents/%d/edit", otherDoc.ID)).
		AssertStatus(http.StatusNotFound)
	client.ActingAs(&adminUser).Post(fmt.Sprintf("/admin/legislation/documents/%d/toggle-publish", otherDoc.ID), nil).
		AssertStatus(http.StatusNotFound)
	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/legislation/documents/%d", otherDoc.ID)).
		AssertStatus(http.StatusNotFound)
	client.AssertDatabaseHas("documents", db.Values{"id": otherDoc.ID, "is_published": true})

	// Creating a non-legislation document via /admin/legislation/documents must be rejected
	client.ActingAs(&adminUser).Upload("/admin/legislation/documents", url.Values{
		"document_type_code": {"2"},
		"document_type_id":   {fmt.Sprintf("%d", otherType.ID)},
		"title":              {"Buku Non PUU"},
		"publication_year":   {"2026"},
		"publication_place":  {"Jakarta"},
		"publisher":          {"BPHN"},
		"acquisition_source": {"Hibah"},
	}, webtest.File{
		Field:   "file",
		Name:    "non-puu.pdf",
		Content: []byte("%PDF-1.1\n1 0 obj<<>>endobj\ntrailer<>\n%%EOF\n"),
	}).AssertInvalid("document_type_id")

	// External Referer header must not cause an open redirect
	client.ActingAs(&adminUser).
		WithHeader("Referer", "https://evil.example/phish").
		Post(fmt.Sprintf("/admin/legislation/documents/%d/toggle-publish", createdNA.ID), nil).
		AssertRedirect("/admin/legislation")
}
