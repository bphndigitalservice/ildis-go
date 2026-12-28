package documents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/institution"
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
	AfterSave           string      `json:"after_save"`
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

type FormContext struct {
	BackHref              string `json:"back_href"`
	BackLabel             string `json:"back_label"`
	SubmitURL             string `json:"submit_url"`
	AttachmentsBaseURL    string `json:"attachments_base_url"`
	RelationsBaseURL      string `json:"relations_base_url"`
	CreateTitle           string `json:"create_title"`
	DefaultTypeCode       int16  `json:"default_type_code"`
	DefaultDocumentTypeID int64  `json:"default_document_type_id"`
}

// TypeGuard restricts which document_type_id values a scoped handler may create or modify.
type TypeGuard func(ctx context.Context, typeID *int64) (bool, error)

func defaultFormContext() FormContext {
	return FormContext{
		BackHref:           "/admin/documents",
		BackLabel:          "Dokumen Hukum",
		SubmitURL:          "/admin/documents",
		AttachmentsBaseURL: "/admin/documents",
		RelationsBaseURL:   "/admin/documents",
		CreateTitle:        "Tambah Dokumen",
		DefaultTypeCode:    models.DocumentTypeRegulation,
	}
}

func documentSaveFlash(published bool) string {
	if published {
		return "Dokumen dipublikasikan. Halaman dan berkas tampil di portal publik."
	}
	return "Dokumen disimpan sebagai Draft. Berkas belum tampil di portal publik."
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
	siteProps, err := site.LoadProps(ctx)
	if err != nil {
		return web.Fail(err)
	}
	naming := institution.BuildRegulationNaming(siteProps.MemberType, siteProps.Instansi)
	return inertia.Render("admin/documents/Form", inertia.Props{
		"document":           nil,
		"document_types":     types,
		"lookups":            lookups,
		"regulation_naming":  naming,
		"form_context":       fc,
		"default_initiative": strings.TrimSpace(siteProps.Instansi),
	})
}

type StoreRedirects struct {
	Index   string
	EditFmt string
	Create  string
}

func Store(r *web.Request) *web.Response {
	return HandleStore(r, StoreRedirects{
		Index:   "/admin/documents",
		EditFmt: "/admin/documents/%d/edit",
		Create:  "/admin/documents/create",
	}, nil)
}

func HandleStore(r *web.Request, redirects StoreRedirects, guard TypeGuard) *web.Response {
	in, err := r.Validate[DocumentForm]()
	if err != nil {
		return web.Fail(err)
	}
	ctx := r.Context()
	typeID, invalid := resolveDocumentTypeID(r, in)
	if invalid != nil {
		return invalid
	}
	if guard != nil {
		allowed, err := guard(ctx, typeID)
		if err != nil {
			return web.Fail(err)
		}
		if !allowed {
			return web.Invalid("document_type_id", "Jenis dokumen tidak termasuk kelompok ini.")
		}
	}
	if invalid := validateLegacyFields(in, true); invalid != nil {
		return invalid
	}
	now := date.Now(ctx)
	userID := models.CurrentUserID(r)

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

	var uploadedKeys []string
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
		if err := saveTypeDetails(txCtx, doc, in, userID); err != nil {
			return err
		}
		docKey, err := storeDocumentFile(txCtx, doc, in.File, in.AttachmentTitle, userID, now)
		if docKey != "" {
			uploadedKeys = append(uploadedKeys, docKey)
		}
		if err != nil {
			return err
		}
		absKey, err := storeAbstractFile(txCtx, &doc, in.AbstractFile, userID, now)
		if absKey != "" {
			uploadedKeys = append(uploadedKeys, absKey)
		}
		if err != nil {
			return err
		}
		coverKey, err := storeCoverFile(txCtx, &doc, in.CoverFile)
		if coverKey != "" {
			uploadedKeys = append(uploadedKeys, coverKey)
		}
		if err != nil {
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
		cleanupUploadedKeys(ctx, uploadedKeys)
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", documentSaveFlash(in.IsPublished))
	switch strings.TrimSpace(in.AfterSave) {
	case "edit":
		return web.Redirect(fmt.Sprintf(redirects.EditFmt, doc.ID))
	case "new":
		return web.Redirect(redirects.Create)
	default:
		return web.Redirect(redirects.Index)
	}
}

func Edit(r *web.Request) *web.Response {
	return RenderEdit(r, defaultFormContext(), nil)
}

func RenderEdit(r *web.Request, fc FormContext, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	ctx := r.Context()
	reg, err := db.SelectOne[models.DocumentRegulation](ctx, `SELECT * FROM document_regulations WHERE document_id = ?`, doc.ID)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	pub, err := db.SelectOne[models.DocumentPublication](ctx, `SELECT * FROM document_publications WHERE document_id = ?`, doc.ID)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	court, err := db.SelectOne[models.DocumentCourtDecision](ctx, `SELECT * FROM document_court_decisions WHERE document_id = ?`, doc.ID)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	attachments, err := model.Query[models.DocumentAttachment]().WhereEq("document_id", doc.ID).OrderBy("id").Get(ctx)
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
	relations, err := LoadDocumentRelations(ctx, doc.ID)
	if err != nil {
		return web.Fail(err)
	}
	statuses, err := LoadDocumentStatuses(ctx, doc.ID)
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
	if reg.InitiatorID != nil {
		if initiator, err := model.Find[models.Initiator](ctx, *reg.InitiatorID); err == nil {
			name := initiator.Name
			reg.Initiative = &name
		}
	}

	return inertia.Render("admin/documents/Form", inertia.Props{
		"document":              doc,
		"regulation":            reg,
		"publication":           pub,
		"court_decision":        court,
		"publisher_name":        publisherName,
		"classification_name":   classificationName,
		"legal_status_name":     legalStatusName,
		"attachments":           attachments,
		"document_relations":    relations,
		"document_statuses":     statuses,
		"relation_type_options": models.DocumentRelationTypeOptions(),
		"change_type_options":   models.DocumentChangeTypeOptions(),
		"document_types":        types,
		"lookups":               lookups,
		"regulation_naming":     naming,
		"form_context":          fc,
	})
}

func Update(r *web.Request) *web.Response {
	return HandleUpdate(r, "/admin/documents/%d/edit", nil)
}

func HandleUpdate(r *web.Request, redirectEditFmt string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	ctx := r.Context()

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
	if guard != nil {
		allowed, err := guard(ctx, typeID)
		if err != nil {
			return web.Fail(err)
		}
		if !allowed {
			return web.Invalid("document_type_id", "Jenis dokumen tidak termasuk kelompok ini.")
		}
	}
	if invalid := validateLegacyFields(in, in.File == nil && attachmentCount == 0); invalid != nil {
		return invalid
	}

	now := date.Now(ctx)
	userID := models.CurrentUserID(r)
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

	var uploadedKeys []string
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
		if err := saveTypeDetails(txCtx, doc, in, userID); err != nil {
			return err
		}
		if in.File != nil {
			docKey, err := storeDocumentFile(txCtx, doc, in.File, in.AttachmentTitle, userID, now)
			if docKey != "" {
				uploadedKeys = append(uploadedKeys, docKey)
			}
			if err != nil {
				return err
			}
		}
		absKey, err := storeAbstractFile(txCtx, &doc, in.AbstractFile, userID, now)
		if absKey != "" {
			uploadedKeys = append(uploadedKeys, absKey)
		}
		if err != nil {
			return err
		}
		coverKey, err := storeCoverFile(txCtx, &doc, in.CoverFile)
		if coverKey != "" {
			uploadedKeys = append(uploadedKeys, coverKey)
		}
		if err != nil {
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
		cleanupUploadedKeys(ctx, uploadedKeys)
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", documentSaveFlash(in.IsPublished))
	return web.Redirect(fmt.Sprintf(redirectEditFmt, doc.ID))
}

func Destroy(r *web.Request) *web.Response {
	return HandleDestroy(r, SafeRedirect(r, "/admin/documents"), "Dokumen dihapus. Halaman dan berkas tidak lagi tersedia.", nil)
}

func HandleDestroy(r *web.Request, redirectTo, flashMsg string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	ctx := r.Context()
	userID := models.CurrentUserID(r)

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		if err := model.Delete(txCtx, &doc); err != nil {
			return err
		}
		return logActivity(txCtx, nil, "documents", "delete", fmt.Sprintf("Deleted document #%d: %s", doc.ID, doc.Title), userID)
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", flashMsg)
	return web.Redirect(redirectTo)
}

func TogglePublish(r *web.Request) *web.Response {
	return HandleTogglePublish(r, SafeRedirect(r, "/admin/documents"), nil)
}

func SafeRedirect(r *web.Request, fallbackPrefix string) string {
	ref := strings.TrimSpace(r.Header.Get("Referer"))
	if ref == "" {
		return fallbackPrefix
	}
	parsed, err := url.Parse(ref)
	if err != nil {
		return fallbackPrefix
	}
	if parsed.Host != "" && !strings.EqualFold(parsed.Host, r.Host) {
		return fallbackPrefix
	}
	if parsed.Path != fallbackPrefix && !strings.HasPrefix(parsed.Path, fallbackPrefix+"/") {
		return fallbackPrefix
	}
	if parsed.RawQuery != "" {
		return parsed.Path + "?" + parsed.RawQuery
	}
	return parsed.Path
}

func HandleTogglePublish(r *web.Request, redirectTo string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	ctx := r.Context()
	now := date.Now(ctx)
	userID := models.CurrentUserID(r)
	doc.IsPublished = !doc.IsPublished
	doc.UpdatedBy = userID
	doc.UpdatedAt = &now

	action := "unpublish"
	desc := fmt.Sprintf("Unpublished document #%d", doc.ID)
	if doc.IsPublished {
		action = "publish"
		desc = fmt.Sprintf("Published document #%d", doc.ID)
	}

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		if err := model.Save(txCtx, &doc); err != nil {
			return err
		}
		return logActivity(txCtx, &doc.ID, "documents", action, desc, userID)
	}); err != nil {
		return web.Fail(err)
	}

	if doc.IsPublished {
		inertia.Flash(r, "toast", "Dokumen berhasil diverifikasi dan dipublikasikan")
	} else {
		inertia.Flash(r, "toast", "Verifikasi dokumen dibatalkan (Draft)")
	}
	return web.Redirect(redirectTo)
}

func StoreAttachment(r *web.Request) *web.Response {
	return HandleStoreAttachment(r, "/admin/documents/%d/edit", nil)
}

type AttachmentUploadForm struct {
	Title string      `json:"title"`
	File  *web.Upload `json:"file"`
}

func (f *AttachmentUploadForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.File, rule.Required, rule.Extensions("pdf"), rule.Max(16384)),
	)
}

func HandleStoreAttachment(r *web.Request, redirectEditFmt string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	ctx := r.Context()

	form, err := r.Validate[AttachmentUploadForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.File == nil {
		return web.Invalid("file", "Pilih berkas PDF lampiran terlebih dahulu.")
	}

	now := date.Now(ctx)
	var uploadedKey string
	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		var err error
		uploadedKey, err = storeDocumentFile(txCtx, doc, form.File, form.Title, models.CurrentUserID(r), now)
		return err
	}); err != nil {
		cleanupUploadedKeys(ctx, []string{uploadedKey})
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Lampiran diunggah.")
	return web.Redirect(fmt.Sprintf(redirectEditFmt, doc.ID))
}

var errLastAttachment = errors.New("last attachment")

func DestroyAttachment(r *web.Request) *web.Response {
	return HandleDestroyAttachment(r, "/admin/documents/%d/edit", nil)
}

func HandleDestroyAttachment(r *web.Request, redirectEditFmt string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	ctx := r.Context()
	attID, err := strconv.ParseInt(r.PathValue("attachmentId"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	att, err := model.Find[models.DocumentAttachment](ctx, attID)
	if err != nil || att.DocumentID != doc.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx, `SELECT id FROM documents WHERE id = ? FOR UPDATE`, doc.ID); err != nil {
			return err
		}
		count, err := model.Query[models.DocumentAttachment]().WhereEq("document_id", doc.ID).Count(txCtx)
		if err != nil {
			return err
		}
		if count <= 1 {
			return errLastAttachment
		}
		return model.Delete(txCtx, &att)
	}); err != nil {
		if errors.Is(err, errLastAttachment) {
			return web.Invalid("file", "File dokumen hukum wajib ada.")
		}
		return web.Fail(err)
	}
	if att.FilePath != nil && *att.FilePath != "" {
		_ = appstorage.Delete(ctx, "", *att.FilePath)
	}

	inertia.Flash(r, "toast", "Lampiran dihapus.")
	return web.Redirect(fmt.Sprintf(redirectEditFmt, doc.ID))
}

func findGuardedDocument(r *web.Request, guard TypeGuard) (models.Document, *web.Response) {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return models.Document{}, web.Abort(http.StatusNotFound)
	}
	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return models.Document{}, web.Abort(http.StatusNotFound)
	}
	if guard != nil {
		allowed, err := guard(ctx, doc.DocumentTypeID)
		if err != nil {
			return models.Document{}, web.Fail(err)
		}
		if !allowed {
			return models.Document{}, web.Abort(http.StatusNotFound)
		}
	}
	return doc, nil
}
