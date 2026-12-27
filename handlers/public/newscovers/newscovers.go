package newscovers

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
	"app/services/newscover"
)

func Show(r *web.Request) *web.Response {
	item, err := models.FindPublishedNews(r, r.PathValue("slug"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return newscover.Serve(r, item, "")
}

func ShowThumb(r *web.Request) *web.Response {
	item, err := models.FindPublishedNews(r, r.PathValue("slug"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return newscover.Serve(r, item, newscover.Thumb)
}

func RedirectSampul(r *web.Request) *web.Response {
	return web.Redirect("/berita/" + r.PathValue("slug") + "/cover")
}
