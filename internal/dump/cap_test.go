package dump_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// repeatReader gives n bytes of c without holding them.
type repeatReader struct {
	n int
	c byte
}

func (r *repeatReader) Read(p []byte) (int, error) {
	if r.n == 0 {
		return 0, io.EOF
	}
	k := min(len(p), r.n)
	for i := range p[:k] {
		p[i] = r.c
	}
	r.n -= k
	return k, nil
}

// F-16 (c), D-24: each token that is not a value stops the run past 64
// MiB, with the kind of where it is and no byte of it.
func TestReaderStopsOnATokenThatIsNotAValuePast64MiB(t *testing.T) {
	if testing.Short() {
		t.Skip("streams 64 MiB per case; runs without -short")
	}
	const past = 64<<20 + 1
	for _, c := range []struct {
		name, before string
		c            byte
		after, kind  string
	}{
		{"a space run between statements", "SET @a = 1;\n", ' ', "SET @b = 1;\n", "statement"},
		{"a space run in a statement", "SET @a =", '\t', "1;\n", "SET"},
		{"a -- comment", "-- ", 'r', "\n", "comment"},
		{"a # comment in a statement", "SET @a = 1 #", 'r', "\n;\n", "SET"},
		{"a /* */ comment", "/*", 'r', "*/\n", "comment"},
		{"a DELIMITER line", "DELIMITER ;", ';', "\n", "DELIMITER"},
		{"a word", "SET @", 'r', " = 1;\n", "SET"},
		{"a quoted name", "SET @`", 'r', "` = 1;\n", "SET"},
	} {
		t.Run(c.name, func(t *testing.T) {
			in := io.MultiReader(strings.NewReader(c.before), &repeatReader{n: past, c: c.c}, strings.NewReader(c.after))
			r := dump.NewReader(in, "dump.sql")
			var err error
			for err == nil {
				_, err = r.Next()
			}
			var e *dump.Error
			if !errors.As(err, &e) {
				t.Fatalf("error = %v, want a stop past 64 MiB", err)
			}
			if e.Kind != c.kind || !strings.Contains(e.Reason, "64 MiB") {
				t.Errorf("error kind %q reason %q, want kind %q and the 64 MiB stop", e.Kind, e.Reason, c.kind)
			}
			if strings.Contains(e.Error(), "rrrr") {
				t.Errorf("error %q holds a byte of the token", e.Error())
			}
		})
	}
}
