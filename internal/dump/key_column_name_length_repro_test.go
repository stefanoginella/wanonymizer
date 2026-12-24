package dump_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// Q-016 F-06: the reader keeps the name of a key's column only up to the 64
// characters that a server takes, 256 bytes at most, so that 4,096 long
// names cannot fill the memory. A longer one stops the run with a reason
// that holds no byte of the name; the longest passes, also with each of its
// backticks doubled.
func TestReaderStopsOnAKeyColumnNameLongerThanAServerTakes(t *testing.T) {
	read := func(stmt string) error {
		r := dump.NewReader(strings.NewReader(stmt), "dump.sql")
		for {
			if _, err := r.Next(); err != nil {
				return err
			}
		}
	}
	for _, c := range []struct{ name, before, after string }{
		{"a key part of an ADD", "ALTER TABLE t ADD UNIQUE KEY u (", ");\n"},
		{"a key part of a CREATE TABLE", "CREATE TABLE t (a int, UNIQUE KEY u (", "));\n"},
		{"the column of a MODIFY", "ALTER TABLE t MODIFY ", " int KEY;\n"},
		{"the column of a CHANGE", "ALTER TABLE t CHANGE ", " b int KEY;\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, name := range []string{strings.Repeat("\U00010348", 64), strings.Repeat("``", 64)} {
				if err := read(c.before + "`" + name + "`" + c.after); !errors.Is(err, io.EOF) {
					t.Errorf("a name of 64 characters, %d bytes: error = %v, want none", len(name), err)
				}
			}
			for _, name := range []string{strings.Repeat("r", 257), "`" + strings.Repeat("r", 257) + "`"} {
				err := read(c.before + name + c.after)
				var e *dump.Error
				if !errors.As(err, &e) || !strings.Contains(e.Reason, "256 bytes") {
					t.Errorf("a name of 257 bytes: error = %v, want a stop that names the limit", err)
				} else if strings.Contains(e.Error(), "rrrr") {
					t.Errorf("error %q holds a byte of the name", e.Error())
				}
			}
		})
	}
}
