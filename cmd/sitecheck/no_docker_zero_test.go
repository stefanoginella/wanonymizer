package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Each value of this site has an open mark, so no value without a mark can
// stay. But a zero means nothing as long as nobody knows if the unchanged
// export holds each planted value.
//
// M-002.AC-11 (F-07)
func TestSiteWithOnlyOpenValuesShowsNoZeroWhenNotMeasured(t *testing.T) {
	site := copySite(t, marksSite)
	path := filepath.Join(site, "planted.json")
	const noMark, mark = "\"places\": [{", "\"open\": \"M-004\", \"places\": [{"
	list := readFile(t, path)
	if strings.Count(list, noMark) != 2 {
		t.Fatal("planted.json does not have two values without a mark")
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(list, noMark, mark)), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, v := range readPlanted(t, site, "mysql") {
		if v.Open == "" {
			t.Fatalf("%s has no open mark", v.Name)
		}
	}
	unchanged := filepath.Join(site, "unchanged.sql")
	incomplete := writeFile(t, "unchanged.sql", strings.Replace(readFile(t, unchanged), "+39 02 5550 0101", "", 1))
	cases := []struct {
		name string
		args []string
	}{
		{"no docker command", []string{"-build", "mysql", site, unchanged}},
		{"the unchanged export lacks a value", []string{"-only", "planted", "-build", "mysql", site, incomplete}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			program, err := buildProgram()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(program, append(c.args, filepath.Join(site, "only-open-stay.sql"))...)
			cmd.Env = append(os.Environ(), "PATH="+t.TempDir())

			r := run(t, cmd)

			got := parseReport(t, "only-open-stay.sql", r)
			checkCode(t, r, 2)
			if got.stay != "not measured" {
				t.Errorf("found %q, but planted values that stay: %q, want not measured", got.found, got.stay)
			}
		})
	}
}
