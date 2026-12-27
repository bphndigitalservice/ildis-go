package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminDocumentTypesRequireAuthAndPermission(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin/document-types").AssertRedirect("/login")

	plainUser := client.Create(factories.User)
	client.ActingAs(&plainUser).Get("/admin/document-types").AssertStatus(http.StatusForbidden)

	officer := client.Create(factories.User)
	tests.AssignRole(t, client, &officer, "Regulation Officer", "documents.view", "documents.manage")
	client.ActingAs(&officer).Get("/admin/document-types").AssertOK().AssertInertia("admin/document-types/Index")
}

func TestLegacyTipeDokumenUrlsRedirect(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	item := models.DocumentType{
		Code:         "LEGACY",
		Name:         "Tipe Legacy",
		Abbreviation: "LEG",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &item); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Get("/tipe-dokumen").
		AssertRedirect("/admin/document-types").
		AssertOK().
		AssertInertia("admin/document-types/Index")
	client.ActingAs(&adminUser).Get("/tipe-dokumen/index").
		AssertRedirect("/admin/document-types").
		AssertOK().
		AssertInertia("admin/document-types/Index")
	client.ActingAs(&adminUser).Get("/tipe-dokumen/create").
		AssertRedirect("/admin/document-types/create").
		AssertOK().
		AssertInertia("admin/document-types/Form")
	client.ActingAs(&adminUser).Get(fmt.Sprintf("/tipe-dokumen/view?id=%d", item.ID)).
		AssertRedirect(fmt.Sprintf("/admin/document-types/%d", item.ID)).
		AssertOK().
		AssertInertia("admin/document-types/Show")
	client.ActingAs(&adminUser).Get(fmt.Sprintf("/tipe-dokumen/update?id=%d", item.ID)).
		AssertRedirect(fmt.Sprintf("/admin/document-types/%d/edit", item.ID)).
		AssertOK().
		AssertInertia("admin/document-types/Form")
}

func TestAdminDocumentTypesCrudSearchAndDeleteGuard(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	root := models.DocumentType{
		Code:         "PERATURAN",
		Name:         "Peraturan Perundang-undangan",
		Abbreviation: "PUU",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &root); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Get("/admin/document-types").
		AssertOK().
		AssertInertia("admin/document-types/Index").
		AssertProp("filters.q", "")

	client.ActingAs(&adminUser).Get("/admin/document-types/create").
		AssertOK().
		AssertInertia("admin/document-types/Form")

	client.ActingAs(&adminUser).Post("/admin/document-types", url.Values{
		"code":         {""},
		"name":         {""},
		"abbreviation": {""},
	}).AssertInvalid("code")

	createResponse := client.ActingAs(&adminUser).Post("/admin/document-types", url.Values{
		"code":         {"UU"},
		"parent_id":    {fmt.Sprintf("%d", root.ID)},
		"name":         {"Undang-Undang"},
		"abbreviation": {"UU"},
		"status":       {"Publish"},
	})

	created, err := model.Query[models.DocumentType]().WhereEq("code", "UU").First(ctx)
	if err != nil {
		t.Fatalf("created document type not found: %v", err)
	}
	createResponse.AssertRedirect(fmt.Sprintf("/admin/document-types/%d", created.ID))
	if created.ParentID == nil || *created.ParentID != root.ID {
		t.Fatalf("expected parent_id %d, got %#v", root.ID, created.ParentID)
	}
	if created.Name != "Undang-Undang" || created.Abbreviation != "UU" {
		t.Fatalf("unexpected created document type: %+v", created)
	}

	client.ActingAs(&adminUser).Get(fmt.Sprintf("/admin/document-types/%d", created.ID)).
		AssertOK().
		AssertInertia("admin/document-types/Show").
		AssertProp("document_type.name", "Undang-Undang")

	client.ActingAs(&adminUser).Get(fmt.Sprintf("/admin/document-types/%d/edit", created.ID)).
		AssertOK().
		AssertInertia("admin/document-types/Form")

	client.ActingAs(&adminUser).Put(fmt.Sprintf("/admin/document-types/%d", created.ID), url.Values{
		"code":         {"UU"},
		"parent_id":    {fmt.Sprintf("%d", root.ID)},
		"name":         {"Undang-Undang Dasar"},
		"abbreviation": {"UUD"},
		"status":       {"Tidak Publish"},
	}).AssertRedirect(fmt.Sprintf("/admin/document-types/%d", created.ID))

	client.Refresh(&created)
	if created.Name != "Undang-Undang Dasar" || created.Abbreviation != "UUD" {
		t.Fatalf("expected updated document type, got %+v", created)
	}
	if created.Status == nil || *created.Status != "Tidak Publish" {
		t.Fatalf("expected status Tidak Publish, got %#v", created.Status)
	}

	client.ActingAs(&adminUser).Get("/admin/document-types?q=UUD").
		AssertOK().
		AssertInertia("admin/document-types/Index").
		AssertProp("filters.q", "UUD").
		AssertProp("summary.total", float64(2)).
		AssertProp("document_types.0.name", "Peraturan Perundang-undangan").
		AssertProp("document_types.0.children_count", float64(1)).
		AssertProp("document_types.1.name", "Undang-Undang Dasar").
		AssertProp("document_types.1.depth", float64(1))

	doc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		DocumentTypeID:   &created.ID,
		Title:            "UU Administrasi",
		IsPublished:      true,
	}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/document-types/%d", created.ID)).
		AssertRedirect("/admin/document-types")
	client.AssertDatabaseHas("document_types", db.Values{"id": created.ID})

	if err := model.Delete(ctx, &doc); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/document-types/%d", created.ID)).
		AssertRedirect("/admin/document-types")
	client.AssertDatabaseMissing("document_types", db.Values{"id": created.ID})
}

func TestAdminDocumentTypesRejectSelfParentAndChildDelete(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	root := models.DocumentType{Code: "MONOGRAFI", Name: "Monografi Hukum", Abbreviation: "MH", IsIntegrated: true}
	if err := model.Create(ctx, &root); err != nil {
		t.Fatal(err)
	}
	child := models.DocumentType{Code: "BUKU", ParentID: &root.ID, Name: "Buku Hukum", Abbreviation: "BH", IsIntegrated: true}
	if err := model.Create(ctx, &child); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Put(fmt.Sprintf("/admin/document-types/%d", root.ID), url.Values{
		"code":         {"MONOGRAFI"},
		"parent_id":    {fmt.Sprintf("%d", root.ID)},
		"name":         {"Monografi Hukum"},
		"abbreviation": {"MH"},
		"status":       {"Publish"},
	}).AssertInvalid("parent_id")

	grandchild := models.DocumentType{Code: "BUKU-REF", ParentID: &child.ID, Name: "Buku Referensi", Abbreviation: "BR", IsIntegrated: true}
	if err := model.Create(ctx, &grandchild); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Put(fmt.Sprintf("/admin/document-types/%d", root.ID), url.Values{
		"code":         {"MONOGRAFI"},
		"parent_id":    {fmt.Sprintf("%d", child.ID)},
		"name":         {"Monografi Hukum"},
		"abbreviation": {"MH"},
		"status":       {"Publish"},
	}).AssertInvalid("parent_id")

	client.ActingAs(&adminUser).Put(fmt.Sprintf("/admin/document-types/%d", root.ID), url.Values{
		"code":         {"MONOGRAFI"},
		"parent_id":    {fmt.Sprintf("%d", grandchild.ID)},
		"name":         {"Monografi Hukum"},
		"abbreviation": {"MH"},
		"status":       {"Publish"},
	}).AssertInvalid("parent_id")

	client.ActingAs(&adminUser).Post("/admin/document-types", url.Values{
		"code":         {"JURNAL"},
		"parent_id":    {fmt.Sprintf("%d", root.ID)},
		"name":         {"Jurnal Hukum"},
		"abbreviation": {"JH"},
		"status":       {"Publish"},
		"return_to":    {"index"},
	}).AssertRedirect("/admin/document-types")

	client.ActingAs(&adminUser).Get(fmt.Sprintf("/admin/document-types/%d", root.ID)).
		AssertOK().
		AssertInertia("admin/document-types/Show").
		AssertProp("children_count", float64(2))

	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/document-types/%d", root.ID)).
		AssertRedirect("/admin/document-types")
	client.AssertDatabaseHas("document_types", db.Values{"id": root.ID})
}
