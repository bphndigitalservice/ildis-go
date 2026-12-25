package feature_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestCmsAnalyticsSchema(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	expectedTables := []string{
		"draft_statuses",
		"draft_regulations",
		"draft_requests",
		"news_categories",
		"news",
		"public_feedback",
		"suggestions",
		"satisfaction_options",
		"satisfaction_surveys",
		"site_settings",
		"footer_sections",
		"footer_links",
		"visitor_logs",
		"visitor_stats",
	}

	for _, table := range expectedTables {
		exists, err := db.SelectOne[bool](ctx, `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.tables
				WHERE table_schema = 'public' AND table_name = ?
			)
		`, table)
		if err != nil {
			t.Fatalf("checking table %s: %v", table, err)
		}
		if !exists {
			t.Fatalf("expected table %q to exist", table)
		}
	}

	guestbookExists, err := db.SelectOne[bool](ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = ?
		)
	`, "guestbook_entries")
	if err != nil {
		t.Fatalf("checking table guestbook_entries: %v", err)
	}
	if guestbookExists {
		t.Fatal("expected guestbook_entries table to be dropped")
	}

	// Verify unique news.slug
	s := "peluncuran-jdih-2026"
	n1 := models.News{
		PublishedDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Title:         "Peluncuran JDIH 2026",
		Slug:          &s,
		Body:          "Isi berita pertama.",
		IsPublished:   true,
	}
	if err := model.Create(ctx, &n1); err != nil {
		t.Fatalf("create news: %v", err)
	}

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		n2 := models.News{
			PublishedDate: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
			Title:         "Duplikat Slug",
			Slug:          &s,
			Body:          "Harus gagal.",
			IsPublished:   true,
		}
		return model.Create(txCtx, &n2)
	}); err == nil {
		t.Fatal("expected unique violation on duplicate news.slug")
	}

	// Verify UNIQUE NULLS NOT DISTINCT on visitor_stats(stat_type, stat_date, document_id)
	statDate := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	if err := db.Table("visitor_stats").Insert(ctx, db.Values{
		"stat_type":     "daily",
		"stat_date":     statDate,
		"document_id":   nil,
		"total_visits":  100,
		"unique_visits": 80,
	}); err != nil {
		t.Fatalf("insert first site-wide visitor_stat: %v", err)
	}

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		return db.Table("visitor_stats").Insert(txCtx, db.Values{
			"stat_type":     "daily",
			"stat_date":     statDate,
			"document_id":   nil,
			"total_visits":  120,
			"unique_visits": 90,
		})
	}); err == nil {
		t.Fatal("expected UNIQUE NULLS NOT DISTINCT conflict for duplicate site-wide visitor_stats row with NULL document_id")
	}

	// Verify CHECK constraint on visitor_stats.stat_type
	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		return db.Table("visitor_stats").Insert(txCtx, db.Values{
			"stat_type":     "hourly",
			"stat_date":     statDate,
			"total_visits":  1,
			"unique_visits": 1,
		})
	}); err == nil {
		t.Fatal("expected CHECK constraint violation for invalid visitor_stats.stat_type")
	}

	// Verify legislation formation FK & draft_regulations
	status := models.DraftStatus{Name: "Pembahasan"}
	if err := model.Create(ctx, &status); err != nil {
		t.Fatal(err)
	}
	draftSlug := "ruu-data-nasional"
	draft := models.DraftRegulation{
		Title:         "RUU Data Nasional",
		Slug:          &draftSlug,
		DraftStatusID: &status.ID,
		IsPublished:   true,
	}
	if err := model.Create(ctx, &draft); err != nil {
		t.Fatal(err)
	}
}
