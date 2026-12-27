package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/visitor"
	"app/tests"
)

func TestPublicVisitTrackingUpdatesLogsAndFooterProps(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// First visit to "/" from visitor 1 -> increments today/week/month/year to 1.
	client.Get("/").AssertOK().AssertInertia("public/Home").
		AssertCookiePresent("ildis_visitor").
		AssertProp("visitor.today", 1).
		AssertProp("visitor.week", 1).
		AssertProp("visitor.month", 1).
		AssertProp("visitor.year", 1)

	// Second visit from same visitor on the same day -> total_visits = 2, unique_visits = 1.
	client.Get("/tentang-kami").AssertOK().AssertInertia("public/Profile").
		AssertProp("visitor.today", 1).
		AssertProp("visitor.week", 1).
		AssertProp("visitor.month", 1).
		AssertProp("visitor.year", 1)

	today := time.Now().UTC().Truncate(24 * time.Hour)
	client.AssertDatabaseCount("visitor_logs", 2)
	client.AssertDatabaseHas("visitor_stats", db.Values{
		"stat_type":     models.VisitorStatDaily,
		"stat_date":     today,
		"total_visits":  2,
		"unique_visits": 1,
	})

	// Running visitor.Aggregate preserves exact counts.
	if err := visitor.Aggregate(ctx, today); err != nil {
		t.Fatalf("visitor.Aggregate: %v", err)
	}
	client.AssertDatabaseHas("visitor_stats", db.Values{
		"stat_type":     models.VisitorStatDaily,
		"stat_date":     today,
		"total_visits":  2,
		"unique_visits": 1,
	})
}

func TestVisitorTrackingSkipsPrefetchAdminAndAssets(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// Prefetch request must not be counted.
	client.WithHeader("Sec-Purpose", "prefetch").Get("/").AssertOK()
	client.AssertDatabaseCount("visitor_logs", 0)

	// Partial Inertia reload must not be counted.
	client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Partial-Component", "public/Home").
		WithHeader("X-Inertia-Partial-Data", "visitor").
		Get("/")
	client.AssertDatabaseCount("visitor_logs", 0)

	// Sitemap, login, and 404 routes must not be counted.
	client.Get("/sitemap.xml").AssertOK()
	client.Get("/login").AssertOK()
	client.Get("/halaman-tidak-ada").AssertStatus(http.StatusNotFound)
	client.AssertDatabaseCount("visitor_logs", 0)

	// Admin route (even if authenticated) must not be counted.
	email := "admin@example.com"
	user := models.User{
		Name:     "Admin",
		Username: "admin",
		Email:    &email,
		Password: "hashed",
		Status:   models.UserStatusActive,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/admin").AssertStatus(http.StatusOK)
	client.AssertDatabaseCount("visitor_logs", 0)
}
