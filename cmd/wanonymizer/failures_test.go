package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// failureLine is the last line of a failed run's output (D-14), without
// its delimiter: the protocol line that makes an import fail.
const failureLine = "wanonymizer: run failed, dump incomplete"

const (
	stopHeader = "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n" +
		"/*!40101 SET NAMES utf8mb4 */;\n"
	stopUsersTable = "CREATE TABLE `wp_users` (\n" +
		"  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `user_login` varchar(60) NOT NULL DEFAULT '',\n" +
		"  `user_pass` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_nicename` varchar(50) NOT NULL DEFAULT '',\n" +
		"  `user_email` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `user_url` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
		"  `user_activation_key` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_status` int NOT NULL DEFAULT '0',\n" +
		"  `display_name` varchar(250) NOT NULL DEFAULT '',\n" +
		"  PRIMARY KEY (`ID`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	stopUsersRow = "INSERT INTO `wp_users` VALUES (7901,'rcnry_stop_login','$P$Brcnry.stop.pass'," +
		"'rcnry-stop-nice','rcnry.stop@mail.test','https://rcnry-stop.test','2019-03-04 05:06:07'," +
		"'1700000000:rcnry-stop-key',0,'Rcnry Stop Display');\n"
	// stopBase is a valid dump; each stop case adds its statement.
	stopBase = stopHeader + stopUsersTable + stopUsersRow
)

// stopCase is a dump that holds a statement that D-11 or D-07 stops on.
// The error names the line on which the statement starts.
type stopCase struct {
	name   string
	before string // the dump before the statement
	stmt   string // the statement and what follows it
	kind   string // a keyword of the statement's kind (D-15)
	delim  string // the delimiter at the statement
}

func (c stopCase) line() int { return strings.Count(c.before, "\n") + 1 }

func stopCases() []stopCase {
	cases := []stopCase{
		{name: "truncated INSERT", before: stopBase, kind: "INSERT", delim: ";",
			stmt: "INSERT INTO `wp_users` VALUES (7902,'rcnry_trunc_login','$P$Brcnry.trunc.pass',"},
		// The quote opens on the statement's first line and never closes:
		// the error names the line of the statement, not the end of input.
		{name: "unclosed quote", before: stopBase, kind: "INSERT", delim: ";",
			stmt: "INSERT INTO `wp_users` VALUES (7903,'rcnry_open_login','$P$Brcnry.open.pass','rcnry-open-nice);\n" +
				"/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;\n\n-- Dump completed on 2026-11-27 10:00:00\n"},
		{name: "UPDATE", before: stopBase, kind: "UPDATE", delim: ";",
			stmt: "UPDATE `wp_users` SET `user_email` = 'rcnry.update@mail.test' WHERE `ID` = 7901;\n"},
		{name: "INSERT SELECT", before: stopBase, kind: "INSERT", delim: ";",
			stmt: "INSERT INTO `wp_users` SELECT * FROM `wp_users_copy` WHERE `user_login` = 'rcnry_select_login';\n"},
		{name: "LOAD DATA", before: stopBase, kind: "LOAD DATA", delim: ";",
			stmt: "LOAD DATA INFILE '/tmp/rcnry_load.txt' INTO TABLE `wp_users`;\n"},
		{name: "literal in ON DUPLICATE KEY UPDATE", before: stopBase, kind: "INSERT", delim: ";",
			stmt: "INSERT INTO `wp_users` (`ID`, `user_login`) VALUES (7904,'rcnry_dup_login') " +
				"ON DUPLICATE KEY UPDATE `user_email` = 'rcnry.dup@mail.test';\n"},
		{name: "SET character_set_client gbk", before: stopBase, kind: "SET", delim: ";",
			stmt: "/*!40101 SET character_set_client = gbk */;\n"},
		{name: "UPDATE in a DELIMITER ;; block", before: stopBase + "DELIMITER ;;\n", kind: "UPDATE", delim: ";;",
			stmt: "UPDATE `wp_users` SET `user_url` = 'https://rcnry-delim.test' WHERE `ID` = 7901;;\nDELIMITER ;\n"},
		{name: "users table with unknown columns", before: stopHeader, kind: "INSERT", delim: ";",
			stmt: "INSERT INTO `wp_users` VALUES (7905,'rcnry_nocols_login','$P$Brcnry.nocols.pass'," +
				"'rcnry-nocols-nice','rcnry.nocols@mail.test','','2019-03-04 05:06:07','',0,'Rcnry Nocols');\n"},
	}
	// Every charset of D-11, in the plain and the conditional form.
	for i, cs := range []string{"big5", "cp932", "gb18030", "gbk", "sjis", "ucs2", "utf16", "utf16le", "utf32"} {
		stmt := "SET NAMES " + cs + ";\n"
		if i%2 == 0 {
			stmt = "/*!40101 SET NAMES " + cs + " */;\n"
		}
		cases = append(cases, stopCase{name: "SET NAMES " + cs, before: stopBase, stmt: stmt, kind: "SET NAMES", delim: ";"})
	}
	return cases
}

// M-002.AC-04: a statement that the run stops on gives exit 1, an error
// that names the input, the statement's line and kind, and no value; no
// -o file; and, on stdout, the failure line in the current delimiter as
// the last line, with the output ending outside any string.
func TestAnonymizeStopsOnAStatementItCannotRewrite(t *testing.T) {
	for _, c := range stopCases() {
		t.Run(c.name, func(t *testing.T) {
			dump := []byte(c.before + c.stmt)
			dir := t.TempDir()
			file := writeFile(t, dir, "dump.sql", dump)

			r := runCLI(t, []string{"anonymize", file}, nil, testutil.SeededReader(c.name))
			checkFailedRun(t, r, c.delim)
			checkStatementError(t, r.stderr, file, c.line(), c.kind)

			r = runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader(c.name))
			checkFailedRun(t, r, c.delim)
			checkStatementError(t, r.stderr, "stdin", c.line(), c.kind)

			outDir := t.TempDir()
			r = runCLI(t, []string{"anonymize", file, "-o", filepath.Join(outDir, "out.sql")}, nil, testutil.SeededReader(c.name))
			if r.code != 1 {
				t.Errorf("with -o: exit code %d, want 1; stderr:\n%s", r.code, r.stderr)
			}
			checkStatementError(t, r.stderr, file, c.line(), c.kind)
			assertNoCanary(t, "stderr with -o", r.stderr, ruledCanary)
			assertEmptyDir(t, outDir)
		})
	}
}

// M-002.AC-04: an input that cannot be read (a missing file, a read
// error, a cut gzip stream) gives exit 1, an error that names the input,
// no -o file, and the failure line as the last line of stdout.
func TestAnonymizeFailsWhenTheInputCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.sql")
	gz := gzipMembers(t, []byte(stopBase+strings.Repeat(stopUsersRow, 50)), "")
	cut := writeFile(t, dir, "cut.sql.gz", gz[:len(gz)/2])

	cases := []struct {
		name   string
		args   []string
		stdin  io.Reader
		prefix string // the start of the error line: wanonymizer: <input>:
	}{
		{"missing file", []string{"anonymize", missing}, nil, "wanonymizer: " + missing + ": "},
		{"read error", []string{"anonymize"},
			io.MultiReader(strings.NewReader(stopBase), errReader{}), "wanonymizer: stdin:"},
		{"cut gzip stream", []string{"anonymize", cut}, nil, "wanonymizer: " + cut + ":"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := runCLI(t, c.args, c.stdin, testutil.SeededReader(c.name))
			checkFailedRun(t, r, ";")
			if !hasLinePrefix(r.stderr, c.prefix) {
				t.Errorf("stderr has no line that starts with %q; stderr:\n%s", c.prefix, r.stderr)
			}
		})
	}

	for _, c := range cases {
		if c.stdin != nil {
			continue
		}
		t.Run(c.name+" with -o", func(t *testing.T) {
			outDir := t.TempDir()
			r := runCLI(t, append(c.args, "-o", filepath.Join(outDir, "out.sql")), nil, testutil.SeededReader(c.name))
			if r.code != 1 {
				t.Errorf("exit code %d, want 1; stderr:\n%s", r.code, r.stderr)
			}
			if !hasLinePrefix(r.stderr, c.prefix) {
				t.Errorf("stderr has no line that starts with %q; stderr:\n%s", c.prefix, r.stderr)
			}
			assertEmptyDir(t, outDir)
		})
	}
}

// M-002.AC-04: an output that cannot be written gives exit 1 and an
// error that names the output and holds no value from the dump.
func TestAnonymizeFailsWhenTheOutputCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	file := writeFile(t, dir, "dump.sql", []byte(stopBase))

	t.Run("stdout", func(t *testing.T) {
		var stderr bytes.Buffer
		code := run([]string{"anonymize", file}, bytes.NewReader(nil), &failingWriter{room: 16}, &stderr,
			testutil.SeededReader("stdout"))
		if code != 1 {
			t.Errorf("exit code %d, want 1; stderr:\n%s", code, stderr.Bytes())
		}
		if !hasLineWith(stderr.Bytes(), "wanonymizer: ", "stdout") {
			t.Errorf("stderr has no error line that names stdout; stderr:\n%s", stderr.Bytes())
		}
		assertNoCanary(t, "stderr", stderr.Bytes(), ruledCanary)
	})

	t.Run("-o in a missing folder", func(t *testing.T) {
		out := filepath.Join(dir, "missing", "out.sql")
		r := runCLI(t, []string{"anonymize", file, "-o", out}, nil, testutil.SeededReader("-o"))
		if r.code != 1 {
			t.Errorf("exit code %d, want 1; stderr:\n%s", r.code, r.stderr)
		}
		if !hasLineWith(r.stderr, "wanonymizer: ", out) {
			t.Errorf("stderr has no error line that names %s; stderr:\n%s", out, r.stderr)
		}
		assertNoCanary(t, "stderr", r.stderr, ruledCanary)
		if _, err := os.Stat(filepath.Dir(out)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("the run created %s (err %v)", filepath.Dir(out), err)
		}
	})
}

// checkFailedRun checks exit 1, no value on stderr or stdout, and the
// end of stdout: a comment line, then the failure line in delim, with no
// string or comment left open (D-14).
func checkFailedRun(t *testing.T, r result, delim string) {
	t.Helper()
	if r.code != 1 {
		t.Errorf("exit code %d, want 1; stderr:\n%s", r.code, r.stderr)
	}
	assertNoCanary(t, "stderr", r.stderr, ruledCanary)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	end := regexp.MustCompile(`(?:^|\n)-- [^\n]*\n` + regexp.QuoteMeta(failureLine+delim) + `\n$`)
	if !end.Match(r.stdout) {
		t.Errorf("stdout does not end in a comment line and %q; its end:\n%q",
			failureLine+delim, r.stdout[max(0, len(r.stdout)-200):])
	}
	if open := testutil.OpenAtEnd(r.stdout); open != "" {
		t.Errorf("stdout ends inside %s", open)
	}
}

// checkStatementError checks for the D-15 line
// wanonymizer: <input>:<line>: <kind>: <reason>, whose kind holds kind.
func checkStatementError(t *testing.T, stderr []byte, input string, line int, kind string) {
	t.Helper()
	prefix := fmt.Sprintf("wanonymizer: %s:%d: ", input, line)
	for _, l := range strings.Split(string(stderr), "\n") {
		rest, ok := strings.CutPrefix(l, prefix)
		if !ok {
			continue
		}
		if k, _, ok := strings.Cut(rest, ": "); ok && strings.Contains(k, kind) {
			return
		}
	}
	t.Errorf("stderr has no line %q<kind with %s>: <reason>; stderr:\n%s", prefix, kind, stderr)
}

func hasLinePrefix(b []byte, prefix string) bool {
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, prefix) {
			return true
		}
	}
	return false
}

func hasLineWith(b []byte, prefix, part string) bool {
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, prefix) && strings.Contains(l, part) {
			return true
		}
	}
	return false
}

func assertEmptyDir(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Errorf("a failed run left %s in the -o folder", e.Name())
	}
}

// errReader fails every read, as a broken disk or pipe does.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("injected read failure") }

// failingWriter takes room bytes, then fails every write.
type failingWriter struct{ room int }

func (w *failingWriter) Write(p []byte) (int, error) {
	if len(p) <= w.room {
		w.room -= len(p)
		return len(p), nil
	}
	n := w.room
	w.room = 0
	return n, errors.New("injected write failure")
}
