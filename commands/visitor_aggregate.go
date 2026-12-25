package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"

	"app/services/visitor"
)

type VisitorAggregate struct {
	dateStr string
}

func (*VisitorAggregate) Name() string        { return "visitor:aggregate" }
func (*VisitorAggregate) Description() string { return "Rebuild visitor_stats rollups from visitor_logs" }

func (v *VisitorAggregate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&v.dateStr, "date", "", "Target date (YYYY-MM-DD, defaults to today UTC)")
}

func (v *VisitorAggregate) Run(ctx context.Context, c *console.Console) error {
	target := date.Now(ctx).UTC()
	if strings.TrimSpace(v.dateStr) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(v.dateStr))
		if err != nil {
			return fmt.Errorf("invalid --date %q: %w", v.dateStr, err)
		}
		target = parsed
	}

	if err := visitor.Aggregate(ctx, target); err != nil {
		return err
	}

	c.Successf("Aggregated visitor stats for %s.", target.Format("2006-01-02"))
	return nil
}
