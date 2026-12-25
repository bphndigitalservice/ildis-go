package slug_test

import (
	"strings"
	"testing"

	"app/services/slug"
)

func TestSlugBuildNormalizesAndTruncates(t *testing.T) {
	got := slug.Build(
		"Undang-Undang tentang Pemerintahan Daerah & Keuangan Negara (Perubahan Kedua) Tahun 2024",
		"UU",
		"12/2024",
		"2024",
		60,
	)

	if got == "" {
		t.Fatal("expected non-empty slug")
	}
	if len(got) > 60 {
		t.Fatalf("expected slug length <= 60, got %d (%q)", len(got), got)
	}
	if strings.HasPrefix(got, "-") || strings.HasSuffix(got, "-") {
		t.Fatalf("slug must not start or end with hyphen: %q", got)
	}
	if strings.Contains(got, "--") {
		t.Fatalf("slug must not contain consecutive hyphens: %q", got)
	}
	for _, r := range got {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-') {
			t.Fatalf("slug contains non-WAF-safe character %q in %q", r, got)
		}
	}
}

func TestSlugBuildHandlesEmptyInputs(t *testing.T) {
	got := slug.Build("!!! ???", "", "", "", 60)
	if got != "dokumen" {
		t.Fatalf("expected fallback slug %q, got %q", "dokumen", got)
	}
}
