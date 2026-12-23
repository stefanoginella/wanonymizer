package main

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// baseOutputsFile holds what anonymize wrote on the tree before M-009
// (commit f9d5840) for each case of baseCases, recorded once and never
// re-recorded (M-009 D-04): a gzip-compressed tar with the entries
// <fixture>/<mode>/<input>/dump.sql (stdout), stderr.txt (the text
// report), and report.json (the --report file). Only the entries of the
// file input are read (M-011 D-01).
var baseOutputsFile = filepath.Join("testdata", "m009-base.tar.gz")

// baseFixtures are the input dumps of the golden fixtures of testdata/.
var baseFixtures = []string{
	"adminer-6.3", "mariadb-dump-11.8", "mysqldump-8.4", "mysqldump-replace-latin1", "phpmyadmin-5.2",
	"updraftplus-1.26", "wp-single-7.1", "wp-multisite-7.1", "sweep-every-kind", "sweep-known-users",
}

// The modes of a base case.
const (
	defaultMode = "default"
	strictMode  = "strict"
)

// baseCase is one run of AC-01 on a golden fixture, as a FILE.
type baseCase struct {
	fixture, mode string
}

// name is the folder of the case's entries in the base archive: the
// entries of the file input.
func (c baseCase) name() string { return c.fixture + "/" + c.mode + "/" + testutil.FileInput }

// baseCases are every fixture of baseFixtures, in the default mode and
// with --strict.
func baseCases() []baseCase {
	var out []baseCase
	for _, fx := range baseFixtures {
		for _, mode := range []string{defaultMode, strictMode} {
			out = append(out, baseCase{fx, mode})
		}
	}
	return out
}

// baseOutputs is what one run wrote.
type baseOutputs struct {
	dump, stderr, report []byte
}

// runBaseCase runs anonymize on the case with the seeded run key of its
// fixture and mode, and returns what it wrote; it fails the test unless
// the run exits 0.
func runBaseCase(t *testing.T, c baseCase) baseOutputs {
	t.Helper()
	dir := t.TempDir()
	in := readTestdata(t, c.fixture+".sql")
	reportFile := filepath.Join(dir, "report.json")
	args := []string{"anonymize", "--report", reportFile}
	if c.mode == strictMode {
		args = append(args, "--strict")
	}
	args = append(args, writeFile(t, dir, "dump.sql", in))
	r := runCLI(t, args, nil, testutil.SeededReader("m009 base "+c.fixture+" "+c.mode))
	mustExit(t, r, 0)
	return baseOutputs{dump: r.stdout, stderr: r.stderr, report: readFile(t, reportFile)}
}

// readBaseOutputs reads the entries of the file input of
// baseOutputsFile into a map from entry name to its bytes.
func readBaseOutputs(t *testing.T) map[string][]byte {
	t.Helper()
	f, err := os.Open(baseOutputsFile) //nolint:gosec // G304: a file of testdata/
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(zr)
	out := map[string][]byte{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("%s: %v", baseOutputsFile, err)
		}
		if !isFileInputEntry(h.Name) {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			t.Fatalf("%s: %s: %v", baseOutputsFile, h.Name, err)
		}
		out[h.Name] = b
	}
	return out
}

// M-011.AC-03 (supersedes M-008.AC-06, M-010.AC-06), M-007.AC-06
// (supersedes M-005.AC-09, which superseded M-010.AC-06; M-005 D-28,
// M-010 D-04, M-009 D-04; risk: the patched phone library, the cache, or
// the parallel sweep finds other numbers, P×I 6; risk: the sweep misses
// personal data, 9): for each golden fixture of testdata/, with the
// built-in packs, in the default mode and with --strict, as a FILE,
// the output dump is that of the tree before M-009 under the same seeded
// run key, value by value, but for realistic names with the logins,
// slugs, emails, URLs, and serialized lengths built from them, for IPv4
// replacements, and for the billing_* user meta that the WooCommerce
// pack rules, checked by their kind (assertBaseDump); the text report on
// stderr and the --report JSON are its byte for byte, but for the IP and
// name-hint counts that an IPv4 replacement changes (assertBaseReport)
// and the differences of the WooCommerce pack that AC-09 allows: the
// replaced post_excerpt of a posts table, the billing_* keys out of the
// keys without a rule, the address lines, and the not-checked line that
// names the packs with rules, which names the core and WooCommerce packs,
// the five extension packs of M-007, and the five form packs of M-008
// (wooBaseReport). The outputs of
// the generator's mixes are in base_mixes_test.go.
func TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGoldenFixture(t *testing.T) {
	want := readBaseOutputs(t)
	seen := map[string]bool{}
	for _, c := range baseCases() {
		t.Run(c.name(), func(t *testing.T) {
			got := runBaseCase(t, c)
			strict := c.mode == strictMode
			for _, part := range []struct {
				entry string
				got   []byte
			}{
				{"dump.sql", got.dump},
				{"stderr.txt", got.stderr},
				{"report.json", got.report},
			} {
				entry := c.name() + "/" + part.entry
				seen[entry] = true
				w, ok := want[entry]
				if !ok {
					t.Errorf("%s holds no %s", baseOutputsFile, entry)
					continue
				}
				if part.entry == "dump.sql" {
					got := part.got
					if c.fixture == "wp-single-7.1" {
						// Q-003 gives the fixture's wp_term_relationships
						// core's key: both sides compare with the key of
						// the base.
						w, got = withTermRelationshipsKeyOfTheBase(w), withTermRelationshipsKeyOfTheBase(got)
					}
					assertBaseDump(t, entry+" against the base tree", w, got, readTestdata(t, c.fixture+".sql"), strict)
					continue
				}
				text := part.entry == "stderr.txt"
				assertBaseReport(t, entry+" against the base tree", wooBaseReport(t, entry, w, part.got, text, strict), part.got, text)
			}
		})
	}
	for entry := range want {
		if !seen[entry] {
			t.Errorf("%s holds %s, which no case of the test runs", baseOutputsFile, entry)
		}
	}
}

// isFileInputEntry reports whether name, an entry of an M-009 base
// archive <case>/<mode>/<input>/<part>, holds the output of the file
// input: the tests read no entry of the stdin input (M-011 D-01).
func isFileInputEntry(name string) bool {
	parts := strings.Split(name, "/")
	return len(parts) >= 2 && parts[len(parts)-2] == testutil.FileInput
}
