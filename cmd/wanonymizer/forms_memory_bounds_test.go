package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/packs"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const (
	heldRows     = 240       // the paragraph rows of the held entry
	heldRowBytes = 300 << 10 // each about 300 KiB: 72 MB past the postcode
	submitted    = 1000000   // the Gravity Forms entries with a user
	submitters   = 10000     // their users
)

// writeDumpTo writes to path the text that write gives, buffered.
func writeDumpTo(t *testing.T, path string, write func(p func(format string, args ...any))) {
	t.Helper()
	f, err := os.Create(path) //nolint:gosec // G304: a file in the test's own temporary folder
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(f)
	write(func(format string, args ...any) {
		if _, err := fmt.Fprintf(w, format, args...); err != nil {
			t.Fatal(err)
		}
	})
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// runPeak runs the built-in packs on the FILE in, with a report, and
// returns the peak heap.
func runPeak(t *testing.T, in, seed string) uint64 {
	t.Helper()
	pack, err := packs.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out.sql")
	hp := startHeapPeak()
	var stderr bytes.Buffer
	err = anonymize.Run(anonymize.Options{Input: in, Output: out, Report: filepath.Join(t.TempDir(), "report.json"),
		Version: "test", Pack: pack}, bytes.NewReader(nil), &bytes.Buffer{}, &stderr, testutil.SeededReader(seed))
	peak := hp.stop()
	if err != nil {
		t.Fatalf("run: %v; stderr:\n%s", err, stderr.Bytes())
	}
	return peak
}

// M-008 F-11 (D-13; risk: memory growth, P×I 4): with GOMAXPROCS at 1
// and at 16 or more, a Gravity Forms entry whose postcode row comes
// before 72 MB of its own paragraph rows and then its country row holds
// its output only up to the 64 MiB bound of M-005: the run stays under
// the 256 MB heap limit, and the postcode, drawn once the hold
// outgrew its bound, has its digits drawn again with no country, its
// letters kept (D-13). Skipped under -short and under the race
// detector, as the other memory tests.
func TestAFormEntryHeldPastTheHoldBoundStaysInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("streams about 75 MB twice per run; runs without -short")
	}
	if raceEnabled {
		t.Skip("runs without -race")
	}
	golden := readTestdata(t, formsFixture+".sql")
	in := filepath.Join(t.TempDir(), "held.sql")
	writeDumpTo(t, in, func(p func(string, ...any)) {
		p("%s", golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
		p("\n%s", createTableOf(t, golden, "wp_gf_entry_meta"))
		p("INSERT INTO `wp_gf_entry_meta` VALUES (1,1,1,'2.5','CB1 2AB','')")
		for i := range heldRows {
			p(",(%d,1,1,'5','%s','')", i+2, strings.Repeat("Rcnry note ", heldRowBytes/11))
		}
		p(",(%d,1,1,'2.6','United Kingdom','');\n", heldRows+2)
		p("\n%s%s", createTableOf(t, golden, "wp_gf_form_meta"), insertOf(t, golden, "wp_gf_form_meta"))
		p("-- Dump completed\n")
	})
	eachCoreCount(t, []int{1, manyCores()}, func(t *testing.T, _ int) {
		pack, err := packs.Builtin()
		if err != nil {
			t.Fatal(err)
		}
		outFile := filepath.Join(t.TempDir(), "out.sql")
		hp := startHeapPeak()
		var stderr bytes.Buffer
		err = anonymize.Run(anonymize.Options{Input: in, Output: outFile, Version: "test", Pack: pack},
			bytes.NewReader(nil), &bytes.Buffer{}, &stderr, testutil.SeededReader("held entry"))
		peak := hp.stop()
		if err != nil {
			t.Fatalf("run: %v; stderr:\n%s", err, stderr.Bytes())
		}
		t.Logf("peak heap %d MB, limit %d MB", peak>>20, heapLimit>>20)
		if peak >= heapLimit {
			t.Errorf("peak heap %d MB, want under %d MB", peak>>20, heapLimit>>20)
		}
		out := readFile(t, outFile)
		i := bytes.Index(out, []byte("(1,1,1,'2.5','"))
		if i < 0 {
			t.Fatal("no postcode row in the output")
		}
		v := string(out[i+len("(1,1,1,'2.5','"):])
		v = v[:strings.IndexByte(v, '\'')]
		if why := testutil.PostcodeRedrawError("-", "CB1 2AB", v); why != "" {
			t.Errorf("postcode %q: %s, want its digits drawn again with no country", v, why)
		}
	})
}

// M-008 F-35 (D-02; risk: memory growth, P×I 4): with GOMAXPROCS at 1
// and at 16 or more, a FILE of 1,000,000 Gravity Forms entries, each by
// one of 10,000 users, runs under the 256 MB heap limit: the first pass
// keeps the submitter of each entry with a user (D-02), about 25 to 75
// bytes each, so the bound holds to about 3 million such entries, which
// docs/usage.md says. Skipped under -short and under the race detector.
func TestFormEntrySubmittersStayInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("streams about 170 MB twice per run; runs without -short")
	}
	if raceEnabled {
		t.Skip("runs without -race")
	}
	golden := readTestdata(t, formsFixture+".sql")
	in := filepath.Join(t.TempDir(), "submitters.sql")
	writeDumpTo(t, in, func(p func(string, ...any)) {
		p("%s", golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
		p("\n%s", createTableOf(t, golden, "wp_gf_entry"))
		const perInsert = 10000
		for e := 1; e <= submitted; e++ {
			if e%perInsert == 1 {
				p("INSERT INTO `wp_gf_entry` VALUES ")
			} else {
				p(",")
			}
			p("(%d,1,NULL,'2026-12-01 10:00:00',NULL,0,0,'192.0.2.10','https://kcnry-forms.test/','',NULL,NULL,NULL,NULL,"+
				"NULL,NULL,NULL,%d,NULL,'active',NULL)", e, (e-1)%submitters+1)
			if e%perInsert == 0 || e == submitted {
				p(";\n")
			}
		}
		p("%s", stopUsersTable)
		p("INSERT INTO `wp_users` VALUES ")
		for u := 1; u <= submitters; u++ {
			if u > 1 {
				p(",")
			}
			p("(%d,'rcnry_sub_%d','','rcnry-sub-%d','rcnry.sub.%d@mail.test','','2020-01-01 00:00:00','',0,'Rcnry Sub %d')",
				u, u, u, u, u)
		}
		p(";\n-- Dump completed\n")
	})
	eachCoreCount(t, []int{1, manyCores()}, func(t *testing.T, _ int) {
		peak := runPeak(t, in, "submitters")
		t.Logf("peak heap %d MB, limit %d MB", peak>>20, heapLimit>>20)
		if peak >= heapLimit {
			t.Errorf("peak heap %d MB, want under %d MB", peak>>20, heapLimit>>20)
		}
	})
}
