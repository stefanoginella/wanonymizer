package dump_test

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// Q-016 F-06: the reader keeps at most 4,096 columns of the PRIMARY KEY and
// UNIQUE keys of one statement, more than any server takes, so that a
// small gzip file cannot fill the memory: one more stops the run with a
// fixed reason, in each place where a key names a column.
func TestReaderStopsOnAStatementWithTooManyKeyColumns(t *testing.T) {
	const limit = 4096
	for _, c := range []struct {
		name, before, each, after string
	}{
		{"key parts of an ADD", "ALTER TABLE t ADD UNIQUE KEY u (a", ",a", ")"},
		{"keys of an ALTER TABLE", "ALTER TABLE t ADD UNIQUE (a)", ", ADD UNIQUE (a(3))", ""},
		{"attributes of a MODIFY", "ALTER TABLE t MODIFY a int KEY", " KEY", ""},
		{"attributes of a CHANGE", "ALTER TABLE t CHANGE a b int KEY", " KEY", ""},
		{"key parts of a CREATE TABLE", "CREATE TABLE t (a int, UNIQUE KEY u (a", ",a", "))"},
		{"attributes of a CREATE TABLE", "CREATE TABLE t (a int KEY", " KEY", ")"},
	} {
		t.Run(c.name, func(t *testing.T) {
			read := func(columns int) error {
				r := dump.NewReader(strings.NewReader(c.before+strings.Repeat(c.each, columns-1)+c.after+";\n"), "dump.sql")
				for {
					if _, err := r.Next(); err != nil {
						return err
					}
				}
			}
			if err := read(limit); !errors.Is(err, io.EOF) {
				t.Errorf("%d key columns: error = %v, want none", limit, err)
			}
			var e *dump.Error
			if err := read(limit + 1); !errors.As(err, &e) || !strings.Contains(e.Reason, "4096 columns") {
				t.Errorf("%d key columns: error = %v, want a stop that names the limit", limit+1, err)
			}
		})
	}
}

// Q-016 F-06: the most keys that a server takes, 64 of 32 columns each,
// pass in one statement.
func TestReaderReadsTheMostKeysThatAServerTakes(t *testing.T) {
	const keys, parts = 64, 32
	var cols, items []string
	for i := range keys * parts {
		cols = append(cols, fmt.Sprintf("c%d", i))
	}
	for i := range keys {
		items = append(items, "UNIQUE KEY ("+strings.Join(cols[i*parts:(i+1)*parts], ",")+")")
	}
	for _, stmt := range []string{
		"CREATE TABLE t (" + strings.Join(cols, " int,") + " int," + strings.Join(items, ",") + ");\n",
		"ALTER TABLE t ADD " + strings.Join(items, ", ADD ") + ";\n",
	} {
		if st := lastStatement(t, stmt); len(st.Unique) != keys*parts {
			t.Errorf("%s: %d key columns, want %d", st.Kind, len(st.Unique), keys*parts)
		}
	}
}
