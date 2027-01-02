package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// prefix is the table prefix of the test sites. The lists name a table
// without it.
const prefix = "wp_"

// An imported is what a database holds after the import of an export.
type imported struct {
	broken   string   // why the export does not import; then only cut has a value
	cut      []string // the values that the server did not store as they are
	lastLine string   // of the export
	tables   structure
	cells    map[string][]string // by spot.key; a place without a row has none
	users    int
	same     []string // the users that share a login, an email, or a page address

	contents map[string]*content // by table, when the site has a list of expected changes
	unread   error               // why there are no contents
}

// A structure holds the parts of each table, such as "key user_email". A
// part is described by a text that is only good for a compare.
type structure map[string]map[string]string

// readExports imports both exports at the same time, and reads all that the
// checks need. An error is one of Docker or of this program. A mistake in an
// export is in its result.
func (d *containers) readExports(ctx context.Context, c call, places []spot, expected expectedChanges) (unchanged, changed imported, err error) {
	ctx, cancel := limited(ctx)
	defer cancel()
	if err := d.makeDatabase(ctx); err != nil {
		return unchanged, changed, err
	}
	var errs [2]error
	var both sync.WaitGroup
	both.Go(func() { unchanged, errs[0] = d.readExport(ctx, unchangedDatabase, c.unchanged, places, expected) })
	both.Go(func() { changed, errs[1] = d.readExport(ctx, changedDatabase, c.changed, places, expected) })
	both.Wait()
	for _, err := range errs {
		if err != nil {
			return unchanged, changed, err
		}
	}
	return unchanged, changed, nil
}

func (d *containers) readExport(ctx context.Context, database, path string, places []spot, expected expectedChanges) (imported, error) {
	text, file, err := openExport(path)
	if err != nil {
		return imported{}, err
	}
	defer file.Close() //nolint:errcheck // the file was only read
	var end tail
	out, err := d.client(ctx, database, io.TeeReader(text, &end), "--show-warnings")
	i := imported{cut: cutValues(out)}
	if err != nil {
		broken := brokenText("")
		if !errors.As(err, &broken) {
			return imported{}, err
		}
		i.broken = broken.Error()
		return i, nil
	}

	i.lastLine = end.lastLine()
	if i.tables, err = d.readStructure(ctx, database); err != nil {
		return imported{}, err
	}
	if len(i.tables) == 0 {
		return imported{broken: "it makes no table"}, nil
	}
	if expected.file != "" {
		// Only one check needs the contents, so an error stops no other one.
		i.contents, i.unread = d.readContents(ctx, database, expected)
	}
	return i, d.readRows(ctx, database, places, &i)
}

// cutWarning is a warning about a value that does not fit into its column,
// or that is wrong for it: a NULL, a number out of range, a value that is
// too long, or a text with a wrong character. The exports turn the strict
// SQL mode off, so the server then stores a part of the value, or another
// one. The text of a warning can repeat the value, so only its number and
// the column are used. MariaDB also names the table in some of them.
var cutWarning = regexp.MustCompile(
	"(?m)^Warning \\(Code (1048|1264|1265|1366)\\): .*?" +
		"(?:[Cc]olumn ['`](?:\\w+`\\.`\\w+`\\.`)?(\\w+)['`] (?:at row \\d+|cannot be null))?$")

// cutValues reads the warnings of the client.
func cutValues(output string) []string {
	counts := map[string]int{}
	for _, warning := range cutWarning.FindAllStringSubmatch(output, -1) {
		place := "a column"
		if warning[2] != "" {
			place = "the column " + warning[2]
		}
		counts["the server cuts or changes a value of "+place+", with the warning "+warning[1]]++
	}
	return counted(counts)
}

// A tail keeps the end of a text.
type tail []byte

func (t *tail) Write(block []byte) (int, error) {
	const size = 4096
	all := append(*t, block...)
	*t = append(all[:0], all[max(0, len(all)-size):]...)
	return len(block), nil
}

// lastLine returns the last line that is not empty.
func (t *tail) lastLine() string {
	text := bytes.TrimSpace(*t)
	return string(text[bytes.LastIndexByte(text, '\n')+1:])
}

// query returns the cells of all rows that the statements return.
func (d *containers) query(ctx context.Context, database, sql string) ([][]string, error) {
	out, err := d.client(ctx, database, strings.NewReader("SET NAMES utf8mb4;\n"+sql))
	if broken := brokenText(""); errors.As(err, &broken) {
		return nil, errors.New("sitecheck cannot read the database: " + string(broken))
	}
	var rows [][]string
	for line := range strings.Lines(out) {
		rows = append(rows, strings.Split(strings.TrimSuffix(line, "\n"), "\t"))
	}
	return rows, err
}

// The next number of AUTO_INCREMENT is left out. Why: not each tool writes
// it, and the server corrects one that is too low.
const structureSQL = `
SELECT TABLE_NAME, 'engine', IFNULL(ENGINE, TABLE_TYPE)
FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE();

SELECT TABLE_NAME, 'character set', QUOTE(TABLE_COLLATION)
FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE();

SELECT TABLE_NAME, CONCAT('column ', COLUMN_NAME), CONCAT_WS(' ', COLUMN_TYPE,
	QUOTE(CHARACTER_SET_NAME), QUOTE(COLLATION_NAME), IS_NULLABLE,
	QUOTE(COLUMN_DEFAULT), EXTRA)
FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE();

SELECT TABLE_NAME, '` + columnOrder + `', COLUMN_NAME
FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE()
ORDER BY TABLE_NAME, ORDINAL_POSITION;

SELECT TABLE_NAME, CONCAT('key ', INDEX_NAME), CONCAT_WS(' ', NON_UNIQUE,
	COLUMN_NAME, QUOTE(SUB_PART), QUOTE(COLLATION), INDEX_TYPE)
FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE()
ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX;
`

const columnOrder = "order of the columns"

func (d *containers) readStructure(ctx context.Context, database string) (structure, error) {
	rows, err := d.query(ctx, database, structureSQL)
	if err != nil {
		return nil, err
	}
	tables := structure{}
	for _, row := range rows {
		if len(row) != 3 {
			return nil, errUnknownAnswer
		}
		if tables[row[0]] == nil {
			tables[row[0]] = map[string]string{}
		}
		tables[row[0]][row[1]] += row[2] + "\n" // a key can have several columns
	}
	return tables, nil
}

var errUnknownAnswer = errors.New("sitecheck does not understand an answer of the database")

// has tells if a table has all these columns.
func (s structure) has(table string, columns ...string) bool {
	for _, column := range columns {
		if _, ok := s[prefix+table]["column "+column]; !ok {
			return false
		}
	}
	return true
}

// userColumns are the columns that WordPress finds a user by.
var userColumns = []string{"user_login", "user_email", "user_nicename"}

// readRows reads the cells at these places, and looks for users that are
// the same in a column. It asks for no table or column that is missing.
func (d *containers) readRows(ctx context.Context, database string, places []spot, i *imported) error {
	i.cells = map[string][]string{}
	var keys []string // by the number of the question
	var sql strings.Builder
	for _, p := range places {
		columns := slices.Sorted(maps.Keys(p.Where))
		if _, asked := i.cells[p.key()]; asked || !i.tables.has(p.Table, append(columns, p.Column)...) {
			continue
		}
		i.cells[p.key()] = nil
		keys = append(keys, p.key())
		// The bytes as they are stored. Why: in the latin1 tables, these are
		// the bytes of UTF-8 text, and WordPress reads them so.
		fmt.Fprintf(&sql, "SELECT 'cell', %d, HEX(CAST(`%s` AS BINARY)) FROM `%s%s` WHERE `%s` IS NOT NULL",
			len(keys)-1, p.Column, prefix, p.Table, p.Column)
		for _, column := range columns {
			fmt.Fprintf(&sql, " AND CAST(`%s` AS BINARY) = X'%x'", column, p.Where[column])
		}
		sql.WriteString(";\n")
	}
	if i.tables.has("users", append(userColumns, "ID")...) {
		sql.WriteString("SELECT 'users', COUNT(*) FROM " + prefix + "users;\n")
		for _, column := range userColumns {
			// GROUP BY compares as WordPress does: by the collation of the
			// column, so mostly without the letter case.
			fmt.Fprintf(&sql, `
SELECT 'same', '%s', COUNT(*), CAST(MIN(ID) AS UNSIGNED), CAST(MAX(ID) AS UNSIGNED)
FROM %susers GROUP BY %s HAVING COUNT(*) > 1 ORDER BY MIN(ID);
`, column, prefix, column)
		}
	}

	rows, err := d.query(ctx, database, sql.String())
	if err != nil {
		return err
	}
	for _, row := range rows {
		switch {
		case len(row) == 3 && row[0] == "cell":
			number, err := strconv.Atoi(row[1])
			text, err2 := hex.DecodeString(row[2])
			if err != nil || err2 != nil || number >= len(keys) {
				return errUnknownAnswer
			}
			key := keys[number]
			i.cells[key] = append(i.cells[key], string(text))
		case len(row) == 2 && row[0] == "users":
			if i.users, err = strconv.Atoi(row[1]); err != nil {
				return errUnknownAnswer
			}
		case len(row) == 5 && row[0] == "same":
			i.same = append(i.same, fmt.Sprintf("%s users have the same %s, such as the IDs %s and %s",
				row[2], row[1], row[3], row[4]))
		default:
			return errUnknownAnswer
		}
	}
	return nil
}
