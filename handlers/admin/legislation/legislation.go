package legislation

import (
	"context"
	"math"
	"net/http"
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
	legsvc "app/services/legislation"
	"app/services/slug"
)

type DraftForm struct {
	Title       string `json:"title"`
	Year        string `json:"year"`
	Summary     string `json:"summary"`
	IsPublished bool   `json:"is_published"`
}

func (f *DraftForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(500)),
	)
}

type AdminFilters struct {
	Q       string `json:"q"`
	TypeID  int64  `json:"type_id"`
	Year    string `json:"year"`
	Status  string `json:"status"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

type DocumentRow struct {
	ID                int64   `json:"id"`
	DocumentTypeCode  int16   `json:"document_type_code"`
	DocumentTypeID    *int64  `json:"document_type_id"`
	DocumentTypeName  *string `json:"document_type_name"`
	Title             string  `json:"title"`
	Slug              *string `json:"slug"`
	PublicationYear   *string `json:"publication_year"`
	AcquisitionSource *string `json:"acquisition_source"`
	Subjects          *string `json:"subjects"`
	IsPublished       bool    `json:"is_published"`
	ViewCount         int32   `json:"view_count"`
	DownloadCount     int32   `json:"download_count"`
}

type DocumentPage struct {
	Data        []DocumentRow `json:"data"`
	CurrentPage int           `json:"current_page"`
	LastPage    int           `json:"last_page"`
	PerPage     int           `json:"per_page"`
	From        int           `json:"from"`
	To          int           `json:"to"`
	Total       int64         `json:"total"`
}

type statusCount struct {
	IsPublished bool  `json:"is_published"`
	Count       int64 `json:"count"`
}

func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	filters := AdminFilters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	filters.Q = strings.TrimSpace(filters.Q)
	filters.Year = strings.TrimSpace(filters.Year)
	filters.Status = strings.TrimSpace(filters.Status)

	perPage := 20
	if filters.PerPage >= 5 && filters.PerPage <= 100 {
		perPage = filters.PerPage
	}
	filters.PerPage = perPage
	page := max(1, filters.Page)

	cluster, err := legsvc.LoadCluster(ctx, false)
	if err != nil {
		return web.Fail(err)
	}

	activeType := cluster.FindByID(filters.TypeID)
	selectedTypeIDs := cluster.SelectedTypeIDs(activeType)

	docPage := DocumentPage{
		Data:        []DocumentRow{},
		CurrentPage: 1,
		LastPage:    1,
		PerPage:     perPage,
	}
	var draftCount, publishedCount int64

	if len(selectedTypeIDs) > 0 {
		draftCount, publishedCount, err = loadStatusCounts(ctx, selectedTypeIDs)
		if err != nil {
			return web.Fail(err)
		}

		docPage, err = queryClusteredDocuments(ctx, selectedTypeIDs, filters, page, perPage)
		if err != nil {
			return web.Fail(err)
		}
	}

	drafts, err := model.Query[models.DraftRegulation]().OrderByDesc("id").Limit(50).Get(ctx)
	if err != nil {
		return web.Fail(err)
	}
	requests, _ := model.Query[models.DraftRequest]().OrderByDesc("id").Limit(20).Get(ctx)

	return inertia.Render("admin/legislation/Index", inertia.Props{
		"documents":       docPage,
		"clustered_types": cluster.Types,
		"active_type":     activeType,
		"filters":         filters,
		"draft_count":     draftCount,
		"published_count": publishedCount,
		"drafts":          drafts,
		"requests":        requests,
	})
}

func Store(r *web.Request) *web.Response {
	in, err := r.Validate[DraftForm]()
	if err != nil {
		return web.Fail(err)
	}
	ctx := r.Context()
	now := time.Now()
	draft := models.DraftRegulation{
		Title:       strings.TrimSpace(in.Title),
		IsPublished: in.IsPublished,
		CreatedAt:   &now,
		UpdatedAt:   &now,
	}
	if y := strings.TrimSpace(in.Year); y != "" {
		draft.Year = &y
	}
	if s := strings.TrimSpace(in.Summary); s != "" {
		draft.Summary = &s
	}
	if err := model.Create(ctx, &draft); err != nil {
		return web.Fail(err)
	}
	uniqueSlug, err := slug.EnsureUnique(ctx, "draft_regulations", slug.Build(draft.Title, "", "", in.Year, slug.DefaultMaxLen), draft.ID)
	if err == nil {
		draft.Slug = &uniqueSlug
		_ = model.Save(ctx, &draft)
	}
	return web.Redirect("/admin/legislation")
}

func Destroy(r *web.Request) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	draft, err := model.Find[models.DraftRegulation](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := model.Delete(ctx, &draft); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/legislation")
}

func loadStatusCounts(ctx context.Context, typeIDs []int64) (draftCount int64, publishedCount int64, err error) {
	placeholders, args := inClause(typeIDs)
	rows, err := db.Select[statusCount](ctx, `
		SELECT is_published, COUNT(*) AS count
		FROM documents
		WHERE document_type_id IN (`+placeholders+`)
		GROUP BY is_published
	`, args...)
	if err != nil {
		return 0, 0, err
	}
	for _, row := range rows {
		if row.IsPublished {
			publishedCount = row.Count
		} else {
			draftCount = row.Count
		}
	}
	return draftCount, publishedCount, nil
}

func queryClusteredDocuments(ctx context.Context, typeIDs []int64, filters AdminFilters, page, perPage int) (DocumentPage, error) {
	placeholders, args := inClause(typeIDs)
	where := []string{"d.document_type_id IN (" + placeholders + ")"}

	if filters.Year != "" {
		where = append(where, "d.publication_year = ?")
		args = append(args, filters.Year)
	}
	switch filters.Status {
	case "published":
		where = append(where, "d.is_published = true")
	case "draft":
		where = append(where, "d.is_published = false")
	}
	if filters.Q != "" {
		like := "%" + filters.Q + "%"
		where = append(where, `(
			d.title ILIKE ?
			OR d.teu ILIKE ?
			OR dp.acquisition_source ILIKE ?
			OR EXISTS (
				SELECT 1 FROM document_subjects ds
				WHERE ds.document_id = d.id AND ds.subject ILIKE ?
			)
		)`)
		args = append(args, like, like, like, like)
	}

	fromSQL := `
		FROM documents d
		LEFT JOIN document_types dt ON dt.id = d.document_type_id
		LEFT JOIN document_publications dp ON dp.document_id = d.id
	`
	whereSQL := "WHERE " + strings.Join(where, " AND ")

	total, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) "+fromSQL+whereSQL, args...)
	if err != nil {
		return DocumentPage{}, err
	}

	lastPage := max(1, int(math.Ceil(float64(total)/float64(perPage))))
	if page > lastPage {
		page = lastPage
	}
	offset := (page - 1) * perPage

	selectArgs := append(append([]any{}, args...), perPage, offset)
	rows, err := db.Select[DocumentRow](ctx, `
		SELECT
			d.id,
			d.document_type_code,
			d.document_type_id,
			dt.name AS document_type_name,
			d.title,
			d.slug,
			d.publication_year,
			dp.acquisition_source,
			(
				SELECT string_agg(ds.subject, ', ' ORDER BY ds.id)
				FROM document_subjects ds
				WHERE ds.document_id = d.id
			) AS subjects,
			d.is_published,
			d.view_count,
			d.download_count
	`+fromSQL+whereSQL+`
		ORDER BY d.is_published ASC, d.publication_year DESC NULLS LAST, d.id DESC
		LIMIT ? OFFSET ?
	`, selectArgs...)
	if err != nil {
		return DocumentPage{}, err
	}

	from := 0
	to := 0
	if total > 0 && len(rows) > 0 {
		from = offset + 1
		to = offset + len(rows)
	}

	return DocumentPage{
		Data:        rows,
		CurrentPage: page,
		LastPage:    lastPage,
		PerPage:     perPage,
		From:        from,
		To:          to,
		Total:       total,
	}, nil
}

func inClause(ids []int64) (string, []any) {
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	return strings.Join(placeholders, ", "), args
}
