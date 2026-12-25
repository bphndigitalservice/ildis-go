package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"app/services/feed"
)

type FeedGenerate struct {
	baseURL string
	disk    string
}

func (*FeedGenerate) Name() string        { return "feed:generate-document" }
func (*FeedGenerate) Description() string { return "Generate JDIHN document.json feed from published documents" }

func (f *FeedGenerate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&f.baseURL, "base-url", "", "Override APP_URL for generated links")
	flags.StringVar(&f.disk, "disk", "", "Target storage disk (defaults to FILESYSTEM_DISK)")
}

func (f *FeedGenerate) Run(ctx context.Context, c *console.Console) error {
	count, err := feed.Generate(ctx, feed.Options{
		BaseURL: f.baseURL,
		Disk:    f.disk,
	})
	if err != nil {
		return err
	}

	c.Successf("Generated feed/document.json with %d published documents.", count)
	return nil
}
