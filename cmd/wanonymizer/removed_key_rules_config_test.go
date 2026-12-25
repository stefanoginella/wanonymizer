package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022.AC-02 (D-10; risk: an original value appears in the report): a
// key rule of a project config that removes rows of a Gravity Forms entry
// table is named in both reports with each word of the always and never
// lists masked, after the rules with more rows. The same rule on postmeta
// and on the payment meta of WPForms, which are no entry tables, only
// counts its rows.
func TestAConfigKeyRuleThatRemovesEntryRowsIsNamedMasked(t *testing.T) {
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte(`format: 1
tables:
  - suffix: gf_entry_meta
    keys:
      rules:
        zentrino_quarvex_*: remove
  - suffix: postmeta
    keys:
      rules:
        zentrino_quarvex_*: remove
  - suffix: wpforms_payment_meta
    keys:
      rules:
        zentrino_quarvex_*: remove
`))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nalways: [zentrino]\nnever: [quarvex]\n"))
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", "(1,1,1,'zentrino_quarvex_1','a',''),(2,1,1,'payment_element_order','b',''),(3,1,2,'payment_element_order','c','')"},
		{"wp_postmeta", "(1,1,'zentrino_quarvex_1','a')"},
		{"wp_wpforms_payment_meta", "(1,1,'zentrino_quarvex_1','a')"},
	})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "config removed key rule", "--config", cfg)
	mustExit(t, r, 0)
	const text = "\n  keys removed by a rule:\n    payment_element_order: 2 rows removed\n    ********_*******_*: 1 row removed"
	want := map[string][]jsonRuleRows{
		"wp_gf_entry_meta":        {{"payment_element_order", 2}, {"********_*******_*", 1}},
		"wp_postmeta":             nil,
		"wp_wpforms_payment_meta": nil,
	}
	tables := decodeReport(t, raw).KeyTables
	for _, name := range sortedKeys(want) {
		i := slices.IndexFunc(tables, func(k jsonKeyTable) bool { return k.Name == name })
		if i < 0 {
			t.Fatalf("the --report JSON has no table of keys %s", name)
		}
		if tables[i].RowsRemovedByRule == 0 {
			t.Errorf("%s: no row removed by the config's rule", name)
		}
		if got := tables[i].KeysRemovedByRule; !slices.Equal(got, want[name]) {
			t.Errorf("%s: the --report JSON names the rules %v, want %v", name, got, want[name])
		}
		if block := keyTableBlock(t, r.stderr, name); strings.Contains(block, text) != (want[name] != nil) ||
			want[name] == nil && strings.Contains(block, "keys removed by a rule") {
			t.Errorf("%s: the text report's removed rules are not those of the JSON report:\n%s", name, block)
		}
	}
	for _, word := range []string{"zentrino", "quarvex"} {
		if bytes.Contains(raw, []byte(word)) || bytes.Contains(r.stderr, []byte(word)) {
			t.Errorf("a report holds the word %s of the local file", word)
		}
	}
}

// Q-022.AC-02 (D-10; risk: an original value appears in the report): a
// config entries block that reads every key of postmeta, but only of some
// post types, makes it no entry table, as it holds the keys of other posts
// too: the reports count the rows that a rule removed, and name no rule.
func TestAnEntriesBlockWithPostTypesNamesNoRemovedKey(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(`format: 1
tables:
  - suffix: postmeta
    keys:
      rules:
        kcnry_removed_*: remove
    forms:
      - role: entries
        reader: contact-form-7
        entry: post_id
        keys: ["*"]
        post_types: [flamingo_inbound]
        types:
          text: filler
`))
	dump := formsDumpOf(t, [][2]string{{"wp_postmeta", "(1,1,'kcnry_removed_1','a')"}})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "config removed key post types", "--config", cfg)
	mustExit(t, r, 0)
	tables := decodeReport(t, raw).KeyTables
	i := slices.IndexFunc(tables, func(k jsonKeyTable) bool { return k.Name == "wp_postmeta" })
	if i < 0 || tables[i].RowsRemovedByRule != 1 || tables[i].KeysRemovedByRule != nil {
		t.Errorf("key_tables = %+v, want wp_postmeta with 1 row removed by a rule and no name of a rule", tables)
	}
	if block := keyTableBlock(t, r.stderr, "wp_postmeta"); strings.Contains(block, "keys removed by a rule") {
		t.Errorf("the text report names a removed rule of wp_postmeta:\n%s", block)
	}
}
