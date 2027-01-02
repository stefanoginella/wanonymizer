package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The list of expected changes of a test site is changes.json in its folder.
// It names the cells that can have another value, and the rows that can go:
//
//	{
//	  "changes": [
//	    { "table": "users", "column": "user_login" },
//	    { "table": "options", "column": "option_value", "where": { "option_name": "connectors_*_api_key" } }
//	  ],
//	  "removed": [
//	    { "table": "options", "where": { "option_name": "_transient_*" } }
//	  ]
//	}
//
// A table has no prefix. Without where, an entry is for each row of the
// table. In where, each column must have this text, in any letter case, and
// a * stands for any text. Each other cell must have the same bytes as in the
// unchanged export, each other row must be there, and no row can be new.

// expect replaces the list of a copied site folder by these entries.
func expect(t *testing.T, site, changes, removed string) {
	t.Helper()
	list := `{ "changes": [` + changes + `], "removed": [` + removed + `] }`
	if err := os.WriteFile(filepath.Join(site, "changes.json"), []byte(list), 0o600); err != nil {
		t.Fatal(err)
	}
}

// With a mistake in the list, an entry could be for each row of a table, and
// then the check would say nothing about it.
//
// M-004.AC-11
func TestMistakeInTheListOfExpectedChangesStopsTheRun(t *testing.T) {
	program, err := buildProgram()
	if err != nil {
		t.Fatal(err)
	}
	good := filepath.Join(marksSite, "unchanged.sql")
	for name, c := range map[string]struct{ changes, removed string }{
		"unknown field":         {`{ "table": "usermeta", "column": "meta_value", "were": { "meta_key": "nickname" } }`, ``},
		"no table":              {`{ "column": "user_login" }`, ``},
		"table with the prefix": {`{ "table": "wp_users", "column": "user_login" }`, ``},
		"change without column": {`{ "table": "users" }`, ``},
		"removed column":        {``, `{ "table": "options", "column": "option_value" }`},
		"no JSON":               {`{ "table": "users", `, ``},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			site := copySite(t, marksSite)
			expect(t, site, c.changes, c.removed)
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
