package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// speedFloorBase names the environment variable that holds the base ref
// of the speed floor (M-009 D-05).
const speedFloorBase = "WANONYMIZER_SPEED_FLOOR_BASE"

// M-009.AC-03 (D-03, D-05): on the build machine, with the base ref in
// WANONYMIZER_SPEED_FLOOR_BASE, scripts/speed-floor.sh <base ref> exits 0:
// on the generator's phone-dense dump of about 1 GB, the median of 3 runs
// each, FILE input with -o on all cores, is at least 4 times as fast as
// the base's. It needs the generator, two builds, and about ten minutes:
// make check and CI do not set the variable, so the test skips itself
// there (D-03). Run it as
//
//	WANONYMIZER_SPEED_FLOOR_BASE=<base ref> go test -timeout 60m -run TestSpeedFloor -v ./scripts/
func TestSpeedFloorIsFourTimesTheBaseOnThePhoneDenseDump(t *testing.T) {
	base := os.Getenv(speedFloorBase)
	if base == "" {
		t.Skip(speedFloorBase + " is not set: the speed floor runs only on the build machine (M-009 D-03)")
	}
	script := filepath.Join("scripts", "speed-floor.sh")
	if _, err := os.Stat(filepath.Join(root, script)); err != nil {
		t.Fatalf("the speed-floor check %s: %v", script, err)
	}
	cmd := exec.Command("sh", script, base) //nolint:gosec // G204: the base ref of the build machine's own run
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	t.Logf("%s %s:\n%s", script, base, out)
	if err != nil {
		t.Fatalf("%s %s failed: %v", script, base, err)
	}
}
