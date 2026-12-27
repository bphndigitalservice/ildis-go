package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/services/legislation"
)

func addDocumentGroupToDocumentTypes(ctx context.Context) error {
	if err := schema.Alter(ctx, "document_types", func(table *schema.Blueprint) {
		table.String("document_group_label").Length(64).Nullable()
		table.String("slug").Length(128).Nullable()

		table.Index("document_group_label")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX document_types_slug_unique ON document_types (slug) WHERE slug IS NOT NULL`); err != nil {
		return err
	}

	return legislation.TagFormationTypes(ctx)
}
