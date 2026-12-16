package main

import (
	"runtime"
	"strconv"
	"testing"
)

// manyCores is the "16 or more" cores of M-009.AC-02 and AC-04: 16, or
// the machine's CPUs when it has more.
func manyCores() int { return max(16, runtime.NumCPU()) }

// eachCoreCount runs f in a subtest per core count, with GOMAXPROCS set
// to it, and sets GOMAXPROCS back when the subtest ends. The subtests do
// not run in parallel, so no other test runs under their setting.
func eachCoreCount(t *testing.T, counts []int, f func(t *testing.T, cores int)) {
	t.Helper()
	for _, n := range counts {
		t.Run("cores="+strconv.Itoa(n), func(t *testing.T) {
			prev := runtime.GOMAXPROCS(n)
			t.Cleanup(func() { runtime.GOMAXPROCS(prev) })
			f(t, n)
		})
	}
}
