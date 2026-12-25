package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"go.laravel.com/console"

	"app/services/migration"
)

type MigrateFiles struct {
	sourceRoot  string
	disk        string
	dryRun      bool
	overwrite   bool
	concurrency int
	verifyDB    bool
}

func (*MigrateFiles) Name() string { return "ildis:migrate-files" }
func (*MigrateFiles) Description() string {
	return "Sync legacy ILDIS uploaded files to the configured Laravel for Go storage disk"
}

func (m *MigrateFiles) Flags(flags *flag.FlagSet) {
	flags.StringVar(&m.sourceRoot, "source-root", "", "Path to legacy Yii 2 ildis repository root")
	flags.StringVar(&m.disk, "disk", "", "Target filesystem disk (defaults to FILESYSTEM_DISK)")
	flags.BoolVar(&m.dryRun, "dry-run", false, "Report planned file copies without writing")
	flags.BoolVar(&m.overwrite, "overwrite", false, "Overwrite existing files even when sizes match")
	flags.IntVar(&m.concurrency, "concurrency", 4, "Concurrent upload workers")
	flags.BoolVar(&m.verifyDB, "verify-db", false, "Cross-check DB-referenced files against target storage")
}

func (m *MigrateFiles) Run(ctx context.Context, c *console.Console) error {
	if strings.TrimSpace(m.sourceRoot) == "" {
		return errors.New("--source-root is required")
	}

	rep, err := migration.RunFiles(ctx, migration.FileOptions{
		SourceRoot:  m.sourceRoot,
		Disk:        m.disk,
		DryRun:      m.dryRun,
		Overwrite:   m.overwrite,
		Concurrency: m.concurrency,
		VerifyDB:    m.verifyDB,
	})
	if err != nil {
		return err
	}

	c.Line(fmt.Sprintf("copied=%d skipped=%d failed=%d missing_in_storage=%d",
		rep.Copied, rep.Skipped, rep.Failed, len(rep.MissingInStorage)))

	for _, w := range rep.Warnings {
		c.Warn(w)
	}
	for _, miss := range rep.MissingInStorage {
		c.Warn("missing in storage: " + miss)
	}

	if m.dryRun {
		c.Info("File migration dry-run completed.")
	} else {
		c.Success("File migration completed.")
	}

	return nil
}
