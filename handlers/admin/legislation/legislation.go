package legislation

import (
	"context"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	admindocs "app/handlers/admin/documents"
	"app/models"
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

type ClusteredType struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Count int64  `json:"count"`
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

type typeDocCount struct {
	DocumentTypeID int64 `json:"document_type_id"`
	Count          int64 `json:"count"`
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
	page := filters.Page
	if page < 1 {
		page = 1
	}

	clusteredTypes, descendantsByType, allTypeIDs, err := loadClusteredTypes(ctx)
	if err != nil {
		return web.Fail(err)
	}

	var activeType *ClusteredType
	if filters.TypeID > 0 {
		for i := range clusteredTypes {
			if clusteredTypes[i].ID == filters.TypeID {
				activeType = &clusteredTypes[i]
				break
			}
		}
	}

	selectedTypeIDs := allTypeIDs
	if activeType != nil {
		selectedTypeIDs = descendantsByType[activeType.ID]
	}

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
		"clustered_types": clusteredTypes,
		"active_type":     activeType,
		"filters":         filters,
		"draft_count":     draftCount,
		"published_count": publishedCount,
		"drafts":          drafts,
		"requests":        requests,
	})
}

type typeQuery struct {
	TypeID int64 `json:"type_id"`
}

func CreateDocument(r *web.Request) *web.Response {
	q := typeQuery{}
	_ = r.QueryInto(&q)

	defaultCode := models.DocumentTypeMonograph
	backHref := "/admin/legislation"
	submitURL := "/admin/legislation/documents"
	createTitle := "Tambah Dokumen Pembentukan PUU"
	var defaultTypeID int64

	if q.TypeID > 0 {
		if dt, err := model.Find[models.DocumentType](r.Context(), q.TypeID); err == nil {
			defaultTypeID = dt.ID
			defaultCode = resolveRootDocumentTypeCode(r.Context(), dt)
			backHref = "/admin/legislation?type_id=" + strconv.FormatInt(dt.ID, 10)
			submitURL = "/admin/legislation/documents?type_id=" + strconv.FormatInt(dt.ID, 10)
			if name := strings.TrimSpace(dt.Name); name != "" {
				createTitle = "Tambah " + name
			}
		}
	}

	return admindocs.RenderCreate(r, admindocs.FormContext{
		BackHref:              backHref,
		BackLabel:             "Dokumen Pembentukan PUU",
		SubmitURL:             submitURL,
		AttachmentsBaseURL:    "/admin/legislation/documents",
		CreateTitle:           createTitle,
		DefaultTypeCode:       defaultCode,
		DefaultDocumentTypeID: defaultTypeID,
	})
}

func StoreDocument(r *web.Request) *web.Response {
	q := typeQuery{}
	_ = r.QueryInto(&q)
	redirectTo := "/admin/legislation"
	if q.TypeID > 0 {
		redirectTo = "/admin/legislation?type_id=" + strconv.FormatInt(q.TypeID, 10)
	}
	return admindocs.HandleStore(r, redirectTo)
}

func EditDocument(r *web.Request) *web.Response {
	q := typeQuery{}
	_ = r.QueryInto(&q)
	backHref := "/admin/legislation"
	if q.TypeID > 0 {
		backHref = "/admin/legislation?type_id=" + strconv.FormatInt(q.TypeID, 10)
	}
	return admindocs.RenderEdit(r, admindocs.FormContext{
		BackHref:           backHref,
		BackLabel:          "Dokumen Pembentukan PUU",
		SubmitURL:          "/admin/legislation/documents",
		AttachmentsBaseURL: "/admin/legislation/documents",
		CreateTitle:        "Tambah Dokumen Pembentukan PUU",
		DefaultTypeCode:    models.DocumentTypeMonograph,
	})
}

func UpdateDocument(r *web.Request) *web.Response {
	return admindocs.HandleUpdate(r, "/admin/legislation/documents/%d/edit")
}

func StoreDocumentAttachment(r *web.Request) *web.Response {
	return admindocs.HandleStoreAttachment(r, "/admin/legislation/documents/%d/edit")
}

func DestroyDocumentAttachment(r *web.Request) *web.Response {
	return admindocs.HandleDestroyAttachment(r, "/admin/legislation/documents/%d/edit")
}

func resolveRootDocumentTypeCode(ctx context.Context, dt models.DocumentType) int16 {
	curr := dt
	for range 8 {
		if curr.ParentID == nil {
			break
		}
		parent, err := model.Find[models.DocumentType](ctx, *curr.ParentID)
		if err != nil {
			break
		}
		curr = parent
	}
	if code, err := strconv.Atoi(strings.TrimSpace(curr.Code)); err == nil && code >= 1 && code <= 4 {
		return int16(code)
	}
	if curr.ID >= 1 && curr.ID <= 4 {
		return int16(curr.ID)
	}
	return models.DocumentTypeMonograph
}

func TogglePublish(r *web.Request) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	now := time.Now()
	doc.IsPublished = !doc.IsPublished
	doc.UpdatedAt = &now
	if err := model.Save(ctx, &doc); err != nil {
		return web.Fail(err)
	}

	if doc.IsPublished {
		inertia.Flash(r, "toast", "Dokumen berhasil diverifikasi dan dipublikasikan")
	} else {
		inertia.Flash(r, "toast", "Verifikasi dokumen dibatalkan (Draft)")
	}
	return redirectBack(r)
}

func DestroyDocument(r *web.Request) *web.Response {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	doc, err := model.Find[models.Document](ctx, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := model.Delete(ctx, &doc); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Dokumen pembentukan PUU berhasil dihapus")
	return redirectBack(r)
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

func redirectBack(r *web.Request) *web.Response {
	if ref := strings.TrimSpace(r.Header.Get("Referer")); ref != "" {
		return web.Redirect(ref)
	}
	return web.Redirect("/admin/legislation")
}

func loadClusteredTypes(ctx context.Context) ([]ClusteredType, map[int64][]int64, []int64, error) {
	allTypes, err := model.Query[models.DocumentType]().OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}

	childrenByParent := make(map[int64][]int64, len(allTypes))
	var groupRoots []models.DocumentType
	for _, dt := range allTypes {
		if dt.ParentID != nil {
			childrenByParent[*dt.ParentID] = append(childrenByParent[*dt.ParentID], dt.ID)
		}
		if dt.DocumentGroupLabel != nil && *dt.DocumentGroupLabel == models.DocumentGroupLegislationFormation {
			groupRoots = append(groupRoots, dt)
		}
	}

	countRows, err := db.Select[typeDocCount](ctx, `
		SELECT document_type_id, COUNT(*) AS count
		FROM documents
		WHERE document_type_id IS NOT NULL
		GROUP BY document_type_id
	`)
	if err != nil {
		return nil, nil, nil, err
	}
	countsByID := make(map[int64]int64, len(countRows))
	for _, row := range countRows {
		countsByID[row.DocumentTypeID] = row.Count
	}

	clustered := make([]ClusteredType, 0, len(groupRoots))
	descendantsByType := make(map[int64][]int64, len(groupRoots))
	allIDSet := make(map[int64]struct{})

	for _, root := range groupRoots {
		descIDs := collectDescendants(root.ID, childrenByParent)
		descendantsByType[root.ID] = descIDs

		var count int64
		for _, id := range descIDs {
			count += countsByID[id]
			allIDSet[id] = struct{}{}
		}

		slugVal := strconv.FormatInt(root.ID, 10)
		if root.Slug != nil && strings.TrimSpace(*root.Slug) != "" {
			slugVal = strings.TrimSpace(*root.Slug)
		}

		clustered = append(clustered, ClusteredType{
			ID:    root.ID,
			Name:  root.Name,
			Slug:  slugVal,
			Count: count,
		})
	}

	allTypeIDs := make([]int64, 0, len(allIDSet))
	for id := range allIDSet {
		allTypeIDs = append(allTypeIDs, id)
	}
	slices.Sort(allTypeIDs)

	return clustered, descendantsByType, allTypeIDs, nil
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

func collectDescendants(rootID int64, childrenByParent map[int64][]int64) []int64 {
	visited := map[int64]bool{rootID: true}
	queue := []int64{rootID}
	out := []int64{rootID}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, childID := range childrenByParent[curr] {
			if !visited[childID] {
				visited[childID] = true
				queue = append(queue, childID)
				out = append(out, childID)
			}
		}
	}

	return out
}
