package main

import "testing"

// Q-010.AC-01, Q-010.AC-02, edge: with --prefix wp_2_, the report counts
// as a name hint only a value of another prefix that a rule changed. A
// value or a field that is already [] under an empty-list rule, and a
// field that is already empty, whether a config rule or a built-in one
// empties it, count nothing. A value of which one field changed counts
// once.
func TestOtherPrefixTablesCountOnlyTheValuesThatARuleChanged(t *testing.T) {
	cfg := otherPrefixConfig(t, `  - suffix: options
    keys:
      rules:
        acme_visitors: empty-list
        acme_feed:
          serialized:
            handles: empty-list
            phrase: empty
        acme_map:
          json:
            handles: empty-list
            phrase: empty
`)
	feed := func(handles, phrase string) string {
		return sqlStr(phpArr([]phpElem{{"handles", phpStr(handles)}, {"phrase", phpStr(phrase)}}))
	}
	jsonMap := func(handles, phrase string) string {
		return sqlStr(`{"handles":"` + handles + `","phrase":"` + phrase + `"}`)
	}
	credential := func(s string) string { return sqlStr(phpArr([]phpElem{{"credential", phpStr(s)}})) }
	const secret = otherPrefixCanary + " field"
	tables := []otherPrefixTable{
		{"wp_options", []otherPrefixKey{
			{"acme_visitors", "'[]'", "'[]'"},
			{"acme_feed", feed("[]", ""), feed("[]", "")},
			{"acme_map", jsonMap("[]", ""), jsonMap("[]", "")},
			{"nf_paypal_connect", credential(""), credential("")},
		}},
		{"wp_3_options", []otherPrefixKey{
			{"acme_visitors", sqlStr(secret), "'[]'"},
			{"acme_feed", feed(secret, ""), feed("[]", "")},
			{"acme_map", jsonMap("[]", secret), jsonMap("[]", "")},
			{"nf_paypal_connect", credential(secret), credential("")},
		}},
	}
	r, rep, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", cfg)
	checkOtherPrefixRows(t, r.stdout, tables)
	for name, hints := range map[string]int{"wp_options": 0, "wp_3_options": 4} {
		s, ok := reportTable(rep.SweptTables, func(s jsonSweptTable) string { return s.Name }, name)
		if want := (jsonSweptTable{Name: name, Rows: 4, ValuesChanged: jsonCounts{NameHint: hints}}); !ok || s != want {
			t.Errorf("swept_tables: %s (listed %v) %+v, want %+v", name, ok, s, want)
		}
	}
}
