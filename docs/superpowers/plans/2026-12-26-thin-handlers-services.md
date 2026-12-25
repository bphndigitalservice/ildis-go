# Thin Handlers with Concrete Services Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move application data access and domain rules out of HTTP handlers into concrete services wired through `services.New` and read with `services.From(ctx)`, without changing pages, routes, or permissions.

**Architecture:** Handlers validate the request, read the signed-in user, call one service method, and return Inertia, redirect, JSON, or an error. Each domain service is a concrete struct in its own package under `services/`. Services query models, run transactions, and call existing `search`, `slug`, `storage`, and `feed` packages. PostgreSQL stays. No repository interfaces.

**Tech Stack:** Go 1.27, Laravel for Go `v0.5.0`, PostgreSQL, Inertia + React, existing HTTP feature tests in `tests/feature`.

**Spec:** [2026-12-26-thin-handlers-services-design.md](../specs/2026-12-26-thin-handlers-services-design.md)

## Global Constraints

- Stay on Laravel for Go `v0.5.0` and the current PostgreSQL schema.
- Keep `services/services.go` as the wiring point: `Services`, `New`, and `From`.
- Keep existing packages `services/search`, `services/slug`, `services/storage`, `services/feed`, `services/visitor`, and `services/migration`. Domain services call them; they are not rewritten.
- Follow the installed services guide for `services.From(ctx)` in handlers, commands, and seeders.
- The framework guide prefers plain domain functions for stateless logic. This project is using concrete service types because that is the approach chosen in conversation. Record that as a project decision, not a framework default.
- Tests remain HTTP feature tests against the real database.
- Handlers may keep form structs, `r.Validate`, `model.Unique`, and `model.Exists` validation rules. After this plan, handler files must not call `model.Query`, `model.Create`, `model.Save`, `model.Find`, `model.Delete`, `db.Table`, `db.Select`, `db.SelectOne`, `db.Exec`, or `db.Transaction`.
- Domain packages under `services/<domain>` must not import `app/services`. `services/services.go` imports those packages; the reverse import is a cycle.
- Handlers construct nothing. They call `services.From(r).<Field>.<Method>(...)`. They may import a domain package only for input and payload types.
- Services take `context.Context` and plain values. They do not accept `*web.Request`, render Inertia, or choose redirects.
- Not-found stays detectable with `db.IsNotFound`. Handlers map that to `404`. Other errors go to `web.Fail`.
- Login, logout, welcome, file download, and permission middleware stay as they are.
- Inertia prop keys, URLs, and RBAC stay the same.
- `go test`, `gofmt`, and `go vet` need a real environment; run them with full permissions.
- Commit a task only when the user has asked for commits.

## Review Focus

- Admin toggles a user's status at `POST /admin/users/{id}/toggle-status`: an active user becomes disabled and can no longer log in; toggling again restores login. Task 1 adds this test.
- Two admin creates with the same document title must persist two rows with distinct slugs, the second suffixed. Task 2 adds this test.
- Opening a published public document page must increment `documents.view_count` by 1. Task 2 adds this test.
- Admin news create at `POST /admin/cms/news` must persist a non-empty unique slug. Task 3 adds this test.
- After the last domain move, no remaining handler may still query the database. Task 6 greps `handlers/` and fails the task if any listed data-access call remains.

## File Structure

| Path | Responsibility |
| --- | --- |
| `services/services.go` | Holds `Users`, `Documents`, `CMS`, `Reference`, `Legislation`, `Dashboard`, `Reports`, `Home`, `News`, `Pages`, `Community`. `New` constructs each. |
| `services/users/users.go` | User list payload, create, toggle status. Replaces `actions.CreateUser`. |
| `services/documents/documents.go` | Admin document CRUD, attachments, publish, public search wrapper, public show payload, view-count increment. |
| `services/cms/cms.go` | CMS index payload, news create with slug, settings upsert, feedback approval. |
| `services/news/news.go` | Public news index and show-by-slug-or-id. |
| `services/legislation/legislation.go` | Admin draft list/create/delete and public published list/show. |
| `services/reference/reference.go` | Reference index payload and legal-field create/delete. |
| `services/dashboard/dashboard.go` | Admin dashboard counts and recent logs. |
| `services/reports/reports.go` | Reports index payload and feed generation via `services/feed`. |
| `services/home/home.go` | Public home counts, latest documents, latest news. |
| `services/pages/pages.go` | Profile settings, statistics, sitemap document list. |
| `services/community/community.go` | Feedback, survey option list and writes. |
| `handlers/admin/*`, `handlers/public/*` | HTTP only. |
| `commands/user_create.go` | Validate flags, call `Users.Create`. |
| `database/seeders/legacy.go` | Seed admin through `Users.Create`. |
| `actions/` | Delete after Task 1. |
| `tests/feature/user_create_seeder_test.go` | Existing user tests plus toggle-status. |
| `tests/feature/admin_cms_test.go` | Existing admin document flow plus duplicate-slug and news-slug tests. |
| `tests/feature/public_site_test.go` | Existing public flow plus view-count increment. |

---

### Task 1: Users service, wiring, CLI, and seeder

**Files:**
- Create: `services/users/users.go`
- Modify: `services/services.go`
- Modify: `handlers/admin/users/users.go`
- Modify: `commands/user_create.go`
- Modify: `database/seeders/legacy.go`
- Delete: `actions/users.go`
- Test: `tests/feature/user_create_seeder_test.go`

**Interfaces:**
- Consumes: current `actions.CreateUser` behavior in `actions/users.go`; `services.From(ctx)` from `services/services.go`.
- Produces:
  - `users.New() *users.Service`
  - `users.NewUser` with fields `Username`, `Name`, `Email`, `Password string`, `RoleID int64`, `RoleName string`
  - `users.IndexPage` with fields `Users []models.User`, `Roles []models.Role`, `Permissions []models.Permission`
  - `(*users.Service).Index(ctx context.Context) (users.IndexPage, error)`
  - `(*users.Service).Create(ctx context.Context, in users.NewUser) (*models.User, error)`
  - `(*users.Service).ToggleStatus(ctx context.Context, id int64, actorID *int64) error`
  - `services.Services.Users *users.Service`

- [ ] **Step 1: Add the failing toggle-status test**

Append to `tests/feature/user_create_seeder_test.go`. Reuse the same superadmin setup as `TestAdminCanCreateUserWithRole`.

```go
func TestAdminCanToggleUserStatusAndDisabledUserCannotLogin(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User)
	role := models.Role{Name: "superadmin"}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("user_roles").Insert(ctx, db.Values{
		"user_id": admin.ID,
		"role_id": role.ID,
	}); err != nil {
		t.Fatal(err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("secret-pass"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	staff := client.Create(factories.User)
	staff.Username = "toggle.staff"
	staff.Password = string(hash)
	staff.Status = models.UserStatusActive
	if err := model.Save(ctx, &staff); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/admin/users/"+strconv.FormatInt(staff.ID, 10)+"/toggle-status", nil).
		AssertRedirect("/admin/users")

	client.Refresh(&staff)
	if staff.Status != models.UserStatusDisabled {
		t.Fatalf("expected disabled status, got %d", staff.Status)
	}

	client.Post("/login", url.Values{
		"username": {"toggle.staff"},
		"password": {"secret-pass"},
	}).AssertInvalid("username")

	client.ActingAs(&admin).Post("/admin/users/"+strconv.FormatInt(staff.ID, 10)+"/toggle-status", nil).
		AssertRedirect("/admin/users")

	client.Post("/login", url.Values{
		"username": {"toggle.staff"},
		"password": {"secret-pass"},
	}).AssertRedirect("/admin")
}
```

Add `"golang.org/x/crypto/bcrypt"` to the test file imports. Disabled login asserts `AssertInvalid("username")`, matching `TestDisabledOrSuspendedUserCannotLogin`.

- [ ] **Step 2: Run the new test against current code**

Run: `go test ./tests/feature -run TestAdminCanToggleUserStatusAndDisabledUserCannotLogin -count=1`

Expected: PASS. This pins current toggle behavior before the move. If it fails, fix the test to match current login/toggle behavior; do not change product behavior.

- [ ] **Step 3: Create `users.Service` and wire it**

In `services/users/users.go`, move the body of `actions.CreateUser` into `(*Service).Create`. Keep hashing with `hash.Make`, defaulting empty name to username, optional email, `FirstOrCreate` by role name, and `user_roles` insert.

`Index` loads users `OrderByDesc("id").Limit(100)`, roles `OrderBy("name")`, permissions `OrderBy("name")`. Ignore a roles/permissions query error the same way the current handler ignores those two errors: return the users error, and use empty slices if roles or permissions fail.

`ToggleStatus` finds the user, flips `UserStatusActive` ↔ `UserStatusDisabled`, sets `UpdatedAt` with `date.Now`, sets `UpdatedBy` from `actorID`, and saves. Missing user returns the find error so the handler can `db.IsNotFound`.

In `services/services.go`:

```go
type Services struct {
	Users *users.Service
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Users: users.New(),
	}
}
```

- [ ] **Step 4: Thin the users handler, CLI, and seeder**

`handlers/admin/users/users.go`:
- `Index` calls `services.From(r).Users.Index(r)` and renders the same Inertia keys: `users`, `roles`, `permissions`.
- `Store` validates `CreateUserForm`, then `Users.Create` with `users.NewUser{Username, Name, Email, Password, RoleID}`.
- `ToggleStatus` parses the id, reads `models.CurrentUser(r)` for `actorID`, calls `Users.ToggleStatus`. Invalid id or `db.IsNotFound` → `404`.

`commands/user_create.go` and `database/seeders/legacy.go` call `services.From(ctx).Users.Create` with `users.NewUser`. Keep CLI validation as it is.

Delete `actions/users.go`. Confirm `rg "app/actions"` returns no matches.

- [ ] **Step 5: Run user tests**

Run: `go test ./tests/feature -run 'TestAdminCanCreateUserWithRole|TestAdminUserCreationRejectsDuplicateUsername|TestLegacySeederLoadsRolesReferenceAndAdmin|TestGuestCannotCreateUsers|TestUserWithoutUsersManageCannotCreateUsers|TestAdminCanToggleUserStatusAndDisabledUserCannotLogin' -count=1`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add services/users/users.go services/services.go handlers/admin/users/users.go commands/user_create.go database/seeders/legacy.go tests/feature/user_create_seeder_test.go
git add -u actions
git commit -m "$(cat <<'EOF'
refactor: move user create and admin user handlers onto Users service

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 2: Documents service for admin and public catalog

**Files:**
- Create: `services/documents/documents.go`
- Modify: `services/services.go`
- Modify: `handlers/admin/documents/documents.go`
- Modify: `handlers/public/documents/documents.go`
- Test: `tests/feature/admin_cms_test.go`
- Test: `tests/feature/public_site_test.go`

**Interfaces:**
- Consumes: `services.Services.Users` from Task 1; `search.QueryDocuments`, `search.RebuildDocumentVector`, `slug.Build`, `slug.EnsureUnique`, `storage.SafeKey`, `storage.Put`, `storage.Delete`.
- Produces:
  - `documents.New() *documents.Service`
  - `documents.AdminFilter` with `Q string`, `Type string`
  - `documents.WriteInput` with `DocumentTypeCode int16`, `Title`, `PublicationYear`, `RegulationNumber`, `TEU`, `Abstract string`, `IsPublished bool`
  - `documents.AttachmentInput` with `Title`, `Filename string`, `Content []byte`
  - `documents.AdminEditPage` with `Document models.Document`, `Regulation models.DocumentRegulation`, `Attachments []models.DocumentAttachment`, `VerificationNotes []models.VerificationNote`
  - `documents.PublicShowPage` with `Document models.Document`, `Regulation *models.DocumentRegulation`, `Publication *models.DocumentPublication`, `Decision *models.DocumentCourtDecision`, `Attachments []models.DocumentAttachment`, `Subjects []models.DocumentSubject`, `Abstracts []models.DocumentAbstract`, `Statuses []models.DocumentStatus`, `Relations []models.DocumentRelation`
  - `(*documents.Service).AdminIndex(ctx context.Context, filter documents.AdminFilter) ([]models.Document, error)`
  - `(*documents.Service).Create(ctx context.Context, in documents.WriteInput, userID *int64) (*models.Document, error)`
  - `(*documents.Service).AdminEdit(ctx context.Context, id int64) (documents.AdminEditPage, error)`
  - `(*documents.Service).Update(ctx context.Context, id int64, in documents.WriteInput, userID *int64) error`
  - `(*documents.Service).Delete(ctx context.Context, id int64, userID *int64) error`
  - `(*documents.Service).AddAttachment(ctx context.Context, documentID int64, in documents.AttachmentInput, userID *int64) error`
  - `(*documents.Service).DeleteAttachment(ctx context.Context, documentID, attachmentID int64) error`
  - `(*documents.Service).Publish(ctx context.Context, id int64, note string, userID *int64) error`
  - `(*documents.Service).PublicSearch(ctx context.Context, filter search.Filter) (search.Result, error)`
  - `(*documents.Service).PublicShow(ctx context.Context, slugOrID string, expectedTypeCode int16) (documents.PublicShowPage, error)`
  - `services.Services.Documents *documents.Service`

- [ ] **Step 1: Add duplicate-slug and view-count tests**

Append to `tests/feature/admin_cms_test.go` a test that logs in a superadmin the same way `TestAdminCmsAuthCrudUploadPublishAndFeedTrigger` does, then:

```go
func TestAdminDocumentCreateUniquifiesDuplicateSlugs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	superRole := models.Role{Name: "superadmin"}
	if err := model.Create(ctx, &superRole); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("user_roles").Insert(ctx, db.Values{
		"user_id": adminUser.ID,
		"role_id": superRole.ID,
	}); err != nil {
		t.Fatal(err)
	}

	form := url.Values{
		"document_type_code": {"1"},
		"title":              {"Peraturan Duplikat Slug"},
		"publication_year":   {"2026"},
		"regulation_number":  {"DUP-1/2026"},
	}
	client.ActingAs(&adminUser).Post("/admin/documents", form).AssertRedirect("/admin/documents")
	client.ActingAs(&adminUser).Post("/admin/documents", form).AssertRedirect("/admin/documents")

	docs, err := model.Query[models.Document]().WhereEq("title", "Peraturan Duplikat Slug").OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 2 {
		t.Fatalf("expected 2 documents, got %d", len(docs))
	}
	if docs[0].Slug == nil || docs[1].Slug == nil || *docs[0].Slug == "" || *docs[0].Slug == *docs[1].Slug {
		t.Fatalf("expected distinct slugs, got %#v %#v", docs[0].Slug, docs[1].Slug)
	}
}
```

Append to `tests/feature/public_site_test.go`:

```go
func TestPublicDocumentShowIncrementsViewCount(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	slug := "uu-view-count-2026"
	doc := models.Document{
		DocumentTypeCode: models.DocumentTypeRegulation,
		Title:            "UU View Count 2026",
		Slug:             &slug,
		IsPublished:      true,
	}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatal(err)
	}

	client.Get("/peraturan/uu-view-count-2026").AssertOK()
	client.Refresh(&doc)
	if doc.ViewCount != 1 {
		t.Fatalf("expected view_count 1, got %d", doc.ViewCount)
	}
}
```

- [ ] **Step 2: Run the new tests against current code**

Run: `go test ./tests/feature -run 'TestAdminDocumentCreateUniquifiesDuplicateSlugs|TestPublicDocumentShowIncrementsViewCount' -count=1`

Expected: PASS. Fix the tests if they do not match current behavior.

- [ ] **Step 3: Implement `documents.Service`**

Move the current admin and public handler bodies into the methods listed above. Keep:

- Admin index `ILIKE` filter on `title` and `teu`, optional type code, `OrderByDesc("id").Limit(50)`.
- Create/update/delete/publish transaction boundaries, regulation subtype writes, slug uniqueness, `search.RebuildDocumentVector`, and activity log rows.
- Update writes a slug only when the current slug is empty.
- Attachment add: `storage.SafeKey("dokumen", fmt.Sprintf("%d-%s", documentID, baseName))`, `storage.Put`, then insert `document_attachments`. Detect content type with `http.DetectContentType`.
- Attachment delete: missing attachment or `DocumentID != documentID` returns a not-found error. Delete the stored file when `FilePath` is set, then delete the row.
- Public search calls `search.QueryDocuments` with the filter the public handler builds today (`PublishedOnly: true`, `PerPage: 20`).
- Public show: published and not hidden; match slug, then numeric id; optional `document_type_code`; increment `view_count`; load attachments, subjects, abstracts, statuses, relations, and optional regulation/publication/decision rows. Missing document returns a not-found error.

`AdminEdit` returns the regulation row even when the select finds nothing, matching the current handler which ignores that error and still passes `regulation` to Inertia.

Wire `Documents: documents.New()` in `services.New`.

- [ ] **Step 4: Thin admin and public document handlers**

Admin handlers keep `DocumentForm` / `PublishForm` validation and path-id parsing. They pass `currentUserID(r)` into the service. `Create` still renders the empty form with no service call. `StoreAttachment` still binds the upload, requires a file, reads bytes, and passes `documents.AttachmentInput`. Redirects stay:

- store → `/admin/documents`
- update/publish/attachments → `/admin/documents/{id}/edit`
- destroy → `/admin/documents`

Public `renderIndex` builds `search.Filter` from the query and calls `Documents.PublicSearch`. Public `renderShow` calls `Documents.PublicShow` and renders the same Inertia keys: `document`, `regulation`, `publication`, `decision`, `attachments`, `subjects`, `abstracts`, `statuses`, `relations`.

- [ ] **Step 5: Run document tests**

Run: `go test ./tests/feature -run 'TestAdminCmsAuthCrudUploadPublishAndFeedTrigger|TestAdminDocumentCreateUniquifiesDuplicateSlugs|TestPublicSiteCatalogPUUNewsSitemapAndCommunity|TestPublicDocumentShowIncrementsViewCount|TestDocumentSearchAndSlugUniqueness' -count=1`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add services/documents/documents.go services/services.go handlers/admin/documents/documents.go handlers/public/documents/documents.go tests/feature/admin_cms_test.go tests/feature/public_site_test.go
git commit -m "$(cat <<'EOF'
refactor: move document admin and public flows onto Documents service

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 3: CMS and public news services

**Files:**
- Create: `services/cms/cms.go`
- Create: `services/news/news.go`
- Modify: `services/services.go`
- Modify: `handlers/admin/cms/cms.go`
- Modify: `handlers/public/news/news.go`
- Test: `tests/feature/admin_cms_test.go`

**Interfaces:**
- Consumes: `services.Services.Documents` from Task 2; `slug.Normalize`, `slug.EnsureUnique`, `slug.DefaultMaxLen`.
- Produces:
  - `cms.New() *cms.Service`
  - `cms.IndexPage` with `News []models.News`, `Settings []models.SiteSetting`, `Feedback []models.PublicFeedback`
  - `cms.NewsInput` with `Title`, `Body string`, `IsPublished bool`
  - `(*cms.Service).Index(ctx context.Context) (cms.IndexPage, error)`
  - `(*cms.Service).CreateNews(ctx context.Context, in cms.NewsInput) (*models.News, error)`
  - `(*cms.Service).UpdateSetting(ctx context.Context, key, value string) error`
  - `(*cms.Service).ApproveFeedback(ctx context.Context, id int64) error`
  - `news.New() *news.Service`
  - `(*news.Service).Index(ctx context.Context) ([]models.News, error)`
  - `(*news.Service).Show(ctx context.Context, slugOrID string) (models.News, error)`
  - `services.Services.CMS *cms.Service`
  - `services.Services.News *news.Service`

- [ ] **Step 1: Add the news-slug test**

```go
func TestAdminCanCreateNewsWithSlug(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	adminUser := client.Create(factories.User)
	superRole := models.Role{Name: "superadmin"}
	if err := model.Create(ctx, &superRole); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("user_roles").Insert(ctx, db.Values{
		"user_id": adminUser.ID,
		"role_id": superRole.ID,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).Post("/admin/cms/news", url.Values{
		"title":        {"Kegiatan Unik JDIH"},
		"body":         {"Isi berita."},
		"is_published": {"true"},
	}).AssertRedirect("/admin/cms")

	item, err := model.Query[models.News]().WhereEq("title", "Kegiatan Unik JDIH").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if item.Slug == nil || *item.Slug == "" {
		t.Fatal("expected generated news slug")
	}
}
```

- [ ] **Step 2: Run the new test against current code**

Run: `go test ./tests/feature -run TestAdminCanCreateNewsWithSlug -count=1`

Expected: PASS.

- [ ] **Step 3: Implement CMS and news services**

CMS `Index` loads the same three lists and limits as the current handler. Ignore list errors the way the current handler does, returning empty slices.

`CreateNews` inserts the article, then `slug.EnsureUnique(ctx, "news", slug.Normalize(title, slug.DefaultMaxLen), id)`. If slug generation fails, keep the current behavior: leave the row without failing the request. If it succeeds, save the slug.

`UpdateSetting` finds by key, updates value or creates the row.

`ApproveFeedback` sets status `approved`. Missing id returns not-found.

News `Index` returns published news ordered by `published_date` desc, then `id` desc.

News `Show` finds published by slug, then by numeric id. Missing returns not-found.

Wire `CMS` and `News` in `services.New`.

- [ ] **Step 4: Thin CMS and news handlers**

CMS `Index` renders `news`, `settings`, `feedback`. Writes call the CMS methods and redirect to `/admin/cms`. News handlers call `News.Index` / `News.Show` and keep pages `public/NewsIndex` and `public/NewsShow`.

- [ ] **Step 5: Run CMS and public tests**

Run: `go test ./tests/feature -run 'TestAdminCanCreateNewsWithSlug|TestAdminCmsAuthCrudUploadPublishAndFeedTrigger|TestPublicSiteCatalogPUUNewsSitemapAndCommunity' -count=1`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add services/cms/cms.go services/news/news.go services/services.go handlers/admin/cms/cms.go handlers/public/news/news.go tests/feature/admin_cms_test.go
git commit -m "$(cat <<'EOF'
refactor: move CMS and public news onto CMS and News services

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 4: Legislation service

**Files:**
- Create: `services/legislation/legislation.go`
- Modify: `services/services.go`
- Modify: `handlers/admin/legislation/legislation.go`
- Modify: `handlers/public/legislation/legislation.go`

**Interfaces:**
- Consumes: `slug.Build`, `slug.EnsureUnique`, `slug.DefaultMaxLen`.
- Produces:
  - `legislation.New() *legislation.Service`
  - `legislation.AdminIndexPage` with `Drafts []models.DraftRegulation`, `Requests []models.DraftRequest`
  - `legislation.DraftInput` with `Title`, `Year`, `Summary string`, `IsPublished bool`
  - `(*legislation.Service).AdminIndex(ctx context.Context) (legislation.AdminIndexPage, error)`
  - `(*legislation.Service).Create(ctx context.Context, in legislation.DraftInput) (*models.DraftRegulation, error)`
  - `(*legislation.Service).Delete(ctx context.Context, id int64) error`
  - `(*legislation.Service).PublicIndex(ctx context.Context) ([]models.DraftRegulation, error)`
  - `(*legislation.Service).PublicShow(ctx context.Context, slugOrID string) (models.DraftRegulation, error)`
  - `services.Services.Legislation *legislation.Service`

- [ ] **Step 1: Run existing legislation coverage**

Run: `go test ./tests/feature -run 'TestAdminCmsAuthCrudUploadPublishAndFeedTrigger|TestPublicSiteCatalogPUUNewsSitemapAndCommunity' -count=1`

Expected: PASS. These already hit `/admin/legislation`, `/pembentukan-puu`, and `/pembentukan-puu/ruu-keamanan-siber`.

- [ ] **Step 2: Implement `legislation.Service`**

`AdminIndex` loads drafts `OrderByDesc("id").Limit(50)` and requests `OrderByDesc("id").Limit(20)`. Current handler ignores the requests error; keep that.

`Create` inserts the draft, then unique slug on `draft_regulations` with `slug.Build(title, "", "", year, slug.DefaultMaxLen)`. If slug generation fails, keep current behavior: leave the row and do not fail the request.

`Delete` finds then deletes. Missing → not-found.

`PublicIndex` returns published drafts `OrderByDesc("id")`.

`PublicShow` finds published by slug, then numeric id.

Wire `Legislation: legislation.New()`.

- [ ] **Step 3: Thin admin and public legislation handlers**

Admin `Index` renders `drafts` and `requests`. `Store` validates `DraftForm`, calls `Create`, redirects `/admin/legislation`. `Destroy` maps not-found to `404`.

Public handlers keep `public/LegislationIndex` and `public/LegislationShow` with prop keys `drafts` and `draft`.

- [ ] **Step 4: Re-run legislation coverage**

Run: `go test ./tests/feature -run 'TestAdminCmsAuthCrudUploadPublishAndFeedTrigger|TestPublicSiteCatalogPUUNewsSitemapAndCommunity' -count=1`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add services/legislation/legislation.go services/services.go handlers/admin/legislation/legislation.go handlers/public/legislation/legislation.go
git commit -m "$(cat <<'EOF'
refactor: move legislation handlers onto Legislation service

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 5: Remaining read and community services

**Files:**
- Create: `services/reference/reference.go`
- Create: `services/dashboard/dashboard.go`
- Create: `services/reports/reports.go`
- Create: `services/home/home.go`
- Create: `services/pages/pages.go`
- Create: `services/community/community.go`
- Modify: `services/services.go`
- Modify: `handlers/admin/reference/reference.go`
- Modify: `handlers/admin/dashboard/dashboard.go`
- Modify: `handlers/admin/reports/reports.go`
- Modify: `handlers/public/home/home.go`
- Modify: `handlers/public/pages/pages.go`
- Modify: `handlers/public/community/community.go`

**Interfaces:**
- Consumes: `feed.Generate`, `feed.Options`.
- Produces:
  - `reference.New() *reference.Service`
  - `reference.IndexPage` with `DocumentTypes []models.DocumentType`, `LegalFields []models.LegalField`, `Languages []models.Language`, `Publishers []models.Publisher`, `Initiators []models.Initiator`
  - `(*reference.Service).Index(ctx context.Context) (reference.IndexPage, error)`
  - `(*reference.Service).CreateLegalField(ctx context.Context, name string) error`
  - `(*reference.Service).DeleteLegalField(ctx context.Context, id int64) error`
  - `dashboard.New() *dashboard.Service`
  - `dashboard.Page` with `Summary map[string]any`, `RecentLogs []models.ActivityLog`
  - `(*dashboard.Service).Index(ctx context.Context) (dashboard.Page, error)`
  - `reports.New() *reports.Service`
  - `reports.IndexPage` with `VerificationNotes []models.VerificationNote`, `ActivityLogs []models.ActivityLog`, `VisitorStats []models.VisitorStat`
  - `(*reports.Service).Index(ctx context.Context) (reports.IndexPage, error)`
  - `(*reports.Service).GenerateFeed(ctx context.Context) (count int, err error)`
  - `home.New() *home.Service`
  - `home.TypeCount` with `DocumentTypeCode int16` `json:"document_type_code"` and `Count int64` `json:"count"`
  - `home.Page` with `Counts []home.TypeCount`, `LatestDocs []models.Document`, `LatestNews []models.News`
  - `(*home.Service).Show(ctx context.Context) (home.Page, error)`
  - `pages.New() *pages.Service`
  - `(*pages.Service).Profile(ctx context.Context) ([]models.SiteSetting, error)`
  - `pages.YearStat` with `Year *string` `json:"year"` and `Count int64` `json:"count"`
  - `pages.StatisticsPage` with `ByYear []pages.YearStat`, `VisitorStats []models.VisitorStat`
  - `(*pages.Service).Statistics(ctx context.Context) (pages.StatisticsPage, error)`
  - `(*pages.Service).SitemapDocuments(ctx context.Context) ([]models.Document, error)`
  - `community.New() *community.Service`
  - `community.FeedbackInput` matching current `FeedbackForm` fields
  - `community.SurveyInput` with `SatisfactionOptionID int64`, `Comment *string`, `IPAddress string`
  - `(*community.Service).CreateFeedback(ctx context.Context, in community.FeedbackInput) error`
  - `(*community.Service).SurveyOptions(ctx context.Context) ([]models.SatisfactionOption, error)`
  - `(*community.Service).CreateSurvey(ctx context.Context, in community.SurveyInput) error`
  - Matching fields on `services.Services`: `Reference`, `Dashboard`, `Reports`, `Home`, `Pages`, `Community`

- [ ] **Step 1: Run existing coverage for these pages**

Run: `go test ./tests/feature -run 'TestAdminCmsAuthCrudUploadPublishAndFeedTrigger|TestPublicSiteCatalogPUUNewsSitemapAndCommunity' -count=1`

Expected: PASS. These already hit dashboard, reference, reports, feed generation, home, profile, statistics, sitemap, feedback, and survey.

- [ ] **Step 2: Implement the six services**

Move each current handler query into the method listed above. Keep current limits, ordering, ignored errors, and SQL:

- Dashboard counts: total documents, published documents, unpublished = total − published, draft regulations, users, pending feedback; recent logs `OrderByDesc("id").Limit(10)`. Summary map keys stay `total_documents`, `published_documents`, `unpublished_documents`, `draft_regulations`, `total_users`, `pending_feedback`.
- Reports: verification notes and activity logs `Limit(50)`; visitor stats `WhereNull("document_id").OrderByDesc("stat_date").Limit(30)`.
- `GenerateFeed` calls `feed.Generate(ctx, feed.Options{OutputKey: "feed/document.json"})` and returns the count.
- Home: published, not hidden documents grouped by `document_type_code`; latest 6 documents; latest 4 published news.
- Pages statistics: keep the current `publication_year` group query with `NULLS LAST` and `Limit(15)`.
- Sitemap: published, not hidden documents `OrderByDesc("id")`. The handler still builds XML and reads `config.From(r).App.URL`.
- Survey stores the IP passed in by the handler. Feedback status stays `pending`.

Wire all six in `services.New`.

- [ ] **Step 3: Thin the remaining handlers**

Each handler calls one service method and keeps the current Inertia page name, prop keys, redirects, and flash messages:

- Feedback: `/masukan-masyarakat`, `"Masukan Anda telah dikirim."`
- Survey: `/survey-kepuasan`, `"Terima kasih atas partisipasi survei Anda."`
- Reports feed JSON stays `{"status":"ok","count":<n>,"path":"feed/document.json"}`.
- Reference legal-field store/destroy still redirect `/admin/reference`.
- Feedback create stays an Inertia render with no service call. Survey create calls `SurveyOptions`.

- [ ] **Step 4: Re-run coverage**

Run: `go test ./tests/feature -run 'TestAdminCmsAuthCrudUploadPublishAndFeedTrigger|TestPublicSiteCatalogPUUNewsSitemapAndCommunity' -count=1`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add services/reference services/dashboard services/reports services/home services/pages services/community services/services.go handlers/admin/reference/reference.go handlers/admin/dashboard/dashboard.go handlers/admin/reports/reports.go handlers/public/home/home.go handlers/public/pages/pages.go handlers/public/community/community.go
git commit -m "$(cat <<'EOF'
refactor: move remaining admin and public handlers onto domain services

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 6: Handler data-access sweep and full verification

**Files:**
- Modify: any remaining handler that still queries the database
- Test: `tests/feature/*.go`

**Interfaces:**
- Consumes: all service methods produced in Tasks 1–5.
- Produces: handlers free of the data-access calls listed in Global Constraints.

- [ ] **Step 1: Grep handlers for leftover data access**

Run:

```bash
rg -n 'model\.(Query|Create|Save|Find|Delete)|db\.(Table|Select|SelectOne|Exec|Transaction)' handlers --glob '*.go'
```

Expected: no matches in handler function bodies. `model.Unique` and `model.Exists` inside `Rules()` methods are allowed. `handlers/auth/login.go` may still call `models.HasPermission`. `handlers/files/dokumen.go` may still use `models.CurrentUser` and `services/storage`.

If a match remains, move that call into the owning service from Tasks 1–5 and thin the handler.

- [ ] **Step 2: Confirm `actions` is gone and services are wired**

Run: `rg -n "app/actions" --glob '*.go'`

Expected: no matches.

Confirm `services/services.go` constructs all eleven fields: `Users`, `Documents`, `CMS`, `Reference`, `Legislation`, `Dashboard`, `Reports`, `Home`, `News`, `Pages`, `Community`.

- [ ] **Step 3: Format, vet, and run the full suite**

Run:

```bash
gofmt -w .
go vet ./...
go test ./...
```

Expected: `gofmt` makes no further diffs after the first run; `go vet` prints nothing; `go test ./...` exits 0.

Frontend pages are unchanged. Skip `npm run types:check` and the browser unless a handler change altered a page payload.

- [ ] **Step 4: Commit**

```bash
git add -u handlers services
git commit -m "$(cat <<'EOF'
refactor: keep HTTP handlers free of direct database access

EOF
)"
```

Skip this step unless the user asked to commit.

---

## Self-review notes

- Spec handler contract, eleven services, `CreateUser` move, Postgres stay, no repositories: Tasks 1–6.
- Review Focus items each have a test or grep in the owning task.
- Method names are locked here; the spec left names to the builder.
- Attachment bytes and survey IP are plain inputs so services never see `*web.Request`.
