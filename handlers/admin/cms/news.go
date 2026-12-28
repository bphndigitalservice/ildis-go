package cms

import (
	"context"
	"html"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/newscover"
	"app/services/slug"
)

type NewsForm struct {
	Title         string      `json:"title"`
	Body          string      `json:"body"`
	PublishedDate string      `json:"published_date"`
	Image         *web.Upload `json:"image"`
	IsPublished   bool        `json:"is_published"`
}

func (f *NewsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(500)),
		rule.Field(&f.Body, rule.Required, rule.Func(nonEmptyHTML)),
		rule.Field(&f.PublishedDate, rule.Required, rule.DateFormat("2006-01-02")),
		rule.Field(&f.Image, rule.Image, rule.Mimes("png", "jpg", "webp"), rule.Max(10240)),
	)
}

var htmlTagPattern = regexp.MustCompile(`<[^>]*>`)

func nonEmptyHTML(_ context.Context, field validation.Field) error {
	text := htmlTagPattern.ReplaceAllString(field.String(), " ")
	text = html.UnescapeString(text)
	text = strings.ReplaceAll(text, "\u00a0", " ")
	if strings.TrimSpace(text) == "" {
		return field.Fail("Isi berita wajib diisi.")
	}
	return nil
}

type newsItem struct {
	ID            int64             `json:"id"`
	Title         string            `json:"title"`
	Slug          *string           `json:"slug"`
	Body          string            `json:"body"`
	PublishedDate time.Time         `json:"published_date"`
	IsPublished   bool              `json:"is_published"`
	Cover         newscover.Payload `json:"cover"`
}

func NewsIndex(r *web.Request) *web.Response {
	newsList, err := model.Query[models.News]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	covers, err := newscover.ForAdminList(r, newsList)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]newsItem, 0, len(newsList))
	for i, item := range newsList {
		rows = append(rows, buildNewsItem(item, covers[i]))
	}

	return inertia.Render("admin/cms/News", inertia.Props{
		"news": rows,
	})
}

func NewsCreate(r *web.Request) *web.Response {
	return inertia.Render("admin/cms/NewsForm", inertia.Props{})
}

func StoreNews(r *web.Request) *web.Response {
	in, err := r.Validate[NewsForm]()
	if err != nil {
		return web.Fail(err)
	}

	published, err := time.Parse("2006-01-02", in.PublishedDate)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	article := models.News{
		Title:         strings.TrimSpace(in.Title),
		Body:          strings.TrimSpace(in.Body),
		PublishedDate: published,
		IsPublished:   in.IsPublished,
		CreatedAt:     &now,
		UpdatedAt:     &now,
	}
	if err := db.Transaction(r, func(txCtx context.Context) error {
		if err := model.Create(txCtx, &article); err != nil {
			return err
		}

		uniqueSlug, err := slug.EnsureUnique(txCtx, "news", slug.Normalize(article.Title, slug.DefaultMaxLen), article.ID)
		if err != nil {
			return err
		}
		article.Slug = &uniqueSlug
		return model.Save(txCtx, &article)
	}); err != nil {
		return web.Fail(err)
	}

	if in.Image != nil {
		if err := newscover.Attach(r, &article, in.Image); err != nil {
			_ = newscover.Clear(r, &article)
			_ = model.Delete(r, &article)
			return web.Fail(err)
		}
	}

	return web.Redirect("/admin/cms/news/" + strconv.FormatInt(article.ID, 10))
}

func NewsShow(r *web.Request) *web.Response {
	item, resp := findNews(r)
	if resp != nil {
		return resp
	}

	payload, err := newsPayload(r, item)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/cms/NewsShow", inertia.Props{
		"item": payload,
	})
}

func NewsEdit(r *web.Request) *web.Response {
	item, resp := findNews(r)
	if resp != nil {
		return resp
	}

	payload, err := newsPayload(r, item)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/cms/NewsForm", inertia.Props{
		"item": payload,
	})
}

func UpdateNews(r *web.Request) *web.Response {
	item, resp := findNews(r)
	if resp != nil {
		return resp
	}

	in, err := r.Validate[NewsForm]()
	if err != nil {
		return web.Fail(err)
	}

	published, err := time.Parse("2006-01-02", in.PublishedDate)
	if err != nil {
		return web.Fail(err)
	}

	title := strings.TrimSpace(in.Title)
	titleChanged := item.Title != title
	now := date.Now(r)
	item.Title = title
	item.Body = strings.TrimSpace(in.Body)
	item.PublishedDate = published
	item.IsPublished = in.IsPublished
	item.UpdatedAt = &now

	if err := db.Transaction(r, func(txCtx context.Context) error {
		if titleChanged {
			uniqueSlug, err := slug.EnsureUnique(txCtx, "news", slug.Normalize(item.Title, slug.DefaultMaxLen), item.ID)
			if err != nil {
				return err
			}
			item.Slug = &uniqueSlug
		}
		return model.Save(txCtx, &item)
	}); err != nil {
		return web.Fail(err)
	}

	if in.Image != nil {
		if err := newscover.Attach(r, &item, in.Image); err != nil {
			return web.Fail(err)
		}
	}

	return web.Redirect("/admin/cms/news/" + strconv.FormatInt(item.ID, 10))
}

func DestroyNews(r *web.Request) *web.Response {
	item, resp := findNews(r)
	if resp != nil {
		return resp
	}

	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}
	if err := newscover.Clear(r, &item); err != nil {
		slog.WarnContext(r, "news: failed to clear media after delete", "news_id", item.ID, "error", err)
	}

	return web.Redirect("/admin/cms/news")
}

func NewsCover(r *web.Request) *web.Response {
	item, resp := findNews(r)
	if resp != nil {
		return resp
	}

	return newscover.Serve(r, item, "")
}

func NewsCoverThumb(r *web.Request) *web.Response {
	item, resp := findNews(r)
	if resp != nil {
		return resp
	}

	return newscover.Serve(r, item, newscover.Thumb)
}

func findNews(r *web.Request) (models.News, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return models.News{}, web.Abort(http.StatusNotFound)
	}
	item, err := model.Find[models.News](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return models.News{}, web.Abort(http.StatusNotFound)
		}
		return models.News{}, web.Fail(err)
	}

	return item, nil
}

func newsPayload(r *web.Request, item models.News) (newsItem, error) {
	cover, err := newscover.ForAdmin(r, item)
	if err != nil {
		return newsItem{}, err
	}

	return buildNewsItem(item, cover), nil
}

func buildNewsItem(item models.News, cover newscover.Payload) newsItem {
	return newsItem{
		ID:            item.ID,
		Title:         item.Title,
		Slug:          item.Slug,
		Body:          item.Body,
		PublishedDate: item.PublishedDate,
		IsPublished:   item.IsPublished,
		Cover:         cover,
	}
}
