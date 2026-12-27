package reference

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NameForm struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type namedRef[T any] interface {
	*T
	models.NamedReference
}

type namedResource[T any, PT namedRef[T]] struct {
	slug  string
	label string
	inUse func(*web.Request, int64) (bool, error)
}

var (
	languagesResource   = namedResource[models.Language, *models.Language]{slug: "languages", label: "Bahasa", inUse: documentUses("language_id")}
	publishersResource  = namedResource[models.Publisher, *models.Publisher]{slug: "publishers", label: "Penerbit", inUse: documentUses("publisher_id")}
	initiatorsResource  = namedResource[models.Initiator, *models.Initiator]{slug: "initiators", label: "Pemrakarsa", inUse: initiatorInUse}
	legalFieldsResource = namedResource[models.LegalField, *models.LegalField]{slug: "legal-fields", label: "Bidang hukum", inUse: documentUses("legal_field_id")}
)

func Index(r *web.Request) *web.Response {
	return web.Redirect("/admin/reference/legal-fields")
}

func RegisterRoutes(ref *routing.Router) {
	ref.Get("", Index).Name("admin.reference.index")
	registerNamed(ref, languagesResource)
	registerNamed(ref, publishersResource)
	registerNamed(ref, initiatorsResource)
	registerNamed(ref, legalFieldsResource)
}

func registerNamed[T any, PT namedRef[T]](ref *routing.Router, res namedResource[T, PT]) {
	name := strings.ReplaceAll(res.slug, "-", "_")
	ref.Get("/"+res.slug, res.Index).Name("admin.reference." + name + ".index")
	ref.Post("/"+res.slug, res.Store).Name("admin.reference." + name + ".store")
	ref.Put("/"+res.slug+"/{id}", res.Update).Name("admin.reference." + name + ".update")
	ref.Delete("/"+res.slug+"/{id}", res.Destroy).Name("admin.reference." + name + ".destroy")
}

func (res namedResource[T, PT]) Index(r *web.Request) *web.Response {
	items, err := model.Query[T]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/reference/Names", inertia.Props{
		"resource": res.slug,
		"items":    items,
	})
}

func (res namedResource[T, PT]) Store(r *web.Request) *web.Response {
	in, err := validateName[T](r, nil)
	if err != nil {
		return web.Fail(err)
	}

	var item T
	PT(&item).ApplyNamed(strings.TrimSpace(in.Name), optStr(in.Status), models.CurrentUserID(r), date.Now(r), true)
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", res.label+" berhasil ditambahkan")
	return web.Redirect("/admin/reference/" + res.slug)
}

func (res namedResource[T, PT]) Update(r *web.Request) *web.Response {
	item, resp := findNamed[T](r)
	if resp != nil {
		return resp
	}

	in, err := validateName[T](r, item)
	if err != nil {
		return web.Fail(err)
	}

	PT(&item).ApplyNamed(strings.TrimSpace(in.Name), optStr(in.Status), models.CurrentUserID(r), date.Now(r), false)
	if err := model.Save(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", res.label+" berhasil diubah")
	return web.Redirect("/admin/reference/" + res.slug)
}

func (res namedResource[T, PT]) Destroy(r *web.Request) *web.Response {
	item, resp := findNamed[T](r)
	if resp != nil {
		return resp
	}

	used, err := res.inUse(r, PT(&item).RefID())
	if err != nil {
		return web.Fail(err)
	}
	if used {
		inertia.Flash(r, "error", res.label+" tidak dapat dihapus karena dipakai modul lain")
		return web.Redirect("/admin/reference/" + res.slug)
	}

	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", res.label+" berhasil dihapus")
	return web.Redirect("/admin/reference/" + res.slug)
}

func validateName[T any](r *web.Request, ignore any) (NameForm, error) {
	var form NameForm
	unique := model.Unique[T]().IgnoreCase()
	if ignore != nil {
		unique = unique.Ignore(ignore)
	}
	err := r.ValidateInto(&form,
		rule.Field(&form.Name, rule.Required, rule.Max(255), unique),
		rule.Field(&form.Status, rule.In("Publish", "Tidak Publish")),
	)
	return form, err
}

func findNamed[T any](r *web.Request) (T, *web.Response) {
	var zero T
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return zero, web.Abort(http.StatusNotFound)
	}
	item, err := model.Find[T](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return zero, web.Abort(http.StatusNotFound)
		}
		return zero, web.Fail(err)
	}
	return item, nil
}

func documentUses(column string) func(*web.Request, int64) (bool, error) {
	return func(r *web.Request, id int64) (bool, error) {
		count, err := model.Query[models.Document]().WhereEq(column, id).Count(r)
		if err != nil {
			return false, err
		}
		return count > 0, nil
	}
}

func initiatorInUse(r *web.Request, id int64) (bool, error) {
	count, err := db.Table("document_regulations").WhereEq("initiator_id", id).Count(r)
	if err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}
	drafts, err := model.Query[models.DraftRegulation]().WhereEq("initiator_id", id).Count(r)
	if err != nil {
		return false, err
	}
	return drafts > 0, nil
}

func optStr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
