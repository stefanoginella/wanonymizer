package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-35, M-004.AC-07 (D-03): on stdin, the sweep knows only the users
// whose rows came before a value, so the values of known users in the
// plugin table before wp_users stay; the report of a stdin run says so
// in one not-checked line, in both reports, and that of a FILE run,
// where every user is known, does not.
func TestAnonymizeReportSaysThatAOnePassRunKeptUsersValuesBeforeTheirTable(t *testing.T) {
	in := readTestdata(t, "sweep-known-users.sql")
	const phrase = "before its users table"
	for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
		t.Run(input, func(t *testing.T) {
			dir := t.TempDir()
			reportFile := filepath.Join(dir, "report.json")
			args := []string{"anonymize", "--report", reportFile}
			var stdin []byte
			if input == testutil.FileInput {
				args = append(args, writeFile(t, dir, "dump.sql", in))
			} else {
				stdin = in
			}
			r := runCLI(t, args, bytes.NewReader(stdin), testutil.SeededReader("one pass"))
			mustExit(t, r, 0)
			rep := decodeReport(t, readFile(t, reportFile))
			n := 0
			for _, l := range rep.NotChecked {
				if strings.Contains(l, phrase) {
					n++
					if !strings.Contains(string(r.stderr), l) {
						t.Errorf("the text report lacks the not_checked line %q", l)
					}
				}
			}
			if want := map[string]int{testutil.FileInput: 0, testutil.StdinInput: 1}[input]; n != want {
				t.Errorf("%d not_checked lines say %q, want %d: %q", n, phrase, want, rep.NotChecked)
			}
		})
	}
}
