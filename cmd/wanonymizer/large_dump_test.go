package main_test

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The dump and the output need 2 GB in the temporary folder. On Linux, the
// program starts with the highest memory use of the test itself, so the test
// writes and reads its files in small parts.
//
// M-003.AC-10
func TestDumpOf1GBWith1000000UsersNeedsAtMost1GBOfMemoryAnd90Seconds(t *testing.T) {
	if testing.Short() {
		t.Skip("writes 2 GB into the temporary folder")
	}
	const gigabyte = 1_000_000_000
	program, err := buildProgram() // without the race detector
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	writeLargeDump(t, filepath.Join(folder, "dump.sql"), 1_000_000, gigabyte)

	start := time.Now()
	r, state := measuredRun(t, program, folder, "dump.sql", "-o", "copy.sql")
	duration := time.Since(start)

	checkResult(t, r, result{"", "changed: wp_users (1000000 rows)\nnot changed: wp_notes\n" + endWarning, 0})
	if t.Failed() {
		return
	}
	if end := lastBytes(t, filepath.Join(folder, "copy.sql"), len(dumpEnd)); end != dumpEnd {
		t.Errorf("the output ends with %q, want %q", end, dumpEnd)
	}
	usage, ok := state.SysUsage().(*syscall.Rusage)
	if !ok {
		t.Fatal("the system gives no memory use")
	}
	memory := usage.Maxrss
	if runtime.GOOS == "linux" { // in kilobytes there, and in bytes on macOS
		memory *= 1024
	}
	t.Logf("memory: %d MB, time: %s", memory/1_000_000, duration.Round(time.Second/10))
	if memory > gigabyte {
		t.Errorf("the program needed %d MB of memory, want at most 1000", memory/1_000_000)
	}
	if duration > 90*time.Second {
		t.Errorf("the program needed %s, want at most 90 seconds", duration.Round(time.Second))
	}
}

// writeLargeDump writes a dump of at least this size with two INSERT lines:
// one for the users, and one for a table without a rule.
func writeLargeDump(t *testing.T, path string, users, size int) {
	t.Helper()
	file, err := os.Create(path) //nolint:gosec // a file in a folder of the test
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriterSize(file, 1<<20)
	written := 0
	write := func(text string) {
		n, _ := out.WriteString(text) // Flush returns the error
		written += n
	}
	write(dumpStart + createUsers("wp_users") + "INSERT INTO `wp_users` VALUES ")
	separator := ""
	for i := range users {
		write(separator + userRow(i+1, madeUpUser(i)))
		separator = ","
	}
	write(";\n" + createNotes + "INSERT INTO `wp_notes` VALUES (0,'')")
	rows := strings.Repeat(`,(1,'It\'s a note about nobody; it has 60 letters and some signs.')`, 1000)
	for written < size {
		write(rows)
	}
	write(";\n" + dumpEnd)
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func lastBytes(t *testing.T, path string, number int) string {
	t.Helper()
	file, err := os.Open(path) //nolint:gosec // a file in a folder of the test
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close() //nolint:errcheck // the file was only read
	if _, err := file.Seek(int64(-number), io.SeekEnd); err != nil {
		t.Fatal(err)
	}
	end, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(end)
}
