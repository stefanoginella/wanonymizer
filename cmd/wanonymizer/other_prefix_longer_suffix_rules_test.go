package main

import "testing"

// Q-010.AC-02, edge: with --prefix wp_2_, the key rules of a config table
// that takes the built-in options or sitemeta table under a longer
// suffix, such as the full name wp_options, also remove and empty in the
// dump tables of another prefix whose names end in that suffix. Its rule
// that replaces a value does nothing there, and {prefix} is the name
// without its own suffix, as in a run without --prefix. A table whose
// name does not end in the suffix takes none of its rules.
func TestOtherPrefixTablesFollowTheConfigKeyRulesOfTheirFullNames(t *testing.T) {
	cfg := otherPrefixConfig(t, `  - suffix: wp_options
    match: [option_name, option_value]
    columns:
      option_name: keep
    keys:
      key: option_name
      value: option_value
      rules:
        acme_blob: empty
        acme_queue: remove
        acme_handle: login
        "{prefix}acme_seen": empty
  - suffix: wp_sitemeta
    match: [meta_key, meta_value]
    columns:
      meta_key: keep
    keys:
      key: meta_key
      value: meta_value
      rules:
        acme_blob: empty
        acme_queue: remove
`)
	tables := []otherPrefixTable{
		{"wp_options", []otherPrefixKey{
			emptiedKey("acme_blob"),
			removedKey("acme_queue"),
			keptKey("acme_handle", "kcnry-handle"),
			emptiedKey("acme_seen"),
			removedKey("auth_key"),
			emptiedKey("rg_gforms_key"),
			keptKey("acme_color", "kcnry-blue"),
		}},
		{"wp_3_options", []otherPrefixKey{
			keptKey("acme_blob", "kcnry-blob"),
			keptKey("acme_queue", "kcnry-queue"),
		}},
		{"wp_sitemeta", []otherPrefixKey{
			emptiedKey("acme_blob"),
			removedKey("acme_queue"),
			removedKey("nonce_key"),
			keptKey("acme_color", "kcnry-blue"),
		}},
	}
	r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", cfg)
	checkOtherPrefixRows(t, r.stdout, tables)
}

// Q-010.AC-02, edge: with --prefix wp_2_, a config has key rules under
// options and under wp_options. In wp_options, the stronger of the two
// rules of a key applies, whichever table gives it, and the field rules
// of both apply together. Within one of the tables, an exact name still
// wins over a pattern. The options of a third site take only the rules
// under options.
func TestOtherPrefixTableFollowsTheStrongestRuleOfTwoConfigTables(t *testing.T) {
	cfg := otherPrefixConfig(t, `  - suffix: options
    keys:
      rules:
        acme_first: remove
        acme_second: empty
        acme_third: keep
        acme_fourth: empty
        acme_log_*: remove
        acme_log_level: keep
        acme_feed:
          serialized:
            handle: empty
            list: empty-list
  - suffix: wp_options
    match: [option_name, option_value]
    columns:
      option_name: keep
    keys:
      key: option_name
      value: option_value
      rules:
        acme_first: empty
        acme_second: remove
        acme_third: empty
        acme_fourth: empty-list
        acme_feed:
          serialized:
            phrase: empty
            list: empty
`)
	feed := func(handle, phrase, list string) string {
		return sqlStr(phpArr([]phpElem{
			{"handle", phpStr(handle)}, {"phrase", phpStr(phrase)}, {"list", phpStr(list)}, {"title", phpStr("Kcnry feed")},
		}))
	}
	const secret = otherPrefixCanary + " field"
	tables := []otherPrefixTable{
		{"wp_options", []otherPrefixKey{
			removedKey("acme_first"),
			removedKey("acme_second"),
			emptiedKey("acme_third"),
			emptiedKey("acme_fourth"),
			removedKey("acme_log_1"),
			keptKey("acme_log_level", "kcnry-info"),
			{"acme_feed", feed(secret, secret, secret), feed("", "", "")},
		}},
		{"wp_3_options", []otherPrefixKey{
			removedKey("acme_first"),
			emptiedKey("acme_second"),
			keptKey("acme_third", "kcnry-third"),
			emptiedKey("acme_fourth"),
			{"acme_feed", feed(secret, "kcnry-phrase", secret), feed("", "kcnry-phrase", "[]")},
		}},
	}
	r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", cfg)
	checkOtherPrefixRows(t, r.stdout, tables)
}

// Q-010.AC-02, edge: with --prefix wp_2_, a config table under the full
// name wp_options gives no key rule to that table when the dump table
// does not hold one of its match columns, or when its key or its value
// is another column than the built-in one.
func TestOtherPrefixTableTakesNoRuleOfAConfigTableOfOtherColumns(t *testing.T) {
	tables := []otherPrefixTable{{"wp_options", []otherPrefixKey{
		keptKey("acme_blob", "kcnry-blob"),
		keptKey("acme_queue", "kcnry-queue"),
		removedKey("auth_key"),
	}}}
	for _, c := range []struct{ name, match, column, key, value string }{
		{"a match column that the table does not have", "[option_name, option_value, acme_flag]", "acme_flag", "option_name", "option_value"},
		{"another key column", "[autoload, option_value]", "autoload", "autoload", "option_value"},
		{"another value column", "[option_name, autoload]", "option_name", "option_name", "autoload"},
	} {
		t.Run(c.name, func(t *testing.T) {
			columns := "      " + c.key + ": keep\n"
			if c.column != c.key {
				columns += "      " + c.column + ": keep\n"
			}
			cfg := otherPrefixConfig(t, "  - suffix: wp_options\n"+
				"    match: "+c.match+"\n"+
				"    columns:\n"+columns+
				"    keys:\n"+
				"      key: "+c.key+"\n"+
				"      value: "+c.value+"\n"+
				"      rules:\n"+
				"        acme_blob: empty\n"+
				"        acme_queue: remove\n")
			r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", cfg)
			checkOtherPrefixRows(t, r.stdout, tables)
		})
	}
}
