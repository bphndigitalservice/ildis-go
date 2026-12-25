package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAuditColumns(table *schema.Blueprint) {
	table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
	table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
	table.TimestampsTZ()
}

func createSimpleReferenceTable(ctx context.Context, name string, withSortOrder bool) error {
	return schema.Create(ctx, name, func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("status").Nullable()
		if withSortOrder {
			table.String("sort_order").Length(16).Nullable()
		}
		addAuditColumns(table)
	})
}

func createReferenceTables(ctx context.Context) error {
	if err := schema.Create(ctx, "document_types", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Default("")
		table.ForeignID("parent_id").Nullable().References("document_types").NullOnDelete()
		table.String("name")
		table.String("abbreviation").Default("")
		table.String("status").Nullable()
		table.Boolean("is_integrated").Default(true)
		addAuditColumns(table)

		table.Index("parent_id")
	}); err != nil {
		return err
	}

	if err := createSimpleReferenceTable(ctx, "languages", false); err != nil {
		return err
	}

	if err := schema.Create(ctx, "legal_fields", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("status").Nullable()
		table.Boolean("is_integrated").Default(true)
		addAuditColumns(table)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "regions", func(table *schema.Blueprint) {
		table.ID()
		table.Text("name")
		addAuditColumns(table)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "provinces", func(table *schema.Blueprint) {
		table.Char("id").Length(2).Primary()
		table.String("name")
		table.TimestampsTZ()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "regencies", func(table *schema.Blueprint) {
		table.Char("id").Length(4).Primary()
		table.Char("province_id").Length(2)
		table.String("name")
		table.Char("regency_code").Length(2).Nullable()
		table.TimestampsTZ()

		table.Foreign("province_id").References("provinces").RestrictOnDelete()
		table.Index("province_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "districts", func(table *schema.Blueprint) {
		table.Char("id").Length(7).Primary()
		table.Char("regency_id").Length(4)
		table.String("name")
		table.Char("district_code").Length(3).Nullable()
		table.TimestampsTZ()

		table.Foreign("regency_id").References("regencies").RestrictOnDelete()
		table.Index("regency_id")
	}); err != nil {
		return err
	}

	for _, t := range []struct {
		name          string
		withSortOrder bool
	}{
		{"government_affairs", false},
		{"publishers", false},
		{"authors", false},
		{"author_types", true},
		{"author_categories", true},
		{"collection_types", false},
		{"keyword_types", true},
		{"classifications", false},
		{"material_designations", false},
		{"publication_frequencies", false},
		{"initiators", false},
	} {
		if err := createSimpleReferenceTable(ctx, t.name, t.withSortOrder); err != nil {
			return err
		}
	}

	return schema.Create(ctx, "legal_statuses", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.TimestampsTZ()
	})
}
