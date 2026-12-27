package files

import (
	"errors"
	"net/http"

	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	appstorage "app/services/storage"
)

func ShowDokumen(r *web.Request) *web.Response {
	filename := r.PathValue("filename")
	key, err := appstorage.SafeKey("dokumen", filename)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}

	user := models.CurrentUser(r)
	allowed, found, err := appstorage.CanAccessDocumentFile(r, filename, user)
	if err != nil {
		if errors.Is(err, appstorage.ErrInvalidKey) {
			return web.Abort(http.StatusBadRequest)
		}
		return web.Fail(err)
	}
	if !allowed {
		if found {
			return web.Abort(http.StatusForbidden)
		}
		return web.Abort(http.StatusNotFound)
	}

	if r.Method == http.MethodGet {
		if _, err := storage.From(r).Stat(r, key); err == nil {
			_ = appstorage.IncrementDocumentDownloadCount(r, filename)
		}
	}

	return web.DiskFile(storage.From(r), key)
}

func ShowFeed(r *web.Request) *web.Response {
	return web.DiskFile(storage.From(r), "feed/document.json").
		WithHeader("Content-Type", "application/json; charset=utf-8")
}
