package pages

import (
	"encoding/xml"
	"fmt"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	appstorage "app/services/storage"
)

func Profile(r *web.Request) *web.Response {
	settings, err := model.Query[models.SiteSetting]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	assetKeys := make(map[string]struct{}, len(appstorage.PublicSiteAssetKeys))
	for _, k := range appstorage.PublicSiteAssetKeys {
		assetKeys[k] = struct{}{}
	}

	availableFiles := make([]string, 0)
	for _, s := range settings {
		if _, ok := assetKeys[s.Key]; !ok || s.Value == nil {
			continue
		}
		name := appstorage.DocumentBaseName(*s.Value)
		if name == "" {
			continue
		}
		key, err := appstorage.SafeKey("dokumen", name)
		if err != nil {
			continue
		}
		if exists, _, err := appstorage.Exists(r, "", key); err == nil && exists {
			availableFiles = append(availableFiles, name)
		}
	}

	return inertia.Render("public/Profile", inertia.Props{
		"settings":       settings,
		"availableFiles": availableFiles,
	})
}

func Statistics(r *web.Request) *web.Response {
	type yearStat struct {
		Year  *string `json:"year"`
		Count int64   `json:"count"`
	}
	byYear, err := db.Select[yearStat](r, `
		SELECT publication_year AS year, COUNT(*) AS count
		FROM documents
		WHERE is_published = true AND is_hidden = false
		GROUP BY publication_year
		ORDER BY publication_year DESC NULLS LAST
		LIMIT 15
	`)
	if err != nil {
		return web.Fail(err)
	}

	visitorStats, err := model.Query[models.VisitorStat]().
		WhereNull("document_id").
		OrderByDesc("stat_date").
		Limit(30).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("public/Statistics", inertia.Props{
		"byYear":       byYear,
		"visitorStats": visitorStats,
	})
}

type sitemapURL struct {
	Loc string `xml:"loc"`
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

func Sitemap(r *web.Request) *web.Response {
	baseURL := strings.TrimRight(config.From(r).App.URL, "/")

	docs, err := model.Query[models.Document]().
		WhereEq("is_published", true).
		WhereEq("is_hidden", false).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	urls := []sitemapURL{
		{Loc: baseURL + "/"},
		{Loc: baseURL + "/dokumen"},
		{Loc: baseURL + "/pembentukan-puu"},
		{Loc: baseURL + "/berita"},
	}

	for _, d := range docs {
		seg := models.DocumentTypeRouteSegment(d.DocumentTypeCode)
		if d.Slug != nil && *d.Slug != "" {
			urls = append(urls, sitemapURL{Loc: fmt.Sprintf("%s/%s/%s", baseURL, seg, *d.Slug)})
		} else {
			urls = append(urls, sitemapURL{Loc: fmt.Sprintf("%s/%s/%d", baseURL, seg, d.ID)})
		}
	}

	payload, err := xml.MarshalIndent(sitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(payload)).
		WithHeader("Content-Type", "application/xml; charset=utf-8")
}
