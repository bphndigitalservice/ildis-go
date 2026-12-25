package commands

import (
	"context"
	"encoding/json"
	"flag"
	"os"
	"strings"

	"go.laravel.com/console"

	"app/services/feed"
)

type FeedExport struct {
	tipe      int
	typeID    int64
	dateField string
	from      string
	to        string
	output    string
	yes       bool
}

func (*FeedExport) Name() string        { return "feed:export-document" }
func (*FeedExport) Description() string { return "Export filtered JDIHN document feed to JSON" }

func (f *FeedExport) Flags(flags *flag.FlagSet) {
	flags.IntVar(&f.tipe, "tipe", 0, "Filter by document_type_code (1..4)")
	flags.Int64Var(&f.typeID, "type-id", 0, "Filter by document_type_id")
	flags.StringVar(&f.dateField, "date-field", "updated_at", "Date column: updated_at, created_at, enacted_date, promulgated_date")
	flags.StringVar(&f.from, "from", "", "Start date (YYYY-MM-DD)")
	flags.StringVar(&f.to, "to", "", "End date (YYYY-MM-DD)")
	flags.StringVar(&f.output, "output", "", "Local output file path (prints to stdout when omitted)")
	flags.BoolVar(&f.yes, "yes", false, "Overwrite output file without prompting")
}

func (f *FeedExport) Run(ctx context.Context, c *console.Console) error {
	items, err := feed.QueryItems(ctx, feed.Options{
		TypeCode:       int16(f.tipe),
		DocumentTypeID: f.typeID,
		DateField:      f.dateField,
		From:           f.from,
		To:             f.to,
	})
	if err != nil {
		return err
	}

	payload, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}

	if strings.TrimSpace(f.output) == "" {
		c.Line(string(payload))
		return nil
	}

	if err := os.WriteFile(f.output, payload, 0o644); err != nil {
		return err
	}

	c.Successf("Exported %d documents to %s.", len(items), f.output)
	return nil
}
