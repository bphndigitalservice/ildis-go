package documenttypes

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

type DocumentTypeForm struct {
	Code         string `json:"code"`
	ParentID     *int64 `json:"parent_id"`
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
	Status       string `json:"status"`
}

func (f *DocumentTypeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(255)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Abbreviation, rule.Required, rule.Max(255)),
		rule.Field(&f.Status, rule.In("Publish", "Tidak Publish")),
	)
}

type DocumentTypeFilters struct {
	Q       string `json:"q"`
	PerPage int    `json:"per_page"`
}

type parentOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type legacyTypeQuery struct {
	ID string `json:"id"`
}

func LegacyCreate(r *web.Request) *web.Response {
	return web.Redirect("/admin/document-types/create")
}

func LegacyShow(r *web.Request) *web.Response {
	return redirectLegacyType(r, "")
}

func LegacyEdit(r *web.Request) *web.Response {
	return redirectLegacyType(r, "/edit")
}

func redirectLegacyType(r *web.Request, suffix string) *web.Response {
	q := legacyTypeQuery{}
	if err := r.QueryInto(&q); err != nil {
		return web.Fail(err)
	}
	id := strings.TrimSpace(q.ID)
	if id == "" {
		return web.Redirect("/admin/document-types")
	}
	return web.Redirect("/admin/document-types/" + id + suffix)
}

func Index(r *web.Request) *web.Response {
	filters := DocumentTypeFilters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	filters.Q = strings.TrimSpace(filters.Q)

	query := model.Query[models.DocumentType]()
	if filters.Q != "" {
		q := filters.Q
		query = query.WhereGroup(func(b *model.Builder[models.DocumentType]) *model.Builder[models.DocumentType] {
			return b.WhereContains("name", q).
				OrWhereLike("code", "%"+q+"%", false).
				OrWhereLike("abbreviation", "%"+q+"%", false)
		})
	}

	perPage := 20
	if filters.PerPage >= 5 && filters.PerPage <= 100 {
		perPage = filters.PerPage
	}

	page, err := query.OrderByDesc("id").Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	page = page.WithQueryString()

	parents, err := parentNames(r)
	if err != nil {
		return web.Fail(err)
	}
	parentOptionsList, err := parentOptions(r, 0)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/document-types/Index", inertia.Props{
		"document_types": page,
		"parents":        parents,
		"parent_options": parentOptionsList,
		"filters":        filters,
	})
}

func Create(r *web.Request) *web.Response {
	parents, err := parentOptions(r, 0)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/document-types/Form", inertia.Props{
		"document_type": nil,
		"parents":       parents,
	})
}

func Store(r *web.Request) *web.Response {
	in, err := r.Validate[DocumentTypeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := normalizeParent(r, &in, 0); err != nil {
		return err
	}

	now := time.Now()
	userID := currentUserID(r)
	item := models.DocumentType{
		Code:         strings.TrimSpace(in.Code),
		ParentID:     in.ParentID,
		Name:         strings.TrimSpace(in.Name),
		Abbreviation: strings.TrimSpace(in.Abbreviation),
		Status:       optStr(in.Status),
		IsIntegrated: true,
		CreatedBy:    userID,
		UpdatedBy:    userID,
		CreatedAt:    &now,
		UpdatedAt:    &now,
	}
	if err := model.Create(r.Context(), &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tipe dokumen berhasil ditambahkan")
	return web.Redirect("/admin/document-types/" + strconv.FormatInt(item.ID, 10))
}

func Show(r *web.Request) *web.Response {
	item, resp := findType(r)
	if resp != nil {
		return resp
	}

	var parent *models.DocumentType
	if item.ParentID != nil {
		found, findErr := model.Find[models.DocumentType](r.Context(), *item.ParentID)
		if findErr == nil {
			parent = &found
		}
	}

	return inertia.Render("admin/document-types/Show", inertia.Props{
		"document_type": item,
		"parent":        parent,
	})
}

func Edit(r *web.Request) *web.Response {
	item, resp := findType(r)
	if resp != nil {
		return resp
	}

	parents, err := parentOptions(r, item.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/document-types/Form", inertia.Props{
		"document_type": item,
		"parents":       parents,
	})
}

func Update(r *web.Request) *web.Response {
	item, resp := findType(r)
	if resp != nil {
		return resp
	}

	in, err := r.Validate[DocumentTypeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := normalizeParent(r, &in, item.ID); err != nil {
		return err
	}

	now := time.Now()
	item.Code = strings.TrimSpace(in.Code)
	item.ParentID = in.ParentID
	item.Name = strings.TrimSpace(in.Name)
	item.Abbreviation = strings.TrimSpace(in.Abbreviation)
	item.Status = optStr(in.Status)
	item.UpdatedBy = currentUserID(r)
	item.UpdatedAt = &now

	if err := model.Save(r.Context(), item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tipe dokumen berhasil diubah")
	return web.Redirect("/admin/document-types/" + strconv.FormatInt(item.ID, 10))
}

func Destroy(r *web.Request) *web.Response {
	item, resp := findType(r)
	if resp != nil {
		return resp
	}

	inUse, err := documentTypeInUse(r, item.ID)
	if err != nil {
		return web.Fail(err)
	}
	if inUse {
		inertia.Flash(r, "error", "Data Tipe Dokumen Tidak Dapat Dihapus Karena Dipakai Modul Lain")
		return web.Redirect("/admin/document-types")
	}

	if err := model.Delete(r.Context(), item); err != nil {
		inertia.Flash(r, "error", "Data Tipe Dokumen Tidak Dapat Dihapus Karena Dipakai Modul Lain")
		return web.Redirect("/admin/document-types")
	}

	inertia.Flash(r, "toast", "Tipe dokumen berhasil dihapus")
	return web.Redirect("/admin/document-types")
}

func findType(r *web.Request) (*models.DocumentType, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return nil, web.Abort(http.StatusNotFound)
	}
	item, err := model.Find[models.DocumentType](r.Context(), id)
	if err != nil {
		return nil, web.Abort(http.StatusNotFound)
	}
	return &item, nil
}

func parentOptions(r *web.Request, excludeID int64) ([]parentOption, error) {
	query := model.Query[models.DocumentType]().OrderBy("name")
	if excludeID > 0 {
		query = query.WhereNe("id", excludeID)
	}
	items, err := query.Get(r.Context())
	if err != nil {
		return nil, err
	}
	out := make([]parentOption, 0, len(items))
	for _, item := range items {
		out = append(out, parentOption{ID: item.ID, Name: item.Name})
	}
	return out, nil
}

func parentNames(r *web.Request) (map[string]string, error) {
	items, err := model.Query[models.DocumentType]().Get(r.Context())
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(items))
	for _, item := range items {
		out[strconv.FormatInt(item.ID, 10)] = item.Name
	}
	return out, nil
}

func normalizeParent(r *web.Request, in *DocumentTypeForm, selfID int64) *web.Response {
	if in.ParentID != nil && *in.ParentID <= 0 {
		in.ParentID = nil
	}
	if in.ParentID == nil {
		return nil
	}
	if selfID > 0 && *in.ParentID == selfID {
		return web.Invalid("parent_id", "Tipe dokumen tidak boleh menjadi induk dirinya sendiri.")
	}
	if _, err := model.Find[models.DocumentType](r.Context(), *in.ParentID); err != nil {
		return web.Invalid("parent_id", "Induk tipe dokumen tidak ditemukan.")
	}
	return nil
}

func documentTypeInUse(r *web.Request, id int64) (bool, error) {
	childCount, err := model.Query[models.DocumentType]().WhereEq("parent_id", id).Count(r.Context())
	if err != nil {
		return false, err
	}
	if childCount > 0 {
		return true, nil
	}

	docCount, err := model.Query[models.Document]().WhereEq("document_type_id", id).Count(r.Context())
	if err != nil {
		return false, err
	}
	return docCount > 0, nil
}

func currentUserID(r *web.Request) *int64 {
	u := models.CurrentUser(r)
	if u == nil {
		return nil
	}
	id := u.ID
	return &id
}

func optStr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
