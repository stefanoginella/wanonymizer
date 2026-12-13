package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-07 and the CLI rule (review finding F-38): --config with an
// empty value is a usage error, exit 2, the reason and the usage on
// stderr and no output, not a run that reads no config.
func TestConfigWithAnEmptyValueIsAUsageError(t *testing.T) {
	in := writeFile(t, t.TempDir(), "dump.sql", readTestdata(t, configFixture))
	for _, args := range [][]string{{"--config=", in}, {"--config", "", in}} {
		r := runCLI(t, append([]string{"anonymize"}, args...), nil, testutil.SeededReader("empty config"))
		mustExit(t, r, 2)
		if !strings.HasPrefix(string(r.stderr), "wanonymizer: --config") || !strings.Contains(string(r.stderr), "Usage:") {
			t.Errorf("%q: stderr %q, want the --config reason and the usage", args, r.stderr)
		}
		if len(r.stdout) != 0 {
			t.Errorf("%q: %d bytes on stdout, want none", args, len(r.stdout))
		}
	}
}
