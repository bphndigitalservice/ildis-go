package documents

import (
	"net/url"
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
	redirectTo := "/admin/legislation"
	if q.TypeID > 0 {
		redirectTo = "/admin/legislation?type_id=" + strconv.FormatInt(q.TypeID, 10)
	}
	return admindocs.HandleStore(r, redirectTo, legsvc.IsLegislationTypeID)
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
	return admindocs.HandleTogglePublish(r, safeLegislationRedirect(r), legsvc.IsLegislationTypeID)
}

func Destroy(r *web.Request) *web.Response {
	return admindocs.HandleDestroy(r, safeLegislationRedirect(r), "Dokumen pembentukan PUU berhasil dihapus", legsvc.IsLegislationTypeID)
}

func StoreAttachment(r *web.Request) *web.Response {
	return admindocs.HandleStoreAttachment(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func DestroyAttachment(r *web.Request) *web.Response {
	return admindocs.HandleDestroyAttachment(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func SearchRelationTargets(r *web.Request) *web.Response {
	return admindocs.HandleSearchRelationTargets(r, legsvc.IsLegislationTypeID)
}

func StoreRelation(r *web.Request) *web.Response {
	return admindocs.HandleStoreRelation(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func UpdateRelation(r *web.Request) *web.Response {
	return admindocs.HandleUpdateRelation(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func DestroyRelation(r *web.Request) *web.Response {
	return admindocs.HandleDestroyRelation(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func BulkDestroyRelations(r *web.Request) *web.Response {
	return admindocs.HandleBulkDestroyRelations(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func StoreStatus(r *web.Request) *web.Response {
	return admindocs.HandleStoreStatus(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func UpdateStatus(r *web.Request) *web.Response {
	return admindocs.HandleUpdateStatus(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func DestroyStatus(r *web.Request) *web.Response {
	return admindocs.HandleDestroyStatus(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func BulkDestroyStatuses(r *web.Request) *web.Response {
	return admindocs.HandleBulkDestroyStatuses(r, "/admin/legislation/documents/%d/edit", legsvc.IsLegislationTypeID)
}

func safeLegislationRedirect(r *web.Request) string {
	ref := strings.TrimSpace(r.Header.Get("Referer"))
	if ref == "" {
		return "/admin/legislation"
	}
	parsed, err := url.Parse(ref)
	if err != nil {
		return "/admin/legislation"
	}
	if parsed.Host != "" && !strings.EqualFold(parsed.Host, r.Host) {
		return "/admin/legislation"
	}
	if !strings.HasPrefix(parsed.Path, "/admin/legislation") {
		return "/admin/legislation"
	}
	if parsed.RawQuery != "" {
		return parsed.Path + "?" + parsed.RawQuery
	}
	return parsed.Path
}
