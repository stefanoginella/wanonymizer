package main

import "testing"

// Q-010.AC-01, edge: with --prefix wp_2_, a value of another prefix that
// cannot be read is emptied whole, and both reports count it by its table
// and column: a plain text whose built-in rule empties a field, and a
// broken serialized value of a key without a rule. It counts as no name
// hint, and no report holds the value.
func TestOtherPrefixTablesReportTheValuesThatCannotBeRead(t *testing.T) {
	tables := []otherPrefixTable{
		{"wp_options", []otherPrefixKey{
			keptKey("blogname", "Kcnry Network"),
			emptiedKey("nf_paypal_connect"),
		}},
		{"wp_sitemeta", []otherPrefixKey{
			keptKey("site_name", "Kcnry Network"),
			{"acme_network_layout", sqlStr(`a:2:{s:9:"` + otherPrefixCanary + `";`), "''"},
		}},
	}
	r, rep, raw := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_")
	checkOtherPrefixRows(t, r.stdout, tables)
	for what, b := range map[string][]byte{"stderr": r.stderr, "the JSON report": raw} {
		assertNoCanary(t, what, b, otherPrefixCanary)
	}
	want := []jsonUnreadable{
		{Table: "wp_options", Column: "option_value", Values: 1},
		{Table: "wp_sitemeta", Column: "meta_value", Values: 1},
	}
	if !sameUnreadable(rep.UnreadableValues, want) {
		t.Errorf("unreadable_values = %+v, want %+v", rep.UnreadableValues, want)
	}
	for _, u := range want {
		if !hasLineWith(r.stderr, "unreadable values emptied in "+u.Table+", column "+u.Column+":", ": 1 value") {
			t.Errorf("the text report does not count the unreadable value of %s; stderr:\n%s", u.Table, r.stderr)
		}
		s, ok := reportTable(rep.SweptTables, func(s jsonSweptTable) string { return s.Name }, u.Table)
		if wantSwept := (jsonSweptTable{Name: u.Table, Rows: 2}); !ok || s != wantSwept {
			t.Errorf("swept_tables: %s (listed %v) %+v, want %+v", u.Table, ok, s, wantSwept)
		}
	}
}
