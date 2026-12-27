package documents

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	appstorage "app/services/storage"
)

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

func saveTypeDetails(ctx context.Context, doc models.Document, in DocumentForm, userID *int64) error {
	switch doc.DocumentTypeCode {
	case models.DocumentTypeRegulation, models.DocumentTypeCourtDecision, models.DocumentTypeArticle:
		initiatorID, err := findOrCreateInitiator(ctx, in.Initiative, userID)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `
			INSERT INTO document_regulations (
				document_id, regulation_number, enacted_date, promulgated_date, initiative, initiator_id, signatory, government_affair_id, last_status
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (document_id) DO UPDATE SET
				regulation_number = EXCLUDED.regulation_number,
				enacted_date = EXCLUDED.enacted_date,
				promulgated_date = EXCLUDED.promulgated_date,
				initiative = EXCLUDED.initiative,
				initiator_id = EXCLUDED.initiator_id,
				signatory = EXCLUDED.signatory,
				government_affair_id = EXCLUDED.government_affair_id,
				last_status = EXCLUDED.last_status
		`, doc.ID, optStr(in.RegulationNumber), parseDate(in.EnactedDate), parseDate(in.PromulgatedDate), optStr(in.Initiative), initiatorID, optStr(in.Signatory), optID(in.GovernmentAffairID), optStr(in.LegalStatus))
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
	if !db.IsNotFound(err) {
		return err
	}
	now := date.Now(ctx)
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
	if !db.IsNotFound(err) {
		return err
	}
	now := date.Now(ctx)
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
	if !db.IsNotFound(err) {
		return nil, err
	}
	now := date.Now(ctx)
	classification := models.Classification{Name: name, CreatedAt: &now, UpdatedAt: &now}
	if err := model.Create(ctx, &classification); err != nil {
		return nil, err
	}
	return &classification.ID, nil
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

func findOrCreateInitiator(ctx context.Context, name string, userID *int64) (*int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	existing, err := model.Query[models.Initiator]().
		WhereRaw("LOWER(TRIM(name)) = ?", strings.ToLower(name)).
		First(ctx)
	if err == nil {
		id := existing.ID
		return &id, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}
	now := date.Now(ctx)
	status := "Publish"
	item := models.Initiator{
		Name:      name,
		Status:    &status,
		CreatedBy: userID,
		UpdatedBy: userID,
		CreatedAt: &now,
		UpdatedAt: &now,
	}
	if err := model.Create(ctx, &item); err != nil {
		return nil, err
	}
	id := item.ID
	return &id, nil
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
