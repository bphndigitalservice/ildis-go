package reports

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/feed"
)

func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	verificationNotes, _ := model.Query[models.VerificationNote]().OrderByDesc("id").Limit(50).Get(ctx)
	activityLogs, _ := model.Query[models.ActivityLog]().OrderByDesc("id").Limit(50).Get(ctx)
	visitorStats, _ := model.Query[models.VisitorStat]().
		WhereNull("document_id").
		OrderByDesc("stat_date").
		Limit(30).
		Get(ctx)

	return inertia.Render("admin/reports/Index", inertia.Props{
		"verification_notes": verificationNotes,
		"activity_logs":      activityLogs,
		"visitor_stats":      visitorStats,
	})
}

func GenerateFeed(r *web.Request) *web.Response {
	count, err := feed.Generate(r.Context(), feed.Options{
		OutputKey: "feed/document.json",
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"status": "ok",
		"count":  count,
		"path":   "feed/document.json",
	})
}
