package documents

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/search"
	"app/services/site"
	"app/services/slug"
	appstorage "app/services/storage"
)

type DocumentForm struct {
	DocumentTypeCode    int16       `json:"document_type_code"`
	DocumentTypeID      int64       `json:"document_type_id"`
	Title               string      `json:"title"`
	PublicationYear     string      `json:"publication_year"`
	PublicationPlace    string      `json:"publication_place"`
	RegulationNumber    string      `json:"regulation_number"`
	EnactedDate         string      `json:"enacted_date"`
	PromulgatedDate     string      `json:"promulgated_date"`
	Signatory           string      `json:"signatory"`
	Initiative          string      `json:"initiative"`
	Source              string      `json:"source"`
	LanguageID          int64       `json:"language_id"`
	LegalFieldID        int64       `json:"legal_field_id"`
	GovernmentAffairID  int64       `json:"government_affair_id"`
	TEU                 string      `json:"teu"`
	Publisher           string      `json:"publisher"`
	CallNumber          string      `json:"call_number"`
	PhysicalDescription string      `json:"physical_description"`
	Classification      string      `json:"classification"`
	ISBN                string      `json:"isbn"`
	AcquisitionSource   string      `json:"acquisition_source"`
	Applicant           string      `json:"applicant"`
	Respondent          string      `json:"respondent"`
	CourtInstitution    string      `json:"court_institution"`
	CaseClassification  string      `json:"case_classification"`
	SubClassification   string      `json:"sub_classification"`
	VerdictStatus       string      `json:"verdict_status"`
	LegalStatus         string      `json:"legal_status"`
	AttachmentTitle     string      `json:"attachment_title"`
	File                *web.Upload `json:"file"`
	AbstractFile        *web.Upload `json:"abstract_file"`
	CoverFile           *web.Upload `json:"cover_file"`
	IsPublished         bool        `json:"is_published"`
	IsFeatured          bool        `json:"is_featured"`
}

func (f *DocumentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DocumentTypeCode, rule.Required, rule.Min(1), rule.Max(4)),
		rule.Field(&f.Title, rule.Required, rule.Max(1000)),
		rule.Field(&f.PublicationYear, rule.Required, rule.Regex(`^\d{4}$`)),
		rule.Field(&f.File, rule.Extensions("pdf"), rule.Max(16384)),
		rule.Field(&f.AbstractFile, rule.Extensions("pdf"), rule.Max(16384)),
		rule.Field(&f.CoverFile, rule.Image, rule.Max(10240)),
	)
}

type documentTypeOption struct {
	ID       int64  `json:"id"`
	ParentID *int64 `json:"parent_id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
}

type namedOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type formLookups struct {
	Languages         []namedOption `json:"languages"`
	LegalFields       []namedOption `json:"legal_fields"`
	Regions           []namedOption `json:"regions"`
	GovernmentAffairs []namedOption `json:"government_affairs"`
}

type documentIndexFilters struct {
	Q       string `json:"q"`
	Type    string `json:"type"`
	Status  string `json:"status"`
	PerPage int    `json:"per_page"`
}

type documentIndexRow struct {
	ID               int64   `json:"id"`
	DocumentTypeCode int16   `json:"document_type_code"`
	Title            string  `json:"title"`
	Slug             *string `json:"slug"`
	TEU              *string `json:"teu"`
	PublicationYear  *string `json:"publication_year"`
	IsPublished      bool    `json:"is_published"`
	Nomor            *string `json:"nomor"`
}

func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	filters := documentIndexFilters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	filters.Q = strings.TrimSpace(filters.Q)
	filters.Type = strings.TrimSpace(filters.Type)
	filters.Status = strings.TrimSpace(filters.Status)

	query, err := documentIndexQuery(ctx, filters, true)
	if err != nil {
		return web.Fail(err)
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

	rows, err := documentIndexRows(ctx, page.Items())
	if err != nil {
		return web.Fail(err)
	}
	byID := make(map[int64]documentIndexRow, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	documents := page.Map(func(doc models.Document) documentIndexRow {
		return byID[doc.ID]
	})

	countQuery, err := documentIndexQuery(ctx, filters, false)
	if err != nil {
		return web.Fail(err)
	}
	draftCount, err := countQuery.WhereEq("is_published", false).Count(ctx)
	if err != nil {
		return web.Fail(err)
	}
	publishedQuery, err := documentIndexQuery(ctx, filters, false)
	if err != nil {
		return web.Fail(err)
	}
	publishedCount, err := publishedQuery.WhereEq("is_published", true).Count(ctx)
	if err != nil {
		return web.Fail(err)
	}

	types, err := documentTypeOptions(ctx)
	if err != nil {
		return web.Fail(err)
	}
	lookups, err := loadFormLookups(ctx)
	if err != nil {
		return web.Fail(err)
	}
	naming, err := site.LoadRegulationNaming(ctx)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/documents/Index", inertia.Props{
		"documents":         documents,
		"document_types":    types,
		"lookups":           lookups,
		"regulation_naming": naming,
		"filters":           filters,
		"draft_count":       draftCount,
		"published_count":   publishedCount,
	})
}

func documentIndexQuery(ctx context.Context, filters documentIndexFilters, applyStatus bool) (*model.Builder[models.Document], error) {
	query := model.Query[models.Document]()
	if filters.Q != "" {
		nomorIDs, err := documentIDsMatchingNomor(ctx, filters.Q)
		if err != nil {
			return nil, err
		}
		q := filters.Q
		query = query.WhereGroup(func(b *model.Builder[models.Document]) *model.Builder[models.Document] {
			group := b.WhereContains("title", q).OrWhereLike("teu", "%"+q+"%", false)
			if len(nomorIDs) == 0 {
				return group
			}
			args := make([]any, len(nomorIDs))
			placeholders := make([]string, len(nomorIDs))
			for i, id := range nomorIDs {
				args[i] = id
				placeholders[i] = "?"
			}
			return group.OrWhereRaw("id IN ("+strings.Join(placeholders, ",")+")", args...)
		})
	}
	if filters.Type != "" {
		if n, err := strconv.Atoi(filters.Type); err == nil {
			query = query.WhereEq("document_type_code", n)
		}
	}
	if applyStatus {
		switch filters.Status {
		case "draft":
			query = query.WhereEq("is_published", false)
		case "published":
			query = query.WhereEq("is_published", true)
		}
	}
	return query, nil
}

func documentIDsMatchingNomor(ctx context.Context, q string) ([]int64, error) {
	seen := map[int64]struct{}{}
	var ids []int64

	regs, err := db.Table("document_regulations").WhereContains("regulation_number", q).Get[models.DocumentRegulation](ctx)
	if err != nil {
		return nil, err
	}
	for _, reg := range regs {
		if _, ok := seen[reg.DocumentID]; ok {
			continue
		}
		seen[reg.DocumentID] = struct{}{}
		ids = append(ids, reg.DocumentID)
	}

	pubs, err := db.Table("document_publications").WhereGroup(func(query *db.Query) *db.Query {
		return query.WhereContains("call_number", q).OrWhereLike("isbn", "%"+q+"%", false)
	}).Get[models.DocumentPublication](ctx)
	if err != nil {
		return nil, err
	}
	for _, pub := range pubs {
		if _, ok := seen[pub.DocumentID]; ok {
			continue
		}
		seen[pub.DocumentID] = struct{}{}
		ids = append(ids, pub.DocumentID)
	}
	return ids, nil
}

func documentIndexRows(ctx context.Context, docs []models.Document) ([]documentIndexRow, error) {
	rows := make([]documentIndexRow, 0, len(docs))
	if len(docs) == 0 {
		return rows, nil
	}
	ids := make([]int64, len(docs))
	for i, doc := range docs {
		ids[i] = doc.ID
	}

	regs, err := db.Table("document_regulations").WhereIn("document_id", ids).Get[models.DocumentRegulation](ctx)
	if err != nil {
		return nil, err
	}
	regByDoc := map[int64]models.DocumentRegulation{}
	for _, reg := range regs {
		regByDoc[reg.DocumentID] = reg
	}

	pubs, err := db.Table("document_publications").WhereIn("document_id", ids).Get[models.DocumentPublication](ctx)
	if err != nil {
		return nil, err
	}
	pubByDoc := map[int64]models.DocumentPublication{}
	for _, pub := range pubs {
		pubByDoc[pub.DocumentID] = pub
	}

	for _, doc := range docs {
		row := documentIndexRow{
			ID:               doc.ID,
			DocumentTypeCode: doc.DocumentTypeCode,
			Title:            doc.Title,
			Slug:             doc.Slug,
			TEU:              doc.TEU,
			PublicationYear:  doc.PublicationYear,
			IsPublished:      doc.IsPublished,
		}
		if reg, ok := regByDoc[doc.ID]; ok && reg.RegulationNumber != nil && *reg.RegulationNumber != "" {
			row.Nomor = reg.RegulationNumber
		} else if pub, ok := pubByDoc[doc.ID]; ok && pub.CallNumber != nil && *pub.CallNumber != "" {
			row.Nomor = pub.CallNumber
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func documentSaveFlash(published bool) string {
	if published {
		return "Dokumen dipublikasikan. Halaman dan berkas tampil di portal publik."
	}
	return "Dokumen disimpan sebagai Draft. Berkas belum tampil di portal publik."
}

type FormContext struct {
	BackHref              string `json:"back_href"`
	BackLabel             string `json:"back_label"`
	SubmitURL             string `json:"submit_url"`
	AttachmentsBaseURL    string `json:"attachments_base_url"`
	CreateTitle           string `json:"create_title"`
	DefaultTypeCode       int16  `json:"default_type_code"`
	DefaultDocumentTypeID int64  `json:"default_document_type_id"`
}

func defaultFormContext() FormContext {
	return FormContext{
		BackHref:           "/admin/documents",
		BackLabel:          "Dokumen Hukum",
		SubmitURL:          "/admin/documents",
		AttachmentsBaseURL: "/admin/documents",
		CreateTitle:        "Tambah Dokumen",
		DefaultTypeCode:    models.DocumentTypeRegulation,
	}
}

func Create(r *web.Request) *web.Response {
	return RenderCreate(r, defaultFormContext())
}

func RenderCreate(r *web.Request, fc FormContext) *web.Response {
	ctx := r.Context()
	types, err := documentTypeOptions(ctx)
	if err != nil {
		return web.Fail(err)
	}
	lookups, err := loadFormLookups(ctx)
	if err != nil {
		return web.Fail(err)
	}
	naming, err := site.LoadRegulationNaming(ctx)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("admin/documents/Form", inertia.Props{
		"document":          nil,
		"document_types":    types,
		"lookups":           lookups,
		"regulation_naming": naming,
		"form_context":      fc,
	})
}

func Store(r *web.Request) *web.Response {
	return HandleStore(r, "/admin/documents")
}

func HandleStore(r *web.Request, redirectTo string) *web.Response {
	in, err := r.Validate[DocumentForm]()
	if err != nil {
		return web.Fail(err)
	}
	ctx := r.Context()
	typeID, invalid := resolveDocumentTypeID(r, in)
	if invalid != nil {
		return invalid
	}
	if invalid := validateLegacyFields(in, true); invalid != nil {
		return invalid
	}
	now := time.Now()
	userID := currentUserID(r)

	doc := models.Document{
		DocumentTypeCode: in.DocumentTypeCode,
		DocumentTypeID:   typeID,
		Title:            strings.TrimSpace(in.Title),
		PublicationYear:  optStr(in.PublicationYear),
		PublicationPlace: optStr(in.PublicationPlace),
		LanguageID:       optID(in.LanguageID),
		LegalFieldID:     optID(in.LegalFieldID),
		Source:           optStr(in.Source),
		TEU:              optStr(in.TEU),
		IsPublished:      in.IsPublished,
		IsFeatured:       in.IsFeatured,
		IsIntegrated:     true,
		CreatedBy:        userID,
		UpdatedBy:        userID,
		CreatedAt:        &now,
		UpdatedAt:        &now,
	}

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		if err := applyPublisher(txCtx, &doc, in.Publisher); err != nil {
			return err
		}
		if err := applyLegalStatus(txCtx, &doc, in.LegalStatus); err != nil {
			return err
		}
		if err := model.Create(txCtx, &doc); err != nil {
			return err
		}
		if err := saveTypeDetails(txCtx, doc, in); err != nil {
			return err
		}
		if err := storeDocumentFile(txCtx, doc, in.File, in.AttachmentTitle, userID, now); err != nil {
			return err
		}
		if err := storeAbstractFile(txCtx, &doc, in.AbstractFile, userID, now); err != nil {
			return err
		}
		if err := storeCoverFile(txCtx, &doc, in.CoverFile); err != nil {
			return err
		}
		baseSlug := slug.Build(doc.Title, "", in.RegulationNumber, in.PublicationYear, slug.DefaultMaxLen)
		uniqueSlug, err := slug.EnsureUnique(txCtx, "documents", baseSlug, doc.ID)
		if err != nil {
			return err
		}
		doc.Slug = &uniqueSlug
		if err := model.Save(txCtx, &doc); err != nil {
			return err
		}
		if err := search.RebuildDocumentVector(txCtx, doc.ID); err != nil {
			return err
		}
		return logActivity(txCtx, &doc.ID, "documents", "create", fmt.Sprintf("Created document #%d: %s", doc.ID, doc.Title), userID)
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", documentSaveFlash(in.IsPublished))
	return web.Redirect(redirectTo)
}

func Edit(r *web.Request) *web.Response {
	return RenderEdit(r, defaultFormContext())
}

func RenderEdit(r *web.Request, fc FormContext) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	reg, _ := db.SelectOne[models.DocumentRegulation](ctx, `SELECT * FROM document_regulations WHERE document_id = ?`, doc.ID)
	pub, _ := db.SelectOne[models.DocumentPublication](ctx, `SELECT * FROM document_publications WHERE document_id = ?`, doc.ID)
	court, _ := db.SelectOne[models.DocumentCourtDecision](ctx, `SELECT * FROM document_court_decisions WHERE document_id = ?`, doc.ID)
	attachments, _ := model.Query[models.DocumentAttachment]().WhereEq("document_id", doc.ID).OrderBy("id").Get(ctx)
	types, err := documentTypeOptions(ctx)
	if err != nil {
		return web.Fail(err)
	}
	lookups, err := loadFormLookups(ctx)
	if err != nil {
		return web.Fail(err)
	}
	naming, err := site.LoadRegulationNaming(ctx)
	if err != nil {
		return web.Fail(err)
	}

	publisherName := ""
	if doc.PublisherID != nil {
		if publisher, err := model.Find[models.Publisher](ctx, *doc.PublisherID); err == nil {
			publisherName = publisher.Name
		}
	}
	classificationName := ""
	if pub.ClassificationID != nil {
		if classification, err := model.Find[models.Classification](ctx, *pub.ClassificationID); err == nil {
			classificationName = classification.Name
		}
	}
	legalStatusName := ""
	if doc.LegalStatusID != nil {
		if status, err := model.Find[models.LegalStatus](ctx, *doc.LegalStatusID); err == nil {
			legalStatusName = status.Name
		}
	}
	if legalStatusName == "" && reg.LastStatus != nil {
		legalStatusName = *reg.LastStatus
	}

	return inertia.Render("admin/documents/Form", inertia.Props{
		"document":            doc,
		"regulation":          reg,
		"publication":         pub,
		"court_decision":      court,
		"publisher_name":      publisherName,
		"classification_name": classificationName,
		"legal_status_name":   legalStatusName,
		"attachments":         attachments,
		"document_types":      types,
		"lookups":             lookups,
		"regulation_naming":   naming,
		"form_context":        fc,
	})
}

func Update(r *web.Request) *web.Response {
	return HandleUpdate(r, "/admin/documents/%d/edit")
}

func HandleUpdate(r *web.Request, redirectEditFmt string) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	in, err := r.Validate[DocumentForm]()
	if err != nil {
		return web.Fail(err)
	}
	attachmentCount, err := model.Query[models.DocumentAttachment]().WhereEq("document_id", doc.ID).Count(ctx)
	if err != nil {
		return web.Fail(err)
	}
	typeID, invalid := resolveDocumentTypeID(r, in)
	if invalid != nil {
		return invalid
	}
	if invalid := validateLegacyFields(in, in.File == nil && attachmentCount == 0); invalid != nil {
		return invalid
	}

	now := time.Now()
	userID := currentUserID(r)
	doc.DocumentTypeCode = in.DocumentTypeCode
	doc.DocumentTypeID = typeID
	doc.Title = strings.TrimSpace(in.Title)
	doc.PublicationYear = optStr(in.PublicationYear)
	doc.PublicationPlace = optStr(in.PublicationPlace)
	doc.LanguageID = optID(in.LanguageID)
	doc.LegalFieldID = optID(in.LegalFieldID)
	doc.Source = optStr(in.Source)
	doc.TEU = optStr(in.TEU)
	doc.IsPublished = in.IsPublished
	doc.IsFeatured = in.IsFeatured
	doc.UpdatedBy = userID
	doc.UpdatedAt = &now

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		if err := applyPublisher(txCtx, &doc, in.Publisher); err != nil {
			return err
		}
		if err := applyLegalStatus(txCtx, &doc, in.LegalStatus); err != nil {
			return err
		}
		if doc.Slug == nil || *doc.Slug == "" {
			baseSlug := slug.Build(doc.Title, "", in.RegulationNumber, in.PublicationYear, slug.DefaultMaxLen)
			uniqueSlug, err := slug.EnsureUnique(txCtx, "documents", baseSlug, doc.ID)
			if err != nil {
				return err
			}
			doc.Slug = &uniqueSlug
		}
		if err := saveTypeDetails(txCtx, doc, in); err != nil {
			return err
		}
		if in.File != nil {
			if err := storeDocumentFile(txCtx, doc, in.File, in.AttachmentTitle, userID, now); err != nil {
				return err
			}
		}
		if err := storeAbstractFile(txCtx, &doc, in.AbstractFile, userID, now); err != nil {
			return err
		}
		if err := storeCoverFile(txCtx, &doc, in.CoverFile); err != nil {
			return err
		}
		if err := model.Save(txCtx, &doc); err != nil {
			return err
		}
		if err := search.RebuildDocumentVector(txCtx, doc.ID); err != nil {
			return err
		}
		return logActivity(txCtx, &doc.ID, "documents", "update", fmt.Sprintf("Updated document #%d", doc.ID), userID)
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", documentSaveFlash(in.IsPublished))
	return web.Redirect(fmt.Sprintf(redirectEditFmt, doc.ID))
}

func Destroy(r *web.Request) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	userID := currentUserID(r)

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		if err := model.Delete(txCtx, &doc); err != nil {
			return err
		}
		return logActivity(txCtx, nil, "documents", "delete", fmt.Sprintf("Deleted document #%d: %s", id, doc.Title), userID)
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Dokumen dihapus. Halaman dan berkas tidak lagi tersedia.")
	return web.Redirect("/admin/documents")
}

func StoreAttachment(r *web.Request) *web.Response {
	return HandleStoreAttachment(r, "/admin/documents/%d/edit")
}

func HandleStoreAttachment(r *web.Request, redirectEditFmt string) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	var form struct {
		Title string      `json:"title"`
		File  *web.Upload `json:"file"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.File == nil {
		return web.Abortf(http.StatusUnprocessableEntity, "Attachment file is required")
	}

	now := time.Now()
	if err := storeDocumentFile(ctx, doc, form.File, form.Title, currentUserID(r), now); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Lampiran diunggah.")
	return web.Redirect(fmt.Sprintf(redirectEditFmt, doc.ID))
}

func DestroyAttachment(r *web.Request) *web.Response {
	return HandleDestroyAttachment(r, "/admin/documents/%d/edit")
}

func HandleDestroyAttachment(r *web.Request, redirectEditFmt string) *web.Response {
	ctx := r.Context()
	docID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	attID, err := strconv.ParseInt(r.PathValue("attachmentId"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	att, err := model.Find[models.DocumentAttachment](ctx, attID)
	if err != nil || att.DocumentID != docID {
		return web.Abort(http.StatusNotFound)
	}
	count, err := model.Query[models.DocumentAttachment]().WhereEq("document_id", docID).Count(ctx)
	if err != nil {
		return web.Fail(err)
	}
	if count <= 1 {
		return web.Invalid("file", "File dokumen hukum wajib ada.")
	}
	if att.FilePath != nil && *att.FilePath != "" {
		_ = appstorage.Delete(ctx, "", *att.FilePath)
	}
	if err := model.Delete(ctx, &att); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Lampiran dihapus.")
	return web.Redirect(fmt.Sprintf(redirectEditFmt, docID))
}

func validateLegacyFields(in DocumentForm, requireFile bool) *web.Response {
	if requireFile && in.File == nil {
		return web.Invalid("file", "File dokumen hukum wajib diunggah.")
	}
	switch in.DocumentTypeCode {
	case models.DocumentTypeRegulation:
		if strings.TrimSpace(in.RegulationNumber) == "" {
			return web.Invalid("regulation_number", "Nomor peraturan wajib diisi.")
		}
		if parseDate(in.EnactedDate) == nil {
			return web.Invalid("enacted_date", "Tanggal penetapan wajib diisi.")
		}
		if strings.TrimSpace(in.LegalStatus) == "" {
			return web.Invalid("legal_status", "Status peraturan wajib dipilih.")
		}
	case models.DocumentTypeMonograph:
		if strings.TrimSpace(in.PublicationPlace) == "" {
			return web.Invalid("publication_place", "Tempat terbit wajib diisi.")
		}
		if strings.TrimSpace(in.Publisher) == "" {
			return web.Invalid("publisher", "Penerbit wajib diisi.")
		}
		if strings.TrimSpace(in.AcquisitionSource) == "" {
			return web.Invalid("acquisition_source", "Sumber perolehan wajib diisi.")
		}
	case models.DocumentTypeArticle:
		if strings.TrimSpace(in.Source) == "" {
			return web.Invalid("source", "Sumber wajib diisi.")
		}
		if in.LanguageID == 0 {
			return web.Invalid("language_id", "Bahasa wajib dipilih.")
		}
	case models.DocumentTypeCourtDecision:
		if strings.TrimSpace(in.RegulationNumber) == "" {
			return web.Invalid("regulation_number", "Nomor putusan wajib diisi.")
		}
		if parseDate(in.EnactedDate) == nil {
			return web.Invalid("enacted_date", "Tanggal penetapan wajib diisi.")
		}
		if in.LanguageID == 0 {
			return web.Invalid("language_id", "Bahasa wajib dipilih.")
		}
	}
	return nil
}

func saveTypeDetails(ctx context.Context, doc models.Document, in DocumentForm) error {
	switch doc.DocumentTypeCode {
	case models.DocumentTypeRegulation, models.DocumentTypeCourtDecision, models.DocumentTypeArticle:
		_, err := db.Exec(ctx, `
			INSERT INTO document_regulations (
				document_id, regulation_number, enacted_date, promulgated_date, initiative, signatory, government_affair_id, last_status
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (document_id) DO UPDATE SET
				regulation_number = EXCLUDED.regulation_number,
				enacted_date = EXCLUDED.enacted_date,
				promulgated_date = EXCLUDED.promulgated_date,
				initiative = EXCLUDED.initiative,
				signatory = EXCLUDED.signatory,
				government_affair_id = EXCLUDED.government_affair_id,
				last_status = EXCLUDED.last_status
		`, doc.ID, optStr(in.RegulationNumber), parseDate(in.EnactedDate), parseDate(in.PromulgatedDate), optStr(in.Initiative), optStr(in.Signatory), optID(in.GovernmentAffairID), optStr(in.LegalStatus))
		if err != nil {
			return err
		}
	}
	if doc.DocumentTypeCode == models.DocumentTypeMonograph {
		classificationID, err := findOrCreateClassification(ctx, in.Classification)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `
			INSERT INTO document_publications (
				document_id, call_number, isbn, physical_description, classification_id, acquisition_source
			) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (document_id) DO UPDATE SET
				call_number = EXCLUDED.call_number,
				isbn = EXCLUDED.isbn,
				physical_description = EXCLUDED.physical_description,
				classification_id = EXCLUDED.classification_id,
				acquisition_source = EXCLUDED.acquisition_source
		`, doc.ID, optStr(in.CallNumber), optStr(in.ISBN), optStr(in.PhysicalDescription), classificationID, optStr(in.AcquisitionSource))
		return err
	}
	if doc.DocumentTypeCode == models.DocumentTypeCourtDecision {
		_, err := db.Exec(ctx, `
			INSERT INTO document_court_decisions (
				document_id, court_institution, applicant, respondent, case_type, sub_classification, verdict_status
			) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (document_id) DO UPDATE SET
				court_institution = EXCLUDED.court_institution,
				applicant = EXCLUDED.applicant,
				respondent = EXCLUDED.respondent,
				case_type = EXCLUDED.case_type,
				sub_classification = EXCLUDED.sub_classification,
				verdict_status = EXCLUDED.verdict_status
		`, doc.ID, optStr(in.CourtInstitution), optStr(in.Applicant), optStr(in.Respondent), optStr(in.CaseClassification), optStr(in.SubClassification), optStr(in.VerdictStatus))
		return err
	}
	return nil
}

func storeDocumentFile(ctx context.Context, doc models.Document, file *web.Upload, title string, userID *int64, now time.Time) error {
	if file == nil {
		return fmt.Errorf("file dokumen hukum wajib diunggah")
	}
	safeKey, err := putUpload(ctx, doc.ID, file)
	if err != nil {
		return err
	}
	name := strings.TrimSpace(title)
	if name == "" {
		name = filepath.Base(file.Name)
	}
	att := models.DocumentAttachment{
		DocumentID:   doc.ID,
		Title:        name,
		FilePath:     &safeKey,
		Status:       1,
		IsIntegrated: true,
		CreatedBy:    userID,
		UpdatedBy:    userID,
		CreatedAt:    &now,
		UpdatedAt:    &now,
	}
	if err := model.Create(ctx, &att); err != nil {
		return err
	}
	return logActivity(ctx, &doc.ID, "documents", "upload", fmt.Sprintf("Uploaded attachment %s", safeKey), userID)
}

func storeAbstractFile(ctx context.Context, doc *models.Document, file *web.Upload, userID *int64, now time.Time) error {
	if file == nil {
		return nil
	}
	safeKey, err := putUpload(ctx, doc.ID, file)
	if err != nil {
		return err
	}
	base := filepath.Base(safeKey)
	doc.Abstract = &base
	row := models.DocumentAbstract{
		DocumentID: doc.ID,
		Title:      &base,
		FilePath:   &safeKey,
		CreatedBy:  userID,
		UpdatedBy:  userID,
		CreatedAt:  &now,
		UpdatedAt:  &now,
	}
	return model.Create(ctx, &row)
}

func storeCoverFile(ctx context.Context, doc *models.Document, file *web.Upload) error {
	if file == nil {
		return nil
	}
	safeKey, err := putUpload(ctx, doc.ID, file)
	if err != nil {
		return err
	}
	doc.CoverImage = &safeKey
	return nil
}

func putUpload(ctx context.Context, docID int64, file *web.Upload) (string, error) {
	rc, err := file.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return "", err
	}
	baseName := filepath.Base(file.Name)
	safeKey, err := appstorage.SafeKey("dokumen", fmt.Sprintf("%d-%s", docID, baseName))
	if err != nil {
		return "", err
	}
	if err := appstorage.Put(ctx, "", safeKey, bytes.NewReader(data), http.DetectContentType(data)); err != nil {
		return "", err
	}
	return safeKey, nil
}

func applyLegalStatus(ctx context.Context, doc *models.Document, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		doc.LegalStatusID = nil
		return nil
	}
	existing, err := model.Query[models.LegalStatus]().WhereEq("name", name).First(ctx)
	if err == nil {
		doc.LegalStatusID = &existing.ID
		return nil
	}
	now := time.Now()
	status := models.LegalStatus{Name: name, CreatedAt: &now, UpdatedAt: &now}
	if err := model.Create(ctx, &status); err != nil {
		return err
	}
	doc.LegalStatusID = &status.ID
	return nil
}

func applyPublisher(ctx context.Context, doc *models.Document, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		doc.PublisherID = nil
		return nil
	}
	existing, err := model.Query[models.Publisher]().WhereEq("name", name).First(ctx)
	if err == nil {
		doc.PublisherID = &existing.ID
		return nil
	}
	now := time.Now()
	publisher := models.Publisher{Name: name, CreatedAt: &now, UpdatedAt: &now}
	if err := model.Create(ctx, &publisher); err != nil {
		return err
	}
	doc.PublisherID = &publisher.ID
	return nil
}

func findOrCreateClassification(ctx context.Context, name string) (*int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	existing, err := model.Query[models.Classification]().WhereEq("name", name).First(ctx)
	if err == nil {
		return &existing.ID, nil
	}
	now := time.Now()
	classification := models.Classification{Name: name, CreatedAt: &now, UpdatedAt: &now}
	if err := model.Create(ctx, &classification); err != nil {
		return nil, err
	}
	return &classification.ID, nil
}

func loadFormLookups(ctx context.Context) (formLookups, error) {
	languages, err := namedOptions[models.Language](ctx)
	if err != nil {
		return formLookups{}, err
	}
	fields, err := namedOptions[models.LegalField](ctx)
	if err != nil {
		return formLookups{}, err
	}
	regions, err := namedOptions[models.Region](ctx)
	if err != nil {
		return formLookups{}, err
	}
	affairs, err := namedOptions[models.GovernmentAffair](ctx)
	if err != nil {
		return formLookups{}, err
	}
	return formLookups{
		Languages:         languages,
		LegalFields:       fields,
		Regions:           regions,
		GovernmentAffairs: affairs,
	}, nil
}

func namedOptions[T any](ctx context.Context) ([]namedOption, error) {
	items, err := model.Query[T]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]namedOption, 0, len(items))
	for _, item := range items {
		switch row := any(item).(type) {
		case models.Language:
			out = append(out, namedOption{ID: row.ID, Name: row.Name})
		case models.LegalField:
			out = append(out, namedOption{ID: row.ID, Name: row.Name})
		case models.Region:
			out = append(out, namedOption{ID: row.ID, Name: row.Name})
		case models.GovernmentAffair:
			out = append(out, namedOption{ID: row.ID, Name: row.Name})
		}
	}
	return out, nil
}

func documentTypeOptions(ctx context.Context) ([]documentTypeOption, error) {
	items, err := model.Query[models.DocumentType]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]documentTypeOption, 0, len(items))
	for _, item := range items {
		out = append(out, documentTypeOption{ID: item.ID, ParentID: item.ParentID, Code: item.Code, Name: item.Name})
	}
	return out, nil
}

func resolveDocumentTypeID(r *web.Request, in DocumentForm) (*int64, *web.Response) {
	rootID, err := rootTypeID(r, in.DocumentTypeCode)
	if err != nil {
		return nil, web.Fail(err)
	}
	childCount, err := model.Query[models.DocumentType]().WhereEq("parent_id", rootID).Count(r.Context())
	if err != nil {
		return nil, web.Fail(err)
	}
	if in.DocumentTypeID == 0 {
		if childCount > 0 {
			return nil, web.Invalid("document_type_id", "Pilih jenis dokumen.")
		}
		return nil, nil
	}

	item, err := model.Find[models.DocumentType](r.Context(), in.DocumentTypeID)
	if err != nil {
		return nil, web.Invalid("document_type_id", "Jenis dokumen tidak ditemukan.")
	}
	if item.ID == rootID || !typeBelongsToRoot(r, item, rootID) {
		return nil, web.Invalid("document_type_id", "Jenis dokumen tidak sesuai dengan tipe yang dipilih.")
	}
	grandChildren, err := model.Query[models.DocumentType]().WhereEq("parent_id", item.ID).Count(r.Context())
	if err != nil {
		return nil, web.Fail(err)
	}
	if grandChildren > 0 {
		return nil, web.Invalid("document_type_id", "Pilih bentuk dokumen.")
	}
	id := item.ID
	return &id, nil
}

func rootTypeID(r *web.Request, code int16) (int64, error) {
	item, err := model.Find[models.DocumentType](r.Context(), int64(code))
	if err == nil && item.ParentID == nil {
		return item.ID, nil
	}
	root, err := model.Query[models.DocumentType]().
		WhereNull("parent_id").
		WhereEq("code", strconv.Itoa(int(code))).
		First(r.Context())
	if err == nil {
		return root.ID, nil
	}
	return int64(code), nil
}

func typeBelongsToRoot(r *web.Request, item models.DocumentType, rootID int64) bool {
	current := item
	for range 8 {
		if current.ID == rootID {
			return true
		}
		if current.ParentID == nil {
			return false
		}
		if *current.ParentID == rootID {
			return true
		}
		parent, err := model.Find[models.DocumentType](r.Context(), *current.ParentID)
		if err != nil {
			return false
		}
		current = parent
	}
	return false
}

func logActivity(ctx context.Context, docID *int64, controller, action, desc string, userID *int64) error {
	now := time.Now()
	entry := models.ActivityLog{
		Controller:  &controller,
		DocumentID:  docID,
		Action:      &action,
		Description: &desc,
		CreatedBy:   userID,
		UpdatedBy:   userID,
		CreatedAt:   &now,
		UpdatedAt:   &now,
	}
	return model.Create(ctx, &entry)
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

func optID(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}

func parseDate(value string) *time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil
	}
	return &parsed
}
