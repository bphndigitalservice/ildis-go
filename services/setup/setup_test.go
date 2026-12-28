package setup_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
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

	types, err := model.Query[models.DocumentType]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, dt := range types {
		names[dt.Name] = true
		if dt.Name == "NASKAH AKADEMIK KEMENKUMHAM" || dt.Name == "PERATURAN MENTERI" {
			t.Errorf("fresh install seeded non-canonical type %q", dt.Name)
		}
	}
	for _, mustHave := range []string{
		"PERATURAN DAERAH KABUPATEN",
		"PERATURAN BUPATI",
		"PERATURAN KEMENTERIAN",
		"UNDANG-UNDANG",
		"PROGRAM PENYUSUNAN PUU",
	} {
		if !names[mustHave] {
			t.Errorf("expected seeded document_type %q", mustHave)
		}
	}

	staatsblad, err := model.Find[models.DocumentType](ctx, 76)
	if err != nil {
		t.Fatal(err)
	}
	if staatsblad.Name != "STAATSBLAD" {
		t.Errorf("expected id 76 to remain STAATSBLAD, got %q", staatsblad.Name)
	}
	if names["NASKAH AKADEMIK KEMENKUM"] || names["NASKAH AKADEMIK KEMENKUMHAM"] {
		t.Errorf("fresh install seeded non-canonical naskah akademik name")
	}
	naskah, err := model.Query[models.DocumentType]().WhereEq("name", "NASKAH AKADEMIK").First(ctx)
	if err != nil {
		t.Fatalf("expected NASKAH AKADEMIK: %v", err)
	}
	if naskah.DocumentGroupLabel == nil || *naskah.DocumentGroupLabel != models.DocumentGroupLegislationFormation {
		t.Errorf("expected NASKAH AKADEMIK tagged %q, got %#v", models.DocumentGroupLegislationFormation, naskah.DocumentGroupLabel)
	}

	initiator, err := model.Query[models.Initiator]().WhereEq("name", "JDIH Pemerintah Kabupaten Bogor").First(ctx)
	if err != nil {
		t.Fatalf("expected institution initiator: %v", err)
	}
	if initiator.Status == nil || *initiator.Status != "Publish" {
		t.Fatalf("expected institution initiator status Publish, got %#v", initiator.Status)
	}
}

func TestCompleteFreshConcurrent(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t)
	ctx := client.Context()

	const workers = 5
	start := make(chan struct{})
	errs := make([]error, workers)

	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			_, errs[idx] = setup.CompleteFresh(db.Concurrent(ctx), setup.FreshInput{
				Name:            fmt.Sprintf("Admin %d", idx),
				Username:        fmt.Sprintf("admin_%d", idx),
				Email:           fmt.Sprintf("admin_%d@example.com", idx),
				Password:        "secret1234",
				MemberType:      "regency_government",
				InstitutionName: "Kabupaten Bogor",
			})
		}(i)
	}

	close(start)
	wg.Wait()

	var succeeded, alreadyInit int
	for i, err := range errs {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, setup.ErrAlreadyInitialized):
			alreadyInit++
		default:
			t.Errorf("worker %d returned unexpected error: %v", i, err)
		}
	}

	if succeeded != 1 {
		t.Fatalf("expected exactly 1 concurrent CompleteFresh to succeed, got %d", succeeded)
	}
	if alreadyInit != workers-1 {
		t.Fatalf("expected %d concurrent CompleteFresh calls to return ErrAlreadyInitialized, got %d", workers-1, alreadyInit)
	}

	count, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected exactly 1 user after concurrent CompleteFresh, got %d", count)
	}
}

func TestInvalidMemberType(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t)
	ctx := client.Context()

	_, err := setup.CompleteFresh(ctx, setup.FreshInput{
		Name:            "Super Admin",
		Username:        "superadmin",
		Email:           "admin@example.com",
		Password:        "secret1234",
		MemberType:      "invalid_member_type",
		InstitutionName: "Test",
	})
	if err == nil || !strings.Contains(err.Error(), "invalid member_type") {
		t.Fatalf("expected invalid member_type error from CompleteFresh, got %v", err)
	}

	_, err = setup.CompleteMigration(ctx, setup.MigrationInput{
		MemberType: "invalid_member_type",
	})
	if err == nil || !strings.Contains(err.Error(), "invalid member_type") {
		t.Fatalf("expected invalid member_type error from CompleteMigration, got %v", err)
	}
}

func TestCompleteMigrationAlreadyInitialized(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t)
	ctx := client.Context()

	// Seed an existing user directly (RefreshDatabase keeps an outer transaction
	// open, so calling CompleteFresh here would hold pg_advisory_xact_lock on
	// the test transaction until rollback).
	if _, err := actions.CreateUser(ctx, actions.NewUser{
		Username: "superadmin",
		Name:     "Super Admin",
		Email:    "admin@example.com",
		Password: "secret1234",
	}); err != nil {
		t.Fatal(err)
	}

	_, err := setup.CompleteMigration(ctx, setup.MigrationInput{
		MemberType: "regency_government",
	})
	if !errors.Is(err, setup.ErrAlreadyInitialized) {
		t.Fatalf("expected ErrAlreadyInitialized from CompleteMigration, got %v", err)
	}
}

func TestAdminRequiredWhenCreateAdminOrZeroLegacyUsers(t *testing.T) {
	if !setup.AdminRequired(false, 0) {
		t.Fatal("zero legacy users must require a new superadmin")
	}
	if setup.AdminRequired(false, 3) {
		t.Fatal("migrated users may sign in without creating a new superadmin")
	}
	if !setup.AdminRequired(true, 3) {
		t.Fatal("create_admin=true must require admin credentials")
	}
}

func TestCompleteMigrationImportsLegacyUsersAndSettings(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, []tests.LegacyUser{
		{ID: 7, Username: "legacyadmin", Email: "legacy@bogorkab.go.id"},
	})
	client := tests.NewMigrationClient(t)
	ctx := client.Context()

	user, err := setup.CompleteMigration(ctx, setup.MigrationInput{
		MySQL: setup.MySQLConfig{
			Host:     mysql.Host,
			Port:     mysql.Port,
			Database: database,
			Username: mysql.Username,
			Password: mysql.Password,
		},
		MemberType:      "regency_government",
		InstitutionName: "Kabupaten Bogor",
	})
	if err != nil {
		t.Fatal(err)
	}
	if user != nil {
		t.Fatalf("expected no newly created admin, got %+v", user)
	}

	imported, err := model.Query[models.User]().WhereEq("username", "legacyadmin").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if imported.Username != "legacyadmin" {
		t.Fatalf("expected imported legacy user, got %+v", imported)
	}

	for key, want := range map[string]string{
		"install_mode": "migration",
		"member_type":  "regency_government",
		"instansi":     "JDIH Pemerintah Kabupaten Bogor",
	} {
		setting, err := model.Query[models.SiteSetting]().WhereEq("key", key).First(ctx)
		if err != nil {
			t.Fatalf("missing site_setting %q: %v", key, err)
		}
		if setting.Value == nil || *setting.Value != want {
			t.Fatalf("site_setting %q = %v, want %q", key, setting.Value, want)
		}
	}
}

func TestCompleteMigrationRequiresFullAdminWhenLegacyUsersAreZero(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, nil)
	client := tests.NewMigrationClient(t)
	ctx := client.Context()

	_, err := setup.CompleteMigration(ctx, setup.MigrationInput{
		MySQL: setup.MySQLConfig{
			Host:     mysql.Host,
			Port:     mysql.Port,
			Database: database,
			Username: mysql.Username,
			Password: mysql.Password,
		},
		MemberType:      "regency_government",
		InstitutionName: "Kabupaten Bogor",
		AdminUsername:   "setupadmin",
		AdminPassword:   "secret1234",
	})
	if err == nil {
		t.Fatal("expected zero-user migration without full admin fields to fail")
	}

	count, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected users to stay empty, got %d", count)
	}
}

func TestCompleteMigrationRejectsMissingLegacyFilesPathBeforeImport(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, []tests.LegacyUser{
		{ID: 7, Username: "legacyadmin", Email: "legacy@bogorkab.go.id"},
	})
	client := tests.NewMigrationClient(t)
	ctx := client.Context()

	_, err := setup.CompleteMigration(ctx, setup.MigrationInput{
		MySQL: setup.MySQLConfig{
			Host:     mysql.Host,
			Port:     mysql.Port,
			Database: database,
			Username: mysql.Username,
			Password: mysql.Password,
		},
		LegacyFilesPath: "/tmp/ildis-legacy-files-does-not-exist",
		MemberType:      "regency_government",
		InstitutionName: "Kabupaten Bogor",
	})
	if err == nil {
		t.Fatal("expected missing legacy files path to fail before import")
	}

	count, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected users to stay empty when files path is missing, got %d", count)
	}
}

func TestCompleteMigrationPersistsSetupWhenFileSyncFails(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, []tests.LegacyUser{
		{ID: 7, Username: "legacyadmin", Email: "legacy@bogorkab.go.id"},
	})
	client := tests.NewMigrationClient(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	root := t.TempDir()
	blocked := filepath.Join(root, "common", "dokumen")
	if err := os.MkdirAll(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "doc.pdf"), []byte("%PDF"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(blocked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(blocked, 0o755) })

	user, err := setup.CompleteMigration(ctx, setup.MigrationInput{
		MySQL: setup.MySQLConfig{
			Host:     mysql.Host,
			Port:     mysql.Port,
			Database: database,
			Username: mysql.Username,
			Password: mysql.Password,
		},
		LegacyFilesPath:           root,
		MemberType:                "regency_government",
		InstitutionName:           "Kabupaten Bogor",
		CreateAdmin:               true,
		AdminName:                 "Setup Admin",
		AdminUsername:             "setupadmin",
		AdminEmail:                "setup@bogorkab.go.id",
		AdminPassword:             "secret1234",
		AdminPasswordConfirmation: "secret1234",
	})
	if err == nil {
		t.Fatal("expected file sync failure to be returned")
	}
	if user == nil || user.Username != "setupadmin" {
		t.Fatalf("expected requested admin to be created despite file sync failure, got %+v", user)
	}

	if _, err := model.Query[models.User]().WhereEq("username", "legacyadmin").First(ctx); err != nil {
		t.Fatalf("expected imported legacy user to remain: %v", err)
	}
	setting, err := model.Query[models.SiteSetting]().WhereEq("key", "install_mode").First(ctx)
	if err != nil {
		t.Fatalf("expected install_mode to be persisted after file sync failure: %v", err)
	}
	if setting.Value == nil || *setting.Value != "migration" {
		t.Fatalf("install_mode = %v, want migration", setting.Value)
	}
}

func TestCompleteMigrationValidatesAdminCredentials(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t)
	ctx := client.Context()

	_, err := setup.CompleteMigration(ctx, setup.MigrationInput{
		MemberType:                "regency_government",
		CreateAdmin:               true,
		AdminName:                 "Super Admin",
		AdminUsername:             "   ",
		AdminEmail:                "admin@example.com",
		AdminPassword:             "secret1234",
		AdminPasswordConfirmation: "secret1234",
	})
	if err == nil || !strings.Contains(err.Error(), "admin username") {
		t.Fatalf("expected admin username validation error, got %v", err)
	}

	_, err = setup.CompleteMigration(ctx, setup.MigrationInput{
		MemberType:                "regency_government",
		CreateAdmin:               true,
		AdminName:                 "Super Admin",
		AdminUsername:             "superadmin",
		AdminEmail:                "admin@example.com",
		AdminPassword:             "short",
		AdminPasswordConfirmation: "short",
	})
	if err == nil || !strings.Contains(err.Error(), "at least 8 characters") {
		t.Fatalf("expected admin password length validation error, got %v", err)
	}
}
