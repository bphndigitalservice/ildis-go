package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
)

type MigrateAll struct {
	sourceDSN   string
	sourceRoot  string
	disk        string
	dryRun      bool
	overwrite   bool
	truncate    bool
	batchSize   int
	concurrency int
}

func (*MigrateAll) Name() string { return "ildis:migrate" }
func (*MigrateAll) Description() string {
	return "Run full ILDIS database and file migration with DB file verification"
}

func (m *MigrateAll) Flags(flags *flag.FlagSet) {
	flags.StringVar(&m.sourceDSN, "source-dsn", "", "Legacy MySQL DSN")
	flags.StringVar(&m.sourceRoot, "source-root", "", "Path to legacy Yii 2 ildis repository root")
	flags.StringVar(&m.disk, "disk", "", "Target filesystem disk (defaults to FILESYSTEM_DISK)")
	flags.BoolVar(&m.dryRun, "dry-run", false, "Dry-run both database and file migration")
	flags.BoolVar(&m.overwrite, "overwrite", false, "Overwrite existing files on target disk")
	flags.BoolVar(&m.truncate, "truncate", false, "Truncate target database tables before importing")
	flags.IntVar(&m.batchSize, "batch-size", 500, "Rows per COPY batch")
	flags.IntVar(&m.concurrency, "concurrency", 4, "Concurrent file upload workers")
}

func (m *MigrateAll) Run(ctx context.Context, c *console.Console) error {
	dbCmd := &MigrateDB{
		sourceDSN: m.sourceDSN,
		dryRun:    m.dryRun,
		batchSize: m.batchSize,
		truncate:  m.truncate,
	}
	if err := dbCmd.Run(ctx, c); err != nil {
		return err
	}

	filesCmd := &MigrateFiles{
		sourceRoot:  m.sourceRoot,
		disk:        m.disk,
		dryRun:      m.dryRun,
		overwrite:   m.overwrite,
		concurrency: m.concurrency,
		verifyDB:    true,
	}
	return filesCmd.Run(ctx, c)
}
