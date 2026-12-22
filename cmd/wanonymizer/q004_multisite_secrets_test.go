package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// q004SecretKeys is the list of WordPress secrets that the options and
// sitemeta tables share (Q-004 spec): the 8 keys and salts,
// secret_key, the recovery mode key and salt (recovery_mode_auth_*),
// recovery_keys, and mailserver_pass.
var q004SecretKeys = []string{
	"auth_key", "secure_auth_key", "logged_in_key", "nonce_key",
	"auth_salt", "secure_auth_salt", "logged_in_salt", "nonce_salt",
	"secret_key",
	"recovery_mode_auth_key", "recovery_mode_auth_salt",
	"recovery_keys",
	"mailserver_pass",
}

// q004Canary marks the value of each secret row; none may reach the
// output.
const q004Canary = "xcnry-q4"

// q004SecretValue is the synthetic value of a secret row: a canary that
// names its key, and for recovery_keys a serialized list of tokens, the
// form that core writes.
func q004SecretValue(key string) string {
	v := q004Canary + "-" + strings.ReplaceAll(key, "_", "-")
	if key == "recovery_keys" {
		return fmt.Sprintf(`a:1:{s:%d:\"%s\";a:2:{s:11:\"hashed_key\";s:%d:\"%s\";s:10:\"created_at\";i:1700000000;}}`,
			len(v+"-id"), v+"-id", len(v+"-hash"), v+"-hash")
	}
	return v
}

func q004OptionsTable(name string) string {
	return strings.Replace(optionsTable, "`wp_options`", "`"+name+"`", 1)
}

const q004SitemetaTable = "CREATE TABLE `wp_sitemeta` (\n" +
	"  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `site_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
	"  `meta_key` varchar(255) DEFAULT NULL,\n" +
	"  `meta_value` longtext,\n" +
	"  PRIMARY KEY (`meta_id`)\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;\n"

// q004Row is one row of a synthetic options or sitemeta table: its
// values as SQL literals, and whether it is a row of a secret.
type q004Row struct {
	values []string
	secret bool
}

func q004Quote(s string) string { return "'" + s + "'" }

// q004Contact is the value of a plugin key that the sweep changes: an
// email and a phone number in a text.
func q004Contact(email string) string { return "Support " + email + ", +44 20 7946 0123" }

// q004OptionsRows are the rows of an options table: a secret row of
// each key of the list between rows that no rule of the shared list
// names, kept as they are or swept (the contact, whose email the sweep
// replaces).
func q004OptionsRows(email string) []q004Row {
	rows := []q004Row{
		{values: []string{"1", q004Quote("siteurl"), q004Quote("https://kcnry-net.test"), q004Quote("on")}},
		{values: []string{"2", q004Quote("blogname"), q004Quote("Kcnry Network"), q004Quote("on")}},
		{values: []string{"3", q004Quote("acme_contact"), q004Quote(q004Contact(email)), q004Quote("on")}},
	}
	id := 4
	for _, k := range q004SecretKeys {
		rows = append(rows, q004Row{secret: true, values: []string{fmt.Sprint(id), q004Quote(k), q004Quote(q004SecretValue(k)), q004Quote("off")}})
		id++
	}
	return append(rows,
		q004Row{values: []string{fmt.Sprint(id), q004Quote("acme_network_option"), q004Quote("kcnry plugin value"), q004Quote("on")}})
}

// q004SitemetaRows are the rows of a sitemeta table of two networks: a
// secret row of each key of the list in network 1, two in network 2,
// between rows that no rule of the shared list names, kept as they are
// or swept (the contact).
func q004SitemetaRows() []q004Row {
	rows := []q004Row{
		{values: []string{"1", "1", q004Quote("site_name"), q004Quote("Kcnry Network")}},
		{values: []string{"2", "1", q004Quote("acme_network_contact"), q004Quote(q004Contact(q004NetEmail))}},
		{values: []string{"3", "1", q004Quote("acme_network_color"), q004Quote("kcnry-blue")}},
	}
	id := 4
	add := func(site, key string) {
		rows = append(rows, q004Row{secret: true, values: []string{fmt.Sprint(id), site, q004Quote(key), q004Quote(q004SecretValue(key))}})
		id++
	}
	for _, k := range q004SecretKeys {
		add("1", k)
	}
	add("2", "nonce_salt")
	add("2", "secret_key")
	return append(rows,
		q004Row{values: []string{fmt.Sprint(id), "2", q004Quote("site_name"), q004Quote("Kcnry Network Two")}})
}

// q004NetEmail is the email in the contact of the sitemeta table.
const q004NetEmail = "scnry.q4.net@scnry-mail.it"

// q004AssertSwept fails when rows hold no row of the contact key whose
// other values are want's, or when its value still holds email: the
// row is kept and swept.
func q004AssertSwept(t *testing.T, table string, rows [][]string, keyCol int, email string, want ...string) {
	t.Helper()
	for _, r := range rows {
		if len(r) != len(want) || r[keyCol] != want[keyCol] {
			continue
		}
		for i := range want {
			if i != keyCol+1 && r[i] != want[i] {
				t.Errorf("%s: the contact row %q, want %q but for its swept value", table, r, want)
			}
		}
		if strings.Contains(r[keyCol+1], email) {
			t.Errorf("%s: the contact row keeps the email %q: %q", table, email, r)
		}
		return
	}
	t.Errorf("%s: no row of %s in the output; rows: %q", table, want[keyCol], rows)
}

// q004Insert writes the INSERT of table with rows, or with only the
// rows that are not secrets when withSecrets is false.
func q004Insert(table string, rows []q004Row, withSecrets bool) string {
	var vals []string
	for _, r := range rows {
		if r.secret && !withSecrets {
			continue
		}
		vals = append(vals, "("+strings.Join(r.values, ",")+")")
	}
	return "INSERT INTO `" + table + "` VALUES " + strings.Join(vals, ",") + ";\n"
}

// q004Table is a table of a Q-004 dump: its name, its CREATE TABLE, its
// rows, and the position of its key column.
type q004Table struct {
	name, create string
	rows         []q004Row
	keyCol       int
}

func q004Dump(tables []q004Table, withSecrets bool) string {
	d := stopHeader + stopUsersTable + stopUsersRow
	for _, tb := range tables {
		d += tb.create + q004Insert(tb.name, tb.rows, withSecrets)
	}
	return d
}

// q004CheckTables checks the output of a run on the dump with the
// secret rows against the output of the same run on the dump without
// them: no row of a secret key is left in any of the tables, no canary
// of a secret is left in the output, and every other row of each table
// comes out as it does when the dump holds no secret row.
func q004CheckTables(t *testing.T, tables []q004Table, args ...string) map[string][][]string {
	t.Helper()
	with, _, _ := anonymizeDump(t, q004Dump(tables, true), args...)
	without, _, _ := anonymizeDump(t, q004Dump(tables, false), args...)
	assertNoCanary(t, "stdout", with.stdout, q004Canary)
	got := map[string][][]string{}
	for _, tb := range tables {
		rows := rowValues(t, with.stdout, tb.name)
		got[tb.name] = rows
		var others [][]string
		for _, row := range rows {
			if len(row) <= tb.keyCol {
				t.Errorf("%s: a row of %d values: %q", tb.name, len(row), row)
				continue
			}
			secret := false
			for _, k := range q004SecretKeys {
				if row[tb.keyCol] == q004Quote(k) {
					t.Errorf("%s keeps the row of the secret %s: %q", tb.name, k, row)
					secret = true
				}
			}
			if !secret {
				others = append(others, row)
			}
		}
		want := rowValues(t, without.stdout, tb.name)
		if !slices.EqualFunc(others, want, slices.Equal[[]string]) {
			t.Errorf("%s: the rows that are not secrets changed:\n got %q\nwant %q (the run on the dump without the secret rows)", tb.name, others, want)
		}
	}
	return got
}

// q004AssertRow fails when rows hold no row equal to want, byte for
// byte.
func q004AssertRow(t *testing.T, table string, rows [][]string, want ...string) {
	t.Helper()
	for _, r := range rows {
		if slices.Equal(r, want) {
			return
		}
	}
	t.Errorf("%s: no row %q in the output; rows: %q", table, want, rows)
}

// Q-004.AC-01, edge: every key of the shared secret list, in two
// networks: a default run on a multisite dump removes each sitemeta row
// of a WordPress secret (the keys, the salts, secret_key, and the rest
// of the list that options shares), and the network's other rows stay,
// kept as they are or swept.
func TestQ004AC01DefaultRunRemovesTheSecretRowsOfSitemeta(t *testing.T) {
	tables := []q004Table{
		{name: "wp_sitemeta", create: q004SitemetaTable, rows: q004SitemetaRows(), keyCol: 2},
	}
	got := q004CheckTables(t, tables)
	rows := got["wp_sitemeta"]
	if len(rows) != 4 {
		t.Errorf("wp_sitemeta: %d rows in the output, want the 4 rows that are not secrets: %q", len(rows), rows)
	}
	q004AssertRow(t, "wp_sitemeta", rows, "1", "1", "'site_name'", "'Kcnry Network'")
	q004AssertSwept(t, "wp_sitemeta", rows, 2, q004NetEmail, "2", "1", "'acme_network_contact'", "")
	q004AssertRow(t, "wp_sitemeta", rows, "3", "1", "'acme_network_color'", "'kcnry-blue'")
	q004AssertRow(t, "wp_sitemeta", rows, fmt.Sprint(len(q004SecretKeys)+6), "2", "'site_name'", "'Kcnry Network Two'")
}

// Q-010.AC-01 (supersedes Q-004.AC-02), edge: with --prefix wp_2_, the
// options of the main site
// (wp_options), of a third site (wp_3_options), and the network's
// sitemeta are tables of another prefix: each loses the row of every
// key of the shared secret list, and keeps its other rows as before:
// kept as they are, and swept (the contact's email no longer in the
// output), as a run on the same dump without the secret rows gives
// them.
func TestQ004AC02PrefixRunRemovesTheSecretRowsOfOptionsAndSitemetaOfAnotherPrefix(t *testing.T) {
	const (
		mainEmail  = "scnry.q4.main@scnry-mail.it"
		thirdEmail = "scnry.q4.third@scnry-mail.it"
	)
	tables := []q004Table{
		{name: "wp_options", create: q004OptionsTable("wp_options"), rows: q004OptionsRows(mainEmail), keyCol: 1},
		{name: "wp_3_options", create: q004OptionsTable("wp_3_options"), rows: q004OptionsRows(thirdEmail), keyCol: 1},
		{name: "wp_sitemeta", create: q004SitemetaTable, rows: q004SitemetaRows(), keyCol: 2},
	}
	got := q004CheckTables(t, tables, "--prefix", "wp_2_")
	last := fmt.Sprint(len(q004SecretKeys) + 4)
	for _, c := range []struct{ name, email string }{{"wp_options", mainEmail}, {"wp_3_options", thirdEmail}} {
		name, rows := c.name, got[c.name]
		if len(rows) != 4 {
			t.Errorf("%s: %d rows in the output, want the 4 rows that are not secrets: %q", name, len(rows), rows)
		}
		q004AssertRow(t, name, rows, "1", "'siteurl'", "'https://kcnry-net.test'", "'on'")
		q004AssertRow(t, name, rows, "2", "'blogname'", "'Kcnry Network'", "'on'")
		q004AssertRow(t, name, rows, last, "'acme_network_option'", "'kcnry plugin value'", "'on'")
		q004AssertSwept(t, name, rows, 1, c.email, "3", "'acme_contact'", "", "'on'")
	}
	sm := got["wp_sitemeta"]
	if len(sm) != 4 {
		t.Errorf("wp_sitemeta: %d rows in the output, want the 4 rows that are not secrets: %q", len(sm), sm)
	}
	q004AssertRow(t, "wp_sitemeta", sm, "1", "1", "'site_name'", "'Kcnry Network'")
	q004AssertSwept(t, "wp_sitemeta", sm, 2, q004NetEmail, "2", "1", "'acme_network_contact'", "")
	q004AssertRow(t, "wp_sitemeta", sm, "3", "1", "'acme_network_color'", "'kcnry-blue'")
	q004AssertRow(t, "wp_sitemeta", sm, fmt.Sprint(len(q004SecretKeys)+6), "2", "'site_name'", "'Kcnry Network Two'")
}
