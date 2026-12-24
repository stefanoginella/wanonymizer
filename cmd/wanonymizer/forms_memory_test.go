package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/packs"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const (
	formMemEntries = 700000 // the Gravity Forms entries, of one form
	formMemPool    = 1000   // the distinct names and emails of the entries
	// formMemText is the bytes of each entry's paragraph, so that the
	// entry meta holds about 350 MB: over the heap limit, so a run that
	// held the entries, or the whole file, could not stay under it.
	formMemText = 300
)

// writeFormsMemoryDump writes to path a dump in mysqldump order whose
// Gravity Forms entry meta, five rows per entry (a first name, an email,
// a paragraph, and an address's postcode before its country), comes
// before the one form definition that types them, the form 1 of the
// forms fixture: the run needs its first pass over the FILE to read it
// (D-05), and each entry's postcode waits for its country row in the
// key-set hold of M-005 (D-13).
func writeFormsMemoryDump(t *testing.T, path string) {
	t.Helper()
	golden := readTestdata(t, formsFixture+".sql")
	f, err := os.Create(path) //nolint:gosec // G304: a file in the test's own temporary folder
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(f)
	p := func(format string, args ...any) {
		if _, err := fmt.Fprintf(w, format, args...); err != nil {
			t.Fatal(err)
		}
	}
	p("%s", golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	p("\n%s", createTableOf(t, golden, "wp_gf_entry_meta"))
	id := 0
	row := func(entry int, key, value string) {
		id++
		p("(%d,1,%d,'%s','%s','')", id, entry, key, value)
	}
	const perInsert = 10000
	for e := 1; e <= formMemEntries; e++ {
		if e%perInsert == 1 {
			p("INSERT INTO `wp_gf_entry_meta` VALUES ")
		} else {
			p(",")
		}
		k := e % formMemPool
		row(e, "1.3", fmt.Sprintf("Rcnry-Mem-%d", k))
		p(",")
		row(e, "3", fmt.Sprintf("rcnry.mem.%d@mail.test", k))
		p(",")
		row(e, "5", padTo(fmt.Sprintf("Rcnry note of entry %d", e), formMemText))
		p(",")
		row(e, "2.5", "CB1 2AB")
		p(",")
		row(e, "2.6", "United Kingdom")
		if e%perInsert == 0 || e == formMemEntries {
			p(";\n")
		}
	}
	p("\n%s%s", createTableOf(t, golden, "wp_gf_form_meta"), insertOf(t, golden, "wp_gf_form_meta"))
	p("-- Dump completed\n")
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// Risk: memory growth on a multi-GB dump (P×I 4; M-008 plan, Test
// design: memory): with GOMAXPROCS at 1 and at 16 or more, the first pass
// over a FILE of about 350 MB whose 700,000 Gravity Forms entries come
// before their one form definition reads that definition, and the run
// stays under the 256 MB heap limit at its peak, since the field tables
// grow with forms and fields, not entries, and the address rows held for
// their country stay within M-005's bound; entry 1 holds its rules' values
// (a name, an email replacement, filler of its paragraph's bytes, a
// postcode drawn again for GB), and the report counts no value without a
// type, so the run typed every entry, and has no key of a one-pass read
// (M-011.AC-04).
// Skipped under -short, and under the race detector, as the shop's first
// pass test; make check runs it without -race.
func TestAnonymizeFirstPassReadsTheFormDefinitionsInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("streams 350 MB twice per run; runs without -short")
	}
	if raceEnabled {
		t.Skip("about a minute under the race detector; runs without -race")
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "forms.sql")
	writeFormsMemoryDump(t, in)
	fi, err := os.Stat(in)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Size() < firstPassMinBytes {
		t.Fatalf("the generated dump has %d MB, want at least %d MB", fi.Size()>>20, firstPassMinBytes>>20)
	}
	pack, err := packs.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	eachCoreCount(t, []int{1, manyCores()}, func(t *testing.T, _ int) {
		reportFile := filepath.Join(t.TempDir(), "report.json")
		outFile := filepath.Join(t.TempDir(), "out.sql")

		hp := startHeapPeak()
		var stderr bytes.Buffer
		err := anonymize.Run(anonymize.Options{Input: in, Output: outFile, Report: reportFile, Version: "test", Pack: pack},
			bytes.NewReader(nil), &bytes.Buffer{}, &stderr, testutil.SeededReader("forms memory"))
		peakHeap := hp.stop()
		if err != nil {
			t.Fatalf("run: %v; stderr:\n%s", err, stderr.Bytes())
		}
		t.Logf("the dump has %d MB; peak heap %d MB, limit %d MB", fi.Size()>>20, peakHeap>>20, heapLimit>>20)
		if peakHeap >= heapLimit {
			t.Errorf("peak heap %d MB, want under %d MB", peakHeap>>20, heapLimit>>20)
		}

		rep := decodeReport(t, readFile(t, reportFile))
		if rep.FormValuesFilledBeforeDefinition != nil {
			t.Errorf("form_values_filled_before_definition %d, want no such key (M-011.AC-04)",
				*rep.FormValuesFilledBeforeDefinition)
		}
		if rep.FormValuesWithoutType == nil {
			t.Error("the report has no form_values_without_type, want 0")
		} else if *rep.FormValuesWithoutType != 0 {
			t.Errorf("form_values_without_type %d, want 0", *rep.FormValuesWithoutType)
		}
		out, err := os.Open(outFile) //nolint:gosec // G304: a file in the test's own temporary folder
		if err != nil {
			t.Fatal(err)
		}
		head := make([]byte, 64<<10)
		n, err := io.ReadFull(out, head)
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal(err)
		}
		if err := out.Close(); err != nil {
			t.Fatal(err)
		}
		value := func(id int, key string) string {
			m := regexp.MustCompile(fmt.Sprintf(`\(%d,1,1,'%s','([^']*)',''\)`, id, regexp.QuoteMeta(key))).FindSubmatch(head[:n])
			if m == nil {
				t.Fatalf("the output has no row %d of entry 1 with the key %s", id, key)
			}
			return string(m[1])
		}
		if v := value(1, "1.3"); v == "" || v == "Rcnry-Mem-1" {
			t.Errorf("entry 1, 1.3 (a first name): %q, want a name", v)
		}
		if v := value(2, "3"); !testutil.ReRealisticEmail.MatchString(v) {
			t.Errorf("entry 1, 3 (an email): %q, want an email replacement", v)
		}
		orig := padTo("Rcnry note of entry 1", formMemText)
		if v := value(3, "5"); !isFillerOf(v, orig) {
			t.Errorf("entry 1, 5 (a paragraph): %q, want filler of %d bytes", v, len(orig))
		}
		if v := value(4, "2.5"); testutil.PostcodeRedrawError("GB", "CB1 2AB", v) != "" {
			t.Errorf("entry 1, 2.5 (a postcode before its country): %q, want one drawn again from CB1 2AB in GB", v)
		}
	})
}
