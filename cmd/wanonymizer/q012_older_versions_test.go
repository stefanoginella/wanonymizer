package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// olderVersion is a database version of Q-012 and its dump in testdata/,
// which the version's own dump tool wrote from older-versions/seed.sql
// (gen-older-versions.py).
type olderVersion struct {
	fixture string
	version string // the start of the server's version
	client  string // the client of the version's Docker image
	// containerEnv names the environment variable that holds the name of
	// a running container of the version, whose root user has an empty
	// password (D-02).
	containerEnv string
}

var olderVersions = []olderVersion{
	{"mysqldump-5.7", "5.7.", "mysql", "WANONYMIZER_IMPORT_MYSQL_5_7"},
	{"mysqldump-8.0", "8.0.", "mysql", "WANONYMIZER_IMPORT_MYSQL_8_0"},
	{"mariadb-dump-10.6", "10.6.", "mariadb", "WANONYMIZER_IMPORT_MARIADB_10_6"},
	{"mariadb-dump-10.11", "10.11.", "mariadb", "WANONYMIZER_IMPORT_MARIADB_10_11"},
}

// olderPlainValues are the original values of the older-version dumps
// that hold no canary marker: phone numbers, IP addresses, and the
// synthetic keys of the token markers.
var olderPlainValues = []string{
	"+39 312 345 6789", "020 7946 0123", "(201) 555-0123", "5550100",
	"93.184.216.34", "2a00:1450:4001:82a::200e", "151.101.1.69", "8.8.4.4", "172.16.5.4", "fd00:1234::abcd",
	fixtureTokens["@@token-stripe@@"], fixtureTokens["@@token-github@@"],
}

// olderRows are the rows that the output of an older-version dump holds
// in the tables with personal values: a run changes these rows and
// removes none, but --strict removes those of a table without a rule.
var olderRows = map[string]map[string]int{
	defaultMode: {
		"wp_users": 3, "wp_posts": 3, "wp_comments": 2,
		"wp_acme_leads": 2, "wp_acme_visits": 3, "wp_acme_members": 2,
	},
	strictMode: {
		"wp_users": 3, "wp_posts": 3, "wp_comments": 2,
		"wp_acme_leads": 0, "wp_acme_visits": 0, "wp_acme_members": 0,
	},
}

// Q-012.AC-01: a dump of a WordPress site with plugin tables, two of
// them partitioned, that mysqldump of MySQL 5.7 or 8.0 or mariadb-dump
// of MariaDB 10.6 or 10.11 wrote, exits 0 in a default and a --strict
// run, keeps its rows, and leaves no original personal value or secret
// in the output, stderr, or the JSON report: no value that a rule or the
// sweep changes (the canaries), and none of the phone numbers, IP
// addresses, and tokens, each of which the dump holds.
func TestQ012ADumpOfAnOlderVersionLeavesNoOriginalValue(t *testing.T) {
	for _, v := range olderVersions {
		for _, mode := range []string{defaultMode, strictMode} {
			t.Run(v.fixture+"/"+mode, func(t *testing.T) {
				in := readTestdata(t, v.fixture+".sql")
				if !bytes.Contains(in, []byte("\n-- Server version\t"+v.version)) {
					t.Fatalf("%s.sql is no dump of version %sx", v.fixture, v.version)
				}
				for _, o := range append([]string{ruledCanary, sweptCanary}, olderPlainValues...) {
					if !bytes.Contains(in, []byte(o)) {
						t.Fatalf("%s.sql does not hold %q, which this test looks for", v.fixture, o)
					}
				}

				var args []string
				if mode == strictMode {
					args = append(args, "--strict")
				}
				r, _, report := anonymizeDump(t, string(in), args...)
				for _, out := range []struct {
					what string
					b    []byte
				}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the JSON report", report}} {
					assertNoCanary(t, out.what, out.b, ruledCanary, sweptCanary)
					assertNoValue(t, out.what, out.b, olderPlainValues)
				}
				for table, want := range olderRows[mode] {
					if got := len(rowCells(t, r.stdout, table)); got != want {
						t.Errorf("the output holds %d rows of %s, want %d", got, table, want)
					}
				}
			})
		}
	}
}

// Q-012.AC-02 (D-02): the default and --strict outputs of each
// older-version dump import with no error into the server version that
// wrote the dump, each into a fresh database of the container that the
// version's variable names (olderVersions). A person starts this test:
// a version whose variable is unset is skipped, and CI does not run it.
//
//	docker run --detach --name older-mysql-5.7 \
//	  --env MYSQL_ALLOW_EMPTY_PASSWORD=1 mysql:5.7
//	WANONYMIZER_IMPORT_MYSQL_5_7=older-mysql-5.7 \
//	  go test -count=1 -run '^TestQ012' ./cmd/wanonymizer/
//
// A MariaDB image takes MARIADB_ALLOW_EMPTY_ROOT_PASSWORD=1 instead.
func TestQ012TheOutputsImportIntoTheVersionThatWroteTheDump(t *testing.T) {
	for _, v := range olderVersions {
		t.Run(v.fixture, func(t *testing.T) {
			container := os.Getenv(v.containerEnv)
			if container == "" {
				t.Skipf("%s is unset: this import needs the name of a running container of version %sx (Q-012 D-02)",
					v.containerEnv, v.version)
			}
			//nolint:gosec // G204: the container that the test's environment names, and its client
			out, err := exec.Command("docker", "exec", container, v.client, "-uroot", "-N", "-e", "SELECT @@version").CombinedOutput()
			if err != nil {
				t.Fatalf("no version of the server in the container %s: %v\n%s", container, err, out)
			}
			if got := strings.TrimSpace(string(out)); !strings.HasPrefix(got, v.version) {
				t.Fatalf("the container %s of %s runs version %s, want %sx", container, v.containerEnv, got, v.version)
			}

			in := readTestdata(t, v.fixture+".sql")
			for _, mode := range []string{importDefault, importStrict} {
				args := []string{"anonymize"}
				if mode == importStrict {
					args = append(args, "--strict")
				}
				r := runDump(t, args, in, testutil.SeededReader("q012 import "+v.fixture+" "+mode))
				if r.code != 0 {
					t.Errorf("%s: exit code %d, want 0; stderr:\n%s", mode, r.code, r.stderr)
					continue
				}
				if msg := importIntoServer(t, container, v.client, mode, r.stdout); msg != "" {
					t.Errorf("%s: the import into version %sx failed: %s", mode, v.version, msg)
				}
			}
		})
	}
}
