package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// fakeDocker returns the environment for a program that finds this script
// as the docker command.
func fakeDocker(t *testing.T, script string) []string {
	t.Helper()
	folder := t.TempDir()
	//nolint:gosec // the program must be able to start the script
	if err := os.WriteFile(filepath.Join(folder, "docker"), []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	return append(os.Environ(), "PATH="+folder+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// Without the image that WP-CLI is made from, each of the many runs asks
// Docker Hub for it, and one refused request makes the check red.
//
// M-002.AC-12 (F-28)
func TestMakeSitesDownloadsTheImageOfWPCLIBeforeTheFirstRun(t *testing.T) {
	site := copySite(t, coreSite)
	for _, export := range exports[1:] {
		if err := os.Remove(exportPath(site, export)); err != nil {
			t.Fatal(err)
		}
	}
	calls := filepath.Join(t.TempDir(), "calls")
	cmd := exec.Command("make", "sites", "SITE="+site)
	cmd.Dir = filepath.Join("..", "..")
	// No image is here yet, and each other command does nothing.
	cmd.Env = fakeDocker(t, `echo "$@" >>'`+calls+`'`+"\n"+`[ "$1" != image ]`+"\n")

	run(t, cmd)

	from := regexp.MustCompile(`(?m)^FROM (\S+)$`).FindStringSubmatch(readFile(t, filepath.Join(site, "Dockerfile")))
	if from == nil {
		t.Fatal("the Dockerfile names no image")
	}
	lines := strings.Split(readFile(t, calls), "\n")
	download := slices.IndexFunc(lines, func(line string) bool {
		return strings.HasPrefix(line, "pull ") && strings.HasSuffix(line, " "+from[1])
	})
	start := slices.IndexFunc(lines, func(line string) bool { return strings.Contains(line, " up ") })
	if start < 0 {
		t.Fatalf("no call starts a container:\n%s", strings.Join(lines, "\n"))
	}
	if download < 0 || download > start {
		t.Errorf("no call before the first start downloads %s:\n%s", from[1], strings.Join(lines, "\n"))
	}
}

// Docker prints the cause of an error last, such as a limit of the registry.
//
// M-002.AC-11 (F-28)
func TestLongErrorOfDockerIsShownWithItsCause(t *testing.T) {
	program, err := buildProgram()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(program, "-build", "mysql", marksSite,
		filepath.Join(marksSite, "unchanged.sql"), filepath.Join(marksSite, "only-open-stay.sql"))
	cmd.Env = fakeDocker(t, "echo '"+strings.Repeat("a step of the download, ", 40)+"too many requests' >&2\nexit 1\n")

	r := run(t, cmd)

	checkCode(t, r, 2)
	if !regexp.MustCompile(`(?m)^not measured: .*docker.*too many requests$`).MatchString(r.stdout) {
		t.Errorf("no line holds the cause of the error:\n%s%s", r.stdout, r.stderr)
	}
}
