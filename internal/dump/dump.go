// Package dump copies the text of a database dump. It reads the dump as a
// stream, passes on each byte that no rule changes, and stops at a statement
// that it does not know.
package dump

import (
	"bufio"
	"errors"
	"fmt"
	"io"
)

// Rules returns the rules of a new table with these columns. It returns nil
// for a table without a rule: then the output has the table without its rows.
type Rules func(columns []Column) *TableRules

// A Column is a column of a CREATE TABLE.
type Column struct {
	Name string
	// Length is the number after the type, such as 60 for varchar(60), and 0
	// when there is none. For a text, it counts characters.
	Length int
	// Bytes is the limit of a type that has one without a number, such as 255
	// for tinytext. It is 0 for each other type, and for longtext, which can
	// hold more than a whole row here.
	Bytes   int
	charset string // in small letters; binary for a type that is no text
}

// TableRules are the rules of one table.
type TableRules struct {
	// Users is set for a users table. Files.Copy stops at a dump without one.
	Users bool
	// Needs are the places of the columns that decide what happens to a row,
	// such as its key. A run stops at an INSERT that does not name them all.
	Needs []int
	// Change gets each row before a part of it is written. An error ends the
	// run. Its text is printed, so it must not hold a part of the row.
	Change func(row *Row) error
}

// A Report says what is in a dump.
type Report struct {
	Objects []Object // in the order of the dump
	// Cut is set when the dump starts as one of mysqldump or mariadb-dump,
	// and does not end with their line "-- Dump completed".
	Cut bool
}

// An Object is a thing that the dump makes. A table that the dump makes again
// has one more entry, because the rows of the first one are still in the
// output. Any other object has only one entry, at its first place.
type Object struct {
	Kind     string // table, view, trigger, function, procedure, event, or sequence
	Database string // empty when the dump does not name it
	Name     string
	Rules    *TableRules // what Rules returned for this table: nil without a rule
	Rows     int         // in the dump, also the removed ones
	Removed  int
}

// The reasons to stop. They never hold a part of the dump, because that can
// be a personal value.
var (
	errUnknown = errors.New("unknown statement")
	errCut     = errors.New("the dump ends inside a statement")
	errRow     = errors.New("a row does not have one value for each column")
	errNoTable = errors.New("rows without a CREATE TABLE before them")
	errCharset = errors.New("character set not supported")
	errSQLMode = errors.New("SQL mode not supported")
	errTooLong = errors.New("a statement is too long")
	errLongRow = errors.New("a row is too long")
	errNoKey   = errors.New("a row does not name its key")
)

// The dump is not trusted, so there is a limit for all that this package keeps
// in memory. The rules can keep more: internal/replace has no limit for its
// list of replacements.
const (
	maxStatement = 16 << 20  // bytes, without the rows of an INSERT
	maxRow       = 64 << 20  // bytes, for a row of a table with rules
	largeRow     = 8 << 20   // bytes, for a row that first gets the memory of earlier ones
	maxNames     = 1_000_000 // objects, and columns of tables with a rule
	maxColumns   = 4096      // the limit of MySQL for a table
	maxName      = 256       // bytes, for the 64 characters that MySQL allows
)

// Copy copies the text of a dump from r to w, and changes and removes rows as
// the rules say. Without rules, each byte stays. The text is not packed. After
// an error, w has a part of the dump. The error names the line, unless it
// comes from r or w.
func Copy(w io.Writer, r io.Reader, rules Rules) (report Report, err error) {
	const buffer = 64 << 10
	d := &reader{
		in:        bufio.NewReaderSize(r, buffer),
		out:       bufio.NewWriterSize(w, buffer),
		line:      1,
		delimiter: ";",
		rules:     rules,
		client:    "utf8mb4",
		clients:   map[string]string{},
		tables:    map[key]*table{},
		places:    map[key]int{},
	}
	defer func() {
		switch p := recover().(type) {
		case nil:
		case stopped:
			report, err = Report{}, p.err
		default:
			panic(p)
		}
	}()
	d.dump()
	return d.report, d.out.Flush()
}

// stopped is the value of the panic that ends a run. Copy recovers it.
type stopped struct{ err error }

// stop ends the run with a reason and the line of the statement or row.
func (r *reader) stop(reason error) {
	panic(stopped{fmt.Errorf("line %d: %w", r.at, reason)})
}
