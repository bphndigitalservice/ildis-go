package feature_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services/newscover"
	"app/tests"
)

func TestMediaLibraryTableIsMigrated(t *testing.T) {
	client := tests.New(t)

	if _, err := db.Select[struct {
		ID int64 `db:"id"`
	}](client.Context(), `SELECT id FROM media LIMIT 1`); err != nil {
		t.Fatalf("expected media table to exist: %v", err)
	}
}

func TestRememberNewsCoverBlurhashOnPublicPayload(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	item := models.News{
		PublishedDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Title:         "Cover Uji",
		Body:          "Isi",
		IsPublished:   true,
	}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "cover.png")
	img := image.NewRGBA(image.Rect(0, 0, 32, 18))
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := medialibrary.AddMedia(client.Context(), &item, path).
		PreservingOriginal().
		ToMediaCollection(client.Context(), "cover"); err != nil {
		t.Fatal(err)
	}
	if err := newscover.RememberBlurhash(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	payload, err := newscover.ForPublic(client.Context(), item)
	if err != nil {
		t.Fatal(err)
	}
	if !payload.HasCover {
		t.Fatal("expected cover payload")
	}
	wantURL := "/berita/" + strconv.FormatInt(item.ID, 10) + "/cover"
	if payload.URL != wantURL && !strings.HasPrefix(payload.URL, wantURL+"?v=") {
		t.Fatalf("url = %s, want %s or %s?v=...", payload.URL, wantURL, wantURL)
	}
	if payload.Blurhash == nil || *payload.Blurhash == "" {
		t.Fatal("expected blurhash")
	}
}

func TestRememberNewsCoverWebPBlurhashOnPublicPayload(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	item := models.News{
		PublishedDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Title:         "Cover WebP",
		Body:          "Isi",
		IsPublished:   true,
	}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join("testdata", "cover.webp")
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}

	if _, err := medialibrary.AddMedia(client.Context(), &item, path).
		PreservingOriginal().
		ToMediaCollection(client.Context(), "cover"); err != nil {
		t.Fatal(err)
	}
	if err := newscover.RememberBlurhash(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	payload, err := newscover.ForPublic(client.Context(), item)
	if err != nil {
		t.Fatal(err)
	}
	if !payload.HasCover {
		t.Fatal("expected cover payload")
	}
	if payload.Blurhash == nil || *payload.Blurhash == "" {
		t.Fatal("expected blurhash")
	}
}

func TestAdminNewsCrudPagesAndMediaCover(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()
	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.Get("/admin/cms/news/create").AssertRedirect("/login")
	plain := client.Create(factories.User)
	client.ActingAs(&plain).Get("/admin/cms/news/create").AssertStatus(http.StatusForbidden)

	client.ActingAs(&admin).Get("/admin/cms/news/create").
		AssertOK().
		AssertInertia("admin/cms/NewsForm")

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":          {"Peluncuran JDIH"},
		"body":           {"<p>Isi berita</p>"},
		"published_date": {"2026-12-20"},
		"is_published":   {"1"},
	}, webtest.FakeImage("image", "cover.png", 320, 180))

	item, err := model.Query[models.News]().WhereEq("title", "Peluncuran JDIH").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if item.Slug == nil || *item.Slug != "peluncuran-jdih" {
		t.Fatalf("slug = %v", item.Slug)
	}

	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/cms/news/%d", item.ID)).
		AssertOK().
		AssertInertia("admin/cms/NewsShow").
		AssertProp("item.title", "Peluncuran JDIH").
		AssertProp("item.cover.has_cover", true)

	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/cms/news/%d/edit", item.ID)).
		AssertOK().
		AssertInertia("admin/cms/NewsForm").
		AssertProp("item.title", "Peluncuran JDIH")

	owner, err := medialibrary.OwnerOf(&item)
	if err != nil {
		t.Fatal(err)
	}
	media, err := medialibrary.From(ctx).GetMedia(ctx, owner, "cover")
	if err != nil || len(media) != 1 {
		t.Fatalf("cover media = %v %v", media, err)
	}
	if !media[0].HasGeneratedConversion("thumb") {
		t.Fatal("expected thumb conversion")
	}
	if hash, ok := media[0].CustomProperty("blurhash"); !ok || hash == "" {
		t.Fatal("expected blurhash custom property")
	}
	firstCover, err := newscover.ForAdmin(ctx, item)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/admin/cms/news").
		AssertOK().
		AssertInertia("admin/cms/News").
		AssertProp("news.0.cover.has_cover", true)

	client.ActingAs(&admin).Upload(fmt.Sprintf("/admin/cms/news/%d", item.ID), url.Values{
		"_method":        {"PUT"},
		"title":          {"Peluncuran JDIH Diubah"},
		"body":           {"<p>Isi baru</p>"},
		"published_date": {"2026-12-21"},
		"is_published":   {"0"},
	}, webtest.FakeImage("image", "cover-baru.png", 400, 220)).
		AssertRedirect(fmt.Sprintf("/admin/cms/news/%d", item.ID))

	client.AssertDatabaseHas("news", db.Values{
		"id":           item.ID,
		"title":        "Peluncuran JDIH Diubah",
		"is_published": false,
	})

	media, err = medialibrary.From(ctx).GetMedia(ctx, owner, "cover")
	if err != nil || len(media) != 1 {
		t.Fatalf("replaced cover media = %v %v", media, err)
	}
	if !media[0].HasGeneratedConversion("thumb") {
		t.Fatal("expected thumb conversion after cover replace")
	}
	if hash, ok := media[0].CustomProperty("blurhash"); !ok || hash == "" {
		t.Fatal("expected blurhash custom property after cover replace")
	}
	replacedCover, err := newscover.ForAdmin(ctx, item)
	if err != nil {
		t.Fatal(err)
	}
	if replacedCover.URL == firstCover.URL {
		t.Fatalf("expected replaced cover URL to change for cache busting, still %q", replacedCover.URL)
	}
	if replacedCover.ThumbURL == firstCover.ThumbURL {
		t.Fatalf("expected replaced thumb URL to change for cache busting, still %q", replacedCover.ThumbURL)
	}

	client.ActingAs(&admin).Delete(fmt.Sprintf("/admin/cms/news/%d", item.ID)).
		AssertRedirect("/admin/cms/news")
	client.AssertDatabaseMissing("news", db.Values{"id": item.ID})

	media, err = medialibrary.From(ctx).GetMedia(ctx, owner, "cover")
	if err != nil {
		t.Fatal(err)
	}
	if len(media) != 0 {
		t.Fatalf("expected cover media to be cleared, got %d", len(media))
	}

	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/cms/news/%d", item.ID)).AssertStatus(http.StatusNotFound)
}

func TestNewsInertiaPayloadOmitsImagePath(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":          {"Payload Cover"},
		"body":           {"Isi berita"},
		"published_date": {"2026-12-20"},
		"is_published":   {"1"},
	}, webtest.FakeImage("image", "cover.png", 320, 180))

	item, err := model.Query[models.News]().WhereEq("title", "Payload Cover").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/admin/cms/news").
		AssertOK().
		AssertInertia("admin/cms/News").
		AssertPropMissing("news.0.image_path")
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/cms/news/%d", item.ID)).
		AssertOK().
		AssertInertia("admin/cms/NewsShow").
		AssertPropMissing("item.image_path")
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/cms/news/%d/edit", item.ID)).
		AssertOK().
		AssertInertia("admin/cms/NewsForm").
		AssertPropMissing("item.image_path")

	client.Get("/berita").AssertOK().AssertInertia("public/NewsIndex").
		AssertPropMissing("news.0.image_path")
	client.Get("/berita/payload-cover").AssertOK().AssertInertia("public/NewsShow").
		AssertPropMissing("item.image_path")
}

func TestAdminNewsRejectsNonImageCover(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":          {"Bukan Gambar"},
		"body":           {"Isi berita"},
		"published_date": {"2026-12-20"},
	}, webtest.File{Field: "image", Name: "cover.png", Content: []byte("<script>alert(1)</script>")})

	count, err := model.Query[models.News]().WhereEq("title", "Bukan Gambar").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("expected a non-image cover to be rejected")
	}
}

func TestAdminNewsRejectsGifCover(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	var content bytes.Buffer
	img := image.NewPaletted(image.Rect(0, 0, 8, 8), color.Palette{color.White, color.Black})
	if err := gif.Encode(&content, img, nil); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":          {"Gambar GIF"},
		"body":           {"Isi berita"},
		"published_date": {"2026-12-20"},
	}, webtest.File{Field: "image", Name: "cover.gif", Content: content.Bytes()}).
		AssertInvalid("image")

	count, err := model.Query[models.News]().WhereEq("title", "Gambar GIF").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("expected a GIF cover to be rejected")
	}
}

func TestAdminCanPreviewDraftCoverAndPublicCannot(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":          {"Draft Cover"},
		"body":           {"Isi"},
		"published_date": {"2026-12-20"},
		"is_published":   {"0"},
	}, webtest.FakeImage("image", "cover.png", 320, 180))

	item, err := model.Query[models.News]().WhereEq("title", "Draft Cover").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/berita/draft-cover/cover").AssertStatus(http.StatusNotFound)
	client.Get("/berita/draft-cover/cover/thumb").AssertStatus(http.StatusNotFound)
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/cms/news/%d/cover", item.ID)).AssertOK()
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/cms/news/%d/cover/thumb", item.ID)).AssertOK()
}

func TestAdminNewsCoverPreviewRequiresStaffAndReturns404WhenMissing(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":          {"Draft Cover Auth"},
		"body":           {"Isi"},
		"published_date": {"2026-12-20"},
		"is_published":   {"0"},
	}, webtest.FakeImage("image", "cover.png", 320, 180))

	item, err := model.Query[models.News]().WhereEq("title", "Draft Cover Auth").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	cover := fmt.Sprintf("/admin/cms/news/%d/cover", item.ID)
	thumb := fmt.Sprintf("/admin/cms/news/%d/cover/thumb", item.ID)

	client.Get(cover).AssertRedirect("/login")
	client.Get(thumb).AssertRedirect("/login")

	plain := client.Create(factories.User)
	client.ActingAs(&plain).Get(cover).AssertStatus(http.StatusForbidden)
	client.ActingAs(&plain).Get(thumb).AssertStatus(http.StatusForbidden)

	client.ActingAs(&admin).Get("/admin/cms/news/999999/cover").AssertStatus(http.StatusNotFound)
	client.ActingAs(&admin).Get("/admin/cms/news/999999/cover/thumb").AssertStatus(http.StatusNotFound)

	client.ActingAs(&admin).Post("/admin/cms/news", url.Values{
		"title":          {"Tanpa Sampul Draft"},
		"body":           {"Isi"},
		"published_date": {"2026-12-20"},
		"is_published":   {"0"},
	})
	bare, err := model.Query[models.News]().WhereEq("title", "Tanpa Sampul Draft").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/cms/news/%d/cover", bare.ID)).AssertStatus(http.StatusNotFound)
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/cms/news/%d/cover/thumb", bare.ID)).AssertStatus(http.StatusNotFound)

	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/cms/news/%d", item.ID)).AssertOK()
}

func TestAdminNewsRejectsEmptyWysiwygBody(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	for _, emptyHTML := range []string{"<p></p>", "<p><br></p>", "<p>  &nbsp; </p>"} {
		client.ActingAs(&admin).Post("/admin/cms/news", url.Values{
			"title":          {"Judul Tanpa Isi"},
			"body":           {emptyHTML},
			"published_date": {"2026-12-20"},
			"is_published":   {"1"},
		}).AssertInvalid("body")
	}

	count, err := model.Query[models.News]().WhereEq("title", "Judul Tanpa Isi").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected empty WYSIWYG body to be rejected, got %d rows", count)
	}
}
