package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func replaceLegacyRBACTables(ctx context.Context) error {
	hasRoles, err := schema.HasTable(ctx, "roles")
	if err != nil {
		return err
	}
	if hasRoles {
		hasGuard, err := schema.HasColumn(ctx, "roles", "guard_name")
		if err != nil {
			return err
		}
		if !hasGuard {
			for _, table := range []string{
				"user_roles",
				"role_permissions",
				"model_has_roles",
				"model_has_permissions",
				"role_has_permissions",
				"roles",
				"permissions",
			} {
				if err := schema.DropIfExists(ctx, table); err != nil {
					return err
				}
			}
		}
	}

	if err := schema.DropIfExists(ctx, "user_roles"); err != nil {
		return err
	}

	return schema.DropIfExists(ctx, "role_permissions")
}
