package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func pdfUpload() webtest.File {
	return webtest.File{
		Field:   "file",
		Name:    "naskah.pdf",
		Content: []byte("%PDF-1.1\n1 0 obj<<>>endobj\ntrailer<>\n%%EOF\n"),
	}
}

func TestAdminDocumentsRequireSubtypeAfterType(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	root := models.DocumentType{
		Code:         "1",
		Name:         "Peraturan Perundang-undangan",
		Abbreviation: "PUU",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &root); err != nil {
		t.Fatal(err)
	}

	monografi := models.DocumentType{
		Code:         "2",
		Name:         "Monografi Hukum",
		Abbreviation: "MH",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &monografi); err != nil {
		t.Fatal(err)
	}

	jenis := models.DocumentType{
		Code:         "UU",
		ParentID:     &root.ID,
		Name:         "Undang-Undang",
		Abbreviation: "UU",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &jenis); err != nil {
		t.Fatal(err)
	}

	buku := models.DocumentType{
		Code:         "BUKU",
		ParentID:     &monografi.ID,
		Name:         "Buku Hukum",
		Abbreviation: "BH",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &buku); err != nil {
		t.Fatal(err)
	}

	bentukParent := models.DocumentType{
		Code:         "UUD",
		ParentID:     &root.ID,
		Name:         "Undang-Undang Dasar",
		Abbreviation: "UUD",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &bentukParent); err != nil {
		t.Fatal(err)
	}
	bentuk := models.DocumentType{
		Code:         "UUD1945",
		ParentID:     &bentukParent.ID,
		Name:         "UUD 1945",
		Abbreviation: "UUD 1945",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &bentuk); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Get("/admin/documents/create").
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertPropCount("document_types", 6)

	client.ActingAs(&adminUser).Post("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"title":              {"Undang-Undang Tanpa Jenis"},
		"publication_year":   {"2026"},
	}).AssertInvalid("document_type_id")

	client.ActingAs(&adminUser).Post("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {strconv.FormatInt(buku.ID, 10)},
		"title":              {"Jenis dari tipe lain"},
		"publication_year":   {"2026"},
	}).AssertInvalid("document_type_id")

	client.ActingAs(&adminUser).Post("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {strconv.FormatInt(bentukParent.ID, 10)},
		"title":              {"UUD tanpa bentuk"},
		"publication_year":   {"2026"},
	}).AssertInvalid("document_type_id")

	client.ActingAs(&adminUser).Post("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {strconv.FormatInt(jenis.ID, 10)},
		"title":              {"Undang-Undang Tanpa File"},
		"publication_year":   {"2026"},
		"regulation_number":  {"1/2026"},
		"enacted_date":       {"2026-02-01"},
		"legal_status":       {"Berlaku"},
	}).AssertInvalid("file")

	client.ActingAs(&adminUser).Upload("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {strconv.FormatInt(jenis.ID, 10)},
		"title":              {"Undang-Undang Tanpa Status"},
		"publication_year":   {"2026"},
		"regulation_number":  {"11/2026"},
		"enacted_date":       {"2026-02-01"},
	}, pdfUpload()).AssertInvalid("legal_status")

	client.ActingAs(&adminUser).Upload("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {strconv.FormatInt(jenis.ID, 10)},
		"title":              {"Undang-Undang Cipta Kerja"},
		"publication_year":   {"2026"},
		"regulation_number":  {"11/2026"},
		"enacted_date":       {"2026-02-01"},
		"legal_status":       {"Berlaku"},
	}, pdfUpload()).AssertRedirect("/admin/documents")

	doc, err := model.Query[models.Document]().WhereEq("title", "Undang-Undang Cipta Kerja").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if doc.DocumentTypeID == nil || *doc.DocumentTypeID != jenis.ID {
		t.Fatalf("expected document_type_id %d, got %#v", jenis.ID, doc.DocumentTypeID)
	}
	attCount, err := model.Query[models.DocumentAttachment]().WhereEq("document_id", doc.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if attCount == 0 {
		t.Fatal("expected required dokumen hukum file to be stored as an attachment")
	}

	client.ActingAs(&adminUser).Upload("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {strconv.FormatInt(bentuk.ID, 10)},
		"title":              {"UUD 1945 Naskah Satu"},
		"publication_year":   {"1945"},
		"regulation_number":  {"UUD"},
		"enacted_date":       {"1945-08-18"},
		"legal_status":       {"Berlaku"},
	}, pdfUpload()).AssertRedirect("/admin/documents")

	client.ActingAs(&adminUser).Upload("/admin/documents", url.Values{
		"document_type_code": {"2"},
		"document_type_id":   {strconv.FormatInt(buku.ID, 10)},
		"title":              {"Buku Hukum Tanpa Penerbit"},
		"publication_year":   {"2020"},
		"publication_place":  {"Jakarta"},
		"acquisition_source": {"Beli"},
	}, pdfUpload()).AssertInvalid("publisher")
}
