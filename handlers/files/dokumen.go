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
	access, err := appstorage.ResolveDocumentFileAccess(r, filename, user)
	if err != nil {
		if errors.Is(err, appstorage.ErrInvalidKey) {
			return web.Abort(http.StatusBadRequest)
		}
		return web.Fail(err)
	}
	if !access.Allowed {
		if access.Found {
			return web.Abort(http.StatusForbidden)
		}
		return web.Abort(http.StatusNotFound)
	}

	if r.Method == http.MethodGet && len(access.PublishedDocumentIDs) > 0 {
		if _, err := storage.From(r).Stat(r, key); err == nil {
			_ = appstorage.IncrementDocumentDownloadCountByIDs(r, access.PublishedDocumentIDs)
		}
	}

	return web.DiskFile(storage.From(r), key)
}

func ShowFeed(r *web.Request) *web.Response {
	return web.DiskFile(storage.From(r), "feed/document.json").
		WithHeader("Content-Type", "application/json; charset=utf-8")
}
