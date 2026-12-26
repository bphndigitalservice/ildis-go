package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	"app/database/factories"
	"app/services/setup"
	"app/tests"
)

func TestFreshInstallRedirectsToSetupWhileHealthcheckStaysOpen(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_SETUP_WIZARD": "true",
	}))

	client.Get("/up").AssertOK()
	client.Get("/").AssertRedirect("/setup")
	client.Get("/login").AssertRedirect("/setup")

	setupReq := client.WithHeader("X-Inertia", "true")
	if v := vite.From(client.Context()); v != nil {
		if hash, err := v.ManifestHash(); err == nil && hash != "" {
			setupReq = setupReq.WithHeader("X-Inertia-Version", hash)
		}
	}
	setupReq.Get("/setup").
		AssertOK().
		AssertInertia("setup/Wizard").
		AssertPropCount("member_types", 15)
}

func TestFreshSetupWizardCreatesSuperadminSeedsDataAndLocksSetup(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_SETUP_WIZARD": "true",
	}))

	client.Post("/setup", url.Values{
		"install_mode":          {"fresh"},
		"name":                  {"Admin Bogor"},
		"username":              {"adminbogor"},
		"email":                 {"admin@bogorkab.go.id"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
		"member_type":           {"regency_government"},
		"institution_name":      {"Kabupaten Bogor"},
		"address":               {"Jl. Tegar Beriman"},
		"phone":                 {"021-8754565"},
		"institution_email":     {"jdih@bogorkab.go.id"},
		"website":               {"https://jdih.bogorkab.go.id"},
	}).AssertRedirect("/admin")

	client.AssertDatabaseHas("users", db.Values{"username": "adminbogor"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "member_type", "value": "regency_government"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "instansi", "value": "JDIH Pemerintah Kabupaten Bogor"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "website", "value": "https://jdih.bogorkab.go.id"})

	// Now authenticated as superadmin, /admin works and /setup is locked.
	client.Get("/admin").AssertOK()
	client.Get("/setup").AssertRedirect("/admin")
	client.Post("/setup", url.Values{"install_mode": {"fresh"}}).AssertRedirect("/admin")
	client.Post("/setup/test-mysql", url.Values{"mysql_host": {"127.0.0.1"}}).AssertStatus(http.StatusForbidden)
}

func TestSetupWizardValidatesMemberTypeForBothModes(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_SETUP_WIZARD": "true",
	}))

	client.Post("/setup", url.Values{
		"install_mode":          {"fresh"},
		"name":                  {"Admin"},
		"username":              {"admin"},
		"email":                 {"admin@example.com"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
		"member_type":           {"invalid_type"},
		"institution_name":      {"Bogor"},
		"address":               {"Jl. Contoh"},
	}).AssertInvalid("member_type")

	client.Post("/setup", url.Values{
		"install_mode":     {"migration"},
		"mysql_host":       {"127.0.0.1"},
		"mysql_port":       {"3306"},
		"mysql_database":   {"ildis"},
		"mysql_username":   {"root"},
		"member_type":      {""},
		"institution_name": {"Bogor"},
	}).AssertInvalid("member_type")
}

func TestExistingInstallWithUsersNeverRedirectsToSetup(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_SETUP_WIZARD": "true",
	}))

	_ = client.Create(factories.User)

	client.Get("/").AssertOK().AssertInertia("public/Home")
	client.Get("/setup").AssertRedirect("/login")
}

func TestFreshSetupRejectsMissingAddressAndPasswordMismatch(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	base := url.Values{
		"install_mode":          {"fresh"},
		"name":                  {"Admin"},
		"username":              {"admin"},
		"email":                 {"admin@example.com"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
		"member_type":           {"regency_government"},
		"institution_name":      {"Bogor"},
		"address":               {"Jl. Contoh"},
	}

	missingAddress := cloneValues(base)
	missingAddress.Set("address", "")
	client.Post("/setup", missingAddress).AssertInvalid("address")

	mismatch := cloneValues(base)
	mismatch.Set("password_confirmation", "different1")
	client.Post("/setup", mismatch).AssertInvalid("password_confirmation")

	client.AssertDatabaseMissing("users", db.Values{"username": "admin"})
}

func TestSetupTestMySQLUnreachableHostReturnsJSONError(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.PostJSON("/setup/test-mysql", map[string]any{
		"mysql_host":     "127.0.0.1",
		"mysql_port":     1,
		"mysql_database": "ildis",
		"mysql_username": "root",
	}).AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("ok", false)

	client.AssertDatabaseMissing("users", db.Values{"username": "root"})
}

func TestGuestCannotProbeMySQLAfterSetup(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))
	_ = client.Create(factories.User)

	client.PostJSON("/setup/test-mysql", map[string]any{
		"mysql_host":     "127.0.0.1",
		"mysql_database": "ildis",
		"mysql_username": "root",
	}).AssertStatus(http.StatusForbidden)
}

func cloneValues(src url.Values) url.Values {
	dst := make(url.Values, len(src))
	for key, values := range src {
		copied := make([]string, len(values))
		copy(copied, values)
		dst[key] = copied
	}
	return dst
}
