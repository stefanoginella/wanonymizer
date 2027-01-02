//go:build sites

package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// An exportText is an export in which a test changes single cells. It finds
// a row by the values of its cells, so no test depends on an order, on a
// length, or on the tool that wrote the export.
type exportText struct {
	t    *testing.T
	text string
}

// A row is one bracket of an INSERT statement. The numbers are places in
// the text.
type row struct {
	start, end int
	cells      map[string]cell
}

type cell struct {
	start, end int
	value      string
}

func editExport(t *testing.T, export string) *exportText {
	t.Helper()
	return &exportText{t, readExport(t, export)}
}

// save writes the changed export into a new folder and returns its path.
func (e *exportText) save() string {
	e.t.Helper()
	return writeFile(e.t, "changed.sql", e.text)
}

// find returns the rows of a table that have all these values.
func (e *exportText) find(table string, where map[string]string) []row {
	e.t.Helper()
	var found []row
	for _, r := range e.rows(table) {
		fits := true
		for column, value := range where {
			c, ok := r.cells[column]
			fits = fits && ok && c.value == value
		}
		if fits {
			found = append(found, r)
		}
	}
	if len(found) == 0 {
		e.t.Fatalf("the export has no row in %s with %v", table, where)
	}
	return found
}

// change gives a cell another value in each row that find returns.
func (e *exportText) change(table string, where map[string]string, column string, to func(string) string) {
	e.t.Helper()
	for _, r := range slices.Backward(e.find(table, where)) {
		c, ok := r.cells[column]
		if !ok {
			e.t.Fatalf("the table %s has no column %s", table, column)
		}
		value := to(c.value)
		if value == c.value {
			e.t.Fatalf("the change of %s.%s changes nothing", table, column)
		}
		e.text = e.text[:c.start] + quoted(value) + e.text[c.end:]
	}
}

// remove deletes each row that find returns.
func (e *exportText) remove(table string, where map[string]string) {
	e.t.Helper()
	for _, r := range slices.Backward(e.find(table, where)) {
		before := strings.TrimRight(e.text[:r.start], " \t\n")
		after := strings.TrimLeft(e.text[r.end:], " \t\n")
		switch {
		case strings.HasPrefix(after, ","):
			after = after[1:]
		case strings.HasSuffix(before, ","):
			before = before[:len(before)-1]
		default: // the only row of its statement
			before = before[:strings.LastIndex(before, "INSERT INTO")]
			after = strings.TrimPrefix(after, ";")
		}
		e.text = before + "\n" + after
	}
}

// replace changes each place that holds the old text.
func (e *exportText) replace(old, changed string) {
	e.t.Helper()
	if !strings.Contains(e.text, old) {
		e.t.Fatalf("the export does not hold %q", old)
	}
	e.text = strings.ReplaceAll(e.text, old, changed)
}

var columnName = regexp.MustCompile("`([^`]+)`")

// rows reads all rows of a table. The table name has no prefix.
func (e *exportText) rows(table string) []row {
	e.t.Helper()
	var columns []string
	_, create, ok := strings.Cut(e.text, "\nCREATE TABLE `wp_"+table+"` (\n")
	if !ok {
		e.t.Fatalf("the export has no table wp_%s", table)
	}
	for line := range strings.Lines(create) {
		if !strings.HasPrefix(line, "  `") {
			break
		}
		columns = append(columns, columnName.FindStringSubmatch(line)[1])
	}

	var rows []row
	insert := "\nINSERT INTO `wp_" + table + "` "
	at := 0
	for {
		next := strings.Index(e.text[at:], insert)
		if next < 0 {
			return rows
		}
		at += next + len(insert)
		names := columns
		if e.text[at] == '(' {
			list, _, _ := strings.Cut(e.text[at:], ")")
			names = nil
			for _, match := range columnName.FindAllStringSubmatch(list, -1) {
				names = append(names, match[1])
			}
			at += len(list) + 1
		}
		at += strings.Index(e.text[at:], "VALUES") + len("VALUES")
		for {
			at = e.space(at)
			r := e.row(at, table, names)
			rows = append(rows, r)
			if at = e.space(r.end); e.text[at] != ',' {
				break
			}
			at++
		}
	}
}

// row reads the row that starts at this place.
func (e *exportText) row(at int, table string, columns []string) row {
	e.t.Helper()
	r := row{start: at, cells: map[string]cell{}}
	if e.text[at] != '(' {
		e.t.Fatalf("cannot read a row of %s: %.60q", table, e.text[at:])
	}
	for _, column := range columns {
		c := cell{start: e.space(at + 1)}
		if e.text[c.start] == '\'' {
			c.value, c.end = unquoted(e.text, c.start)
		} else {
			c.end = c.start + strings.IndexAny(e.text[c.start:], ",)")
			c.value = strings.TrimSpace(e.text[c.start:c.end])
		}
		r.cells[column] = c
		at = e.space(c.end)
		if e.text[at] == ')' {
			break
		}
	}
	if e.text[at] != ')' || len(r.cells) != len(columns) {
		e.t.Fatalf("a row of %s has not %d cells: %.60q", table, len(columns), e.text[r.start:])
	}
	r.end = at + 1
	return r
}

// space returns the place of the next character that is no space.
func (e *exportText) space(at int) int {
	return at + len(e.text[at:]) - len(strings.TrimLeft(e.text[at:], " \t\n"))
}

var escaped = map[byte]byte{'n': '\n', 'r': '\r', 't': '\t', '0': 0, 'Z': 26}

// unquoted reads a string of SQL, and returns its value and its end.
func unquoted(text string, start int) (string, int) {
	var value strings.Builder
	for at := start + 1; ; at++ {
		switch b := text[at]; {
		case b == '\\':
			at++
			if special, ok := escaped[text[at]]; ok {
				value.WriteByte(special)
			} else {
				value.WriteByte(text[at])
			}
		case b == '\'' && text[at+1] == '\'':
			at++
			value.WriteByte('\'')
		case b == '\'':
			return value.String(), at + 1
		default:
			value.WriteByte(b)
		}
	}
}

func quoted(value string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\x00", `\0`).
		Replace(value) + "'"
}
