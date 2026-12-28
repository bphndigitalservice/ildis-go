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
	"app/services/documenttypes"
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

	if err := documenttypes.Seed(ctx); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Get("/admin/documents/create").
		AssertOK().
		AssertInertia("admin/documents/Form")

	client.ActingAs(&adminUser).Post("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"title":              {"Undang-Undang Tanpa Jenis"},
		"publication_year":   {"2026"},
	}).AssertInvalid("document_type_id")

	client.ActingAs(&adminUser).Post("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {"77"},
		"title":              {"Jenis dari tipe lain"},
		"publication_year":   {"2026"},
	}).AssertInvalid("document_type_id")

	client.ActingAs(&adminUser).Post("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {"7"},
		"title":              {"UUD tanpa bentuk"},
		"publication_year":   {"2026"},
	}).AssertInvalid("document_type_id")

	client.ActingAs(&adminUser).Upload("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {"64"},
		"title":              {"Peraturan Bupati Contoh"},
		"publication_year":   {"2026"},
		"regulation_number":  {"1"},
		"enacted_date":       {"2026-02-01"},
		"legal_status":       {"Berlaku"},
	}, pdfUpload()).AssertRedirect("/admin/documents")

	doc, err := model.Query[models.Document]().WhereEq("title", "Peraturan Bupati Contoh").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if doc.DocumentTypeID == nil || *doc.DocumentTypeID != 64 {
		t.Fatalf("expected document_type_id 64, got %#v", doc.DocumentTypeID)
	}

	client.ActingAs(&adminUser).Upload("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {"1294"},
		"title":              {"Peraturan Sekjen DPR Contoh"},
		"publication_year":   {"2026"},
		"regulation_number":  {"2"},
		"enacted_date":       {"2026-02-01"},
		"legal_status":       {"Berlaku"},
	}, pdfUpload()).AssertRedirect("/admin/documents")

	sekjen, err := model.Query[models.Document]().WhereEq("title", "Peraturan Sekjen DPR Contoh").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sekjen.DocumentTypeID == nil || *sekjen.DocumentTypeID != 1294 {
		t.Fatalf("expected document_type_id 1294, got %#v", sekjen.DocumentTypeID)
	}

	client.ActingAs(&adminUser).Upload("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {strconv.FormatInt(22, 10)},
		"title":              {"UUD 1945 Naskah Satu"},
		"publication_year":   {"1945"},
		"regulation_number":  {"UUD"},
		"enacted_date":       {"1945-08-18"},
		"legal_status":       {"Berlaku"},
	}, pdfUpload()).AssertRedirect("/admin/documents")

	client.ActingAs(&adminUser).Upload("/admin/documents", url.Values{
		"document_type_code": {"2"},
		"document_type_id":   {"77"},
		"title":              {"Buku Hukum Tanpa Penerbit"},
		"publication_year":   {"2020"},
		"publication_place":  {"Jakarta"},
		"acquisition_source": {"Beli"},
	}, pdfUpload()).AssertInvalid("publisher")
}
