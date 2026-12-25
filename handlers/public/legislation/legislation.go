package legislation

import (
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	drafts, err := model.Query[models.DraftRegulation]().
		WhereEq("is_published", true).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("public/LegislationIndex", inertia.Props{
		"drafts": drafts,
	})
}

func Show(r *web.Request) *web.Response {
	slugParam := r.PathValue("slug")
	draft, err := model.Query[models.DraftRegulation]().
		WhereEq("is_published", true).
		WhereEq("slug", slugParam).
		First(r)
	if err != nil {
		if id, parseErr := strconv.ParseInt(slugParam, 10, 64); parseErr == nil {
			draft, err = model.Query[models.DraftRegulation]().
				WhereEq("is_published", true).
				WhereEq("id", id).
				First(r)
		}
		if err != nil {
			return web.Abort(http.StatusNotFound)
		}
	}

	return inertia.Render("public/LegislationShow", inertia.Props{
		"draft": draft,
	})
}
