package search

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
)

type Filter struct {
	Query            string
	DocumentTypeCode int16
	DocumentTypeID   int64
	DocumentTypeIDs  []int64
	Year             string
	Number           string
	LegalFieldID     int64
	LegalStatusID    int64
	Subject          string
	Author           string
	PublishedOnly    bool
	Page             int
	PerPage          int
}

type DocumentHit struct {
	ID               int64   `json:"id"`
	DocumentTypeCode int16   `json:"document_type_code"`
	DocumentTypeID   *int64  `json:"document_type_id"`
	DocumentTypeName *string `json:"document_type_name"`
	Title            string  `json:"title"`
	Slug             *string `json:"slug"`
	PublicationYear  *string `json:"publication_year"`
	RegulationNumber *string `json:"regulation_number"`
	LegalStatusName  *string `json:"legal_status_name"`
	IsPublished      bool    `json:"is_published"`
	ViewCount        int32   `json:"view_count"`
	DownloadCount    int32   `json:"download_count"`
}

type Result struct {
	Items   []DocumentHit `json:"items"`
	Total   int64         `json:"total"`
	Page    int           `json:"page"`
	PerPage int           `json:"per_page"`
}

const rebuildSingleSQL = `
UPDATE documents d
SET search_vector =
	setweight(to_tsvector('simple', coalesce(unaccent(d.title), '')), 'A') ||
	setweight(to_tsvector('simple', coalesce(unaccent(d.teu), '')), 'B') ||
	setweight(to_tsvector('simple', coalesce(unaccent(
		(SELECT dr.regulation_number FROM document_regulations dr WHERE dr.document_id = d.id)
	), '')), 'A') ||
	setweight(to_tsvector('simple', coalesce(unaccent(
		(SELECT string_agg(ds.subject, ' ') FROM document_subjects ds WHERE ds.document_id = d.id)
	), '')), 'B') ||
	setweight(to_tsvector('simple', coalesce(unaccent(d.abstract), '')), 'C') ||
	setweight(to_tsvector('simple', coalesce(unaccent(
		(SELECT string_agg(
			coalesce(da.title, '') || ' ' || coalesce(da.body_1, '') || ' ' || coalesce(da.body_2, '') || ' ' || coalesce(da.body_3, ''),
			' '
		) FROM document_abstracts da WHERE da.document_id = d.id)
	), '')), 'C')
WHERE d.id = ?
`

func RebuildDocumentVector(ctx context.Context, documentID int64) error {
	if _, err := db.Exec(ctx, rebuildSingleSQL, documentID); err != nil {
		return fmt.Errorf("search: rebuild vector for document %d: %w", documentID, err)
	}

	return nil
}

func RebuildAllVectors(ctx context.Context) error {
	sql := strings.Replace(rebuildSingleSQL, "WHERE d.id = ?", "", 1)
	if _, err := db.Exec(ctx, sql); err != nil {
		return fmt.Errorf("search: rebuild all vectors: %w", err)
	}

	return nil
}

func QueryDocuments(ctx context.Context, filter Filter) (Result, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	var where []string
	var args []any

	if filter.PublishedOnly {
		where = append(where, "d.is_published = true AND d.is_hidden = false")
	}
	if filter.DocumentTypeCode > 0 {
		where = append(where, "d.document_type_code = ?")
		args = append(args, filter.DocumentTypeCode)
	}
	if filter.DocumentTypeID > 0 {
		where = append(where, "(d.document_type_id = ? OR dt.parent_id = ?)")
		args = append(args, filter.DocumentTypeID, filter.DocumentTypeID)
	}
	if len(filter.DocumentTypeIDs) > 0 {
		placeholders := make([]string, len(filter.DocumentTypeIDs))
		for i, id := range filter.DocumentTypeIDs {
			placeholders[i] = "?"
			args = append(args, id)
		}
		where = append(where, "d.document_type_id IN ("+strings.Join(placeholders, ", ")+")")
	}
	if year := strings.TrimSpace(filter.Year); year != "" {
		where = append(where, "d.publication_year = ?")
		args = append(args, year)
	}
	if number := strings.TrimSpace(filter.Number); number != "" {
		where = append(where, "dr.regulation_number ILIKE ?")
		args = append(args, "%"+number+"%")
	}
	if filter.LegalFieldID > 0 {
		where = append(where, "d.legal_field_id = ?")
		args = append(args, filter.LegalFieldID)
	}
	if filter.LegalStatusID > 0 {
		where = append(where, "d.legal_status_id = ?")
		args = append(args, filter.LegalStatusID)
	}
	if subj := strings.TrimSpace(filter.Subject); subj != "" {
		where = append(where, "EXISTS (SELECT 1 FROM document_subjects ds WHERE ds.document_id = d.id AND ds.subject ILIKE ?)")
		args = append(args, "%"+subj+"%")
	}
	if author := strings.TrimSpace(filter.Author); author != "" {
		like := "%" + author + "%"
		where = append(where, `(
			d.teu ILIKE ?
			OR EXISTS (
				SELECT 1
				FROM document_authors da
				JOIN authors a ON a.id = da.author_id
				WHERE da.document_id = d.id AND a.name ILIKE ?
			)
		)`)
		args = append(args, like, like)
	}

	q := strings.TrimSpace(filter.Query)
	if q != "" {
		where = append(where, `(
			d.search_vector @@ plainto_tsquery('simple', unaccent(?))
			OR d.title ILIKE ?
			OR dr.regulation_number ILIKE ?
		)`)
		like := "%" + q + "%"
		args = append(args, q, like, like)
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}

	fromSQL := `
		FROM documents d
		LEFT JOIN document_regulations dr ON dr.document_id = d.id
		LEFT JOIN document_types dt ON dt.id = d.document_type_id
		LEFT JOIN legal_statuses ls ON ls.id = d.legal_status_id
	`

	total, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) "+fromSQL+whereSQL, args...)
	if err != nil {
		return Result{}, fmt.Errorf("search: count documents: %w", err)
	}

	orderSQL := "ORDER BY d.publication_year DESC NULLS LAST, d.id DESC"
	selectArgs := append([]any{}, args...)
	if q != "" {
		orderSQL = "ORDER BY ts_rank(coalesce(d.search_vector, ''::tsvector), plainto_tsquery('simple', unaccent(?))) DESC, d.publication_year DESC NULLS LAST, d.id DESC"
		selectArgs = append(selectArgs, q)
	}
	selectArgs = append(selectArgs, perPage, (page-1)*perPage)

	items, err := db.Select[DocumentHit](ctx, `
		SELECT
			d.id,
			d.document_type_code,
			d.document_type_id,
			dt.name AS document_type_name,
			d.title,
			d.slug,
			d.publication_year,
			dr.regulation_number,
			ls.name AS legal_status_name,
			d.is_published,
			d.view_count,
			d.download_count
	`+fromSQL+whereSQL+" "+orderSQL+" LIMIT ? OFFSET ?", selectArgs...)
	if err != nil {
		return Result{}, fmt.Errorf("search: query documents: %w", err)
	}

	return Result{
		Items:   items,
		Total:   total,
		Page:    page,
		PerPage: perPage,
	}, nil
}
