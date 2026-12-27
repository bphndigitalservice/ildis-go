package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/url"
	"path"
	"path/filepath"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	laravelstorage "go.laravel.com/storage"

	"app/models"
)

// NewsCoverDir also holds the covers imported from the legacy backend uploads.
const NewsCoverDir = "uploads/backend"

var ErrInvalidKey = errors.New("storage: invalid file key")

func DocumentBaseName(filename string) string {
	name := path.Base(strings.TrimSpace(filename))
	if name == "" || name == "." || name == "/" {
		return ""
	}
	return name
}

func DocumentURL(filename string) string {
	name := DocumentBaseName(filename)
	if name == "" {
		return ""
	}
	return "/common/dokumen/" + url.PathEscape(name)
}

func SafeKey(prefix, name string) (string, error) {
	if strings.ContainsRune(name, '\x00') || strings.ContainsRune(prefix, '\x00') {
		return "", ErrInvalidKey
	}

	raw := strings.TrimSpace(name)
	if raw == "" || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "\\") || strings.Contains(raw, "\\") {
		return "", ErrInvalidKey
	}

	for _, seg := range strings.Split(raw, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", ErrInvalidKey
		}
	}

	cleanPrefix := strings.Trim(strings.TrimSpace(prefix), "/")
	cleanName := path.Clean(raw)
	if cleanName == "." || cleanName == ".." || strings.HasPrefix(cleanName, "/") || strings.HasPrefix(cleanName, "../") {
		return "", ErrInvalidKey
	}

	if cleanPrefix == "" {
		return cleanName, nil
	}
	if strings.HasPrefix(cleanName, cleanPrefix+"/") {
		return cleanName, nil
	}

	return cleanPrefix + "/" + cleanName, nil
}

func Disk(ctx context.Context, diskName string) *laravelstorage.Disk {
	if strings.TrimSpace(diskName) == "" {
		return laravelstorage.From(ctx)
	}

	return laravelstorage.Use(diskName)
}

func Put(ctx context.Context, diskName, key string, r io.Reader, _ string) error {
	clean, err := SafeKey("", key)
	if err != nil {
		return err
	}

	return Disk(ctx, diskName).WriteStream(ctx, clean, r)
}

func Open(ctx context.Context, diskName, key string) (io.ReadCloser, string, error) {
	clean, err := SafeKey("", key)
	if err != nil {
		return nil, "", err
	}

	d := Disk(ctx, diskName)
	f, err := d.ReadStream(ctx, clean)
	if err != nil {
		return nil, "", err
	}

	contentType := mime.TypeByExtension(filepath.Ext(clean))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	return f, contentType, nil
}

func Exists(ctx context.Context, diskName, key string) (bool, int64, error) {
	clean, err := SafeKey("", key)
	if err != nil {
		return false, 0, err
	}

	meta, err := Disk(ctx, diskName).Stat(ctx, clean)
	if errors.Is(err, fs.ErrNotExist) {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, err
	}

	return true, meta.Size, nil
}

func Delete(ctx context.Context, diskName, key string) error {
	clean, err := SafeKey("", key)
	if err != nil {
		return err
	}

	return Disk(ctx, diskName).Delete(ctx, clean)
}

type fileDocStatus struct {
	IsPublished bool
}

func CanAccessDocumentFile(ctx context.Context, filename string, user *models.User) (allowed bool, found bool, err error) {
	key, err := SafeKey("dokumen", filename)
	if err != nil {
		return false, false, err
	}
	base := path.Base(key)

	rows, err := db.Select[fileDocStatus](ctx, `
		SELECT d.is_published
		FROM documents d
		WHERE EXISTS (
			SELECT 1 FROM document_attachments da
			WHERE da.document_id = d.id
			  AND (da.file_path IN (?, ?) OR da.fulltext_path IN (?, ?))
		)
		OR EXISTS (
			SELECT 1 FROM document_abstracts ab
			WHERE ab.document_id = d.id
			  AND ab.file_path IN (?, ?)
		)
	`, key, base, key, base, key, base)
	if err != nil {
		return false, false, fmt.Errorf("storage: lookup document file access: %w", err)
	}

	for _, row := range rows {
		if row.IsPublished {
			return true, true, nil
		}
	}

	if len(rows) > 0 {
		if user == nil {
			return false, true, nil
		}

		ok, err := models.HasAnyPermission(ctx, user, "documents.view", "documents.manage")
		return ok, true, err
	}

	publicAsset, err := isPublicSiteAsset(ctx, base)
	if err != nil {
		return false, false, err
	}
	if publicAsset {
		return true, true, nil
	}

	if user != nil {
		ok, err := models.HasAnyPermission(ctx, user, "documents.view", "documents.manage")
		return ok, false, err
	}
	return false, false, nil
}

func IncrementDocumentDownloadCount(ctx context.Context, filename string) error {
	key, err := SafeKey("dokumen", filename)
	if err != nil {
		return err
	}
	base := path.Base(key)

	_, err = db.Exec(ctx, `
		UPDATE documents d
		SET download_count = download_count + 1
		WHERE d.is_published = true
		  AND d.is_hidden = false
		  AND (
			EXISTS (
				SELECT 1 FROM document_attachments da
				WHERE da.document_id = d.id
				  AND (da.file_path IN (?, ?) OR da.fulltext_path IN (?, ?))
			)
			OR EXISTS (
				SELECT 1 FROM document_abstracts ab
				WHERE ab.document_id = d.id
				  AND ab.file_path IN (?, ?)
			)
			OR d.abstract IN (?, ?)
		  )
	`, key, base, key, base, key, base, key, base)
	if err != nil {
		return fmt.Errorf("storage: increment document download count: %w", err)
	}
	return nil
}

var PublicSiteAssetKeys = []string{
	"logo-header",
	"strukturjdih",
	"strukturbaghukum",
	"sop",
}

func isPublicSiteAsset(ctx context.Context, filename string) (bool, error) {
	settings, err := model.Query[models.SiteSetting]().
		WhereIn("key", PublicSiteAssetKeys).
		Get(ctx)
	if err != nil {
		return false, fmt.Errorf("storage: lookup site assets: %w", err)
	}

	for _, setting := range settings {
		if setting.Value != nil && DocumentBaseName(*setting.Value) == filename {
			return true, nil
		}
	}

	return false, nil
}
