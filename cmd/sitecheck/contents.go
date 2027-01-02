package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A content is what a table holds. Each row has a hash of each cell, because
// a compare needs no more, and the text of a few cells.
type content struct {
	key    []string       // the columns of the primary key
	isID   bool           // the key has only whole numbers
	hashes map[string]int // by column: the place of its hash in a row
	texts  map[string]int // the same for the texts
	sql    []string       // by place: the SQL of a cell
	rows   [][]string
}

// nameColumns hold the name of an option or a key. Such a name says which
// value of the table it is.
var nameColumns = []string{"option_name", "meta_key"}

// The names are in hex, because the client puts a backslash before some
// characters.
const columnsSQL = `
SELECT 'table', HEX(TABLE_NAME), '', TABLE_TYPE
FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE();

SELECT 'key', HEX(TABLE_NAME), HEX(COLUMN_NAME), ''
FROM information_schema.STATISTICS
WHERE TABLE_SCHEMA = DATABASE() AND INDEX_NAME = 'PRIMARY'
ORDER BY TABLE_NAME, SEQ_IN_INDEX;

SELECT 'column', HEX(TABLE_NAME), HEX(COLUMN_NAME), DATA_TYPE
FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE()
ORDER BY TABLE_NAME, ORDINAL_POSITION;
`

var wholeNumber = regexp.MustCompile(`^(tiny|small|medium|big)?int$`)

// noCell stands for a NULL. No hash is like it.
const noCell = "-"

// readContents reads all tables of a database, by name. It leaves out the
// views, because their rows are those of other tables.
func (d *containers) readContents(ctx context.Context, database string, expected expectedChanges) (map[string]*content, error) {
	answers, err := d.query(ctx, database, columnsSQL)
	if err != nil {
		return nil, err
	}
	contents := map[string]*content{}
	var names []string // by the number of the question
	for _, answer := range answers {
		if len(answer) != 4 {
			return nil, errUnknownAnswer
		}
		table, err := hex.DecodeString(answer[1])
		column, err2 := hex.DecodeString(answer[2])
		if err != nil || err2 != nil {
			return nil, errUnknownAnswer
		}
		name, kind := string(table), answer[3]
		if answer[0] == "table" && kind != "VIEW" {
			contents[name] = &content{isID: true, hashes: map[string]int{}, texts: map[string]int{}}
			names = append(names, name)
		}
		c := contents[name]
		switch {
		case c == nil: // a view
		case answer[0] == "key":
			c.key = append(c.key, string(column))
		case answer[0] == "column":
			c.read(string(column), kind, expected.needs(name, string(column)))
		}
	}

	var sql strings.Builder
	for number, name := range names {
		fmt.Fprintf(&sql, "SELECT %d, %s FROM %s;\n", number, strings.Join(contents[name].sql, ", "), sqlName(name))
	}
	if answers, err = d.query(ctx, database, sql.String()); err != nil {
		return nil, err
	}
	for _, answer := range answers {
		number, err := strconv.Atoi(answer[0])
		if err != nil || number < 0 || number >= len(names) {
			return nil, errUnknownAnswer
		}
		if c := contents[names[number]]; !c.add(answer[1:]) {
			return nil, errUnknownAnswer
		}
	}
	return contents, nil
}

// read adds the SQL that reads a column as its stored bytes. Why: the server
// compares texts by a collation, and then "a", "A", and "a " can be the same.
func (c *content) read(column, kind string, asText bool) {
	value := sqlName(column)
	if kind == "float" { // as a text, it has only six digits
		value = "(" + value + " + 0E0)"
	}
	c.hashes[column] = len(c.sql)
	c.sql = append(c.sql, fmt.Sprintf("IF(%[1]s IS NULL, '%[2]s', SHA2(CAST(%[1]s AS BINARY), 256))", value, noCell))

	inKey := slices.Contains(c.key, column)
	c.isID = c.isID && (!inKey || wholeNumber.MatchString(kind))
	if inKey && wholeNumber.MatchString(kind) || asText || slices.Contains(nameColumns, column) {
		c.texts[column] = len(c.sql)
		c.sql = append(c.sql, fmt.Sprintf("HEX(CAST(%s AS BINARY))", value))
	}
}

// add adds a row, and tells if each cell has a hash. Two cells without one,
// for example because the server has too little room for them, would look the
// same.
func (c *content) add(row []string) bool {
	if len(row) != len(c.sql) {
		return false
	}
	for _, at := range c.hashes {
		if row[at] != noCell && len(row[at]) != 64 {
			return false
		}
	}
	c.rows = append(c.rows, row)
	return true
}

// sqlName returns the name of a table or a column as SQL needs it.
func sqlName(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// text returns the text of a cell, and if it has one. A NULL has none.
func (c *content) text(row []string, column string) (string, bool) {
	at, ok := c.texts[column]
	if !ok {
		return "", false
	}
	text, err := hex.DecodeString(row[at]) // NULL is no hex
	return string(text), err == nil
}

// keyOf returns the cells of these columns, which are a primary key. Two rows
// have the same one only when all bytes are the same.
func (c *content) keyOf(row, columns []string) string {
	hashes := make([]string, len(columns))
	for i, column := range columns {
		if at, ok := c.hashes[column]; ok {
			hashes[i] = row[at]
		}
	}
	return strings.Join(hashes, " ")
}

// idOf returns the primary key of a row for the output, or nothing. A text in
// a key can be personal data, such as an email.
func (c *content) idOf(row []string) string {
	if !c.isID {
		return ""
	}
	ids := make([]string, len(c.key))
	for i, column := range c.key {
		ids[i], _ = c.text(row, column)
	}
	return strings.Join(ids, " ")
}

// nameOf returns the name of the option or key of a row, in brackets, or
// nothing.
func (c *content) nameOf(row []string) string {
	for _, column := range nameColumns {
		if name, ok := c.text(row, column); ok {
			return " (" + shownName(name) + ")"
		}
	}
	return ""
}

const signInName = `[-_.:/\\]`

var (
	rareInName = regexp.MustCompile(`[^\w.:/\\-]`)
	// A word with a letter that is no hex digit. The parts between two such
	// words can be a number, a hash, or an address.
	wordInName = regexp.MustCompile(`[A-Za-z]*[G-Zg-z][A-Za-z]*`)
	// At least six hex digits, the four numbers of an IPv4 address, or the two
	// signs inside a short IPv6 address. One of the parts must have a digit.
	personalInName = regexp.MustCompile(`([[:xdigit:]]` + signInName + `*){6}|(\d+` + signInName + `+){3}\d|` + signInName + `{2}`)
	dateInName     = regexp.MustCompile(`^([A-Fa-f]+` + signInName + `)?20\d\d[-_/\\]\d\d[-_/\\]\d\d(` + signInName + `[A-Fa-f]+)?$`)
)

// shownName returns the name of an option or key as the output can hold it.
// A plugin can make such a name from a personal value. So each part that can
// be one is a *, and a name with a character that is rare in names, such as
// the @ of an email, is a * as a whole.
func shownName(name string) string {
	if rareInName.MatchString(name) {
		return "*"
	}
	shown, from := "", 0
	end := []int{len(name), len(name)}
	for _, word := range append(wordInName.FindAllStringIndex(name, -1), end) {
		between := name[from:word[0]]
		parts := strings.Trim(between, `-_.:/\`)
		if strings.ContainsAny(parts, "0123456789") && personalInName.MatchString(parts) && !dateInName.MatchString(parts) {
			between = strings.Replace(between, parts, "*", 1)
		}
		shown += between + name[word[0]:word[1]]
		from = word[1]
	}
	return shown
}
