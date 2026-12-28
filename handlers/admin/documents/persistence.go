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
	if strings.TrimSpace(in.PromulgatedDate) != "" && parseDate(in.PromulgatedDate) == nil {
		return web.Invalid("promulgated_date", "Format tanggal pengundangan tidak valid.")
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
		if _, err := db.Exec(ctx, `DELETE FROM document_regulations WHERE document_id = ?`, doc.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `DELETE FROM document_court_decisions WHERE document_id = ?`, doc.ID); err != nil {
			return err
		}
		classificationID, err := findOrCreateNamed[models.Classification](ctx, in.Classification, func(name string, now time.Time) models.Classification {
			return models.Classification{Name: name, CreatedAt: &now, UpdatedAt: &now}
		})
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
	if _, err := db.Exec(ctx, `DELETE FROM document_publications WHERE document_id = ?`, doc.ID); err != nil {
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
	_, err := db.Exec(ctx, `DELETE FROM document_court_decisions WHERE document_id = ?`, doc.ID)
	return err
}

func storeDocumentFile(ctx context.Context, doc models.Document, file *web.Upload, title string, userID *int64, now time.Time) (string, error) {
	if file == nil {
		return "", fmt.Errorf("file dokumen hukum wajib diunggah")
	}
	safeKey, err := putUpload(ctx, doc.ID, file)
	if err != nil {
		return "", err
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
		return safeKey, err
	}
	return safeKey, logActivity(ctx, &doc.ID, "documents", "upload", fmt.Sprintf("Uploaded attachment %s", safeKey), userID)
}

func storeAbstractFile(ctx context.Context, doc *models.Document, file *web.Upload, userID *int64, now time.Time) (string, error) {
	if file == nil {
		return "", nil
	}
	safeKey, err := putUpload(ctx, doc.ID, file)
	if err != nil {
		return "", err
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
	return safeKey, model.Create(ctx, &row)
}

func storeCoverFile(ctx context.Context, doc *models.Document, file *web.Upload) (string, error) {
	if file == nil {
		return "", nil
	}
	safeKey, err := putUpload(ctx, doc.ID, file)
	if err != nil {
		return "", err
	}
	doc.CoverImage = &safeKey
	return safeKey, nil
}

func cleanupUploadedKeys(ctx context.Context, keys []string) {
	for _, key := range keys {
		if key != "" {
			_ = appstorage.Delete(ctx, "", key)
		}
	}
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

func findOrCreateNamed[T any](ctx context.Context, name string, build func(string, time.Time) T) (*int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	existing, err := model.Query[T]().
		WhereRaw("LOWER(TRIM(name)) = ?", strings.ToLower(name)).
		First(ctx)
	if err == nil {
		id := extractModelID(existing)
		return &id, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}
	now := date.Now(ctx)
	item := build(name, now)
	if err := model.Create(ctx, &item); err != nil {
		return nil, err
	}
	id := extractModelID(item)
	return &id, nil
}

func extractModelID(v any) int64 {
	switch m := v.(type) {
	case models.LegalStatus:
		return m.ID
	case models.Publisher:
		return m.ID
	case models.Classification:
		return m.ID
	case models.Initiator:
		return m.ID
	default:
		panic(fmt.Sprintf("unsupported named model %T", v))
	}
}

func applyLegalStatus(ctx context.Context, doc *models.Document, name string) error {
	id, err := findOrCreateNamed[models.LegalStatus](ctx, name, func(n string, now time.Time) models.LegalStatus {
		return models.LegalStatus{Name: n, CreatedAt: &now, UpdatedAt: &now}
	})
	if err != nil {
		return err
	}
	doc.LegalStatusID = id
	return nil
}

func applyPublisher(ctx context.Context, doc *models.Document, name string) error {
	id, err := findOrCreateNamed[models.Publisher](ctx, name, func(n string, now time.Time) models.Publisher {
		return models.Publisher{Name: n, CreatedAt: &now, UpdatedAt: &now}
	})
	if err != nil {
		return err
	}
	doc.PublisherID = id
	return nil
}

func logActivity(ctx context.Context, docID *int64, controller, action, desc string, userID *int64) error {
	now := date.Now(ctx)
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
	return findOrCreateNamed[models.Initiator](ctx, name, func(n string, now time.Time) models.Initiator {
		status := "Publish"
		return models.Initiator{
			Name:      n,
			Status:    &status,
			CreatedBy: userID,
			UpdatedBy: userID,
			CreatedAt: &now,
			UpdatedAt: &now,
		}
	})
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
