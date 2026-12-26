package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// m011BaseFile holds what anonymize wrote on the tree before M-011
// (0af5e1e, before any code change of the milestone) for each case of
// m011Cases, recorded once in the AC-test commit and never re-recorded
// (M-011 D-02): a gzip-compressed tar, its entries sorted, with
// <case>/<mode>/dump.sql (stdout), stderr.txt (the text report), and
// report.json (the --report file) of a plain FILE run to stdout under
// the seeded run key of m011Seed; the generator mixes included, as the
// whole stays under about 1 MB.
var m011BaseFile = filepath.Join("testdata", "m011-base.tar.gz")

// m011ConfigFile is the project config of the config/site fixture,
// given with forward slashes so that both reports name it as recorded
// on every system.
const m011ConfigFile = "testdata/config/wanonymizer.yaml"

// m011Case is a golden fixture of testdata/ or a generator mix: its name
// in the base archives, its input dump, and the flags it runs with.
type m011Case struct {
	name  string
	input func(t *testing.T) []byte
	args  []string
}

// m011Cases are every golden fixture of testdata/ (those of the M-009
// base, the WooCommerce, extensions, and forms fixtures, and the config
// site with its --config) and both generator mixes.
func m011Cases() []m011Case {
	var out []m011Case
	for _, name := range append(slices.Clone(baseFixtures), wooFixture, extFixture, formsFixture) {
		out = append(out, m011Fixture(name))
	}
	site := m011Fixture("config/site")
	site.args = []string{"--config", m011ConfigFile}
	out = append(out, site)
	for _, in := range mixInputs {
		out = append(out, m011Case{name: in.mix, input: func(t *testing.T) []byte { return readMixInput(t, in) }})
	}
	return out
}

// m011Fixture is the case of a golden fixture of testdata/, run with no
// flag of its own.
func m011Fixture(name string) m011Case {
	return m011Case{name: name, input: func(t *testing.T) []byte { return readTestdata(t, name+".sql") }}
}

// m011Seed is the seeded run key of a case and mode.
func m011Seed(name, mode string) string { return "m011 base " + name + " " + mode }

// The forms of a run of m011RunCase: a plain FILE to stdout (the form of
// the base), a gzip FILE, and a plain FILE with -o.
const (
	m011Plain = "plain FILE"
	m011Gzip  = "gzip FILE"
	m011Out   = "-o FILE"
)

// m011RunCase runs anonymize with --report on the case's dump in the
// mode and form, under the seeded run key of the case and mode, and
// returns what it wrote: the dump from stdout or from the -o file. It
// fails the test unless the run exits 0, and, with -o, unless stdout is
// empty.
func m011RunCase(t *testing.T, c m011Case, mode, form string) baseOutputs {
	t.Helper()
	dir := t.TempDir()
	reportFile := filepath.Join(dir, "report.json")
	args := append([]string{"anonymize", "--report", reportFile}, c.args...)
	if mode == strictMode {
		args = append(args, "--strict")
	}
	in := c.input(t)
	outFile := filepath.Join(dir, "out.sql")
	switch form {
	case m011Plain:
		args = append(args, writeFile(t, dir, "dump.sql", in))
	case m011Gzip:
		args = append(args, writeFile(t, dir, "dump.sql.gz", gzipMembers(t, in, "")))
	case m011Out:
		args = append(args, writeFile(t, dir, "dump.sql", in), "-o", outFile)
	default:
		t.Fatalf("unknown form %q", form)
	}
	r := runCLI(t, args, nil, testutil.SeededReader(m011Seed(c.name, mode)))
	mustExit(t, r, 0)
	dump := r.stdout
	if form == m011Out {
		if len(r.stdout) != 0 {
			t.Errorf("-o FILE: %d bytes on stdout, want none", len(r.stdout))
		}
		dump = readFile(t, outFile)
	}
	return baseOutputs{dump: dump, stderr: r.stderr, report: readFile(t, reportFile)}
}

// readM011Base reads every entry of m011BaseFile into a map from entry
// name to its bytes.
func readM011Base(t *testing.T) map[string][]byte {
	t.Helper()
	f, err := os.Open(m011BaseFile) //nolint:gosec // G304: a file of testdata/
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("%s: %v", m011BaseFile, err)
	}
	tr := tar.NewReader(zr)
	out := map[string][]byte{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			t.Fatalf("%s: %v", m011BaseFile, err)
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			t.Fatalf("%s: %s: %v", m011BaseFile, h.Name, err)
		}
		if _, dup := out[h.Name]; dup {
			t.Fatalf("%s: %s is in the base twice", m011BaseFile, h.Name)
		}
		out[h.Name] = b
	}
}

// m011OnePassKeys are the keys of the JSON report on a one-pass read
// that M-011.AC-04 removes.
var m011OnePassKeys = []string{"addresses_replaced_before_rules", "form_values_filled_before_definition"}

// baseWithoutOnePassText returns a base text report with every line of a
// one-pass read taken out (M-011.AC-04): the lines that hold a phrase of
// onePassPhrases, a not-checked line among them.
func baseWithoutOnePassText(base []byte) []byte {
	lines := strings.SplitAfter(string(base), "\n")
	var out strings.Builder
	for _, l := range lines {
		if !slices.ContainsFunc(onePassPhrases, func(p string) bool { return strings.Contains(l, p) }) {
			out.WriteString(l)
		}
	}
	return []byte(out.String())
}

// baseWithoutOnePassJSON returns a base --report JSON with the keys of
// m011OnePassKeys and the not-checked lines of a one-pass read taken
// out, written as the run writes its report (two-space indent, a final
// newline); it fails the test unless the base writes back as it is.
func baseWithoutOnePassJSON(t *testing.T, what string, base []byte) []byte {
	t.Helper()
	d := json.NewDecoder(bytes.NewReader(base))
	d.UseNumber()
	root, err := parseJSONNode(d)
	if err != nil {
		t.Fatalf("%s: the base JSON does not read: %v", what, err)
	}
	if again, err := json.MarshalIndent(root, "", "  "); err != nil || !bytes.Equal(append(again, '\n'), base) {
		t.Fatalf("%s: the base JSON does not write back as it is (%v): the edit of AC-04 would not be exact", what, err)
	}
	var keys []string
	var vals []*jsonNode
	for i, k := range root.keys {
		if slices.Contains(m011OnePassKeys, k) {
			continue
		}
		keys, vals = append(keys, k), append(vals, root.vals[i])
	}
	root.keys, root.vals = keys, vals
	if nc := root.get("not_checked"); nc != nil {
		var kept []*jsonNode
		for _, v := range nc.vals {
			if !slices.ContainsFunc(onePassPhrases, func(p string) bool { return strings.Contains(v.str(), p) }) {
				kept = append(kept, v)
			}
		}
		nc.vals = kept
	}
	b, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	return append(b, '\n')
}

// m011DisplayMetaTables are the tables of the forms fixture whose
// display_meta the base lists as kept, as the base's reports list their
// columns.
var m011DisplayMetaTables = []jsonUsersTable{
	{Name: "wp_2_gf_form_meta", Replaced: []string{"confirmations", "notifications"}, Kept: []string{"form_id", "display_meta", "entries_grid_meta"}},
	{Name: "wp_gf_form_meta", Replaced: []string{"confirmations", "notifications"}, Kept: []string{"form_id", "display_meta", "entries_grid_meta"}},
	{Name: "wp_gf_form_revisions", Kept: []string{"id", "form_id", "display_meta", "date_created"}},
}

// withDisplayMetaReplacedInTheBase returns a base report of the forms
// fixture, the text report (text true) or the --report JSON, with
// display_meta moved from the kept to the replaced columns of each table
// of m011DisplayMetaTables, at its column's place, the first. Q-022 D-09
// allows this one move: the run now replaces the addresses in the copies
// of the notifications there (Q-022.AC-01). It fails the test unless the
// base holds the lists of each table once, as they were recorded.
func withDisplayMetaReplacedInTheBase(t *testing.T, what string, base []byte, text bool) []byte {
	t.Helper()
	// lists is the part of the report on a table of one row, from its name
	// to its kept columns.
	lists := func(name string, replaced, kept []string) []byte {
		if text {
			return []byte("ruled table " + name + ": 1 row\n  replaced: " + cmpOrNone(strings.Join(replaced, ", ")) +
				"\n  emptied: none\n  kept: " + strings.Join(kept, ", ") + "\n")
		}
		b, err := json.MarshalIndent(jsonUsersTable{Name: name, Rows: 1, Replaced: append([]string{}, replaced...),
			Emptied: []string{}, Kept: kept, Swept: []string{}}, "    ", "  ")
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, c := range m011DisplayMetaTables {
		before := lists(c.Name, c.Replaced, c.Kept)
		if n := bytes.Count(base, before); n != 1 {
			t.Fatalf("%s: the base lists display_meta of %s as kept %d times, want 1: the move of Q-022 D-09 would not be exact", what, c.Name, n)
		}
		kept := slices.DeleteFunc(slices.Clone(c.Kept), func(col string) bool { return col == "display_meta" })
		after := lists(c.Name, append([]string{"display_meta"}, c.Replaced...), kept)
		base = bytes.Replace(base, before, after, 1)
	}
	return base
}

// assertM011Base compares what a run wrote with the base entries of its
// case and mode: the dump byte for byte, and the text report and the
// --report JSON byte for byte after the lines and keys of M-011.AC-04
// are taken out of the base copy and, for the forms fixture only,
// display_meta is moved there from kept to replaced, as D-09 of Q-022
// allows (withDisplayMetaReplacedInTheBase). It marks each entry it
// compared in seen, when seen is not nil.
func assertM011Base(t *testing.T, base map[string][]byte, folder string, got baseOutputs, seen map[string]bool) {
	t.Helper()
	for _, part := range []struct {
		entry string
		got   []byte
	}{
		{"dump.sql", got.dump},
		{"stderr.txt", got.stderr},
		{"report.json", got.report},
	} {
		entry := folder + "/" + part.entry
		if seen != nil {
			seen[entry] = true
		}
		w, ok := base[entry]
		if !ok {
			t.Errorf("the M-011 base holds no %s", entry)
			continue
		}
		switch part.entry {
		case "stderr.txt":
			w = baseWithoutOnePassText(w)
		case "report.json":
			w = baseWithoutOnePassJSON(t, entry, w)
		}
		if part.entry != "dump.sql" && strings.HasPrefix(folder, formsFixture+"/") {
			w = withDisplayMetaReplacedInTheBase(t, entry, w, part.entry == "stderr.txt")
		}
		got := part.got
		if part.entry == "dump.sql" && strings.HasPrefix(folder, "wp-single-7.1/") {
			// Q-003 gives the fixture's wp_term_relationships core's key:
			// both sides compare with the key of the base.
			w, got = withTermRelationshipsKeyOfTheBase(w), withTermRelationshipsKeyOfTheBase(got)
		}
		assertSameBytes(t, entry+" against the base of the tree before M-011", w, got)
	}
}

// M-011.AC-03 (D-02; supersedes M-003.AC-01, M-003.AC-02, M-003.AC-08,
// M-004.AC-03, M-006.AC-01, M-008.AC-06, M-009.AC-02, M-010.AC-01,
// M-010.AC-06; risks: a FILE run that changes while the one-pass
// branches go, I-002 plan; a pack that misses a column, P×I 9): each
// golden fixture of testdata/ (the M-009 base fixtures, the WooCommerce,
// extensions, and forms fixtures, and the config site with its --config)
// and each generator mix, run as a plain FILE to stdout, by default and
// with --strict, writes the output dump of the tree before M-011 under
// the same seeded run key byte for byte, and its text report and
// --report JSON byte for byte but for the lines and keys of a one-pass
// read, which M-011.AC-04 takes out, and, in the forms fixture's reports,
// the move of display_meta from kept to replaced, which D-09 of Q-022
// allows. Edges, each a first-pass path whose
// one-pass twin goes: the forms fixture's definitions after their
// entries, the WooCommerce addresses before their rules, and
// wp-single-7.1's usermeta and comments before their users. Every entry
// of the base is compared.
func TestAFileRunWritesTheOutputsOfTheRecordedBase(t *testing.T) {
	base := readM011Base(t)
	seen := map[string]bool{}
	for _, c := range m011Cases() {
		for _, mode := range []string{defaultMode, strictMode} {
			folder := c.name + "/" + mode
			t.Run(folder, func(t *testing.T) {
				assertM011Base(t, base, folder, m011RunCase(t, c, mode, m011Plain), seen)
			})
		}
	}
	for entry := range base {
		if !seen[entry] {
			t.Errorf("the M-011 base holds %s, which no case of the test runs", entry)
		}
	}
}

// M-011.AC-03 (D-02): the forms, WooCommerce, and wp-single-7.1
// fixtures, whose first pass serves the most rules, by default and with
// --strict, write the same dump and reports as a gzip FILE and with -o
// FILE in place of stdout as the base of the plain FILE run, with the
// lines and keys of M-011.AC-04 taken out of the base copy, and with the
// move of display_meta from kept to replaced that D-09 of Q-022 allows in
// the forms fixture's reports.
func TestAGzipFileOrAnOutputFileWritesTheOutputsOfTheRecordedBase(t *testing.T) {
	base := readM011Base(t)
	for _, name := range []string{formsFixture, wooFixture, "wp-single-7.1"} {
		c := m011Fixture(name)
		for _, mode := range []string{defaultMode, strictMode} {
			for _, form := range []string{m011Gzip, m011Out} {
				t.Run(c.name+"/"+mode+"/"+form, func(t *testing.T) {
					assertM011Base(t, base, c.name+"/"+mode, m011RunCase(t, c, mode, form), nil)
				})
			}
		}
	}
}
