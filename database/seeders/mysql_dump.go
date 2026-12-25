package seeders

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type dumpTable struct {
	Columns []string
	Rows    []map[string]any
}

func parseMySQLDump(sql string) (map[string]dumpTable, error) {
	tables := map[string]dumpTable{}
	rest := sql

	for {
		idx := strings.Index(rest, "INSERT INTO `")
		if idx < 0 {
			return tables, nil
		}
		rest = rest[idx+len("INSERT INTO `"):]

		endName := strings.IndexByte(rest, '`')
		if endName < 0 {
			return nil, fmt.Errorf("unterminated table name")
		}
		table := rest[:endName]
		rest = rest[endName+1:]

		cols, next, err := parseColumnList(rest)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", table, err)
		}
		rest = next

		valuesIdx := indexKeyword(rest, "VALUES")
		if valuesIdx < 0 {
			return nil, fmt.Errorf("%s: missing VALUES", table)
		}
		rest = rest[valuesIdx+len("VALUES"):]

		rows, next, err := parseValueTuples(cols, rest)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", table, err)
		}
		rest = next

		existing := tables[table]
		if len(existing.Columns) == 0 {
			existing.Columns = cols
		}
		existing.Rows = append(existing.Rows, rows...)
		tables[table] = existing
	}
}

func parseColumnList(s string) ([]string, string, error) {
	s = strings.TrimLeftFunc(s, unicode.IsSpace)
	if !strings.HasPrefix(s, "(") {
		return nil, s, fmt.Errorf("expected column list")
	}
	s = s[1:]
	var cols []string
	for {
		s = strings.TrimLeftFunc(s, unicode.IsSpace)
		if strings.HasPrefix(s, ")") {
			return cols, s[1:], nil
		}
		if !strings.HasPrefix(s, "`") {
			return nil, s, fmt.Errorf("expected column name")
		}
		s = s[1:]
		end := strings.IndexByte(s, '`')
		if end < 0 {
			return nil, s, fmt.Errorf("unterminated column name")
		}
		cols = append(cols, s[:end])
		s = strings.TrimLeftFunc(s[end+1:], unicode.IsSpace)
		if strings.HasPrefix(s, ",") {
			s = s[1:]
			continue
		}
		if strings.HasPrefix(s, ")") {
			return cols, s[1:], nil
		}
		return nil, s, fmt.Errorf("expected comma or end of column list")
	}
}

func parseValueTuples(cols []string, s string) ([]map[string]any, string, error) {
	var rows []map[string]any
	for {
		s = strings.TrimLeftFunc(s, unicode.IsSpace)
		if s == "" {
			return rows, s, nil
		}
		if strings.HasPrefix(s, ";") {
			return rows, s[1:], nil
		}
		if strings.HasPrefix(s, ",") {
			s = s[1:]
			continue
		}
		if !strings.HasPrefix(s, "(") {
			return nil, s, fmt.Errorf("expected value tuple")
		}
		s = s[1:]

		values := make([]any, 0, len(cols))
		for {
			s = strings.TrimLeftFunc(s, unicode.IsSpace)
			val, next, err := parseSQLValue(s)
			if err != nil {
				return nil, s, err
			}
			if next == s {
				return nil, s, fmt.Errorf("value did not advance")
			}
			values = append(values, val)
			s = strings.TrimLeftFunc(next, unicode.IsSpace)
			if strings.HasPrefix(s, ",") {
				s = s[1:]
				continue
			}
			if strings.HasPrefix(s, ")") {
				s = s[1:]
				break
			}
			return nil, s, fmt.Errorf("expected comma or end of tuple")
		}
		if len(values) != len(cols) {
			return nil, s, fmt.Errorf("column count %d != value count %d", len(cols), len(values))
		}
		row := make(map[string]any, len(cols))
		for i, col := range cols {
			row[col] = values[i]
		}
		rows = append(rows, row)
	}
}

func parseSQLValue(s string) (any, string, error) {
	if s == "" {
		return nil, s, fmt.Errorf("unexpected end of value")
	}
	if len(s) >= 4 && strings.EqualFold(s[:4], "NULL") && (len(s) == 4 || !isIdentChar(rune(s[4]))) {
		return nil, s[4:], nil
	}
	if s[0] == '\'' {
		return parseSQLString(s)
	}

	i := 0
	for i < len(s) && s[i] != ',' && s[i] != ')' && !unicode.IsSpace(rune(s[i])) {
		i++
	}
	raw := s[:i]
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return n, s[i:], nil
	}
	if f, err := strconv.ParseFloat(raw, 64); err == nil {
		return f, s[i:], nil
	}
	return raw, s[i:], nil
}

func parseSQLString(s string) (string, string, error) {
	var b strings.Builder
	i := 1
	for i < len(s) {
		c := s[i]
		if c == '\\' && i+1 < len(s) {
			next := s[i+1]
			switch next {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case '0':
				b.WriteByte(0)
			default:
				b.WriteByte(next)
			}
			i += 2
			continue
		}
		if c == '\'' {
			if i+1 < len(s) && s[i+1] == '\'' {
				b.WriteByte('\'')
				i += 2
				continue
			}
			return b.String(), s[i+1:], nil
		}
		b.WriteByte(c)
		i++
	}
	return "", s, fmt.Errorf("unterminated string")
}

func isIdentChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func indexKeyword(s, keyword string) int {
	return strings.Index(strings.ToUpper(s[:min(len(s), 64)]), keyword)
}
