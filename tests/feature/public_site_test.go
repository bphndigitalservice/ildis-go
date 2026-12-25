package feature_test

import (
	"encoding/xml"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPublicSiteCatalogPUUNewsSitemapAndCommunity(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// Seed published documents for all 4 types + 1 unpublished regulation
	mkDoc := func(code int16, title, slugStr string, pub bool) models.Document {
		s := slugStr
		year := "2026"
		doc := models.Document{
			DocumentTypeCode: code,
			Title:            title,
			Slug:             &s,
			PublicationYear:  &year,
			IsPublished:      pub,
		}
		if err := model.Create(ctx, &doc); err != nil {
			t.Fatal(err)
		}
		return doc
	}

	mkDoc(models.DocumentTypeRegulation, "UU Publik 2026", "uu-publik-2026", true)
	mkDoc(models.DocumentTypeRegulation, "UU Draft 2026", "uu-draft-2026", false)
	mkDoc(models.DocumentTypeMonograph, "Monografi Hukum 2026", "monografi-hukum-2026", true)
	mkDoc(models.DocumentTypeArticle, "Artikel Hukum 2026", "artikel-hukum-2026", true)
	mkDoc(models.DocumentTypeCourtDecision, "Putusan MK 2026", "putusan-mk-2026", true)

	// Seed published draft regulation (Pembentukan PUU)
	draftSlug := "ruu-keamanan-siber"
	draft := models.DraftRegulation{
		Title:       "RUU Keamanan Siber",
		Slug:        &draftSlug,
		IsPublished: true,
	}
	if err := model.Create(ctx, &draft); err != nil {
		t.Fatal(err)
	}

	// Seed published news
	newsSlug := "kegiatan-jdih-2026"
	news := models.News{
		PublishedDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Title:         "Kegiatan JDIH 2026",
		Slug:          &newsSlug,
		Body:          "Ringkasan kegiatan JDIH.",
		IsPublished:   true,
	}
	if err := model.Create(ctx, &news); err != nil {
		t.Fatal(err)
	}

	// Home page
	client.Get("/").AssertOK().AssertInertia("public/Home").
		AssertPropCount("counts", 4).
		AssertPropCount("latestDocs", 4).
		AssertPropCount("latestNews", 1).
		AssertProp("latestDocs.0.title", "Putusan MK 2026").
		AssertProp("latestNews.0.title", "Kegiatan JDIH 2026")

	// Catalog & detail routes (published -> 200, unpublished -> 404)
	client.Get("/dokumen").AssertOK().AssertInertia("public/DocumentsIndex")
	client.Get("/peraturan").AssertOK().AssertInertia("public/DocumentsIndex")
	client.Get("/peraturan/uu-publik-2026").AssertOK().AssertInertia("public/DocumentShow")
	client.Get("/peraturan/uu-draft-2026").AssertStatus(http.StatusNotFound)
	client.Get("/monografi/monografi-hukum-2026").AssertOK().AssertInertia("public/DocumentShow")
	client.Get("/artikel/artikel-hukum-2026").AssertOK().AssertInertia("public/DocumentShow")
	client.Get("/putusan/putusan-mk-2026").AssertOK().AssertInertia("public/DocumentShow")
	client.Get("/dokumen/uu-publik-2026").AssertOK().AssertInertia("public/DocumentShow")

	// Pembentukan PUU
	client.Get("/pembentukan-puu").AssertOK().AssertInertia("public/LegislationIndex")
	client.Get("/pembentukan-puu/ruu-keamanan-siber").AssertOK().AssertInertia("public/LegislationShow")

	// News
	newsIndex := client.Get("/berita").AssertOK().AssertInertia("public/NewsIndex")
	newsIndex.AssertPropMissing("q")
	newsIndex.AssertPropMissing("filters")
	assertNewsIndexHasNoSearch(t)
	client.Get("/berita/kegiatan-jdih-2026").AssertOK().AssertInertia("public/NewsShow")

	// Profile & Statistics
	client.Get("/profil").AssertOK().AssertInertia("public/Profile")
	client.Get("/statistik").AssertOK().AssertInertia("public/Statistics")

	// Sitemap XML lists published docs only
	smRes := client.Get("/sitemap.xml").AssertOK()
	body := smRes.Body
	var parsed struct {
		URLs []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatalf("sitemap.xml is not valid XML: %v\nbody: %s", err, body)
	}
	if !strings.Contains(body, "/peraturan/uu-publik-2026") {
		t.Fatalf("expected sitemap to include published regulation, got: %s", body)
	}
	if strings.Contains(body, "/peraturan/uu-draft-2026") {
		t.Fatalf("expected sitemap to exclude unpublished regulation, got: %s", body)
	}

	client.Get("/buku-tamu").AssertStatus(http.StatusNotFound)
	client.Post("/buku-tamu", url.Values{
		"guest_name": {"Budi Santoso"},
	}).AssertStatus(http.StatusNotFound)

	// Community submissions: Public feedback
	client.Post("/masukan-masyarakat", url.Values{
		"sender_name":  {"Siti Aminah"},
		"sender_email": {"siti@example.com"},
		"comment":      {"Mohon pasal 5 diperjelas."},
	}).AssertRedirect("/masukan-masyarakat")
	client.AssertDatabaseHas("public_feedback", db.Values{"sender_name": "Siti Aminah"})

	// Community submissions: Satisfaction survey
	opt := models.SatisfactionOption{Label: "Sangat Puas"}
	if err := model.Create(ctx, &opt); err != nil {
		t.Fatal(err)
	}
	client.Post("/survey-kepuasan", url.Values{
		"satisfaction_option_id": {strconv.FormatInt(opt.ID, 10)},
		"comment":                {"Layanan cepat dan jelas."},
	}).AssertRedirect("/survey-kepuasan")
	client.AssertDatabaseHas("satisfaction_surveys", db.Values{"satisfaction_option_id": opt.ID})
}

func TestPublicCatalogAcceptsKeywordAndYearQuery(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	mkDoc := func(title, slugStr, year string) {
		s := slugStr
		y := year
		doc := models.Document{
			DocumentTypeCode: models.DocumentTypeRegulation,
			Title:            title,
			Slug:             &s,
			PublicationYear:  &y,
			IsPublished:      true,
		}
		if err := model.Create(ctx, &doc); err != nil {
			t.Fatal(err)
		}
	}

	mkDoc("Tesla Katalog 2024", "tesla-katalog-2024", "2024")
	mkDoc("Tesla Katalog 2023", "tesla-katalog-2023", "2023")
	mkDoc("Lainnya Katalog 2024", "lainnya-katalog-2024", "2024")

	client.Get("/dokumen?q=tesla&year=2024").AssertOK().AssertInertia("public/DocumentsIndex").
		AssertProp("filters.q", "tesla").
		AssertProp("filters.year", "2024").
		AssertProp("result.total", 1).
		AssertPropCount("result.items", 1).
		AssertProp("result.items.0.title", "Tesla Katalog 2024")

	client.Get("/dokumen?q=tidak-ada&year=2024").AssertOK().AssertInertia("public/DocumentsIndex").
		AssertProp("filters.q", "tidak-ada").
		AssertProp("filters.year", "2024").
		AssertProp("result.total", 0).
		AssertPropCount("result.items", 0)

	client.Get("/dokumen?q=tesla&year=1999").AssertOK().AssertInertia("public/DocumentsIndex").
		AssertProp("filters.q", "tesla").
		AssertProp("filters.year", "1999").
		AssertProp("result.total", 0).
		AssertPropCount("result.items", 0)
}

func TestPublicPagesShareSiteAndVisitorFooterProps(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	instansi := "JDIH Uji"
	setting := models.SiteSetting{Key: "instansi", Value: &instansi}
	if err := model.Create(ctx, &setting); err != nil {
		t.Fatal(err)
	}

	logo := "logo_jdihn.png"
	logoSetting := models.SiteSetting{Key: "logo-header", Value: &logo}
	if err := model.Create(ctx, &logoSetting); err != nil {
		t.Fatal(err)
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	if err := db.Table("visitor_stats").Insert(ctx, db.Values{
		"stat_type":     models.VisitorStatDaily,
		"stat_date":     today,
		"document_id":   nil,
		"total_visits":  9,
		"unique_visits": 7,
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/").AssertOK().AssertInertia("public/Home").
		AssertProp("site.instansi", "JDIH Uji").
		AssertProp("site.logo", "/common/dokumen/logo_jdihn.png").
		AssertProp("visitor.today", 7)
}

func assertNewsIndexHasNoSearch(t *testing.T) {
	t.Helper()

	pagePath := newsIndexPagePath(t)
	src, err := os.ReadFile(pagePath)
	if err != nil {
		t.Fatalf("read news index page: %v", err)
	}

	page := string(src)
	for _, needle := range []string{
		`name="q"`,
		`name='q'`,
		`type="search"`,
		`type='search'`,
		`id="catalog-q"`,
		`id="home-search"`,
	} {
		if strings.Contains(page, needle) {
			t.Fatalf("news index must remain a single list without a search field, found %s in %s", needle, pagePath)
		}
	}
}

func newsIndexPagePath(t *testing.T) string {
	t.Helper()

	candidates := []string{
		filepath.Join("resources", "js", "pages", "public", "NewsIndex.tsx"),
		filepath.Join("..", "..", "resources", "js", "pages", "public", "NewsIndex.tsx"),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}

	t.Fatal("could not find resources/js/pages/public/NewsIndex.tsx")
	return ""
}
