package main

import (
	"bytes"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-83, D-24, D-46: the compare of a large display_name with the draws
// reads its bytes in every reading without a copy of each, so that an
// 8 MiB display_name of 0xE9 bytes (invalid UTF-8, read as each
// single-byte charset) or of "é" in UTF-8 keeps the peak heap within 5x
// the value per reading of the row and 16 MB: a FILE run reads the row
// twice, in its first pass and in the run, so 10x the value and 16 MB
// (a copy of each reading peaked at about 65x). DN_MIB sets the size in
// MiB, DN_KIND one kind.
func TestALargeNonASCIIDisplayNameStaysInBoundedHeap(t *testing.T) {
	if testing.Short() {
		t.Skip("streams an 8 MiB display_name; runs without -short")
	}
	mib, _ := strconv.Atoi(os.Getenv("DN_MIB"))
	if mib == 0 {
		mib = 8
	}
	kinds := []string{"latin1-e9", "utf8-e-acute"}
	if k := os.Getenv("DN_KIND"); k != "" {
		kinds = []string{k}
	}
	for _, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			size := mib << 20
			var name []byte
			switch kind {
			case "latin1-e9":
				name = bytes.Repeat([]byte{0xE9}, size)
			case "utf8-e-acute":
				name = bytes.Repeat([]byte("é"), size/2)
			}
			in := io.MultiReader(
				strings.NewReader("/*!40101 SET NAMES utf8mb4 */;\n"+stopUsersTable+
					"INSERT INTO `wp_users` VALUES (1,'rcnry_dn','$P$Brcnry','rcnry-dn','rcnry.dn@mail.test','https://rcnry.test','2020-01-01 00:00:00','',0,'"),
				bytes.NewReader(name),
				strings.NewReader("');\n"))
			file := readerFile(t, in)
			runtime.GC()
			base := heapBytes()
			var ms0, ms1 runtime.MemStats
			runtime.ReadMemStats(&ms0)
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
			start := time.Now()
			code := run([]string{"anonymize", file}, bytes.NewReader(nil), &out, &stderr, testutil.SeededReader("display name heap"))
			elapsed := time.Since(start)
			close(done)
			wg.Wait()
			runtime.ReadMemStats(&ms1)
			p := peak.Load() - min(base, peak.Load())
			alloc := ms1.TotalAlloc - ms0.TotalAlloc
			t.Logf("%s %d MiB: exit %d, peak heap above base %d MB (%.1fx), allocated %d MB (%.1fx), %v",
				kind, mib, code, p>>20, float64(p)/float64(size), alloc>>20, float64(alloc)/float64(size), elapsed)
			if code != 0 {
				t.Fatalf("exit %d; stderr:\n%s", code, stderr.Bytes())
			}
			if bound := 2*5*float64(size) + 16<<20; float64(p) > bound {
				t.Errorf("peak heap %d MB, want at most %.0f MB (5x the value in each of the 2 passes + 16 MB)", p>>20, bound/(1<<20))
			}
		})
	}
}
