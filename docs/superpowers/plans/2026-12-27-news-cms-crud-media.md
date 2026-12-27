# News CMS CRUD with Media Covers Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give `/admin/cms/news` full ILDIS news CRUD, store covers with laravel-medialibrary-go, and show those covers on Inertia pages with thumbnails, blurhash, and lazy loading.

**Architecture:** News stays on the `news` table. New covers attach to `models.News` in a single-file `cover` collection with a synchronous `thumb` conversion. Handlers stream originals and thumbs through app routes named `cover`, never through public disk URLs. Legacy `image_path` files still serve when a news item has no media. A shared React image lazy-loads the file and paints the blurhash until it is ready.

**Tech Stack:** Laravel for Go, Inertia React, shadcn/ui, `github.com/spatie/laravel-medialibrary-go`, `github.com/buckket/go-blurhash`, npm `blurhash`.

**Spec:** [2026-12-27-news-cms-crud-media-design.md](../specs/2026-12-27-news-cms-crud-media-design.md)

## Global Constraints

- Follow existing Laravel for Go handlers, Inertia pages, and shadcn admin forms such as document types.
- Pages stay free of ReUI except data-grid.
- UI copy stays Indonesian.
- Keep unpublished news and their covers out of public view.
- Keep serving legacy covers stored under `uploads/backend` via `image_path`.
- Media Library conversions run immediately on save so the thumbnail exists after redirect.
- Inertia has no Image component; a shared React image is used on Inertia pages.
- Cover URLs use `cover`, not `sampul`. Canonical public paths are `/berita/{slug}/cover` and `/berita/{slug}/cover/thumb`.
- A cover must be PNG, JPG, or WebP and at most 10 MB.
- Check installed framework docs via `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` before using a Laravel for Go API. After `go get`, read the installed medialibrary package source if a method signature is unclear.
- Media Library's `Config.Placeholder` callback receives only a tiny JPEG, not the media row. Write the blurhash onto the media custom property after attach, which is the spec outcome.
- `go test`, `go get`, `npm`, and `npx` need a real environment; run them with full permissions.
- Commit a task only when the user has asked for commits.
- After UI changes, verify the affected pages in the browser on desktop and a narrow viewport.

## Review Focus

- A draft news cover must 404 on `/berita/{slug}/cover` and still open for staff at `/admin/cms/news/{id}/cover`. Task 5 pins both.
- A legacy row with only `image_path` must still show a cover at `/berita/{slug}/cover` after the rename. Task 3 pins this.
- `/berita/{slug}/sampul` must redirect to `/berita/{slug}/cover`. Task 3 pins this.
- Creating news with a cover must persist media, a generated thumb, and a blurhash. Task 4 pins this.
- `/berita` must keep listing news with no search form. Task 6 keeps the existing public news assertions.

## File Structure

| Path | Responsibility |
| --- | --- |
| `go.mod`, `bootstrap/app.go` | Media Library package, News morph, local disk, sync conversions |
| `models/cms.go` | `News` media relation and `MorphName` |
| `services/newscover/newscover.go` | Attach, replace, clear, blurhash, payload, stream |
| `handlers/admin/cms/news.go` | Admin news CRUD and admin cover streams |
| `handlers/admin/cms/cms.go` | CMS index redirect and remaining non-news CMS handlers |
| `handlers/public/newscovers/newscovers.go` | Public cover, thumb, and sampul redirect |
| `handlers/public/news/news.go` | Public news props including cover payload |
| `routes/web.go` | Admin CRUD routes and public `cover` routes |
| `resources/js/components/LazyImage.tsx` | Blurhash placeholder and lazy-loaded image |
| `resources/js/components/NewsCover.tsx` | News cover using LazyImage and `cover` URLs |
| `resources/js/pages/admin/cms/News.tsx` | List with thumbnail and row actions |
| `resources/js/pages/admin/cms/NewsForm.tsx` | Create and edit form |
| `resources/js/pages/admin/cms/NewsShow.tsx` | Admin view |
| `resources/js/pages/public/NewsIndex.tsx`, `NewsShow.tsx` | Public cover payload |
| `tests/feature/news_cover_test.go` | Cover serving, rename, legacy fallback |
| `tests/feature/admin_news_test.go` | Admin CRUD, media, blurhash, auth |

---

### Task 1: Register Media Library on News

**Files:**
- Modify: `go.mod`
- Modify: `bootstrap/app.go`
- Modify: `models/cms.go`
- Test: `tests/feature/admin_news_test.go`

**Interfaces:**
- Consumes: existing `models.News`, `bootstrap.Options()`
- Produces: `models.News.Media`, `func (News) MorphName() string`, Media Library profile `"news"` with collection `cover` and conversion `thumb`

- [ ] **Step 1: Write the failing test**

Create `tests/feature/admin_news_test.go`:

```go
package feature_test

import (
	"testing"

	"go.laravel.com/db"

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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestMediaLibraryTableIsMigrated -count=1`

Expected: FAIL because `media` does not exist.

- [ ] **Step 3: Install and register the package**

```bash
go get github.com/spatie/laravel-medialibrary-go@v0.1.5
go get github.com/buckket/go-blurhash
```

In `models/cms.go`, add the media relation and morph name. Keep `ImagePath` for legacy rows. Do not JSON-encode media disk paths:

```go
Media []medialibrary.Media `json:"-" model:"morph_many,name=owner"`
```

```go
func (News) MorphName() string { return "news" }
```

In `bootstrap/app.go`, register the package and morph:

```go
Packages: []laravel.Package{
	permission.New(func(c *permission.Config) {
		c.Before = models.AllowSuperAdmin
	}),
	medialibrary.New(func(cfg *medialibrary.Config) {
		cfg.Disk = "local"
		cfg.MaxFileSize = 10 << 20
		cfg.QueueConversions = false
		cfg.Profiles["news"] = medialibrary.StaticProfile{
			MediaCollections: []medialibrary.Collection{{
				Name:             "cover",
				Disk:             "local",
				OnlyKeepLatest:   1,
				AcceptsMIMETypes: []string{"image/jpeg", "image/png", "image/webp"},
			}},
			MediaConversions: []medialibrary.Conversion{{
				Name:        "thumb",
				Width:       800,
				Height:      450,
				Fit:         "crop",
				Collections: []string{"cover"},
			}},
		}
	}),
},
Morphs: []any{models.News{}},
```

If the installed `Conversion` field for crop is not `Fit`, use the field name from the package source.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./tests/feature -run TestMediaLibraryTableIsMigrated -count=1`

Expected: PASS

- [ ] **Step 5: Commit**

Skip unless the user asked for commits.

---

### Task 2: Cover attach, blurhash, payload, and stream helpers

**Files:**
- Create: `services/newscover/newscover.go`
- Test: `tests/feature/admin_news_test.go`

**Interfaces:**
- Consumes: `models.News`, Media Library `cover`/`thumb`, `*web.Upload`
- Produces:
  - `newscover.Collection = "cover"`
  - `newscover.Thumb = "thumb"`
  - `type Payload struct { HasCover bool; URL string; ThumbURL string; Blurhash *string }`
  - `func Attach(ctx context.Context, item *models.News, upload *web.Upload) error`
  - `func RememberBlurhash(ctx context.Context, item *models.News) error`
  - `func Clear(ctx context.Context, item *models.News) error`
  - `func ForPublic(ctx context.Context, item models.News) Payload`
  - `func ForAdmin(ctx context.Context, item models.News) Payload`
  - `func Serve(r *web.Request, item models.News, conversion string) *web.Response`

- [ ] **Step 1: Write the failing test**

Append to `tests/feature/admin_news_test.go`:

```go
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

	payload := newscover.ForPublic(client.Context(), item)
	if !payload.HasCover {
		t.Fatal("expected cover payload")
	}
	wantURL := "/berita/" + strconv.FormatInt(item.ID, 10) + "/cover"
	if payload.URL != wantURL {
		t.Fatalf("url = %s, want %s", payload.URL, wantURL)
	}
	if payload.Blurhash == nil || *payload.Blurhash == "" {
		t.Fatal("expected blurhash")
	}
}
```

The item has no slug, so `ForPublic` must use `/berita/{id}/cover`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestRememberNewsCoverBlurhashOnPublicPayload -count=1`

Expected: FAIL with missing `newscover` package.

- [ ] **Step 3: Write the helper**

Create `services/newscover/newscover.go` with:

```go
package newscover

const (
	Collection = "cover"
	Thumb      = "thumb"
)

type Payload struct {
	HasCover bool    `json:"has_cover"`
	URL      string  `json:"url,omitempty"`
	ThumbURL string  `json:"thumb_url,omitempty"`
	Blurhash *string `json:"blurhash,omitempty"`
}
```

`Attach` opens the upload, calls `medialibrary.AddMediaFromStream(ctx, item, upload.Name, file)`, then `ToMediaCollection(ctx, Collection)`, then `RememberBlurhash`. `RememberBlurhash` reloads the first cover media, generates a blurhash from the stored original with `go-blurhash` (`blurhash.Encode(4, 3, img)`), `SetCustomProperty("blurhash", hash)`, and `medialibrary.From(ctx).Save`. If blurhash fails, leave the media in place and return nil.

`Clear` calls `medialibrary.ClearMediaCollection(ctx, item, Collection)`.

`ForPublic` builds `/berita/{slug|id}/cover` and `/cover/thumb`. `ForAdmin` builds `/admin/cms/news/{id}/cover` and `/cover/thumb`. Both set `HasCover` when media exists or `image_path` is non-empty. Read blurhash from `media.CustomProperty("blurhash")`. Legacy rows have no blurhash.

`Serve` streams media with `medialibrary.From(ctx).Path(media, conversion)` and `web.DiskFile(storage.Use(disk), key)`. If the thumb is missing, fall back to the original. If there is no media, stream the legacy `image_path` through `appstorage.SafeKey(appstorage.NewsCoverDir, *item.ImagePath)`. Missing files return 404.

Use `upload.Open()` and close the file. Do not pass `upload.Path()` to `AddMedia`, because that helper deletes the source file after commit.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./tests/feature -run TestRememberNewsCoverBlurhashOnPublicPayload -count=1`

Expected: PASS

- [ ] **Step 5: Commit**

Skip unless the user asked for commits.

---

### Task 3: Rename public cover routes to cover

**Files:**
- Modify: `handlers/public/newscovers/newscovers.go`
- Modify: `routes/web.go`
- Modify: `tests/feature/news_cover_test.go`
- Modify: `resources/js/components/NewsCover.tsx`
- Modify: `resources/js/pages/public/NewsShow.tsx`

**Interfaces:**
- Consumes: `newscover.Serve`, `models.FindPublishedNews`
- Produces: `GET /berita/{slug}/cover`, `GET /berita/{slug}/cover/thumb`, `GET /berita/{slug}/sampul` redirect

- [ ] **Step 1: Write the failing tests**

Update `tests/feature/news_cover_test.go` so published covers are requested at `/berita/peluncuran-jdih/cover`. Add:

```go
func TestLegacyNewsCoverStillServesAndSampulRedirects(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	admin := client.Create(factories.User)
	tests.AssignRole(t, client, &admin, "superadmin")

	client.ActingAs(&admin).Upload("/admin/cms/news", url.Values{
		"title":          {"Sampul Lama"},
		"body":           {"Isi berita"},
		"published_date": {"2026-12-20"},
		"is_published":   {"1"},
	}, webtest.FakeImage("image", "cover.png", 320, 180)).AssertRedirect("/admin/cms/news")

	client.Get("/berita/sampul-lama/sampul").AssertRedirect("/berita/sampul-lama/cover")
	client.Get("/berita/sampul-lama/cover").AssertOK()
}
```

Until Task 4, create still redirects to `/admin/cms/news` and may still write `image_path`. This task only changes serving and the public URL. Keep create assertions on the current store behavior until Task 4.

Also change unpublished and missing-cover assertions from `/sampul` to `/cover`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./tests/feature -run 'TestNewsCover|TestLegacyNewsCover' -count=1`

Expected: FAIL on `/cover` 404 and missing redirect.

- [ ] **Step 3: Implement public cover routes**

In `routes/web.go`:

```go
route.Get("/berita/{slug}/cover", pubnewscovers.Show).Name("news.cover")
route.Get("/berita/{slug}/cover/thumb", pubnewscovers.ShowThumb).Name("news.cover.thumb")
route.Get("/berita/{slug}/sampul", pubnewscovers.RedirectSampul)
```

`Show` loads published news and calls `newscover.Serve(r, item, "")`. `ShowThumb` calls `newscover.Serve(r, item, newscover.Thumb)`. `RedirectSampul` returns `web.Redirect("/berita/" + slug + "/cover")`.

Update `NewsCover.tsx` and `NewsShow.tsx` to request `${newsPath(item)}/cover`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./tests/feature -run 'TestNewsCover|TestLegacyNewsCover' -count=1`

Expected: PASS. Existing create-with-image tests still pass because `Serve` falls back to `image_path`.

- [ ] **Step 5: Commit**

Skip unless the user asked for commits.

---

### Task 4: Admin news create, view, edit, update, and delete

**Files:**
- Create: `handlers/admin/cms/news.go`
- Modify: `handlers/admin/cms/cms.go`
- Modify: `routes/web.go`
- Modify: `tests/feature/admin_news_test.go`
- Modify: `tests/feature/admin_reference_cms_pages_test.go`
- Modify: `tests/feature/news_cover_test.go`

**Interfaces:**
- Consumes: `newscover.Attach`, `newscover.Clear`, `newscover.ForAdmin`, `slug.EnsureUnique`
- Produces: `NewsIndex`, `NewsCreate`, `StoreNews`, `NewsShow`, `NewsEdit`, `UpdateNews`, `DestroyNews`

- [ ] **Step 1: Write the failing tests**

Append to `tests/feature/admin_news_test.go`:

```go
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

	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/cms/news/%d", item.ID), url.Values{
		"title":          {"Peluncuran JDIH Diubah"},
		"body":           {"<p>Isi baru</p>"},
		"published_date": {"2026-12-21"},
		"is_published":   {"0"},
	}).AssertRedirect(fmt.Sprintf("/admin/cms/news/%d", item.ID))

	client.AssertDatabaseHas("news", db.Values{
		"id":           item.ID,
		"title":        "Peluncuran JDIH Diubah",
		"is_published": false,
	})

	client.ActingAs(&admin).Delete(fmt.Sprintf("/admin/cms/news/%d", item.ID)).
		AssertRedirect("/admin/cms/news")
	client.AssertDatabaseMissing("news", db.Values{"id": item.ID})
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
```

Update existing create tests to send `published_date` and expect a redirect to `/admin/cms/news/{id}` after Task 4.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./tests/feature -run 'TestAdminNews' -count=1`

Expected: FAIL on missing create page and missing media.

- [ ] **Step 3: Implement admin CRUD**

Move news handlers out of `cms.go` into `news.go`. Keep `Index` redirecting to `/admin/cms/news`.

Form:

```go
type NewsForm struct {
	Title         string      `json:"title"`
	Body          string      `json:"body"`
	PublishedDate string      `json:"published_date"`
	Image         *web.Upload `json:"image"`
	IsPublished   bool        `json:"is_published"`
}

func (f *NewsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(500)),
		rule.Field(&f.Body, rule.Required),
		rule.Field(&f.PublishedDate, rule.Required, rule.DateFormat("2006-01-02")),
		rule.Field(&f.Image, rule.Image, rule.Max(10240)),
	)
}
```

`StoreNews` creates the row, generates the slug, then `newscover.Attach` when an image is present. If attach fails, delete the news row and return the error. Redirect to `/admin/cms/news/{id}`.

`UpdateNews` saves fields, regenerates the slug when the title changes, and replaces the cover only when a new image is uploaded.

`DestroyNews` calls `newscover.Clear`, deletes the row, and redirects to `/admin/cms/news`.

`NewsIndex` includes `cover` from `newscover.ForAdmin` on each row. `NewsShow` and `NewsEdit` pass `item` plus `cover`.

Register:

```go
c.Get("/news", admincms.NewsIndex).Name("admin.cms.news.index")
c.Get("/news/create", admincms.NewsCreate).Name("admin.cms.news.create")
c.Post("/news", admincms.StoreNews).Name("admin.cms.news.store")
c.Get("/news/{id}", admincms.NewsShow).Name("admin.cms.news.show")
c.Get("/news/{id}/edit", admincms.NewsEdit).Name("admin.cms.news.edit")
c.Put("/news/{id}", admincms.UpdateNews).Name("admin.cms.news.update")
c.Delete("/news/{id}", admincms.DestroyNews).Name("admin.cms.news.destroy")
```

Put `/news/create` before `/news/{id}`.

Use `date.Now(r)` for timestamps.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./tests/feature -run 'TestAdminNews|TestNewsCover|TestAdminNewsAndSettings' -count=1`

Expected: PASS

- [ ] **Step 5: Commit**

Skip unless the user asked for commits.

---

### Task 5: Admin draft cover preview

**Files:**
- Modify: `handlers/admin/cms/news.go`
- Modify: `routes/web.go`
- Modify: `tests/feature/admin_news_test.go`

**Interfaces:**
- Consumes: `newscover.Serve`
- Produces: `GET /admin/cms/news/{id}/cover`, `GET /admin/cms/news/{id}/cover/thumb`

- [ ] **Step 1: Write the failing test**

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestAdminCanPreviewDraftCoverAndPublicCannot -count=1`

Expected: FAIL with admin cover 404.

- [ ] **Step 3: Add admin cover routes**

```go
c.Get("/news/{id}/cover", admincms.NewsCover).Name("admin.cms.news.cover")
c.Get("/news/{id}/cover/thumb", admincms.NewsCoverThumb).Name("admin.cms.news.cover.thumb")
```

Load news by id without requiring `is_published`. Stream with `newscover.Serve`. Missing news or missing cover is 404. Guests redirect to login. Users without `cms.manage` get 403.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./tests/feature -run TestAdminCanPreviewDraftCoverAndPublicCannot -count=1`

Expected: PASS

- [ ] **Step 5: Commit**

Skip unless the user asked for commits.

---

### Task 6: Lazy image with blurhash on public news pages

**Files:**
- Create: `resources/js/components/LazyImage.tsx`
- Modify: `resources/js/components/NewsCover.tsx`
- Modify: `resources/js/pages/public/NewsIndex.tsx`
- Modify: `resources/js/pages/public/NewsShow.tsx`
- Modify: `handlers/public/news/news.go`
- Modify: `package.json`
- Test: `tests/feature/public_site_test.go`

**Interfaces:**
- Consumes: public cover payload `{ has_cover, url, thumb_url, blurhash }`
- Produces: `LazyImage` with props `src`, `alt`, `blurhash`, `className`, `loading`

- [ ] **Step 1: Write the failing test**

In `tests/feature/public_site_test.go`, after the news index assertions:

```go
newsIndex.AssertProp("news.0.cover.has_cover", false)
```

Add a published news item with a cover in a dedicated test if the shared public site test has no cover. Assert `GET /berita` includes `news.0.cover.thumb_url` ending in `/cover/thumb` when a cover exists.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestPublicSite -count=1`

Expected: FAIL because `cover` is missing from news props.

- [ ] **Step 3: Install blurhash and render covers**

```bash
npm install blurhash
```

`LazyImage` decodes `blurhash` onto a canvas, shows that canvas until the image `onLoad`, and sets `loading="lazy"` plus `decoding="async"`. If there is no blurhash, render the image only.

Update public news handlers to attach `newscover.ForPublic` as `cover` on each item. Keep `image_path` only if a page still needs it; prefer `cover`.

`NewsCover` uses `item.cover.thumb_url` or `item.cover.url`. `NewsShow` uses `item.cover.url` and `loading="eager"` for the article image.

- [ ] **Step 4: Run tests and typecheck**

Run: `go test ./tests/feature -run 'TestPublicSite|TestNewsCover' -count=1`

Run: `npm run types:check`

Expected: PASS

- [ ] **Step 5: Commit**

Skip unless the user asked for commits.

---

### Task 7: Admin news list, form, and view pages

**Files:**
- Modify: `resources/js/pages/admin/cms/News.tsx`
- Create: `resources/js/pages/admin/cms/NewsForm.tsx`
- Create: `resources/js/pages/admin/cms/NewsShow.tsx`

**Interfaces:**
- Consumes: admin cover payload, `WysiwygEditor`, `DocumentFileDrop`, `ConfirmDelete`, `LazyImage`
- Produces: Inertia pages `admin/cms/News`, `admin/cms/NewsForm`, `admin/cms/NewsShow`

- [ ] **Step 1: Write the failing page tests**

The Task 4 tests already assert `admin/cms/NewsForm` and `admin/cms/NewsShow`. Add:

```go
client.ActingAs(&admin).Get("/admin/cms/news").
	AssertOK().
	AssertInertia("admin/cms/News").
	AssertProp("news.0.cover.has_cover", true)
```

inside `TestAdminNewsCrudPagesAndMediaCover` after create, before delete. Create a second item if the first was already deleted; keep the assertion before delete.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./tests/feature -run TestAdminNewsCrudPagesAndMediaCover -count=1`

Expected: FAIL if the list prop is missing `cover`.

- [ ] **Step 3: Build the admin pages**

List: keep `AdminLayout` and `RecordsGrid`. Columns: thumbnail via `LazyImage` using `row.cover.thumb_url`, tanggal, judul, status. Actions: Lihat, Ubah, Hapus. Tambah Berita is a `Link` to `/admin/cms/news/create`. Delete uses `ConfirmDelete`.

Form: match `admin/document-types/Form.tsx`. Fields: `published_date` (`type="date"`), `title`, `WysiwygEditor` for body, `DocumentFileDrop` for cover, status select Publik / Draft. Create posts to `/admin/cms/news` with `forceFormData: true`. Edit puts to `/admin/cms/news/{id}` with `forceFormData: true`. Show the current cover on edit.

Show: read-only date, title, body via existing `RichText` or sanitized HTML, cover, status. Actions: Kembali, Ubah, Hapus.

Use shadcn `FieldGroup` / `Field`. Do not import ReUI except data-grid.

- [ ] **Step 4: Typecheck, lint, and run news tests**

Run: `npm run types:check`

Run: `npm run check`

Run: `go test ./tests/feature -run 'TestAdminNews|TestNewsCover|TestAdminCms|TestAdminNewsAndSettings' -count=1`

Expected: PASS

- [ ] **Step 5: Browser verification**

With the app running, sign in as staff and:

1. Open `/admin/cms/news`, create an article with date, WYSIWYG body, cover, and Publik.
2. Confirm redirect to the view page and that the cover appears.
3. Edit the title and replace the cover.
4. Confirm the list thumbnail uses the new cover.
5. Unpublish, confirm `/berita/{slug}/cover` 404s, and the admin cover URL still opens.
6. Delete the article and confirm it leaves the list.
7. Open `/berita` and a published article; confirm covers lazy-load.
8. Repeat the list and form at a narrow viewport.

- [ ] **Step 6: Commit**

Skip unless the user asked for commits.

---

### Task 8: Full regression

**Files:**
- Test: `tests/feature/`

- [ ] **Step 1: Run backend and frontend checks**

Run: `go test ./...`

Run: `go vet ./...`

Run: `gofmt -w .`

Run: `npm run types:check`

Run: `npm run check`

Run: `npm run build`

Expected: all PASS

- [ ] **Step 2: Commit**

Skip unless the user asked for commits.
