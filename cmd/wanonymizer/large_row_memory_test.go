package main_test

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

// The first version needed almost 9 GB for this text, and 800 MB for this
// value of an image. A large row must leave room for the list of replacements,
// which needs 300 MB for the people in the dump of 1 GB.
//
// On Linux, the program starts with the highest memory use of the test itself,
// so the test writes its file in small parts.
//
// M-004.AC-10
func TestRowJustBelow64MBNeedsAtMost600MBOfMemory(t *testing.T) {
	const row, limit = 67_000_000, 600_000_000
	// An image with very many keywords. Only the first one is a text.
	const keywords = `a:1:{s:10:"image_meta";a:1:{s:8:"keywords";a:%d:{i:0;s:7:"Plovdiv";`
	cases := []struct{ name, table, key, start, part, end string }{
		{"text with very many short words", "usermeta", "description", "", "li ", ""},
		{"serialized value with very many parts", "postmeta", "_wp_attachment_metadata",
			fmt.Sprintf(keywords, row/len("i:1;N;")+1), "i:1;N;", "}}}"},
	}
	program, err := buildProgram() // without the race detector
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			folder, table := t.TempDir(), "wp_"+c.table
			before, after, _ := strings.Cut(withUsers(createCore(c.table, table),
				insertCore(c.table, table, meta(c.key, c.start+"<parts>"+c.end))), "<parts>")
			file, err := os.Create(filepath.Join(folder, "dump.sql")) //nolint:gosec // a file in a folder of the test
			if err != nil {
				t.Fatal(err)
			}
			out := bufio.NewWriter(file) // Flush returns the error of each write
			_, _ = out.WriteString(before)
			for range row / len(c.part) {
				_, _ = out.WriteString(c.part)
			}
			_, _ = out.WriteString(after)
			if err := out.Flush(); err != nil {
				t.Fatal(err)
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}

			r, state := measuredRun(t, program, folder, "dump.sql", "-o", "copy.sql")

			checkResult(t, r, result{"", "changed: wp_users (2 rows)\nchanged: " + table + " (1 row)\n" + endWarning, 0})
			usage, ok := state.SysUsage().(*syscall.Rusage)
			if !ok {
				t.Fatal("the system gives no memory use")
			}
			memory := usage.Maxrss
			if runtime.GOOS == "linux" { // in kilobytes there, and in bytes on macOS
				memory *= 1024
			}
			t.Logf("memory: %d MB", memory/1_000_000)
			if memory > limit {
				t.Errorf("the program needed %d MB of memory, want at most 600", memory/1_000_000)
			}
		})
	}
}
