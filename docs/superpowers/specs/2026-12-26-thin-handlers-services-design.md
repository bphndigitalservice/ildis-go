# Thin handlers with concrete services

Date: 2026-12-26

## Intent

Handlers should do HTTP work only: read and validate the request, check the signed-in user, call a domain service, and return a page, redirect, JSON, or error. Domain rules and data access move into concrete services so CLI commands, seeders, and later architecture work can reuse the same operations.

The longer goals are room for hexagonal architecture and possible MySQL support. This change does not introduce ports, adapters, repository interfaces, or a second database.

## Why

Today most handlers query models and run transactions themselves. Creating a document, for example, inserts the row, writes the regulation subtype, builds a unique slug, rebuilds the search vector, and logs activity inside the handler. That makes the HTTP layer depend on PostgreSQL details and duplicates work that commands and seeders may also need.

The chosen first step is thin handlers backed by concrete services. Hexagonal ports and MySQL wait until they are actually needed. Repositories alone would not make MySQL work: search still depends on `tsvector`, `unaccent`, `ILIKE`, and trigram indexes, and visitor stats use `UNIQUE NULLS NOT DISTINCT`.

## Goals

- Every handler that currently loads or writes application data does so through a concrete service.
- A handler reads like a short HTTP summary: validate, authorize if needed, call one service method, return the response.
- Services own transactions, model queries, slug uniqueness, search rebuilds, file writes, and activity logging.
- Commands and seeders that create users call the same user service the admin form uses.
- Existing HTTP feature tests keep covering behavior. Pages, routes, and permissions stay the same.

## Non-goals

- Repository interfaces or mock-based handler tests.
- Hexagonal ports and adapters.
- MySQL support, dual drivers, or rewriting PostgreSQL search.
- Changing Inertia pages, URLs, or RBAC rules.
- Moving Laravel framework auth (`auth.AttemptThrottled`, session login) into a custom service.

## Anti-goals

- A handler that still calls `model.Query`, `model.Create`, `model.Save`, `model.Find`, `model.Delete`, `db.Table`, `db.Select`, or `db.Transaction`.
- A zero-field service that only wraps one model call and adds no domain meaning, when a single list query is the entire operation. Those list queries still move, so handlers stay free of data access.
- Putting request or session objects on a service. Services take `context.Context` and plain input values.

## Constraints

- Stay on Laravel for Go `v0.5.0` and the current PostgreSQL schema.
- Keep `services/services.go` as the wiring point: `Services`, `New`, and `From`.
- Keep existing packages `services/search`, `services/slug`, `services/storage`, `services/feed`, `services/visitor`, and `services/migration`. Domain services call them; they are not rewritten.
- Follow the installed services guide for `services.From(ctx)` in handlers, commands, and seeders.
- The framework guide prefers plain domain functions for stateless logic. This project is using concrete service types because that is the approach chosen in conversation. Record that as a project decision, not a framework default.
- Tests remain HTTP feature tests against the real database.

## Approaches

Three ways were considered for making handlers thin:

1. **Domain actions.** Handlers call functions such as `actions.CreateUser`. Smallest change, already used for user creation. Handlers still import many functions, and there is no single document or user service.
2. **Concrete services.** Each domain gets a service type, constructed in `services.New` and read with `services.From(r)`. Handlers stay HTTP-only. Services still use models. This is the chosen approach.
3. **Services plus concrete repositories.** Closer to hexagonal shape, but an extra layer before there is a second store.

Domain actions were rejected as the main pattern because the request was for a service boundary. Repositories were deferred because the current goal is thin handlers, not swappable storage.

## Design

### Handler contract

A handler may:

- Bind or validate input, read query structs, and read path values.
- Read `models.CurrentUser(r)` and pass the user id into a service.
- Call `services.From(r)` and one service method for the operation.
- Map a not-found result to `404`, a validation error to `web.Fail`, and success to Inertia, redirect, JSON, or a file response.

A handler may not open transactions or query the database.

Login, logout, and the welcome page stay as they are. They do not load application tables. File download stays in the files handler, which already delegates access checks and storage to `services/storage`. Permission middleware stays in `handlers/auth`.

### Service layout

`services.Services` gains one field per domain service:

- `Users`
- `Documents`
- `CMS`
- `Reference`
- `Legislation`
- `Dashboard`
- `Reports`
- `Home`
- `News`
- `Pages`
- `Community`

Each service lives in its own package under `services/`, matching `services/search` and `services/storage`:

```text
services/services.go
services/users/users.go
services/documents/documents.go
services/cms/cms.go
services/reference/reference.go
services/legislation/legislation.go
services/dashboard/dashboard.go
services/reports/reports.go
services/home/home.go
services/news/news.go
services/pages/pages.go
services/community/community.go
```

`services.New` constructs each service. The types are concrete structs. They may be empty if they hold no startup state. Handlers, commands, and seeders reach them only through `services.From(ctx)`.

Public and admin document flows share `services/documents`. Public news and admin CMS news share slug rules through the CMS or news service, not through the handler.

### What moves

| Current handler work | Service |
| --- | --- |
| User list, create, toggle status | `Users` |
| Admin document list, create, edit payload, update, delete, attachments, publish | `Documents` |
| Public document search, show, view-count increment, related rows | `Documents` |
| CMS news, settings, feedback approval, CMS index payload | `CMS` |
| Reference index and legal-field create/delete | `Reference` |
| Draft regulation list, create, delete; public legislation list/show | `Legislation` |
| Admin dashboard counts and recent logs | `Dashboard` |
| Reports index payload; feed generation stays a call into `services/feed` from the reports service or handler after the reports service exists | `Reports` |
| Public home counts and latest items | `Home` |
| Public news index and show | `News` |
| Profile, statistics, sitemap data | `Pages` |
| Feedback and survey writes | `Community` |

`actions.CreateUser` moves into `services/users`. `commands/user_create.go` and the legacy seeder call `services.From(ctx).Users.Create`. The `actions` package goes away if nothing else uses it.

Document create, update, delete, and publish keep their current transaction boundaries inside the documents service. Attachment upload still stores the file through `services/storage`, then writes the attachment row in the documents service.

### Inputs and errors

Handlers keep request form structs and validation rules. After validation, they pass a plain input value into the service. Services return models or view payloads, plus errors.

Not-found stays detectable with `db.IsNotFound`. Handlers turn that into `404`. Other errors go to `web.Fail`.

Services do not render Inertia or choose redirects.

### Testing

Keep the current feature tests. They already exercise login, user creation, document flows, and the public catalog through HTTP. After the move, those tests must still pass without changing URLs or page names.

Add a service-level test only when a service has domain rules that HTTP tests would not pin down clearly. Do not add repository fakes.

Verification after implementation: `gofmt`, `go vet ./...`, `go test ./...`. Frontend pages are unchanged, so a browser pass is needed only if a handler change alters a page payload.

## Left to the builder

- Exact method names on each service, as long as handlers stay free of data access.
- Whether a small read used by two handlers lives on one shared service method.
- How view payloads are typed, as long as Inertia props keep the same keys the pages already read.
- File splits inside a service package if one file grows large.

## Out of scope follow-ups

- Repository interfaces behind these services.
- MySQL migrations, search, and driver wiring.
- Changing the empty `actions` convention in project docs until the code move is done.
