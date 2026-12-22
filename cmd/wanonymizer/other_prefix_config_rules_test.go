package main

import "testing"

// otherPrefixConfig writes a project config with the YAML of its tables
// and returns its path.
func otherPrefixConfig(t *testing.T, tables string) string {
	t.Helper()
	return writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte("format: 1\ntables:\n"+tables))
}

// Q-010.AC-02: with --prefix wp_2_, the key rules of a project config
// for options and sitemeta that remove or empty also apply to the
// options of the main site and of a third site and to the network's
// sitemeta: by an exact name, by a pattern (an exact keep rule still
// wins over it), under the table's own prefix, in another case, and in
// the fields of a serialized or JSON value. They also remove or empty
// more than the built-in rule of the same key does. A config rule that
// replaces a value does not apply there. A config that also names those
// tables in full to keep them changes none of this.
func TestOtherPrefixTablesFollowTheConfigRulesThatRemoveOrEmpty(t *testing.T) {
	const rules = `  - suffix: options
    keys:
      rules:
        acme_blob: empty
        acme_queue: remove
        acme_log_*: remove
        acme_log_level: keep
        acme_note_*: empty
        "{prefix}acme_last_seen": empty
        acme_handle: login
        acme_feed:
          serialized:
            feed.handle: empty
            "**.phrase": empty-all
        acme_map:
          json:
            owner.handle: empty
        blogdescription: empty
        rg_gforms_key: remove
        wpforms_lite_connect: empty
        nf_paypal_connect:
          serialized:
            merchant_id: empty
  - suffix: sitemeta
    keys:
      rules:
        acme_net_blob: empty
        acme_net_queue_*: remove
        site_name: empty
        rg_gforms_key: remove
`
	const taken = `  - suffix: wp_options
    action: keep
  - suffix: wp_sitemeta
    action: keep
`
	options := func(prefix, otherPrefix string) []otherPrefixKey {
		return []otherPrefixKey{
			keptKey("siteurl", "https://kcnry-net.test"),
			emptiedKey("acme_blob"),
			removedKey("ACME_Queue"),
			removedKey("acme_log_2026"),
			keptKey("acme_log_level", "kcnry-info"),
			emptiedKey("Acme_Note_7"),
			emptiedKey(prefix + "acme_last_seen"),
			keptKey(otherPrefix+"acme_last_seen", "kcnry-seen"),
			keptKey("acme_handle", "kcnry-handle"),
			fieldsKey("acme_feed", func(s string) string {
				return phpArr([]phpElem{
					{"feed", phpArr([]phpElem{{"handle", phpStr(s)}, {"title", phpStr("Kcnry feed")}})},
					{"deep", phpArr([]phpElem{{"er", phpArr([]phpElem{{"phrase", phpStr(s)}})}})},
				})
			}),
			fieldsKey("acme_map", func(s string) string {
				return `{"owner":{"handle":"` + s + `","zoom":"kcnry-12"}}`
			}),
			emptiedKey("blogdescription"),
			removedKey("rg_gforms_key"),
			{
				"wpforms_lite_connect",
				sqlStr(phpArr([]phpElem{{"site", phpArr([]phpElem{{"id", phpStr(otherPrefixCanary + " site")}})}})),
				"''",
			},
			// The built-in rule empties credential.
			fieldsKey("nf_paypal_connect", func(s string) string {
				return phpArr([]phpElem{
					{"merchant_id", phpStr(s)}, {"credential", phpStr(s)}, {"state", phpStr("kcnry-on")},
				})
			}),
		}
	}
	tables := []otherPrefixTable{
		{"wp_options", options("wp_", "wp_3_")},
		{"wp_3_options", options("wp_3_", "wp_")},
		{"wp_sitemeta", []otherPrefixKey{
			emptiedKey("acme_net_blob"),
			removedKey("acme_net_queue_1"),
			{"acme_net_queue_2", "NULL", rowLeaves},
			emptiedKey("site_name"),
			removedKey("rg_gforms_key"),
			keptKey("acme_net_color", "kcnry-blue"),
		}},
	}
	for _, c := range []struct{ name, config string }{
		{"key rules", rules},
		{"key rules and tables kept by their full names", rules + taken},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", otherPrefixConfig(t, c.config))
			checkOtherPrefixRows(t, r.stdout, tables)
		})
	}
}

// Q-010.AC-03: with --prefix wp_2_, no choice of a project config leaves
// a secret in the options and sitemeta tables of another prefix. The
// rows and values that the built-in rules and the key names take out
// still go when the config takes the tables whole, by the built-in
// suffix or by the table's full name, and when it gives those keys
// another rule, by name or by a pattern. The other rows stay.
func TestOtherPrefixTablesLoseTheSecretsWhateverTheConfigChooses(t *testing.T) {
	action := func(options, sitemeta, action string) string {
		return "  - suffix: " + options + "\n    action: " + action + "\n" +
			"  - suffix: " + sitemeta + "\n    action: " + action + "\n"
	}
	configs := []struct{ name, tables string }{
		{"options and sitemeta kept", action("options", "sitemeta", "keep")},
		{"options and sitemeta swept", action("options", "sitemeta", "sweep")},
		{"options and sitemeta emptied", action("options", "sitemeta", "empty")},
		{"wp_options and wp_sitemeta kept", action("wp_options", "wp_sitemeta", "keep")},
		{"wp_options and wp_sitemeta swept", action("wp_options", "wp_sitemeta", "sweep")},
		{"wp_options and wp_sitemeta with rules of their own", `  - suffix: wp_options
    match: [option_id, option_name, option_value]
    columns:
      option_id: keep
      option_name: keep
    keys:
      key: option_name
      value: option_value
      rules:
        "*": keep
  - suffix: wp_sitemeta
    match: [meta_id, meta_key, meta_value]
    columns:
      meta_id: keep
      meta_key: keep
    keys:
      key: meta_key
      value: meta_value
      rules:
        "*": keep
`},
		{"each key kept", `  - suffix: options
    keys:
      rules:
        auth_key: keep
        delete_blog_hash: keep
        _transient_*: keep
        rg_gforms_key: keep
        nf_paypal_connect: keep
        acme_api_key: keep
  - suffix: sitemeta
    keys:
      rules:
        nonce_key: keep
        network_admin_hash: keep
        rg_gforms_key: keep
        acme_network_password: keep
`},
		{"every key kept by a pattern", `  - suffix: options
    keys:
      rules:
        "*": keep
  - suffix: sitemeta
    keys:
      rules:
        "*": keep
`},
		{"each key emptied or replaced", `  - suffix: options
    keys:
      rules:
        auth_key: empty
        delete_blog_hash: empty
        _transient_acme_feed: {value: "acme"}
        rg_gforms_key: {value: "acme"}
        nf_paypal_connect:
          serialized:
            credential: keep
        acme_api_key: login
  - suffix: sitemeta
    keys:
      rules:
        nonce_key: empty
        network_admin_hash:
          serialized:
            hash: keep
        rg_gforms_key: login
        acme_network_password: {value: "acme"}
`},
	}
	tables := []otherPrefixTable{
		{"wp_options", []otherPrefixKey{
			keptKey("siteurl", "https://kcnry-net.test"),
			removedKey("auth_key"),
			removedKey("delete_blog_hash"),
			removedKey("_transient_acme_feed"),
			emptiedKey("rg_gforms_key"),
			fieldsKey("nf_paypal_connect", func(s string) string {
				return phpArr([]phpElem{{"merchant_id", phpStr("kcnry-merchant")}, {"credential", phpStr(s)}})
			}),
			emptiedKey("acme_api_key"),
			keptKey("acme_color", "kcnry-blue"),
		}},
		{"wp_sitemeta", []otherPrefixKey{
			keptKey("site_name", "Kcnry Network"),
			removedKey("nonce_key"),
			removedKey("network_admin_hash"),
			emptiedKey("rg_gforms_key"),
			emptiedKey("acme_network_password"),
			keptKey("acme_network_color", "kcnry-blue"),
		}},
	}
	for _, c := range configs {
		t.Run(c.name, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_", "--config", otherPrefixConfig(t, c.tables))
			checkOtherPrefixRows(t, r.stdout, tables)
		})
	}
}
