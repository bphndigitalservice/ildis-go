package documents

import (
	"strconv"
	"strings"

	"go.laravel.com/web"

	admindocs "app/handlers/admin/documents"
	"app/models"
	legsvc "app/services/legislation"
)

type typeQuery struct {
	TypeID int64 `json:"type_id"`
}

func Create(r *web.Request) *web.Response {
	q := typeQuery{}
	_ = r.QueryInto(&q)

	defaultCode := models.DocumentTypeMonograph
	backHref := "/admin/legislation"
	submitURL := "/admin/legislation/documents"
	createTitle := "Tambah Dokumen Pembentukan PUU"
	var defaultTypeID int64

	if q.TypeID > 0 {
		if allowed, err := legsvc.IsLegislationTypeID(r.Context(), &q.TypeID); err == nil && allowed {
			if dt, rootCode, err := legsvc.ResolveRootDocumentTypeCode(r.Context(), q.TypeID); err == nil {
				defaultTypeID = dt.ID
				defaultCode = rootCode
				backHref = "/admin/legislation?type_id=" + strconv.FormatInt(dt.ID, 10)
				submitURL = "/admin/legislation/documents?type_id=" + strconv.FormatInt(dt.ID, 10)
				if name := strings.TrimSpace(dt.Name); name != "" {
					createTitle = "Tambah " + name
				}
			}
		}
	}

	return admindocs.RenderCreate(r, admindocs.FormContext{
		BackHref:              backHref,
		BackLabel:             "Dokumen Pembentukan PUU",
		SubmitURL:             submitURL,
		AttachmentsBaseURL:    "/admin/legislation/documents",
		RelationsBaseURL:      "/admin/legislation/documents",
		CreateTitle:           createTitle,
		DefaultTypeCode:       defaultCode,
		DefaultDocumentTypeID: defaultTypeID,
	})
}

func Store(r *web.Request) *web.Response {
	q := typeQuery{}
	_ = r.QueryInto(&q)
	indexURL := "/admin/legislation"
	createURL := "/admin/legislation/create"
	if q.TypeID > 0 {
		qs := "?type_id=" + strconv.FormatInt(q.TypeID, 10)
		indexURL += qs
		createURL += qs
	}
	return admindocs.HandleStore(r, admindocs.StoreRedirects{
		Index:   indexURL,
		EditFmt: "/admin/legislation/documents/%d/edit",
		Create:  createURL,
	}, legsvc.IsLegislationTypeID)
}

func Edit(r *web.Request) *web.Response {
	q := typeQuery{}
	_ = r.QueryInto(&q)
	backHref := "/admin/legislation"
	if q.TypeID > 0 {
		backHref = "/admin/legislation?type_id=" + strconv.FormatInt(q.TypeID, 10)
	}
	return admindocs.RenderEdit(r, admindocs.FormContext{
		BackHref:           backHref,
		BackLabel:          "Dokumen Pembentukan PUU",
		SubmitURL:          "/admin/legislation/documents",
		AttachmentsBaseURL: "/admin/legislation/documents",
		RelationsBaseURL:   "/admin/legislation/documents",
		CreateTitle:        "Tambah Dokumen Pembentukan PUU",
		DefaultTypeCode:    models.DocumentTypeMonograph,
	}, legsvc.IsLegislationTypeID)
}

func Update(r *web.Request) *web.Response {
	return admindocs.HandleUpdate(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func TogglePublish(r *web.Request) *web.Response {
	return admindocs.HandleTogglePublish(r, admindocs.SafeRedirect(r, "/admin/legislation"), legsvc.IsLegislationTypeID)
}

func Destroy(r *web.Request) *web.Response {
	return admindocs.HandleDestroy(r, admindocs.SafeRedirect(r, "/admin/legislation"), "Dokumen pembentukan PUU berhasil dihapus", legsvc.IsLegislationTypeID)
}

func StoreAttachment(r *web.Request) *web.Response {
	return admindocs.HandleStoreAttachment(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func DestroyAttachment(r *web.Request) *web.Response {
	return admindocs.HandleDestroyAttachment(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}
