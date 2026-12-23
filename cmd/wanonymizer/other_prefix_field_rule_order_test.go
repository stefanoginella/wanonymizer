package main

import "testing"

// Q-010.AC-03, edge: with --prefix wp_2_, a config's empty-list rule on
// the field of a value that a built-in rule empties does not take the
// place of the built-in rule in the options of another prefix: that
// field becomes empty, and another field that only the config names
// becomes [].
func TestOtherPrefixFieldFollowsTheBuiltInEmptyRuleBeforeAConfigEmptyList(t *testing.T) {
	cfg := otherPrefixConfig(t, `  - suffix: options
    keys:
      rules:
        nf_paypal_connect:
          serialized:
            credential: empty-list
            handles: empty-list
`)
	value := func(credential, handles string) string {
		return sqlStr(phpArr([]phpElem{
			{"credential", phpStr(credential)}, {"handles", phpStr(handles)}, {"state", phpStr("kcnry-on")},
		}))
	}
	const secret = otherPrefixCanary + " field"
	tables := []otherPrefixTable{{"wp_options", []otherPrefixKey{
		{"nf_paypal_connect", value(secret, secret), value("", "[]")},
	}}}
	r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", cfg)
	checkOtherPrefixRows(t, r.stdout, tables)
}
