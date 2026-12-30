package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Each value of the core site has an open mark, so no value without a mark
// can stay. But without Docker nobody knows if the unchanged export holds
// each planted value, and then a zero means nothing.
//
// M-002.AC-11 (F-07)
func TestCoreSiteWithoutDockerShowsNoZero(t *testing.T) {
	const export = "mysql-mysqldump"
	wrongPlace := copySite(t, coreSite)
	path := filepath.Join(wrongPlace, "planted.json")
	const row, noRow = "\"user_id\": \"5\", \"meta_key\": \"first_name\"", "\"user_id\": \"9999\", \"meta_key\": \"first_name\""
	list := readFile(t, path)
	if strings.Count(list, row) != 1 {
		t.Fatalf("planted.json does not hold %s once", row)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(list, row, noRow, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, site string }{
		{"good lists", coreSite},
		{"a common word that the unchanged export lacks", wrongPlace},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			program, err := buildProgram()
			if err != nil {
				t.Fatal(err)
			}
			file := exportPath(c.site, export)
			cmd := exec.Command(program, "-build", "mysql", c.site, file, file)
			cmd.Env = append(os.Environ(), "PATH="+t.TempDir())

			r := run(t, cmd)

			got := parseReport(t, export+".sql.gz", r)
			checkCode(t, r, 2)
			if got.stay != "not measured" {
				t.Errorf("found %q, but planted values that stay: %q, want not measured", got.found, got.stay)
			}
		})
	}
}
