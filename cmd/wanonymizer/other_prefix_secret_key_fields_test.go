package main

import "testing"

// Q-010.AC-03, edge: with --prefix wp_2_, a config that gives a rule only
// to some fields of a key whose name holds a secret hint leaves no other
// string of that value in the options and sitemeta tables of another
// prefix: the key's name still empties them, in a serialized and in a
// JSON value. The same rule on a key without a hint empties its field
// alone.
func TestOtherPrefixTablesEmptyTheOtherFieldsOfASecretKeyWithAConfigFieldRule(t *testing.T) {
	const rules = "    keys:\n" +
		"      rules:\n" +
		"        acme_gateway_token:\n" +
		"          serialized:\n" +
		"            live: empty\n" +
		"        acme_gateway_password:\n" +
		"          json:\n" +
		"            live: empty\n" +
		"        acme_gateway_color:\n" +
		"          serialized:\n" +
		"            live: empty\n"
	cfg := otherPrefixConfig(t, "  - suffix: options\n"+rules+"  - suffix: sitemeta\n"+rules)
	keys := []otherPrefixKey{
		fieldsKey("acme_gateway_token", func(s string) string {
			return phpArr([]phpElem{{"live", phpStr(s)}, {"other", phpStr(s)}})
		}),
		fieldsKey("acme_gateway_password", func(s string) string {
			return "{\"live\":\"" + s + "\",\"other\":\"" + s + "\"}"
		}),
		fieldsKey("acme_gateway_color", func(s string) string {
			return phpArr([]phpElem{{"live", phpStr(s)}, {"other", phpStr("kcnry-blue")}})
		}),
	}
	tables := []otherPrefixTable{{"wp_options", keys}, {"wp_sitemeta", keys}}
	r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", cfg)
	checkOtherPrefixRows(t, r.stdout, tables)
}
