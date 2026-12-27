package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminReferenceMutationsRequireAuthAndPermission(t *testing.T) {
	client := tests.New(t)

	client.Post("/admin/reference/languages", url.Values{"name": {"Indonesia"}}).
		AssertRedirect("/login")

	plainUser := client.Create(factories.User)
	client.ActingAs(&plainUser).Post("/admin/reference/languages", url.Values{
		"name": {"Indonesia"},
	}).AssertStatus(http.StatusForbidden)
	client.ActingAs(&plainUser).Put("/admin/reference/languages/1", url.Values{
		"name": {"Indonesia"},
	}).AssertStatus(http.StatusForbidden)
	client.ActingAs(&plainUser).Delete("/admin/reference/languages/1").
		AssertStatus(http.StatusForbidden)
}

func TestAdminReferenceNamesCanBeCreatedUpdatedAndDeleted(t *testing.T) {
	client := tests.New(t)

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	assertNamedCRUD[models.Language, *models.Language](t, client, &adminUser, "languages", "languages", "Bahasa Uji")
	assertNamedCRUD[models.Publisher, *models.Publisher](t, client, &adminUser, "publishers", "publishers", "Penerbit Uji")
	assertNamedCRUD[models.Initiator, *models.Initiator](t, client, &adminUser, "initiators", "initiators", "Pemrakarsa Uji")
	assertNamedCRUD[models.LegalField, *models.LegalField](t, client, &adminUser, "legal-fields", "legal_fields", "Bidang Uji")
}

func TestAdminDeletingInstitutionInitiatorDoesNotResurrectOnIndex(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	instansi := "JDIH Instansi Uji"
	client.ActingAs(&adminUser).Post("/admin/cms/settings/identitas", url.Values{
		"instansi": {instansi},
	}).AssertRedirect("/admin/cms/settings/identitas")

	initiator, err := model.Query[models.Initiator]().WhereEq("name", instansi).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/reference/initiators/%d", initiator.ID)).
		AssertRedirect("/admin/reference/initiators")

	client.ActingAs(&adminUser).Get("/admin/reference/initiators").
		AssertOK().
		AssertInertia("admin/reference/Names").
		AssertPropCount("items", 0)
	client.AssertDatabaseMissing("initiators", db.Values{"id": initiator.ID})
}

func TestAdminReferenceDeleteIsBlockedWhenUsedByDocuments(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	tests.AssignRole(t, client, &adminUser, "superadmin")

	language := models.Language{Name: "Bahasa Terpakai"}
	if err := model.Create(ctx, &language); err != nil {
		t.Fatal(err)
	}
	publisher := models.Publisher{Name: "Penerbit Terpakai"}
	if err := model.Create(ctx, &publisher); err != nil {
		t.Fatal(err)
	}
	field := models.LegalField{Name: "Bidang Terpakai", IsIntegrated: true}
	if err := model.Create(ctx, &field); err != nil {
		t.Fatal(err)
	}
	initiator := models.Initiator{Name: "Pemrakarsa Terpakai"}
	if err := model.Create(ctx, &initiator); err != nil {
		t.Fatal(err)
	}

	doc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Dokumen Referensi",
		LanguageID:       &language.ID,
		PublisherID:      &publisher.ID,
		LegalFieldID:     &field.ID,
	}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_regulations").Insert(ctx, db.Values{
		"document_id":  doc.ID,
		"initiator_id": initiator.ID,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/reference/languages/%d", language.ID)).
		AssertRedirect("/admin/reference/languages")
	client.AssertDatabaseHas("languages", db.Values{"id": language.ID})

	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/reference/publishers/%d", publisher.ID)).
		AssertRedirect("/admin/reference/publishers")
	client.AssertDatabaseHas("publishers", db.Values{"id": publisher.ID})

	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/reference/legal-fields/%d", field.ID)).
		AssertRedirect("/admin/reference/legal-fields")
	client.AssertDatabaseHas("legal_fields", db.Values{"id": field.ID})

	client.ActingAs(&adminUser).Delete(fmt.Sprintf("/admin/reference/initiators/%d", initiator.ID)).
		AssertRedirect("/admin/reference/initiators")
	client.AssertDatabaseHas("initiators", db.Values{"id": initiator.ID})
}

func assertNamedCRUD[T any, PT interface {
	*T
	models.NamedReference
}](t *testing.T, client *laraveltest.Client, admin *models.User, path, table, name string) {
	t.Helper()
	ctx := client.Context()

	client.ActingAs(admin).Post("/admin/reference/"+path, url.Values{
		"name": {""},
	}).AssertInvalid("name")

	client.ActingAs(admin).Post("/admin/reference/"+path, url.Values{
		"name":   {name},
		"status": {"Publish"},
	}).AssertRedirect("/admin/reference/" + path)

	client.AssertDatabaseHas(table, db.Values{
		"name":   name,
		"status": "Publish",
	})

	item, err := model.Query[T]().WhereEq("name", name).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id := PT(&item).RefID()

	client.ActingAs(admin).Post("/admin/reference/"+path, url.Values{
		"name": {name},
	}).AssertInvalid("name")

	updated := name + " Baru"
	client.ActingAs(admin).Put(fmt.Sprintf("/admin/reference/%s/%d", path, id), url.Values{
		"name":   {updated},
		"status": {"Tidak Publish"},
	}).AssertRedirect("/admin/reference/" + path)

	client.AssertDatabaseHas(table, db.Values{
		"id":     id,
		"name":   updated,
		"status": "Tidak Publish",
	})

	client.ActingAs(admin).Put(fmt.Sprintf("/admin/reference/%s/%d", path, id), url.Values{
		"name":   {updated},
		"status": {"Tidak Publish"},
	}).AssertRedirect("/admin/reference/" + path)

	client.ActingAs(admin).Delete(fmt.Sprintf("/admin/reference/%s/%d", path, id)).
		AssertRedirect("/admin/reference/" + path)
	client.AssertDatabaseMissing(table, db.Values{"id": id})
}
