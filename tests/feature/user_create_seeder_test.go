package feature_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanCreateUserWithRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	staffRole := tests.EnsureRole(t, client, "Regulation Officer")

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
	client.AssertDatabaseHas("model_has_roles", db.Values{
		"model_type": "user",
		"model_id":   strconv.FormatInt(created.ID, 10),
		"role_id":    staffRole.ID,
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
	tests.AssignRole(t, client, &admin, "superadmin")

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

	client.AssertDatabaseHas("roles", db.Values{"name": "superadmin", "guard_name": models.PermissionGuard})
	client.AssertDatabaseHas("roles", db.Values{"name": "Librarian", "guard_name": models.PermissionGuard})
	client.AssertDatabaseHas("roles", db.Values{"name": "Regulation Officer", "guard_name": models.PermissionGuard})
	client.AssertDatabaseHas("roles", db.Values{"name": "Coordinating Librarian", "guard_name": models.PermissionGuard})
	client.AssertDatabaseHas("roles", db.Values{"name": "Library Head", "guard_name": models.PermissionGuard})
	client.AssertDatabaseMissing("roles", db.Values{"name": "iswi"})
	client.AssertDatabaseMissing("roles", db.Values{"name": "pustakawan"})
	client.AssertDatabaseMissing("roles", db.Values{"name": "peraturan"})
	client.AssertDatabaseMissing("roles", db.Values{"name": "koordinator pustakawan"})
	client.AssertDatabaseMissing("roles", db.Values{"name": "Kepala Perpus"})
	client.AssertDatabaseHas("permissions", db.Values{"name": "documents.manage", "guard_name": models.PermissionGuard})
	client.AssertDatabaseHas("permissions", db.Values{"name": "users.manage", "guard_name": models.PermissionGuard})
	client.AssertDatabaseMissing("permissions", db.Values{"name": "/admin/user/index"})
	client.AssertDatabaseMissing("permissions", db.Values{"name": "/*"})
	client.AssertDatabaseHas("languages", db.Values{"name": "Indonesia"})
	client.AssertDatabaseHas("legal_fields", db.Values{"name": "Hukum Pidana"})
	client.AssertDatabaseHas("users", db.Values{"username": "admin"})
	client.AssertDatabaseHas("site_settings", db.Values{"key": "instansi"})

	admin, err := model.Query[models.User]().WhereEq("username", "admin").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ok, err := models.HasPermission(client.Context(), &admin, "users.manage")
	if err != nil || !ok {
		t.Fatalf("seeded admin missing users.manage: ok=%v err=%v", ok, err)
	}
	client.AssertDatabaseHas("model_has_roles", db.Values{
		"model_type": "user",
		"model_id":   strconv.FormatInt(admin.ID, 10),
		"guard_name": models.PermissionGuard,
	})

	assertRoleHasPermission(t, client, "superadmin", "users.manage", true)
	assertRoleHasPermission(t, client, "Regulation Officer", "documents.manage", true)
	assertRoleHasPermission(t, client, "Regulation Officer", "users.manage", false)
	assertRoleHasPermission(t, client, "Regulation Officer", "legislation.manage", false)
	assertRoleHasPermission(t, client, "Librarian", "reference.manage", true)
	assertRoleHasPermission(t, client, "Librarian", "cms.manage", true)
	assertRoleHasPermission(t, client, "Librarian", "users.manage", false)
	assertRoleHasPermission(t, client, "Coordinating Librarian", "users.manage", true)
	assertRoleHasPermission(t, client, "Library Head", "documents.manage", true)

	client.Post("/login", url.Values{
		"username": {"admin"},
		"password": {"password"},
	}).AssertRedirect("/admin")

	client.ActingAs(&admin).Get("/admin/users").AssertOK().AssertInertia("admin/users/Index")
}

func TestLegacySeederRemapsDumpPeraturanPemerintahDocuments(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.Seed("legacy")

	// Dump document_type id 9 is PERATURAN PEMERINTAH; catalog id 9 is UNDANG-UNDANG.
	// Dump document 1 was UNDANG-UNDANG (dump type 7); catalog id 7 is UNDANG-UNDANG DASAR.
	doc, err := model.Find[models.Document](ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if doc.DocumentTypeID == nil {
		t.Fatal("expected dump document 1 to keep a document_type_id")
	}
	got, err := model.Find[models.DocumentType](ctx, *doc.DocumentTypeID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "UNDANG-UNDANG" {
		t.Fatalf("dump UNDANG-UNDANG document mapped to %q (id %d), want UNDANG-UNDANG", got.Name, got.ID)
	}

	pp, err := model.Query[models.DocumentType]().WhereEq("name", "PERATURAN PEMERINTAH").First(ctx)
	if err != nil {
		t.Fatalf("expected remapped PERATURAN PEMERINTAH type: %v", err)
	}
	if pp.ID == 9 {
		t.Fatal("PERATURAN PEMERINTAH remained on catalog id 9, which is named UNDANG-UNDANG")
	}

	stuck, err := model.Query[models.Document]().WhereEq("document_type_id", 9).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range stuck {
		mapped, err := model.Find[models.DocumentType](ctx, 9)
		if err != nil {
			t.Fatal(err)
		}
		if mapped.Name == "UNDANG-UNDANG" && item.Title != "Tesla" {
			t.Fatalf("dump PERATURAN PEMERINTAH document %d left on catalog id 9 named UNDANG-UNDANG", item.ID)
		}
	}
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

func assertRoleHasPermission(t *testing.T, client *laraveltest.Client, roleName, permissionName string, want bool) {
	t.Helper()

	ctx := client.Context()
	role, err := model.Query[permission.Role]().WhereEq("name", roleName).WhereEq("guard_name", models.PermissionGuard).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	perm, err := model.Query[permission.Permission]().WhereEq("name", permissionName).WhereEq("guard_name", models.PermissionGuard).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	has := client.AssertDatabaseHas
	missing := client.AssertDatabaseMissing
	values := db.Values{"role_id": role.ID, "permission_id": perm.ID}
	if want {
		has("role_has_permissions", values)
		return
	}
	missing("role_has_permissions", values)
}
