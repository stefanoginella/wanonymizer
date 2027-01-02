package main_test

import (
	"cmp"
	"compress/gzip"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var coreSite = filepath.Join("..", "..", "testsites", "core")

// A fixture is a dump of a real tool. Its users are its users tables with
// the number of their rows, as the program prints them.
type fixture struct {
	path  string
	users []string
}

// The eight exports of the core site, and the eleven dumps of D-16.
var fixtures = []fixture{
	{export("latin1-phpmyadmin"), []string{"wp_users (7 rows)"}},
	{export("mariadb-adminer"), []string{"wp_users (7 rows)"}},
	{export("mariadb-mariadb-dump"), []string{"wp_users (7 rows)"}},
	{export("mariadb-phpmyadmin"), []string{"wp_users (7 rows)"}},
	{export("mariadb-wp-cli"), []string{"wp_users (7 rows)"}},
	{export("mysql-adminer"), []string{"wp_users (7 rows)"}},
	{export("mysql-mysqldump"), []string{"wp_users (7 rows)"}},
	{export("mysql-phpmyadmin"), []string{"wp_users (7 rows)"}},
	{oldDump("adminer-6.3"), []string{"shop_users (2 rows)", "wp_users (3 rows)"}},
	{oldDump("mariadb-dump-10.6"), []string{"wp_users (3 rows)"}},
	{oldDump("mariadb-dump-10.11"), []string{"wp_users (3 rows)"}},
	{oldDump("mariadb-dump-11.8"), []string{"blog_users (2 rows)", "wp_users (3 rows)"}},
	{oldDump("mysqldump-5.7"), []string{"wp_users (3 rows)"}},
	{oldDump("mysqldump-8.0"), []string{"wp_users (3 rows)"}},
	{oldDump("mysqldump-8.4"), []string{"wp2_users (3 rows)", "wp_users (4 rows)"}},
	{oldDump("mysqldump-replace-latin1"), []string{"wp_users (3 rows)", "wpx_users (2 rows)"}},
	{oldDump("phpmyadmin-5.2"), []string{"site2_users (2 rows)", "wp_users (3 rows)"}},
	{oldDump("wp-multisite-7.1"), []string{"wp_users (4 rows)"}},
	{oldDump("wp-single-7.1"), []string{"hand_users (2 rows)", "wp_users (3 rows)"}},
}

func export(name string) string { return filepath.Join(coreSite, "exports", name+".sql.gz") }

func oldDump(name string) string { return filepath.Join("testdata", name+".sql") }

func (f fixture) name() string { return filepath.Base(f.path) }

// readDump returns the text of a dump file, unpacked when it is an export.
func readDump(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path) //nolint:gosec // a path that the test itself names
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(path, ".gz") {
		return unpack(t, string(content))
	}
	return string(content)
}

func unpack(t *testing.T, packed string) string {
	t.Helper()
	unpacked, err := gzip.NewReader(strings.NewReader(packed))
	if err != nil {
		t.Fatalf("this is no gzip data: %v", err)
	}
	text, err := io.ReadAll(unpacked)
	if err != nil {
		t.Fatalf("the gzip data is damaged: %v", err)
	}
	return string(text)
}

// The columns that make a table a users table (D-04), and the seven of them
// that the program changes.
var (
	replacedColumns = []string{"user_login", "user_nicename", "user_email", "user_url", "display_name"}
	emptiedColumns  = []string{"user_pass", "user_activation_key"}
	changedColumns  = slices.Concat(replacedColumns, emptiedColumns)
	usersColumns    = slices.Concat(changedColumns, []string{"ID", "user_registered", "user_status"})
)

// The reader below shares no code with the program, because a shared defect
// would hide itself. It knows only the forms in the dumps of these tests:
// each column of a CREATE TABLE is on its own line, and each INSERT stands
// at the start of a line. It skips an INSERT at another place, so callers
// compare the number of rows, as checkUsers does. A row that it cannot read
// fails the test. The old dump of phpMyAdmin has the line ends of Windows.

// A table is a table of a dump with its rows. The length of a column is the
// number after its type, as in varchar(60). The options are the line after
// the columns and keys.
type table struct {
	name    string
	columns []string
	types   map[string]string // without the length
	lengths map[string]int
	options string
	rows    []map[string]cell
	inserts []insert
}

// An insert is one statement with rows. It starts at its first word and ends
// after its line end.
type insert struct {
	place
	first int     // the place of its first row in table.rows
	rows  []place // from bracket to bracket
}

type place struct{ start, end int }

// A cell is one value as it is written in the dump, such as 'Rose' with its
// quotes. The two numbers are its place in the text.
type cell struct {
	raw        string
	start, end int
}

var (
	createLine = regexp.MustCompile("(?m)^CREATE TABLE `([^`]+)` \\(\r?\n")
	columnLine = regexp.MustCompile("^  `([^`]+)` (\\w+)(?:\\((\\d+)\\))?")
	optionLine = regexp.MustCompile(`(?m)^\)(.*)$`)
	insertLine = regexp.MustCompile("(?m)^(?:INSERT|REPLACE)(?: IGNORE)? INTO `([^`]+)`(?: \\(([^)]*)\\))? VALUES\\s*")
)

// tablesIn returns the tables of a dump in the order of their CREATE TABLE.
func tablesIn(t *testing.T, text string) []*table {
	t.Helper()
	var tables []*table
	byName := map[string]*table{}
	for _, found := range createLine.FindAllStringSubmatchIndex(text, -1) {
		created := &table{name: text[found[2]:found[3]], types: map[string]string{}, lengths: map[string]int{}}
		for line := range strings.Lines(text[found[1]:]) {
			column := columnLine.FindStringSubmatch(line)
			if column == nil {
				break
			}
			created.columns = append(created.columns, column[1])
			created.types[column[1]] = column[2]
			if length, err := strconv.Atoi(column[3]); err == nil {
				created.lengths[column[1]] = length
			}
		}
		if options := optionLine.FindStringSubmatch(text[found[1]:]); options != nil {
			created.options = options[1]
		}
		tables = append(tables, created)
		byName[created.name] = created
	}
	for _, found := range insertLine.FindAllStringSubmatchIndex(text, -1) {
		into := byName[text[found[2]:found[3]]]
		if into == nil {
			t.Fatalf("the dump has rows of %s without its CREATE TABLE", text[found[2]:found[3]])
		}
		columns := into.columns
		if found[4] >= 0 {
			columns = strings.Split(strings.ReplaceAll(text[found[4]:found[5]], "`", ""), ", ")
		}
		r := rowReader{t, text, found[1]}
		rows, places := r.rows(into.name, columns)
		end := r.at + strings.IndexByte(text[r.at:], ';') + 1 // ON DUPLICATE KEY UPDATE holds no text
		for _, lineEnd := range []string{"\r\n", "\n"} {
			if strings.HasPrefix(text[end:], lineEnd) {
				end += len(lineEnd)
				break
			}
		}
		into.inserts = append(into.inserts, insert{place{found[0], end}, len(into.rows), places})
		into.rows = append(into.rows, rows...)
	}
	return tables
}

// usersIn returns the users tables of a dump.
func usersIn(t *testing.T, text string) []*table {
	t.Helper()
	return slices.DeleteFunc(tablesIn(t, text), func(table *table) bool {
		return slices.ContainsFunc(usersColumns, func(column string) bool {
			return !slices.Contains(table.columns, column)
		})
	})
}

// A rowReader reads the rows of one INSERT, from its place in the text on.
type rowReader struct {
	t    *testing.T
	text string
	at   int
}

func (r *rowReader) rows(table string, columns []string) (rows []map[string]cell, places []place) {
	r.t.Helper()
	for {
		start := r.at
		r.skip("(")
		row := map[string]cell{}
		for i, column := range columns {
			if i > 0 {
				r.skip(",")
			}
			row[column] = r.cell()
		}
		places = append(places, place{start, r.at + 1})
		r.skip(")")
		if len(row) != len(columns) {
			r.t.Fatalf("a row of %s names a column twice: %.80q", table, r.text[start:])
		}
		rows = append(rows, row)
		rest := r.text[r.at:]
		if strings.HasPrefix(rest, ";") || strings.HasPrefix(rest, "ON DUPLICATE KEY UPDATE ") {
			return rows, places
		}
		r.skip(",")
	}
}

// skip goes over a sign and the spaces after it.
func (r *rowReader) skip(sign string) {
	r.t.Helper()
	rest, ok := strings.CutPrefix(r.text[r.at:], sign)
	if !ok {
		r.t.Fatalf("cannot read a row, want %q before %.80q", sign, r.text[r.at:])
	}
	r.at = len(r.text) - len(strings.TrimLeft(rest, " \t\r\n"))
}

func (r *rowReader) cell() cell {
	r.t.Helper()
	start := r.at
	r.at += max(strings.IndexAny(r.text[r.at:], "',)"), 0)
	if strings.HasPrefix(r.text[r.at:], "'") {
		r.at++
		for open := true; open; r.at++ {
			switch rest := r.text[r.at:]; {
			case rest == "":
				r.t.Fatalf("a text does not end: %.80q", r.text[start:])
			case rest[0] == '\\', strings.HasPrefix(rest, "''"):
				r.at++
			case rest[0] == '\'':
				open = false
			}
		}
	}
	found := cell{r.text[start:r.at], start, r.at}
	r.skip("") // the spaces after it
	return found
}

var unescaped = strings.NewReplacer(`\0`, "\x00", `\n`, "\n", `\r`, "\r", `\Z`, "\x1a", `\t`, "\t",
	`\\`, `\`, `\'`, `'`, `\"`, `"`, `''`, `'`)

// value returns the text that a database reads from the cell, and an empty
// one for NULL.
func (c cell) value(t *testing.T) string {
	t.Helper()
	digits, isHex := strings.CutPrefix(c.raw, "0x")
	if !isHex {
		if digits, isHex = strings.CutPrefix(c.raw, "X'"); isHex {
			digits = strings.TrimSuffix(digits, "'")
		}
	}
	if isHex {
		value, err := hex.DecodeString(digits)
		if err != nil {
			t.Fatalf("cannot read the cell %q: %v", c.raw, err)
		}
		return string(value)
	}
	if c.raw == "NULL" {
		return ""
	}
	_, quoted, ok := strings.Cut(c.raw, "'")
	if !ok {
		return c.raw
	}
	return unescaped.Replace(strings.TrimSuffix(quoted, "'"))
}

// checkUsers fails when a cell of the seven columns is not changed as AC-01
// says. The users are the users tables with their rows, so that the check
// cannot pass on an empty set.
func checkUsers(t *testing.T, dump, copied string, users ...string) {
	t.Helper()
	before, after := usersIn(t, dump), usersIn(t, copied)
	if got := describe(before); !slices.Equal(got, users) {
		t.Fatalf("the reader of the test finds %q in the dump, want %q", got, users)
	}
	if got := describe(after); !slices.Equal(got, users) {
		t.Fatalf("the output has the users tables %q, want %q", got, users)
	}
	for i, table := range before {
		for n, row := range table.rows {
			for _, column := range changedColumns {
				old, ok := row[column]
				if !ok { // the INSERT names only some columns
					continue
				}
				changed := after[i].rows[n][column]
				if err := changeError(t, table, column, old, changed); err != nil {
					t.Errorf("%s, row %d, %s: %v", table.name, n+1, column, err)
				}
			}
		}
	}
}

func describe(tables []*table) []string {
	var found []string
	for _, table := range tables {
		found = append(found, fmt.Sprintf("%s (%d rows)", table.name, len(table.rows)))
	}
	return found
}

func changeError(t *testing.T, table *table, column string, old, changed cell) error {
	t.Helper()
	before, after := old.value(t), changed.value(t)
	switch {
	case before == "": // also NULL
		if changed.raw != old.raw {
			return fmt.Errorf("%s became %s, want it unchanged", old.raw, changed.raw)
		}
	case changed.raw == "NULL":
		return fmt.Errorf("%s became NULL", old.raw)
	case slices.Contains(emptiedColumns, column):
		if after != "" {
			return fmt.Errorf("%s became %s, want it empty", old.raw, changed.raw)
		}
	case after == "":
		return fmt.Errorf("%s became empty, want a replacement", old.raw)
	case len([]rune(after)) > table.lengths[column]:
		return fmt.Errorf("%s has more than the %d characters of its column", changed.raw, table.lengths[column])
	default:
		if word := wordThatStays(before, after); word != "" {
			return fmt.Errorf("%s became %s, and the word %q stays", old.raw, changed.raw, word)
		}
	}
	return nil
}

// Words of an address that a replacement also has.
var fixedWords = []string{"http", "https", "amp", "example", "com"}

// syllables has the form of an invented word, such as tovema. Another word,
// such as vlasta, can never be a part of an invented one.
var syllables = regexp.MustCompile(`^[aeiou]?([b-df-hj-np-tv-z][aeiou])*[b-df-hj-np-tv-z]?$`)

// wordThatStays returns a word of the original that is also a word of the
// replacement, or a part of one: letters added to a word do not hide it.
// Shorter runs than two letters or four digits can come back by chance.
//
// Another invented word can hold a short word with syllables by chance, such
// as rose. So as a part, such a word counts only in the new word at its own
// place. In a web address, the words have other places than before, because
// all words of the server become one.
func wordThatStays(before, after string) string {
	replacement := wordsOf(after)
	for i, word := range wordsOf(before) {
		isNumber := '0' <= word[0] && word[0] <= '9'
		if len(word) < 2 || isNumber && len(word) < 4 || slices.Contains(fixedWords, word) {
			continue
		}
		for j, other := range replacement {
			isOwnPlace := i == j && !strings.Contains(before, "//")
			isPart := len(word) >= 4 && !isNumber && strings.Contains(other, word) && !slices.Contains(fixedWords, other)
			if other == word || isPart && (isOwnPlace || !syllables.MatchString(word)) {
				return word
			}
		}
	}
	return ""
}

// wordsOf returns the runs of letters and the runs of digits of a text, in
// lower case. Each byte that is not ASCII counts as a letter.
func wordsOf(text string) []string {
	isDigit := func(r rune) bool { return '0' <= r && r <= '9' }
	isLetter := func(r rune) bool { return 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || r >= 0x80 }
	text = strings.ToLower(text)
	return slices.Concat(
		strings.FieldsFunc(text, func(r rune) bool { return !isLetter(r) }),
		strings.FieldsFunc(text, func(r rune) bool { return !isDigit(r) }),
	)
}

// checkRest fails when the two dumps differ in something else than the values
// that the spec changes, the rows that it removes, and the rows of the tables
// without a rule.
func checkRest(t *testing.T, dump, copied string) {
	t.Helper()
	before, after := withoutChanges(t, dump, true), withoutChanges(t, copied, false)
	if before == after {
		return
	}
	at := 0
	for at < min(len(before), len(after)) && before[at] == after[at] {
		at++
	}
	start := max(at-40, 0)
	t.Errorf("outside the changes of the spec, the output has %d bytes and the dump %d; the first difference is after\n%q\n"+
		"dump:   %.80q\noutput: %.80q", len(after), len(before), before[start:at], before[at:], after[at:])
}

// withoutChanges cuts each value that the spec changes out of a dump, and
// leaves a mark in its place. From the original, it also takes the rows that
// must go: one with the separator before it, or the one after it for the
// first row, and a statement without a row with its line end. In an output,
// such a row stays, so that checkRest finds it.
func withoutChanges(t *testing.T, text string, original bool) string {
	t.Helper()
	type edit struct {
		place
		text string
	}
	var edits []edit
	for _, table := range tablesIn(t, text) {
		core := coreTableOf(table.columns)
		if core == nil {
			if original {
				for _, insert := range table.inserts {
					edits = append(edits, edit{insert.place, ""})
				}
			}
			continue
		}
		for _, insert := range table.inserts {
			var rows strings.Builder
			for i, at := range insert.rows {
				row := table.rows[insert.first+i]
				if original && core.removes(t, row) {
					continue
				}
				if rows.Len() > 0 {
					rows.WriteString(text[insert.rows[i-1].end:at.start])
				}
				var cells []cell
				for column, c := range row {
					if core.changeOf(t, row, column) != stays {
						cells = append(cells, c)
					}
				}
				slices.SortFunc(cells, func(a, b cell) int { return cmp.Compare(a.start, b.start) })
				from := at.start
				for _, c := range cells {
					rows.WriteString(text[from:c.start] + "<cut>")
					from = c.end
				}
				rows.WriteString(text[from:at.end])
			}
			if rows.Len() == 0 {
				edits = append(edits, edit{insert.place, ""})
			} else {
				edits = append(edits, edit{place{insert.rows[0].start, insert.rows[len(insert.rows)-1].end}, rows.String()})
			}
		}
	}
	slices.SortFunc(edits, func(a, b edit) int { return cmp.Compare(a.start, b.start) })
	var rest strings.Builder
	at := 0
	for _, e := range edits {
		rest.WriteString(text[at:e.start] + e.text)
		at = e.end
	}
	rest.WriteString(text[at:])
	return rest.String()
}
