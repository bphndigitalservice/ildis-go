package documents

import (
	"context"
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
)

type DocumentRelationItem struct {
	ID                   int64      `json:"id"`
	SourceDocumentID     int64      `json:"source_document_id"`
	TargetDocumentID     *int64     `json:"target_document_id"`
	RelationType         string     `json:"relation_type"`
	RelationLabel        string     `json:"relation_label"`
	Direction            string     `json:"direction"`
	RelatedDocumentTitle string     `json:"related_document_title"`
	ContextDetail        string     `json:"context_detail"`
	IsLegacy             bool       `json:"is_legacy"`
	CreatedAt            *time.Time `json:"created_at"`
}

type relationRow struct {
	ID               int64      `db:"id"`
	SourceDocumentID int64      `db:"source_document_id"`
	TargetDocumentID *int64     `db:"target_document_id"`
	RelationType     string     `db:"relation_type"`
	TargetTitle      *string    `db:"target_title"`
	ContextDetail    *string    `db:"context_detail"`
	Note             *string    `db:"note"`
	CreatedAt        *time.Time `db:"created_at"`
	SourceDocTitle   string     `db:"source_doc_title"`
	TargetDocTitle   string     `db:"target_doc_title"`
}

type relationTargetItem struct {
	ID               int64   `json:"id"`
	Title            string  `json:"title"`
	IsPublished      bool    `json:"is_published"`
	DocumentTypeCode int16   `json:"document_type_code"`
	PublicationYear  *string `json:"publication_year"`
	RegulationNumber *string `json:"regulation_number"`
}

type relationForm struct {
	RelationType     string `json:"relation_type"`
	TargetDocumentID int64  `json:"target_document_id"`
	ContextDetail    string `json:"context_detail"`
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func LoadDocumentRelations(ctx context.Context, docID int64) ([]DocumentRelationItem, error) {
	rows, err := db.Select[relationRow](ctx, `
		SELECT
			dr.id,
			dr.source_document_id,
			dr.target_document_id,
			dr.relation_type,
			dr.target_title,
			dr.context_detail,
			dr.note,
			dr.created_at,
			COALESCE(src.title, '') AS source_doc_title,
			COALESCE(tgt.title, '') AS target_doc_title
		FROM document_relations dr
		LEFT JOIN documents src ON src.id = dr.source_document_id
		LEFT JOIN documents tgt ON tgt.id = dr.target_document_id
		WHERE dr.source_document_id = ? OR dr.target_document_id = ?
		ORDER BY dr.created_at DESC NULLS LAST, dr.id DESC
	`, docID, docID)
	if err != nil {
		return nil, err
	}

	items := make([]DocumentRelationItem, 0, len(rows))
	for _, row := range rows {
		direction := "incoming"
		relatedTitle := row.SourceDocTitle
		if row.SourceDocumentID == docID {
			direction = "outgoing"
			relatedTitle = row.TargetDocTitle
			if relatedTitle == "" && row.TargetTitle != nil {
				relatedTitle = *row.TargetTitle
			}
		}

		detail := ""
		if row.ContextDetail != nil && *row.ContextDetail != "" {
			detail = *row.ContextDetail
		} else if row.Note != nil {
			detail = *row.Note
		}

		items = append(items, DocumentRelationItem{
			ID:                   row.ID,
			SourceDocumentID:     row.SourceDocumentID,
			TargetDocumentID:     row.TargetDocumentID,
			RelationType:         row.RelationType,
			RelationLabel:        models.DocumentRelationTypeLabel(row.RelationType),
			Direction:            direction,
			RelatedDocumentTitle: relatedTitle,
			ContextDetail:        detail,
			IsLegacy:             !models.IsValidDocumentRelationType(row.RelationType),
			CreatedAt:            row.CreatedAt,
		})
	}
	return items, nil
}

func SearchRelationTargets(r *web.Request) *web.Response {
	return HandleSearchRelationTargets(r, nil)
}

func HandleSearchRelationTargets(r *web.Request, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))

	var (
		items []relationTargetItem
		err   error
	)
	if q == "" {
		items, err = db.Select[relationTargetItem](ctx, `
			SELECT d.id, d.title, d.is_published, d.document_type_code, d.publication_year, dr.regulation_number
			FROM documents d
			LEFT JOIN document_regulations dr ON dr.document_id = d.id
			WHERE d.is_published = true
				AND d.id <> ?
			ORDER BY d.id DESC
			LIMIT 20
		`, doc.ID)
	} else {
		pattern := "%" + likeEscaper.Replace(q) + "%"
		items, err = db.Select[relationTargetItem](ctx, `
			SELECT d.id, d.title, d.is_published, d.document_type_code, d.publication_year, dr.regulation_number
			FROM documents d
			LEFT JOIN document_regulations dr ON dr.document_id = d.id
			WHERE d.is_published = true
				AND d.id <> ?
				AND (d.title ILIKE ? ESCAPE '\' OR CAST(d.id AS TEXT) ILIKE ? ESCAPE '\' OR COALESCE(dr.regulation_number, '') ILIKE ? ESCAPE '\')
			ORDER BY d.id DESC
			LIMIT 20
		`, doc.ID, pattern, pattern, pattern)
	}
	if err != nil {
		return web.Fail(err)
	}
	if items == nil {
		items = []relationTargetItem{}
	}
	return web.JSON(map[string]any{"items": items})
}

func StoreRelation(r *web.Request) *web.Response {
	return HandleStoreRelation(r, "/admin/documents/%d/edit", nil)
}

func HandleStoreRelation(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	var form relationForm
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	relType := strings.TrimSpace(form.RelationType)
	if !models.IsValidDocumentRelationType(relType) {
		return web.Invalid("relation_type", "Jenis relasi tidak valid.")
	}
	if form.TargetDocumentID <= 0 {
		return web.Invalid("target_document_id", "Dokumen tujuan wajib dipilih.")
	}
	if form.TargetDocumentID == doc.ID {
		return web.Invalid("target_document_id", "Dokumen tidak dapat berelasi dengan dirinya sendiri.")
	}

	ctx := r.Context()
	target, err := model.Find[models.Document](ctx, form.TargetDocumentID)
	if err != nil {
		return web.Invalid("target_document_id", "Dokumen tujuan tidak ditemukan.")
	}

	dupCount, err := model.Query[models.DocumentRelation]().
		WhereEq("source_document_id", doc.ID).
		WhereEq("target_document_id", target.ID).
		WhereEq("relation_type", relType).
		Count(ctx)
	if err != nil {
		return web.Fail(err)
	}
	if dupCount > 0 {
		return web.Invalid("target_document_id", "Relasi dokumen dengan tujuan dan jenis relasi yang sama sudah ada.")
	}

	now := time.Now()
	userID := currentUserID(r)
	label := models.DocumentRelationTypeLabel(relType)
	targetTitle := target.Title
	rel := models.DocumentRelation{
		SourceDocumentID: doc.ID,
		TargetDocumentID: &target.ID,
		RelationType:     relType,
		TargetTitle:      &targetTitle,
		RelationStatus:   &label,
		ContextDetail:    optStr(form.ContextDetail),
		IsIntegrated:     true,
		CreatedBy:        userID,
		UpdatedBy:        userID,
		CreatedAt:        &now,
		UpdatedAt:        &now,
	}
	if err := model.Create(ctx, &rel); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Relasi dokumen ditambahkan.")
	return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
}

func UpdateRelation(r *web.Request) *web.Response {
	return HandleUpdateRelation(r, "/admin/documents/%d/edit", nil)
}

func HandleUpdateRelation(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	relID, err := strconv.ParseInt(r.PathValue("relationId"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	ctx := r.Context()
	rel, err := model.Find[models.DocumentRelation](ctx, relID)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if !relationBelongsToDocument(rel, doc.ID) {
		return web.Abort(http.StatusNotFound)
	}
	if rel.SourceDocumentID != doc.ID {
		return web.Invalid("relation_type", "Relasi masuk hanya dapat diedit dari dokumen sumber.")
	}
	if !models.IsValidDocumentRelationType(rel.RelationType) {
		return web.Invalid("relation_type", "Relasi lama tidak dapat diedit.")
	}

	var form relationForm
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	relType := strings.TrimSpace(form.RelationType)
	if !models.IsValidDocumentRelationType(relType) {
		return web.Invalid("relation_type", "Jenis relasi tidak valid.")
	}
	if form.TargetDocumentID <= 0 {
		return web.Invalid("target_document_id", "Dokumen tujuan wajib dipilih.")
	}
	if form.TargetDocumentID == doc.ID {
		return web.Invalid("target_document_id", "Dokumen tidak dapat berelasi dengan dirinya sendiri.")
	}

	target, err := model.Find[models.Document](ctx, form.TargetDocumentID)
	if err != nil {
		return web.Invalid("target_document_id", "Dokumen tujuan tidak ditemukan.")
	}

	type countRow struct {
		Total int64 `db:"total"`
	}
	dup, err := db.SelectOne[countRow](ctx, `
		SELECT COUNT(*) AS total
		FROM document_relations
		WHERE source_document_id = ? AND target_document_id = ? AND relation_type = ? AND id <> ?
	`, doc.ID, target.ID, relType, rel.ID)
	if err != nil {
		return web.Fail(err)
	}
	if dup.Total > 0 {
		return web.Invalid("target_document_id", "Relasi dokumen dengan tujuan dan jenis relasi yang sama sudah ada.")
	}

	now := time.Now()
	label := models.DocumentRelationTypeLabel(relType)
	targetTitle := target.Title
	rel.RelationType = relType
	rel.TargetDocumentID = &target.ID
	rel.TargetTitle = &targetTitle
	rel.RelationStatus = &label
	rel.ContextDetail = optStr(form.ContextDetail)
	rel.UpdatedBy = currentUserID(r)
	rel.UpdatedAt = &now
	if err := model.Save(ctx, &rel); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Relasi dokumen diperbarui.")
	return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
}

func DestroyRelation(r *web.Request) *web.Response {
	return HandleDestroyRelation(r, "/admin/documents/%d/edit", nil)
}

func HandleDestroyRelation(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response {
	doc, abort := findGuardedDocument(r, guard)
	if abort != nil {
		return abort
	}
	relID, err := strconv.ParseInt(r.PathValue("relationId"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	ctx := r.Context()
	rel, err := model.Find[models.DocumentRelation](ctx, relID)
	if err != nil || !relationBelongsToDocument(rel, doc.ID) {
		return web.Abort(http.StatusNotFound)
	}
	if err := model.Delete(ctx, &rel); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Relasi dokumen dihapus.")
	return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
}

func BulkDestroyRelations(r *web.Request) *web.Response {
	return HandleBulkDestroyRelations(r, "/admin/documents/%d/edit", nil)
}

func HandleBulkDestroyRelations(r *web.Request, redirectPattern string, guard TypeGuard) *web.Response {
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
	args := make([]any, 0, len(form.IDs)+2)
	args = append(args, doc.ID, doc.ID)
	for _, id := range form.IDs {
		if id > 0 {
			placeholders = append(placeholders, "?")
			args = append(args, id)
		}
	}
	if len(placeholders) > 0 {
		query := fmt.Sprintf(
			`DELETE FROM document_relations WHERE (source_document_id = ? OR target_document_id = ?) AND id IN (%s)`,
			strings.Join(placeholders, ", "),
		)
		if _, err := db.Exec(r.Context(), query, args...); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", "Relasi dokumen terpilih dihapus.")
	}

	return web.Redirect(fmt.Sprintf(redirectPattern, doc.ID))
}

func relationBelongsToDocument(rel models.DocumentRelation, docID int64) bool {
	if rel.SourceDocumentID == docID {
		return true
	}
	return rel.TargetDocumentID != nil && *rel.TargetDocumentID == docID
}
