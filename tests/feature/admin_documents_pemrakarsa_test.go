package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminDocumentCreateDefaultsPemrakarsaToInstansi(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	instansi := "JDIH Pemerintah Kabupaten Bogor"
	if err := model.Create(ctx, &models.SiteSetting{Key: "instansi", Value: &instansi}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/admin/documents/create").
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertProp("default_initiative", instansi)

	client.AssertDatabaseMissing("initiators", db.Values{"name": instansi})
}

func TestAdminDocumentStoreSavesPemrakarsaAndInitiator(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	instansi := "JDIH Pemerintah Kabupaten Bogor"
	if err := model.Create(ctx, &models.SiteSetting{Key: "instansi", Value: &instansi}); err != nil {
		t.Fatal(err)
	}

	root := models.DocumentType{
		Code:         "1",
		Name:         "Peraturan Perundang-undangan",
		Abbreviation: "PUU",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &root); err != nil {
		t.Fatal(err)
	}
	jenis := models.DocumentType{
		Code:         "PERBUP",
		ParentID:     &root.ID,
		Name:         "Peraturan Bupati",
		Abbreviation: "PERBUP",
		IsIntegrated: true,
	}
	if err := model.Create(ctx, &jenis); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Upload("/admin/documents", url.Values{
		"document_type_code": {"1"},
		"document_type_id":   {strconv.FormatInt(jenis.ID, 10)},
		"title":              {"Peraturan Bupati tentang Pemrakarsa"},
		"publication_year":   {"2026"},
		"regulation_number":  {"12"},
		"enacted_date":       {"2026-02-01"},
		"legal_status":       {"Berlaku"},
		"initiative":         {instansi},
	}, pdfUpload()).AssertRedirect("/admin/documents")

	initiator, err := model.Query[models.Initiator]().WhereEq("name", instansi).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := model.Query[models.Document]().WhereEq("title", "Peraturan Bupati tentang Pemrakarsa").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("document_regulations", db.Values{
		"document_id":  doc.ID,
		"initiative":   instansi,
		"initiator_id": initiator.ID,
	})

	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/documents/%d/edit", doc.ID)).
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertProp("regulation.initiative", instansi)

	renamed := "Pemerintah Kabupaten Bogor"
	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/reference/initiators/%d", initiator.ID), url.Values{
		"name":   {renamed},
		"status": {"Publish"},
	}).AssertRedirect("/admin/reference/initiators")

	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/documents/%d/edit", doc.ID)).
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertProp("regulation.initiative", renamed)
}

func TestAdminDocumentEditShowsInitiatorNameWhenInitiativeEmpty(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	initiator := models.Initiator{Name: "DPRD Kabupaten Bogor"}
	if err := model.Create(ctx, &initiator); err != nil {
		t.Fatal(err)
	}

	doc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Peraturan Daerah Contoh",
		IsPublished:      false,
		IsIntegrated:     true,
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

	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/documents/%d/edit", doc.ID)).
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertProp("regulation.initiative", initiator.Name)
}
