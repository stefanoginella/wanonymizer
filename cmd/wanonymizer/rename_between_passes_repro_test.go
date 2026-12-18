package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Review repro (M-011 F-05): a file renamed over the input path while
// the run reads it must not give the first pass other bytes than the
// run's: the sweep must know the users of the file that the run reads,
// so that a later table keeps no value of them. The rename comes at a
// range of delays after the run starts, inside the time it takes to
// load the packs between the run's open and its first pass.
func TestReproAFileRenamedOverTheInputKeepsTheFirstPassOnTheRunsFile(t *testing.T) {
	run := reproTakenUsersDump()
	other := []byte(strings.NewReplacer("jdoe", "xoth", "Jane Doe", "Xoth Roe").Replace(string(run)))
	dir := t.TempDir()
	path := filepath.Join(dir, "dump.sql")
	for d := time.Duration(0); d < 2*time.Millisecond; d += 100 * time.Microsecond {
		writeFile(t, dir, "dump.sql", run)
		swap := writeFile(t, dir, "other.sql", other)
		renamed := make(chan struct{})
		go func() {
			defer close(renamed)
			time.Sleep(d)
			_ = os.Rename(swap, path) // fails on a system that does not rename over an open file
		}()
		r := runCLI(t, []string{"anonymize", path}, nil, testutil.SeededReader("repro rename"))
		<-renamed
		mustExit(t, r, 0)
		if leaks := reproLeaks(t, r.stdout, "wp_acme_log"); len(leaks) > 0 {
			t.Errorf("rename after %v: wp_acme_log keeps %q: the first pass read another file than the run", d, leaks)
		}
	}
}
