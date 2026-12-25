package feature_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanCreateUserWithRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	role := models.Role{Name: "superadmin"}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("user_roles").Insert(ctx, db.Values{
		"user_id": admin.ID,
		"role_id": role.ID,
	}); err != nil {
		t.Fatal(err)
	}

	staffRole := models.Role{Name: "peraturan"}
	if err := model.Create(ctx, &staffRole); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/admin/users", url.Values{
		"username": {"pustaka.baru"},
		"name":     {"Pustakawan Baru"},
		"email":    {"baru@ildis.local"},
		"password": {"secret-pass"},
		"role_id":  {strconv.FormatInt(staffRole.ID, 10)},
	}).AssertRedirect("/admin/users")

	created, err := model.Query[models.User]().WhereEq("username", "pustaka.baru").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("user_roles", db.Values{
		"user_id": created.ID,
		"role_id": staffRole.ID,
	})

	client.Post("/login", url.Values{
		"username": {"pustaka.baru"},
		"password": {"secret-pass"},
	}).AssertRedirect("/admin")
}

func TestAdminUserCreationRejectsDuplicateUsername(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	role := models.Role{Name: "superadmin"}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("user_roles").Insert(ctx, db.Values{
		"user_id": admin.ID,
		"role_id": role.ID,
	}); err != nil {
		t.Fatal(err)
	}

	taken := client.Create(factories.User)
	taken.Username = "taken.user"
	if err := model.Save(ctx, &taken); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/admin/users", url.Values{
		"username": {"taken.user"},
		"name":     {"Duplikat"},
		"password": {"secret-pass"},
	}).AssertInvalid("username")
}

func TestLegacySeederLoadsRolesReferenceAndAdmin(t *testing.T) {
	client := tests.New(t)
	client.Seed("legacy")

	client.AssertDatabaseHas("roles", db.Values{"name": "superadmin"})
	client.AssertDatabaseHas("roles", db.Values{"name": "pustakawan"})
	client.AssertDatabaseHas("roles", db.Values{"name": "iswi"})
	client.AssertDatabaseHas("permissions", db.Values{"name": "documents.manage"})
	client.AssertDatabaseHas("languages", db.Values{"name": "Indonesia"})
	client.AssertDatabaseHas("legal_fields", db.Values{"name": "Hukum Pidana"})
	client.AssertDatabaseHas("users", db.Values{"username": "admin"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "instansi"})

	admin, err := model.Query[models.User]().WhereEq("username", "admin").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ok, err := models.HasPermission(client.Context(), admin.ID, "users.manage")
	if err != nil || !ok {
		t.Fatalf("seeded admin missing users.manage: ok=%v err=%v", ok, err)
	}

	client.Post("/login", url.Values{
		"username": {"admin"},
		"password": {"password"},
	}).AssertRedirect("/admin")

	client.ActingAs(&admin).Get("/admin/users").AssertOK().AssertInertia("admin/users/Index")
}

func TestGuestCannotCreateUsers(t *testing.T) {
	client := tests.New(t)
	client.Post("/admin/users", url.Values{
		"username": {"nope"},
		"name":     {"Nope"},
		"password": {"secret-pass"},
	}).AssertRedirect("/login")
}

func TestUserWithoutUsersManageCannotCreateUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/admin/users").AssertStatus(http.StatusForbidden)
	client.ActingAs(&user).Post("/admin/users", url.Values{
		"username": {"blocked.user"},
		"name":     {"Blocked"},
		"password": {"secret-pass"},
	}).AssertStatus(http.StatusForbidden)
	client.AssertDatabaseMissing("users", db.Values{"username": "blocked.user"})
}
