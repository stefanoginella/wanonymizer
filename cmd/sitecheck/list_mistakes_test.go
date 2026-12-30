package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A value that is not searched looks like one that is gone. So a mistake in
// a list must not end in a count. A value can also be in the wrong field,
// and then the error must not show it.
func TestMistakeInAListStopsTheRun(t *testing.T) {
	const email = "anna.rossi@example.net"
	cases := []struct {
		name, file, old, changed string
	}{
		{"unknown field", "planted.json", `"open": "M-005"`, `"opne": "M-005"`},
		{"field with another letter case", "planted.json", `"open": "M-005"`, `"Open": "M-005"`},
		{"value as the name of a field", "planted.json", `"value": "` + email + `"`, `"` + email + `": "value"`},
		{"field twice", "planted.json", `"kind": "common"`, `"kind": "common", "kind": "unique"`},
		{"value in the field of the name", "planted.json", `"name": "user.anna.email"`, `"name": "` + email + `"`},
		{"name twice", "planted.json", `"name": "user.anna.login"`, `"name": "user.anna.email"`},
		{"name in both lists", "secrets-mysql.json", `"name": "secret.pass.anna"`, `"name": "user.anna.email"`},
		{"unknown kind", "planted.json", `"kind": "common"`, `"kind": "comon"`},
		{"unknown mark", "planted.json", `"open": "M-005"`, `"open": "later"`},
		{"empty mark", "planted.json", `"open": "M-005"`, `"open": ""`},
		{"empty value", "planted.json", `"value": "` + email + `"`, `"value": ""`},
		{"no value", "planted.json", `"value": "` + email + `",`, ``},
		{"number as a value", "planted.json", `"value": "+39 02 5550 0101"`, `"value": 390255500101`},
		{"no place", "secrets-mysql.json", `[{ "table": "users", "column": "user_pass", "where": { "ID": "2" } }]`, `[]`},
		{"table with the prefix", "planted.json", `"table": "comments"`, `"table": "wp_comments"`},
		{"text after the list", "secrets-mysql.json", "]\n}", "]\n}\n{}"},
	}
	good := filepath.Join(marksSite, "unchanged.sql")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			site := copySite(t, marksSite)
			path := filepath.Join(site, c.file)
			list := readFile(t, path)
			changed := strings.Replace(list, c.old, c.changed, 1)
			if changed == list {
				t.Fatalf("%s does not hold %s", c.file, c.old)
			}
			if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
				t.Fatal(err)
			}

			r := sitecheck(t, "-only", "planted", "-build", "mysql", site, good, good)

			checkCode(t, r, 2)
			if r.stdout != "" {
				t.Errorf("stdout = %q, want it empty", r.stdout)
			}
			if !strings.Contains(r.stderr, c.file) {
				t.Errorf("stderr = %q, want it to name %s", r.stderr, c.file)
			}
			checkHidesValues(t, readPlanted(t, marksSite, "mysql"), r)
			if strings.Contains(r.stderr, "390255500101") {
				t.Error("stderr holds the number that is in the list as a value")
			}
		})
	}
}
