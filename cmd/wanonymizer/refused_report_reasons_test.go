package main_test

import (
	"os"
	"path/filepath"
	"testing"
)

// The reasons are those of -o, and each error names the file of the report
// and not the output.
//
// M-004.AC-08 (F-25)
func TestRefusedReportGivesItsReason(t *testing.T) {
	for _, c := range []struct {
		name, reason string
		args         []string
	}{
		{"report.json", "the report exists; use --force to replace it", []string{"-o", "new.sql"}},
		{"dump.sql", "the report is the input file", []string{"-o", "new.sql", "--force"}},
		{"link.json", "the report is the input file", []string{"-o", "new.sql", "--force"}},
		{"copy.sql", "the report is the output file", []string{"-o", "copy.sql", "--force"}},
		{"new.sql", "the report is the output file", []string{"-o", "new.sql"}},
		{"folder", "not a regular file", []string{"-o", "new.sql", "--force"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			folder := newFolder(t, map[string]string{"dump.sql": unreadable, "copy.sql": "old copy", "report.json": "old report"})
			if err := os.Symlink("dump.sql", filepath.Join(folder, "link.json")); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(folder, "folder"), 0o700); err != nil {
				t.Fatal(err)
			}

			r := wanonymizer(t, folder, append([]string{"dump.sql", "--report", c.name}, c.args...)...)

			checkResult(t, r, result{"", "wanonymizer: " + c.name + ": " + c.reason + "\n", 1})
		})
	}
}
