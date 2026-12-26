package setup_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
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

func TestCompleteMigrationValidatesAdminCredentials(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t)
	ctx := client.Context()

	_, err := setup.CompleteMigration(ctx, setup.MigrationInput{
		MemberType:    "regency_government",
		CreateAdmin:   true,
		AdminUsername: "   ",
		AdminPassword: "secret1234",
	})
	if err == nil || !strings.Contains(err.Error(), "admin username") {
		t.Fatalf("expected admin username validation error, got %v", err)
	}

	_, err = setup.CompleteMigration(ctx, setup.MigrationInput{
		MemberType:    "regency_government",
		CreateAdmin:   true,
		AdminUsername: "superadmin",
		AdminPassword: "short",
	})
	if err == nil || !strings.Contains(err.Error(), "at least 8 characters") {
		t.Fatalf("expected admin password length validation error, got %v", err)
	}
}
