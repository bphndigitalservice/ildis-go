# shadcn UI with origin ILDIS layout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rebuild every current public, login, and admin screen with shadcn/ui, arranged like the original ILDIS regions, without copying origin colors or AdminLTE styling.

**Architecture:** Install shadcn into the existing Vite React app. Replace `PublicLayout` and `AdminLayout` with origin-shaped shells. Restyle each existing page onto shadcn components. Add shared Inertia props for footer site settings and visitor counts. Keep routes, form fields, and page prop keys.

**Tech Stack:** Laravel for Go Inertia React, Tailwind v4, shadcn/ui official registry, existing HTTP feature tests.

**Spec:** [2026-12-26-shadcn-ildis-layout-design.md](../specs/2026-12-26-shadcn-ildis-layout-design.md)

## Global Constraints

- Stay on the existing Vite + React + TypeScript + Tailwind v4 frontend.
- Path alias `@/*` already points at `resources/js/*`.
- Install shadcn into this app. Do not create a second app.
- Use the official shadcn registry. Prefer the current default base and a named preset only as the CLI default; do not apply an origin-colored theme.
- Inertia `Link` stays for internal navigation. Forms stay on Inertia `useForm` or `<Form>`.
- Pages that already exist are the only pages to restyle.
- Current routes, features, form fields, and Inertia prop keys stay the same.
- Do not copy origin hex colors, gold accents, AdminLTE classes, or origin CSS.
- News index has no search column. Catalog sidebar shows only keyword and year. Home keeps `latestDocs`.
- Do not restore guestbook or Tentang Kami sub-routes.
- `go test`, `npm`, and `npx` need a real environment; run them with full permissions.
- Commit a task only when the user has asked for commits.
- After UI changes, verify the affected pages in the browser on desktop and a narrow viewport.

## Review Focus

- A phone-width visit to `/` must still reach Beranda, Profil, Peraturan, Pembentukan PUU, Berita, and Statistik through the header menu button. Task 3 checks this in the browser.
- `/dokumen?q=tesla&year=2024` must still filter the catalog from the sidebar fields only. Task 5 keeps the existing query names and adds a feature assertion.
- `/berita` must list news and must not grow a search form. Task 6 asserts the Inertia page and that the response body does not add a news search field name.
- Home must still render `latestDocs`. Task 4 asserts that prop is present.
- When site-wide visitor rows exist, the public footer must show today, this week, this month, and this year counts. Task 2 adds that shared-prop test.

## File Structure

| Path | Responsibility |
| --- | --- |
| `components.json`, `resources/js/components/ui/*`, `resources/js/lib/utils.ts` | shadcn install output |
| `resources/css/app.css` | shadcn theme tokens plus existing Tailwind entry |
| `bootstrap/app.go` | Shared `site` and `visitor` props |
| `resources/js/components/PublicLayout.tsx` | Public header, mobile sheet, footer |
| `resources/js/components/AdminLayout.tsx` | Admin sidebar, top bar, content |
| `resources/js/pages/**/*.tsx` | Existing pages restyled onto shadcn |
| `tests/feature/public_site_test.go` | Shared props, catalog query, news list, home props |

---

### Task 1: Install shadcn

**Files:**
- Create: `components.json`, `resources/js/lib/utils.ts`, `resources/js/components/ui/*`
- Modify: `package.json`, `resources/css/app.css`, `resources/js/app.tsx` only if the CLI requires it

**Interfaces:**
- Consumes: existing `@/*` alias in `tsconfig.json`
- Produces: shadcn primitives importable as `@/components/ui/button` and the same pattern for `input`, `label`, `card`, `badge`, `separator`, `sheet`, `dropdown-menu`, `navigation-menu`, `sidebar`, `table`, `textarea`, `checkbox`, `select`, `field`, `pagination`, `collapsible`

- [ ] **Step 1: Confirm shadcn is not installed**

Run: `test ! -f components.json && echo missing`

Expected: `missing`

- [ ] **Step 2: Initialize shadcn in this repo**

Run from `/Users/finnarc/Repo/ildis-go`:

```bash
npx shadcn@latest init --yes
```

If the CLI asks for a template, choose Vite. Accept the CLI default base and a stock preset. Do not pass origin colors.

- [ ] **Step 3: Add the primitives this layout needs**

```bash
npx shadcn@latest add button input label card badge separator sheet dropdown-menu navigation-menu sidebar table textarea checkbox select field pagination collapsible
```

Read each added file. Fix imports to `@/components/ui/...` and `@/lib/utils` if the CLI left a different alias.

- [ ] **Step 4: Typecheck**

Run: `npm run types:check`

Expected: exit 0

- [ ] **Step 5: Commit**

```bash
git add components.json package.json package-lock.json resources/css/app.css resources/js/components/ui resources/js/lib
git commit -m "$(cat <<'EOF'
chore: install shadcn/ui primitives for the ILDIS layout

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 2: Shared footer props

**Files:**
- Modify: `bootstrap/app.go`
- Test: `tests/feature/public_site_test.go`

**Interfaces:**
- Consumes: `models.SiteSetting`, `models.VisitorStat`, `models.VisitorStatDaily` and the weekly/monthly/yearly constants
- Produces shared Inertia props:
  - `site`: `{ instansi, alamat, telepon, email }` strings, empty when the setting is missing. Read keys `instansi`, `kontak-alamat-footer`, `kontak-nomor-footer`, `kontak-email-footer`.
  - `visitor`: `{ today, week, month, year }` int64 unique visit counts for site-wide rows (`document_id` is null) for the current day, week, month, and year. Missing rows are `0`.

- [ ] **Step 1: Write the failing test**

Append to `tests/feature/public_site_test.go`:

```go
func TestPublicPagesShareSiteAndVisitorFooterProps(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	instansi := "JDIH Uji"
	setting := models.SiteSetting{Key: "instansi", Value: &instansi}
	if err := model.Create(ctx, &setting); err != nil {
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
		AssertProp("visitor.today", 7)
}
```

If `AssertProp` does not accept dotted keys, load the Inertia JSON and assert the same values.

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./tests/feature -run TestPublicPagesShareSiteAndVisitorFooterProps -count=1`

Expected: FAIL because `site` and `visitor` are not shared yet.

- [ ] **Step 3: Share the props from `share` in `bootstrap/app.go`**

Load the four site-setting keys and the four site-wide visitor rows. Keep existing `name`, `status`, and `auth` props.

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./tests/feature -run TestPublicPagesShareSiteAndVisitorFooterProps -count=1`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add bootstrap/app.go tests/feature/public_site_test.go
git commit -m "$(cat <<'EOF'
feat: share site and visitor props for the public footer

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 3: Public shell

**Files:**
- Modify: `resources/js/components/PublicLayout.tsx`

**Interfaces:**
- Consumes: Task 1 primitives; Task 2 `site` and `visitor` shared props
- Produces: `PublicLayout` with fixed header, origin menu order, mobile sheet, and three-region footer. Pages keep wrapping themselves in `PublicLayout`.

- [ ] **Step 1: Rebuild `PublicLayout`**

Header left: site name linking to `/`. Wide menu, in order: Beranda `/`; Tentang Kami dropdown with only Profil `/profil`; Jenis Dokumen dropdown with `/peraturan`, `/monografi`, `/artikel`, `/putusan`; Pembentukan PUU `/pembentukan-puu`; Berita `/berita`; Link Terkait with `https://jdihn.go.id/` and `https://bphn.go.id/`; Statistik `/statistik`.

Small screens: a header button opens a `Sheet` with the same items.

Footer: institution and contact from `site`; links Dokumen, Berita, Statistik, Profil, Masukan Masyarakat, Survei Kepuasan; visitor counts from `visitor` labeled Hari ini, Minggu ini, Bulan ini, Tahun ini.

Use Inertia `Link` for internal URLs. Use shadcn tokens only.

- [ ] **Step 2: Build and open the home page**

Run: `npm run types:check && npm run build`

Open `http://127.0.0.1:8000/` on a wide viewport and a narrow viewport. Confirm the menu order, that the narrow menu opens, and that the footer shows the three regions. Confirm `/buku-tamu` is still absent.

- [ ] **Step 3: Commit**

```bash
git add resources/js/components/PublicLayout.tsx
git commit -m "$(cat <<'EOF'
feat: rebuild the public shell with origin ILDIS regions

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 4: Home

**Files:**
- Modify: `resources/js/pages/public/Home.tsx`
- Test: `tests/feature/public_site_test.go`

**Interfaces:**
- Consumes: `PublicLayout`; home props `counts`, `latestDocs`, `latestNews`
- Produces: home with hero, collection cards, latest documents, and news strip

- [ ] **Step 1: Pin the home props**

In `TestPublicSiteCatalogPUUNewsSitemapAndCommunity`, after `client.Get("/").AssertOK().AssertInertia("public/Home")`, assert the page still has `counts`, `latestDocs`, and `latestNews`.

- [ ] **Step 2: Restyle home**

Hero: title, institution from shared `site.instansi` when non-empty, one search that `router.get('/dokumen', { q })`, chips for the four types with counts. Then four collection cards. Then latest documents and latest news. Keep existing href rules (`/{type}/{slug|id}` and `/berita/{slug|id}`).

- [ ] **Step 3: Verify**

Run: `go test ./tests/feature -run TestPublicSiteCatalogPUUNewsSitemapAndCommunity -count=1`

Expected: PASS

Open `/` and confirm hero, four cards, latest documents, and news are all present.

- [ ] **Step 4: Commit**

```bash
git add resources/js/pages/public/Home.tsx tests/feature/public_site_test.go
git commit -m "$(cat <<'EOF'
feat: restyle the public home to the origin region order

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 5: Catalog and document show

**Files:**
- Modify: `resources/js/pages/public/DocumentsIndex.tsx`
- Modify: `resources/js/pages/public/DocumentShow.tsx`
- Test: `tests/feature/public_site_test.go`

**Interfaces:**
- Consumes: `PublicLayout`; catalog props `heading`, `filters`, `result`; show props already used by `DocumentShow`
- Produces: catalog with keyword/year sidebar; document show with main column and attachment column

- [ ] **Step 1: Pin catalog query names**

```go
func TestPublicCatalogAcceptsKeywordAndYearQuery(t *testing.T) {
	client := tests.New(t)
	client.Get("/dokumen?q=tesla&year=2024").AssertOK().AssertInertia("public/DocumentsIndex")
}
```

- [ ] **Step 2: Run the test**

Run: `go test ./tests/feature -run TestPublicCatalogAcceptsKeywordAndYearQuery -count=1`

Expected: PASS on current handlers. This pins the query names before the restyle.

- [ ] **Step 3: Restyle catalog and show**

Catalog: left sidebar with only `q` and `year`, collapsing on small screens; right column with total, result list, and existing paging if the page already pages. Do not add other filters.

Show: main column for title, metadata, abstract, subjects, and other sections the page already renders; side column for attachments linking to `/common/dokumen/{filename}`.

- [ ] **Step 4: Verify**

Run: `go test ./tests/feature -run 'TestPublicCatalogAcceptsKeywordAndYearQuery|TestPublicSiteCatalogPUUNewsSitemapAndCommunity' -count=1`

Expected: PASS

Open `/peraturan` and `/peraturan/tesla`. Confirm sidebar filters and the two-column detail.

- [ ] **Step 5: Commit**

```bash
git add resources/js/pages/public/DocumentsIndex.tsx resources/js/pages/public/DocumentShow.tsx tests/feature/public_site_test.go
git commit -m "$(cat <<'EOF'
feat: restyle catalog and document pages to origin columns

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 6: Remaining public pages and login

**Files:**
- Modify: `resources/js/pages/public/NewsIndex.tsx`
- Modify: `resources/js/pages/public/NewsShow.tsx`
- Modify: `resources/js/pages/public/LegislationIndex.tsx`
- Modify: `resources/js/pages/public/LegislationShow.tsx`
- Modify: `resources/js/pages/public/Profile.tsx`
- Modify: `resources/js/pages/public/Statistics.tsx`
- Modify: `resources/js/pages/public/Feedback.tsx`
- Modify: `resources/js/pages/public/Survey.tsx`
- Modify: `resources/js/pages/auth/Login.tsx`
- Modify: `resources/js/pages/Error.tsx`
- Test: `tests/feature/public_site_test.go`

**Interfaces:**
- Consumes: `PublicLayout` and Task 1 primitives
- Produces: remaining public pages and login on shadcn, with news as a single list

- [ ] **Step 1: Pin news as a list without search**

After the existing `/berita` assertion, fail if the Inertia payload or page is expected to include a news search query. Keep `AssertInertia("public/NewsIndex")`.

- [ ] **Step 2: Restyle the pages**

News index: heading plus list, no sidebar. News show: one reading column. Legislation index and show: list then detail, no new sidebar. Profile: settings list. Statistics: existing year and visitor blocks. Feedback and survey: centered forms with the current fields and flash/status text. Login: centered box, username, password, remember, submit, current error display. Error page: status and message using shadcn tokens.

- [ ] **Step 3: Verify**

Run: `go test ./tests/feature -run 'TestPublicSiteCatalogPUUNewsSitemapAndCommunity|TestLoginWithUsernameSucceeds' -count=1`

Expected: PASS

Open `/berita`, `/profil`, `/statistik`, `/masukan-masyarakat`, `/survey-kepuasan`, and `/login`. Confirm news has no search column and the other pages keep their current fields.

- [ ] **Step 4: Commit**

```bash
git add resources/js/pages/public resources/js/pages/auth/Login.tsx resources/js/pages/Error.tsx tests/feature/public_site_test.go
git commit -m "$(cat <<'EOF'
feat: restyle remaining public pages and login with shadcn

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 7: Admin shell and admin pages

**Files:**
- Modify: `resources/js/components/AdminLayout.tsx`
- Modify: `resources/js/pages/admin/Dashboard.tsx`
- Modify: `resources/js/pages/admin/documents/Index.tsx`
- Modify: `resources/js/pages/admin/documents/Form.tsx`
- Modify: `resources/js/pages/admin/legislation/Index.tsx`
- Modify: `resources/js/pages/admin/reference/Index.tsx`
- Modify: `resources/js/pages/admin/cms/Index.tsx`
- Modify: `resources/js/pages/admin/users/Index.tsx`
- Modify: `resources/js/pages/admin/reports/Index.tsx`

**Interfaces:**
- Consumes: Task 1 `sidebar` and related primitives; current admin nav items and page props
- Produces: admin sidebar + top bar; every admin page on shadcn with the same fields and actions

- [ ] **Step 1: Rebuild `AdminLayout`**

Sidebar items, in current order: Dashboard `/admin`, Dokumen Hukum `/admin/documents`, Pembentukan PUU `/admin/legislation`, Data Referensi `/admin/reference`, CMS & Berita `/admin/cms`, Pengguna & RBAC `/admin/users`, Laporan & Feed `/admin/reports`. Show signed-in name, Lihat Situs `/`, and Keluar posting `/logout`. Top bar has the sidebar toggle and page title. Collapse the sidebar on small screens.

- [ ] **Step 2: Restyle admin pages**

Keep every current field, filter, table column, and action. Dashboard keeps the six summary figures and recent activity. Documents keep create, edit, upload, publish, and delete. CMS keeps news, settings, and feedback approval. Users keep create and toggle status.

- [ ] **Step 3: Verify**

Run: `go test ./tests/feature -run 'TestAdminCmsAuthCrudUploadPublishAndFeedTrigger|TestAdminCanCreateUserWithRole' -count=1`

Expected: PASS

Sign in as `admin` / `password`. Open each admin nav item. Confirm the sidebar, title bar, and that create/filter actions still work. Repeat the sidebar check on a narrow viewport.

- [ ] **Step 4: Commit**

```bash
git add resources/js/components/AdminLayout.tsx resources/js/pages/admin
git commit -m "$(cat <<'EOF'
feat: restyle admin shell and pages with shadcn

EOF
)"
```

Skip this step unless the user asked to commit.

---

### Task 8: Sweep and full verification

**Files:**
- Modify: any remaining page still using raw inputs, buttons, or one-off slate color classes
- Test: `tests/feature/*.go`

**Interfaces:**
- Consumes: Tasks 1–7
- Produces: no leftover hand-built page chrome on the restyled screens

- [ ] **Step 1: Find leftover raw controls**

Run:

```bash
rg -n '<input|<button|<textarea' resources/js/pages resources/js/components --glob '*.tsx'
```

Expected: matches only inside `resources/js/components/ui`, or none in pages. Replace leftover page-level raw controls with the Task 1 primitives.

- [ ] **Step 2: Run the suite and frontend checks**

```bash
gofmt -w bootstrap/app.go tests/feature/public_site_test.go
go test ./...
npm run types:check
npm run build
```

Expected: all exit 0.

`npm run check` may still fail on older files and the missing `@tsrs/darwin-arm64` binary. Fix format only on files this plan changed.

- [ ] **Step 3: Browser pass**

Walk `/`, `/dokumen`, `/peraturan/tesla`, `/berita`, `/profil`, `/login`, `/admin`, and `/admin/documents` on desktop and a narrow viewport. Confirm origin regions, shadcn look, and that guestbook stays gone.

- [ ] **Step 4: Commit**

```bash
git add resources/js
git commit -m "$(cat <<'EOF'
feat: finish the shadcn restyle of remaining page chrome

EOF
)"
```

Skip this step unless the user asked to commit.
