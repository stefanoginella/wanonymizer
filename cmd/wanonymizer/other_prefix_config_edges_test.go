package main

import "testing"

// Q-010.AC-02, edge: with --prefix wp_2_, a config's empty-list rule
// makes a value of another prefix [], whole or in a field of a
// serialized value, and an empty value stays empty. It does not take the
// place of a built-in rule that empties the value.
func TestOtherPrefixTablesFollowTheConfigRulesThatEmptyAList(t *testing.T) {
	cfg := otherPrefixConfig(t, `  - suffix: options
    keys:
      rules:
        acme_visitors: empty-list
        acme_unset: empty-list
        rg_gforms_key: empty-list
        acme_feed:
          serialized:
            handles: empty-list
`)
	feed := func(s string) string {
		return sqlStr(phpArr([]phpElem{{"handles", phpStr(s)}, {"title", phpStr("Kcnry feed")}}))
	}
	tables := []otherPrefixTable{{"wp_options", []otherPrefixKey{
		{"acme_visitors", sqlStr(otherPrefixCanary + " visitors"), "'[]'"},
		{"acme_unset", "''", "''"},
		emptiedKey("rg_gforms_key"),
		{"acme_feed", feed(otherPrefixCanary + " field"), feed("[]")},
	}}}
	r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", cfg)
	checkOtherPrefixRows(t, r.stdout, tables)
}

// Q-010.AC-02, edge: with --prefix wp_2_, the key rules of a config that
// takes the options table whole, with the built-in match columns or with
// its own, also remove and empty in the options of another prefix. The
// built-in rules still apply there too.
func TestOtherPrefixTablesFollowTheKeyRulesOfAConfigThatTakesTheTableWhole(t *testing.T) {
	const keys = `    action: sweep
    columns:
      option_name: keep
    keys:
      key: option_name
      value: option_value
      rules:
        acme_blob: empty
        acme_queue_*: remove
        acme_handle: login
        auth_key: keep
        nf_paypal_connect:
          serialized:
            merchant_id: empty
`
	tables := []otherPrefixTable{{"wp_options", []otherPrefixKey{
		keptKey("siteurl", "https://kcnry-net.test"),
		emptiedKey("acme_blob"),
		removedKey("acme_queue_1"),
		keptKey("acme_handle", "kcnry-handle"),
		removedKey("auth_key"),
		emptiedKey("rg_gforms_key"),
		// The built-in rule empties credential.
		fieldsKey("nf_paypal_connect", func(s string) string {
			return phpArr([]phpElem{{"merchant_id", phpStr(s)}, {"credential", phpStr(s)}, {"state", phpStr("kcnry-on")}})
		}),
	}}}
	for _, c := range []struct{ name, table string }{
		{"built-in match columns", "  - suffix: options\n"},
		{"match columns of its own", "  - suffix: options\n    match: [option_name, option_value]\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", otherPrefixConfig(t, c.table+keys))
			checkOtherPrefixRows(t, r.stdout, tables)
		})
	}
}
