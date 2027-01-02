package main_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The run finds the other file only after it has closed its unfinished file.
//
// M-003.AC-08 (D-14), M-004.AC-08 (F-14)
func TestUnfinishedFileIsRemovedWhenAnotherFileGetsItsNameDuringTheRun(t *testing.T) {
	cases := []struct {
		name   string
		report []string
		want   []string
	}{
		{"copy.sql", nil, []string{"copy.sql"}},
		// The output is complete before the run writes the report, so it stays.
		{"report.json", []string{"--report", "report.json"}, []string{"copy.sql", "report.json"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			folder, _, finish := pausedRun(t, c.report...)
			if err := os.WriteFile(filepath.Join(folder, c.name), []byte("other"), 0o600); err != nil {
				t.Fatal(err)
			}

			if code := finish(); code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}
			if names := otherFiles(t, folder); !slices.Equal(names, c.want) {
				t.Errorf("the files next to the dump are %q, want %q", names, c.want)
			}
		})
	}
}
