package tests

import (
	"testing"

	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/laraveltest"

	"app/models"
)

func EnsureRole(t testing.TB, client *laraveltest.Client, roleName string, permissions ...string) permission.Role {
	t.Helper()

	ctx := client.Context()
	registrar := permission.From(ctx)
	role, err := registrar.FindOrCreateRole(ctx, roleName, models.PermissionGuard)
	if err != nil {
		t.Fatal(err)
	}

	refs := make([]permission.Ref, 0, len(permissions))
	for _, name := range permissions {
		if _, err := registrar.FindOrCreatePermission(ctx, name, models.PermissionGuard); err != nil {
			t.Fatal(err)
		}
		refs = append(refs, permission.Name(name))
	}
	if len(refs) > 0 {
		if err := registrar.GivePermissionToRole(ctx, permission.FromModel(role), models.PermissionGuard, refs...); err != nil {
			t.Fatal(err)
		}
	}

	return role
}

func AssignRole(t testing.TB, client *laraveltest.Client, user *models.User, roleName string, permissions ...string) permission.Role {
	t.Helper()

	role := EnsureRole(t, client, roleName, permissions...)
	if err := permission.AssignRole(client.Context(), user, permission.FromModel(role)); err != nil {
		t.Fatal(err)
	}

	return role
}
