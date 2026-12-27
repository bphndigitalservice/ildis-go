package cms

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	return web.Redirect("/admin/cms/news")
}

func FeedbackIndex(r *web.Request) *web.Response {
	feedback, err := model.Query[models.PublicFeedback]().OrderByDesc("id").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/cms/Feedback", inertia.Props{
		"feedback": feedback,
	})
}

func ApproveFeedback(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	item, err := model.Find[models.PublicFeedback](r.Context(), id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	now := time.Now()
	item.Status = "approved"
	item.UpdatedAt = &now
	if err := model.Save(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Masukan disetujui.")
	return web.Redirect("/admin/cms/feedback")
}
