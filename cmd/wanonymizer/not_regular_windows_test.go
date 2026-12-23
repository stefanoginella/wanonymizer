//go:build windows

package main

import "testing"

// M-011.AC-02 (M-011 D-03; risk: never silent), on Windows: anonymize
// refuses the NUL device as not a regular file: it exits 1 at once with
// the D-03 line naming NUL as given, leaves no -o or --report file, and
// ends stdout in the failure line of M-002.AC-04.
func TestAnonymizeRefusesTheNulDevice(t *testing.T) {
	checkNotRegular(t, "NUL")
}
