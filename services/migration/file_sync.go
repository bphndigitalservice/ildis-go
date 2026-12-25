package migration

import (
	"context"
	"fmt"
	"io/fs"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"go.laravel.com/db"
	"golang.org/x/sync/errgroup"

	appstorage "app/services/storage"
)

type FileOptions struct {
	SourceRoot  string
	Disk        string
	DryRun      bool
	Overwrite   bool
	Concurrency int
	VerifyDB    bool
}

type FileReport struct {
	Copied           int
	Skipped          int
	Failed           int
	MissingInStorage []string
	Warnings         []string
}

type dirMapping struct {
	sourceRel string
	keyPrefix string
}

var legacyDirMappings = []dirMapping{
	{sourceRel: "common/dokumen", keyPrefix: "dokumen"},
	{sourceRel: "backend/web/uploads", keyPrefix: "uploads/backend"},
	{sourceRel: "frontend/web/uploads", keyPrefix: "uploads/frontend"},
	{sourceRel: "images", keyPrefix: "images"},
}

type fileWork struct {
	srcPath string
	key     string
	size    int64
}

func RunFiles(ctx context.Context, opts FileOptions) (FileReport, error) {
	if opts.Concurrency <= 0 {
		opts.Concurrency = 4
	}

	var report FileReport
	var jobs []fileWork

	for _, m := range legacyDirMappings {
		dir := filepath.Join(opts.SourceRoot, filepath.FromSlash(m.sourceRel))
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			report.Warnings = append(report.Warnings, fmt.Sprintf("source directory not found, skipped: %s", dir))
			continue
		}

		err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || strings.HasPrefix(d.Name(), ".") {
				return nil
			}
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
			key, err := appstorage.SafeKey(m.keyPrefix, filepath.ToSlash(rel))
			if err != nil {
				report.Warnings = append(report.Warnings, fmt.Sprintf("skipped unsafe path %q: %v", p, err))
				return nil
			}
			fi, err := d.Info()
			if err != nil {
				return err
			}
			jobs = append(jobs, fileWork{srcPath: p, key: key, size: fi.Size()})
			return nil
		})
		if err != nil {
			return report, fmt.Errorf("walk %s: %w", dir, err)
		}
	}

	var mu sync.Mutex
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(opts.Concurrency)

	for _, job := range jobs {
		g.Go(func() error {
			if !opts.Overwrite {
				exists, existingSize, err := appstorage.Exists(gctx, opts.Disk, job.key)
				if err != nil {
					mu.Lock()
					report.Failed++
					report.Warnings = append(report.Warnings, fmt.Sprintf("stat %s: %v", job.key, err))
					mu.Unlock()
					return nil
				}
				if exists && existingSize == job.size {
					mu.Lock()
					report.Skipped++
					mu.Unlock()
					return nil
				}
			}

			if opts.DryRun {
				mu.Lock()
				report.Copied++
				mu.Unlock()
				return nil
			}

			f, err := os.Open(job.srcPath)
			if err != nil {
				mu.Lock()
				report.Failed++
				report.Warnings = append(report.Warnings, fmt.Sprintf("open %s: %v", job.srcPath, err))
				mu.Unlock()
				return nil
			}
			defer f.Close()

			contentType := mime.TypeByExtension(filepath.Ext(job.key))
			if err := appstorage.Put(gctx, opts.Disk, job.key, f, contentType); err != nil {
				mu.Lock()
				report.Failed++
				report.Warnings = append(report.Warnings, fmt.Sprintf("put %s: %v", job.key, err))
				mu.Unlock()
				return nil
			}

			mu.Lock()
			report.Copied++
			mu.Unlock()
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return report, err
	}

	if opts.VerifyDB {
		missing, err := verifyDBFiles(ctx, opts.Disk)
		if err != nil {
			return report, err
		}
		report.MissingInStorage = missing
	}

	return report, nil
}

func verifyDBFiles(ctx context.Context, diskName string) ([]string, error) {
	queries := []struct {
		prefix string
		sql    string
	}{
		{"dokumen", `SELECT file_path FROM document_attachments WHERE file_path IS NOT NULL AND file_path <> ''`},
		{"dokumen", `SELECT fulltext_path FROM document_attachments WHERE fulltext_path IS NOT NULL AND fulltext_path <> ''`},
		{"dokumen", `SELECT file_path FROM document_abstracts WHERE file_path IS NOT NULL AND file_path <> ''`},
		{"uploads/backend", `SELECT image_path FROM news WHERE image_path IS NOT NULL AND image_path <> ''`},
		{"uploads/backend", `SELECT avatar_path FROM users WHERE avatar_path IS NOT NULL AND avatar_path <> ''`},
	}

	seen := map[string]bool{}
	var missing []string

	for _, q := range queries {
		paths, err := db.Select[string](ctx, q.sql)
		if err != nil {
			return nil, fmt.Errorf("verify db files (%s): %w", q.sql, err)
		}
		for _, p := range paths {
			key, err := appstorage.SafeKey(q.prefix, p)
			if err != nil {
				missing = append(missing, p)
				continue
			}
			if seen[key] {
				continue
			}
			seen[key] = true

			ok, _, err := appstorage.Exists(ctx, diskName, key)
			if err != nil {
				return nil, err
			}
			if !ok {
				missing = append(missing, key)
			}
		}
	}

	return missing, nil
}
