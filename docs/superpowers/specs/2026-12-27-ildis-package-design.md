# ILDIS Core Package Architecture Design

**Date:** 2026-12-27
**Status:** Draft (pending builder check and approval)
**Repository:** `github.com/bphndigitalservice/bphn-ildis-go`

---

## 1. Intent & Why

Today, `bphn-ildis-go` is a standalone Laravel for Go application (`module app`). Any open-source JDIH institution that wants to customize the public portal, add custom admin modules or fields, or integrate external APIs has to fork the entire repository and edit core files directly—making upstream updates painful and merge-conflict-prone.

This design extracts all core ILDIS backend and frontend functionality into a reusable **Laravel for Go package** paired with a **Bun-managed UI package**, housed in this single repository alongside a thin runnable reference app. Institutions can install ILDIS as a dependency, override or extend only what they need, and pull upstream core updates cleanly.

---

## 2. Goals, Non-Goals & Anti-Goals

### Goals
- **Clean package installation:** A host Laravel for Go application installs the Go module (`go get github.com/bphndigitalservice/bphn-ildis-go`) and UI package (`bun add @bphn/ildis-ui`), registers `ildis.New()` and `ildis.Users{}` in `bootstrap/app.go`, and gets a complete working JDIH site and admin CMS.
- **Public portal customization without forking:** Institutions can restyle or replace any individual public page (e.g. `Home`, `DocumentShow`) by placing a local file in `resources/js/pages/`, or disable core public routes and build their own frontend against exported ILDIS models and services.
- **Admin & backend extensibility:** Institutions can register custom admin routes, add sidebar links/sections via a Go startup builder (`ildis.For(app)`), reuse `<AdminLayout>` and core UI components inside the same Inertia SPA, add custom permissions, and hook into core services/models.
- **Single-repo maintainability:** Keep the Go package, UI package, and runnable reference app in `bphn-ildis-go` so Docker builds, native installs, CI, and end-to-end tests always verify the package and starter app together.
- **Bun as the JS toolchain:** Migrate the repository from `npm` to `bun` (`bun.lock`, workspaces, `bun run build`, `bun publish`, `oven/bun` in `Dockerfile`), while publishing standard ESM so host apps can still use Bun, npm, pnpm, or yarn.

### Non-Goals
- Multi-tenancy or running multiple JDIH institutions in a single database.
- Replacing Inertia + React with server-rendered `html/template` pages.
- Supporting public member accounts or physical-library circulation.
- Breaking existing product guarantees (unpublished document privacy, `/common/dokumen/{filename}` legacy URLs, Indonesian UI, WCAG 2.2 AA).

### Anti-Goals
- **Breaking existing deployments:** Existing `bphn-ildis-go` Docker/native deployments and existing PostgreSQL databases must continue to migrate and run without manual table surgery.
- **Fork-to-customize traps:** Common customizations (overriding a page, adding an admin menu item, toggling a route group, registering an extra permission) must never require copying core handlers or editing vendor files.
- **Dual-SPA friction:** Navigating between a core ILDIS page and a host-app custom page must not trigger full browser reloads or split CSS/theme state.

---

## 3. Constraints

1. **`go.laravel.com` v0.5.0 package capabilities:**
   - `laravel.Registrar` supports `Packages`, `Services`, `Web`, `API`, `Bare`, `Channels`, `Middleware`, `Views`, `ViewFuncs`, `Assets`, `Migrations`, `Seeders`, `Commands`, `Jobs`, `Workflows`, `Schedule`, `Listeners`, `Features`, `Errors`, `LogHandler`, and custom startup builders via `laravel.Builder[T](app)`.
   - `laravel.Registrar` does **not** register `Users` providers; host apps must wire `laravel.Users[ildis.User](ildis.Users{})` (or a custom provider) in `laravel.Options.Users`.
   - Packages can add shared Inertia props via `inertia.Share(r, key, value)` in middleware without replacing the host app's `inertia.Middleware`.
   - `Register` may be called more than once on the same package value (e.g. during test migration discovery), so it must be idempotent.
2. **Product & UI rules:**
   - Indonesian UI copy, WCAG 2.2 AA, username-based staff auth, unpublished document/file isolation, `/common/dokumen/{filename}` legacy file route.
   - All React UI remains free of ReUI components other than `data-grid` (`RecordsGrid`), built on installed shadcn/ui components.
3. **Database compatibility:**
   - Fresh host apps start with Laravel's default `users`, `sessions`, `cache`, and `jobs` migrations. Existing `bphn-ildis-go` deployments already have the existing migration history in `migrations`.
4. **Toolchain:**
   - Go 1.27, Bun 1.5+, Tailwind CSS v4, React 19, `@inertiajs/react` v3, `vite-plus` (verify `vp` compatibility under Bun during implementation; fall back to direct `vite` CLI only if `vp` hits a Bun incompatibility).

---

## 4. Approaches Considered

### Approach A: All-in-One Go Package (Embedded Prebuilt UI)
Core Go package embeds a prebuilt Vite `dist/` bundle via `app.Assets("ildis", ...)` and serves it from an embedded root view (`ildis::app`).
- **Pros:** Single `go get` install, zero Node/Bun required for default deployments, follows `go.laravel.com/docs/packages` embedded-asset guidance directly.
- **Cons:** Host apps cannot override a single React page or reuse `<AdminLayout>` inside one Inertia SPA; custom host React pages run in a separate bundle with full-page reloads between core and custom routes.

### Approach B: Paired Go Package + Bun/npm UI Package *(Selected)*
Core Go package (`laravel.Package`) renders namespaced Inertia component names (`ildis/public/*`, `ildis/admin/*`, `ildis/auth/*`, `ildis/setup/*`) and shares props via `inertia.Share`. A companion UI package (`@bphn/ildis-ui`, managed with Bun) exports all core pages, layouts, and components. The host app's `app.tsx` resolves local `resources/js/pages/` first and falls back to `@bphn/ildis-ui`.
- **Pros:** One seamless Inertia SPA across core and custom pages; override any single page by creating one local file; custom admin modules reuse `<AdminLayout>` directly; clean upgrades via `go get` + `bun update`.
- **Cons:** Two packages (Go module + JS package) to version together; host apps use a JS bundler (already standard for Laravel for Go + Inertia apps).

### Approach C: Embedded Prebuilt Admin Panel + App-Owned Public Portal
Core Go package embeds a standalone prebuilt admin UI under `/vendor/ildis/`, while public React pages live in the host app template.
- **Pros:** Institutions own public pages completely while admin is zero-maintenance.
- **Cons:** Adding custom React pages inside `/admin` is awkward across separate asset bundles, and maintaining two distinct Vite pipelines increases complexity.

### Repository Layout Choice
- **Single repo (Selected):** Keep `bphn-ildis-go` as one repository containing the Go package (`ildis/`), the Bun UI package (`packages/ui/`), and the thin root runnable app (`main.go`, `bootstrap/`, `resources/`, `Dockerfile`, `deploy/`).
- **Two repos (Rejected):** Splitting core into a separate `ildis-core` repo adds cross-repo release coordination overhead before the package API has stabilized.

---

## 5. Architecture & Design

### 5.1 Repository & Module Layout

Change `go.mod` from `module app` to `module github.com/bphndigitalservice/bphn-ildis-go`. Keeping `package main` at the repo root preserves `go build .`, `Dockerfile`, `deploy/native/install.sh`, and `laravel <command>` for standalone deployments, while external apps import `github.com/bphndigitalservice/bphn-ildis-go/ildis` (and exported subpackages).

```text
bphn-ildis-go/
├── go.mod                          # module github.com/bphndigitalservice/bphn-ildis-go
├── package.json                    # Bun workspace root (workspaces: ["packages/*"])
├── bun.lock
├── main.go                         # Thin runnable app entrypoint (embeds version manifest)
├── bootstrap/
│   ├── app.go                      # Thin host bootstrap wiring ildis.New() + ildis.Users{}
│   └── version.go
├── resources/                      # Thin host app shell (app.html, app.tsx, app.css, optional overrides)
├── database/
│   ├── migrations/                 # Host skeleton migrations (users, sessions, cache, jobs)
│   └── schema/
├── ildis/                          # Exported Laravel for Go package (package ildis)
│   ├── ildis.go                    # Package type, New(...), Config, Register(*laravel.Registrar)
│   ├── registry.go                 # Startup extension builder: ildis.For(app) / ildis.From(ctx)
│   ├── middleware.go               # Shared Inertia props middleware (site, visitor, nav, version)
│   ├── routes.go                   # Route group registration (public, admin, auth, setup, files, feed)
│   ├── models/                     # Exported domain models, User, Users, RBAC helpers & policies
│   ├── actions/                    # Exported reusable domain actions
│   ├── services/                   # Exported domain services (legislation, site, visitor, search, feed, storage, setup, migration, institution, slug)
│   ├── handlers/                   # Core HTTP handlers (internal or exported subpackages)
│   ├── commands/                   # Core console commands & schedule definition
│   ├── migrations/                 # Core ILDIS database migrations
│   └── seeders/                    # Core ILDIS seeders (including embedded legacy seed data)
├── packages/
│   └── ui/                         # @bphn/ildis-ui (Bun-managed, publishable ESM + TS package)
│       ├── package.json
│       ├── tsconfig.json
│       └── src/
│           ├── index.ts            # Main exports: resolveIldisPage, layouts, hooks, types
│           ├── pages/              # Core Inertia pages (public/*, admin/*, auth/*, setup/*, Error.tsx)
│           ├── components/         # AdminLayout, PublicLayout, ui/*, reui/data-grid, etc.
│           ├── hooks/
│           ├── lib/
│           ├── types/
│           └── styles/             # Shared theme CSS tokens imported by host app.css
├── tests/                          # Host app integration/feature tests
├── cmd/healthcheck/
├── Dockerfile                      # Updated to oven/bun for frontend build stage
└── deploy/
```

### 5.2 Go Package API (`ildis`)

#### Entry Point & Configuration

```go
package ildis

type Config struct {
    // Route group toggles (all default to true unless overridden via env or configure funcs)
    PublicRoutes bool // /, /dokumen, /peraturan, /monografi, /artikel, /putusan, /pembentukan-puu, /berita, /tentang-kami, /statistik, /masukan-masyarakat, /survey-kepuasan, /sitemap.xml
    AdminRoutes  bool // /admin/*
    AuthRoutes   bool // /login, /logout
    SetupRoutes  bool // /setup, /setup/test-mysql
    FileRoutes   bool // /common/dokumen/{filename}, /berita/{slug}/sampul
    FeedRoutes   bool // /feed/document.json

    // Route prefix overrides (defaults: "", "/admin")
    PublicPrefix string
    AdminPrefix  string

    // Feature toggles
    SetupWizardEnabled bool // env: APP_SETUP_WIZARD (default false)
    RegisterPermission bool // auto-register spatie/laravel-permission-go via app.Packages (default true)
    RegisterMigrations bool // register ILDIS migrations (default true)
    RegisterSeeders    bool // register ILDIS seeders (default true)
    RegisterCommands   bool // register ILDIS commands & schedule (default true)

    // Inertia component prefix (default "ildis", e.g. "ildis/public/Home", "ildis/admin/Dashboard")
    PagePrefix string

    // Optional version string exposed to Inertia props (defaults to package/build version)
    Version string
}

func New(configure ...func(*Config)) *Package
```

In `Register(app *laravel.Registrar) error`:
1. Read defaults from `app.Env()`, then apply `configure` callbacks (idempotently—resetting slices/fields on each call).
2. Register `ildis` service (`app.Services(p)`) and initialize the extension builder (`For(app)`) so `From(ctx)` never panics even when a host app adds no extensions.
3. If `cfg.RegisterPermission` is true, call `app.Packages(permission.New(func(c *permission.Config) { c.Before = models.AllowSuperAdmin }))`.
4. Register middleware via `app.Middleware`:
   - `auth.Session[models.User]{Username: "username"}` (if `cfg.AuthRoutes` or `cfg.AdminRoutes` is enabled)
   - `setup.RequireSetup{}` (if `cfg.SetupWizardEnabled`)
   - `ildis.ShareProps{}` — runs after the host app's `inertia.Middleware` (or is provided as a helper/middleware) to attach `site`, `version`, `auth.user`, `visitor`, `legislationTypes`, and `ildis.adminNav` via `inertia.Share(r, ...)`.
5. Register enabled route groups via `app.Web(...)`. Note: core routes must **not** register `route.Fallback(...)` so host apps remain free to define their own routes and fallback.
6. Register `migrations.All...`, `seeders.All...`, `commands.All...`, and `commands.Schedule` when enabled.

> **Middleware ordering note for `inertia.Middleware`:** In `go.laravel.com`, package `Middleware` callbacks run *before* the host application's `Options.Middleware`. Because `inertia.Share(r, ...)` requires `inertia.Middleware` to have already initialized request state on `r`, either:
> - The package registers a default `inertia.Middleware` in `Register` (which host apps can customize or replace), **or**
> - The package exposes `ildis.ShareProps` as middleware/helper and documents appending `inertia.Middleware` before it—Wait: if the package registers `inertia.Middleware{ErrorPage: pageName("Error")}` first and then appends `ildis.ShareProps{}`, a host app can simply append its own `Share` middleware after `ildis` without needing to configure `inertia.Middleware` at all (and can still override `inertia.Middleware` in `Options.Middleware` if desired). We should register `inertia.Middleware` + `ildis.ShareProps{}` in `ildis.Register` by default, with a `Config.RegisterInertia bool` toggle (default `true`) for host apps that want full manual control.

#### Host App Wiring (`bootstrap/app.go`)

A minimal host application looks like this:

```go
package bootstrap

import (
    laravel "go.laravel.com"
    "go.laravel.com/db"
    "go.laravel.com/db/postgres"

    "github.com/bphndigitalservice/bphn-ildis-go/ildis"
    "github.com/bphndigitalservice/bphn-ildis-go/ildis/models"
)

func Options() laravel.Options {
    return laravel.Options{
        Users: []laravel.UserProvider{
            laravel.Users[models.User](models.Users{}),
        },
        Packages: []laravel.Package{
            ildis.New(),
        },
        Register: func(app *laravel.Registrar) error {
            ildis.For(app).AddAdminNav(ildis.NavGroup{
                Label: "Ekstensi",
                Items: []ildis.NavItem{
                    {Label: "Integrasi JDIHN", Href: "/admin/custom/sync", Icon: "refresh-cw", Permission: "custom.sync"},
                },
            })
            return nil
        },
        Drivers:    []db.Driver{postgres.Driver},
        Migrations: migrations.All,
        Views:      resources.Views,
    }
}
```

### 5.3 Startup Extension Builder (`ildis.For(app)`)

Using `laravel.Builder[Registry](app)`, external packages and host apps can extend ILDIS during startup inside `Options.Register` or another package's `Register`:

- **Admin Navigation (`AddAdminNav`, `AddAdminNavItem`):** Append custom sidebar groups or items (with `Label`, `Href`, `Icon`, optional `Permission` gate) that are automatically filtered by the signed-in user's permissions and shared to `AdminLayout` via `ildis.adminNav`.
- **Public Navigation (`AddPublicNav`):** Append extra public navigation links alongside core catalog links, shared via `ildis.publicNav`.
- **Extra RBAC Permissions (`AddPermissions`):** Register custom permission names so RBAC seeding and the Admin Users/Roles UI know about them.
- **Extra Shared Props (`Share`):** Register additional per-request Inertia prop callbacks without touching core `ShareProps`.

### 5.4 Database Migrations & Backward Compatibility

1. **Skeleton vs. Domain tables:**
   - The host app owns Laravel's base migrations (`users`, `sessions`, `cache`, `jobs`).
   - `ildis/migrations` owns all ILDIS domain tables (`reference`, `documents`, `cms_and_analytics`, `rbac`, `document_group`, etc.) plus an idempotent `users` extension migration that adds ILDIS columns (`username`, `status`, `suspended_until`, `avatar_path`, `updated_by`, nullable `email` + partial unique index) only if missing.
2. **Existing `bphn-ildis-go` databases:**
   - Keep existing ILDIS migration names (`2026_12_01_000000_replace_legacy_rbac_tables` through `2026_12_27_095000_add_document_group_to_document_types`) unchanged so existing deployed databases don't re-run already-applied migrations.
   - The idempotent `users` column check ensures fresh Laravel apps get the extra `users` columns while existing `bphn-ildis-go` databases (which already have them from `0001_01_01_000000_create_users_table`) skip them cleanly.

### 5.5 Bun & UI Package (`packages/ui` → `@bphn/ildis-ui`)

#### Workspace & Package Manager Migration
- Replace `package-lock.json` with `bun.lock`.
- Configure root `package.json` with `"workspaces": ["packages/*"]` and update scripts (`bun run dev`, `bun run build`, `bun run check`, `bun run types:check`).
- Update `Dockerfile` frontend build stage from `node:24-alpine` + `npm ci` to `oven/bun:1-alpine` + `bun install --frozen-lockfile` + `bun run build`.
- Update `AGENTS.md`, `deploy/native/install.sh` (if it runs npm), and CI workflows to use Bun.

#### Package Exports (`packages/ui`)
`@bphn/ildis-ui` exports:
- **`pages` map & `resolveIldisPage(localPages)` helper:** Maps component names (`ildis/public/Home`, `ildis/admin/Dashboard`, etc.) to lazy-loaded React page components.
- **Layouts:** `AdminLayout` (reads `ildis.adminNav` from shared props to render host-registered sidebar items alongside core items), `PublicLayout`, `AdminPageHeader`, `BrandLogo`.
- **UI & shared primitives:** shadcn/ui components (`components/ui/*`), `RecordsGrid`, hooks (`useTheme`, etc.), and TypeScript types (`SharedProps`, document types, etc.).
- **Styles:** `@bphn/ildis-ui/styles.css` (base theme tokens & typography) so host apps import it in `resources/css/app.css` and add `@source "../../node_modules/@bphn/ildis-ui";` (Tailwind v4) so utility classes inside the package are compiled.

#### Local-First Page Resolution in Host Apps

In a host app's `resources/js/app.tsx`:

```tsx
import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { resolveIldisPage } from '@bphn/ildis-ui';

const localPages = import.meta.glob('./pages/**/*.tsx');

void createInertiaApp({
    resolve: resolveIldisPage(localPages),
    serverHead: true,
    progress: { color: '#F53003' },
});
```

Resolution order for a component name like `"ildis/public/Home"`:
1. Check `localPages['./pages/ildis/public/Home.tsx']` (exact override).
2. Check `localPages['./pages/public/Home.tsx']` (convenience override without prefix).
3. Fall back to `@bphn/ildis-ui`'s built-in page registry.
4. For host-only pages (e.g. `"custom/Sync"`), resolve directly from `localPages['./pages/custom/Sync.tsx']`.

### 5.6 Testing Strategy

- **Package unit/feature tests (`ildis/.../*_test.go`):** Use `laraveltest.New(t, laravel.Options{Packages: []laravel.Package{ildis.New()}, Users: ...})` so the package is tested independently through its public API, including route toggles, `ildis.For(app)` extensions, and migrations.
- **Host app feature tests (`tests/feature/`):** Continue running against `bootstrap.Options()` (which now mounts `ildis.New()`), proving zero regressions across all existing public, admin, auth, setup, file, and feed flows.
- **Frontend verification:** `bun run types:check`, `bun run check`, `bun run build` across both `packages/ui` and the root app.

---

## 6. Left to the Builder

- Exact Go package internal vs. exported split for `ildis/handlers/*` (handlers can live under `ildis/internal/handlers` unless direct handler reuse is needed; models, actions, and services must be exported).
- Exact build/packaging tool for `packages/ui` (either direct TypeScript source exports consumed by Vite or `bun build` / `tsc` emitting `dist/` + `.d.ts`—choose whichever works cleanest with Tailwind v4 `@source`, `@inertiajs/vite`, and `bun publish`).
- Whether `vite-plus` (`vp`) works smoothly under Bun 1.5 or needs minor script/config adjustments.
- Exact icon registry mapping for string icon names passed via `ildis.NavItem.Icon` in `AdminLayout`.
- Keeping `release-please-config.json` / changelog workflow aligned if/when `packages/ui` is versioned alongside the Go module.
