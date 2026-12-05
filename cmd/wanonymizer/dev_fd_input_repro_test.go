package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A FILE that names an open descriptor (/dev/fd/N, as /dev/stdin is
// with a redirected file) can share its offset with every other open of
// it, so a first pass would take the run's bytes. Such an input is read
// once, exactly as stdin: the same output, and the report's line on the
// names drawn on their own (M-003 D-09).
func TestDescriptorPathIsReadOnceLikeStdin(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no /dev/fd on Windows")
	}
	fixture := readTestdata(t, "wp-single-7.1.sql")
	for name, dump := range map[string][]byte{
		"under 64 KiB": fixture,
		"over 64 KiB":  append([]byte(strings.Repeat("-- padding line of the dump\n", 4096)), fixture...),
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			f, err := os.Open(filepath.Clean(writeFile(t, dir, "in.sql", dump)))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = f.Close() }()
			path := fmt.Sprintf("/dev/fd/%d", f.Fd())
			if _, err := os.Stat(path); err != nil {
				t.Skipf("%s: %v", path, err)
			}
			seed := "descriptor " + name
			got := runCLI(t, []string{"anonymize", path}, nil, testutil.SeededReader(seed))
			mustExit(t, got, 0)
			want := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader(seed))
			mustExit(t, want, 0)
			if !bytes.Equal(got.stdout, want.stdout) {
				t.Errorf("the output of %s (%d bytes) differs from the stdin run's (%d bytes)", path, len(got.stdout), len(want.stdout))
			}
			if !strings.Contains(string(got.stderr), "The dump was read once") {
				t.Errorf("the report lacks the line on the names drawn on their own:\n%s", got.stderr)
			}
		})
	}
}
