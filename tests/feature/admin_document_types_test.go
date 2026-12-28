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

	item, err := model.Query[models.DocumentType]().WhereEq("name", "UNDANG-UNDANG").First(ctx)
	if err != nil {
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
		AssertStatus(http.StatusForbidden)
	client.ActingAs(&adminUser).Get(fmt.Sprintf("/tipe-dokumen/view?id=%d", item.ID)).
		AssertRedirect(fmt.Sprintf("/admin/document-types/%d", item.ID)).
		AssertOK().
		AssertInertia("admin/document-types/Show")
	client.ActingAs(&adminUser).Get(fmt.Sprintf("/tipe-dokumen/update?id=%d", item.ID)).
		AssertRedirect(fmt.Sprintf("/admin/document-types/%d/edit", item.ID)).
		AssertStatus(http.StatusForbidden)
}

func TestAdminDocumentTypesAreViewOnly(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	item, err := model.Query[models.DocumentType]().WhereEq("name", "UNDANG-UNDANG").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Get("/admin/document-types").AssertOK()
	client.ActingAs(&adminUser).Post("/admin/document-types", url.Values{
		"code": {"UU"}, "name": {"Undang-Undang"}, "abbreviation": {"UU"},
	}).AssertStatus(http.StatusForbidden)
	client.AssertDatabaseMissing("document_types", db.Values{"name": "Undang-Undang"})

	client.ActingAs(&adminUser).Get("/admin/document-types").
		AssertOK().
		AssertInertia("admin/document-types/Index").
		AssertProp("filters.q", "")

	client.ActingAs(&adminUser).Get("/admin/document-types?q=UNDANG-UNDANG").
		AssertOK().
		AssertInertia("admin/document-types/Index").
		AssertProp("filters.q", "UNDANG-UNDANG")

	client.ActingAs(&adminUser).Get(fmt.Sprintf("/admin/document-types/%d", item.ID)).
		AssertOK().
		AssertInertia("admin/document-types/Show").
		AssertProp("document_type.name", "UNDANG-UNDANG")

	client.ActingAs(&adminUser).Get("/admin/document-types/create").
		AssertStatus(http.StatusForbidden)
	client.ActingAs(&adminUser).Get(fmt.Sprintf("/admin/document-types/%d/edit", item.ID)).
		AssertStatus(http.StatusForbidden)

	client.ActingAs(&adminUser).Put(fmt.Sprintf("/admin/document-types/%d", item.ID), url.Values{
		"code":         {item.Code},
		"name":         {"Undang-Undang Dasar"},
		"abbreviation": {"UUD"},
		"status":       {"Tidak Publish"},
	}).AssertStatus(http.StatusForbidden)
	client.Refresh(&item)
	if item.Name != "UNDANG-UNDANG" {
		t.Fatalf("expected catalog name to stay UNDANG-UNDANG, got %q", item.Name)
	}

	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/document-types/%d", item.ID)).
		AssertStatus(http.StatusForbidden)
	client.AssertDatabaseHas("document_types", db.Values{"id": item.ID, "name": "UNDANG-UNDANG"})
}

func TestAdminDocumentTypesIndexReflectsMasterStatus(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	total, err := model.Query[models.DocumentType]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	masterCount, err := model.Query[models.DocumentType]().WhereEq("status", "master").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total == 0 || masterCount != total {
		t.Fatalf("expected every seeded catalog row to use status master, total=%d master=%d", total, masterCount)
	}

	item, err := model.Query[models.DocumentType]().WhereEq("name", "UNDANG-UNDANG").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if item.Status == nil || *item.Status != "master" {
		t.Fatalf("expected UNDANG-UNDANG status master, got %#v", item.Status)
	}

	client.ActingAs(&adminUser).Get("/admin/document-types").
		AssertOK().
		AssertInertia("admin/document-types/Index").
		AssertProp("summary.total", float64(total)).
		AssertProp("summary.published", float64(masterCount)).
		AssertProp("summary.unpublished", float64(0)).
		AssertProp("document_types.0.status", "master")

	client.ActingAs(&adminUser).Get(fmt.Sprintf("/admin/document-types/%d", item.ID)).
		AssertOK().
		AssertInertia("admin/document-types/Show").
		AssertProp("document_type.status", "master")
}
