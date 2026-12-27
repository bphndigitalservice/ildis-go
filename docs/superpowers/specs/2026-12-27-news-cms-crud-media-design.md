# News CMS CRUD with media-library covers

Date: 2026-12-27

## Intent

`/admin/cms/news` gets the original ILDIS news workflow: list, view, create, edit, and delete. Covers are stored with [laravel-medialibrary-go](https://spatie.be/docs/laravel-medialibrary-go/v1/introduction), served as thumbnails, and shown on Inertia pages with blurhash placeholders and lazy loading.

Cover URLs use `cover`, not `sampul`.

## Why

The current news admin can list and create articles. It cannot view, edit, or delete them, and the body is a plain textarea. Covers live on `image_path` and are served at `/berita/{slug}/sampul`. The original ILDIS news admin is a full CRUD form: date, title, rich text, cover image, and publish status.

## Goals

- Staff with `cms.manage` can list, view, create, edit, and delete news.
- Create and edit collect published date, title, WYSIWYG body, optional cover, and publish/unpublish.
- New covers are attached to the `News` model through Media Library, with a `thumb` conversion and a blurhash.
- Public and admin Inertia pages lazy-load covers and show the blurhash until the file is ready.
- Unpublished covers stay hidden from the public.
- Existing `image_path` covers keep working.
- Public cover routes are `/berita/{slug}/cover` and `/berita/{slug}/cover/thumb`.

## Non-goals

- Editable slugs, excerpts, or news categories.
- Public disk URLs for media files.
- Migrating every legacy `image_path` file into the media table as part of this change.
- A news search form on the public `/berita` list.
- Restoring the old `/sampul` path as the canonical URL.

## Constraints

- Follow existing Laravel for Go handlers, Inertia pages, and shadcn admin forms such as document types.
- Pages stay free of ReUI except data-grid.
- UI copy stays Indonesian.
- Keep unpublished news and their covers out of public view.
- Keep serving legacy covers stored under `uploads/backend` via `image_path`.
- Media Library conversions run immediately on save so the thumbnail exists after redirect.
- Inertia has no Image component; a shared React image is used on Inertia pages.

## Architecture

News remains the `news` table and `models.News`. The model gains a Media Library morph-many relation and is registered with the package. A `cover` collection holds one image. A `thumb` conversion is generated for list and admin previews.

Media files stay on the application disk. Handlers stream them through app routes after checking publish state or `cms.manage`. Inertia props never include raw disk URLs.

If a news item has media in `cover`, that file is the cover. Otherwise the handler falls back to `image_path`.

The Media Library placeholder callback also writes a blurhash onto the media record as a custom property. If blurhash generation fails, the cover is still stored and served without a placeholder.

## Routes

Admin, behind auth and `cms.manage`:

- `GET /admin/cms/news` — list
- `GET /admin/cms/news/create` — create form
- `POST /admin/cms/news` — store
- `GET /admin/cms/news/{id}` — view
- `GET /admin/cms/news/{id}/edit` — edit form
- `PUT /admin/cms/news/{id}` — update
- `DELETE /admin/cms/news/{id}` — delete
- `GET /admin/cms/news/{id}/cover` — original cover, including drafts
- `GET /admin/cms/news/{id}/cover/thumb` — thumbnail, including drafts

Public:

- `GET /berita/{slug}/cover` — original, published only
- `GET /berita/{slug}/cover/thumb` — thumbnail, published only

`GET /berita/{slug}/sampul` redirects to `/berita/{slug}/cover`.

## Admin UI

The list stays on the records grid. Columns: thumbnail, date, title, status. Row actions: Lihat, Ubah, Hapus. Tambah Berita goes to the create page.

Create and edit are dedicated form pages. Fields: tanggal, judul, isi (existing WYSIWYG), gambar cover, status. Edit can keep or replace the current cover.

View is a read-only detail page with the same fields, plus Kembali, Ubah, and Hapus. Delete uses the existing confirm dialog.

After create or update, redirect to the view page.

## Cover display

Public news index, news show, and admin list/view/edit use one shared lazy image. Lists use the thumb URL. The article page uses the original. The component receives cover URL, optional thumb URL, and blurhash. While the file loads, the blurhash is shown. With no cover, the current title-on-beams fallback stays.

## Data flow

Create or update validates title, body, published date, publish flag, and an optional image. The news row is saved first. A new upload is attached to `cover`, replacing any previous media, then `thumb` and blurhash are generated. The slug is still generated from the title.

Index, view, and public pages load cover media and emit a cover payload: whether a cover exists, cover URL, thumb URL, and blurhash. Legacy `image_path` rows produce a cover URL and no blurhash.

Public cover routes resolve published news by slug or id, then stream media or the legacy file. Admin cover routes require `cms.manage` and may serve drafts.

Delete clears the `cover` collection, then deletes the news row.

## Error handling

Invalid forms redirect back with field errors for missing title, body, or date. A cover must be PNG, JPG, or WebP and at most 10 MB.

If media attach fails after a create, that news row is rolled back.

Cover routes return 404 when the news is missing, unpublished on a public URL, or has no cover file. A missing thumb falls back to the original when the original exists.

Guests hitting admin news pages go to login. Users without `cms.manage` get 403. A missing news id is 404.

## Testing

Feature tests cover:

- Guest redirect and 403 without `cms.manage`
- List, create, view, and edit pages for staff
- Create stores title, body, published date, slug, and publish flag
- Create with a cover stores media, generates a thumb, and records a blurhash
- Non-image covers are rejected
- Edit updates fields and can replace the cover
- Delete removes the news row and its media
- Public `/berita/{slug}/cover` and `/cover/thumb` serve published covers and 404 for drafts
- Admin cover routes can preview a draft; public routes cannot
- Legacy `image_path` covers still serve at the `cover` URL
- `/sampul` redirects to `/cover`

Existing news cover tests move from `sampul` to `cover`.
