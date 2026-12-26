package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func dropLegacyYiiRbacTables(ctx context.Context) error {
	for _, table := range []string{
		"auth_assignment",
		"auth_item_child",
		"auth_item",
		"auth_rule",
		"menu",
		"role_previleges",
		"previleges",
		"role",
		"user_roles",
		"role_permissions",
	} {
		if err := schema.DropIfExists(ctx, table); err != nil {
			return err
		}
	}

	return nil
}
