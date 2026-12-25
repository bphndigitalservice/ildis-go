package news

import (
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.News]().
		WhereEq("is_published", true).
		OrderByDesc("published_date").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("public/NewsIndex", inertia.Props{
		"news": items,
	})
}

func Show(r *web.Request) *web.Response {
	slugParam := r.PathValue("slug")
	item, err := model.Query[models.News]().
		WhereEq("is_published", true).
		WhereEq("slug", slugParam).
		First(r)
	if err != nil {
		if id, parseErr := strconv.ParseInt(slugParam, 10, 64); parseErr == nil {
			item, err = model.Query[models.News]().
				WhereEq("is_published", true).
				WhereEq("id", id).
				First(r)
		}
		if err != nil {
			return web.Abort(http.StatusNotFound)
		}
	}

	return inertia.Render("public/NewsShow", inertia.Props{
		"item": item,
	})
}
