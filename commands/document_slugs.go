package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/services/slug"
)

type docSlugRow struct {
	ID               int64
	Title            string
	Slug             *string
	PublicationYear  *string
	DocumentTypeAbbr *string
	RegulationNumber *string
}

type DocumentBackfillSlugs struct {
	dryRun bool
}

func (*DocumentBackfillSlugs) Name() string        { return "document:backfill-slugs" }
func (*DocumentBackfillSlugs) Description() string { return "Populate missing documents.slug values" }

func (d *DocumentBackfillSlugs) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&d.dryRun, "dry-run", false, "Show planned updates without saving")
}

func (d *DocumentBackfillSlugs) Run(ctx context.Context, c *console.Console) error {
	updated, err := processDocumentSlugs(ctx, false, d.dryRun)
	if err != nil {
		return err
	}
	c.Successf("Backfilled slugs for %d documents.", updated)
	return nil
}

type DocumentNormalizeSlugs struct {
	dryRun bool
}

func (*DocumentNormalizeSlugs) Name() string { return "document:normalize-slugs" }
func (*DocumentNormalizeSlugs) Description() string {
	return "Regenerate missing or overly long (>60 char) document slugs for WAF safety"
}

func (d *DocumentNormalizeSlugs) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&d.dryRun, "dry-run", false, "Show planned updates without saving")
}

func (d *DocumentNormalizeSlugs) Run(ctx context.Context, c *console.Console) error {
	updated, err := processDocumentSlugs(ctx, true, d.dryRun)
	if err != nil {
		return err
	}
	c.Successf("Normalized slugs for %d documents.", updated)
	return nil
}

func processDocumentSlugs(ctx context.Context, includeLong, dryRun bool) (int, error) {
	where := "d.slug IS NULL OR d.slug = ''"
	if includeLong {
		where = "d.slug IS NULL OR d.slug = '' OR char_length(d.slug) > 60"
	}

	rows, err := db.Select[docSlugRow](ctx, `
		SELECT
			d.id,
			d.title,
			d.slug,
			d.publication_year,
			dt.abbreviation AS document_type_abbr,
			dr.regulation_number
		FROM documents d
		LEFT JOIN document_types dt ON dt.id = d.document_type_id
		LEFT JOIN document_regulations dr ON dr.document_id = d.id
		WHERE `+where+`
		ORDER BY d.id ASC
	`)
	if err != nil {
		return 0, err
	}

	updated := 0
	for _, r := range rows {
		abbr, num, year := "", "", ""
		if r.DocumentTypeAbbr != nil {
			abbr = *r.DocumentTypeAbbr
		}
		if r.RegulationNumber != nil {
			num = *r.RegulationNumber
		}
		if r.PublicationYear != nil {
			year = *r.PublicationYear
		}
		base := slug.Build(r.Title, abbr, num, year, slug.DefaultMaxLen)
		unique, err := slug.EnsureUnique(ctx, "documents", base, r.ID)
		if err != nil {
			return updated, err
		}
		if !dryRun {
			if _, err := db.Exec(ctx, `UPDATE documents SET slug = ? WHERE id = ?`, unique, r.ID); err != nil {
				return updated, err
			}
		}
		updated++
	}

	return updated, nil
}
