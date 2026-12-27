package legislation

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/search"
)

type ClusteredType struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Count int64  `json:"count"`
}

type FilterQuery struct {
	Q      string `json:"q"`
	Type   string `json:"type"`
	TypeID int64  `json:"type_id"`
	Year   string `json:"year"`
	Page   int    `json:"page"`
}

type typeDocCount struct {
	DocumentTypeID int64 `json:"document_type_id"`
	Count          int64 `json:"count"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[FilterQuery]()
	if err != nil {
		return web.Fail(err)
	}
	q.Q = strings.TrimSpace(q.Q)
	q.Type = strings.TrimSpace(q.Type)
	q.Year = strings.TrimSpace(q.Year)

	clusteredTypes, descendantsByType, allTypeIDs, totalClusterCount, err := loadClusteredTypes(r)
	if err != nil {
		return web.Fail(err)
	}

	var activeType *ClusteredType
	for i := range clusteredTypes {
		ct := &clusteredTypes[i]
		if (q.Type != "" && ct.Slug == q.Type) || (q.Type == "" && q.TypeID > 0 && ct.ID == q.TypeID) {
			activeType = ct
			q.Type = ct.Slug
			q.TypeID = ct.ID
			break
		}
	}

	selectedTypeIDs := allTypeIDs
	if activeType != nil {
		selectedTypeIDs = descendantsByType[activeType.ID]
	}

	res := search.Result{
		Items:   []search.DocumentHit{},
		Total:   0,
		Page:    1,
		PerPage: 20,
	}
	if len(selectedTypeIDs) > 0 {
		res, err = search.QueryDocuments(r, search.Filter{
			Query:           q.Q,
			DocumentTypeIDs: selectedTypeIDs,
			Year:            q.Year,
			PublishedOnly:   true,
			Page:            q.Page,
			PerPage:         20,
		})
		if err != nil {
			return web.Fail(err)
		}
	}

	draftQuery := model.Query[models.DraftRegulation]().WhereEq("is_published", true)
	if activeType != nil {
		draftQuery = draftQuery.WhereEq("document_type_id", activeType.ID)
	}
	if q.Year != "" {
		draftQuery = draftQuery.WhereEq("year", q.Year)
	}
	if q.Q != "" {
		draftQuery = draftQuery.WhereContains("title", q.Q)
	}
	drafts, err := draftQuery.OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("public/LegislationIndex", inertia.Props{
		"clusteredTypes":    clusteredTypes,
		"totalClusterCount": totalClusterCount,
		"activeType":        activeType,
		"filters":           q,
		"result":            res,
		"drafts":            drafts,
	})
}

func Show(r *web.Request) *web.Response {
	slugParam := r.PathValue("slug")
	draft, err := model.Query[models.DraftRegulation]().
		WhereEq("is_published", true).
		WhereEq("slug", slugParam).
		First(r)
	if err != nil {
		if id, parseErr := strconv.ParseInt(slugParam, 10, 64); parseErr == nil {
			draft, err = model.Query[models.DraftRegulation]().
				WhereEq("is_published", true).
				WhereEq("id", id).
				First(r)
		}
		if err != nil {
			if docType, typeErr := model.Query[models.DocumentType]().
				WhereEq("document_group_label", models.DocumentGroupLegislationFormation).
				WhereEq("slug", slugParam).
				First(r); typeErr == nil && docType.Slug != nil && *docType.Slug != "" {
				return web.Redirect("/pembentukan-puu?type=" + url.QueryEscape(*docType.Slug))
			}
			return web.Abort(http.StatusNotFound)
		}
	}

	return inertia.Render("public/LegislationShow", inertia.Props{
		"draft": draft,
	})
}

func loadClusteredTypes(ctx context.Context) ([]ClusteredType, map[int64][]int64, []int64, int64, error) {
	allTypes, err := model.Query[models.DocumentType]().OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, nil, nil, 0, err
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
		WHERE is_published = true
		  AND is_hidden = false
		  AND document_type_id IS NOT NULL
		GROUP BY document_type_id
	`)
	if err != nil {
		return nil, nil, nil, 0, err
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
	var totalCount int64
	for id := range allIDSet {
		allTypeIDs = append(allTypeIDs, id)
		totalCount += countsByID[id]
	}
	slices.Sort(allTypeIDs)

	return clustered, descendantsByType, allTypeIDs, totalCount, nil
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
