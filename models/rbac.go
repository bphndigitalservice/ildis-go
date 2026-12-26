package models

import (
	"context"
	"strings"

	"github.com/spatie/laravel-permission-go"
	"go.laravel.com/auth"
	"go.laravel.com/db"
)

const PermissionGuard = "web"

var AppPermissions = []string{
	"documents.view",
	"documents.manage",
	"legislation.manage",
	"reference.manage",
	"cms.manage",
	"users.manage",
	"reports.view",
}

var RolePermissions = map[string][]string{
	"superadmin":             AppPermissions,
	"Regulation Officer":     {"documents.view", "documents.manage"},
	"Librarian":              {"documents.view", "documents.manage", "reference.manage", "cms.manage", "reports.view"},
	"Coordinating Librarian": AppPermissions,
	"Library Head":           {"documents.view", "documents.manage", "reference.manage"},
}

var legacyRoleNames = map[string]string{
	"peraturan":              "Regulation Officer",
	"pustakawan":             "Librarian",
	"koordinator pustakawan": "Coordinating Librarian",
	"kepala perpus":          "Library Head",
	"superadmin":             "superadmin",
}

func CanonicalRoleName(name string) string {
	trimmed := strings.TrimSpace(name)
	if mapped, ok := legacyRoleNames[strings.ToLower(trimmed)]; ok {
		return mapped
	}
	return trimmed
}

func RenameLegacyRoles(ctx context.Context) error {
	for old, canonical := range legacyRoleNames {
		if strings.EqualFold(old, canonical) {
			continue
		}

		oldID, err := roleIDByName(ctx, old)
		if err != nil || oldID == 0 {
			if err != nil {
				return err
			}
			continue
		}

		newID, err := roleIDByName(ctx, canonical)
		if err != nil {
			return err
		}
		if newID == 0 {
			if _, err := db.Exec(ctx, `UPDATE roles SET name = ? WHERE id = ?`, canonical, oldID); err != nil {
				return err
			}
			continue
		}

		if _, err := db.Exec(ctx, `
			INSERT INTO model_has_roles (role_id, model_type, model_id, guard_name, team_id)
			SELECT ?, model_type, model_id, guard_name, team_id
			FROM model_has_roles
			WHERE role_id = ?
			ON CONFLICT DO NOTHING
		`, newID, oldID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `DELETE FROM roles WHERE id = ?`, oldID); err != nil {
			return err
		}
	}

	return nil
}

func SyncRolesAndPermissions(ctx context.Context) error {
	if err := RenameLegacyRoles(ctx); err != nil {
		return err
	}

	registrar := permission.From(ctx)
	for name := range RolePermissions {
		if _, err := registrar.FindOrCreateRole(ctx, name, PermissionGuard); err != nil {
			return err
		}
	}
	for _, name := range AppPermissions {
		if _, err := registrar.FindOrCreatePermission(ctx, name, PermissionGuard); err != nil {
			return err
		}
	}
	for role, perms := range RolePermissions {
		refs := make([]permission.Ref, 0, len(perms))
		for _, perm := range perms {
			refs = append(refs, permission.Name(perm))
		}
		if err := registrar.SyncRolePermissions(ctx, permission.Name(role), PermissionGuard, refs...); err != nil {
			return err
		}
	}

	return nil
}

func roleIDByName(ctx context.Context, name string) (int64, error) {
	id, err := db.SelectOne[int64](ctx, `
		SELECT id FROM roles WHERE lower(name) = lower(?) AND guard_name = ? AND team_id = ''
	`, name, PermissionGuard)
	if err != nil {
		if db.IsNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return id, nil
}

func HasPermission(ctx context.Context, user *User, name string) (bool, error) {
	if user == nil {
		return false, nil
	}

	return permission.Can(ctx, user, permission.Name(name))
}

func HasAnyPermission(ctx context.Context, user *User, names ...string) (bool, error) {
	for _, name := range names {
		ok, err := HasPermission(ctx, user, name)
		if err != nil || ok {
			return ok, err
		}
	}

	return false, nil
}

func CanPermission(name string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		allowed, err := HasPermission(ctx, user, name)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

func AllowSuperAdmin(ctx context.Context, subject permission.Subject, _ permission.Ref) (bool, bool, error) {
	user, err := permission.From(ctx).User(subject)
	if err != nil {
		return false, false, err
	}

	ok, err := user.HasAnyRole(ctx, permission.Name("superadmin"), permission.Name("Superadmin"), permission.Name("admin"))
	if err != nil || !ok {
		return false, false, err
	}

	return true, true, nil
}
