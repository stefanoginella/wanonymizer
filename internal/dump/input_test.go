package dump_test

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// gzipped compresses each part as a gzip member of its own.
func gzipped(t *testing.T, parts ...[]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	for _, p := range parts {
		zw := gzip.NewWriter(&buf)
		if _, err := zw.Write(p); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

// M-004.AC-01 (supersedes M-003.AC-08): a dump reads the same from a file and from stdin, plain
// or gzip-compressed, with UpdraftPlus's several gzip members read in
// turn.
func TestOpenInputReadsAFileOrStdinPlainOrGzip(t *testing.T) {
	data := readFixture(t, "updraftplus-1.26.sql")
	split := bytes.Index(data, []byte("# Table: `wp_acme_stats`"))
	if split <= 0 {
		t.Fatal("the fixture has no second table")
	}
	oneMember := gzipped(t, data)
	twoMembers := gzipped(t, data[:split], data[split:])

	dir := t.TempDir()
	write := func(name string, b []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	plainFile := write("dump.sql", data)
	gzFile := write("dump.sql.gz", oneMember)
	gz2File := write("dump2.sql.gz", twoMembers)

	cases := []struct {
		name  string
		path  string
		stdin []byte
		want  string // the input's name
	}{
		{"plain file", plainFile, nil, plainFile},
		{"gzip file", gzFile, nil, gzFile},
		{"gzip file with two members", gz2File, nil, gz2File},
		{"plain stdin", "", data, "stdin"},
		{"gzip stdin with two members", "", twoMembers, "stdin"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in, err := dump.OpenInput(c.path, bytes.NewReader(c.stdin))
			if err != nil {
				t.Fatal(err)
			}
			got, err := io.ReadAll(in)
			if err != nil {
				t.Fatal(err)
			}
			if err := in.Close(); err != nil {
				t.Fatal(err)
			}
			if in.Name != c.want {
				t.Errorf("Name = %q, want %q", in.Name, c.want)
			}
			if !bytes.Equal(got, data) {
				t.Errorf("read %d bytes that differ from the %d bytes of the dump", len(got), len(data))
			}
		})
	}
}

// M-002.AC-04: a missing input file gives an error that names it,
// outside any statement.
func TestOpenInputNamesAMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.sql")
	_, err := dump.OpenInput(path, nil)
	var e *dump.Error
	if !errors.As(err, &e) || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("error = %v, want a *dump.Error of a missing file", err)
	}
	if e.Line != 0 || !strings.HasPrefix(e.Error(), path+": ") {
		t.Errorf("error %q (line %d), want one that starts with %q and has no line", e.Error(), e.Line, path+": ")
	}
}

// M-002.AC-04: a gzip stream that is cut short stops the reader with an
// error that names the input and holds no value of the dump.
func TestReaderStopsOnACutGzipStream(t *testing.T) {
	data := []byte(stopBase + strings.Repeat("INSERT INTO `wp_users` VALUES (2,'rcnry_cut');\n", 200))
	gz := gzipped(t, data)
	in, err := dump.OpenInput("", bytes.NewReader(gz[:len(gz)/2]))
	if err != nil {
		t.Fatal(err)
	}
	r := dump.NewReader(in, "stdin")
	for err == nil {
		_, err = r.Next()
	}
	var e *dump.Error
	if !errors.As(err, &e) || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("error = %v, want a *dump.Error of a cut stream", err)
	}
	if e.Input != "stdin" || e.Line != 0 || strings.Contains(e.Error(), canary) {
		t.Errorf("error %q, want one that names stdin, outside a statement, with no value", e.Error())
	}
}
