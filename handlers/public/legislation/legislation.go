package legislation

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	legsvc "app/services/legislation"
	"app/services/search"
)

type FilterQuery struct {
	Q      string `json:"q"`
	Type   string `json:"type"`
	TypeID int64  `json:"type_id"`
	Year   string `json:"year"`
	Page   int    `json:"page"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[FilterQuery]()
	if err != nil {
		return web.Fail(err)
	}
	q.Q = strings.TrimSpace(q.Q)
	q.Type = strings.TrimSpace(q.Type)
	q.Year = strings.TrimSpace(q.Year)

	cluster, err := legsvc.LoadCluster(r, true)
	if err != nil {
		return web.Fail(err)
	}

	activeType := cluster.FindBySlugOrID(q.Type, q.TypeID)
	if activeType != nil {
		q.Type = activeType.Slug
		q.TypeID = activeType.ID
	}

	selectedTypeIDs := cluster.SelectedTypeIDs(activeType)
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
		"clusteredTypes":    cluster.Types,
		"totalClusterCount": cluster.TotalCount,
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
