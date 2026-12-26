package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminDocumentCreateIncludesInstitutionRegulationNamingWithoutNationalPrefixes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	memberType := "regency_government"
	instansi := "JDIH Pemerintah Kabupaten Bogor"
	if err := model.Create(ctx, &models.SiteSetting{Key: "member_type", Value: &memberType}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.SiteSetting{Key: "instansi", Value: &instansi}); err != nil {
		t.Fatal(err)
	}

	res := client.ActingAs(&admin).Get("/admin/documents/create").
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertProp("regulation_naming.pinned_names.0", "PERATURAN DAERAH KABUPATEN").
		AssertProp("regulation_naming.pinned_names.1", "PERATURAN BUPATI").
		AssertProp("regulation_naming.title_prefixes.PERATURAN BUPATI", "Peraturan Bupati Bogor").
		AssertProp("regulation_naming.title_prefixes.PERATURAN DAERAH KABUPATEN", "Peraturan Daerah Kabupaten Bogor")

	res.AssertPropMissing("regulation_naming.title_prefixes.UNDANG-UNDANG")
	res.AssertPropMissing("regulation_naming.title_prefixes.PERATURAN PEMERINTAH")
	res.AssertPropMissing("regulation_naming.title_prefixes.PERATURAN PRESIDEN")
}

func TestAdminDocumentEditAndIndexIncludeInstitutionRegulationNaming(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	memberType := "regency_government"
	instansi := "JDIH Pemerintah Kabupaten Bogor"
	if err := model.Create(ctx, &models.SiteSetting{Key: "member_type", Value: &memberType}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.SiteSetting{Key: "instansi", Value: &instansi}); err != nil {
		t.Fatal(err)
	}

	doc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "Peraturan Bupati Bogor Nomor 1 Tahun 2026 tentang Contoh",
		IsPublished:      false,
		IsIntegrated:     true,
	}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatal(err)
	}

	editRes := client.ActingAs(&admin).Get(fmt.Sprintf("/admin/documents/%d/edit", doc.ID)).
		AssertOK().
		AssertInertia("admin/documents/Form").
		AssertProp("regulation_naming.pinned_names.0", "PERATURAN DAERAH KABUPATEN").
		AssertProp("regulation_naming.title_prefixes.PERATURAN BUPATI", "Peraturan Bupati Bogor")
	editRes.AssertPropMissing("regulation_naming.title_prefixes.UNDANG-UNDANG")

	indexRes := client.ActingAs(&admin).Get("/admin/documents").
		AssertOK().
		AssertInertia("admin/documents/Index").
		AssertProp("regulation_naming.pinned_names.0", "PERATURAN DAERAH KABUPATEN").
		AssertProp("regulation_naming.title_prefixes.PERATURAN BUPATI", "Peraturan Bupati Bogor")
	indexRes.AssertPropMissing("regulation_naming.title_prefixes.UNDANG-UNDANG")
}
