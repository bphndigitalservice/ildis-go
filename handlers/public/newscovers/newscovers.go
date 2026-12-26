package newscovers

import (
	"net/http"

	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	appstorage "app/services/storage"
)

func Show(r *web.Request) *web.Response {
	item, err := models.FindPublishedNews(r, r.PathValue("slug"))
	if err != nil || item.ImagePath == nil {
		return web.Abort(http.StatusNotFound)
	}
	key, err := appstorage.SafeKey(appstorage.NewsCoverDir, *item.ImagePath)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), key)
}
