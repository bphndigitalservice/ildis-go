package documents

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/search"
)

type DocumentStatusItem struct {
	ID               int64      `json:"id"`
	DocumentID       int64      `json:"document_id"`
	TargetDocumentID *int64     `json:"target_document_id"`
	RegulationStatus string     `json:"regulation_status"`
	TargetTitle      string     `json:"target_title"`
	Note             string     `json:"note"`
	CreatedAt        *time.Time `json:"created_at"`
}

type statusRow struct {
	ID                  int64      `db:"id"`
	DocumentID          int64      `db:"document_id"`
	TargetDocumentID    *int64     `db:"target_document_id"`
	RegulationStatus    *string    `db:"regulation_status"`
	TargetReferenceText *string    `db:"target_reference_text"`
	Note                *string    `db:"note"`
	CreatedAt           *time.Time `db:"created_at"`
	TargetDocTitle      string     `db:"target_doc_title"`
}

type statusForm struct {
	RegulationStatus string `json:"regulation_status"`
	TargetDocumentID int64  `json:"target_document_id"`
	Note             string `json:"note"`
}

func LoadDocumentStatuses(ctx context.Context, docID int64) ([]DocumentStatusItem, error) {
	rows, err := db.Select[statusRow](ctx, `
		SELECT
			ds.id,
			ds.document_id,
			ds.target_document_id,
			ds.regulation_status,
			ds.target_reference_text,
			ds.note,
			ds.created_at,
			COALESCE(tgt.title, '') AS target_doc_title
		FROM document_statuses ds
		LEFT JOIN documents tgt ON tgt.id = ds.target_document_id
		WHERE ds.document_id = ?
		ORDER BY ds.created_at DESC NULLS LAST, ds.id DESC
	`, docID)
	if err != nil {
		return nil, err
	}

	items := make([]DocumentStatusItem, 0, len(rows))
	for _, row := range rows {
		regStatus := ""
		if row.RegulationStatus != nil {
			if canonical, ok := models.NormalizeDocumentChangeType(*row.RegulationStatus); ok {
				regStatus = canonical
			} else {
				regStatus = strings.TrimSpace(*row.RegulationStatus)
			}
		}

		targetTitle := row.TargetDocTitle
		if targetTitle == "" && row.TargetReferenceText != nil {
			targetTitle = *row.TargetReferenceText
		}

		note := ""
		if row.Note != nil {
			note = *row.Note
		}

		items = append(items, DocumentStatusItem{
			ID:               row.ID,
			DocumentID:       row.DocumentID,
			TargetDocumentID: row.TargetDocumentID,
			RegulationStatus: regStatus,
			TargetTitle:      targetTitle,
			Note:             note,
			CreatedAt:        row.CreatedAt,
		})
	}
	return items, nil
}

func StoreStatus(r *web.Request) *web.Response {
	return HandleStoreStatus(r, "/admin/documents/%d/edit", nil)
}

func HandleStoreStatus(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	form, canonical, target, invalidResp := validateStatusForm(r, doc.ID, 0)
	if invalidResp != nil {
		return invalidResp
	}

	ctx := r.Context()
	now := time.Now()
	userID := currentUserID(r)
	notePtr := optStr(form.Note)
	targetTitle := target.Title

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		st := models.DocumentStatus{
			DocumentID:          doc.ID,
			TargetDocumentID:    &target.ID,
			RegulationStatus:    &canonical,
			TargetReferenceText: &targetTitle,
			Note:                notePtr,
			IsIntegrated:        true,
			CreatedBy:           userID,
			UpdatedBy:           userID,
			CreatedAt:           &now,
			UpdatedAt:           &now,
		}
		if err := model.Create(txCtx, &st); err != nil {
			return err
		}
		if err := syncInverseStatus(txCtx, doc, target.ID, canonical, notePtr, userID, now); err != nil {
			return err
		}
		return applyRevokeStatus(txCtx, doc.ID, target.ID, canonical, userID)
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Relasi perubahan ditambahkan.")
	return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
}

func UpdateStatus(r *web.Request) *web.Response {
	return HandleUpdateStatus(r, "/admin/documents/%d/edit", nil)
}

func HandleUpdateStatus(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	statusID, err := strconv.ParseInt(r.PathValue("statusId"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	ctx := r.Context()
	st, err := model.Find[models.DocumentStatus](ctx, statusID)
	if err != nil || st.DocumentID != doc.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, canonical, target, invalidResp := validateStatusForm(r, doc.ID, st.ID)
	if invalidResp != nil {
		return invalidResp
	}

	oldTargetID := st.TargetDocumentID
	oldRawStatus := st.RegulationStatus
	oldCanonical := ""
	if oldRawStatus != nil {
		oldCanonical, _ = models.NormalizeDocumentChangeType(*oldRawStatus)
	}

	now := time.Now()
	userID := currentUserID(r)
	notePtr := optStr(form.Note)
	targetTitle := target.Title

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		st.RegulationStatus = &canonical
		st.TargetDocumentID = &target.ID
		st.TargetReferenceText = &targetTitle
		st.Note = notePtr
		st.UpdatedBy = userID
		st.UpdatedAt = &now
		if err := model.Save(txCtx, &st); err != nil {
			return err
		}

		if oldTargetID != nil && (*oldTargetID != target.ID || oldCanonical != canonical) {
			if err := deleteMatchingInverseStatus(txCtx, doc.ID, oldTargetID, oldRawStatus); err != nil {
				return err
			}
		}
		if err := syncInverseStatus(txCtx, doc, target.ID, canonical, notePtr, userID, now); err != nil {
			return err
		}
		return applyRevokeStatus(txCtx, doc.ID, target.ID, canonical, userID)
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Relasi perubahan diperbarui.")
	return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
}

func DestroyStatus(r *web.Request) *web.Response {
	return HandleDestroyStatus(r, "/admin/documents/%d/edit", nil)
}

func HandleDestroyStatus(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	statusID, err := strconv.ParseInt(r.PathValue("statusId"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	ctx := r.Context()
	st, err := model.Find[models.DocumentStatus](ctx, statusID)
	if err != nil || st.DocumentID != doc.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		if err := model.Delete(txCtx, &st); err != nil {
			return err
		}
		return deleteMatchingInverseStatus(txCtx, doc.ID, st.TargetDocumentID, st.RegulationStatus)
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Relasi perubahan dihapus.")
	return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
}

func BulkDestroyStatuses(r *web.Request) *web.Response {
	return HandleBulkDestroyStatuses(r, "/admin/documents/%d/edit", nil)
}

func HandleBulkDestroyStatuses(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	var form struct {
		IDs []int64 `json:"ids"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	if len(form.IDs) == 0 {
		return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
	}

	placeholders := make([]string, 0, len(form.IDs))
	args := make([]any, 0, len(form.IDs)+1)
	args = append(args, doc.ID)
	for _, id := range form.IDs {
		if id > 0 {
			placeholders = append(placeholders, "?")
			args = append(args, id)
		}
	}
	if len(placeholders) == 0 {
		return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
	}

	ctx := r.Context()
	query := fmt.Sprintf(
		`SELECT * FROM document_statuses WHERE document_id = ? AND id IN (%s)`,
		strings.Join(placeholders, ", "),
	)
	rows, err := db.Select[models.DocumentStatus](ctx, query, args...)
	if err != nil {
		return web.Fail(err)
	}
	if len(rows) == 0 {
		return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
	}

	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		for i := range rows {
			if err := model.Delete(txCtx, &rows[i]); err != nil {
				return err
			}
			if err := deleteMatchingInverseStatus(txCtx, doc.ID, rows[i].TargetDocumentID, rows[i].RegulationStatus); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Relasi perubahan terpilih dihapus.")
	return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
}

func validateStatusForm(r *web.Request, docID int64, excludeID int64) (statusForm, string, models.Document, *web.Response) {
	var form statusForm
	if err := r.BindInto(&form); err != nil {
		return form, "", models.Document{}, web.Fail(err)
	}
	canonical, ok := models.NormalizeDocumentChangeType(form.RegulationStatus)
	if !ok {
		return form, "", models.Document{}, web.Invalid("regulation_status", "Jenis perubahan tidak valid.")
	}
	if form.TargetDocumentID <= 0 {
		return form, "", models.Document{}, web.Invalid("target_document_id", "Dokumen tujuan wajib dipilih.")
	}
	if form.TargetDocumentID == docID {
		return form, "", models.Document{}, web.Invalid("target_document_id", "Dokumen tidak dapat berelasi dengan dirinya sendiri.")
	}

	ctx := r.Context()
	target, err := model.Find[models.Document](ctx, form.TargetDocumentID)
	if err != nil {
		return form, "", models.Document{}, web.Invalid("target_document_id", "Dokumen tujuan tidak ditemukan.")
	}

	existing, err := db.Select[models.DocumentStatus](ctx, `
		SELECT id, regulation_status
		FROM document_statuses
		WHERE document_id = ? AND target_document_id = ? AND id <> ?
	`, docID, target.ID, excludeID)
	if err != nil {
		return form, "", models.Document{}, web.Fail(err)
	}
	for _, row := range existing {
		if row.RegulationStatus == nil {
			continue
		}
		if existingCanonical, ok := models.NormalizeDocumentChangeType(*row.RegulationStatus); ok && existingCanonical == canonical {
			return form, "", models.Document{}, web.Invalid("target_document_id", "Relasi perubahan dengan dokumen dan jenis perubahan yang sama sudah ada.")
		}
	}

	return form, canonical, target, nil
}

func syncInverseStatus(
	ctx context.Context,
	sourceDoc models.Document,
	targetDocID int64,
	canonical string,
	note *string,
	userID *int64,
	now time.Time,
) error {
	inverseType, ok := models.InverseDocumentChangeType(canonical)
	if !ok {
		return nil
	}

	existing, err := db.Select[models.DocumentStatus](ctx, `
		SELECT *
		FROM document_statuses
		WHERE document_id = ? AND target_document_id = ?
	`, targetDocID, sourceDoc.ID)
	if err != nil {
		return err
	}

	sourceTitle := sourceDoc.Title
	for i := range existing {
		if existing[i].RegulationStatus == nil {
			continue
		}
		if norm, ok := models.NormalizeDocumentChangeType(*existing[i].RegulationStatus); ok && norm == inverseType {
			existing[i].RegulationStatus = &inverseType
			existing[i].TargetReferenceText = &sourceTitle
			existing[i].Note = note
			existing[i].UpdatedBy = userID
			existing[i].UpdatedAt = &now
			return model.Save(ctx, &existing[i])
		}
	}

	inv := models.DocumentStatus{
		DocumentID:          targetDocID,
		TargetDocumentID:    &sourceDoc.ID,
		RegulationStatus:    &inverseType,
		TargetReferenceText: &sourceTitle,
		Note:                note,
		IsIntegrated:        true,
		CreatedBy:           userID,
		UpdatedBy:           userID,
		CreatedAt:           &now,
		UpdatedAt:           &now,
	}
	return model.Create(ctx, &inv)
}

func deleteMatchingInverseStatus(ctx context.Context, docID int64, targetDocID *int64, rawStatus *string) error {
	if targetDocID == nil || rawStatus == nil {
		return nil
	}
	inverseType, ok := models.InverseDocumentChangeType(*rawStatus)
	if !ok {
		return nil
	}

	existing, err := db.Select[models.DocumentStatus](ctx, `
		SELECT id, regulation_status
		FROM document_statuses
		WHERE document_id = ? AND target_document_id = ?
	`, *targetDocID, docID)
	if err != nil {
		return err
	}

	for _, row := range existing {
		if row.RegulationStatus == nil {
			continue
		}
		if norm, ok := models.NormalizeDocumentChangeType(*row.RegulationStatus); ok && norm == inverseType {
			if _, err := db.Exec(ctx, `DELETE FROM document_statuses WHERE id = ?`, row.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func applyRevokeStatus(ctx context.Context, docID, targetDocID int64, canonical string, userID *int64) error {
	var revokedDocID int64
	switch canonical {
	case models.DocumentChangeTypeMencabut:
		revokedDocID = targetDocID
	case models.DocumentChangeTypeDicabutDengan:
		revokedDocID = docID
	default:
		return nil
	}

	now := time.Now()
	ls, err := db.SelectOne[models.LegalStatus](ctx, `SELECT * FROM legal_statuses WHERE LOWER(name) = 'tidak berlaku' LIMIT 1`)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil {
		if _, err := db.Exec(ctx, `UPDATE documents SET legal_status_id = ?, updated_by = ?, updated_at = ? WHERE id = ?`, ls.ID, userID, now, revokedDocID); err != nil {
			return err
		}
	}
	if _, err := db.Exec(ctx, `UPDATE document_regulations SET last_status = ? WHERE document_id = ?`, "Tidak Berlaku", revokedDocID); err != nil {
		return err
	}

	return search.RebuildDocumentVector(ctx, revokedDocID)
}
