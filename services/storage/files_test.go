package storage_test

import (
	"testing"

	appstorage "app/services/storage"
)

func TestSafeKeyRejectsTraversalAndInvalidPaths(t *testing.T) {
	bad := []string{
		"",
		"   ",
		"../secret.pdf",
		"../../.env",
		"/etc/passwd",
		"a/../b.pdf",
		"a\\..\\b.pdf",
		"file\x00.pdf",
		".",
		"..",
	}

	for _, name := range bad {
		if key, err := appstorage.SafeKey("dokumen", name); err == nil {
			t.Errorf("expected SafeKey(%q) to fail, got %q", name, key)
		}
	}

	got, err := appstorage.SafeKey("dokumen", "uu-27-2024.pdf")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "dokumen/uu-27-2024.pdf" {
		t.Fatalf("expected %q, got %q", "dokumen/uu-27-2024.pdf", got)
	}

	// Already prefixed key should not double-prefix
	got, err = appstorage.SafeKey("dokumen", "dokumen/uu-27-2024.pdf")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "dokumen/uu-27-2024.pdf" {
		t.Fatalf("expected %q, got %q", "dokumen/uu-27-2024.pdf", got)
	}
}
