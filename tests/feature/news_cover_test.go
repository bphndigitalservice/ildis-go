package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestNewsCoverIsUploadedByStaffAndServedOnlyWhilePublished(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":        {"Peluncuran JDIH"},
		"body":         {"Isi berita"},
		"is_published": {"1"},
	}, webtest.FakeImage("image", "sampul.png", 320, 180)).AssertRedirect("/admin/cms/news")

	item, err := model.Query[models.News]().WhereEq("title", "Peluncuran JDIH").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if item.ImagePath == nil || !strings.HasPrefix(*item.ImagePath, "uploads/backend/") {
		t.Fatalf("expected cover stored under uploads/backend, got %v", item.ImagePath)
	}

	client.Get("/berita/peluncuran-jdih/sampul").AssertOK()

	item.IsPublished = false
	if err := model.Save(ctx, &item); err != nil {
		t.Fatal(err)
	}
	client.Get("/berita/peluncuran-jdih/sampul").AssertStatus(http.StatusNotFound)
}

func TestNewsWithoutCoverIsStoredAndHasNoCoverFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Post("/admin/cms/news", url.Values{
		"title":        {"Tanpa Sampul"},
		"body":         {"Isi berita"},
		"is_published": {"1"},
	}).AssertRedirect("/admin/cms/news")

	client.Get("/berita/tanpa-sampul").AssertOK().AssertInertia("public/NewsShow")
	client.Get("/berita/tanpa-sampul/sampul").AssertStatus(http.StatusNotFound)
}

func TestNewsCoverMustBeAnImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title": {"Bukan Gambar"},
		"body":  {"Isi berita"},
	}, webtest.File{Field: "image", Name: "sampul.png", Content: []byte("<script>alert(1)</script>")})

	count, err := model.Query[models.News]().WhereEq("title", "Bukan Gambar").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("expected a non-image cover to be rejected")
	}
}
