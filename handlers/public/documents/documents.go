package documents

import (
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/search"
)

type FilterQuery struct {
	Q              string `query:"q"`
	TypeID         int64  `query:"type_id"`
	Year           string `query:"year"`
	LegalFieldID   int64  `query:"legal_field_id"`
	LegalStatusID  int64  `query:"legal_status_id"`
	Subject        string `query:"subject"`
	Page           int    `query:"page"`
}

func Index(r *web.Request) *web.Response {
	return renderIndex(r, 0, "Semua Dokumen Hukum")
}

func IndexByType(code int16, heading string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		return renderIndex(r, code, heading)
	}
}

func renderIndex(r *web.Request, typeCode int16, heading string) *web.Response {
	q, err := r.Query[FilterQuery]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := search.QueryDocuments(r, search.Filter{
		Query:            q.Q,
		DocumentTypeCode: typeCode,
		DocumentTypeID:   q.TypeID,
		Year:             q.Year,
		LegalFieldID:     q.LegalFieldID,
		LegalStatusID:    q.LegalStatusID,
		Subject:          q.Subject,
		PublishedOnly:    true,
		Page:             q.Page,
		PerPage:          20,
	})
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("public/DocumentsIndex", inertia.Props{
		"heading":  heading,
		"typeCode": typeCode,
		"filters":  q,
		"result":   res,
	})
}

func Show(r *web.Request) *web.Response {
	return renderShow(r, 0)
}

func ShowByType(code int16) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		return renderShow(r, code)
	}
}

func renderShow(r *web.Request, expectedCode int16) *web.Response {
	slugParam := r.PathValue("slug")

	qb := model.Query[models.Document]().WhereEq("is_published", true).WhereEq("is_hidden", false)
	if expectedCode > 0 {
		qb = qb.WhereEq("document_type_code", expectedCode)
	}

	doc, err := qb.WhereEq("slug", slugParam).First(r)
	if err != nil {
		if id, parseErr := strconv.ParseInt(slugParam, 10, 64); parseErr == nil {
			qbID := model.Query[models.Document]().WhereEq("is_published", true).WhereEq("is_hidden", false)
			if expectedCode > 0 {
				qbID = qbID.WhereEq("document_type_code", expectedCode)
			}
			doc, err = qbID.WhereEq("id", id).First(r)
		}
		if err != nil {
			return web.Abort(http.StatusNotFound)
		}
	}

	_, _ = db.Exec(r, `UPDATE documents SET view_count = view_count + 1 WHERE id = ?`, doc.ID)

	attachments, _ := model.Query[models.DocumentAttachment]().WhereEq("document_id", doc.ID).OrderBy("sort_order").OrderBy("id").Get(r)
	subjects, _ := model.Query[models.DocumentSubject]().WhereEq("document_id", doc.ID).OrderBy("id").Get(r)
	abstracts, _ := model.Query[models.DocumentAbstract]().WhereEq("document_id", doc.ID).OrderBy("id").Get(r)
	statuses, _ := model.Query[models.DocumentStatus]().WhereEq("document_id", doc.ID).OrderBy("sort_order").OrderBy("id").Get(r)
	relations, _ := model.Query[models.DocumentRelation]().WhereEq("source_document_id", doc.ID).OrderBy("sort_order").OrderBy("id").Get(r)

	var regulation *models.DocumentRegulation
	if reg, err := db.SelectOne[models.DocumentRegulation](r, `SELECT * FROM document_regulations WHERE document_id = ?`, doc.ID); err == nil {
		regulation = &reg
	}
	var publication *models.DocumentPublication
	if pub, err := db.SelectOne[models.DocumentPublication](r, `SELECT * FROM document_publications WHERE document_id = ?`, doc.ID); err == nil {
		publication = &pub
	}
	var decision *models.DocumentCourtDecision
	if dec, err := db.SelectOne[models.DocumentCourtDecision](r, `SELECT * FROM document_court_decisions WHERE document_id = ?`, doc.ID); err == nil {
		decision = &dec
	}

	return inertia.Render("public/DocumentShow", inertia.Props{
		"document":    doc,
		"regulation":  regulation,
		"publication": publication,
		"decision":    decision,
		"attachments": attachments,
		"subjects":    subjects,
		"abstracts":   abstracts,
		"statuses":    statuses,
		"relations":   relations,
	})
}
