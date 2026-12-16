package main

import (
	"bytes"
	"crypto/sha256"
	"hash"
	"io"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const (
	bigInsertBytes = 512 << 20 // the INSERT of the table without a rule
	memoryUsers    = 50000     // the distinct users of the users INSERT
	heapLimit      = 256 << 20 // M-009 D-02 (was 128 MB, M-004 D-14)
)

// M-009.AC-04 (D-02; supersedes the memory part of M-004.AC-01; risk:
// memory growth on a multi-GB dump, P×I 4): with GOMAXPROCS at 1 and at
// 16 or more, a generated 512 MB INSERT of a table without a rule and an
// INSERT of 50,000 distinct users stream through run with the heap under
// 256 MB at its peak; the rows of the table without a rule are kept and
// swept, and no detector matches them, so the output starts with every
// byte of the dump up to the end of those rows; the report shows that
// the whole input was read and names the table as swept with all its
// rows and none removed.
func TestAnonymizeStreamsALargeDumpInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("streams 512 MB; runs without -short")
	}
	if bigInsertBytes <= heapLimit {
		t.Fatalf("the INSERT of %d MB is not larger than the heap limit of %d MB", bigInsertBytes>>20, heapLimit>>20)
	}
	blobSum, blobBytes, blobRows := blobPrefix()
	eachCoreCount(t, []int{1, manyCores()}, func(t *testing.T, _ int) {
		reportFile := filepath.Join(t.TempDir(), "report.json")
		gen := newDumpGenerator()
		out := prefixHashWriter{limit: blobBytes, h: sha256.New()}
		var stderr bytes.Buffer

		hp := startHeapPeak()
		gen.sample = hp.sample
		code := run([]string{"anonymize", "--report", reportFile}, gen, &out, &stderr, testutil.SeededReader("memory"))
		peakHeap := hp.stop()

		if code != 0 {
			t.Fatalf("exit code %d, want 0; stderr:\n%s", code, stderr.Bytes())
		}
		t.Logf("peak heap %d MB, limit %d MB", peakHeap>>20, heapLimit>>20)
		if peakHeap >= heapLimit {
			t.Errorf("peak heap %d MB, want under %d MB", peakHeap>>20, heapLimit>>20)
		}
		rep := decodeReport(t, readFile(t, reportFile))
		if len(rep.UsersTables) != 1 || rep.UsersTables[0].Name != "wp_users" || rep.UsersTables[0].Rows != memoryUsers {
			t.Errorf("users_tables = %+v, want wp_users with %d rows", rep.UsersTables, memoryUsers)
		}
		if gen.bigRows != blobRows {
			t.Fatalf("the run read %d rows of wp_acme_blob, want %d", gen.bigRows, blobRows)
		}
		if len(rep.TablesWithoutRule) != 1 || rep.TablesWithoutRule[0].Name != "wp_acme_blob" ||
			rep.TablesWithoutRule[0].RowsRemoved != 0 {
			t.Errorf("tables_without_rule = %+v, want wp_acme_blob with 0 rows removed", rep.TablesWithoutRule)
		}
		if len(rep.SweptTables) != 1 || rep.SweptTables[0].Name != "wp_acme_blob" ||
			rep.SweptTables[0].Rows != blobRows || rep.SweptTables[0].ValuesChanged != (jsonCounts{}) {
			t.Errorf("swept_tables = %+v, want wp_acme_blob with %d rows and no value changed", rep.SweptTables, blobRows)
		}
		if out.n <= blobBytes {
			t.Fatalf("the output has %d bytes; want the %d bytes of the dump up to the end of the rows of wp_acme_blob, then the users",
				out.n, blobBytes)
		}
		if got := [32]byte(out.h.Sum(nil)); got != blobSum {
			t.Errorf("the first %d bytes of the output differ from the dump up to the end of the rows of wp_acme_blob", blobBytes)
		}
	})
}

// heapPeak is the peak of heapBytes during a run: sampled every 2 ms
// from startHeapPeak to stop, and on each call of sample, which an input
// generator makes after each MB that it gives.
type heapPeak struct {
	peak atomic.Uint64
	done chan struct{}
	wg   sync.WaitGroup
}

// startHeapPeak collects the garbage of the test so far, then starts
// sampling the heap.
func startHeapPeak() *heapPeak {
	runtime.GC()
	h := &heapPeak{done: make(chan struct{})}
	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		tick := time.NewTicker(2 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-h.done:
				return
			case <-tick.C:
				h.sample()
			}
		}
	}()
	return h
}

// sample reads the heap and keeps the peak.
func (h *heapPeak) sample() {
	v := heapBytes()
	for {
		p := h.peak.Load()
		if v <= p || h.peak.CompareAndSwap(p, v) {
			return
		}
	}
}

// stop ends the sampling and returns the peak.
func (h *heapPeak) stop() uint64 {
	close(h.done)
	h.wg.Wait()
	return h.peak.Load()
}

// blobPrefix returns the SHA-256 and the byte count of the generated
// dump up to the end of the rows of wp_acme_blob (its statements before
// them, and the INSERT without its closing ;), and the count of those
// rows, from a generator of its own.
func blobPrefix() (sum [32]byte, n int64, rows int) {
	g := newDumpGenerator()
	h := sha256.New()
	for g.stage == 0 {
		h.Write(g.pending)
		n += int64(len(g.pending))
		if !g.next() {
			break
		}
	}
	return [32]byte(h.Sum(nil)), n, g.bigRows
}

// prefixHashWriter counts the bytes written to it and hashes the first
// limit of them, so its heap stays flat.
type prefixHashWriter struct {
	n     int64
	limit int64
	h     hash.Hash
}

func (w *prefixHashWriter) Write(p []byte) (int, error) {
	if w.n < w.limit {
		w.h.Write(p[:min(int64(len(p)), w.limit-w.n)])
	}
	w.n += int64(len(p))
	return len(p), nil
}

var heapSample = []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
var heapSampleMu sync.Mutex

// heapBytes returns the bytes of the heap's objects, live and not yet
// freed.
func heapBytes() uint64 {
	heapSampleMu.Lock()
	defer heapSampleMu.Unlock()
	metrics.Read(heapSample)
	return heapSample[0].Value.Uint64()
}

type countingWriter struct{ n int64 }

func (w *countingWriter) Write(p []byte) (int, error) {
	w.n += int64(len(p))
	return len(p), nil
}

const (
	memHeader = "/*!40101 SET NAMES utf8mb4 */;\n" +
		"CREATE TABLE `wp_acme_blob` (\n  `id` bigint unsigned NOT NULL,\n  `body` text NOT NULL,\n  PRIMARY KEY (`id`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
		"INSERT INTO `wp_acme_blob` VALUES "
	memUsers = ";\n" + stopUsersTable + "INSERT INTO `wp_users` VALUES "
	memEnd   = ";\n-- Dump completed\n"
)

// dumpGenerator reads as a dump of one INSERT of bigInsertBytes into a
// table without a rule, then one INSERT of memoryUsers distinct users.
// It builds each row in one reused buffer, so its own heap stays flat,
// and calls sample after each MB it gives.
type dumpGenerator struct {
	stage   int
	row     int
	bigRows int
	written int // bytes of the big INSERT so far
	pending []byte
	buf     []byte
	pad     []byte
	sinceMB int
	sample  func()
}

func newDumpGenerator() *dumpGenerator {
	return &dumpGenerator{pending: []byte(memHeader), pad: bytes.Repeat([]byte("x"), 1000)}
}

func (g *dumpGenerator) Read(p []byte) (int, error) {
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
func (g *dumpGenerator) next() bool {
	b := g.buf[:0]
	switch g.stage {
	case 0: // the rows of the table without a rule
		if g.written >= bigInsertBytes {
			g.stage = 1
			g.row = 0
			g.pending = []byte(memUsers)
			return true
		}
		if g.row > 0 {
			b = append(b, ',')
		}
		g.row++
		g.bigRows++
		b = append(b, '(')
		b = strconv.AppendInt(b, int64(g.row), 10)
		b = append(b, ",'xcnry-row-"...)
		b = strconv.AppendInt(b, int64(g.row), 10)
		b = append(b, ' ')
		b = append(b, g.pad...)
		b = append(b, "')"...)
		g.written += len(b)
	case 1: // the distinct users
		if g.row >= memoryUsers {
			g.stage = 2
			g.pending = []byte(memEnd)
			return true
		}
		if g.row > 0 {
			b = append(b, ',')
		}
		g.row++
		i := strconv.Itoa(g.row)
		b = append(b, '(')
		b = append(b, i...)
		b = append(b, ",'rcnry_mem_"...)
		b = append(b, i...)
		b = append(b, "','$P$Brcnry.mem."...)
		b = append(b, i...)
		b = append(b, "','rcnry-mem-"...)
		b = append(b, i...)
		b = append(b, "','rcnry.mem."...)
		b = append(b, i...)
		b = append(b, "@mail.test','https://rcnry-mem-"...)
		b = append(b, i...)
		b = append(b, ".test','2020-01-01 00:00:00','',0,'Rcnry Mem "...)
		b = append(b, i...)
		b = append(b, "')"...)
	default:
		return false
	}
	g.buf = b
	g.pending = b
	return true
}
