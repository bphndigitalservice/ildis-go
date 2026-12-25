package cms

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/slug"
)

type NewsForm struct {
	Title       string `json:"title"`
	Body        string `json:"body"`
	IsPublished bool   `json:"is_published"`
}

func (f *NewsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(500)),
		rule.Field(&f.Body, rule.Required),
	)
}

type SettingForm struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (f *SettingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	newsList, _ := model.Query[models.News]().OrderByDesc("id").Limit(30).Get(ctx)
	settings, _ := model.Query[models.SiteSetting]().OrderBy("key").Limit(100).Get(ctx)
	feedback, _ := model.Query[models.PublicFeedback]().OrderByDesc("id").Limit(30).Get(ctx)
	guestbook, _ := model.Query[models.GuestbookEntry]().OrderByDesc("id").Limit(30).Get(ctx)

	return inertia.Render("admin/cms/Index", inertia.Props{
		"news":      newsList,
		"settings":  settings,
		"feedback":  feedback,
		"guestbook": guestbook,
	})
}

func StoreNews(r *web.Request) *web.Response {
	in, err := r.Validate[NewsForm]()
	if err != nil {
		return web.Fail(err)
	}
	ctx := r.Context()
	now := time.Now()
	article := models.News{
		Title:         strings.TrimSpace(in.Title),
		Body:          strings.TrimSpace(in.Body),
		PublishedDate: now,
		IsPublished:   in.IsPublished,
		CreatedAt:     &now,
		UpdatedAt:     &now,
	}
	if err := model.Create(ctx, &article); err != nil {
		return web.Fail(err)
	}
	uniqueSlug, err := slug.EnsureUnique(ctx, "news", slug.Normalize(article.Title, slug.DefaultMaxLen), article.ID)
	if err == nil {
		article.Slug = &uniqueSlug
		_ = model.Save(ctx, &article)
	}
	return web.Redirect("/admin/cms")
}

func UpdateSetting(r *web.Request) *web.Response {
	in, err := r.Validate[SettingForm]()
	if err != nil {
		return web.Fail(err)
	}
	ctx := r.Context()
	now := time.Now()
	val := strings.TrimSpace(in.Value)
	existing, err := model.Query[models.SiteSetting]().WhereEq("key", in.Key).First(ctx)
	if err == nil {
		existing.Value = &val
		existing.UpdatedAt = &now
		if err := model.Save(ctx, &existing); err != nil {
			return web.Fail(err)
		}
	} else {
		item := models.SiteSetting{
			Key:       strings.TrimSpace(in.Key),
			Value:     &val,
			CreatedAt: &now,
			UpdatedAt: &now,
		}
		if err := model.Create(ctx, &item); err != nil {
			return web.Fail(err)
		}
	}
	return web.Redirect("/admin/cms")
}

func ApproveFeedback(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	item, err := model.Find[models.PublicFeedback](r.Context(), id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	now := time.Now()
	item.Status = "approved"
	item.UpdatedAt = &now
	if err := model.Save(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/cms")
}
