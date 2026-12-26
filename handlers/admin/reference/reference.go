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
	return web.Redirect("/admin/reference/legal-fields")
}

func Languages(r *web.Request) *web.Response {
	return nameList[models.Language](r, "languages")
}

func Publishers(r *web.Request) *web.Response {
	return nameList[models.Publisher](r, "publishers")
}

func Initiators(r *web.Request) *web.Response {
	return nameList[models.Initiator](r, "initiators")
}

func nameList[T any](r *web.Request, resource string) *web.Response {
	items, err := model.Query[T]().OrderBy("name").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/reference/Names", inertia.Props{
		"resource": resource,
		"items":    items,
	})
}

func LegalFields(r *web.Request) *web.Response {
	legalFields, err := model.Query[models.LegalField]().OrderBy("name").Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/reference/LegalFields", inertia.Props{
		"legal_fields": legalFields,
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
	return web.Redirect("/admin/reference/legal-fields")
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
	return web.Redirect("/admin/reference/legal-fields")
}
