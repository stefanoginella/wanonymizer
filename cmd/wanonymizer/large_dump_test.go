package main_test

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The dump and the output need 2 GB in the temporary folder. On Linux, the
// program starts with the highest memory use of the test itself, so the test
// writes and reads its files in small parts.
//
// M-003.AC-10, M-004.AC-10
func TestDumpOf1GBWith1000000UsersAndCommentersNeedsAtMost1GBOfMemoryAnd90Seconds(t *testing.T) {
	if testing.Short() {
		t.Skip("writes 2 GB into the temporary folder")
	}
	const gigabyte = 1_000_000_000
	program, err := buildProgram() // without the race detector
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	notes := writeLargeDump(t, filepath.Join(folder, "dump.sql"), 1_000_000, gigabyte)

	start := time.Now()
	r, state := measuredRun(t, program, folder, "dump.sql", "-o", "copy.sql")
	duration := time.Since(start)

	checkResult(t, r, result{"", "changed: wp_users (1000000 rows)\n" +
		"changed: wp_usermeta (3000000 rows)\n" +
		"changed: wp_comments (1000000 rows)\n" +
		"emptied, no rule: wp_notes (" + number(notes, "row") + " removed)\n" + endWarning, 0})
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

// writeLargeDump writes a dump of at least this size, with one INSERT line
// for each table: the users with their data, one comment of another person for
// each user, and a table without a rule. It returns the rows of this table.
func writeLargeDump(t *testing.T, path string, users, size int) (notes int) {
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
	insert := func(create, table string, row func(i int) string) {
		write(create + "INSERT INTO `" + table + "` VALUES ")
		for i := range users {
			if i > 0 {
				write(",")
			}
			write(row(i))
		}
		write(";\n")
	}
	write(dumpStart)
	insert(createUsers("wp_users"), "wp_users", func(i int) string { return userRow(i+1, madeUpUser(i)) })
	insert(createCore("usermeta", "wp_usermeta"), "wp_usermeta", func(i int) string {
		u, id := madeUpUser(i), strconv.Itoa(i+1)
		return "(" + strconv.Itoa(3*i+1) + "," + id + ",'nickname','" + u.login + "')," +
			"(" + strconv.Itoa(3*i+2) + "," + id + ",'first_name','" + u.name + "')," +
			"(" + strconv.Itoa(3*i+3) + "," + id + ",'wp_capabilities','a:1:{s:10:\\\"subscriber\\\";b:1;}')"
	})
	const agent = "Mozilla/5.0 (X11; Linux x86_64; rv:146.0) Gecko/20100101 Firefox/146.0"
	content := strings.Repeat(`It\'s a made-up comment about nobody. `, 11)
	insert(createCore("comments", "wp_comments"), "wp_comments", func(i int) string {
		u := madeUpUser(users + i)
		return "(" + strconv.Itoa(i+1) + ",1,'" + u.name + "','" + u.email + "','" + u.url + "','" +
			fmt.Sprintf("2001:db8:%x:%x::17", i>>16, i&0xffff) +
			"','2026-12-31 10:00:00','2026-12-31 10:00:00','" + content + "',0,'1','" + agent + "','comment',0,0)"
	})
	write(createNotes + "INSERT INTO `wp_notes` VALUES (0,'')")
	rows := strings.Repeat(`,(1,'It\'s a note about nobody; it has 60 letters and some signs.')`, 1000)
	for notes = 1; written < size; notes += 1000 {
		write(rows)
	}
	write(";\n" + dumpEnd)
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return notes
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
