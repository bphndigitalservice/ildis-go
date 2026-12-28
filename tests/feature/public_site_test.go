package feature_test

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/services/documenttypes"
	"app/services/newscover"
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
		AssertProp("version", bootstrap.CurrentVersion()).
		AssertPropCount("counts", 4).
		AssertPropCount("latestDocs", 4).
		AssertPropCount("popularDocs", 4).
		AssertPropMissing("latestNews").
		AssertProp("latestDocs.0.title", "Putusan MK 2026")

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
	newsIndex.AssertPropCount("news", 1)
	newsIndex.AssertPropMissing("q")
	newsIndex.AssertPropMissing("filters")
	newsIndex.AssertProp("news.0.cover.has_cover", false)
	client.Get("/berita/kegiatan-jdih-2026").AssertOK().AssertInertia("public/NewsShow").
		AssertProp("item.cover.has_cover", false)

	// Profile & Statistics
	client.Get("/tentang-kami").AssertOK().AssertInertia("public/Profile")
	client.Get("/profil").AssertRedirect("/tentang-kami")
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

func TestPublicSiteNewsIndexIncludesCoverThumbURL(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":          {"Berita Bersampul"},
		"body":           {"Isi berita"},
		"published_date": {"2026-12-20"},
		"is_published":   {"1"},
	}, webtest.FakeImage("image", "sampul.png", 320, 180))

	item, err := model.Query[models.News]().WhereEq("slug", "berita-bersampul").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	cover, err := newscover.ForPublic(client.Context(), item)
	if err != nil {
		t.Fatal(err)
	}

	newsIndex := client.Get("/berita").AssertOK().AssertInertia("public/NewsIndex")
	newsIndex.AssertPropCount("news", 1)
	newsIndex.AssertProp("news.0.cover.has_cover", true)
	newsIndex.AssertProp("news.0.cover.thumb_url", cover.ThumbURL)
	newsIndex.AssertProp("news.0.cover.url", cover.URL)

	client.Get("/berita/berita-bersampul").AssertOK().AssertInertia("public/NewsShow").
		AssertProp("item.cover.has_cover", true).
		AssertProp("item.cover.url", cover.URL).
		AssertProp("item.cover.thumb_url", cover.ThumbURL)

	client.Get(cover.ThumbURL).AssertOK()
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
		AssertProp("visitor.today", 8)
}

func TestPublicCatalogPaginatesBeyondTwentyDocuments(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	year := "2026"
	for i := 1; i <= 25; i++ {
		s := "uu-halaman-" + strconv.Itoa(i)
		doc := models.Document{
			DocumentTypeCode: models.DocumentTypeRegulation,
			Title:            "UU Halaman " + strconv.Itoa(i),
			Slug:             &s,
			PublicationYear:  &year,
			IsPublished:      true,
		}
		if err := model.Create(ctx, &doc); err != nil {
			t.Fatal(err)
		}
	}

	client.Get("/dokumen").AssertOK().AssertInertia("public/DocumentsIndex").
		AssertProp("result.total", 25).
		AssertProp("result.page", 1).
		AssertProp("result.per_page", 20).
		AssertPropCount("result.items", 20)

	client.Get("/dokumen?page=2").AssertOK().AssertInertia("public/DocumentsIndex").
		AssertProp("result.total", 25).
		AssertProp("result.page", 2).
		AssertProp("result.per_page", 20).
		AssertPropCount("result.items", 5)
}

func TestPublicDocumentShowIncludesFullTypeSpecificMetadata(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	bentukReg, err := model.Find[models.DocumentType](ctx, 27)
	if err != nil {
		t.Fatal(err)
	}
	jenisMono, err := model.Find[models.DocumentType](ctx, 77)
	if err != nil {
		t.Fatal(err)
	}

	lang := models.Language{Name: "Indonesia"}
	if err := model.Create(ctx, &lang); err != nil {
		t.Fatal(err)
	}
	field := models.LegalField{Name: "Hukum Administrasi Negara"}
	if err := model.Create(ctx, &field); err != nil {
		t.Fatal(err)
	}
	status := models.LegalStatus{Name: "Berlaku"}
	if err := model.Create(ctx, &status); err != nil {
		t.Fatal(err)
	}
	affair := models.GovernmentAffair{Name: "Pemerintahan Umum"}
	if err := model.Create(ctx, &affair); err != nil {
		t.Fatal(err)
	}
	region := models.Region{Name: "Jakarta"}
	if err := model.Create(ctx, &region); err != nil {
		t.Fatal(err)
	}
	publisher := models.Publisher{Name: "BPHN Press"}
	if err := model.Create(ctx, &publisher); err != nil {
		t.Fatal(err)
	}
	classification := models.Classification{Name: "340"}
	if err := model.Create(ctx, &classification); err != nil {
		t.Fatal(err)
	}
	author := models.Author{Name: "Dr. Budi Santoso"}
	if err := model.Create(ctx, &author); err != nil {
		t.Fatal(err)
	}
	authorType := models.AuthorType{Name: "Orang"}
	if err := model.Create(ctx, &authorType); err != nil {
		t.Fatal(err)
	}

	// 1. Regulation (Peraturan)
	regSlug := "12-2026-okokok"
	regYear := "2026"
	regPlace := "Jakarta"
	regTEU := "Indonesia, Pemerintah Pusat"
	regSource := "LN 2026 No. 12"
	regDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		DocumentTypeID:   &bentukReg.ID,
		Title:            "Peraturan Contoh 12 Tahun 2026",
		Slug:             &regSlug,
		TEU:              &regTEU,
		PublicationYear:  &regYear,
		PublicationPlace: &regPlace,
		LanguageID:       &lang.ID,
		LegalFieldID:     &field.ID,
		LegalStatusID:    &status.ID,
		Source:           &regSource,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &regDoc); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_regulations").Insert(ctx, db.Values{
		"document_id":          regDoc.ID,
		"regulation_number":    "12",
		"enacted_date":         time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC),
		"promulgated_date":     time.Date(2026, 5, 12, 0, 0, 0, 0, time.UTC),
		"initiative":           "Kementerian Hukum",
		"signatory":            "Presiden RI",
		"government_affair_id": affair.ID,
		"region_id":            region.ID,
		"last_status":          "Berlaku",
	}); err != nil {
		t.Fatal(err)
	}
	reviewStatus := "Ditolak"
	reviewSummary := "Putusan MK No. 5/PUU-XXIV/2026"
	review := models.JudicialReview{
		DocumentID:      regDoc.ID,
		ReviewStatus:    &reviewStatus,
		DecisionSummary: &reviewSummary,
	}
	if err := model.Create(ctx, &review); err != nil {
		t.Fatal(err)
	}

	client.Get("/peraturan/12-2026-okokok").AssertOK().AssertInertia("public/DocumentShow").
		AssertProp("details.document_type", "KEMENTERIAN").
		AssertProp("details.document_form", "PERATURAN KEMENTERIAN").
		AssertProp("details.document_type_abbreviation", "PERATURAN KEMENTERIAN").
		AssertProp("details.language", "Indonesia").
		AssertProp("details.legal_field", "Hukum Administrasi Negara").
		AssertProp("details.legal_status", "Berlaku").
		AssertProp("details.government_affair", "Pemerintahan Umum").
		AssertProp("details.region", "Jakarta").
		AssertProp("regulation.regulation_number", "12").
		AssertProp("regulation.signatory", "Presiden RI").
		AssertProp("regulation.initiative", "Kementerian Hukum").
		AssertPropCount("judicial_reviews", 1)

	// 2. Monograph (Monografi)
	monoSlug := "buku-hukum-2026"
	monoDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeMonograph,
		DocumentTypeID:   &jenisMono.ID,
		Title:            "Pengantar Ilmu Hukum",
		Slug:             &monoSlug,
		PublicationYear:  &regYear,
		PublicationPlace: &regPlace,
		PublisherID:      &publisher.ID,
		LanguageID:       &lang.ID,
		LegalFieldID:     &field.ID,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &monoDoc); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_publications").Insert(ctx, db.Values{
		"document_id":          monoDoc.ID,
		"call_number":          "340 BUD p",
		"isbn":                 "978-602-0000-01-1",
		"physical_description": "xiv, 320 hlm.; 23 cm",
		"classification_id":    classification.ID,
		"acquisition_source":   "Hibah",
	}); err != nil {
		t.Fatal(err)
	}
	docAuthor := models.DocumentAuthor{
		DocumentID:   monoDoc.ID,
		AuthorID:     &author.ID,
		AuthorTypeID: &authorType.ID,
	}
	if err := model.Create(ctx, &docAuthor); err != nil {
		t.Fatal(err)
	}

	client.Get("/monografi/buku-hukum-2026").AssertOK().AssertInertia("public/DocumentShow").
		AssertProp("details.document_type", "BUKU HUKUM").
		AssertProp("details.publisher", "BPHN Press").
		AssertProp("details.classification", "340").
		AssertProp("publication.call_number", "340 BUD p").
		AssertProp("publication.isbn", "978-602-0000-01-1").
		AssertProp("publication.acquisition_source", "Hibah").
		AssertPropCount("authors", 1).
		AssertProp("authors.0.name", "Dr. Budi Santoso").
		AssertProp("authors.0.type", "Orang")

	// 3. Court decision (Putusan)
	decSlug := "putusan-99-2026"
	decDoc := models.Document{
		DocumentTypeCode: models.DocumentTypeCourtDecision,
		Title:            "Putusan Nomor 99/PUU/2026",
		Slug:             &decSlug,
		PublicationYear:  &regYear,
		LanguageID:       &lang.ID,
		LegalFieldID:     &field.ID,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &decDoc); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_regulations").Insert(ctx, db.Values{
		"document_id":       decDoc.ID,
		"regulation_number": "99/PUU/2026",
		"enacted_date":      time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_court_decisions").Insert(ctx, db.Values{
		"document_id":        decDoc.ID,
		"court_institution":  "Mahkamah Konstitusi",
		"applicant":          "Pemohon Uji",
		"respondent":         "Termohon Uji",
		"case_type":          "Pengujian Undang-Undang",
		"sub_classification": "Pertama",
		"verdict_status":     "Dikabulkan Sebagian",
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/putusan/putusan-99-2026").AssertOK().AssertInertia("public/DocumentShow").
		AssertProp("regulation.regulation_number", "99/PUU/2026").
		AssertProp("decision.court_institution", "Mahkamah Konstitusi").
		AssertProp("decision.applicant", "Pemohon Uji").
		AssertProp("decision.respondent", "Termohon Uji").
		AssertProp("decision.verdict_status", "Dikabulkan Sebagian")
}

func TestRegulationRichFilters(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	uuType, err := model.Find[models.DocumentType](ctx, 9)
	if err != nil {
		t.Fatal(err)
	}
	ppType, err := model.Find[models.DocumentType](ctx, 11)
	if err != nil {
		t.Fatal(err)
	}
	bupatiType, err := model.Find[models.DocumentType](ctx, 64)
	if err != nil {
		t.Fatal(err)
	}
	sekjenType, err := model.Find[models.DocumentType](ctx, 1294)
	if err != nil {
		t.Fatal(err)
	}

	field := models.LegalField{Name: "Hukum Agraria"}
	if err := model.Create(ctx, &field); err != nil {
		t.Fatal(err)
	}
	status := models.LegalStatus{Name: "Berlaku"}
	if err := model.Create(ctx, &status); err != nil {
		t.Fatal(err)
	}
	author := models.Author{Name: "Kementerian Hukum"}
	if err := model.Create(ctx, &author); err != nil {
		t.Fatal(err)
	}

	slug1 := "uu-10-2025-agraria"
	year1 := "2025"
	teu1 := "Indonesia. Presiden"
	doc1 := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		DocumentTypeID:   &uuType.ID,
		Title:            "Undang-Undang Agraria Nasional",
		Slug:             &slug1,
		TEU:              &teu1,
		PublicationYear:  &year1,
		LegalFieldID:     &field.ID,
		LegalStatusID:    &status.ID,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &doc1); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_regulations").Insert(ctx, db.Values{
		"document_id":       doc1.ID,
		"regulation_number": "10 Tahun 2025",
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_subjects").Insert(ctx, db.Values{
		"document_id":  doc1.ID,
		"subject":      "Pertanahan",
		"subject_type": "Subjek",
		"subject_kind": "Umum",
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("document_authors").Insert(ctx, db.Values{
		"document_id": doc1.ID,
		"author_id":   author.ID,
	}); err != nil {
		t.Fatal(err)
	}

	slug2 := "pp-5-2024-lainnya"
	year2 := "2024"
	doc2 := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		DocumentTypeID:   &ppType.ID,
		Title:            "Peraturan Pemerintah Lainnya",
		Slug:             &slug2,
		PublicationYear:  &year2,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &doc2); err != nil {
		t.Fatal(err)
	}

	slug3 := "perbup-8-2026-contoh"
	year3 := "2026"
	doc3 := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		DocumentTypeID:   &bupatiType.ID,
		Title:            "Peraturan Bupati Contoh",
		Slug:             &slug3,
		PublicationYear:  &year3,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &doc3); err != nil {
		t.Fatal(err)
	}

	jenis := regulationJenisOptions(t, ctx)
	page := client.Get("/peraturan").AssertOK().AssertInertia("public/DocumentsIndex").
		AssertProp("typeCode", float64(models.DocumentTypeRegulation)).
		AssertPropCount("filterOptions.document_types", len(jenis)).
		AssertPropCount("filterOptions.legal_fields", 1).
		AssertPropCount("filterOptions.legal_statuses", 1).
		AssertProp("result.total", float64(3))
	assertNamedOptions(t, page, "filterOptions.document_types", jenis)
	assertNamedOptionPresent(t, jenis, bupatiType)
	assertNamedOptionPresent(t, jenis, uuType)
	assertNamedOptionPresent(t, jenis, sekjenType)

	query := url.Values{
		"type_id":         {strconv.FormatInt(uuType.ID, 10)},
		"legal_field_id":  {strconv.FormatInt(field.ID, 10)},
		"legal_status_id": {strconv.FormatInt(status.ID, 10)},
		"subject":         {"Pertanahan"},
		"author":          {"Kementerian"},
		"number":          {"10 Tahun"},
		"year":            {"2025"},
	}
	client.Get("/peraturan?"+query.Encode()).AssertOK().AssertInertia("public/DocumentsIndex").
		AssertProp("result.total", float64(1)).
		AssertProp("result.items.0.title", "Undang-Undang Agraria Nasional")

	// Also matches TEU via author filter
	client.Get("/peraturan?author=Presiden").AssertOK().AssertInertia("public/DocumentsIndex").
		AssertProp("result.total", float64(1)).
		AssertProp("result.items.0.title", "Undang-Undang Agraria Nasional")

	client.Get("/peraturan?type_id="+strconv.FormatInt(bupatiType.ID, 10)).AssertOK().AssertInertia("public/DocumentsIndex").
		AssertProp("result.total", float64(1)).
		AssertProp("result.items.0.title", "Peraturan Bupati Contoh")
}

func regulationJenisOptions(t *testing.T, ctx context.Context) []models.DocumentType {
	t.Helper()

	allTypes, err := model.Query[models.DocumentType]().OrderBy("name").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}

	roots := make(map[int64]struct{})
	for _, rootID := range documenttypes.RootsForPublicCode(models.DocumentTypeRegulation) {
		roots[rootID] = struct{}{}
	}
	parents := make(map[int64]struct{})
	for _, item := range allTypes {
		if item.ParentID != nil {
			parents[*item.ParentID] = struct{}{}
		}
	}

	out := make([]models.DocumentType, 0)
	for _, item := range allTypes {
		if item.ParentID != nil {
			if _, ok := roots[*item.ParentID]; ok {
				out = append(out, item)
			}
			continue
		}
		if _, isRoot := roots[item.ID]; !isRoot {
			continue
		}
		if _, hasChildren := parents[item.ID]; !hasChildren {
			out = append(out, item)
		}
	}
	return out
}

func assertNamedOptions(t *testing.T, page *webtest.Response, path string, want []models.DocumentType) {
	t.Helper()
	for i, item := range want {
		page.AssertProp(fmt.Sprintf("%s.%d.id", path, i), float64(item.ID)).
			AssertProp(fmt.Sprintf("%s.%d.name", path, i), item.Name)
	}
}

func assertNamedOptionPresent(t *testing.T, items []models.DocumentType, want models.DocumentType) {
	t.Helper()
	for _, item := range items {
		if item.ID == want.ID && item.Name == want.Name {
			return
		}
	}
	t.Fatalf("expected jenis %q id %d in public peraturan filters", want.Name, want.ID)
}

func TestHomeShowsTopTenLatestAndPopularDocumentsWithCounts(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	year := "2026"
	for i := 1; i <= 12; i++ {
		slug := "doc-pop-" + strconv.Itoa(i)
		views := int32(i * 3)
		downloads := int32(i)
		if i == 2 {
			views = 500
			downloads = 42
		}
		if i == 5 {
			views = 500
			downloads = 99
		}
		doc := models.Document{
			DocumentTypeCode: models.DocumentTypeRegulation,
			Title:            "Dokumen Uji " + strconv.Itoa(i),
			Slug:             &slug,
			PublicationYear:  &year,
			IsPublished:      true,
			ViewCount:        views,
			DownloadCount:    downloads,
		}
		if err := model.Create(ctx, &doc); err != nil {
			t.Fatal(err)
		}
	}

	client.Get("/").AssertOK().AssertInertia("public/Home").
		AssertPropCount("latestDocs", 10).
		AssertPropCount("popularDocs", 10).
		AssertProp("latestDocs.0.title", "Dokumen Uji 12").
		AssertProp("popularDocs.0.title", "Dokumen Uji 5").
		AssertProp("popularDocs.0.view_count", float64(500)).
		AssertProp("popularDocs.0.download_count", float64(99)).
		AssertProp("popularDocs.1.title", "Dokumen Uji 2").
		AssertProp("popularDocs.1.view_count", float64(500)).
		AssertProp("popularDocs.1.download_count", float64(42))

	client.Get("/peraturan/doc-pop-5").AssertOK().AssertInertia("public/DocumentShow").
		AssertProp("document.view_count", float64(501)).
		AssertProp("document.download_count", float64(99))
}

func TestPembentukanPuuClusteredDocumentTypesFilter(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	naType, err := model.Find[models.DocumentType](ctx, 79)
	if err != nil {
		t.Fatal(err)
	}
	rancanganChild, err := model.Find[models.DocumentType](ctx, 95)
	if err != nil {
		t.Fatal(err)
	}
	otherType, err := model.Find[models.DocumentType](ctx, 77)
	if err != nil {
		t.Fatal(err)
	}

	mkDoc := func(title, docSlug, year string, typeID int64) models.Document {
		s := docSlug
		y := year
		doc := models.Document{
			DocumentTypeCode: models.DocumentTypeMonograph,
			DocumentTypeID:   &typeID,
			Title:            title,
			Slug:             &s,
			PublicationYear:  &y,
			IsPublished:      true,
		}
		if err := model.Create(ctx, &doc); err != nil {
			t.Fatal(err)
		}
		return doc
	}

	mkDoc("NA Perlindungan Data", "na-perlindungan-data", "2026", naType.ID)
	mkDoc("Raperda Tata Ruang", "raperda-tata-ruang", "2025", rancanganChild.ID)
	mkDoc("Buku Hukum Perdata", "buku-hukum-perdata", "2026", otherType.ID)

	// Unfiltered lists all clustered documents (including descendant types) and excludes non-clustered types
	client.Get("/pembentukan-puu").AssertOK().AssertInertia("public/LegislationIndex").
		AssertPropCount("clusteredTypes", 10).
		AssertProp("totalClusterCount", float64(2)).
		AssertProp("result.total", float64(2))

	// Filter by clustered type slug
	client.Get("/pembentukan-puu?type=naskah-akademik").AssertOK().AssertInertia("public/LegislationIndex").
		AssertProp("activeType.slug", "naskah-akademik").
		AssertProp("result.total", float64(1)).
		AssertProp("result.items.0.title", "NA Perlindungan Data")

	// Filter by parent clustered type includes child type documents
	client.Get("/pembentukan-puu?type=rancangan-puu").AssertOK().AssertInertia("public/LegislationIndex").
		AssertProp("activeType.slug", "rancangan-puu").
		AssertProp("result.total", float64(1)).
		AssertProp("result.items.0.title", "Raperda Tata Ruang")

	// Filter by keyword + year
	client.Get("/pembentukan-puu?type=naskah-akademik&q=Perlindungan&year=2026").AssertOK().AssertInertia("public/LegislationIndex").
		AssertProp("result.total", float64(1))
	client.Get("/pembentukan-puu?type=naskah-akademik&year=2020").AssertOK().AssertInertia("public/LegislationIndex").
		AssertProp("result.total", float64(0))

	// Legacy slug path redirects cleanly to query filter
	client.Get("/pembentukan-puu/penelitian-hukum").AssertRedirect("/pembentukan-puu?type=penelitian-hukum")
}
