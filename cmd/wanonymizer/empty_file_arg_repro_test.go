package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// An empty FILE argument names no file: AC-01 usage error expected.
func TestAnonymizeEmptyFileArgIsUsageError(t *testing.T) {
	args := []string{"anonymize", ""}
	var stdout, stderr bytes.Buffer
	code := run(args, bytes.NewReader(nil), &stdout, &stderr, testutil.SeededReader("repro"))
	line, _, _ := strings.Cut(stderr.String(), "\n")
	t.Logf("exit %d; stderr first line %q; stdout %q", code, line, stdout.String())
	if code != exitUsage || line != noFileLine {
		t.Errorf("exit %d, stderr %q; want exit 2 and %q", code, line, noFileLine)
	}
}
