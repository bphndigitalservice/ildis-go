package home

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type typeCount struct {
	DocumentTypeCode int16 `json:"document_type_code"`
	Count            int64 `json:"count"`
}

func Show(r *web.Request) *web.Response {
	counts, err := db.Select[typeCount](r, `
		SELECT document_type_code, COUNT(*) AS count
		FROM documents
		WHERE is_published = true AND is_hidden = false
		GROUP BY document_type_code
	`)
	if err != nil {
		return web.Fail(err)
	}

	latestDocs, err := model.Query[models.Document]().
		WhereEq("is_published", true).
		WhereEq("is_hidden", false).
		OrderByDesc("id").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	latestNews, err := model.Query[models.News]().
		WhereEq("is_published", true).
		OrderByDesc("published_date").
		OrderByDesc("id").
		Limit(4).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("public/Home", inertia.Props{
		"counts":     counts,
		"latestDocs": latestDocs,
		"latestNews": latestNews,
	})
}
