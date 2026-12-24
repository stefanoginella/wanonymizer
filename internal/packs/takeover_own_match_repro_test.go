package packs_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// A config action on a built-in suffix with a match of its own: a core
// users table that the config's match does not fit should keep the
// built-in users rules (D-19: built-in rules leave only the dump tables
// the config table takes). Review finding F-75.
func TestAnOwnMatchTakeoverLeavesUnfitTablesTheBuiltInRules(t *testing.T) {
	p, _, err := packs.BuiltinWithConfig([]byte("format: 1\ntables:\n  - suffix: users\n    action: keep\n    match: [acme_flag]\n"))
	if err != nil {
		t.Fatalf("BuiltinWithConfig: %v", err)
	}
	if tbl, m := p.Match("wp_users", "", coreUsersColumns); m != packs.Matched || tbl.Action() == packs.ActionKeep {
		t.Errorf("Match(wp_users, core columns) = %v, want Matched with the built-in users rules", m)
	}
	cols := append(append([]string{}, coreUsersColumns...), "acme_flag")
	if tbl, m := p.Match("wp_users", "", cols); m != packs.Matched || tbl.Action() != packs.ActionKeep {
		t.Errorf("Match(wp_users, with acme_flag) = %v, want the config's keep table", m)
	}
}
