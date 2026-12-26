package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRBACTables(ctx context.Context) error {
	if err := schema.DropIfExists(ctx, "user_roles"); err != nil {
		return err
	}

	return schema.DropIfExists(ctx, "role_permissions")
}
