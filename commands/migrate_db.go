package commands

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.laravel.com/config"
	"go.laravel.com/console"

	"app/services/migration"
)

type MigrateDB struct {
	sourceDSN string
	dryRun    bool
	only      string
	skip      string
	batchSize int
	truncate  bool
}

func (*MigrateDB) Name() string { return "ildis:migrate-db" }
func (*MigrateDB) Description() string {
	return "Migrate legacy Yii 2 MySQL database into PostgreSQL using COPY staging"
}

func (m *MigrateDB) Flags(flags *flag.FlagSet) {
	flags.StringVar(&m.sourceDSN, "source-dsn", "", "Legacy MySQL DSN (e.g. user:pass@tcp(127.0.0.1:3306)/ildis?parseTime=true)")
	flags.BoolVar(&m.dryRun, "dry-run", false, "Run migration inside a rolled-back transaction")
	flags.StringVar(&m.only, "only", "", "Comma-separated list of target tables to migrate")
	flags.StringVar(&m.skip, "skip", "", "Comma-separated list of target tables to skip")
	flags.IntVar(&m.batchSize, "batch-size", 500, "Rows per COPY batch")
	flags.BoolVar(&m.truncate, "truncate", false, "Truncate target tables before importing")
}

func (m *MigrateDB) Run(ctx context.Context, c *console.Console) error {
	if strings.TrimSpace(m.sourceDSN) == "" {
		return errors.New("--source-dsn is required")
	}

	mysqlDB, err := sql.Open("mysql", m.sourceDSN)
	if err != nil {
		return fmt.Errorf("open mysql source: %w", err)
	}
	defer mysqlDB.Close()

	pgDSN := config.From(ctx).Database.URL
	pgPool, err := pgxpool.New(ctx, pgDSN)
	if err != nil {
		return fmt.Errorf("open postgres target: %w", err)
	}
	defer pgPool.Close()

	opts := migration.DBOptions{
		DryRun:    m.dryRun,
		Only:      splitCSV(m.only),
		Skip:      splitCSV(m.skip),
		BatchSize: m.batchSize,
		Truncate:  m.truncate,
	}

	report, err := migration.RunDB(ctx, pgPool, mysqlDB, opts)
	if err != nil {
		return err
	}

	for _, t := range report.Tables {
		c.Line(fmt.Sprintf("%-28s source=%d upserted=%d skipped=%d warnings=%d",
			t.Table, t.SourceCount, t.UpsertedCount, t.SkippedCount, len(t.Warnings)))
	}
	for _, w := range report.Warnings {
		c.Warn(w)
	}

	if report.DryRun {
		c.Info("Dry-run completed (transaction rolled back).")
	} else {
		c.Success("Database migration completed.")
	}

	return nil
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
