# shadcn UI with origin ILDIS layout

Date: 2026-12-26

## Intent

Replace the rewrite's hand-built Tailwind screens with shadcn/ui, arranged like the original ILDIS public site and admin. The person using the site should recognize the same regions: header and menus, home hero, catalog sidebar, document page columns, news list, footer, and admin sidebar. The visual treatment comes from shadcn, not from the original navy, gold, or AdminLTE skin.

## Why

The current pages are a simplified top bar and card lists. The original public site is a JDIH portal with a fixed header, dropdown menus, a search hero, collection counts, a news strip, a filter sidebar beside results, a two-column document page, and an institutional footer. The original admin is a left sidebar plus a top bar and a content area. shadcn is not installed. The request is to keep that arrangement and drop the original styling.

## Goals

- Every current public, login, and admin page uses shadcn components.
- Public and admin page regions match the original ILDIS layout described below.
- Current routes, features, form fields, and Inertia prop keys stay the same.
- shadcn supplies color, type, radius, and component look through its theme tokens.

## Non-goals

- Copying original colors, fonts, gold accents, AdminLTE red skin, or origin CSS.
- Restoring origin pages the rewrite folded into Profil (Sekilas Sejarah, Dasar Hukum, Visi, Misi, Struktur, SOP) as separate routes.
- Restoring guestbook.
- New search fields, new admin features, or a change to the services refactor.

## Anti-goals

- A generic marketing page that does not follow the origin regions.
- A pixel clone of Bootstrap or AdminLTE.
- Raw inputs, buttons, and cards left on pages after the swap.

## Constraints

- Stay on the existing Vite + React + TypeScript + Tailwind v4 frontend.
- Path alias `@/*` already points at `resources/js/*`.
- Install shadcn into this app. Do not create a second app.
- Use the official shadcn registry. Prefer the current default base and a named preset only as the CLI default; do not apply an origin-colored theme.
- Inertia `Link` stays for internal navigation. Forms stay on Inertia `useForm` or `<Form>`.
- Pages that already exist are the only pages to restyle.

## Approaches

1. **Pixel-clone origin CSS.** Same colors, type, and spacing as Yii views. Rejected: the request is layout, not styling.
2. **shadcn components in the origin regions.** Header, hero, sidebar, columns, footer, and admin shell match origin structure. Colors and component chrome come from shadcn tokens. Chosen.
3. **Restyle the current simplified pages only.** Fast, but the current pages do not have the origin header, hero, catalog sidebar, or footer regions.

## Design

### Public shell

`PublicLayout` becomes the origin shell:

- A fixed header. Logo and site name on the left. On wide screens, a menu with these items in this order: Beranda, Tentang Kami (dropdown whose only item is Profil), Jenis Dokumen (Peraturan, Monografi, Artikel, Putusan), Pembentukan PUU, Berita, Link Terkait (jdihn.go.id, bphn.go.id), Statistik.
- On small screens, the same menu opens from a header button in a sheet.
- A footer with three regions: institution name and contact drawn from existing site settings when those keys exist, a short link list (Dokumen, Berita, Statistik, Profil, Masukan Masyarakat, Survei Kepuasan), and a visitor-count row (today, this week, this month, this year) when the page already has those numbers. If the footer does not yet receive visitor stats, add them as shared props from data the app already stores. Do not add a new statistics feature.

### Home

One column, centered hero first, then the rest of the page:

- Hero: site title, institution line when a setting exists, one search field, and chips for Peraturan, Monografi, Artikel, and Putusan. Each chip shows the count the page already receives and links to that catalog.
- Below the hero: four collection cards in a row on wide screens, stacked on small screens, using the same four types and counts.
- Below that: the latest documents the page already receives, and a news strip of the latest news, with a link to the news index. Keep `latestDocs`.

### Catalog and news

Document index pages use two columns on wide screens: a sticky filter sidebar on the left, results on the right. The sidebar holds only the two filters the page already submits: keyword (`q`) and year (`year`). Do not add type, subject, legal field, legal status, author, or number controls. On small screens the sidebar collapses behind a toggle. Results stay a vertical list with type, number, year, and status when those fields exist, plus the existing total and paging.

News index stays a single list. Do not add a search sidebar or news search. News show is a single reading column.

### Document, legislation, profile, community

Document show uses two columns: the main column holds the title, type and status, a metadata grid, abstract, subjects, and related sections the page already renders. The side column holds attachments. Legislation index and show follow the same list-then-detail pattern as news, without inventing a sidebar the current page does not have filters for.

Profile stays one page and lists the existing settings. Feedback and survey stay single centered forms. Statistics stays one page with the existing year and visitor blocks.

### Login and admin

Login is a centered box: site mark, then username, password, remember, and submit. No AdminLTE background.

Admin uses a left sidebar and a top bar:

- Sidebar: app name, the current nav items in their current order, the signed-in name, a link to the public site, and logout. The sidebar collapses on small screens.
- Top bar: sidebar toggle and the page title.
- Content sits in the remaining area. Dashboard keeps the six summary figures and the recent activity list. Admin lists keep their current filters and tables. Forms keep their current fields.

### Styling

Use shadcn semantic tokens (`bg-background`, `text-foreground`, `bg-primary`, `text-muted-foreground`) and component variants. Do not port origin hex colors, the gold accent, Instrument Sans as a brand choice, or AdminLTE classes. Remove page-level one-off color classes as each page moves onto components.

## Left to the builder

- Exact shadcn preset name, as long as it is a stock preset and not recolored to match origin.
- Which shadcn primitives map onto each region, as long as the regions above stay.
- Whether the visitor footer reads shared props or is omitted until those props exist. Prefer shared props when the numbers are already in the database.

## Decisions after review

- News index has no search column.
- Catalog sidebar shows only keyword and year.
- Home keeps the latest-documents list under the collection cards, beside the news strip.

## Out of scope

- Backend services refactor.
- New public routes for origin Tentang Kami subpages.
- Guestbook.
