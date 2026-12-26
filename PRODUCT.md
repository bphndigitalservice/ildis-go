# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Primary users are public visitors who come to this JDIH site to find, read, and download published legal documents. They search by title, regulation number, or subject, browse by document type, and open a document to check metadata, abstract, status, and attachments.

Secondary users are institution staff. They sign in with a username and role-based permissions to catalogue, verify, and publish documents, manage legislation drafts, CMS content, reference data, users, and reports. Staff admin exists to keep the public catalog accurate.

## Product Purpose

This product is a JDIH (Jaringan Dokumentasi dan Informasi Hukum) website for a member institution. It publishes legal documentation so the public can retrieve it, and it gives staff a CMS to maintain that catalog.

Success means a visitor can locate a published regulation, monograph, article, or court decision and use its public files, while unpublished material stays out of public view.

## Positioning

A generic JDIH member-site template, not a single hardcoded institution brand. The institution name and contact details come from site settings. Neighboring products that ship one fixed agency identity, or that mix public catalog work with physical-library circulation, are a different product.

## Operating Context

Public visitors use the Indonesian-language site in a browser: home search, type catalogs (`/peraturan`, `/monografi`, `/artikel`, `/putusan`), document detail, legislation formation (`/pembentukan-puu`), news, profile, statistics, public feedback, and a satisfaction survey.

Staff work in `/admin` after `/login`. Typical jobs are document CRUD and attachments, publish/unpublish, legislation drafts, taxonomy, news and site settings, feedback moderation, user management, and visitor/JDIHN reports.

The site is a rewrite of the legacy Yii 2 ILDIS application. Public URLs are slug-based. Legacy file links at `/common/dokumen/{filename}` remain in use.

## Capabilities and Constraints

Confirmed capabilities:

- Public catalog and full-text search for four document types: Peraturan Perundang-undangan, Monografi Hukum, Artikel Hukum, and Putusan Pengadilan.
- Document detail with metadata, abstract, subjects, status, and attachments.
- Legislation-formation listing and detail, news, JDIH profile, visitor and document statistics, public feedback, and satisfaction survey.
- Staff authentication by username, RBAC roles (superadmin, Regulation Officer, Librarian, Coordinating Librarian, Library Head), and admin workflows for documents, legislation, reference data, CMS, users, and reports.
- Institution identity from site settings (`instansi` and footer contact keys). Seed data may still show the placeholder `JDIH NAMA INSTANSI`.
- File storage on local disk or S3-compatible object storage.
- A generated JDIHN `document.json` feed exists in the application. Future work is not required to treat feed-key compatibility as a confirmed product constraint unless that decision is reopened.

Confirmed constraints:

- Unpublished documents and their files stay hidden from the public. Only published document files may be served anonymously.
- Legacy file URLs at `/common/dokumen/{filename}` keep working.
- Public and admin UI copy stays in Indonesian.
- No public member accounts and no physical-library circulation in the current rewrite scope (from the migration design; not re-confirmed in interview).
- Staff login remains username-based in the current application (from the migration design; not re-confirmed in interview).

Open decisions:

- Official institution name for a given deployment, beyond the site-setting model.
- Whether JDIHN feed compatibility (`/feed/document.json`, `idData`, required JSON keys) is a durable product constraint.

## Brand Commitments

- Product and site language in the UI: JDIH, Jaringan Dokumentasi dan Informasi Hukum, and ILDIS in the admin shell.
- Institution name is a site setting, not a fixed product name.
- Public navigation includes related links to JDIHN (`https://jdihn.go.id/`) and BPHN (`https://bphn.go.id/`).
- Voice of the current UI is Indonesian and institutional.

## Evidence on Hand

- Application routes, pages, and models in this repository.
- Migration and layout specs: `docs/superpowers/specs/2026-12-20-ildis-go-migration-design.md`, `docs/superpowers/specs/2026-12-26-shadcn-ildis-layout-design.md`.
- Legacy seed content in `database/seeders/legacy/seed_data.sql`, including placeholder institution copy.
- Favicon at `public/favicon.ico`.
- No confirmed production institution name, logo pack, testimonials, press, or case studies in this repo. Do not fabricate them.

## Product Principles

1. Help the public find and read published legal documents first.
2. Keep unpublished documents and files out of public reach.
3. Preserve working legacy file links while the catalog uses modern public URLs.
4. Treat the institution as a configurable JDIH member, not a hardcoded brand.
5. Keep the interface in Indonesian and usable to WCAG 2.2 AA.

## Accessibility & Inclusion

The site must meet WCAG 2.2 AA.
