package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCMSAndAnalyticsTables(ctx context.Context) error {
	// Legislation Formation (Pembentukan PUU)
	if err := schema.Create(ctx, "draft_statuses", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("description").Nullable()
		table.Integer("sort_order").Default(0)
		addAuditColumns(table)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "draft_regulations", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.String("slug").Nullable()
		table.ForeignID("document_type_id").Nullable().References("document_types").NullOnDelete()
		table.ForeignID("draft_status_id").Nullable().References("draft_statuses").NullOnDelete()
		table.ForeignID("initiator_id").Nullable().References("initiators").NullOnDelete()
		table.String("year").Length(16).Nullable()
		table.Text("summary").Nullable()
		table.String("file_path").Nullable()
		table.String("academic_paper_path").Nullable()
		table.Boolean("is_published").Default(false)
		addAuditColumns(table)

		table.Index("draft_status_id")
		table.Index("year")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX draft_regulations_slug_unique ON draft_regulations (slug) WHERE slug IS NOT NULL`); err != nil {
		return err
	}

	if err := schema.Create(ctx, "draft_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("draft_regulation_id").Nullable().References("draft_regulations").NullOnDelete()
		table.String("requester_name")
		table.String("requester_email").Nullable()
		table.String("requester_phone").Length(64).Nullable()
		table.String("institution").Nullable()
		table.String("subject").Nullable()
		table.Text("message").Nullable()
		table.String("attachment_path").Nullable()
		table.String("status").Length(32).Default("pending")
		addAuditColumns(table)

		table.Index("draft_regulation_id")
	}); err != nil {
		return err
	}

	// News & Categories
	if err := schema.Create(ctx, "news_categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("parent_id").Nullable().References("news_categories").NullOnDelete()
		table.String("name")
		table.String("status").Nullable()
		addAuditColumns(table)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "news", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("category_id").Nullable().References("news_categories").NullOnDelete()
		table.Date("published_date")
		table.String("title")
		table.String("slug").Nullable()
		table.Text("body")
		table.Text("image_path").Nullable()
		table.Boolean("is_published").Default(false)
		addAuditColumns(table)

		table.Index("published_date")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX news_slug_unique ON news (slug) WHERE slug IS NOT NULL`); err != nil {
		return err
	}

	// Community Submissions & Surveys
	if err := schema.Create(ctx, "guestbook_entries", func(table *schema.Blueprint) {
		table.ID()
		table.String("guest_name")
		table.String("institution").Nullable()
		table.Date("visit_date").Nullable()
		table.String("membership").Nullable()
		table.String("phone").Length(100).Nullable()
		table.String("email").Length(100).Nullable()
		table.String("purpose").Length(255).Nullable()
		addAuditColumns(table)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "public_feedback", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("draft_regulation_id").Nullable().References("draft_regulations").NullOnDelete()
		table.ForeignID("document_id").Nullable().References("documents").NullOnDelete()
		table.String("sender_name")
		table.String("sender_email").Nullable()
		table.String("sender_phone").Length(64).Nullable()
		table.String("institution").Nullable()
		table.Text("comment")
		table.String("attachment_path").Nullable()
		table.String("status").Length(32).Default("pending")
		addAuditColumns(table)

		table.Index("draft_regulation_id")
		table.Index("document_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "suggestions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Nullable()
		table.String("email").Nullable()
		table.Text("message").Nullable()
		table.Date("submitted_date").Nullable()
		table.SmallInteger("status").Default(0)
		table.TimestampsTZ()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "satisfaction_options", func(table *schema.Blueprint) {
		table.ID()
		table.String("label")
		table.TimestampsTZ()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "satisfaction_surveys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("satisfaction_option_id").Nullable().References("satisfaction_options").NullOnDelete()
		table.String("ip_address").Length(64).Nullable()
		table.String("comment").Length(1000).Nullable()
		table.TimestampsTZ()

		table.Index("satisfaction_option_id")
	}); err != nil {
		return err
	}

	// Site Settings & Footer
	if err := schema.Create(ctx, "site_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Unique()
		table.Text("value").Nullable()
		table.Text("default_value").Nullable()
		table.String("kind").Nullable()
		table.TimestampsTZ()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "footer_sections", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.String("section_type").Length(20).Default("nav")
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "footer_links", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("section_id").References("footer_sections").CascadeOnDelete()
		table.String("label")
		table.String("url").Length(500).Default("#")
		table.String("icon_class").Length(100).Nullable()
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.Boolean("open_in_new_tab").Default(false)
		table.TimestampsTZ()

		table.Index("section_id")
	}); err != nil {
		return err
	}

	// Visitor Analytics
	if err := schema.Create(ctx, "visitor_logs", func(table *schema.Blueprint) {
		table.ID()
		table.String("visitor_fingerprint").Length(64)
		table.String("visitor_cookie_id").Length(64)
		table.String("document_id").Length(100).Nullable()
		table.String("page_url").Length(500)
		table.Date("visit_date")
		table.TimestampTZ("visit_time")
		table.Boolean("is_unique").Default(false)
		table.TimestampTZ("created_at").UseCurrent()

		table.Index("visit_date")
		table.Index("document_id")
		table.Index("visitor_fingerprint", "visit_date")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "visitor_stats", func(table *schema.Blueprint) {
		table.ID()
		table.String("stat_type").Length(16)
		table.Date("stat_date")
		table.String("document_id").Length(100).Nullable()
		table.Integer("total_visits").Default(0)
		table.Integer("unique_visits").Default(0)
		table.TimestampTZ("updated_at").UseCurrent()

		table.Check("visitor_stats_type_check", "stat_type IN ('daily', 'weekly', 'monthly', 'yearly', 'all_time')")
		table.Index("stat_type", "stat_date")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `
		ALTER TABLE visitor_stats
		ADD CONSTRAINT visitor_stats_type_date_doc_unique
		UNIQUE NULLS NOT DISTINCT (stat_type, stat_date, document_id)
	`)
	return err
}
