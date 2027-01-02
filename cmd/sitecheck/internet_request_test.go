//go:build sites

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// PHP stops with an error in the middle of the test request, so nobody knows
// if the copy has a way out to the internet. The run also has a list
// without a harmless value. No check of this run passes, so both cases can
// share it.
//
// M-002.AC-10, M-002.AC-11 (F-22, F-24)
func TestInternetRequestThatCannotRunLeavesTheWordPressChecksNotMeasured(t *testing.T) {
	t.Parallel()
	const export = "mariadb-mariadb-dump"
	site := copySite(t, coreSite)
	for name, content := range map[string]string{
		"no-connections.ini": "disable_functions = stream_socket_client\n",
		"harmless.json":      `{ "values": [] }`,
	} {
		//nolint:gosec // PHP in the container must be able to read the file
		if err := os.WriteFile(filepath.Join(site, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	config := regexp.MustCompile(`(?m)^ *- \./wp-config\.php:.*\n`)
	editCompose(t, site, config, func(line string) string {
		return line + "      - ./no-connections.ini:/usr/local/etc/php/conf.d/no-connections.ini:ro\n"
	})

	r := checkSite(t, site, export, exportPath(site, export))

	got := parseReport(t, export+".sql.gz", r)
	checkCode(t, r, 2)
	checkFailed(t, got, r)
	if got.failed != "not measured" {
		t.Errorf("failed checks: %s, want not measured\n%s", got.failed, r.stdout)
	}
	for _, check := range []string{"start", "pages", "login", "rest api", "writing", "php log"} {
		checkLine(t, r, `^not measured: `+check+`: .*\binternet\b`)
	}
	checkLine(t, r, `^not measured: harmless values: .*\bharmless\.json\b`)
}
