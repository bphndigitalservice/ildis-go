package migration_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/migration"
	appstorage "app/services/storage"
	"app/tests"
)

func TestFileSyncMappingIdempotencyDryRunAndVerifyDB(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	srcRoot := t.TempDir()
	files := map[string]string{
		"common/dokumen/uu-1.pdf":          "%PDF-1.4 sample",
		"backend/web/uploads/cover.jpg":    "JPEGDATA",
		"frontend/web/uploads/banner.png":  "PNGDATA",
		"images/logo.svg":                  "<svg/>",
	}
	for rel, content := range files {
		full := filepath.Join(srcRoot, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// 1. Dry-run reports planned copies without writing anything
	dryReport, err := migration.RunFiles(ctx, migration.FileOptions{
		SourceRoot:  srcRoot,
		Disk:        "local",
		DryRun:      true,
		Concurrency: 2,
	})
	if err != nil {
		t.Fatalf("dry-run RunFiles: %v", err)
	}
	if dryReport.Copied != 4 {
		t.Fatalf("expected 4 planned copies in dry-run, got %d", dryReport.Copied)
	}
	exists, _, err := appstorage.Exists(ctx, "local", "dokumen/uu-1.pdf")
	if err != nil || exists {
		t.Fatalf("expected dry-run not to write files, exists=%v err=%v", exists, err)
	}

	// 2. Real run copies all 4 mapped directories
	rep1, err := migration.RunFiles(ctx, migration.FileOptions{
		SourceRoot:  srcRoot,
		Disk:        "local",
		Concurrency: 4,
	})
	if err != nil {
		t.Fatalf("first RunFiles: %v", err)
	}
	if rep1.Copied != 4 || rep1.Skipped != 0 {
		t.Fatalf("expected copied=4 skipped=0, got copied=%d skipped=%d", rep1.Copied, rep1.Skipped)
	}
	for _, key := range []string{"dokumen/uu-1.pdf", "uploads/backend/cover.jpg", "uploads/frontend/banner.png", "images/logo.svg"} {
		ok, _, err := appstorage.Exists(ctx, "local", key)
		if err != nil || !ok {
			t.Fatalf("expected migrated key %q to exist on disk", key)
		}
	}

	// 3. Re-running without --overwrite skips identical-size files
	rep2, err := migration.RunFiles(ctx, migration.FileOptions{
		SourceRoot:  srcRoot,
		Disk:        "local",
		Concurrency: 4,
	})
	if err != nil {
		t.Fatalf("second RunFiles: %v", err)
	}
	if rep2.Copied != 0 || rep2.Skipped != 4 {
		t.Fatalf("expected copied=0 skipped=4 on idempotent rerun, got copied=%d skipped=%d", rep2.Copied, rep2.Skipped)
	}

	// 4. --verify-db flags missing DB-referenced files without failing sync
	doc := models.Document{DocumentTypeCode: models.DocumentTypeRegulation, Title: "Test Doc", IsPublished: true}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatal(err)
	}
	missingAttPath := "dokumen/missing-attachment.pdf"
	att := models.DocumentAttachment{DocumentID: doc.ID, Title: "Missing", FilePath: &missingAttPath, Status: 1}
	if err := model.Create(ctx, &att); err != nil {
		t.Fatal(err)
	}
	missingNewsImg := "uploads/backend/missing-news.jpg"
	news := models.News{PublishedDate: time.Now().UTC(), Title: "N", Body: "B", ImagePath: &missingNewsImg, IsPublished: true}
	if err := model.Create(ctx, &news); err != nil {
		t.Fatal(err)
	}
	missingAvatar := "uploads/backend/missing-avatar.png"
	u := client.Create(factories.User)
	u.AvatarPath = &missingAvatar
	if err := model.Save(ctx, &u); err != nil {
		t.Fatal(err)
	}

	rep3, err := migration.RunFiles(ctx, migration.FileOptions{
		SourceRoot: srcRoot,
		Disk:       "local",
		VerifyDB:   true,
	})
	if err != nil {
		t.Fatalf("verify-db RunFiles: %v", err)
	}
	if len(rep3.MissingInStorage) < 3 {
		t.Fatalf("expected at least 3 missing DB-referenced files, got %v", rep3.MissingInStorage)
	}
}
