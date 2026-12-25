package slug

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"go.laravel.com/db"
)

const DefaultMaxLen = 60

var allowedTables = map[string]bool{
	"documents":         true,
	"news":              true,
	"draft_regulations": true,
}

func Normalize(raw string, maxLen int) string {
	if maxLen <= 0 {
		maxLen = DefaultMaxLen
	}

	var b strings.Builder
	prevHyphen := false
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevHyphen = false
		} else if unicode.IsSpace(r) || r == '-' || r == '_' || r == '/' || r == '.' {
			if b.Len() > 0 && !prevHyphen {
				b.WriteByte('-')
				prevHyphen = true
			}
		}
	}

	s := strings.Trim(b.String(), "-")
	if len(s) > maxLen {
		s = s[:maxLen]
		if idx := strings.LastIndexByte(s, '-'); idx > maxLen/2 {
			s = s[:idx]
		}
		s = strings.Trim(s, "-")
	}
	if s == "" {
		return "dokumen"
	}

	return s
}

func Build(title, abbr, number, year string, maxLen int) string {
	parts := make([]string, 0, 4)
	for _, p := range []string{abbr, number, year, title} {
		p = strings.TrimSpace(p)
		if p != "" && p != "-" {
			parts = append(parts, p)
		}
	}

	return Normalize(strings.Join(parts, " "), maxLen)
}

func EnsureUnique(ctx context.Context, table, base string, excludeID int64) (string, error) {
	if !allowedTables[table] {
		return "", fmt.Errorf("slug: unsupported table %q", table)
	}

	clean := Normalize(base, DefaultMaxLen)
	candidate := clean

	for suffix := 2; suffix < 10000; suffix++ {
		var count int64
		var err error
		if excludeID > 0 {
			count, err = db.SelectOne[int64](ctx,
				fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE slug = ? AND id <> ?", table),
				candidate, excludeID,
			)
		} else {
			count, err = db.SelectOne[int64](ctx,
				fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE slug = ?", table),
				candidate,
			)
		}
		if err != nil {
			return "", fmt.Errorf("slug: checking uniqueness on %s: %w", table, err)
		}
		if count == 0 {
			return candidate, nil
		}

		suffixStr := fmt.Sprintf("-%d", suffix)
		maxBase := DefaultMaxLen - len(suffixStr)
		if maxBase < 1 {
			maxBase = 1
		}
		trimmed := strings.TrimRight(clean[:min(len(clean), maxBase)], "-")
		candidate = trimmed + suffixStr
	}

	return "", fmt.Errorf("slug: exhausted uniqueness attempts for %q on %s", clean, table)
}
