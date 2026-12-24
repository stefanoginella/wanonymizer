package packs_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// suffixTables are three pack tables whose suffixes the name
// wp_acme_postmeta ends in (M-006 D-03): meta, postmeta, and
// acme_postmeta, which also needs the column acme_extra.
var suffixTables = []string{
	`  - suffix: meta
    match: [meta_id, meta_key]
    columns: {meta_id: keep, meta_key: keep}
`,
	`  - suffix: postmeta
    match: [meta_id, meta_key]
    columns: {meta_id: keep, meta_key: keep}
`,
	`  - suffix: acme_postmeta
    match: [meta_id, meta_key, acme_extra]
    columns: {meta_id: keep, meta_key: keep, acme_extra: keep}
`,
}

// permutations returns every order of 0 to n-1.
func permutations(n int) [][]int {
	if n == 1 {
		return [][]int{{0}}
	}
	var out [][]int
	for _, p := range permutations(n - 1) {
		for i := 0; i <= len(p); i++ {
			q := slices.Insert(slices.Clone(p), i, n-1)
			out = append(out, q)
		}
	}
	return out
}

// M-006.AC-02, D-03: a dump table that the suffixes of several pack
// tables fit takes the one with the longest suffix whose match columns it
// holds, in any order of the tables in a pack or of the packs:
// wp_acme_postmeta takes acme_postmeta, wp_postmeta takes postmeta,
// wp_termmeta takes meta; with its columns unknown, wp_acme_postmeta is
// ColumnsUnknown for acme_postmeta; without acme_extra it takes postmeta,
// the longest suffix whose columns fit.
func TestMatchTakesTheLongestSuffixThatFits(t *testing.T) {
	all := []string{"meta_id", "meta_key", "meta_value", "acme_extra"}
	short := []string{"meta_id", "meta_key", "meta_value"}
	for _, order := range permutations(len(suffixTables)) {
		var one strings.Builder
		one.WriteString("format: 1\ntables:\n")
		var docs [][]byte
		for _, i := range order {
			one.WriteString(suffixTables[i])
			docs = append(docs, []byte("format: 1\ntables:\n"+suffixTables[i]))
		}
		for _, load := range []struct {
			name string
			docs [][]byte
		}{{"one pack", [][]byte{[]byte(one.String())}}, {"one pack each", docs}} {
			t.Run(fmt.Sprintf("%s %v", load.name, order), func(t *testing.T) {
				p, err := packs.Load(load.docs...)
				if err != nil {
					t.Fatalf("Load: %v", err)
				}
				for _, c := range []struct {
					name    string
					columns []string
					match   packs.Match
					prefix  string // the dump table's name without the suffix of the table it takes
				}{
					{"wp_acme_postmeta", all, packs.Matched, "wp_"},
					{"wp_postmeta", all, packs.Matched, "wp_"},
					{"wp_termmeta", all, packs.Matched, "wp_term"},
					{"wp_acme_postmeta", nil, packs.ColumnsUnknown, "wp_"},
					{"wp_acme_postmeta", short, packs.Matched, "wp_acme_"},
				} {
					tbl, m := p.Match(c.name, "", c.columns)
					if m != c.match || tbl == nil || tbl.Prefix(c.name) != c.prefix {
						got := "no table"
						if tbl != nil {
							got = "the table of prefix " + tbl.Prefix(c.name)
						}
						t.Errorf("Match(%s, %v) = %s, %v; want the table of prefix %s, %v", c.name, c.columns, got, m, c.prefix, c.match)
					}
				}
			})
		}
	}
}

// M-006.AC-02, D-03, D-19: a config table whose suffix ends in a
// built-in one's wins over it for the dump tables that its name fits,
// though the config loads after the built-in packs, and the built-in
// table that it takes is listed as replaced, by its suffix and the
// config suffix that takes it.
func TestAConfigTableWithALongerSuffixWinsOverTheBuiltInOne(t *testing.T) {
	base := []byte("format: 1\ntables:\n" + suffixTables[1])
	config := []byte("format: 1\ntables:\n" + suffixTables[2])
	p, overrides, err := packs.LoadWithConfig(config, base)
	if err != nil {
		t.Fatalf("LoadWithConfig: %v", err)
	}
	if want := []packs.Override{{Suffix: "postmeta", What: "table, taken by acme_postmeta"}}; !slices.Equal(overrides, want) {
		t.Errorf("the replaced rules %+v, want %+v", overrides, want)
	}
	cols := []string{"meta_id", "meta_key", "meta_value", "acme_extra"}
	if tbl, m := p.Match("wp_acme_postmeta", "", cols); m != packs.Matched || tbl.Prefix("wp_acme_postmeta") != "wp_" {
		t.Errorf("wp_acme_postmeta does not take the config table acme_postmeta: %v", m)
	}
	if tbl, m := p.Match("wp_postmeta", "", cols); m != packs.Matched || tbl.Prefix("wp_postmeta") != "wp_" {
		t.Errorf("wp_postmeta does not take the built-in table postmeta: %v", m)
	}
}

// overrideBase is a built-in pack for the override tests: a table with a
// user column, an address, a when block, and a serialized column, and a
// table of keys with a serialized key.
const overrideBase = `format: 1
tables:
  - suffix: things
    match: [id, kind, owner, owner2, country, country2, city]
    user: owner
    address:
      - country: country
        city: city
    columns:
      id: keep
      kind: keep
      owner: keep
      owner2: keep
      country: keep
      country2: keep
      city: city
      email: email
      note: empty
      data:
        serialized:
          a.b: empty
          a.c: empty
    when:
      - column: kind
        value: special
        columns:
          email: empty
  - suffix: thingmeta
    match: [meta_id, meta_key, meta_value]
    columns:
      meta_id: keep
      meta_key: keep
    keys:
      key: meta_key
      value: meta_value
      rules:
        secret: remove
        visible: keep
        blob:
          serialized:
            x.y: empty
            x.z: keep
`

// overrideConfig rules each overridable kind of D-02 otherwise than
// overrideBase, repeats one built-in rule as it is (id), and adds a rule
// of its own (extra).
const overrideConfig = `format: 1
tables:
  - suffix: things
    user: owner2
    address:
      - country: country2
        city: city
    columns:
      id: keep
      note: keep
      extra: empty
      data:
        serialized:
          a.b: keep
    when:
      - column: kind
        value: special
        columns:
          email: keep
  - suffix: thingmeta
    keys:
      rules:
        secret: keep
        visible: remove
        blob:
          serialized:
            x.y: keep
`

// M-006.AC-04, D-02: a config rule for a column, a key, a field of a
// column's or a key's serialized value, a when block's column, the user
// column, or an address field that the built-in pack rules otherwise
// replaces the built-in rule, the other built-in rules of the table and
// of the value stay, and LoadWithConfig lists each replaced rule by
// suffix: a column, a key, or a field word for word ("column note", "key
// secret", "field data.a.b"); a rule that the config repeats as it is,
// or adds, is no replaced rule.
func TestAConfigRuleReplacesTheBuiltInRuleAndIsListed(t *testing.T) {
	p, overrides, err := packs.LoadWithConfig([]byte(overrideConfig), []byte(overrideBase))
	if err != nil {
		t.Fatalf("LoadWithConfig: %v", err)
	}
	things, m := p.Match("wp_things", "", []string{"id", "kind", "owner", "owner2", "country", "country2", "city", "email", "note", "data", "extra"})
	if m != packs.Matched {
		t.Fatalf("wp_things: %v", m)
	}
	for column, want := range map[string]packs.Rule{"note": packs.Keep, "id": packs.Keep, "extra": packs.Empty, "email": packs.Email} {
		if r, _ := things.Rule(column); r != want {
			t.Errorf("column %s: rule %q, want %q", column, r, want)
		}
	}
	if data, _ := things.Column("data"); !slices.Equal(data.Fields, []packs.Field{{Path: "a.b", Rule: packs.Keep}, {Path: "a.c", Rule: packs.Empty}}) {
		t.Errorf("column data: fields %v, want a.b keep by the config and a.c empty as built in", data.Fields)
	}
	if things.User() != "owner2" {
		t.Errorf("user column %q, want the config's owner2", things.User())
	}
	if r, _ := things.RowRule([]string{"special"}, "email"); r != packs.Keep {
		t.Errorf("email where kind is special: rule %q, want the config's keep", r)
	}
	if got := things.Addresses(); !slices.Equal(got, []packs.Address{{Country: "country2", City: "city"}}) {
		t.Errorf("addresses %+v, want the config's address of city", got)
	}
	meta, _ := p.Match("wp_thingmeta", "", []string{"meta_id", "meta_key", "meta_value"})
	for key, want := range map[string]packs.Rule{"secret": packs.Keep, "visible": packs.Remove} {
		if r, _ := meta.Keys().Rule("wp_thingmeta", key); r.Rule != want {
			t.Errorf("key %s: rule %q, want the config's %q", key, r.Rule, want)
		}
	}
	if r, _ := meta.Keys().Rule("wp_thingmeta", "blob"); !slices.Equal(r.Fields, []packs.Field{{Path: "x.y", Rule: packs.Keep}, {Path: "x.z", Rule: packs.Keep}}) {
		t.Errorf("key blob: fields %v, want x.y keep by the config and x.z keep as built in", r.Fields)
	}

	for _, want := range []packs.Override{
		{Suffix: "things", What: "column note"},
		{Suffix: "things", What: "field data.a.b"},
		{Suffix: "thingmeta", What: "key secret"},
		{Suffix: "thingmeta", What: "key visible"},
		{Suffix: "thingmeta", What: "field blob.x.y"},
	} {
		if !slices.Contains(overrides, want) {
			t.Errorf("the replaced rules %+v do not list %+v", overrides, want)
		}
	}
	for _, c := range []struct{ kind, word string }{{"user column", "user"}, {"when column", "email"}, {"address field", "city"}} {
		if !slices.ContainsFunc(overrides, func(o packs.Override) bool {
			return o.Suffix == "things" && strings.Contains(o.What, c.word) && !strings.HasPrefix(o.What, "column ")
		}) {
			t.Errorf("the replaced rules %+v list no %s of things naming %s", overrides, c.kind, c.word)
		}
	}
	for _, o := range overrides {
		if o.What == "column id" || strings.Contains(o.What, "extra") {
			t.Errorf("the replaced rules list %+v, which the config repeats or adds", o)
		}
	}
}

// usersColumns are the columns of a core users table with a plugin
// column, acme_phone.
var usersColumns = []string{
	"ID", "user_login", "user_pass", "user_nicename", "user_email", "user_url",
	"user_registered", "user_activation_key", "user_status", "display_name", "acme_phone",
}

// M-006.AC-04, D-19: a config table takes a built-in table whole when it
// gives an action on a built-in suffix (keep on users, empty on the
// WooCommerce actionscheduler_logs) or when its suffix ends in a built-in
// suffix (wp_users): the config loads, the dump tables that it takes get
// its action or rules and none of the built-in table's rules, a dump
// table that its suffix does not fit (wp_2_users) keeps the built-in
// rules, and the built-in table taken is the one replaced rule listed,
// as "table, taken by <config suffix>".
func TestAConfigTableTakesABuiltInTableWhole(t *testing.T) {
	// taken loads the config tables after the built-in packs, checks that
	// the replaced rules are taken alone, and returns the table that the
	// dump table name with columns gets, which must hold no built-in rule
	// of the column builtIn.
	taken := func(t *testing.T, tables, name string, columns []string, builtIn string, want packs.Override) (*packs.Pack, *packs.Table) {
		t.Helper()
		p, overrides, err := packs.BuiltinWithConfig([]byte("format: 1\ntables:\n" + tables))
		if err != nil {
			t.Fatalf("BuiltinWithConfig: %v", err)
		}
		if !slices.Equal(overrides, []packs.Override{want}) {
			t.Errorf("the replaced rules %+v, want %+v alone", overrides, want)
		}
		tbl, m := p.Match(name, "", columns)
		if m != packs.Matched || tbl == nil {
			t.Fatalf("Match(%s) = %v, want the config table", name, m)
		}
		if r, ok := tbl.Rule(builtIn); ok {
			t.Errorf("%s: column %s has the rule %q, want none in a table that the config takes", name, builtIn, r)
		}
		return p, tbl
	}

	t.Run("keep on users", func(t *testing.T) {
		_, tbl := taken(t, "  - suffix: users\n    action: keep\n", "wp_users", usersColumns, "user_login",
			packs.Override{Suffix: "users", What: "table, taken by users"})
		if tbl.Action() != packs.ActionKeep {
			t.Errorf("wp_users: action %q, want keep", tbl.Action())
		}
	})
	t.Run("empty on actionscheduler_logs", func(t *testing.T) {
		_, tbl := taken(t, "  - suffix: actionscheduler_logs\n    action: empty\n", "wp_actionscheduler_logs",
			[]string{"log_id", "action_id", "message", "log_date_gmt", "log_date_local"}, "message",
			packs.Override{Suffix: "actionscheduler_logs", What: "table, taken by actionscheduler_logs"})
		if tbl.Action() != packs.ActionEmpty {
			t.Errorf("wp_actionscheduler_logs: action %q, want empty", tbl.Action())
		}
	})
	t.Run("rules on wp_users", func(t *testing.T) {
		p, tbl := taken(t, "  - suffix: wp_users\n    match: [acme_phone]\n    columns:\n      acme_phone: phone\n", "wp_users", usersColumns, "user_login",
			packs.Override{Suffix: "users", What: "table, taken by wp_users"})
		if r, _ := tbl.Rule("acme_phone"); r != packs.Phone {
			t.Errorf("wp_users: acme_phone rule %q, want the config's phone", r)
		}
		other, m := p.Match("wp_2_users", "", usersColumns)
		if m != packs.Matched || other == nil {
			t.Fatalf("Match(wp_2_users) = %v, want core's users table", m)
		}
		if r, _ := other.Rule("user_login"); r != packs.Login {
			t.Errorf("wp_2_users: user_login rule %q, want core's login, as the suffix wp_users does not fit it", r)
		}
	})
}

// M-006.AC-04, D-02: the override is the config's alone: two built-in
// packs that rule one column differently still fail to load.
func TestTwoBuiltInPacksThatConflictStillFail(t *testing.T) {
	other := []byte("format: 1\ntables:\n  - suffix: things\n    columns:\n      note: filler\n")
	if _, _, err := packs.LoadWithConfig([]byte("format: 1\n"), []byte(overrideBase), other); err == nil {
		t.Errorf("LoadWithConfig accepted two built-in packs that rule things.note differently")
	}
}

// M-006.AC-07 (Scope: a file that names no table is valid): a config
// that names no table loads, replaces nothing, and leaves the built-in
// rules as they are.
func TestAConfigThatNamesNoTableLoads(t *testing.T) {
	p, overrides, err := packs.LoadWithConfig([]byte("format: 1\n"), []byte(overrideBase))
	if err != nil {
		t.Fatalf("LoadWithConfig of a config without tables: %v", err)
	}
	if len(overrides) != 0 {
		t.Errorf("a config without tables replaced %v", overrides)
	}
	things, m := p.Match("wp_things", "", []string{"id", "kind", "owner", "owner2", "country", "country2", "city"})
	if r, _ := things.Rule("note"); m != packs.Matched || r != packs.Empty {
		t.Errorf("wp_things: %v, note %q; want the built-in empty", m, r)
	}
}
