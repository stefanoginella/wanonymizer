package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A harmless value that is empty is in each cell, so its check would always
// pass. The case of an empty list needs Docker, and is in
// TestInternetRequestThatCannotRunLeavesTheWordPressChecksNotMeasured.
//
// M-002.AC-11 (F-22)
func TestMistakeInTheHarmlessListStopsTheRun(t *testing.T) {
	const place = `"place": { "table": "users", "column": "user_email", "where": { "ID": "2" } }`
	for name, entry := range map[string]string{
		"empty value": `{ "name": "report.amount", "value": "", ` + place + ` }`,
		"no value":    `{ "name": "report.amount", ` + place + ` }`,
		"no name":     `{ "value": "1234567.89", ` + place + ` }`,
		"no place":    `{ "name": "report.amount", "value": "1234567.89" }`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			program, err := buildProgram()
			if err != nil {
				t.Fatal(err)
			}
			site := copySite(t, marksSite)
			list := []byte(`{ "values": [` + entry + `] }`)
			if err := os.WriteFile(filepath.Join(site, "harmless.json"), list, 0o600); err != nil {
				t.Fatal(err)
			}
			good := filepath.Join(marksSite, "unchanged.sql")
			cmd := exec.Command(program, "-build", "mysql", site, good, good)
			cmd.Env = append(os.Environ(), "PATH="+t.TempDir()) // no docker command

			r := run(t, cmd)

			checkCode(t, r, 2)
			if r.stdout != "" || !strings.Contains(r.stderr, "harmless.json") {
				t.Errorf("stdout = %q, stderr = %q; want only an error that names harmless.json", r.stdout, r.stderr)
			}
		})
	}
}

// M-002.AC-11 (F-22)
func TestEmptyPlantedListStopsTheRun(t *testing.T) {
	good := filepath.Join(marksSite, "unchanged.sql")
	for _, file := range []string{"planted.json", "secrets-mysql.json"} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			site := copySite(t, marksSite)
			if err := os.WriteFile(filepath.Join(site, file), []byte(`{ "values": [] }`), 0o600); err != nil {
				t.Fatal(err)
			}

			r := sitecheck(t, "-only", "planted", "-build", "mysql", site, good, good)

			checkCode(t, r, 2)
			if r.stdout != "" || !strings.Contains(r.stderr, file) {
				t.Errorf("stdout = %q, stderr = %q; want only an error that names %s", r.stdout, r.stderr, file)
			}
		})
	}
}
