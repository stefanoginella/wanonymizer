package packs_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// M-006 D-19, D-21: a config action on a built-in suffix, with no match
// of its own, takes the built-in table's match columns, so keep on
// users takes wp_users but not a plugin's wp_acme_users, whose columns
// lack core's users columns.
func TestATakenTableKeepsTheBuiltInMatchColumns(t *testing.T) {
	p, _, err := packs.BuiltinWithConfig([]byte("format: 1\ntables:\n  - suffix: users\n    action: keep\n"))
	if err != nil {
		t.Fatalf("BuiltinWithConfig: %v", err)
	}
	if tbl, m := p.Match("wp_acme_users", "", []string{"id", "acme_name"}); m != packs.NoRule {
		t.Errorf("Match(wp_acme_users) = %v with action %q, want NoRule", m, tbl.Action())
	}
	if tbl, m := p.Match("wp_users", "", usersColumns); m != packs.Matched || tbl.Action() != packs.ActionKeep {
		t.Errorf("Match(wp_users) = %v, want the config's keep table", m)
	}
}
