package main

import (
	"bytes"
	"io"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// repeatReader gives n bytes of c without holding them.
type repeatReader struct {
	n int
	c byte
}

func (r *repeatReader) Read(p []byte) (int, error) {
	if r.n == 0 {
		return 0, io.EOF
	}
	k := min(len(p), r.n)
	for i := range p[:k] {
		p[i] = r.c
	}
	r.n -= k
	return k, nil
}

func repeated(n int, c byte) io.Reader { return &repeatReader{n: n, c: c} }

// peakHeapRun runs anonymize on the FILE in and returns its result and
// the peak heap of objects above the heap before it.
func peakHeapRun(t *testing.T, in string) (result, uint64) {
	t.Helper()
	runtime.GC()
	base := heapBytes()
	var peak atomic.Uint64
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		tick := time.NewTicker(time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				if h := heapBytes(); h > peak.Load() {
					peak.Store(h)
				}
			}
		}
	}()
	var out countingWriter
	var stderr bytes.Buffer
	code := run([]string{"anonymize", in}, bytes.NewReader(nil), &out, &stderr, testutil.SeededReader("memory bound"))
	close(done)
	wg.Wait()
	return result{code: code, stderr: stderr.Bytes()}, peak.Load() - min(base, peak.Load())
}

const (
	capBytes = 64 << 20 // the cap of D-24
	// pastCap is an input four times the cap: a run that stops at the
	// cap reads a quarter of it, and one that holds it all needs more
	// than heapBound.
	pastCap = 4 * capBytes
	// heapBound is the cap, the growth of the buffer that holds it, the
	// garbage of that growth, and the read and write buffers: a bound
	// set by the cap, not by the input.
	heapBound  = 5 * capBytes
	usersStart = "CREATE TABLE `wp_users` (\n  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n"
	usersCols  = "  `user_login` varchar(60) NOT NULL DEFAULT '',\n" +
		"  `user_pass` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_nicename` varchar(50) NOT NULL DEFAULT '',\n" +
		"  `user_email` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `user_url` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
		"  `user_activation_key` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_status` int NOT NULL DEFAULT '0',\n" +
		"  `display_name` varchar(250) NOT NULL DEFAULT '',\n"
	usersEnd   = "  PRIMARY KEY (`ID`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	userValues = "'rcnry_cap','$P$Brcnry','rcnry-cap','rcnry.cap@mail.test','https://rcnry.test','2020-01-01 00:00:00','',0,'Rcnry Cap'"
)

// checkCapStop checks the D-24 stop: exit 1, a D-15 error of the kind
// and the reason, no value of the dump, and a peak heap bounded by the
// cap, not by the input.
func checkCapStop(t *testing.T, r result, peak uint64, prefix, reason string) {
	t.Helper()
	t.Logf("peak heap %d MB", peak>>20)
	if r.code != 1 {
		t.Errorf("exit code %d, want 1; stderr:\n%s", r.code, r.stderr)
	}
	if !hasLineWith(r.stderr, prefix, reason) {
		t.Errorf("stderr has no line %q...%q; stderr:\n%s", prefix, reason, r.stderr)
	}
	assertNoCanary(t, "stderr", r.stderr, ruledCanary)
	if peak > heapBound {
		t.Errorf("peak heap %d MB, want at most %d MB", peak>>20, heapBound>>20)
	}
}

// F-16 (b), D-24: the values of a users row before its login, email,
// and display name are held until all are read (D-30); past 64 MiB, the
// run stops instead of holding the whole row.
func TestAUsersRowHeadPastTheCapStopsTheRun(t *testing.T) {
	if testing.Short() {
		t.Skip("streams up to 256 MiB; runs without -short")
	}
	const plugins = 6
	cols := usersStart
	for i := range plugins {
		cols += "  `p" + string(rune('1'+i)) + "` longtext,\n"
	}
	parts := []io.Reader{strings.NewReader("/*!40101 SET NAMES utf8mb4 */;\n" + cols + usersCols + usersEnd +
		"INSERT INTO `wp_users` VALUES (1")}
	for range plugins {
		parts = append(parts, strings.NewReader(",'"), repeated(pastCap/plugins, 'x'), strings.NewReader("'"))
	}
	parts = append(parts, strings.NewReader(","+userValues+");\n"))
	in := readerFile(t, io.MultiReader(parts...))
	r, peak := peakHeapRun(t, in)
	checkCapStop(t, r, peak, "wanonymizer: "+in+":", "INSERT: a users row whose values before its login, email, and display name take more than 64 MiB")
}

// F-16 (c), D-24: a token that is not a value, here a comment, is
// capped at 64 MiB; past it, the run stops instead of holding it whole.
func TestACommentPastTheCapStopsTheRun(t *testing.T) {
	if testing.Short() {
		t.Skip("streams up to 256 MiB; runs without -short")
	}
	in := readerFile(t, io.MultiReader(strings.NewReader("/*!40101 SET NAMES utf8mb4 */;\n/* "), repeated(pastCap, 'x'), strings.NewReader(" */\n")))
	r, peak := peakHeapRun(t, in)
	checkCapStop(t, r, peak, "wanonymizer: "+in+":2: comment: ", "longer than 64 MiB")
}
