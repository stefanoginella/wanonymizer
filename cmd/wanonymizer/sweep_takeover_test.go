package main

import (
	"maps"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-03, D-01, D-19: sweep on the built-in suffix users takes the
// built-in table whole: under --strict and without it, wp_users keeps
// its rows, its emails swept, and core's users rules do not apply
// (user_activation_key, which core empties, stays reset-pending).
func TestASweepTakesABuiltInTable(t *testing.T) {
	for _, extra := range [][]string{nil, {"--strict"}} {
		t.Run(strings.Join(append([]string{"sweep"}, extra...), " "), func(t *testing.T) {
			in := readTestdata(t, configFixture)
			cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte("format: 1\ntables:\n  - suffix: users\n    action: sweep\n"))
			r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, "sweep take", append([]string{"--config", cfg}, extra...)...)
			mustExit(t, r, 0)
			rows := wooRows(t, r.stdout, "wp_users")
			if len(rows) != 2 {
				t.Fatalf("wp_users: %d rows, want 2: %q", len(rows), rows)
			}
			if rows[0][4] == "rcnry.admin@mail.test" || !reAnyEmail[testutil.Realistic].MatchString(rows[0][4]) {
				t.Errorf("wp_users user_email %q: want it swept", rows[0][4])
			}
			if rows[0][7] != "reset-pending" {
				t.Errorf("wp_users user_activation_key %q: want reset-pending, core's rule not applied", rows[0][7])
			}
			j := decodeReport(t, rep)
			if got, want := tableActions(j), map[string]string{"wp_users": "sweep"}; !maps.Equal(got, want) {
				t.Errorf("table_actions %v, want %v", got, want)
			}
			assertTakenTable(t, r.stderr, j, jsonConfigOverride{"users", "table, taken by users"})
		})
	}
}
