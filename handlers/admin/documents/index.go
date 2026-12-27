package documents

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type documentIndexFilters struct {
	Q       string `json:"q"`
	Type    string `json:"type"`
	Status  string `json:"status"`
	Year    string `json:"year"`
	Sort    string `json:"sort"`
	PerPage int    `json:"per_page"`
}

type documentIndexRow struct {
	ID               int64   `json:"id"`
	DocumentTypeCode int16   `json:"document_type_code"`
	DocumentTypeName *string `json:"document_type_name"`
	Title            string  `json:"title"`
	Slug             *string `json:"slug"`
	TEU              *string `json:"teu"`
	PublicationYear  *string `json:"publication_year"`
	IsPublished      bool    `json:"is_published"`
	Nomor            *string `json:"nomor"`
	LegalStatus      *string `json:"legal_status"`
	AttachmentCount  int     `json:"attachment_count"`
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
	filters.Year = strings.TrimSpace(filters.Year)
	filters.Sort = strings.TrimSpace(filters.Sort)

	var nomorIDs []int64
	if filters.Q != "" {
		var err error
		nomorIDs, err = documentIDsMatchingNomor(ctx, filters.Q)
		if err != nil {
			return web.Fail(err)
		}
	}

	perPage := 20
	if filters.PerPage >= 5 && filters.PerPage <= 100 {
		perPage = filters.PerPage
	}

	query := applyDocumentIndexSort(documentIndexQuery(filters, nomorIDs, true), filters.Sort)
	page, err := query.Paginate(r, r.Page(perPage))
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

	draftCount, err := documentIndexQuery(filters, nomorIDs, false).WhereEq("is_published", false).Count(ctx)
	if err != nil {
		return web.Fail(err)
	}
	publishedCount, err := documentIndexQuery(filters, nomorIDs, false).WhereEq("is_published", true).Count(ctx)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/documents/Index", inertia.Props{
		"documents":       documents,
		"filters":         filters,
		"draft_count":     draftCount,
		"published_count": publishedCount,
	})
}

func documentIndexQuery(filters documentIndexFilters, nomorIDs []int64, applyStatus bool) *model.Builder[models.Document] {
	query := model.Query[models.Document]()
	if filters.Q != "" {
		q := filters.Q
		query = query.WhereGroup(func(b *model.Builder[models.Document]) *model.Builder[models.Document] {
			group := b.WhereContains("title", q).OrWhereLike("teu", "%"+q+"%", false)
			if len(nomorIDs) == 0 {
				return group
			}
			placeholders, args := sqlInPlaceholders(nomorIDs)
			return group.OrWhereRaw("id IN ("+placeholders+")", args...)
		})
	}
	if filters.Type != "" {
		if n, err := strconv.Atoi(filters.Type); err == nil {
			query = query.WhereEq("document_type_code", n)
		}
	}
	if filters.Year != "" {
		query = query.WhereEq("publication_year", filters.Year)
	}
	if applyStatus {
		switch filters.Status {
		case "draft":
			query = query.WhereEq("is_published", false)
		case "published":
			query = query.WhereEq("is_published", true)
		}
	}
	return query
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

	regByDoc, err := loadRegulationsByDoc(ctx, ids)
	if err != nil {
		return nil, err
	}
	pubByDoc, err := loadPublicationsByDoc(ctx, ids)
	if err != nil {
		return nil, err
	}
	typeNameByID, err := loadDocumentTypeNames(ctx, uniqueDocInt64s(docs, func(d models.Document) *int64 { return d.DocumentTypeID }))
	if err != nil {
		return nil, err
	}
	statusNameByID, err := loadLegalStatusNames(ctx, uniqueDocInt64s(docs, func(d models.Document) *int64 { return d.LegalStatusID }))
	if err != nil {
		return nil, err
	}
	attCountByDoc, err := loadAttachmentCounts(ctx, ids)
	if err != nil {
		return nil, err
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
			AttachmentCount:  attCountByDoc[doc.ID],
		}
		if doc.DocumentTypeID != nil {
			if name, ok := typeNameByID[*doc.DocumentTypeID]; ok {
				row.DocumentTypeName = &name
			}
		}
		if doc.LegalStatusID != nil {
			if name, ok := statusNameByID[*doc.LegalStatusID]; ok {
				row.LegalStatus = &name
			}
		}
		if reg, ok := regByDoc[doc.ID]; ok {
			if reg.RegulationNumber != nil && *reg.RegulationNumber != "" {
				row.Nomor = reg.RegulationNumber
			}
			if row.LegalStatus == nil && reg.LastStatus != nil {
				if s := strings.TrimSpace(*reg.LastStatus); s != "" {
					row.LegalStatus = &s
				}
			}
		}
		if row.Nomor == nil {
			if pub, ok := pubByDoc[doc.ID]; ok && pub.CallNumber != nil && *pub.CallNumber != "" {
				row.Nomor = pub.CallNumber
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func loadRegulationsByDoc(ctx context.Context, ids []int64) (map[int64]models.DocumentRegulation, error) {
	regs, err := db.Table("document_regulations").WhereIn("document_id", ids).Get[models.DocumentRegulation](ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]models.DocumentRegulation, len(regs))
	for _, reg := range regs {
		out[reg.DocumentID] = reg
	}
	return out, nil
}

func loadPublicationsByDoc(ctx context.Context, ids []int64) (map[int64]models.DocumentPublication, error) {
	pubs, err := db.Table("document_publications").WhereIn("document_id", ids).Get[models.DocumentPublication](ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]models.DocumentPublication, len(pubs))
	for _, pub := range pubs {
		out[pub.DocumentID] = pub
	}
	return out, nil
}

func loadDocumentTypeNames(ctx context.Context, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	types, err := db.Table("document_types").WhereIn("id", ids).Get[models.DocumentType](ctx)
	if err != nil {
		return nil, err
	}
	for _, dt := range types {
		if name := strings.TrimSpace(dt.Name); name != "" {
			out[dt.ID] = name
		}
	}
	return out, nil
}

func loadLegalStatusNames(ctx context.Context, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	statuses, err := db.Table("legal_statuses").WhereIn("id", ids).Get[models.LegalStatus](ctx)
	if err != nil {
		return nil, err
	}
	for _, st := range statuses {
		if name := strings.TrimSpace(st.Name); name != "" {
			out[st.ID] = name
		}
	}
	return out, nil
}

type docAttachmentCount struct {
	DocumentID int64 `db:"document_id"`
	Count      int   `db:"count"`
}

func loadAttachmentCounts(ctx context.Context, ids []int64) (map[int64]int, error) {
	placeholders, args := sqlInPlaceholders(ids)
	counts, err := db.Select[docAttachmentCount](
		ctx,
		"SELECT document_id, COUNT(*) AS count FROM document_attachments WHERE document_id IN ("+placeholders+") GROUP BY document_id",
		args...,
	)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]int, len(counts))
	for _, c := range counts {
		out[c.DocumentID] = c.Count
	}
	return out, nil
}

func sqlInPlaceholders(ids []int64) (string, []any) {
	args := make([]any, len(ids))
	placeholders := make([]string, len(ids))
	for i, id := range ids {
		args[i] = id
		placeholders[i] = "?"
	}
	return strings.Join(placeholders, ","), args
}

func applyDocumentIndexSort(query *model.Builder[models.Document], sort string) *model.Builder[models.Document] {
	switch sort {
	case "oldest":
		return query.OrderBy("id")
	case "year_desc":
		return query.OrderByDesc("publication_year").OrderByDesc("id")
	case "title_asc":
		return query.OrderBy("title")
	default:
		return query.OrderByDesc("id")
	}
}

func uniqueDocInt64s(docs []models.Document, pick func(models.Document) *int64) []int64 {
	seen := map[int64]struct{}{}
	var out []int64
	for _, doc := range docs {
		v := pick(doc)
		if v == nil || *v <= 0 {
			continue
		}
		if _, ok := seen[*v]; ok {
			continue
		}
		seen[*v] = struct{}{}
		out = append(out, *v)
	}
	return out
}
