package packs_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// M-006 D-21: a config action on a built-in suffix that names its own
// match keeps that match, so keep on users with match [acme_flag]
// takes a plugin table wp_acme_users that has acme_flag.
func TestATakenTableKeepsItsOwnMatchColumns(t *testing.T) {
	p, _, err := packs.BuiltinWithConfig([]byte("format: 1\ntables:\n  - suffix: users\n    action: keep\n    match: [acme_flag]\n"))
	if err != nil {
		t.Fatalf("BuiltinWithConfig: %v", err)
	}
	if tbl, m := p.Match("wp_acme_users", "", []string{"id", "acme_flag"}); m != packs.Matched || tbl.Action() != packs.ActionKeep {
		t.Errorf("Match(wp_acme_users) = %v, want the config keep table", m)
	}
}
