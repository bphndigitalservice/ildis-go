package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"golang.org/x/crypto/bcrypt"

	appauth "app/handlers/auth"
	"app/models"
	"app/tests"
)

func TestLoginWithUsernameSucceeds(t *testing.T) {
	client := tests.New(t)

	rawHash, err := bcrypt.GenerateFromPassword([]byte("secret-pass"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate legacy Yii 2 PHP $2y$ bcrypt prefix
	legacyHash := "$2y$" + string(rawHash[4:])

	email := "staff@ildis.local"
	user := models.User{
		Username: "staff_user",
		Name:     "Staff User",
		Email:    &email,
		Password: legacyHash,
		Status:   models.UserStatusActive,
	}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	res := client.Post("/login", url.Values{
		"username": {"staff_user"},
		"password": {"secret-pass"},
	})
	res.AssertRedirect("/admin")
}

func TestDisabledOrSuspendedUserCannotLogin(t *testing.T) {
	client := tests.New(t)

	hash, err := bcrypt.GenerateFromPassword([]byte("secret-pass"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	disabled := models.User{
		Username: "disabled_user",
		Name:     "Disabled User",
		Password: string(hash),
		Status:   models.UserStatusDisabled,
	}
	if err := model.Create(client.Context(), &disabled); err != nil {
		t.Fatal(err)
	}

	future := time.Now().UTC().Add(24 * time.Hour)
	suspended := models.User{
		Username:       "suspended_user",
		Name:           "Suspended User",
		Password:       string(hash),
		Status:         models.UserStatusActive,
		SuspendedUntil: &future,
	}
	if err := model.Create(client.Context(), &suspended); err != nil {
		t.Fatal(err)
	}

	client.Post("/login", url.Values{
		"username": {"disabled_user"},
		"password": {"secret-pass"},
	}).AssertInvalid("username")

	client.Post("/login", url.Values{
		"username": {"suspended_user"},
		"password": {"secret-pass"},
	}).AssertInvalid("username")
}

func TestRequirePermissionBlocksUnauthorizedUser(t *testing.T) {
	client := tests.New(t)

	hash, err := bcrypt.GenerateFromPassword([]byte("secret-pass"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	unauthorized := models.User{
		Username: "viewer_only",
		Name:     "Viewer Only",
		Password: string(hash),
		Status:   models.UserStatusActive,
	}
	if err := model.Create(client.Context(), &unauthorized); err != nil {
		t.Fatal(err)
	}

	editor := models.User{
		Username: "doc_editor",
		Name:     "Doc Editor",
		Password: string(hash),
		Status:   models.UserStatusActive,
	}
	if err := model.Create(client.Context(), &editor); err != nil {
		t.Fatal(err)
	}

	role := models.Role{Name: "editor"}
	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}
	perm := models.Permission{Name: "documents.manage"}
	if err := model.Create(client.Context(), &perm); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("role_permissions").Insert(client.Context(), db.Values{
		"role_id":       role.ID,
		"permission_id": perm.ID,
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("user_roles").Insert(client.Context(), db.Values{
		"user_id": editor.ID,
		"role_id": role.ID,
	}); err != nil {
		t.Fatal(err)
	}

	hasPerm, err := models.HasPermission(client.Context(), editor.ID, "documents.manage")
	if err != nil {
		t.Fatal(err)
	}
	if !hasPerm {
		t.Fatal("expected editor to have documents.manage permission")
	}

	hasPerm, err = models.HasPermission(client.Context(), unauthorized.ID, "documents.manage")
	if err != nil {
		t.Fatal(err)
	}
	if hasPerm {
		t.Fatal("expected unauthorized user not to have documents.manage permission")
	}

	// Verify middleware type exists and enforces permissions on protected routes
	_ = appauth.RequirePermission("documents.manage")
	_ = auth.Authenticate{}

	client.ActingAs(&unauthorized).Get("/admin/documents").AssertStatus(http.StatusForbidden)
	client.ActingAs(&editor).Get("/admin/documents").AssertOK()
}
