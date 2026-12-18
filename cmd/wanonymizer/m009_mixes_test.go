package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// mixInput is the input dump of one mix of the generator: the output of
// go run ./scripts/gendump -size 1MiB -mix <mix> -seed 9 at its first
// commit (91ef89b), stored gzip-compressed in testdata/, so that a later
// change of the generator cannot move the expected outputs; sha256 is
// the digest of the uncompressed dump.
type mixInput struct {
	mix, file, sha256 string
}

var mixInputs = []mixInput{
	{testutil.PhoneDenseMix, "m009-mix-phone-dense.sql.gz", "f2a2ea35a22256299729c27596c32a4c5a38c95cf36ed42bf5ea1220d087ad2a"},
	{testutil.NoPluginMix, "m009-mix-phone-dense-no-plugin.sql.gz", "8ca627f6d5af8ee483330c9c065af2bca97425f2f94b3d962dd9a9fdbeb7e73d"},
}

// mixOutputsFile holds what anonymize wrote on the tree before M-009's
// changes to the anonymizer (91ef89b: the generator, no anonymizer
// change) for each case of mixCases, recorded once and never
// re-recorded (M-009 D-04): a gzip-compressed tar with the entries
// <mix>/<mode>/<input>/dump.sql (stdout), stderr.txt (the text report),
// and report.json (the --report file). Only the entries of the file
// input are read (M-011 D-01).
var mixOutputsFile = filepath.Join("testdata", "m009-base-mixes.tar.gz")

// mixCase is one run of AC-01 on a mix of the generator, as a FILE.
type mixCase struct {
	in   mixInput
	mode string
}

// name is the folder of the case's entries in the base archive: the
// entries of the file input.
func (c mixCase) name() string { return c.in.mix + "/" + c.mode + "/" + testutil.FileInput }

// mixCases are each mix, in the default mode and with --strict.
func mixCases() []mixCase {
	var out []mixCase
	for _, in := range mixInputs {
		for _, mode := range []string{defaultMode, strictMode} {
			out = append(out, mixCase{in, mode})
		}
	}
	return out
}

// readMixInput returns the uncompressed input dump of a mix, and fails
// the test when its digest is not the pinned one.
func readMixInput(t *testing.T, in mixInput) []byte {
	t.Helper()
	gz := readFile(t, filepath.Join("testdata", in.file))
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		t.Fatalf("%s: %v", in.file, err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("%s: %v", in.file, err)
	}
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != in.sha256 {
		t.Fatalf("%s: sha256 %s, want the pinned %s", in.file, got, in.sha256)
	}
	return b
}

// runMixCase runs anonymize on the dump of the case's mix with the
// seeded run key of its mix and mode, and returns what it wrote; it
// fails the test unless the run exits 0.
func runMixCase(t *testing.T, c mixCase, dump []byte) baseOutputs {
	t.Helper()
	dir := t.TempDir()
	reportFile := filepath.Join(dir, "report.json")
	args := []string{"anonymize", "--report", reportFile}
	if c.mode == strictMode {
		args = append(args, "--strict")
	}
	args = append(args, writeFile(t, dir, "dump.sql", dump))
	r := runCLI(t, args, nil, testutil.SeededReader("m009 base mix "+c.in.mix+" "+c.mode))
	mustExit(t, r, 0)
	return baseOutputs{dump: r.stdout, stderr: r.stderr, report: readFile(t, reportFile)}
}

// readMixOutputs reads the entries of the file input of mixOutputsFile
// into a map from entry name to its bytes.
func readMixOutputs(t *testing.T) map[string][]byte {
	t.Helper()
	f, err := os.Open(mixOutputsFile) //nolint:gosec // G304: a file of testdata/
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
			return out
		}
		if err != nil {
			t.Fatalf("%s: %v", mixOutputsFile, err)
		}
		if !isFileInputEntry(h.Name) {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			t.Fatalf("%s: %s: %v", mixOutputsFile, h.Name, err)
		}
		out[h.Name] = b
	}
}

// M-011.AC-03 (supersedes M-008.AC-06, M-010.AC-06), M-011.AC-04,
// M-007.AC-06 (supersedes M-005.AC-09, which superseded M-010.AC-06;
// M-005 D-28, D-44, M-010 D-04, M-009 D-04; risk: the patched phone
// library, the cache, or the parallel sweep finds other numbers, P×I 6;
// risk: the sweep misses personal data, 9): for each mix of the
// generator (M-009.AC-07), a 1 MiB dump of seed 9, with the built-in
// packs, in the default mode and with --strict, as a FILE, gives the
// output dump of the tree
// before M-009's anonymizer changes under the same seeded run key, value
// by value, but for realistic names with the logins, slugs, emails,
// URLs, and serialized lengths built from them, for IPv4 replacements,
// and for the billing_* user meta that the WooCommerce pack rules
// (assertBaseDump): each the input's row with its value by its kind (the
// user's new first and last name, the user's new email, a phone of the
// original's shape, the fixed city), kept in place in the default mode,
// where billing_phone is the base's own sweep value (D-44), and kept
// with --strict where the base removed it; and its text report on stderr
// and --report JSON byte for byte, but for the IP and name-hint counts
// that an IPv4 replacement changes (assertBaseReport) and the
// differences of the WooCommerce pack that AC-09 allows (wooBaseReport):
// post_excerpt replaced in the posts table, the billing_* keys out of
// the keys without a rule with their rows rewritten and their sweep
// counts, the count of the addresses kept by a rule (none: the mixes
// hold no tax or shipping table, D-44) and no count of addresses
// replaced before the rules (M-011.AC-04), and the not-checked line that
// names the packs with rules: the core and WooCommerce packs, the five
// extension packs of M-007, and the five form packs of M-008.
func TestAnonymizeWritesTheBytesOfTheBaseTreeForEachGeneratorMix(t *testing.T) {
	want := readMixOutputs(t)
	inputs := map[string][]byte{}
	for _, in := range mixInputs {
		inputs[in.mix] = readMixInput(t, in)
	}
	seen := map[string]bool{}
	for _, c := range mixCases() {
		t.Run(c.name(), func(t *testing.T) {
			got := runMixCase(t, c, inputs[c.in.mix])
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
					t.Errorf("%s holds no %s", mixOutputsFile, entry)
					continue
				}
				if part.entry == "dump.sql" {
					assertBaseDump(t, entry+" against the base tree", w, part.got, inputs[c.in.mix], strict)
					continue
				}
				text := part.entry == "stderr.txt"
				assertBaseReport(t, entry+" against the base tree", wooBaseReport(t, entry, w, part.got, text, strict), part.got, text)
			}
		})
	}
	for entry := range want {
		if !seen[entry] {
			t.Errorf("%s holds %s, which no case of the test runs", mixOutputsFile, entry)
		}
	}
}
