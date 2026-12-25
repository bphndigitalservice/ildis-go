package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	ctx := r.Context()

	totalDocs, _ := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM documents`)
	publishedDocs, _ := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM documents WHERE is_published = TRUE`)
	draftDocs := totalDocs - publishedDocs
	totalDraftRegs, _ := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM draft_regulations`)
	totalUsers, _ := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM users`)
	pendingFeedback, _ := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM public_feedback WHERE status = 'pending'`)

	recentLogs, _ := model.Query[models.ActivityLog]().
		OrderByDesc("id").
		Limit(10).
		Get(ctx)

	return inertia.Render("admin/Dashboard", inertia.Props{
		"summary": map[string]any{
			"total_documents":       totalDocs,
			"published_documents":   publishedDocs,
			"unpublished_documents": draftDocs,
			"draft_regulations":     totalDraftRegs,
			"total_users":           totalUsers,
			"pending_feedback":      pendingFeedback,
		},
		"recent_logs": recentLogs,
	})
}
