package anonymize_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
)

// runDump runs anonymize.Run with opts and dump as its input FILE,
// written to dump.sql in a new temporary folder: the run reads a dump
// only from a regular file (M-011).
func runDump(t *testing.T, opts anonymize.Options, dump string, stdout, stderr io.Writer, random io.Reader) error {
	t.Helper()
	opts.Input = filepath.Join(t.TempDir(), "dump.sql")
	if err := os.WriteFile(opts.Input, []byte(dump), 0o600); err != nil {
		t.Fatal(err)
	}
	return anonymize.Run(opts, nil, stdout, stderr, random)
}
