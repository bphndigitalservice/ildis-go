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

	client.Get("/admin/reference/languages").AssertRedirect("/login")
	client.Get("/admin/reference/legal-fields").AssertRedirect("/login")
	client.Get("/admin/cms/news").AssertRedirect("/login")
	client.Get("/admin/cms/settings").AssertRedirect("/login")
	client.Get("/admin/cms/feedback").AssertRedirect("/login")

	plainUser := client.Create(factories.User)
	client.ActingAs(&plainUser).Get("/admin/reference/languages").AssertStatus(http.StatusForbidden)
	client.ActingAs(&plainUser).Get("/admin/cms/news").AssertStatus(http.StatusForbidden)
	client.ActingAs(&plainUser).Get("/admin/cms/feedback").AssertStatus(http.StatusForbidden)
}

func TestAdminReferenceNamesHaveTheirOwnPages(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	if err := model.Create(ctx, &models.Language{Name: "Aceh Uji"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Publisher{Name: "Aneka Uji"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Initiator{Name: "Asisten Uji"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.LegalField{Name: "Hukum Uji", IsIntegrated: true}); err != nil {
		t.Fatal(err)
	}

	for resource, name := range map[string]string{
		"languages":    "Aceh Uji",
		"publishers":   "Aneka Uji",
		"initiators":   "Asisten Uji",
		"legal-fields": "Hukum Uji",
	} {
		client.ActingAs(&adminUser).Get("/admin/reference/"+resource).
			AssertOK().
			AssertInertia("admin/reference/Names").
			AssertProp("resource", resource).
			AssertPropCount("items", 1).
			AssertProp("items.0.name", name)
	}
}

func TestAdminFeedbackIsListedAndApprovedOnItsOwnPage(t *testing.T) {
	client := tests.New(t)

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	item := models.PublicFeedback{SenderName: "Siti", Comment: "Mohon diperjelas.", Status: "pending"}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Get("/admin/cms/feedback").
		AssertOK().
		AssertInertia("admin/cms/Feedback").
		AssertPropCount("feedback", 1).
		AssertProp("feedback.0.sender_name", "Siti")

	client.ActingAs(&adminUser).Post(fmt.Sprintf("/admin/cms/feedback/%d/approve", item.ID), nil).
		AssertRedirect("/admin/cms/feedback")
	client.AssertDatabaseHas("public_feedback", db.Values{"id": item.ID, "status": "approved"})
}

func TestAdminLegalFieldsCanBeCreatedAndDeleted(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	client.ActingAs(&adminUser).Post("/admin/reference/legal-fields", url.Values{
		"name":   {"Hukum Agraria"},
		"status": {"Publish"},
	}).AssertRedirect("/admin/reference/legal-fields")

	client.AssertDatabaseHas("legal_fields", db.Values{"name": "Hukum Agraria", "status": "Publish"})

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

	created := client.ActingAs(&adminUser).Post("/admin/cms/news", url.Values{
		"title":          {"Kegiatan JDIH"},
		"body":           {"Ringkasan kegiatan."},
		"published_date": {"2026-12-20"},
		"is_published":   {"1"},
	})

	item, err := model.Query[models.News]().WhereEq("title", "Kegiatan JDIH").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	created.AssertRedirect(fmt.Sprintf("/admin/cms/news/%d", item.ID))

	client.ActingAs(&adminUser).Post("/admin/cms/settings/identitas", url.Values{
		"instansi": {"JDIH Kota"},
	}).AssertRedirect("/admin/cms/settings/identitas")

	client.AssertDatabaseHas("news", db.Values{"title": "Kegiatan JDIH"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "instansi", "value": "JDIH Kota"})
}
