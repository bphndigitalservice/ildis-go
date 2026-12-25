package visitor_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/services/visitor"
	"app/tests"
)

func TestVisitorAggregateRollupsPreserveHistoricalPeriods(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	target := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	historical := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)

	// Seed an unrelated historical stat row that must remain untouched
	if err := db.Table("visitor_stats").Insert(ctx, db.Values{
		"stat_type":     models.VisitorStatDaily,
		"stat_date":     historical,
		"document_id":   nil,
		"total_visits":  50,
		"unique_visits": 40,
	}); err != nil {
		t.Fatal(err)
	}

	// Seed 3 visitor_logs on target date (2 unique visitors, 1 repeat; 2 for doc "42", 1 site-wide)
	logs := []db.Values{
		{
			"visitor_fingerprint": "fp-1",
			"visitor_cookie_id":   "ck-1",
			"document_id":         "42",
			"page_url":            "/peraturan/uu-42",
			"visit_date":          target,
			"visit_time":          target.Add(1 * time.Hour),
			"is_unique":           true,
		},
		{
			"visitor_fingerprint": "fp-1",
			"visitor_cookie_id":   "ck-1",
			"document_id":         "42",
			"page_url":            "/peraturan/uu-42",
			"visit_date":          target,
			"visit_time":          target.Add(2 * time.Hour),
			"is_unique":           false,
		},
		{
			"visitor_fingerprint": "fp-2",
			"visitor_cookie_id":   "ck-2",
			"document_id":         nil,
			"page_url":            "/",
			"visit_date":          target,
			"visit_time":          target.Add(3 * time.Hour),
			"is_unique":           true,
		},
	}
	for _, row := range logs {
		if err := db.Table("visitor_logs").Insert(ctx, row); err != nil {
			t.Fatal(err)
		}
	}

	if err := visitor.Aggregate(ctx, target); err != nil {
		t.Fatalf("visitor.Aggregate: %v", err)
	}

	// Historical row still intact
	client.AssertDatabaseHas("visitor_stats", db.Values{
		"stat_type":    models.VisitorStatDaily,
		"stat_date":    historical,
		"total_visits": 50,
	})

	// Site-wide daily rollup = 3 total, 2 unique
	type statCounts struct {
		TotalVisits  int
		UniqueVisits int
	}
	dailySite, err := db.SelectOne[statCounts](ctx, `
		SELECT total_visits, unique_visits
		FROM visitor_stats
		WHERE stat_type = 'daily' AND stat_date = ? AND document_id IS NULL
	`, target)
	if err != nil {
		t.Fatalf("query daily site stat: %v", err)
	}
	if dailySite.TotalVisits != 3 || dailySite.UniqueVisits != 2 {
		t.Fatalf("expected daily site visits 3/2, got %d/%d", dailySite.TotalVisits, dailySite.UniqueVisits)
	}

	// Per-document daily rollup for doc "42" = 2 total, 1 unique
	dailyDoc, err := db.SelectOne[statCounts](ctx, `
		SELECT total_visits, unique_visits
		FROM visitor_stats
		WHERE stat_type = 'daily' AND stat_date = ? AND document_id = '42'
	`, target)
	if err != nil {
		t.Fatalf("query daily doc stat: %v", err)
	}
	if dailyDoc.TotalVisits != 2 || dailyDoc.UniqueVisits != 1 {
		t.Fatalf("expected daily doc visits 2/1, got %d/%d", dailyDoc.TotalVisits, dailyDoc.UniqueVisits)
	}

	// All-time site rollup exists
	allTimeSite, err := db.SelectOne[statCounts](ctx, `
		SELECT total_visits, unique_visits
		FROM visitor_stats
		WHERE stat_type = 'all_time' AND document_id IS NULL
	`)
	if err != nil {
		t.Fatalf("query all_time site stat: %v", err)
	}
	if allTimeSite.TotalVisits != 3 || allTimeSite.UniqueVisits != 2 {
		t.Fatalf("expected all_time site visits 3/2, got %d/%d", allTimeSite.TotalVisits, allTimeSite.UniqueVisits)
	}
}
