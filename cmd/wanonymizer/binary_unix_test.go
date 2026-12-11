//go:build unix

package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// buildBinary builds the wanonymizer binary into a temporary folder of
// t, for the tests of what the shipped binary does with pipes and
// signals (D-28), which run cannot show.
func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "wanonymizer")
	build := exec.Command("go", "build", "-o", bin, ".") //nolint:gosec // G204: the test builds this package into its own folder
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

// binCommand returns the command that runs the built binary with args.
func binCommand(bin string, args ...string) *exec.Cmd {
	return exec.Command(bin, args...) //nolint:gosec // G204: the binary that buildBinary built
}
