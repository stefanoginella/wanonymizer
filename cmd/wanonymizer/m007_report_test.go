package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-007.AC-06 (Scope; plan: the line of the packs with rules built from
// the packs that loaded, the line on kept IDs and dates only after an
// extension row): the text report and the --report JSON hold one
// not-checked line that names the packs with rules, the core and
// WooCommerce packs and the five extension packs; the run of the
// extensions fixture also holds one line that says that gateway IDs and
// subscription, membership, and booking dates were kept, and the run of
// the M-005 WooCommerce fixture, which holds no row of an extension,
// does not. Edge: a run with a project config, whose line names the
// packs and the project config, and which holds no extension row.
func TestTheReportsNameEveryPackAndTheKeptGatewayIDsOnlyAfterAnExtensionRow(t *testing.T) {
	for _, c := range []struct {
		name    string
		dump    []byte
		extra   []string
		config  bool
		keptIDs bool
	}{
		{"extensions fixture", readTestdata(t, extFixture+".sql"), nil, false, true},
		{"WooCommerce fixture, no extension row", readTestdata(t, wooFixture+".sql"), nil, false, false},
		{"project config run", readTestdata(t, configFixture), []string{"--config", fixtureConfig}, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, raw := wooRun(t, c.dump, testutil.Realistic, testutil.FileInput, "ext report "+c.name, c.extra...)
			mustExit(t, r, 0)
			var packs, kept []string
			for _, l := range decodeReport(t, raw).NotChecked {
				if isPacksLine(l) {
					packs = append(packs, l)
				}
				if isKeptIDsLine(l) {
					kept = append(kept, l)
				}
			}
			if len(packs) != 1 {
				t.Errorf("not_checked holds %d lines on the packs with rules, want 1: %q", len(packs), packs)
			} else if why := packsLineError(packs[0], c.config); why != "" {
				t.Errorf("the not_checked line %q does not name every pack with rules: %s", packs[0], why)
			}
			want := 0
			if c.keptIDs {
				want = 1
			}
			if len(kept) != want {
				t.Errorf("not_checked holds %d lines on the kept gateway IDs and dates, want %d: %q", len(kept), want, kept)
			}
			textKept := 0
			for _, l := range strings.Split(string(r.stderr), "\n") {
				if s, ok := strings.CutPrefix(l, "  - "); ok && isKeptIDsLine(s) {
					textKept++
				}
			}
			if textKept != want {
				t.Errorf("the text report holds %d lines on the kept gateway IDs and dates, want %d:\n%s", textKept, want, r.stderr)
			}
			for _, l := range append(packs, kept...) {
				if !strings.Contains(string(r.stderr), "  - "+l+"\n") {
					t.Errorf("the text report does not hold the not_checked line %q", l)
				}
			}
		})
	}
}
