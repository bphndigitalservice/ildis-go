package documenttypes

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type DocumentTypeFilters struct {
	Q        string `json:"q"`
	ParentID string `json:"parent_id"`
	Status   string `json:"status"`
}

type documentTypeItem struct {
	ID               int64    `json:"id"`
	Code             string   `json:"code"`
	ParentID         *int64   `json:"parent_id"`
	ParentName       string   `json:"parent_name"`
	Name             string   `json:"name"`
	Abbreviation     string   `json:"abbreviation"`
	Status           *string  `json:"status"`
	Depth            int      `json:"depth"`
	Path             []string `json:"path"`
	ChildrenCount    int      `json:"children_count"`
	DescendantsCount int      `json:"descendants_count"`
	DocumentsCount   int      `json:"documents_count"`
}

type documentTypeSummary struct {
	Total       int `json:"total"`
	RootCount   int `json:"root_count"`
	SubCount    int `json:"sub_count"`
	Published   int `json:"published"`
	Unpublished int `json:"unpublished"`
}

type parentOption struct {
	ID       int64  `json:"id"`
	ParentID *int64 `json:"parent_id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Depth    int    `json:"depth"`
	Path     string `json:"path"`
}

type typeDocCount struct {
	DocumentTypeID int64 `db:"document_type_id"`
	Count          int   `db:"count"`
}

type legacyTypeQuery struct {
	ID string `json:"id"`
}

func LegacyCreate(r *web.Request) *web.Response {
	return web.Redirect("/admin/document-types/create")
}

func LegacyShow(r *web.Request) *web.Response {
	return redirectLegacyType(r, "")
}

func LegacyEdit(r *web.Request) *web.Response {
	return redirectLegacyType(r, "/edit")
}

func redirectLegacyType(r *web.Request, suffix string) *web.Response {
	q := legacyTypeQuery{}
	if err := r.QueryInto(&q); err != nil {
		return web.Fail(err)
	}
	id := strings.TrimSpace(q.ID)
	if id == "" {
		return web.Redirect("/admin/document-types")
	}
	return web.Redirect("/admin/document-types/" + id + suffix)
}

func Index(r *web.Request) *web.Response {
	ctx := r.Context()
	filters := DocumentTypeFilters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	filters.Q = strings.TrimSpace(filters.Q)
	filters.ParentID = strings.TrimSpace(filters.ParentID)
	filters.Status = strings.TrimSpace(filters.Status)

	all, err := model.Query[models.DocumentType]().OrderBy("name").Get(ctx)
	if err != nil {
		return web.Fail(err)
	}

	docCounts, err := loadDocumentCounts(ctx)
	if err != nil {
		return web.Fail(err)
	}

	items := buildHierarchyItems(all, docCounts)
	summary := buildSummary(items)
	parentOptionsList := buildParentOptions(all, 0)

	return inertia.Render("admin/document-types/Index", inertia.Props{
		"document_types": items,
		"summary":        summary,
		"parent_options": parentOptionsList,
		"filters":        filters,
	})
}

func Create(r *web.Request) *web.Response {
	return web.Abort(http.StatusForbidden)
}

func Store(r *web.Request) *web.Response {
	return web.Abort(http.StatusForbidden)
}

func Show(r *web.Request) *web.Response {
	ctx := r.Context()
	item, resp := findType(r)
	if resp != nil {
		return resp
	}

	all, err := model.Query[models.DocumentType]().OrderBy("name").Get(ctx)
	if err != nil {
		return web.Fail(err)
	}
	docCounts, err := loadDocumentCounts(ctx)
	if err != nil {
		return web.Fail(err)
	}

	byID := make(map[int64]models.DocumentType, len(all))
	for _, dt := range all {
		byID[dt.ID] = dt
	}

	var parent *models.DocumentType
	if item.ParentID != nil {
		if found, ok := byID[*item.ParentID]; ok {
			parent = &found
		}
	}

	ancestors := buildAncestors(byID, item.ParentID)
	allItems := buildHierarchyItems(all, docCounts)
	children := make([]documentTypeItem, 0)
	for _, entry := range allItems {
		if entry.ParentID != nil && *entry.ParentID == item.ID {
			children = append(children, entry)
		}
	}

	createdByName := resolveUserName(ctx, item.CreatedBy)
	updatedByName := resolveUserName(ctx, item.UpdatedBy)

	return inertia.Render("admin/document-types/Show", inertia.Props{
		"document_type":   item,
		"parent":          parent,
		"ancestors":       ancestors,
		"children":        children,
		"children_count":  len(children),
		"documents_count": docCounts[item.ID],
		"created_by_name": createdByName,
		"updated_by_name": updatedByName,
		"parent_options":  buildParentOptions(all, 0),
	})
}

func Edit(r *web.Request) *web.Response {
	return web.Abort(http.StatusForbidden)
}

func Update(r *web.Request) *web.Response {
	return web.Abort(http.StatusForbidden)
}

func Destroy(r *web.Request) *web.Response {
	return web.Abort(http.StatusForbidden)
}

func findType(r *web.Request) (*models.DocumentType, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return nil, web.Abort(http.StatusNotFound)
	}
	item, err := model.Find[models.DocumentType](r.Context(), id)
	if err != nil {
		return nil, web.Abort(http.StatusNotFound)
	}
	return &item, nil
}

func loadDocumentCounts(ctx context.Context) (map[int64]int, error) {
	rows, err := db.Select[typeDocCount](
		ctx,
		"SELECT document_type_id, COUNT(*) AS count FROM documents WHERE document_type_id IS NOT NULL GROUP BY document_type_id",
	)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]int, len(rows))
	for _, row := range rows {
		out[row.DocumentTypeID] = row.Count
	}
	return out, nil
}

func buildHierarchyItems(all []models.DocumentType, docCounts map[int64]int) []documentTypeItem {
	byID := make(map[int64]models.DocumentType, len(all))
	for _, dt := range all {
		byID[dt.ID] = dt
	}

	childrenMap := make(map[int64][]models.DocumentType)
	for _, dt := range all {
		var parentKey int64
		if dt.ParentID != nil && *dt.ParentID > 0 {
			if _, ok := byID[*dt.ParentID]; ok && *dt.ParentID != dt.ID {
				parentKey = *dt.ParentID
			}
		}
		childrenMap[parentKey] = append(childrenMap[parentKey], dt)
	}

	for key := range childrenMap {
		sort.Slice(childrenMap[key], func(i, j int) bool {
			a, b := strings.ToLower(childrenMap[key][i].Name), strings.ToLower(childrenMap[key][j].Name)
			if a != b {
				return a < b
			}
			return childrenMap[key][i].ID < childrenMap[key][j].ID
		})
	}

	descendantCounts := make(map[int64]int, len(all))
	var countDescendants func(id int64, stack map[int64]bool) int
	countDescendants = func(id int64, stack map[int64]bool) int {
		if v, ok := descendantCounts[id]; ok {
			return v
		}
		if stack[id] {
			return 0
		}
		stack[id] = true
		total := 0
		for _, child := range childrenMap[id] {
			total += 1 + countDescendants(child.ID, stack)
		}
		delete(stack, id)
		descendantCounts[id] = total
		return total
	}
	for _, dt := range all {
		countDescendants(dt.ID, make(map[int64]bool))
	}

	out := make([]documentTypeItem, 0, len(all))
	visited := make(map[int64]bool, len(all))

	var walk func(parentID int64, depth int, path []string)
	walk = func(parentID int64, depth int, path []string) {
		for _, dt := range childrenMap[parentID] {
			if visited[dt.ID] {
				continue
			}
			visited[dt.ID] = true

			parentName := ""
			if dt.ParentID != nil {
				if p, ok := byID[*dt.ParentID]; ok {
					parentName = p.Name
				}
			}

			pathCopy := make([]string, len(path))
			copy(pathCopy, path)

			out = append(out, documentTypeItem{
				ID:               dt.ID,
				Code:             dt.Code,
				ParentID:         dt.ParentID,
				ParentName:       parentName,
				Name:             dt.Name,
				Abbreviation:     dt.Abbreviation,
				Status:           dt.Status,
				Depth:            depth,
				Path:             pathCopy,
				ChildrenCount:    len(childrenMap[dt.ID]),
				DescendantsCount: descendantCounts[dt.ID],
				DocumentsCount:   docCounts[dt.ID],
			})

			nextPath := append(pathCopy, dt.Name)
			walk(dt.ID, depth+1, nextPath)
		}
	}

	walk(0, 0, nil)

	for _, dt := range all {
		if visited[dt.ID] {
			continue
		}
		visited[dt.ID] = true
		parentName := ""
		if dt.ParentID != nil {
			if p, ok := byID[*dt.ParentID]; ok {
				parentName = p.Name
			}
		}
		out = append(out, documentTypeItem{
			ID:               dt.ID,
			Code:             dt.Code,
			ParentID:         dt.ParentID,
			ParentName:       parentName,
			Name:             dt.Name,
			Abbreviation:     dt.Abbreviation,
			Status:           dt.Status,
			Depth:            0,
			Path:             nil,
			ChildrenCount:    len(childrenMap[dt.ID]),
			DescendantsCount: descendantCounts[dt.ID],
			DocumentsCount:   docCounts[dt.ID],
		})
	}

	return out
}

func buildSummary(items []documentTypeItem) documentTypeSummary {
	s := documentTypeSummary{Total: len(items)}
	for _, item := range items {
		if item.ParentID == nil {
			s.RootCount++
		} else {
			s.SubCount++
		}
		if isCatalogStatus(item.Status) {
			s.Published++
		} else {
			s.Unpublished++
		}
	}
	return s
}

func isCatalogStatus(status *string) bool {
	if status == nil {
		return false
	}
	return *status == "master" || *status == "Publish"
}

func buildParentOptions(all []models.DocumentType, excludeID int64) []parentOption {
	excluded := make(map[int64]bool)
	if excludeID > 0 {
		childrenByParent := make(map[int64][]int64)
		for _, dt := range all {
			if dt.ParentID != nil && *dt.ParentID > 0 {
				childrenByParent[*dt.ParentID] = append(childrenByParent[*dt.ParentID], dt.ID)
			}
		}
		queue := []int64{excludeID}
		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			if excluded[curr] {
				continue
			}
			excluded[curr] = true
			queue = append(queue, childrenByParent[curr]...)
		}
	}

	ordered := buildHierarchyItems(all, nil)
	out := make([]parentOption, 0, len(ordered))
	for _, item := range ordered {
		if excluded[item.ID] {
			continue
		}
		pathLabel := item.Name
		if len(item.Path) > 0 {
			pathLabel = strings.Join(append(append([]string{}, item.Path...), item.Name), " / ")
		}
		out = append(out, parentOption{
			ID:       item.ID,
			ParentID: item.ParentID,
			Code:     item.Code,
			Name:     item.Name,
			Depth:    item.Depth,
			Path:     pathLabel,
		})
	}
	return out
}

func buildAncestors(byID map[int64]models.DocumentType, parentID *int64) []parentOption {
	chain := make([]parentOption, 0)
	visited := make(map[int64]bool)
	curr := parentID
	for curr != nil && *curr > 0 && !visited[*curr] {
		visited[*curr] = true
		p, ok := byID[*curr]
		if !ok {
			break
		}
		chain = append(chain, parentOption{
			ID:       p.ID,
			ParentID: p.ParentID,
			Code:     p.Code,
			Name:     p.Name,
		})
		curr = p.ParentID
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain
}

func resolveUserName(ctx context.Context, userID *int64) string {
	if userID == nil || *userID <= 0 {
		return ""
	}
	user, err := model.Find[models.User](ctx, *userID)
	if err != nil {
		return ""
	}
	if strings.TrimSpace(user.Name) != "" {
		return user.Name
	}
	return user.Username
}
