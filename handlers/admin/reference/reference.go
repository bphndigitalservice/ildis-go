package reference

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
)

type LegalFieldForm struct {
	Name string `json:"name"`
}

func (f *LegalFieldForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	docTypes, _ := model.Query[models.DocumentType]().OrderBy("id").Limit(100).Get(ctx)
	legalFields, _ := model.Query[models.LegalField]().OrderBy("name").Limit(100).Get(ctx)
	languages, _ := model.Query[models.Language]().OrderBy("name").Limit(100).Get(ctx)
	publishers, _ := model.Query[models.Publisher]().OrderBy("name").Limit(100).Get(ctx)
	initiators, _ := model.Query[models.Initiator]().OrderBy("name").Limit(100).Get(ctx)

	return inertia.Render("admin/reference/Index", inertia.Props{
		"document_types": docTypes,
		"legal_fields":   legalFields,
		"languages":      languages,
		"publishers":     publishers,
		"initiators":     initiators,
	})
}

func StoreLegalField(r *web.Request) *web.Response {
	in, err := r.Validate[LegalFieldForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	item := models.LegalField{
		Name:      strings.TrimSpace(in.Name),
		CreatedAt: &now,
		UpdatedAt: &now,
	}
	if err := model.Create(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/reference")
}

func DestroyLegalField(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	item, err := model.Find[models.LegalField](r.Context(), id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := model.Delete(r.Context(), &item); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/reference")
}
