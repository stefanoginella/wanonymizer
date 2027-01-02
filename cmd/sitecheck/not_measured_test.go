package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// M-002.AC-11
func TestUnchangedExportWithoutAPlantedValueStopsTheRun(t *testing.T) {
	unchanged := readFile(t, filepath.Join(marksSite, "unchanged.sql"))
	incomplete := strings.Replace(unchanged, "+39 02 5550 0101", "", 1)
	if incomplete == unchanged {
		t.Fatal("the unchanged dump of the marks site holds no phone number")
	}

	r := sitecheck(t, "-only", "planted", "-build", "mysql", marksSite,
		writeFile(t, "unchanged.sql", incomplete), filepath.Join(marksSite, "open-phone-is-gone.sql"))

	got := parseReport(t, "open-phone-is-gone.sql", r)
	checkPlanted(t, got, "3 of 4", "not measured", "not measured")
	if got.failed != "not measured" {
		t.Errorf("failed checks: %s, want not measured", got.failed)
	}
	if reasons := strings.Join(got.detailsOf("not measured"), "\n"); !strings.Contains(reasons, "user.anna.phone") {
		t.Errorf("no line says that user.anna.phone is missing:\n%s", r.stdout)
	}
	checkCode(t, r, 2)
}

// M-002.AC-11
func TestMissingOrDamagedFileStopsTheRunWithItsName(t *testing.T) {
	good := filepath.Join(marksSite, "unchanged.sql")
	packed := readFile(t, writeGzip(t, "unchanged.sql.gz", readFile(t, good)))
	cut := writeFile(t, "cut.sql.gz", packed[:len(packed)*3/4])
	missing := filepath.Join(t.TempDir(), "missing.sql.gz")

	noSecrets := copySite(t, marksSite)
	if err := os.Remove(filepath.Join(noSecrets, "secrets-mysql.json")); err != nil {
		t.Fatal(err)
	}
	brokenList := copySite(t, marksSite)
	list := readFile(t, filepath.Join(brokenList, "planted.json"))
	if err := os.WriteFile(filepath.Join(brokenList, "planted.json"), []byte(list[:len(list)/2]), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name                     string
		site, unchanged, changed string
		wantStderr               string
	}{
		{"no unchanged export", marksSite, missing, good, "missing.sql.gz"},
		{"no changed export", marksSite, good, missing, "missing.sql.gz"},
		{"unchanged export is cut", marksSite, cut, good, "cut.sql.gz"},
		{"changed export is cut", marksSite, good, cut, "cut.sql.gz"},
		{"no list of secrets", noSecrets, good, good, "secrets-mysql.json"},
		{"planted list is cut", brokenList, good, good, "planted.json"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := sitecheck(t, "-only", "planted", "-build", "mysql", c.site, c.unchanged, c.changed)

			checkCode(t, r, 2)
			checkNothingIsZero(t, r)
			if !strings.Contains(r.stderr, c.wantStderr) {
				t.Errorf("stderr = %q, want it to name %s", r.stderr, c.wantStderr)
			}
			checkHidesValues(t, readPlanted(t, marksSite, "mysql"), r)
		})
	}
}

// M-002.AC-11
func TestWrongCallMeasuresNothingAndExitsWith2(t *testing.T) {
	good := filepath.Join(marksSite, "unchanged.sql")
	cases := []struct {
		name string
		args []string
	}{
		{"no argument", nil},
		{"one export", []string{"-build", "mysql", marksSite, good}},
		{"three exports", []string{"-build", "mysql", marksSite, good, good, good}},
		{"no build", []string{"-only", "planted", marksSite, good, good}},
		{"unknown build", []string{"-only", "planted", "-build", "postgres", marksSite, good, good}},
		{"unknown part", []string{"-only", "everything", "-build", "mysql", marksSite, good, good}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := sitecheck(t, c.args...)

			checkCode(t, r, 2)
			if r.stdout != "" {
				t.Errorf("stdout = %q, want it empty", r.stdout)
			}
			if r.stderr == "" {
				t.Error("stderr is empty, want the error")
			}
		})
	}
}

var dockerReason = regexp.MustCompile(`(?i)^not measured: [^:]+: .*docker`)

// The changed dump still holds the common word of the marks site, and only
// the database can tell that. So without Docker the first count is not known
// either, and it must not look like a zero.
//
// M-002.AC-11
func TestRunWithoutDockerSaysSoAndShowsNoZero(t *testing.T) {
	cases := []struct {
		name   string
		docker string // the script that stands in for the docker command
	}{
		{"no docker command", ""},
		{"Docker does not run", "#!/bin/sh\n" +
			"echo 'Cannot connect to the Docker daemon. Is the docker daemon running?' >&2\nexit 1\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			program, err := buildProgram()
			if err != nil {
				t.Fatal(err)
			}
			path := t.TempDir()
			if c.docker != "" {
				//nolint:gosec // the program must be able to start the script
				if err := os.WriteFile(filepath.Join(path, "docker"), []byte(c.docker), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(program, "-build", "mysql", marksSite,
				filepath.Join(marksSite, "unchanged.sql"), filepath.Join(marksSite, "only-open-stay.sql"))
			cmd.Env = append(os.Environ(), "PATH="+path)

			r := run(t, cmd)

			got := parseReport(t, "only-open-stay.sql", r)
			checkCode(t, r, 2)
			if got.stay != "not measured" {
				t.Errorf("planted values that stay: %s, want not measured", got.stay)
			}
			if got.failed != "not measured" {
				t.Errorf("failed checks: %s, want not measured", got.failed)
			}
			said := false
			for _, line := range got.details {
				said = said || dockerReason.MatchString(line)
			}
			if !said {
				t.Errorf("no line says that Docker is missing:\n%s", r.stdout)
			}
			checkHidesValues(t, readPlanted(t, marksSite, "mysql"), r)
		})
	}
}

// copySite copies a site folder into a new folder.
func copySite(t *testing.T, site string) string {
	t.Helper()
	folder := filepath.Join(t.TempDir(), "site")
	if err := os.CopyFS(folder, os.DirFS(site)); err != nil {
		t.Fatalf("copy %s: %v", site, err)
	}
	return folder
}
