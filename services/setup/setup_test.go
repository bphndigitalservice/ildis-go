package setup_test

import (
	"errors"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/services/setup"
	"app/tests"
)

func TestCompleteFreshSeedsAdminSettingsAndRegulationTypes(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t)
	ctx := client.Context()

	initialized, err := setup.IsInitialized(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if initialized {
		t.Fatal("expected fresh DB to be uninitialized")
	}

	user, err := setup.CompleteFresh(ctx, setup.FreshInput{
		Name:             "Super Admin",
		Username:         "superadmin",
		Email:            "admin@bogorkab.go.id",
		Password:         "secret1234",
		MemberType:       "regency_government",
		InstitutionName:  "Kabupaten Bogor",
		Address:          "Jl. Tegar Beriman, Cibinong",
		Phone:            "021-8754565",
		InstitutionEmail: "jdih@bogorkab.go.id",
		Website:          "https://jdih.bogorkab.go.id",
	})
	if err != nil {
		t.Fatal(err)
	}
	if user == nil || user.Username != "superadmin" {
		t.Fatalf("expected created superadmin user, got %+v", user)
	}

	initialized, err = setup.IsInitialized(ctx)
	if err != nil || !initialized {
		t.Fatalf("expected initialized=true after CompleteFresh, got initialized=%v err=%v", initialized, err)
	}

	// Second call must fail with ErrAlreadyInitialized.
	_, err = setup.CompleteFresh(ctx, setup.FreshInput{
		Name:            "Another",
		Username:        "another",
		Email:           "another@example.com",
		Password:        "secret1234",
		MemberType:      "regency_government",
		InstitutionName: "Bogor",
		Address:         "Jl. Lain",
	})
	if !errors.Is(err, setup.ErrAlreadyInitialized) {
		t.Fatalf("expected ErrAlreadyInitialized, got %v", err)
	}

	// Verify site_settings
	for key, want := range map[string]string{
		"install_mode":         "fresh",
		"member_type":          "regency_government",
		"instansi":             "JDIH Pemerintah Kabupaten Bogor",
		"kontak-alamat-footer": "Jl. Tegar Beriman, Cibinong",
		"kontak-nomor-footer":  "021-8754565",
		"kontak-email-footer":  "jdih@bogorkab.go.id",
		"website":              "https://jdih.bogorkab.go.id",
	} {
		setting, err := model.Query[models.SiteSetting]().WhereEq("key", key).First(ctx)
		if err != nil {
			t.Fatalf("missing site_setting %q: %v", key, err)
		}
		if setting.Value == nil || *setting.Value != want {
			t.Fatalf("site_setting %q = %v, want %q", key, setting.Value, want)
		}
	}

	// Verify institution + national regulation types exist under root 1
	types, err := model.Query[models.DocumentType]().WhereEq("parent_id", 1).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, dt := range types {
		names[dt.Name] = true
	}
	for _, mustHave := range []string{
		"PERATURAN DAERAH KABUPATEN",
		"PERATURAN BUPATI",
		"KEPUTUSAN BUPATI",
		"INSTRUKSI BUPATI",
		"UNDANG-UNDANG",
		"PERATURAN PEMERINTAH",
		"PERATURAN PRESIDEN",
	} {
		if !names[mustHave] {
			t.Errorf("expected seeded document_type %q, got %v", mustHave, names)
		}
	}
	if names["PERATURAN WALIKOTA"] || names["PERATURAN GUBERNUR"] {
		t.Errorf("unexpected unrelated regulation type seeded: %v", names)
	}
}
