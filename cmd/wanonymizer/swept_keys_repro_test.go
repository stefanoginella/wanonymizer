package main

import (
	"strings"
	"testing"
)

// M-004 F-05, M-004.AC-02 and AC-05: in every swept value, an email at a
// domain other than those of D-10 and a public IP address are replaced,
// also when a plugin uses them as a serialized array key or a JSON
// object key. The same address as a string value is the control: the
// detectors replace it there.
func TestSweptKeysThatHoldEmailsAndPublicIPsAreReplaced(t *testing.T) {
	const pluginTable = "CREATE TABLE `wp_acme_log` (\n" +
		"  `id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `data` longtext NOT NULL,\n" +
		"  PRIMARY KEY (`id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	const (
		email = "jo@acmeprobe.io"
		ip    = "8.8.4.4"
	)
	values := []string{
		`a:2:{s:7:"8.8.4.4";i:3;s:15:"jo@acmeprobe.io";i:1;}`, // keys
		`{"jo@acmeprobe.io":{"n":1},"8.8.4.4":1}`,             // keys
		`a:2:{i:0;s:7:"8.8.4.4";i:1;s:15:"jo@acmeprobe.io";}`, // control: values
		`{"a":"jo@acmeprobe.io","b":"8.8.4.4"}`,               // control: values
	}
	const opt = `a:1:{s:7:"8.8.4.4";i:2;}`
	var rows []string
	for i, v := range values {
		rows = append(rows, "("+string(rune('1'+i))+",'"+v+"')")
	}
	dump := stopHeader + stopUsersTable + stopUsersRow + pluginTable +
		"INSERT INTO `wp_acme_log` VALUES " + strings.Join(rows, ",") + ";\n" +
		optionsTable +
		"INSERT INTO `wp_options` VALUES (1,'limit_login_retries','" + opt + "','no');\n"
	r, rep, _ := anonymizeDump(t, dump)

	got := rowValues(t, r.stdout, "wp_acme_log")
	if len(got) != len(values) {
		t.Fatalf("%d rows of wp_acme_log in the output, want %d", len(got), len(values))
	}
	for i, row := range got {
		t.Logf("wp_acme_log row %d: in %s out %s", i+1, values[i], row[1])
		if strings.Contains(row[1], email) || strings.Contains(row[1], ip) {
			t.Errorf("wp_acme_log row %d keeps %q or %q: %s", i+1, email, ip, row[1])
		}
	}
	for _, st := range rep.SweptTables {
		if st.Name == "wp_acme_log" {
			t.Logf("report wp_acme_log: rows %d values_changed %+v", st.Rows, st.ValuesChanged)
		}
	}
	opts := rowValues(t, r.stdout, "wp_options")
	if len(opts) != 1 {
		t.Fatalf("%d rows of wp_options in the output, want 1", len(opts))
	}
	t.Logf("wp_options limit_login_retries: in %s out %s", opt, opts[0][2])
	if strings.Contains(opts[0][2], ip) {
		t.Errorf("limit_login_retries keeps %q: %s", ip, opts[0][2])
	}
	for _, kt := range rep.KeyTables {
		if kt.Name == "wp_options" {
			t.Logf("report wp_options: values_changed %+v", kt.ValuesChanged)
		}
	}
}
