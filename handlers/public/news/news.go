package news

import (
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/newscover"
)

type newsItem struct {
	ID            int64             `json:"id"`
	Title         string            `json:"title"`
	Slug          *string           `json:"slug"`
	Body          string            `json:"body"`
	PublishedDate time.Time         `json:"published_date"`
	Cover         newscover.Payload `json:"cover"`
}

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.News]().
		WhereEq("is_published", true).
		OrderByDesc("published_date").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	covers, err := newscover.ForPublicList(r, items)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]newsItem, 0, len(items))
	for i, item := range items {
		rows = append(rows, buildPublicNewsItem(item, covers[i]))
	}

	return inertia.Render("public/NewsIndex", inertia.Props{
		"news": rows,
	})
}

func Show(r *web.Request) *web.Response {
	item, err := models.FindPublishedNews(r, r.PathValue("slug"))
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	row, err := publicNewsItem(r, item)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("public/NewsShow", inertia.Props{
		"item": row,
	})
}

func publicNewsItem(r *web.Request, item models.News) (newsItem, error) {
	cover, err := newscover.ForPublic(r, item)
	if err != nil {
		return newsItem{}, err
	}

	return buildPublicNewsItem(item, cover), nil
}

func buildPublicNewsItem(item models.News, cover newscover.Payload) newsItem {
	return newsItem{
		ID:            item.ID,
		Title:         item.Title,
		Slug:          item.Slug,
		Body:          item.Body,
		PublishedDate: item.PublishedDate,
		Cover:         cover,
	}
}
