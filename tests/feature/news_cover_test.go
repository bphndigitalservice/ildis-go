package feature_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	appstorage "app/services/storage"
	"app/tests"
)

func TestNewsCoverIsUploadedByStaffAndServedOnlyWhilePublished(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	created := client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":          {"Peluncuran JDIH"},
		"body":           {"Isi berita"},
		"published_date": {"2026-12-20"},
		"is_published":   {"1"},
	}, webtest.FakeImage("image", "sampul.png", 320, 180))

	item, err := model.Query[models.News]().WhereEq("title", "Peluncuran JDIH").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	created.AssertRedirect(fmt.Sprintf("/admin/cms/news/%d", item.ID))
	if item.ImagePath != nil && *item.ImagePath != "" {
		t.Fatalf("expected media library cover, got image_path %v", item.ImagePath)
	}

	client.Get("/berita/peluncuran-jdih/cover").AssertOK()

	item.IsPublished = false
	if err := model.Save(ctx, &item); err != nil {
		t.Fatal(err)
	}
	client.Get("/berita/peluncuran-jdih/cover").AssertStatus(http.StatusNotFound)
}

func TestNewsWithoutCoverIsStoredAndHasNoCoverFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	created := client.ActingAs(&admin).Post("/admin/cms/news", url.Values{
		"title":          {"Tanpa Sampul"},
		"body":           {"Isi berita"},
		"published_date": {"2026-12-20"},
		"is_published":   {"1"},
	})
	item, err := model.Query[models.News]().WhereEq("title", "Tanpa Sampul").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	created.AssertRedirect(fmt.Sprintf("/admin/cms/news/%d", item.ID))

	client.Get("/berita/tanpa-sampul").AssertOK().AssertInertia("public/NewsShow")
	client.Get("/berita/tanpa-sampul/cover").AssertStatus(http.StatusNotFound)
}

func TestLegacyNewsCoverStillServesAndSampulRedirects(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	slug := "sampul-lama"
	imagePath := "uploads/backend/mobil.jpg"
	item := models.News{
		PublishedDate: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Title:         "Sampul Lama",
		Slug:          &slug,
		Body:          "Isi berita",
		ImagePath:     &imagePath,
		IsPublished:   true,
	}
	if err := model.Create(ctx, &item); err != nil {
		t.Fatal(err)
	}

	key, err := appstorage.SafeKey(appstorage.NewsCoverDir, imagePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := appstorage.Put(ctx, "local", key, bytes.NewReader([]byte("JPEGDATA")), "image/jpeg"); err != nil {
		t.Fatal(err)
	}

	client.Get("/berita/sampul-lama/sampul").AssertRedirect("/berita/sampul-lama/cover")
	client.Get("/berita/sampul-lama/cover").AssertOK()
}

func TestNewsCoverMustBeAnImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":          {"Bukan Gambar"},
		"body":           {"Isi berita"},
		"published_date": {"2026-12-20"},
	}, webtest.File{Field: "image", Name: "sampul.png", Content: []byte("<script>alert(1)</script>")})

	count, err := model.Query[models.News]().WhereEq("title", "Bukan Gambar").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("expected a non-image cover to be rejected")
	}
}
