package documents

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/documenttypes"
	"app/services/search"
)

type DocumentDetails struct {
	DocumentType             string `json:"document_type,omitempty"`
	DocumentForm             string `json:"document_form,omitempty"`
	DocumentTypeAbbreviation string `json:"document_type_abbreviation,omitempty"`
	Publisher                string `json:"publisher,omitempty"`
	Language                 string `json:"language,omitempty"`
	LegalField               string `json:"legal_field,omitempty"`
	LegalStatus              string `json:"legal_status,omitempty"`
	Initiator                string `json:"initiator,omitempty"`
	GovernmentAffair         string `json:"government_affair,omitempty"`
	Region                   string `json:"region,omitempty"`
	Classification           string `json:"classification,omitempty"`
	MaterialDesignation      string `json:"material_designation,omitempty"`
	PublicationFrequency     string `json:"publication_frequency,omitempty"`
}

type DocumentAuthorItem struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Type     *string `json:"type,omitempty"`
	Category *string `json:"category,omitempty"`
}

type NamedOption struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	ParentName string `json:"parent_name,omitempty"`
}

type FilterOptions struct {
	DocumentTypes []NamedOption `json:"document_types"`
	LegalFields   []NamedOption `json:"legal_fields"`
	LegalStatuses []NamedOption `json:"legal_statuses"`
}

type FilterQuery struct {
	Q             string `json:"q"`
	TypeID        int64  `json:"type_id"`
	Year          string `json:"year"`
	Number        string `json:"number"`
	LegalFieldID  int64  `json:"legal_field_id"`
	LegalStatusID int64  `json:"legal_status_id"`
	Subject       string `json:"subject"`
	Author        string `json:"author"`
	Page          int    `json:"page"`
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
		Number:           q.Number,
		LegalFieldID:     q.LegalFieldID,
		LegalStatusID:    q.LegalStatusID,
		Subject:          q.Subject,
		Author:           q.Author,
		PublishedOnly:    true,
		Page:             q.Page,
		PerPage:          20,
	})
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"heading":  heading,
		"typeCode": typeCode,
		"filters":  q,
		"result":   res,
	}

	if typeCode == models.DocumentTypeRegulation {
		opts, err := loadRegulationFilterOptions(r)
		if err != nil {
			return web.Fail(err)
		}
		props["filterOptions"] = opts
	}

	return inertia.Render("public/DocumentsIndex", props)
}

func loadRegulationFilterOptions(ctx context.Context) (FilterOptions, error) {
	allTypes, err := model.Query[models.DocumentType]().OrderBy("name").Get(ctx)
	if err != nil {
		return FilterOptions{}, err
	}

	roots := make(map[int64]struct{})
	for _, rootID := range documenttypes.RootsForPublicCode(models.DocumentTypeRegulation) {
		roots[rootID] = struct{}{}
	}
	parents := make(map[int64]struct{})
	for _, item := range allTypes {
		if item.ParentID != nil {
			parents[*item.ParentID] = struct{}{}
		}
	}

	byID := make(map[int64]models.DocumentType, len(allTypes))
	for _, item := range allTypes {
		byID[item.ID] = item
	}

	docTypes := make([]NamedOption, 0)
	for _, item := range allTypes {
		if item.ParentID != nil {
			if _, ok := roots[*item.ParentID]; ok {
				parentName := ""
				if parent, found := byID[*item.ParentID]; found {
					parentName = parent.Name
				}
				docTypes = append(docTypes, NamedOption{ID: item.ID, Name: item.Name, ParentName: parentName})
			}
			continue
		}
		if _, isRoot := roots[item.ID]; !isRoot {
			continue
		}
		if _, hasChildren := parents[item.ID]; !hasChildren {
			docTypes = append(docTypes, NamedOption{ID: item.ID, Name: item.Name})
		}
	}

	fieldRows, err := model.Query[models.LegalField]().OrderBy("name").Get(ctx)
	if err != nil {
		return FilterOptions{}, err
	}
	fields := make([]NamedOption, 0, len(fieldRows))
	for _, row := range fieldRows {
		fields = append(fields, NamedOption{ID: row.ID, Name: row.Name})
	}

	statusRows, err := model.Query[models.LegalStatus]().OrderBy("name").Get(ctx)
	if err != nil {
		return FilterOptions{}, err
	}
	statuses := make([]NamedOption, 0, len(statusRows))
	for _, row := range statusRows {
		statuses = append(statuses, NamedOption{ID: row.ID, Name: row.Name})
	}

	return FilterOptions{
		DocumentTypes: docTypes,
		LegalFields:   fields,
		LegalStatuses: statuses,
	}, nil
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

	if _, err := db.Exec(r, `UPDATE documents SET view_count = view_count + 1 WHERE id = ?`, doc.ID); err == nil {
		doc.ViewCount++
	}

	attachments, _ := model.Query[models.DocumentAttachment]().WhereEq("document_id", doc.ID).OrderBy("sort_order").OrderBy("id").Get(r)
	subjects, _ := model.Query[models.DocumentSubject]().WhereEq("document_id", doc.ID).OrderBy("id").Get(r)
	abstracts, _ := model.Query[models.DocumentAbstract]().WhereEq("document_id", doc.ID).OrderBy("id").Get(r)
	statuses, _ := model.Query[models.DocumentStatus]().WhereEq("document_id", doc.ID).OrderBy("sort_order").OrderBy("id").Get(r)
	relations, _ := model.Query[models.DocumentRelation]().WhereEq("source_document_id", doc.ID).OrderBy("sort_order").OrderBy("id").Get(r)
	judicialReviews, _ := model.Query[models.JudicialReview]().WhereEq("document_id", doc.ID).OrderBy("sort_order").OrderBy("id").Get(r)
	authors := loadDocumentAuthors(r, doc.ID)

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

	details := loadDocumentDetails(r, doc, regulation, publication)

	return inertia.Render("public/DocumentShow", inertia.Props{
		"document":         doc,
		"details":          details,
		"regulation":       regulation,
		"publication":      publication,
		"decision":         decision,
		"authors":          authors,
		"attachments":      attachments,
		"subjects":         subjects,
		"abstracts":        abstracts,
		"statuses":         statuses,
		"relations":        relations,
		"judicial_reviews": judicialReviews,
	})
}

func loadDocumentDetails(ctx context.Context, doc models.Document, regulation *models.DocumentRegulation, publication *models.DocumentPublication) DocumentDetails {
	var details DocumentDetails

	if doc.DocumentTypeID != nil {
		if dt, err := model.Find[models.DocumentType](ctx, *doc.DocumentTypeID); err == nil {
			details.DocumentTypeAbbreviation = strings.TrimSpace(dt.Abbreviation)
			if dt.ParentID != nil {
				if parent, err := model.Find[models.DocumentType](ctx, *dt.ParentID); err == nil && parent.ParentID != nil {
					details.DocumentType = parent.Name
					details.DocumentForm = dt.Name
					if details.DocumentTypeAbbreviation == "" {
						details.DocumentTypeAbbreviation = strings.TrimSpace(parent.Abbreviation)
					}
				} else {
					details.DocumentType = dt.Name
				}
			} else {
				details.DocumentType = dt.Name
			}
		}
	}
	if doc.PublisherID != nil {
		if publisher, err := model.Find[models.Publisher](ctx, *doc.PublisherID); err == nil {
			details.Publisher = publisher.Name
		}
	}
	if doc.LanguageID != nil {
		if language, err := model.Find[models.Language](ctx, *doc.LanguageID); err == nil {
			details.Language = language.Name
		}
	}
	if doc.LegalFieldID != nil {
		if field, err := model.Find[models.LegalField](ctx, *doc.LegalFieldID); err == nil {
			details.LegalField = field.Name
		}
	}
	if doc.LegalStatusID != nil {
		if status, err := model.Find[models.LegalStatus](ctx, *doc.LegalStatusID); err == nil {
			details.LegalStatus = status.Name
		}
	}

	if regulation != nil {
		if regulation.InitiatorID != nil {
			if initiator, err := model.Find[models.Initiator](ctx, *regulation.InitiatorID); err == nil {
				details.Initiator = initiator.Name
			}
		}
		if regulation.GovernmentAffairID != nil {
			if affair, err := model.Find[models.GovernmentAffair](ctx, *regulation.GovernmentAffairID); err == nil {
				details.GovernmentAffair = affair.Name
			}
		}
		if regulation.RegionID != nil {
			if region, err := model.Find[models.Region](ctx, *regulation.RegionID); err == nil {
				details.Region = region.Name
			}
		}
	}

	if publication != nil {
		if publication.ClassificationID != nil {
			if classification, err := model.Find[models.Classification](ctx, *publication.ClassificationID); err == nil {
				details.Classification = classification.Name
			}
		}
		if publication.MaterialDesignationID != nil {
			if material, err := model.Find[models.MaterialDesignation](ctx, *publication.MaterialDesignationID); err == nil {
				details.MaterialDesignation = material.Name
			}
		}
		if publication.PublicationFrequencyID != nil {
			if frequency, err := model.Find[models.PublicationFrequency](ctx, *publication.PublicationFrequencyID); err == nil {
				details.PublicationFrequency = frequency.Name
			}
		}
	}

	return details
}

func loadDocumentAuthors(ctx context.Context, documentID int64) []DocumentAuthorItem {
	rows, err := db.Select[DocumentAuthorItem](ctx, `
		SELECT
			da.id,
			a.name,
			at.name AS type,
			ac.name AS category
		FROM document_authors da
		JOIN authors a ON a.id = da.author_id
		LEFT JOIN author_types at ON at.id = da.author_type_id
		LEFT JOIN author_categories ac ON ac.id = da.author_category_id
		WHERE da.document_id = ?
		ORDER BY da.id
	`, documentID)
	if err != nil {
		return []DocumentAuthorItem{}
	}
	return rows
}
