package news

import (
	"net/http"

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
	item, err := models.FindPublishedNews(r, r.PathValue("slug"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("public/NewsShow", inertia.Props{
		"item": item,
	})
}
