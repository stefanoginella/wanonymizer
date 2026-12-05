package dump_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// tokenDump reads r to its end and returns each token as text, with its
// type, row, column, and statement, the output of a copy of every
// token, and the error that ended the read, nil at io.EOF.
func tokenDump(r io.Reader) ([]string, []byte, error) {
	var buf bytes.Buffer
	out, err := dump.CreateOutput("", "split.sql", &buf)
	if err != nil {
		return nil, nil, err
	}
	rd := dump.NewReader(r, "split.sql")
	var toks []string
	for {
		tok, err := rd.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			_ = out.Fail()
			return toks, buf.Bytes(), err
		}
		st := ""
		if tok.Stmt != nil {
			st = fmt.Sprintf("%s %s %q", tok.Stmt.Kind, tok.Stmt.Table, tok.Stmt.Columns)
		}
		toks = append(toks, fmt.Sprintf("%d %d.%d %q [%s]", tok.Type, tok.Row, tok.Column, tok.Raw, st))
		if err := out.WriteToken(tok); err != nil {
			return toks, nil, err
		}
	}
	err = out.Commit()
	return toks, buf.Bytes(), err
}

// splitReaders are the readers that hand the input over in pieces.
var splitReaders = map[string]func(io.Reader) io.Reader{
	"one byte": iotest.OneByteReader,
	"half":     iotest.HalfReader,
}

// F-20, M-004.AC-01 (supersedes M-003.AC-08) (risk: a rewritten value breaks the dump): a reader
// that gives the input in pieces, one byte or half a read at a time,
// gives the same tokens and statements, and a byte-identical copy, for
// each input of D-06.
func TestReaderGivesTheSameTokensThroughASplitReader(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(fixtureDir, "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	paths = append(paths, "") // the 64 KB comment below
	for _, p := range paths {
		if strings.HasSuffix(p, ".want.sql") {
			continue // an expected template, not a dump
		}
		var input []byte
		if p == "" {
			input = []byte("/*" + string(bytes.Repeat([]byte("x"), 64<<10-3)) + "*/\nSET @a = 1;\n")
		} else if input, err = os.ReadFile(p); err != nil { //nolint:gosec // G304: a fixture of the golden-dump tests
			t.Fatal(err)
		}
		want, wantOut, err := tokenDump(bytes.NewReader(input))
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		if !bytes.Equal(wantOut, input) {
			t.Fatalf("%s: the copy differs from the input", p)
		}
		for name, split := range splitReaders {
			t.Run(filepath.Base(p)+" "+name, func(t *testing.T) {
				got, gotOut, err := tokenDump(split(bytes.NewReader(input)))
				if err != nil {
					t.Fatalf("read: %v", err)
				}
				if len(got) != len(want) {
					t.Fatalf("%d tokens, want %d", len(got), len(want))
				}
				for i := range want {
					if got[i] != want[i] {
						t.Fatalf("token %d = %s, want %s", i, got[i], want[i])
					}
				}
				if !bytes.Equal(gotOut, input) {
					t.Errorf("the copy differs from the input")
				}
			})
		}
	}
}

// F-20 property: on any input, a reader that gives it one byte at a time
// or half a read at a time gives the same tokens, the same copy, and
// the same error as a reader that gives it whole.
func FuzzReaderReadsTheSameThroughASplitReader(f *testing.F) {
	addDumpSeeds(f)
	f.Fuzz(func(t *testing.T, input []byte) {
		want, wantOut, wantErr := tokenDump(bytes.NewReader(input))
		for name, split := range splitReaders {
			got, gotOut, gotErr := tokenDump(split(bytes.NewReader(input)))
			if fmt.Sprint(gotErr) != fmt.Sprint(wantErr) {
				t.Fatalf("%s: error %v, want %v", name, gotErr, wantErr)
			}
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("%s: tokens\n%q\nwant\n%q", name, got, want)
			}
			if !bytes.Equal(gotOut, wantOut) {
				t.Fatalf("%s: copy %q, want %q", name, gotOut, wantOut)
			}
		}
	})
}
