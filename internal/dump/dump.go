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

// Rules returns the changes of a new table: one for each of its columns, in
// the same order, or nil when the table has no rule.
type Rules func(columns []Column) []Change

// A Column is a column of a CREATE TABLE. Its Length is the number after the
// type, such as 60 for varchar(60), and 0 when there is none.
type Column struct {
	Name   string
	Length int
}

// A Change returns the new value of a cell. Both values are plain text,
// without the quotes and escapes of SQL. A nil Change keeps the column as it
// is. NULL always stays, and a value that does not change keeps its bytes.
type Change func(value string) (string, error)

// A Report says what is in a dump.
type Report struct {
	Objects []Object // in the order of the dump
	// Cut is set when the dump starts as one of mysqldump or mariadb-dump,
	// and does not end with their line "-- Dump completed".
	Cut bool
}

// An Object is a thing that the dump makes. An object that the dump makes
// again has only one entry, at its first place.
type Object struct {
	Kind    string // table, view, trigger, function, procedure, event, or sequence
	Name    string
	HasRule bool
	Rows    int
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
)

// The dump is not trusted, so there is a limit for all that this package keeps
// in memory. The rules can keep more: internal/replace has no limit for its
// list of replacements.
const (
	maxStatement = 16 << 20  // bytes
	maxNames     = 1_000_000 // objects, and columns of tables with a rule
	maxColumns   = 4096      // the limit of MySQL for a table
	maxName      = 256       // bytes, for the 64 characters that MySQL allows
)

// Copy copies the text of a dump from r to w, and changes the cells that the
// rules name. The text is not packed. After an error, w has a part of the
// dump. The error names the line, unless it comes from r or w.
func Copy(w io.Writer, r io.Reader, rules Rules) (report Report, err error) {
	const buffer = 64 << 10
	d := &reader{
		in:        bufio.NewReaderSize(r, buffer),
		out:       bufio.NewWriterSize(w, buffer),
		line:      1,
		delimiter: ";",
		rules:     rules,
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
