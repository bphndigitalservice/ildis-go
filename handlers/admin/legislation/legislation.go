package legislation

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

type DraftForm struct {
	Title       string `json:"title"`
	Year        string `json:"year"`
	Summary     string `json:"summary"`
	IsPublished bool   `json:"is_published"`
}

func (f *DraftForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	drafts, err := model.Query[models.DraftRegulation]().OrderByDesc("id").Limit(50).Get(ctx)
	if err != nil {
		return web.Fail(err)
	}
	requests, _ := model.Query[models.DraftRequest]().OrderByDesc("id").Limit(20).Get(ctx)

	return inertia.Render("admin/legislation/Index", inertia.Props{
		"drafts":   drafts,
		"requests": requests,
	})
}

func Store(r *web.Request) *web.Response {
	in, err := r.Validate[DraftForm]()
	if err != nil {
		return web.Fail(err)
	}
	ctx := r.Context()
	now := time.Now()
	draft := models.DraftRegulation{
		Title:       strings.TrimSpace(in.Title),
		IsPublished: in.IsPublished,
		CreatedAt:   &now,
		UpdatedAt:   &now,
	}
	if y := strings.TrimSpace(in.Year); y != "" {
		draft.Year = &y
	}
	if s := strings.TrimSpace(in.Summary); s != "" {
		draft.Summary = &s
	}
	if err := model.Create(ctx, &draft); err != nil {
		return web.Fail(err)
	}
	uniqueSlug, err := slug.EnsureUnique(ctx, "draft_regulations", slug.Build(draft.Title, "", "", in.Year, slug.DefaultMaxLen), draft.ID)
	if err == nil {
		draft.Slug = &uniqueSlug
		_ = model.Save(ctx, &draft)
	}
	return web.Redirect("/admin/legislation")
}

func Destroy(r *web.Request) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	draft, err := model.Find[models.DraftRegulation](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := model.Delete(ctx, &draft); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/legislation")
}
