package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// An entry without where is for each row of its table. A where that says
// nothing looks the same, but its author wanted only some rows.
//
// M-004.AC-11 (F-25, F-26)
func TestWhereWithoutAColumnOrATextIsAMistake(t *testing.T) {
	program, err := buildProgram()
	if err != nil {
		t.Fatal(err)
	}
	good := filepath.Join(marksSite, "unchanged.sql")
	for name, where := range map[string]string{
		"empty": `{}`, "null": `null`, "text that is null": `{ "option_name": null }`,
	} {
		for list, entries := range map[string][2]string{
			"changes": {`{ "table": "options", "column": "option_value", "where": ` + where + ` }`, ``},
			"removed": {``, `{ "table": "options", "where": ` + where + ` }`},
		} {
			t.Run(name+" in "+list, func(t *testing.T) {
				t.Parallel()
				site := copySite(t, marksSite)
				expect(t, site, entries[0], entries[1])
				cmd := exec.Command(program, "-build", "mysql", site, good, good)
				cmd.Env = append(os.Environ(), "PATH="+t.TempDir()) // no docker command

				r := run(t, cmd)

				checkCode(t, r, 2)
				if r.stdout != "" || !strings.Contains(r.stderr, "changes.json") {
					t.Errorf("stdout = %q, stderr = %q; want only an error that names changes.json", r.stdout, r.stderr)
				}
			})
		}
	}
}
