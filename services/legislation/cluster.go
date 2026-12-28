package legislation

import (
	"context"
	"database/sql"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/documenttypes"
)

type NavType struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type ClusteredType struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Count int64  `json:"count"`
}

type Cluster struct {
	Types             []ClusteredType
	DescendantsByType map[int64][]int64
	AllTypeIDs        []int64
	TotalCount        int64
}

func (c Cluster) FindByID(id int64) *ClusteredType {
	if id <= 0 {
		return nil
	}
	for i := range c.Types {
		if c.Types[i].ID == id {
			return &c.Types[i]
		}
	}
	return nil
}

func (c Cluster) FindBySlugOrID(slug string, id int64) *ClusteredType {
	for i := range c.Types {
		ct := &c.Types[i]
		if (slug != "" && ct.Slug == slug) || (slug == "" && id > 0 && ct.ID == id) {
			return ct
		}
	}
	return nil
}

func (c Cluster) SelectedTypeIDs(active *ClusteredType) []int64 {
	if active != nil {
		return c.DescendantsByType[active.ID]
	}
	return c.AllTypeIDs
}

func (c Cluster) ContainsTypeID(typeID *int64) bool {
	if typeID == nil {
		return false
	}
	_, ok := slices.BinarySearch(c.AllTypeIDs, *typeID)
	return ok
}

type typeDocCount struct {
	DocumentTypeID int64 `json:"document_type_id"`
	Count          int64 `json:"count"`
}

func LoadNavTypes(ctx context.Context) ([]NavType, error) {
	return db.Select[NavType](ctx, `
		SELECT id, name, slug
		FROM document_types
		WHERE document_group_label = ?
		  AND slug IS NOT NULL
		  AND slug <> ''
		ORDER BY name ASC, id ASC
	`, models.DocumentGroupLegislationFormation)
}

func LoadCluster(ctx context.Context, publishedOnly bool) (Cluster, error) {
	allTypes, err := model.Query[models.DocumentType]().OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return Cluster{}, err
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

	descendantsByType := make(map[int64][]int64, len(groupRoots))
	allIDSet := make(map[int64]struct{})
	for _, root := range groupRoots {
		descIDs := collectDescendants(root.ID, childrenByParent)
		descendantsByType[root.ID] = descIDs
		for _, id := range descIDs {
			allIDSet[id] = struct{}{}
		}
	}

	allTypeIDs := make([]int64, 0, len(allIDSet))
	for id := range allIDSet {
		allTypeIDs = append(allTypeIDs, id)
	}
	slices.Sort(allTypeIDs)

	countsByID := make(map[int64]int64, len(allTypeIDs))
	if len(allTypeIDs) > 0 {
		placeholders := make([]string, len(allTypeIDs))
		args := make([]any, len(allTypeIDs))
		for i, id := range allTypeIDs {
			placeholders[i] = "?"
			args[i] = id
		}
		countSQL := `
			SELECT document_type_id, COUNT(*) AS count
			FROM documents
			WHERE document_type_id IN (` + strings.Join(placeholders, ", ") + `)
			GROUP BY document_type_id
		`
		if publishedOnly {
			countSQL = `
				SELECT document_type_id, COUNT(*) AS count
				FROM documents
				WHERE is_published = true
				  AND is_hidden = false
				  AND document_type_id IN (` + strings.Join(placeholders, ", ") + `)
				GROUP BY document_type_id
			`
		}

		countRows, err := db.Select[typeDocCount](ctx, countSQL, args...)
		if err != nil {
			return Cluster{}, err
		}
		for _, row := range countRows {
			countsByID[row.DocumentTypeID] = row.Count
		}
	}

	clustered := make([]ClusteredType, 0, len(groupRoots))
	for _, root := range groupRoots {
		var count int64
		for _, id := range descendantsByType[root.ID] {
			count += countsByID[id]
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

	var totalCount int64
	for _, id := range allTypeIDs {
		totalCount += countsByID[id]
	}

	return Cluster{
		Types:             clustered,
		DescendantsByType: descendantsByType,
		AllTypeIDs:        allTypeIDs,
		TotalCount:        totalCount,
	}, nil
}

func IsLegislationDocument(ctx context.Context, doc models.Document) (bool, error) {
	return IsLegislationTypeID(ctx, doc.DocumentTypeID)
}

func IsLegislationTypeID(ctx context.Context, typeID *int64) (bool, error) {
	if typeID == nil {
		return false, nil
	}
	allTypes, err := model.Query[models.DocumentType]().Get(ctx)
	if err != nil {
		return false, err
	}
	byID := make(map[int64]models.DocumentType, len(allTypes))
	for _, dt := range allTypes {
		byID[dt.ID] = dt
	}

	currID := *typeID
	for range 8 {
		dt, ok := byID[currID]
		if !ok {
			return false, nil
		}
		if dt.DocumentGroupLabel != nil && *dt.DocumentGroupLabel == models.DocumentGroupLegislationFormation {
			return true, nil
		}
		if dt.ParentID == nil {
			return false, nil
		}
		currID = *dt.ParentID
	}
	return false, nil
}

func ResolveRootDocumentTypeCode(ctx context.Context, typeID int64) (models.DocumentType, int16, error) {
	allTypes, err := model.Query[models.DocumentType]().Get(ctx)
	if err != nil {
		return models.DocumentType{}, models.DocumentTypeMonograph, err
	}
	byID := make(map[int64]models.DocumentType, len(allTypes))
	for _, dt := range allTypes {
		byID[dt.ID] = dt
	}

	dt, ok := byID[typeID]
	if !ok {
		return models.DocumentType{}, models.DocumentTypeMonograph, sql.ErrNoRows
	}

	curr := dt
	for range 8 {
		if curr.ParentID == nil {
			break
		}
		parent, exists := byID[*curr.ParentID]
		if !exists {
			break
		}
		curr = parent
	}
	return dt, documenttypes.PublicCodeForRoot(curr.ID), nil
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
