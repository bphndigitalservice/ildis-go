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

	return inertia.Render("admin/documents/Index", inertia.Props{
		"documents":       documents,
		"filters":         filters,
		"draft_count":     draftCount,
		"published_count": publishedCount,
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
