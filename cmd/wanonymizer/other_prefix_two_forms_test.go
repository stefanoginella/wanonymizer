package main

import "testing"

// Q-010.AC-02, Q-010.AC-03, edge: with --prefix wp_2_, the built-in rule
// of a key reads its value as serialized data and the config's rule reads
// it as JSON. No value has both forms, so the value of another prefix is
// emptied whole, whichever of the two it has: neither the field that the
// config empties nor the one that the built-in rule empties stays.
func TestOtherPrefixValueIsEmptiedWholeWhenTheRulesReadTwoForms(t *testing.T) {
	cfg := otherPrefixConfig(t, `  - suffix: options
    keys:
      rules:
        nf_paypal_connect:
          json:
            merchant_id: empty
`)
	const secret = otherPrefixCanary + " field"
	// The built-in rule empties credential.
	serialized := phpArr([]phpElem{{"merchant_id", phpStr(secret)}, {"credential", phpStr(secret)}, {"state", phpStr("kcnry-on")}})
	json := `{"merchant_id":"` + secret + `","credential":"` + secret + `","state":"kcnry-on"}`
	tables := []otherPrefixTable{
		{"wp_options", []otherPrefixKey{{"nf_paypal_connect", sqlStr(serialized), "''"}}},
		{"wp_3_options", []otherPrefixKey{{"nf_paypal_connect", sqlStr(json), "''"}}},
	}
	r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", cfg)
	checkOtherPrefixRows(t, r.stdout, tables)
}
