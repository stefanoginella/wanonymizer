//go:build sites

package main

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The first two builds are complete, and the third one fails. So the new
// files are there, but none of them may replace an old one. The other test
// of a failed build stops before the first container.
//
// M-002.AC-01 (F-20)
func TestBuildThatFailsAtTheLastSiteKeepsTheOldFiles(t *testing.T) {
	t.Parallel()
	const message = "a made-up error of the third build"
	site := copySite(t, coreSite)
	path := filepath.Join(site, "fill", "settings.php")
	text := readFile(t, path)
	changed := strings.Replace(text, "require __DIR__ . '/common.php';\n",
		"require __DIR__ . '/common.php';\nif ( 'latin1' === DB_CHARSET ) {\n\tthrow new Exception( '"+message+"' );\n}\n", 1)
	if changed == text {
		t.Fatal("settings.php does not load common.php")
	}
	if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	before := contents(t, site)
	takeSlot(t)

	r := run(t, exec.Command("sh", filepath.Join(site, "build.sh")))

	if r.code == 0 || !strings.Contains(r.stdout+r.stderr, message) {
		t.Errorf("exit code = %d, want another one than 0, and the error of the third build\n%s%s", r.code, r.stdout, r.stderr)
	}
	for _, build := range []string{"mysql: WordPress ", "mariadb: WordPress "} { // the last line of a build
		if !strings.Contains(r.stdout, "\n"+build) {
			t.Errorf("the build %q is not complete:\n%s%s", build, r.stdout, r.stderr)
		}
	}
	after := contents(t, site)
	for _, path := range slices.Sorted(maps.Keys(before)) {
		if after[path] != before[path] {
			t.Errorf("the failed build changed or deleted %s", path)
		}
	}
	for _, path := range slices.Sorted(maps.Keys(after)) {
		if _, old := before[path]; !old {
			t.Errorf("the failed build left the new file %s", path)
		}
	}
	containers := run(t, exec.Command("docker", "ps", "--all", "--format",
		`{{.Names}} {{.Label "com.docker.compose.project.working_dir"}}`))
	if folder := filepath.Base(filepath.Dir(filepath.Dir(site))); containers.code != 0 || strings.Contains(containers.stdout, folder) {
		t.Errorf("the failed build left a container, or docker cannot list them:\n%s%s", containers.stdout, containers.stderr)
	}
}
