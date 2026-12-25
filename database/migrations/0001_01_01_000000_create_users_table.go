package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	if err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("username").Unique()
		table.String("name").Default("")
		table.String("email").Nullable()
		table.TimestampTZ("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.SmallInteger("status").Default(10)
		table.TimestampTZ("suspended_until").Nullable()
		table.String("avatar_path").Nullable()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.TimestampsTZ()
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX users_email_unique ON users (email) WHERE email IS NOT NULL AND email <> ''`)
	return err
}
