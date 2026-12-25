package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createDocumentsTables(ctx context.Context) error {
	for _, stmt := range []string{
		`CREATE EXTENSION IF NOT EXISTS pg_trgm`,
		`CREATE EXTENSION IF NOT EXISTS unaccent`,
	} {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}

	if err := schema.Create(ctx, "documents", func(table *schema.Blueprint) {
		table.ID()
		table.SmallInteger("document_type_code")
		table.ForeignID("document_type_id").Nullable().References("document_types").NullOnDelete()
		table.Text("title")
		table.String("slug").Nullable()
		table.Text("teu").Nullable()
		table.String("publication_year").Length(16).Nullable()
		table.Text("publication_place").Nullable()
		table.ForeignID("publisher_id").Nullable().References("publishers").NullOnDelete()
		table.ForeignID("language_id").Nullable().References("languages").NullOnDelete()
		table.ForeignID("legal_field_id").Nullable().References("legal_fields").NullOnDelete()
		table.ForeignID("legal_status_id").Nullable().References("legal_statuses").NullOnDelete()
		table.Text("source").Nullable()
		table.Text("abstract").Nullable()
		table.String("cover_image").Nullable()
		table.String("label").Nullable()
		table.Boolean("is_published").Default(false)
		table.Boolean("is_featured").Default(true)
		table.Boolean("is_hidden").Default(false)
		table.Boolean("is_integrated").Default(true)
		table.Integer("view_count").Default(0)
		table.Integer("download_count").Default(0)
		addAuditColumns(table)

		table.Check("documents_type_code_check", "document_type_code IN (1, 2, 3, 4)")
		table.Index("document_type_id")
		table.Index("legal_field_id")
		table.Index("legal_status_id")
	}); err != nil {
		return err
	}

	for _, stmt := range []string{
		`ALTER TABLE documents ADD COLUMN search_vector tsvector`,
		`CREATE UNIQUE INDEX documents_slug_unique ON documents (slug) WHERE slug IS NOT NULL`,
		`CREATE INDEX documents_published_browse_idx ON documents (document_type_code, publication_year DESC) WHERE is_published = true`,
		`CREATE INDEX documents_search_vector_gin ON documents USING GIN (search_vector)`,
		`CREATE INDEX documents_title_trgm_gin ON documents USING GIN (title gin_trgm_ops)`,
	} {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}

	if err := schema.Create(ctx, "document_regulations", func(table *schema.Blueprint) {
		table.ForeignID("document_id").Primary().References("documents").CascadeOnDelete()
		table.String("regulation_number").Nullable()
		table.Date("enacted_date").Nullable()
		table.Date("promulgated_date").Nullable()
		table.Date("read_date").Nullable()
		table.String("initiative").Nullable()
		table.ForeignID("initiator_id").Nullable().References("initiators").NullOnDelete()
		table.String("signatory").Nullable()
		table.ForeignID("government_affair_id").Nullable().References("government_affairs").NullOnDelete()
		table.ForeignID("region_id").Nullable().References("regions").NullOnDelete()
		table.String("status_note").Nullable()
		table.String("last_status").Nullable()
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE INDEX document_regulations_number_trgm_gin ON document_regulations USING GIN (regulation_number gin_trgm_ops)`); err != nil {
		return err
	}

	if err := schema.Create(ctx, "document_publications", func(table *schema.Blueprint) {
		table.ForeignID("document_id").Primary().References("documents").CascadeOnDelete()
		table.String("call_number").Nullable()
		table.String("edition").Nullable()
		table.String("printing").Nullable()
		table.String("isbn").Nullable()
		table.String("physical_description").Nullable()
		table.String("series_title").Nullable()
		table.String("specific_detail_info").Nullable()
		table.String("book_registration_number").Nullable()
		table.ForeignID("classification_id").Nullable().References("classifications").NullOnDelete()
		table.ForeignID("material_designation_id").Nullable().References("material_designations").NullOnDelete()
		table.ForeignID("publication_frequency_id").Nullable().References("publication_frequencies").NullOnDelete()
		table.String("acquisition_source").Nullable()
		table.Text("responsibility_statement").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "document_court_decisions", func(table *schema.Blueprint) {
		table.ForeignID("document_id").Primary().References("documents").CascadeOnDelete()
		table.String("court_institution").Nullable()
		table.String("applicant").Nullable()
		table.String("respondent").Nullable()
		table.String("case_type").Nullable()
		table.String("sub_classification").Nullable()
		table.String("verdict_status").Nullable()
		table.String("final_and_binding").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "document_attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.String("file_path").Nullable()
		table.String("external_url").Nullable()
		table.String("description").Nullable()
		table.String("fulltext_path").Nullable()
		table.String("access_level").Nullable()
		table.String("restriction_note").Nullable()
		table.SmallInteger("status").Default(1)
		table.Boolean("is_integrated").Default(true)
		table.Integer("sort_order").Nullable()
		addAuditColumns(table)

		table.Index("document_id")
		table.Index("file_path")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "document_abstracts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.String("subject").Nullable()
		table.SmallInteger("year").Nullable()
		table.String("abbreviation").Nullable()
		table.String("title").Nullable()
		table.String("file_path").Nullable()
		table.Text("body_1").Nullable()
		table.Text("body_2").Nullable()
		table.Text("body_3").Nullable()
		table.Text("note_1").Nullable()
		table.Text("note_2").Nullable()
		table.Text("note_3").Nullable()
		table.Text("note_4").Nullable()
		table.Text("note_5").Nullable()
		addAuditColumns(table)

		table.Index("document_id")
		table.Index("file_path")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "document_subjects", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.String("subject")
		table.String("subject_type").Default("")
		table.String("subject_kind").Default("")
		table.String("status").Nullable()
		table.Boolean("is_integrated").Default(true)
		addAuditColumns(table)

		table.Index("document_id")
		table.Index("subject")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "document_authors", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.ForeignID("author_id").Nullable().References("authors").NullOnDelete()
		table.ForeignID("author_category_id").Nullable().References("author_categories").NullOnDelete()
		table.ForeignID("author_type_id").Nullable().References("author_types").NullOnDelete()
		table.String("status").Nullable()
		table.Boolean("is_integrated").Default(true)
		addAuditColumns(table)

		table.Index("document_id")
		table.Index("author_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "document_statuses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.String("regulation_status").Nullable()
		table.ForeignID("target_document_id").Nullable().References("documents").NullOnDelete()
		table.Text("target_reference_text").Nullable()
		table.Text("note").Nullable()
		table.TimestampTZ("effective_at").Nullable()
		table.String("status").Nullable()
		table.Boolean("is_integrated").Default(true)
		table.Integer("sort_order").Nullable()
		addAuditColumns(table)

		table.Index("document_id")
		table.Index("target_document_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "document_relations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("source_document_id").References("documents").CascadeOnDelete()
		table.ForeignID("target_document_id").Nullable().References("documents").NullOnDelete()
		table.String("relation_type").Length(32)
		table.String("target_title").Nullable()
		table.String("relation_status").Nullable()
		table.Text("note").Nullable()
		table.Boolean("is_integrated").Default(true)
		table.Integer("sort_order").Nullable()
		addAuditColumns(table)

		table.Check("document_relations_type_check", "relation_type IN ('document', 'regulation')")
		table.Index("source_document_id")
		table.Index("target_document_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "judicial_reviews", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.String("decision_summary").Nullable()
		table.String("review_status").Nullable()
		table.Text("note").Nullable()
		table.Boolean("is_integrated").Default(true)
		table.Integer("sort_order").Nullable()
		addAuditColumns(table)

		table.Index("document_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "verification_notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.Text("note")
		addAuditColumns(table)

		table.Index("document_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "activity_logs", func(table *schema.Blueprint) {
		table.ID()
		table.String("controller").Nullable()
		table.ForeignID("document_id").Nullable().References("documents").NullOnDelete()
		table.Text("description").Nullable()
		table.String("action").Nullable()
		addAuditColumns(table)

		table.Index("document_id")
		table.Index("created_at")
	})
}
