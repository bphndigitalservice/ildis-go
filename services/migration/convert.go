package migration

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func SanitizeUTF8(s string) string {
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "\x00", "")
	if utf8.ValidString(s) {
		return s
	}

	return strings.ToValidUTF8(s, "")
}

func StringValue(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return SanitizeUTF8(t)
	case []byte:
		return SanitizeUTF8(string(t))
	case time.Time:
		if t.IsZero() {
			return ""
		}
		return t.UTC().Format(time.RFC3339)
	default:
		return SanitizeUTF8(fmt.Sprint(t))
	}
}

func NullableString(v any) *string {
	s := strings.TrimSpace(StringValue(v))
	if s == "" {
		return nil
	}
	return &s
}

func NullableInt64(v any) *int64 {
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case int64:
		return &t
	case int32:
		n := int64(t)
		return &n
	case int16:
		n := int64(t)
		return &n
	case int:
		n := int64(t)
		return &n
	case uint64:
		n := int64(t)
		return &n
	case uint32:
		n := int64(t)
		return &n
	case []byte:
		return parseInt64String(string(t))
	case string:
		return parseInt64String(t)
	default:
		return parseInt64String(fmt.Sprint(t))
	}
}

func parseInt64String(raw string) *int64 {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return &n
}

func NullableInt32(v any) *int32 {
	n := NullableInt64(v)
	if n == nil {
		return nil
	}
	val := int32(*n)
	return &val
}

func NullableInt16(v any) *int16 {
	n := NullableInt64(v)
	if n == nil {
		return nil
	}
	val := int16(*n)
	return &val
}

func ParseBool(v any, defaultVal bool) bool {
	if v == nil {
		return defaultVal
	}
	switch t := v.(type) {
	case bool:
		return t
	case int64:
		return t != 0
	case int32:
		return t != 0
	case int16:
		return t != 0
	case int:
		return t != 0
	case uint64:
		return t != 0
	}

	s := strings.ToLower(strings.TrimSpace(StringValue(v)))
	switch s {
	case "1", "true", "t", "yes", "y", "ya", "aktif", "active":
		return true
	case "0", "false", "f", "no", "n", "tidak", "nonaktif", "inactive":
		return false
	default:
		return defaultVal
	}
}

func ParseDate(v any) *time.Time {
	if v == nil {
		return nil
	}
	if t, ok := v.(time.Time); ok {
		if t.IsZero() || t.Year() <= 1 {
			return nil
		}
		d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		return &d
	}

	s := strings.TrimSpace(StringValue(v))
	if s == "" || strings.HasPrefix(s, "0000-00-00") {
		return nil
	}

	for _, layout := range []string{
		"2006-01-02",
		"2006-01-02 15:04:05",
		time.RFC3339,
	} {
		if t, err := time.Parse(layout, s); err == nil && t.Year() > 1 {
			d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
			return &d
		}
	}

	return nil
}

func ParseTimestamp(v any) *time.Time {
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case time.Time:
		if t.IsZero() || t.Year() <= 1 {
			return nil
		}
		u := t.UTC()
		return &u
	case int64:
		if t <= 0 {
			return nil
		}
		u := time.Unix(t, 0).UTC()
		return &u
	case int:
		if t <= 0 {
			return nil
		}
		u := time.Unix(int64(t), 0).UTC()
		return &u
	case uint64:
		if t == 0 {
			return nil
		}
		u := time.Unix(int64(t), 0).UTC()
		return &u
	}

	s := strings.TrimSpace(StringValue(v))
	if s == "" || strings.HasPrefix(s, "0000-00-00") {
		return nil
	}
	if epoch, err := strconv.ParseInt(s, 10, 64); err == nil && epoch > 0 {
		u := time.Unix(epoch, 0).UTC()
		return &u
	}

	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, s); err == nil && t.Year() > 1 {
			u := t.UTC()
			return &u
		}
	}

	return nil
}

func NormalizeBcryptHash(hash string) string {
	return strings.TrimSpace(SanitizeUTF8(hash))
}

func RelativeKey(prefix, raw string) *string {
	s := strings.TrimSpace(SanitizeUTF8(raw))
	if s == "" {
		return nil
	}
	s = strings.TrimLeft(strings.ReplaceAll(s, "\\", "/"), "/")
	if prefix != "" && !strings.HasPrefix(s, prefix+"/") {
		s = prefix + "/" + s
	}
	return &s
}
