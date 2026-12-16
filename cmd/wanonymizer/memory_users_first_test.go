package main

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// setNamesLine is the first line of memHeader.
const setNamesLine = "/*!40101 SET NAMES utf8mb4 */;\n"

// usersFirstReader reads as the dump of dumpGenerator with its two
// INSERTs the other way round: the INSERT of memoryUsers users first,
// then the INSERT of bigInsertBytes into the table without a rule. It
// records where each INSERT starts, and calls sample after each MB it
// gives.
type usersFirstReader struct {
	g               *dumpGenerator
	phase           int
	pending         []byte
	sinceMB         int
	sample          func()
	n               int64
	usersAt, blobAt int64
}

// piece sets pending to the next piece of the dump, and reports false at
// its end.
func (r *usersFirstReader) piece() bool {
	switch r.phase {
	case 0: // the users INSERT
		r.phase = 1
		r.g.stage, r.g.row = 1, 0
		r.usersAt = r.n + int64(len(setNamesLine)+len(stopUsersTable))
		r.pending = []byte(setNamesLine + strings.TrimPrefix(memUsers, ";\n"))
	case 1: // the users, then the INSERT of the table without a rule
		r.g.next()
		if r.g.stage == 2 {
			r.phase = 2
			r.g.stage, r.g.row, r.g.written, r.g.bigRows = 0, 0, 0, 0
			hdr := ";\n" + strings.TrimPrefix(memHeader, setNamesLine)
			r.blobAt = r.n + int64(strings.LastIndex(hdr, "INSERT INTO"))
			r.pending = []byte(hdr)
		} else {
			r.pending = r.g.pending
		}
	case 2: // the rows of the table without a rule
		r.g.next()
		if r.g.stage == 1 {
			r.phase = 3
			r.pending = []byte(memEnd)
		} else {
			r.pending = r.g.pending
		}
	default:
		return false
	}
	return true
}

func (r *usersFirstReader) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		if len(r.pending) == 0 && !r.piece() {
			if n == 0 {
				return 0, io.EOF
			}
			break
		}
		k := copy(p[n:], r.pending)
		r.pending = r.pending[k:]
		n += k
		r.n += int64(k)
	}
	r.sinceMB += n
	if r.sinceMB >= 1<<20 && r.sample != nil {
		r.sinceMB = 0
		r.sample()
	}
	return n, nil
}

// M-009.AC-04 (D-02; risk: memory growth on a multi-GB dump, P×I 4): in
// the order that AC-04 names, a table without a rule after 50,000
// users, with GOMAXPROCS at 1 and at 16 or more: the users' state stays
// live while the 512 MB INSERT of the table without a rule streams
// through the read-ahead, and the heap stays under 256 MB at its peak;
// the report names the users and the table, swept with all its rows.
func TestAnonymizeSweepsALargeTableAfter50000UsersInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("streams 512 MB; runs without -short")
	}
	if raceEnabled {
		t.Skip("about 60 s under the race detector, as long as TestAnonymizeStreamsALargeDumpInBoundedMemory; runs without -race")
	}
	if bigInsertBytes <= heapLimit {
		t.Fatalf("the INSERT of %d MB is not larger than the heap limit of %d MB", bigInsertBytes>>20, heapLimit>>20)
	}
	_, _, blobRows := blobPrefix()
	eachCoreCount(t, []int{1, manyCores()}, func(t *testing.T, _ int) {
		reportFile := filepath.Join(t.TempDir(), "report.json")
		r := &usersFirstReader{g: newDumpGenerator(), usersAt: -1, blobAt: -1}
		var out countingWriter
		var stderr bytes.Buffer

		hp := startHeapPeak()
		r.sample = hp.sample
		code := run([]string{"anonymize", "--report", reportFile}, r, &out, &stderr, testutil.SeededReader("memory"))
		peakHeap := hp.stop()

		if code != 0 {
			t.Fatalf("exit code %d, want 0; stderr:\n%s", code, stderr.Bytes())
		}
		t.Logf("input %d bytes: the users INSERT at byte %d, the INSERT of the table without a rule at byte %d; output %d bytes",
			r.n, r.usersAt, r.blobAt, out.n)
		t.Logf("peak heap %d MB, limit %d MB", peakHeap>>20, heapLimit>>20)
		if r.usersAt < 0 || r.blobAt <= r.usersAt {
			t.Fatal("the input does not hold the users before the table without a rule")
		}
		if peakHeap >= heapLimit {
			t.Errorf("peak heap %d MB, want under %d MB", peakHeap>>20, heapLimit>>20)
		}
		rep := decodeReport(t, readFile(t, reportFile))
		if len(rep.UsersTables) != 1 || rep.UsersTables[0].Name != "wp_users" || rep.UsersTables[0].Rows != memoryUsers {
			t.Errorf("users_tables = %+v, want wp_users with %d rows", rep.UsersTables, memoryUsers)
		}
		if r.g.bigRows != blobRows {
			t.Errorf("the run read %d rows of wp_acme_blob, want %d", r.g.bigRows, blobRows)
		}
		if len(rep.SweptTables) != 1 || rep.SweptTables[0].Name != "wp_acme_blob" || rep.SweptTables[0].Rows != blobRows {
			t.Errorf("swept_tables = %+v, want wp_acme_blob with %d rows", rep.SweptTables, blobRows)
		}
	})
}
