package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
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
	client.AssertDatabaseHas("initiators", db.Values{"name": "JDIH Pemerintah Kabupaten Bogor", "status": "Publish"})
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

	client.AssertDatabaseCount("users", 0)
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

func TestFreshSetupRejectsInvalidUsernameAndLongPhone(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.Post("/setup", url.Values{
		"install_mode":          {"fresh"},
		"name":                  {"Admin"},
		"username":              {"bad user"},
		"email":                 {"admin@example.com"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
		"member_type":           {"regency_government"},
		"institution_name":      {"Bogor"},
		"address":               {"Jl. Contoh"},
		"phone":                 {strings.Repeat("1", 101)},
	}).AssertInvalid("username")

	client.AssertDatabaseCount("users", 0)
}

func TestMigrationSetupImportsLegacyUsersAndLocksSetup(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, []tests.LegacyUser{
		{ID: 7, Username: "legacyadmin", Email: "legacy@bogorkab.go.id"},
	})
	client := tests.NewMigrationClient(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.Post("/setup", migrationForm(mysql, database, url.Values{
		"create_admin": {"0"},
	})).AssertRedirect("/login")

	client.AssertDatabaseHas("users", db.Values{"username": "legacyadmin"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "member_type", "value": "regency_government"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "install_mode", "value": "migration"})
	client.Get("/setup").AssertRedirect("/login")
}

func TestMigrationSetupCreatesAdminWhenRequested(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, []tests.LegacyUser{
		{ID: 7, Username: "legacyadmin", Email: "legacy@bogorkab.go.id"},
	})
	client := tests.NewMigrationClient(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.Post("/setup", migrationForm(mysql, database, url.Values{
		"create_admin":          {"1"},
		"name":                  {"Setup Admin"},
		"username":              {"setupadmin"},
		"email":                 {"setup@bogorkab.go.id"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
	})).AssertRedirect("/admin")

	client.AssertDatabaseHas("users", db.Values{"username": "legacyadmin"})
	client.AssertDatabaseHas("users", db.Values{"username": "setupadmin"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "install_mode", "value": "migration"})
	client.Get("/admin").AssertOK()
	client.Get("/setup").AssertRedirect("/admin")
}

func TestMigrationSetupZeroUserCreatesRequiredAdmin(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, nil)
	client := tests.NewMigrationClient(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.Post("/setup", migrationForm(mysql, database, url.Values{
		"create_admin":          {"1"},
		"name":                  {"Setup Admin"},
		"username":              {"setupadmin"},
		"email":                 {"setup@bogorkab.go.id"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
	})).AssertRedirect("/admin")

	client.AssertDatabaseHas("users", db.Values{"username": "setupadmin"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "install_mode", "value": "migration"})
	client.Get("/setup").AssertRedirect("/admin")
}

func TestMigrationSetupZeroUserWithoutAdminCredentialsIsRefused(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, nil)
	client := tests.NewMigrationClient(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.From("/setup").Post("/setup", migrationForm(mysql, database, url.Values{
		"create_admin": {"0"},
	})).AssertInvalid("name")

	client.AssertDatabaseCount("users", 0)
	client.Get("/setup").AssertOK()
}

func TestMigrationSetupZeroUserRejectsIncompleteAdminFields(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, nil)
	client := tests.NewMigrationClient(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.From("/setup").Post("/setup", migrationForm(mysql, database, url.Values{
		"create_admin": {"0"},
		"username":     {"setupadmin"},
		"password":     {"secret1234"},
	})).AssertInvalid("name")

	client.AssertDatabaseCount("users", 0)
}

func TestMigrationSetupRejectsMissingLegacyFilesPathBeforeImport(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, []tests.LegacyUser{
		{ID: 7, Username: "legacyadmin", Email: "legacy@bogorkab.go.id"},
	})
	client := tests.NewMigrationClient(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.From("/setup").Post("/setup", migrationForm(mysql, database, url.Values{
		"legacy_files_path": {"/tmp/ildis-legacy-files-does-not-exist"},
	})).AssertInvalid("legacy_files_path")

	client.AssertDatabaseCount("users", 0)
	client.Get("/setup").AssertOK()
}

func TestMigrationSetupRejectsAdminUsernameThatExistsInLegacyDB(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, []tests.LegacyUser{
		{ID: 7, Username: "legacyadmin", Email: "legacy@bogorkab.go.id"},
	})
	client := tests.NewMigrationClient(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.From("/setup").Post("/setup", migrationForm(mysql, database, url.Values{
		"create_admin":          {"1"},
		"name":                  {"Setup Admin"},
		"username":              {"legacyadmin"},
		"email":                 {"setup@bogorkab.go.id"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
	})).AssertInvalid("username")

	client.AssertDatabaseCount("users", 0)
}

func TestMigrationSetupRejectsAdminEmailThatExistsInLegacyDB(t *testing.T) {
	setup.ResetCache()
	mysql := tests.StartLegacyMySQL(t)
	database := mysql.CreateFixture(t, []tests.LegacyUser{
		{ID: 7, Username: "legacyadmin", Email: "legacy@bogorkab.go.id"},
	})
	client := tests.NewMigrationClient(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.From("/setup").Post("/setup", migrationForm(mysql, database, url.Values{
		"create_admin":          {"1"},
		"name":                  {"Setup Admin"},
		"username":              {"setupadmin"},
		"email":                 {"LEGACY@bogorkab.go.id"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
	})).AssertInvalid("email")

	client.AssertDatabaseCount("users", 0)
}

func TestMigrationSetupMapsUnreachableMySQLToHost(t *testing.T) {
	setup.ResetCache()
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_SETUP_WIZARD": "true"}))

	client.From("/setup").Post("/setup", url.Values{
		"install_mode":     {"migration"},
		"mysql_host":       {"127.0.0.1"},
		"mysql_port":       {"1"},
		"mysql_database":   {"ildis"},
		"mysql_username":   {"root"},
		"member_type":      {"regency_government"},
		"institution_name": {"Bogor"},
	}).AssertInvalid("mysql_host")

	client.AssertDatabaseCount("users", 0)
}

func migrationForm(mysql tests.LegacyMySQL, database string, extra url.Values) url.Values {
	form := url.Values{
		"install_mode":     {"migration"},
		"mysql_host":       {mysql.Host},
		"mysql_port":       {fmt.Sprintf("%d", mysql.Port)},
		"mysql_database":   {database},
		"mysql_username":   {mysql.Username},
		"mysql_password":   {mysql.Password},
		"member_type":      {"regency_government"},
		"institution_name": {"Kabupaten Bogor"},
	}
	for key, values := range extra {
		form[key] = values
	}
	return form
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
