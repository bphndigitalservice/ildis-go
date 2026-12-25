package migration_test

import (
	"testing"
	"time"

	"app/services/migration"
)

func TestConvertMySQLValues(t *testing.T) {
	// Zero dates & invalid strings -> nil
	for _, raw := range []any{nil, "", "0000-00-00", "0000-00-00 00:00:00", "invalid-date"} {
		if got := migration.ParseDate(raw); got != nil {
			t.Errorf("ParseDate(%v) = %v, want nil", raw, got)
		}
		if got := migration.ParseTimestamp(raw); got != nil {
			t.Errorf("ParseTimestamp(%v) = %v, want nil", raw, got)
		}
	}

	// Valid date
	d := migration.ParseDate("2024-08-17")
	if d == nil || d.Year() != 2024 || d.Month() != time.August || d.Day() != 17 {
		t.Fatalf("ParseDate(2024-08-17) = %v", d)
	}

	// Unix epoch integer -> UTC time.Time
	ts := migration.ParseTimestamp(int64(1700000000))
	if ts == nil || ts.Unix() != 1700000000 || ts.Location() != time.UTC {
		t.Fatalf("ParseTimestamp(1700000000) = %v", ts)
	}

	// Numeric string Unix epoch -> UTC time.Time
	ts2 := migration.ParseTimestamp("1700000000")
	if ts2 == nil || ts2.Unix() != 1700000000 {
		t.Fatalf("ParseTimestamp(\"1700000000\") = %v", ts2)
	}

	// Booleans
	if !migration.ParseBool(1, false) || !migration.ParseBool("Ya", false) || !migration.ParseBool("1", false) {
		t.Fatal("expected truthy legacy values to parse true")
	}
	if migration.ParseBool(0, true) || migration.ParseBool("Tidak", true) || migration.ParseBool("0", true) {
		t.Fatal("expected falsy legacy values to parse false")
	}

	// Bcrypt $2y$ preserved verbatim
	hash := "$2y$10$abcdefghijklmnopqrstuv1234567890123456789012345678901"
	if got := migration.NormalizeBcryptHash(hash); got != hash {
		t.Fatalf("expected hash preserved verbatim, got %q", got)
	}

	// UTF-8 & NUL byte sanitization
	if got := migration.SanitizeUTF8("hello\x00world"); got != "helloworld" {
		t.Fatalf("expected NUL stripped, got %q", got)
	}
}
