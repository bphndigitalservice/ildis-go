package feature_test

import (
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

func TestAdminCmsSettingsPageShowsGroupedFields(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	instansi := "JDIH Instansi"
	if err := model.Create(client.Context(), &models.SiteSetting{Key: "instansi", Value: &instansi}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/admin/cms/settings").
		AssertRedirect("/admin/cms/settings/identitas")

	client.ActingAs(&admin).Get("/admin/cms/settings/identitas").
		AssertOK().
		AssertInertia("admin/cms/Settings").
		AssertProp("section", "identitas").
		AssertPropCount("groups", 4).
		AssertProp("groups.0.id", "identitas").
		AssertProp("groups.0.fields.0.key", "instansi").
		AssertProp("groups.0.fields.0.value", "JDIH Instansi").
		AssertProp("groups.2.id", "profil").
		AssertProp("groups.3.id", "kanal")

	client.ActingAs(&admin).Get("/admin/cms/settings/kontak").
		AssertOK().
		AssertInertia("admin/cms/Settings").
		AssertProp("section", "kontak")

	client.ActingAs(&admin).Get("/admin/cms/settings/unknown").AssertStatus(http.StatusNotFound)
}

func TestAdminCmsSettingsSaveTextAndRejectInvalidLink(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	facebook := "https://facebook.com/old"
	if err := model.Create(client.Context(), &models.SiteSetting{Key: "facebook", Value: &facebook}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/admin/cms/settings/identitas", url.Values{
		"instansi": {"JDIH Kota"},
	}).AssertRedirect("/admin/cms/settings/identitas")

	client.ActingAs(&admin).Post("/admin/cms/settings/kontak", url.Values{
		"kontak-email-footer":  {"humas@jdih.test"},
		"kontak-alamat-footer": {"Jl. Contoh No. 1"},
	}).AssertRedirect("/admin/cms/settings/kontak")

	client.ActingAs(&admin).Post("/admin/cms/settings/kanal", url.Values{
		"facebook": {"https://facebook.com/jdih"},
		"ios":      {"#"},
	}).AssertRedirect("/admin/cms/settings/kanal")

	client.ActingAs(&admin).Post("/admin/cms/settings/profil", url.Values{
		"sekilas-sejarah": {"Sejarah singkat."},
	}).AssertRedirect("/admin/cms/settings/profil")

	client.AssertDatabaseHas("site_settings", db.Values{"key": "instansi", "value": "JDIH Kota"})
	client.AssertDatabaseHas("initiators", db.Values{"name": "JDIH Kota"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "facebook", "value": "https://facebook.com/jdih"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "ios", "value": "#"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "kontak-email-footer", "value": "humas@jdih.test"})

	client.ActingAs(&admin).Post("/admin/cms/settings/kanal", url.Values{
		"facebook": {"javascript:alert(1)"},
	}).AssertInvalid("facebook")

	client.AssertDatabaseHas("site_settings", db.Values{"key": "instansi", "value": "JDIH Kota"})
}

func TestAdminCmsSettingsSectionSaveDoesNotClearOtherSections(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	instansi := "JDIH Lama"
	facebook := "https://facebook.com/jdih"
	if err := model.Create(ctx, &models.SiteSetting{Key: "instansi", Value: &instansi}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.SiteSetting{Key: "facebook", Value: &facebook}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/admin/cms/settings/kontak", url.Values{
		"kontak-nomor-footer": {"021-555"},
	}).AssertRedirect("/admin/cms/settings/kontak")

	client.AssertDatabaseHas("site_settings", db.Values{"key": "instansi", "value": "JDIH Lama"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "facebook", "value": "https://facebook.com/jdih"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "kontak-nomor-footer", "value": "021-555"})
}

func TestAdminCmsSettingsLogoMustBeAnImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/settings/identitas", url.Values{
		"instansi": {"JDIH Kota"},
	}, webtest.FakeImage("logo-header", "logo.png", 120, 40)).AssertRedirect("/admin/cms/settings/identitas")

	setting, err := model.Query[models.SiteSetting]().WhereEq("key", "logo-header").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if setting.Value == nil || *setting.Value != "logo-header.png" {
		t.Fatalf("expected stored logo filename, got %v", setting.Value)
	}
	exists, _, err := appstorage.Exists(ctx, "local", "dokumen/logo-header.png")
	if err != nil || !exists {
		t.Fatalf("expected uploaded logo on disk, exists=%v err=%v", exists, err)
	}

	client.ActingAs(&admin).Upload("/admin/cms/settings/identitas", url.Values{
		"instansi": {"JDIH Kota"},
	}, webtest.File{Field: "logo-header", Name: "logo.png", Content: []byte("<script>alert(1)</script>")}).
		AssertInvalid("logo-header")

	client.ActingAs(&admin).Upload("/admin/cms/settings/identitas", url.Values{
		"instansi": {"JDIH Kota"},
	}, webtest.File{
		Field:   "logo-header",
		Name:    "logo.png",
		Content: []byte("%PDF-1.1\n1 0 obj<<>>endobj\ntrailer<>\n%%EOF\n"),
	}).AssertInvalid("logo-header")
}

func TestAdminCmsSettingsSOPAcceptsPDFAndRejectsScript(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/settings/profil", url.Values{}, webtest.File{
		Field:   "sop",
		Name:    "sop.pdf",
		Content: []byte("%PDF-1.1\n1 0 obj<<>>endobj\ntrailer<>\n%%EOF\n"),
	}).AssertRedirect("/admin/cms/settings/profil")

	setting, err := model.Query[models.SiteSetting]().WhereEq("key", "sop").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if setting.Value == nil || *setting.Value != "sop.pdf" {
		t.Fatalf("expected stored SOP filename, got %v", setting.Value)
	}
	exists, _, err := appstorage.Exists(ctx, "local", "dokumen/sop.pdf")
	if err != nil || !exists {
		t.Fatalf("expected uploaded SOP on disk, exists=%v err=%v", exists, err)
	}

	client.Get("/common/dokumen/sop.pdf").AssertOK()

	client.ActingAs(&admin).Upload("/admin/cms/settings/profil", url.Values{}, webtest.File{
		Field:   "sop",
		Name:    "sop.pdf",
		Content: []byte("<script>alert(1)</script>"),
	}).AssertInvalid("sop")
}

func TestAdminCmsSettingsUpdateRequiresAuth(t *testing.T) {
	client := tests.New(t)

	client.Post("/admin/cms/settings/identitas", url.Values{"instansi": {"JDIH Kota"}}).AssertRedirect("/login")

	plain := client.Create(factories.User)
	client.ActingAs(&plain).Post("/admin/cms/settings/identitas", url.Values{"instansi": {"JDIH Kota"}}).
		AssertStatus(http.StatusForbidden)
}

func TestAdminCmsSettingsSavesMemberTypeAndWebsite(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Post("/admin/cms/settings/identitas", url.Values{
		"instansi":    {"JDIH Pemerintah Kabupaten Bogor"},
		"member_type": {"regency_government"},
	}).AssertRedirect("/admin/cms/settings/identitas")

	client.ActingAs(&admin).Post("/admin/cms/settings/kontak", url.Values{
		"website": {"https://jdih.bogorkab.go.id"},
	}).AssertRedirect("/admin/cms/settings/kontak")

	client.AssertDatabaseHas("site_settings", db.Values{"key": "member_type", "value": "regency_government"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "website", "value": "https://jdih.bogorkab.go.id"})

	client.ActingAs(&admin).Post("/admin/cms/settings/identitas", url.Values{
		"instansi":    {"JDIH Pemerintah Kabupaten Bogor"},
		"member_type": {"not_a_member_type"},
	}).AssertInvalid("member_type")

	client.ActingAs(&admin).Post("/admin/cms/settings/identitas", url.Values{
		"instansi": {""},
	}).AssertInvalid("instansi")
}
