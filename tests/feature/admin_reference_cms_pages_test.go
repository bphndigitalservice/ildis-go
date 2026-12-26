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

func TestAdminReferenceAndCmsPagesRequireAuth(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin/reference/taxonomy").AssertRedirect("/login")
	client.Get("/admin/reference/legal-fields").AssertRedirect("/login")
	client.Get("/admin/cms/news").AssertRedirect("/login")
	client.Get("/admin/cms/settings").AssertRedirect("/login")

	plainUser := client.Create(factories.User)
	client.ActingAs(&plainUser).Get("/admin/reference/taxonomy").AssertStatus(http.StatusForbidden)
	client.ActingAs(&plainUser).Get("/admin/cms/news").AssertStatus(http.StatusForbidden)
}

func TestAdminLegalFieldsCanBeCreatedAndDeleted(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	client.ActingAs(&adminUser).Post("/admin/reference/legal-fields", url.Values{
		"name": {"Hukum Agraria"},
	}).AssertRedirect("/admin/reference/legal-fields")

	client.AssertDatabaseHas("legal_fields", db.Values{"name": "Hukum Agraria"})

	item, err := model.Query[models.LegalField]().WhereEq("name", "Hukum Agraria").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/reference/legal-fields/%d", item.ID)).
		AssertRedirect("/admin/reference/legal-fields")
	client.AssertDatabaseMissing("legal_fields", db.Values{"id": item.ID})
}

func TestAdminNewsAndSettingsRedirectToTheirPages(t *testing.T) {
	client := tests.New(t)

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	client.ActingAs(&adminUser).Post("/admin/cms/news", url.Values{
		"title":        {"Kegiatan JDIH"},
		"body":         {"Ringkasan kegiatan."},
		"is_published": {"1"},
	}).AssertRedirect("/admin/cms/news")

	client.ActingAs(&adminUser).Post("/admin/cms/settings", url.Values{
		"key":   {"site_name"},
		"value": {"JDIH Kota"},
	}).AssertRedirect("/admin/cms/settings")

	client.AssertDatabaseHas("news", db.Values{"title": "Kegiatan JDIH"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "site_name"})
}
