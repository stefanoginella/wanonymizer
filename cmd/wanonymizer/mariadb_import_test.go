package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// importContainerEnv names the environment variable that holds the name
// of a running MariaDB container, whose root user has an empty password:
// the import tests of Q-003 pipe each dump into its mariadb client
// (D-02). CI starts the container and sets the variable; with it unset,
// the import tests skip, so make check needs no Docker.
const importContainerEnv = "WANONYMIZER_IMPORT_CONTAINER"

// importContainer returns the container that importContainerEnv names,
// and skips the test when it is unset (Q-003 D-02). The name of each test
// that calls it starts with TestMariaDBImport or TestStrictKey: CI's
// check-import job, the only one that sets the variable, selects its tests
// by these prefixes, so with another name the import runs in no CI job and
// no check fails.
func importContainer(t *testing.T) string {
	t.Helper()
	c := os.Getenv(importContainerEnv)
	if c == "" {
		t.Skipf("%s is unset: the import into MariaDB needs the name of a running MariaDB container (Q-003 D-02)",
			importContainerEnv)
	}
	return c
}

// reNotInDBName is each byte that importDBName leaves out of a database
// name.
var reNotInDBName = regexp.MustCompile(`[^a-z0-9_]+`)

// importDBName is the name of the database that one import of the test
// gets: the test's name and what, in lower-case letters, digits, and
// underscores, cut to MariaDB's 64 characters, with a number that no
// other import of the run holds.
func importDBName(t *testing.T, what string) string {
	importCount++
	name := reNotInDBName.ReplaceAllString(strings.ToLower(t.Name()+"_"+what), "_")
	suffix := fmt.Sprintf("_%d", importCount)
	return name[:min(len(name), 64-len(suffix))] + suffix
}

// importCount numbers the imports of a test run, so that each gets a
// database of its own.
var importCount int

// importIntoMariaDB imports dump into a new, empty database of the
// MariaDB container that importContainerEnv names, as importIntoServer
// does.
func importIntoMariaDB(t *testing.T, container, what string, data []byte) string {
	t.Helper()
	return importIntoServer(t, container, "mariadb", what, data)
}

// importIntoServer imports dump into a new, empty database of the
// container with its client (mariadb, or mysql in a MySQL image), as
// root, the way a user imports an output (docker exec -i <container>
// <client> -uroot <db> < dump), and returns what the client printed when
// it failed, or "" when the import succeeded. The database is dropped at
// the end of the test. A database that cannot be made fails the test:
// the harness is broken, not the dump.
func importIntoServer(t *testing.T, container, client, what string, data []byte) string {
	t.Helper()
	db := importDBName(t, what)
	sql := func(stmt string) ([]byte, error) {
		//nolint:gosec // G204: the container that the test's environment names, its client, and a name of [a-z0-9_]
		return exec.Command("docker", "exec", container, client, "-uroot", "-e", stmt).CombinedOutput()
	}
	if out, err := sql("DROP DATABASE IF EXISTS `" + db + "`; CREATE DATABASE `" + db + "`"); err != nil {
		t.Fatalf("%s: no database %s in the container %s: %v\n%s", what, db, container, err, out)
	}
	t.Cleanup(func() {
		if out, err := sql("DROP DATABASE IF EXISTS `" + db + "`"); err != nil {
			t.Errorf("%s: database %s not dropped: %v\n%s", what, db, err, out)
		}
	})
	//nolint:gosec // G204: the container that the test's environment names, its client, and a name of [a-z0-9_]
	imp := exec.Command("docker", "exec", "-i", container, client, "-uroot", db)
	imp.Stdin = bytes.NewReader(data)
	out, err := imp.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("%v: %s", err, bytes.TrimSpace(out))
	}
	return ""
}

// importFixture is a golden fixture of testdata/ and the flags that its
// runs take.
type importFixture struct {
	name string
	args []string
}

// importFixtures are every golden fixture of testdata/: the M-009 base
// fixtures, the WooCommerce, extensions, and forms fixtures, the dumps
// of the older database versions (Q-012 D-02), and the config site with
// its --config (Q-003.AC-02).
func importFixtures() []importFixture {
	var out []importFixture
	for _, name := range append(slices.Clone(baseFixtures), wooFixture, extFixture, formsFixture) {
		out = append(out, importFixture{name: name})
	}
	for _, v := range olderVersions {
		out = append(out, importFixture{name: v.fixture})
	}
	return append(out, importFixture{name: "config/site", args: []string{"--config", m011ConfigFile}})
}

// The dumps of a golden fixture that Q-003.AC-02 imports: the fixture
// itself, and its default and --strict outputs.
const (
	importInput   = "fixture"
	importDefault = "default output"
	importStrict  = "--strict output"
)

// Q-003.AC-02 (D-02): each golden fixture of cmd/wanonymizer/testdata/
// (the ten M-009 base fixtures, woocommerce-11.3, woocommerce-extensions,
// forms, the four older versions of Q-012, and config/site with its
// --config), its default output, and its --strict output, each run under a seeded run key, import into MariaDB
// with no error, each into a fresh database of the container that
// WANONYMIZER_IMPORT_CONTAINER names; a failed import names the fixture,
// the dump, and the client's error. With the variable unset, the test
// checks only that its list holds every golden fixture, and skips the
// import (D-02: make check needs no Docker).
func TestMariaDBImportsEachGoldenFixtureAndItsOutputs(t *testing.T) {
	var listed, found []string
	for _, f := range importFixtures() {
		listed = append(listed, f.name)
	}
	for _, glob := range []string{"*.sql", filepath.Join("config", "*.sql")} {
		paths, err := filepath.Glob(filepath.Join("testdata", glob))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range paths {
			name := filepath.ToSlash(strings.TrimSuffix(strings.TrimPrefix(p, "testdata"+string(filepath.Separator)), ".sql"))
			if !strings.HasSuffix(name, ".want") {
				found = append(found, name)
			}
		}
	}
	slices.Sort(listed)
	slices.Sort(found)
	if !slices.Equal(listed, found) {
		t.Fatalf("the import test imports %q, the golden fixtures of testdata/ are %q", listed, found)
	}

	container := importContainer(t)
	for _, f := range importFixtures() {
		t.Run(f.name, func(t *testing.T) {
			in := readTestdata(t, f.name+".sql")
			for _, mode := range []string{importInput, importDefault, importStrict} {
				data := in
				if mode != importInput {
					args := append([]string{"anonymize"}, f.args...)
					if mode == importStrict {
						args = append(args, "--strict")
					}
					args = append(args, writeFile(t, t.TempDir(), "dump.sql", in))
					r := runCLI(t, args, nil, testutil.SeededReader("q003 import "+f.name+" "+mode))
					mustExit(t, r, 0)
					data = r.stdout
				}
				if msg := importIntoMariaDB(t, container, mode, data); msg != "" {
					t.Errorf("%s, %s: the import into MariaDB failed: %s", f.name, mode, msg)
				}
			}
		})
	}
}

// fillerLength is the length of the distinct filler of a UNIQUE column
// (M-004 D-29; README, "The sweep"), before it is cut to the column.
const fillerLength = 16

// reFiller is a distinct filler: lowercase letters and digits.
var reFiller = regexp.MustCompile(`^[a-z0-9]+$`)

// Q-003.AC-01: with --strict, a ruled users table whose columns
// external_ref (in a UNIQUE key of its own, 64 characters, NULL allowed)
// and legacy_code (in the PRIMARY KEY with ID, 8 characters) have no
// rule: each non-empty value of such a column comes out as a distinct
// filler, 16 lowercase letters and digits cut to the column's length
// (README, "The sweep"), that holds no original value; an empty value
// stays empty and NULL stays NULL; no original reaches the output or the
// report; and the output imports into MariaDB, where empty values of
// three rows would clash in the UNIQUE key (MariaDB error 1062).
func TestStrictKeyColumnWithNoRuleGetsADistinctFillerAndTheOutputImports(t *testing.T) {
	const (
		colRef    = 10
		colLegacy = 11
	)
	table := "CREATE TABLE `wp_users` (\n" +
		"  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `user_login` varchar(60) NOT NULL DEFAULT '',\n" +
		"  `user_pass` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_nicename` varchar(50) NOT NULL DEFAULT '',\n" +
		"  `user_email` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `user_url` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
		"  `user_activation_key` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_status` int NOT NULL DEFAULT '0',\n" +
		"  `display_name` varchar(250) NOT NULL DEFAULT '',\n" +
		"  `external_ref` varchar(64) DEFAULT NULL,\n" +
		"  `legacy_code` varchar(8) NOT NULL DEFAULT '',\n" +
		"  PRIMARY KEY (`ID`,`legacy_code`),\n" +
		"  UNIQUE KEY `external_ref` (`external_ref`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	// Each row: external_ref and legacy_code, as SQL literals.
	keys := [][2]string{
		{"'rcnry-ref-0001'", "'rcnryL01'"},
		{"'rcnry-ref-0002'", "'rcnryL02'"},
		{"'rcnry-ref-0003'", "'rcnryL03'"},
		{"''", "''"},
		{"NULL", "'rcnryL05'"},
	}
	refs := []string{"rcnry-ref-0001", "rcnry-ref-0002", "rcnry-ref-0003"}
	legacies := []string{"rcnryL01", "rcnryL02", "rcnryL03", "rcnryL05"}
	var rows []string
	for i, k := range keys {
		n := i + 1
		rows = append(rows, fmt.Sprintf("(%d,'rcnry_q3_login%d','$P$Brcnry.q3.pass%d','rcnry-q3-nice%d','rcnry.q3.%d@mail.test',"+
			"'https://rcnry-q3-%d.test','2019-03-04 05:06:07','1700000000:rcnry-q3-key%d',0,'Rcnry Qthree %d',%s,%s)",
			n, n, n, n, n, n, n, n, k[0], k[1]))
	}
	in := stopHeader + table + insert("wp_users", rows...)

	r, _, report := anonymizeDump(t, in, "--strict")
	for _, out := range []struct {
		what string
		b    []byte
	}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the JSON report", report}} {
		assertNoCanary(t, out.what, out.b, ruledCanary)
	}

	got := rowCells(t, r.stdout, "wp_users")
	if len(got) != len(keys) {
		t.Fatalf("wp_users: %d rows, want %d", len(got), len(keys))
	}
	for _, c := range []struct {
		name      string
		col       int
		limit     int
		originals []string
		filled    []int // the rows whose value is not empty
	}{
		{"external_ref", colRef, 64, refs, []int{0, 1, 2}},
		{"legacy_code", colLegacy, 8, legacies, []int{0, 1, 2, 4}},
	} {
		seen := map[string]int{}
		for _, i := range c.filled {
			v := got[i][c.col]
			if v.typ != dump.TokString {
				t.Errorf("row %d: %s = %s, want a string filler", i+1, c.name, v.raw)
				continue
			}
			if want := min(fillerLength, c.limit); utf8.RuneCountInString(v.val) != want || !reFiller.MatchString(v.val) {
				t.Errorf("row %d: %s = %q, want a filler of %d lowercase letters and digits", i+1, c.name, v.val, want)
			}
			for _, o := range c.originals {
				if strings.Contains(strings.ToLower(v.val), strings.ToLower(o)) {
					t.Errorf("row %d: %s = %q holds the original %q", i+1, c.name, v.val, o)
				}
			}
			if j, dup := seen[v.val]; dup {
				t.Errorf("rows %d and %d: %s = %q in both, want a distinct filler in a key column", j+1, i+1, c.name, v.val)
			}
			seen[v.val] = i
		}
	}
	if raw := got[3][colRef].raw; raw != "''" {
		t.Errorf("row 4: external_ref = %s, want '' as it was", raw)
	}
	if raw := got[3][colLegacy].raw; raw != "''" {
		t.Errorf("row 4: legacy_code = %s, want '' as it was", raw)
	}
	if v := got[4][colRef]; v.typ != dump.TokNull {
		t.Errorf("row 5: external_ref = %s, want NULL as it was", v.raw)
	}

	t.Run("the output imports into MariaDB", func(t *testing.T) {
		container := importContainer(t)
		if msg := importIntoMariaDB(t, container, importStrict, r.stdout); msg != "" {
			t.Errorf("the --strict output: the import into MariaDB failed: %s", msg)
		}
	})
}

// termRelationshipsKey is the key of wp_term_relationships in the
// wp-single-7.1 fixture before Q-003, which keyed it on object_id alone;
// Q-003 gives it core's key (object_id, term_taxonomy_id), so that the
// fixture and its outputs import.
const termRelationshipsKey = "  PRIMARY KEY (`object_id`)\n"

// reTermRelationshipsKeys is the key lines of the CREATE TABLE of
// wp_term_relationships: every line from the first key line to the
// statement's end.
var reTermRelationshipsKeys = regexp.MustCompile(
	"(?s)(CREATE TABLE `wp_term_relationships` \\(\n(?:  `[^\n]*\n)*)((?:  (?:PRIMARY |UNIQUE )?KEY [^\n]*\n)+)(\\) ENGINE)")

// withTermRelationshipsKeyOfTheBase returns a wp-single-7.1 output dump
// with the key lines of wp_term_relationships written as the fixture
// held them before Q-003 (termRelationshipsKey), so that the base
// archives of M-009 and M-011, recorded before Q-003 and never
// re-recorded, compare every other byte as they did. A dump with no such
// table is returned as it is.
func withTermRelationshipsKeyOfTheBase(b []byte) []byte {
	return reTermRelationshipsKeys.ReplaceAll(b, []byte("${1}"+termRelationshipsKey+"${3}"))
}
