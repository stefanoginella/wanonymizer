package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// otherPrefixOptions are rows of an options table: keys that a built-in
// rule removes or empties, keys without a rule, whose names hold a hint
// or none, and keys whose built-in rule keeps or replaces the value.
func otherPrefixOptions() []otherPrefixKey {
	return []otherPrefixKey{
		keptKey("siteurl", "https://kcnry-net.test"),
		removedKey("delete_blog_hash"),
		removedKey("adminhash"),
		removedKey("ftp_credentials"),
		removedKey("_transient_acme_feed"),
		removedKey("_transient_timeout_acme_feed"),
		removedKey("_Site_Transient_Acme_Geo"),
		emptiedKey("rg_gforms_key"),
		emptiedKey("_fluentform_encryption_key"),
		emptiedKey("_fluentform_security_salt"),
		emptiedKey("GF_Site_Secret"),
		emptiedKey("disallowed_keys"),
		emptiedKey("_wp_session_a1b2"),
		keptKey("_wp_session_expires_a1b2", "1700003600"),
		{"wpforms_connect", "''", "''"},
		// No built-in rule names these: their own names hold a hint.
		emptiedKey("acme_api_key"),
		emptiedKey("Acme_Password"),
		emptiedKey("acme_owner_city"),
		fieldsKey("acme_gateway_token", func(s string) string {
			return phpArr([]phpElem{{"live", phpStr(s)}, {"tries", "i:3;"}})
		}),
		keptKey("acme_color", "kcnry-blue"),
		// A built-in rule names these, and keeps or replaces the value: it
		// stays, also under a name with the email hint.
		keptKey("require_name_email", "1"),
		keptKey("mailserver_login", "kcnry-mailbox"),
		keptKey("blogname", "Kcnry Network"),
	}
}

// otherPrefixSitemeta are such rows of a sitemeta table, whose value
// can be NULL.
func otherPrefixSitemeta() []otherPrefixKey {
	return []otherPrefixKey{
		keptKey("site_name", "Kcnry Network"),
		removedKey("network_admin_hash"),
		removedKey("_site_transient_acme_roots"),
		{"_site_transient_timeout_acme_roots", "NULL", rowLeaves},
		emptiedKey("rg_gforms_key"),
		{"rg_gforms_key", "NULL", "NULL"},
		emptiedKey("acme_network_api_key"),
		{"acme_network_password", "NULL", "NULL"},
		keptKey("acme_network_color", "kcnry-blue"),
		keptKey("limited_email_domains", "kcnry-net.test"),
		keptKey("site_admins", phpList(phpStr("kcnry_net_admin"), phpStr("kcnry_second"))),
	}
}

// Q-010.AC-01: with --prefix wp_2_, the options of the main site and of
// a third site and the network's sitemeta lose each row whose key a
// built-in rule removes, by its name or a pattern, in any case. The
// value is empty where a built-in rule empties it, or where the name of
// a key without a rule holds a hint of a secret or an address. Every
// other row stays: also the value of a key whose built-in rule keeps or
// replaces it, such as site_admins, and an empty or NULL value.
func TestOtherPrefixTablesLoseTheValuesThatBuiltInRulesTakeOut(t *testing.T) {
	tables := []otherPrefixTable{
		{"wp_options", otherPrefixOptions()},
		{"wp_3_options", otherPrefixOptions()},
		{"wp_sitemeta", otherPrefixSitemeta()},
	}
	r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_")
	checkOtherPrefixRows(t, r.stdout, tables)
}

// Q-010.AC-01, edge: fields inside a value. With --prefix wp_2_, each
// field of a serialized option of another prefix that a built-in rule
// empties is empty, at a fixed path, by a name pattern, under a whole
// branch, and at any depth, and the value's other fields stay. No field
// here has a name with a secret hint, which the sweep would empty
// without a rule. A value that such rules cannot read, encrypted
// settings or a plain text, is emptied whole, as in a run without
// --prefix.
func TestOtherPrefixOptionsLoseTheFieldsThatBuiltInRulesEmpty(t *testing.T) {
	tables := []otherPrefixTable{{"wp_options", []otherPrefixKey{
		fieldsKey("nf_paypal_connect", func(s string) string {
			return phpArr([]phpElem{{"merchant_id", phpStr("kcnry-merchant")}, {"credential", phpStr(s)}})
		}),
		fieldsKey("wpforms_lite_connect", func(s string) string {
			return phpArr([]phpElem{
				{"site", phpArr([]phpElem{{"id", phpStr("kcnry-site")}, {"key", phpStr(s)}, {"nonce", phpStr(s)}})},
			})
		}),
		fieldsKey("ninja_forms_settings", func(s string) string {
			return phpArr([]phpElem{{"date_format", phpStr("m/d/Y")}, {"acme_license", phpStr(s)}})
		}),
		fieldsKey("wpcf7", func(s string) string {
			return phpArr([]phpElem{
				{"version", phpStr("6.2.6")},
				{"recaptcha", phpArr([]phpElem{{"kcnry-site-id", phpStr(s)}})},
				{"constant_contact", phpArr([]phpElem{{"client_id", phpStr(s)}})},
			})
		}),
		fieldsKey("gravityformsaddon_gravityformsppcp_settings", func(s string) string {
			env := phpArr([]phpElem{{"seller_nonce", phpStr(s)}, {"merchant_id", phpStr("kcnry-merchant")}})
			return phpArr([]phpElem{{"environments", phpArr([]phpElem{{"live", env}, {"sandbox", env}})}})
		}),
		{"gravityformsaddon_gravityformswebapi_settings", sqlStr(`{"encrypted":true,"value":"` + otherPrefixCanary + ` settings"}`), "''"},
		emptiedKey("wpforms_license"),
	}}}
	r, _, _ := anonymizeDump(t, otherPrefixDump(tables), "--prefix", "wp_2_")
	checkOtherPrefixRows(t, r.stdout, tables)
}

// Q-010.AC-01, edge: the value comes before its key, by the column list
// of the options INSERT and by the column order of the sitemeta CREATE
// TABLE. With --prefix wp_2_, the key still decides on each row of
// another prefix, and a value that is the name of a secret key stays.
func TestOtherPrefixRowsWithTheValueBeforeTheKey(t *testing.T) {
	secret := sqlStr(otherPrefixCanary + " value")
	credential := func(s string) string { return sqlStr(phpArr([]phpElem{{"credential", phpStr(s)}})) }
	d := stopHeader + stopUsersTable + stopUsersRow + q004OptionsTable("wp_options") +
		"INSERT INTO `wp_options` (`option_value`, `option_name`, `autoload`) VALUES " +
		"(" + secret + ",'delete_blog_hash','off')," +
		"('rg_gforms_key','blogname','on')," +
		"(" + secret + ",'rg_gforms_key','on')," +
		"(" + credential(otherPrefixCanary+" field") + ",'nf_paypal_connect','on')," +
		"(" + secret + ",'acme_api_key','on');\n" +
		"CREATE TABLE `wp_sitemeta` (`meta_value` longtext, `meta_key` varchar(255), " +
		"`site_id` bigint unsigned NOT NULL, `meta_id` bigint unsigned NOT NULL);\n" +
		"INSERT INTO `wp_sitemeta` VALUES " +
		"(" + secret + ",'network_admin_hash',1,1)," +
		"('Kcnry Network','site_name',1,2)," +
		"(" + secret + ",'rg_gforms_key',1,3)," +
		"(" + secret + ",'acme_network_password',1,4);\n"
	r, _, _ := anonymizeDump(t, d, "--prefix", "wp_2_")
	assertNoCanary(t, "stdout", r.stdout, otherPrefixCanary)
	for table, want := range map[string][][]string{
		"wp_options": {
			{"'rg_gforms_key'", "'blogname'", "'on'"},
			{"''", "'rg_gforms_key'", "'on'"},
			{credential(""), "'nf_paypal_connect'", "'on'"},
			{"''", "'acme_api_key'", "'on'"},
		},
		"wp_sitemeta": {
			{"'Kcnry Network'", "'site_name'", "1", "2"},
			{"''", "'rg_gforms_key'", "1", "3"},
			{"''", "'acme_network_password'", "1", "4"},
		},
	} {
		if got := rowValues(t, r.stdout, table); !slices.EqualFunc(got, want, slices.Equal[[]string]) {
			t.Errorf("%s: rows\n got %q\nwant %q", table, got, want)
		}
	}
}

// Q-010.AC-01, edge: the reports. With --prefix wp_2_, the options and
// sitemeta tables of another prefix are still tables without a rule,
// each with its removed rows and its rows kept and swept, and each value
// that a rule empties there, whole or in a field, counts as a name hint,
// as a value that the sweep empties by its key's name does. With
// --strict, they lose every row. No report holds a value of the dump.
func TestOtherPrefixTablesAreReportedAsTablesWithoutARule(t *testing.T) {
	tables := []otherPrefixTable{
		{"wp_options", []otherPrefixKey{
			keptKey("blogname", "Kcnry Network"),
			removedKey("auth_key"),
			removedKey("delete_blog_hash"),
			removedKey("_transient_acme_feed"),
			emptiedKey("rg_gforms_key"),
			fieldsKey("nf_paypal_connect", func(s string) string { return phpArr([]phpElem{{"credential", phpStr(s)}}) }),
			emptiedKey("acme_api_key"),
		}},
		{"wp_sitemeta", []otherPrefixKey{
			keptKey("site_name", "Kcnry Network"),
			removedKey("network_admin_hash"),
			removedKey("nonce_key"),
			emptiedKey("rg_gforms_key"),
		}},
	}
	for _, c := range []struct {
		name          string
		args          []string
		removed, kept map[string]int
		hints         map[string]int
	}{
		{"default", nil,
			map[string]int{"wp_options": 3, "wp_sitemeta": 2}, map[string]int{"wp_options": 4, "wp_sitemeta": 2},
			map[string]int{"wp_options": 3, "wp_sitemeta": 1}},
		{"strict", []string{"--strict"},
			map[string]int{"wp_options": 7, "wp_sitemeta": 4}, map[string]int{}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, rep, raw := anonymizeDump(t, otherPrefixDump(tables), append([]string{"--prefix", "wp_2_"}, c.args...)...)
			for what, b := range map[string][]byte{"stdout": r.stdout, "stderr": r.stderr, "the JSON report": raw} {
				assertNoCanary(t, what, b, otherPrefixCanary)
			}
			if len(rep.KeyTables) != 0 || len(rep.UnreadableValues) != 0 {
				t.Errorf("key_tables %+v and unreadable_values %+v, want none", rep.KeyTables, rep.UnreadableValues)
			}
			for _, tb := range tables {
				if got := len(rowValues(t, r.stdout, tb.name)); got != c.kept[tb.name] {
					t.Errorf("%s: %d rows in the output, want %d", tb.name, got, c.kept[tb.name])
				}
				removed := c.removed[tb.name]
				if w, ok := reportTable(rep.TablesWithoutRule, func(w jsonTableWithoutRule) string { return w.Name }, tb.name); !ok || w.RowsRemoved != removed {
					t.Errorf("tables_without_rule: %s (listed %v) with %d rows removed, want %d", tb.name, ok, w.RowsRemoved, removed)
				}
				if !hasLineWith(r.stderr, "table without a rule "+tb.name+":", fmt.Sprintf(": %d rows removed", removed)) {
					t.Errorf("the text report has no line for %s with %d rows removed; stderr:\n%s", tb.name, removed, r.stderr)
				}
				s, ok := reportTable(rep.SweptTables, func(s jsonSweptTable) string { return s.Name }, tb.name)
				want := jsonSweptTable{Name: tb.name, Rows: c.kept[tb.name], ValuesChanged: jsonCounts{NameHint: c.hints[tb.name]}}
				if c.hints == nil {
					want = jsonSweptTable{}
				}
				if ok != (c.hints != nil) || s != want {
					t.Errorf("swept_tables: %s (listed %v) %+v, want %+v", tb.name, ok, s, want)
				}
			}
		})
	}
}

// Q-010.AC-01, Q-010.AC-02, edge: with --prefix wp_2_, an options INSERT
// of another prefix whose every row a built-in or a config rule removes
// leaves no statement, and the rows of the next INSERT stay in place,
// the first and the last removed with their separators.
func TestOtherPrefixInsertWhoseRowsAllLeaveLeavesNoStatement(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte("format: 1\n"+
		"tables:\n"+
		"  - suffix: options\n"+
		"    keys:\n"+
		"      rules:\n"+
		"        acme_queue: remove\n"))
	f := insertForms[0]
	gone := func(id int, key string) string { return f.row(id, key, otherPrefixCanary+" value") }
	in := stopHeader + stopUsersTable + stopUsersRow + optionsTable +
		f.insert([]string{gone(1, "_transient_acme_feed"), gone(2, "acme_queue")}) +
		f.insert([]string{gone(3, "delete_blog_hash"), f.row(4, "blogname", "Kcnry Blog"), gone(5, "rg_gforms_key"), gone(6, "acme_queue")}) +
		"-- end\n"
	r, _, _ := anonymizeDump(t, in, "--prefix", "wp_2_", "--config", cfg)
	_, got, ok := strings.Cut(string(r.stdout), optionsTable)
	if !ok {
		t.Fatalf("the output does not hold the CREATE TABLE of wp_options:\n%s", r.stdout)
	}
	// The removed statement goes through its delimiter; the line end after
	// it stays (M-002 D-16).
	want := "\n" + f.insert([]string{f.row(4, "blogname", "Kcnry Blog"), f.row(5, "rg_gforms_key", "")}) + "-- end\n"
	if got != want {
		t.Errorf("the output after the CREATE TABLE:\n%q\nwant:\n%q", got, want)
	}
}
