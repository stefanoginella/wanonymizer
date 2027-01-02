package main_test

import "testing"

// M-003.AC-08 (F-15)
func TestSystemErrorOfAFileStopsTheRunWithItsOwnText(t *testing.T) {
	cases := []struct{ name, input, output, stderr string }{
		{"dump that does not exist", "missing.sql", "copy.sql", "wanonymizer: missing.sql: no such file or directory\n"},
		{"folder of the output that does not exist", "dump.sql", "missing/copy.sql", "wanonymizer: missing/copy.sql: no such file or directory\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			folder := newFolder(t, map[string]string{"dump.sql": smallDump})
			before := filesIn(t, folder)

			r := wanonymizer(t, folder, c.input, "-o", c.output)

			checkResult(t, r, result{"", c.stderr, 1})
			checkFiles(t, folder, before)
		})
	}
}
