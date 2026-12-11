package main

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const (
	sweptInsertBytes = 320 << 20 // the INSERT of the swept plugin table
	sweptEmailPool   = 10000     // the distinct emails of its rows (M-004 D-26)
	sweptRowBytes    = 2048      // about the bytes of each of its rows
)

// M-009.AC-04 (D-02; risk: memory growth on a multi-GB dump, P×I 4;
// M-004 D-26): with GOMAXPROCS at 1 and at 16 or more, a generated
// INSERT of 320 MB into a plugin table without a rule and without a hint
// name, each row with an email and a valid phone number in free text,
// streams through run on stdin with the heap under 256 MB at its peak.
// Each swept email is stored so that equal addresses get equal
// replacements (M-004 D-26), so the emails come from a fixed pool of
// 10,000; the phone numbers differ in every row. The report counts every
// row, with one email and one phone changed in each, and no row of the
// output holds its original email or phone (its email holds the swept
// canary).
// Skipped under -short, and under the race detector (raceEnabled, a
// build-tag constant), where the sweep is about 20 times slower; make
// check, which CI runs, runs it on its own without -race.
func TestAnonymizeSweepsALargePluginTableInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("streams 320 MB of swept rows per run; runs without -short")
	}
	if raceEnabled {
		t.Skip("the sweep is about 20 times slower under the race detector; runs without -race")
	}
	if sweptInsertBytes <= heapLimit {
		t.Fatalf("the INSERT of %d MB is not larger than the heap limit of %d MB", sweptInsertBytes>>20, heapLimit>>20)
	}
	eachCoreCount(t, []int{1, manyCores()}, func(t *testing.T, _ int) {
		gen := newSweptDumpGenerator()
		out := &sweptRowsWriter{insert: sweptInsert, phones: []func([]byte, int) []byte{sweptPhone}}
		runSweptInBoundedMemory(t, gen, out, "swept memory", jsonCounts{Email: 1, Phone: 1})
	})
}

// runSweptInBoundedMemory runs anonymize on gen with stdin, checks that
// the heap stays under heapLimit at its peak, that out read every row of
// gen, and that the report names gen's table as swept with all its rows
// and each detector of perRow changed in every row.
func runSweptInBoundedMemory(t *testing.T, gen *sweptDumpGenerator, out *sweptRowsWriter, seed string, perRow jsonCounts) {
	t.Helper()
	reportFile := filepath.Join(t.TempDir(), "report.json")
	var stderr bytes.Buffer

	hp := startHeapPeak()
	gen.sample = hp.sample
	code := run([]string{"anonymize", "--report", reportFile}, gen, out, &stderr, testutil.SeededReader(seed))
	peakHeap := hp.stop()

	if code != 0 {
		t.Fatalf("exit code %d, want 0; stderr:\n%s", code, stderr.Bytes())
	}
	t.Logf("peak heap %d MB, limit %d MB; %d rows, %d MB of %s", peakHeap>>20, heapLimit>>20, gen.rows, gen.written>>20, gen.table)
	if gen.written <= heapLimit {
		t.Fatalf("the INSERT of %s has %d MB, not more than the heap limit of %d MB", gen.table, gen.written>>20, heapLimit>>20)
	}
	if peakHeap >= heapLimit {
		t.Errorf("peak heap %d MB, want under %d MB", peakHeap>>20, heapLimit>>20)
	}
	for _, e := range out.errs {
		t.Error(e)
	}
	if out.failed > len(out.errs) {
		t.Errorf("and %d more rows that fail", out.failed-len(out.errs))
	}
	if out.rows != gen.rows {
		t.Errorf("the output holds %d rows of %s, want %d", out.rows, gen.table, gen.rows)
	}
	if !out.end {
		t.Errorf("the output does not hold the end of the INSERT of %s", gen.table)
	}
	rep := decodeReport(t, readFile(t, reportFile))
	want := jsonCounts{Email: perRow.Email * gen.rows, Phone: perRow.Phone * gen.rows}
	if len(rep.SweptTables) != 1 || rep.SweptTables[0].Name != gen.table ||
		rep.SweptTables[0].Rows != gen.rows || rep.SweptTables[0].ValuesChanged != want {
		t.Errorf("swept_tables = %+v, want %s with %d rows and values changed %+v",
			rep.SweptTables, gen.table, gen.rows, want)
	}
}

const (
	sweptHeader = "/*!40101 SET NAMES utf8mb4 */;\n" +
		"CREATE TABLE `wp_acme_form_entries` (\n  `id` bigint unsigned NOT NULL,\n  `form_id` int NOT NULL,\n" +
		"  `entry` text NOT NULL,\n  PRIMARY KEY (`id`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
		sweptInsert
	sweptInsert = "INSERT INTO `wp_acme_form_entries` VALUES "
	sweptEnd    = ";\n" + stopUsersTable + stopUsersRow + "-- Dump completed\n"
)

// sweptEmail and sweptPhone are the original email and phone number of
// row id of wp_acme_form_entries. The emails repeat every sweptEmailPool
// rows; the phone numbers differ in each row.
func sweptEmail(b []byte, id int) []byte {
	b = append(b, "scnry.form."...)
	b = strconv.AppendInt(b, int64(id%sweptEmailPool), 10)
	return append(b, "@scnry-mail.it"...)
}

func sweptPhone(b []byte, id int) []byte {
	return fmt.Appendf(b, "+39 312 %03d %04d", id/10000%1000, id%10000)
}

// sweptDumpGenerator reads as a dump of one INSERT into table, of at
// least size bytes or of maxRows rows when maxRows is not 0, then end.
// row appends row id, "(id,...)". It builds each row in one reused
// buffer, so its own heap stays flat, and calls sample after each MB it
// gives.
type sweptDumpGenerator struct {
	table   string
	size    int
	maxRows int
	row     func(b []byte, id int) []byte
	end     string
	stage   int
	rows    int
	written int // the bytes of the INSERT so far
	pending []byte
	buf     []byte
	sinceMB int
	sample  func()
}

// newSweptDumpGenerator returns the generator of wp_acme_form_entries:
// rows of about sweptRowBytes, each with an email and a phone number.
func newSweptDumpGenerator() *sweptDumpGenerator {
	pad := bytes.Repeat([]byte(" Kcnry form words"), sweptRowBytes/17)
	return &sweptDumpGenerator{
		table:   "wp_acme_form_entries",
		size:    sweptInsertBytes,
		pending: []byte(sweptHeader),
		end:     sweptEnd,
		row: func(b []byte, id int) []byte {
			b = append(b, '(')
			b = strconv.AppendInt(b, int64(id), 10)
			b = append(b, ',')
			b = strconv.AppendInt(b, int64(id%7+1), 10)
			b = append(b, ",'Kcnry entry: please reply to "...)
			b = sweptEmail(b, id)
			b = append(b, " or call me on "...)
			b = sweptPhone(b, id)
			b = append(b, " in the evening."...)
			b = append(b, pad...)
			return append(b, "')"...)
		},
	}
}

func (g *sweptDumpGenerator) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		if len(g.pending) == 0 && !g.next() {
			if n == 0 {
				return 0, io.EOF
			}
			break
		}
		k := copy(p[n:], g.pending)
		g.pending = g.pending[k:]
		n += k
	}
	g.sinceMB += n
	if g.sinceMB >= 1<<20 && g.sample != nil {
		g.sinceMB = 0
		g.sample()
	}
	return n, nil
}

// next sets pending to the next piece of the dump, and reports false at
// its end.
func (g *sweptDumpGenerator) next() bool {
	switch g.stage {
	case 0:
		if g.maxRows > 0 && g.rows >= g.maxRows || g.maxRows == 0 && g.written >= g.size {
			g.stage = 1
			g.pending = []byte(g.end)
			return true
		}
		b := g.buf[:0]
		if g.rows > 0 {
			b = append(b, ',')
		}
		g.rows++
		b = g.row(b, g.rows)
		g.written += len(b)
		g.buf = b
		g.pending = b
		return true
	default:
		return false
	}
}

// sweptRowsWriter reads the rows of the INSERT that starts with insert as
// run writes them: each must have the next id and hold neither the swept
// canary nor any of its original phone numbers, phones(id). It keeps
// only the bytes of the row it has not read whole, so its heap stays
// flat.
type sweptRowsWriter struct {
	insert string
	phones []func(b []byte, id int) []byte
	buf    []byte
	in     bool // inside the rows of the INSERT
	end    bool // after the end of the INSERT
	rows   int
	failed int
	errs   []string
	phone  []byte
}

func (w *sweptRowsWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	b := w.buf
	if !w.in && !w.end {
		i := bytes.Index(b, []byte(w.insert))
		if i < 0 {
			w.keep(b[max(0, len(b)-len(w.insert)):])
			return len(p), nil
		}
		b = b[i+len(w.insert):]
		w.in = true
	}
	for w.in {
		// A row ends at its first "')": no row holds a ' or a ).
		e := bytes.Index(b, []byte("')"))
		if e < 0 || e+2 >= len(b) {
			break
		}
		w.row(b[:e+2])
		switch b[e+2] {
		case ',':
			b = b[e+3:]
		case ';':
			w.in, w.end = false, true
			b = nil
		default:
			w.fail("after row %d: %q, want , or ;", w.rows, b[e+2:min(len(b), e+40)])
			w.in, w.end = false, true
			b = nil
		}
	}
	if w.end {
		b = nil
	}
	w.keep(b)
	return len(p), nil
}

// keep moves b, a tail of w.buf, to the start of w.buf.
func (w *sweptRowsWriter) keep(b []byte) {
	n := copy(w.buf, b)
	w.buf = w.buf[:n]
}

// row checks one row of the output, "(id,...,'text')".
func (w *sweptRowsWriter) row(r []byte) {
	w.rows++
	want := strconv.Itoa(w.rows)
	if !bytes.HasPrefix(r, []byte("("+want+",")) {
		w.fail("row %d starts %q, want (%s,", w.rows, r[:min(len(r), 20)], want)
	}
	if bytes.Contains(r, []byte(sweptCanary)) {
		w.fail("row %d holds the canary %q: %q", w.rows, sweptCanary, r[:min(len(r), 120)])
	}
	for _, phone := range w.phones {
		w.phone = phone(w.phone[:0], w.rows)
		if bytes.Contains(r, w.phone) {
			w.fail("row %d holds its original phone %q", w.rows, w.phone)
		}
	}
}

func (w *sweptRowsWriter) fail(format string, args ...any) {
	w.failed++
	if len(w.errs) < 10 {
		w.errs = append(w.errs, fmt.Sprintf(format, args...))
	}
}
