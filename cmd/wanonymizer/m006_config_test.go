package main

import (
	"bytes"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-01 (risks: a pack misses a column, an original in a report):
// with --config naming the committed file alone, the fixture's custom
// plugin table, the plugin column of wp_users, the plugin keys of
// wp_options and wp_postmeta (a key rule merged into a built-in table,
// with serialized field rules), and a JSON field rule leave no canary
// and no original phone number or IP address in the output, on stderr,
// or in the --report JSON, as a FILE and on stdin; the output matches
// site.want.sql, every serialized value reads whole, and the text and
// JSON reports name the config file and each such table as ruled.
func TestConfigRulesReplaceThePluginCanariesOfTheFixture(t *testing.T) {
	in := readTestdata(t, configFixture)
	want := readTestdata(t, configTemplate)
	for _, v := range configValues {
		if !wholeValue(v).Match(in) {
			t.Fatalf("the fixture does not hold the value %q", v)
		}
	}
	for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
		t.Run(input, func(t *testing.T) {
			cfg := configCopy(t, false)
			r, rep := wooRun(t, in, testutil.Realistic, input, "config rules "+input, "--config", cfg)
			mustExit(t, r, 0)
			for _, out := range []struct {
				what string
				b    []byte
			}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", rep}} {
				assertNoCanary(t, out.what, out.b, ruledCanary, sweptCanary, removedCanary)
				assertNoWords(t, out.what, out.b, configValues)
			}
			testutil.MatchGoldenInput(t, want, r.stdout, testutil.Realistic, input)
			testutil.CheckSerializedValues(t, r.stdout)

			j := decodeReport(t, rep)
			if !slices.Equal(j.ConfigFiles, []string{cfg}) {
				t.Errorf("config_files %q, want the committed file alone %q", j.ConfigFiles, cfg)
			}
			if len(reportLines(r.stderr, cfg)) == 0 {
				t.Errorf("no line of the text report names the config file %s:\n%s", cfg, r.stderr)
			}
			orders, ok := reportTable(j.RuledTables, func(u jsonUsersTable) string { return u.Name }, "wp_acme_orders")
			switch {
			case !ok:
				t.Errorf("ruled_tables does not name wp_acme_orders: %+v", j.RuledTables)
			case orders.Rows != 2:
				t.Errorf("ruled table wp_acme_orders has %d rows, want 2", orders.Rows)
			default:
				for _, c := range []string{"customer_name", "customer_email", "customer_phone", "buyer_ip"} {
					if !slices.Contains(orders.Replaced, c) {
						t.Errorf("ruled table wp_acme_orders: replaced %q does not name %s", orders.Replaced, c)
					}
				}
			}
			if len(reportLines(r.stderr, "ruled table wp_acme_orders")) == 0 {
				t.Errorf("the text report does not name wp_acme_orders as a ruled table:\n%s", r.stderr)
			}
			users, ok := reportTable(j.UsersTables, func(u jsonUsersTable) string { return u.Name }, "wp_users")
			if !ok || !slices.Contains(users.Replaced, "acme_phone") || slices.Contains(users.Swept, "acme_phone") {
				t.Errorf("users table wp_users: want acme_phone replaced by its config rule, not swept: %+v", users)
			}
			for _, k := range []struct {
				name                        string
				rows, kept, rewritten, gone int
			}{
				{"wp_options", 7, 3, 2, 1},
				{"wp_postmeta", 3, 2, 1, 0},
				{"wp_acme_postmeta", 1, 0, 1, 0},
			} {
				kt, ok := reportTable(j.KeyTables, func(k jsonKeyTable) string { return k.Name }, k.name)
				if !ok {
					t.Errorf("key_tables does not name %s: %+v", k.name, j.KeyTables)
					continue
				}
				if kt.Rows != k.rows || kt.RowsKept != k.kept || kt.RowsRewritten != k.rewritten || kt.RowsRemovedByRule != k.gone {
					t.Errorf("table of keys %s: %d rows, %d kept, %d rewritten, %d removed by a rule; want %d, %d, %d, %d",
						k.name, kt.Rows, kt.RowsKept, kt.RowsRewritten, kt.RowsRemovedByRule, k.rows, k.kept, k.rewritten, k.gone)
				}
				for _, named := range kt.KeysWithoutRule {
					if named.Name == "acme_settings" || named.Name == "_acme_contact" {
						t.Errorf("table of keys %s names the config-ruled key %s as a key without a rule", k.name, named.Name)
					}
				}
			}
			for _, tw := range j.TablesWithoutRule {
				if tw.Name == "wp_acme_orders" {
					t.Errorf("tables_without_rule names wp_acme_orders, which the config rules")
				}
			}
		})
	}
}

// M-006.AC-01, D-05: a run without --config reads no config, also when
// the working directory holds a wanonymizer.yaml and its local file: its
// output, text report, and JSON report are byte for byte those of the
// same run in an empty directory.
func TestARunWithoutConfigReadsNoConfigOfTheWorkingDirectory(t *testing.T) {
	in := readTestdata(t, configFixture)
	empty := t.TempDir()
	withConfig := t.TempDir()
	writeFile(t, withConfig, "wanonymizer.yaml", readTestdata(t, configDir+"/wanonymizer.yaml"))
	writeFile(t, withConfig, "wanonymizer.local.yaml", readTestdata(t, configDir+"/wanonymizer.local.yaml"))

	t.Chdir(empty)
	r1, rep1 := wooRun(t, in, testutil.Realistic, testutil.FileInput, "no config")
	mustExit(t, r1, 0)
	t.Chdir(withConfig)
	r2, rep2 := wooRun(t, in, testutil.Realistic, testutil.FileInput, "no config")
	mustExit(t, r2, 0)
	assertSameBytes(t, "stdout in a directory with a wanonymizer.yaml", r1.stdout, r2.stdout)
	assertSameBytes(t, "stderr in a directory with a wanonymizer.yaml", r1.stderr, r2.stderr)
	assertSameBytes(t, "the --report JSON in a directory with a wanonymizer.yaml", rep1, rep2)
}

// M-006.AC-02, D-03: in one run, wp_acme_postmeta, whose name ends in
// core's postmeta and in the config's acme_postmeta, takes the config
// table's rules (a canary under _wp_old_slug, a key that core keeps,
// becomes filler of its length), while wp_postmeta keeps core's rules
// (its _wp_old_slug kept byte for byte), as a FILE and on stdin.
func TestTheLongestSuffixGivesAPluginMetaTableTheConfigRules(t *testing.T) {
	in := readTestdata(t, configFixture)
	for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
		t.Run(input, func(t *testing.T) {
			r, rep := wooRun(t, in, testutil.Realistic, input, "longest suffix "+input, "--config", configCopy(t, false))
			mustExit(t, r, 0)
			acme := keyValues(t, r.stdout, "wp_acme_postmeta", 2, 3)["_wp_old_slug"]
			if len(acme) != len("rcnry-old-slug") || !reFillerText.MatchString(acme) || strings.Contains(strings.ToLower(acme), ruledCanary) {
				t.Errorf("wp_acme_postmeta _wp_old_slug is %q, want filler of 14 bytes by the config table acme_postmeta", acme)
			}
			if core := keyValues(t, r.stdout, "wp_postmeta", 2, 3)["_wp_old_slug"]; core != "kept-old-slug" {
				t.Errorf("wp_postmeta _wp_old_slug is %q, want core's keep: kept-old-slug", core)
			}
			kt, ok := reportTable(decodeReport(t, rep).KeyTables, func(k jsonKeyTable) string { return k.Name }, "wp_acme_postmeta")
			if !ok || kt.RowsRewritten != 1 || kt.RowsKept != 0 {
				t.Errorf("table of keys wp_acme_postmeta: want its one row rewritten by the config rule, got %+v", kt)
			}
		})
	}
}

// M-006.AC-03, D-01: wp_acme_log (keep) comes out byte for byte, its
// email and phone number included; wp_acme_cache (empty) keeps its
// CREATE TABLE and has no rows; wp_acme_queue (sweep) keeps its row with
// its email replaced; with and without --strict. The text and JSON
// reports name each table with its choice, and the --strict output
// matches site.strict.want.sql.
func TestWholeTableChoicesKeepEmptyAndSweepTheirTables(t *testing.T) {
	in := readTestdata(t, configFixture)
	for _, strict := range []bool{false, true} {
		name := "default"
		var extra []string
		if strict {
			name, extra = "strict", []string{"--strict"}
		}
		t.Run(name, func(t *testing.T) {
			args := append([]string{"--config", configCopy(t, false)}, extra...)
			r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, "table choices "+name, args...)
			mustExit(t, r, 0)
			out := r.stdout

			if got, want := insertOf(t, out, "wp_acme_log"), insertOf(t, in, "wp_acme_log"); !bytes.Equal(got, want) {
				t.Errorf("wp_acme_log (keep) changed:\nwant %s\ngot  %s", want, got)
			}
			if got, want := createTableOf(t, out, "wp_acme_cache"), createTableOf(t, in, "wp_acme_cache"); got != want {
				t.Errorf("the CREATE TABLE of wp_acme_cache (empty) changed:\nwant %s\ngot  %s", want, got)
			}
			if rows := rowCells(t, out, "wp_acme_cache"); len(rows) != 0 {
				t.Errorf("wp_acme_cache (empty) has %d rows, want none", len(rows))
			}
			assertNoCanary(t, "stdout", out, removedCanary)
			queue := rowCells(t, out, "wp_acme_queue")
			if len(queue) != 1 || len(queue[0]) != 3 {
				t.Fatalf("wp_acme_queue (sweep) has rows %v, want its one row", queue)
			}
			email, ok := strings.CutSuffix(strings.TrimPrefix(queue[0][2].val, "Mail "), " about job 7")
			if !ok || !strings.HasPrefix(queue[0][2].val, "Mail ") || !reAnyEmail[testutil.Realistic].MatchString(email) {
				t.Errorf("wp_acme_queue (sweep): payload %q, want its email replaced and the rest kept", queue[0][2].val)
			}
			if strict {
				testutil.MatchGoldenInput(t, readTestdata(t, configStrict), out, testutil.Realistic, testutil.FileInput)
			}

			want := map[string]string{"wp_acme_log": "keep", "wp_acme_cache": "empty", "wp_acme_queue": "sweep"}
			if got := tableActions(decodeReport(t, rep)); !maps.Equal(got, want) {
				t.Errorf("table_actions %v, want %v", got, want)
			}
			for table, action := range want {
				if len(reportLines(r.stderr, table, action)) == 0 {
					t.Errorf("no line of the text report names %s with its choice %s:\n%s", table, action, r.stderr)
				}
			}
		})
	}
}

// M-006.AC-04, D-02, D-19: the config's keep on users.user_activation_key,
// a core column that core empties, keeps its value, and its remove on
// options.blogdescription, a core key that core keeps, removes the row;
// the text and JSON reports name both replaced built-in rules by suffix
// and column or key, and the built-in table postmeta that the config
// table acme_postmeta takes (its suffix ends in postmeta), word for word;
// the config tables users, options, and postmeta, of a built-in suffix
// and with no action, merge rule by rule and take no table.
func TestAConfigRuleReplacesTheBuiltInRule(t *testing.T) {
	in := readTestdata(t, configFixture)
	r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, "override", "--config", configCopy(t, false))
	mustExit(t, r, 0)
	users := wooRows(t, r.stdout, "wp_users")
	if len(users) != 2 || users[0][7] != "reset-pending" {
		t.Errorf("wp_users: want user 1's user_activation_key kept as reset-pending by the config, got rows %q", users)
	}
	if _, ok := keyValues(t, r.stdout, "wp_options", 1, 2)["blogdescription"]; ok {
		t.Errorf("wp_options keeps blogdescription, which the config removes")
	}
	j := decodeReport(t, rep)
	want := []jsonConfigOverride{
		{"options", "key blogdescription"},
		{"postmeta", "table, taken by acme_postmeta"},
		{"users", "column user_activation_key"},
	}
	got := slices.Clone(j.ConfigOverrides)
	slices.SortFunc(got, func(a, b jsonConfigOverride) int { return strings.Compare(a.Suffix+" "+a.What, b.Suffix+" "+b.What) })
	if !slices.Equal(got, want) {
		t.Errorf("config_overrides %+v, want %+v", j.ConfigOverrides, want)
	}
	for _, o := range want {
		if len(reportLines(r.stderr, o.Suffix, o.What)) == 0 {
			t.Errorf("no line of the text report names the replaced rule %s %s:\n%s", o.Suffix, o.What, r.stderr)
		}
	}
	if u, ok := reportTable(j.UsersTables, func(u jsonUsersTable) string { return u.Name }, "wp_users"); !ok ||
		!slices.Contains(u.Kept, "user_activation_key") || slices.Contains(u.Emptied, "user_activation_key") {
		t.Errorf("users table wp_users: want user_activation_key kept, not emptied: %+v", u)
	}
}

// assertTakenTable checks that the JSON report's config_overrides is
// want alone, and that a line of the text report names it by its suffix
// and what (D-19).
func assertTakenTable(t *testing.T, stderr []byte, j jsonReport, want jsonConfigOverride) {
	t.Helper()
	if !slices.Equal(j.ConfigOverrides, []jsonConfigOverride{want}) {
		t.Errorf("config_overrides %+v, want %+v alone", j.ConfigOverrides, want)
	}
	if len(reportLines(stderr, want.Suffix, want.What)) == 0 {
		t.Errorf("no line of the text report names the built-in table taken, %s %s:\n%s", want.Suffix, want.What, stderr)
	}
}

// M-006.AC-03, D-01, D-19: a whole-table choice on a built-in table loads
// and applies, with and without --strict, and takes the built-in table
// whole: keep on the suffix users, and on the suffix wp_users, which ends
// in users, gives wp_users byte for byte; empty on the WooCommerce suffix
// actionscheduler_logs keeps the CREATE TABLE of wp_actionscheduler_logs
// with no rows. The text and JSON reports name the dump table with its
// choice and list the built-in table taken, by its suffix and the config
// suffix that takes it ("table, taken by <config suffix>").
func TestAWholeTableChoiceTakesABuiltInTable(t *testing.T) {
	for _, c := range []struct {
		name, fixture, config, table, action string
		taken                                jsonConfigOverride
	}{
		{"keep on users", configFixture, "  - suffix: users\n    action: keep\n",
			"wp_users", "keep", jsonConfigOverride{"users", "table, taken by users"}},
		{"keep on wp_users", configFixture, "  - suffix: wp_users\n    action: keep\n",
			"wp_users", "keep", jsonConfigOverride{"users", "table, taken by wp_users"}},
		{"empty on actionscheduler_logs", wooFixture + ".sql", "  - suffix: actionscheduler_logs\n    action: empty\n",
			"wp_actionscheduler_logs", "empty", jsonConfigOverride{"actionscheduler_logs", "table, taken by actionscheduler_logs"}},
	} {
		for _, strict := range []bool{false, true} {
			name := c.name
			var extra []string
			if strict {
				name, extra = c.name+" --strict", []string{"--strict"}
			}
			t.Run(name, func(t *testing.T) {
				in := readTestdata(t, c.fixture)
				cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte("format: 1\ntables:\n"+c.config))
				r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, "take "+name, append([]string{"--config", cfg}, extra...)...)
				mustExit(t, r, 0)
				switch c.action {
				case "keep":
					if got, want := insertOf(t, r.stdout, c.table), insertOf(t, in, c.table); !bytes.Equal(got, want) {
						t.Errorf("%s (keep) changed:\nwant %s\ngot  %s", c.table, want, got)
					}
				case "empty":
					if got, want := createTableOf(t, r.stdout, c.table), createTableOf(t, in, c.table); got != want {
						t.Errorf("the CREATE TABLE of %s (empty) changed:\nwant %s\ngot  %s", c.table, want, got)
					}
					if rows := rowCells(t, r.stdout, c.table); len(rows) != 0 {
						t.Errorf("%s (empty) has %d rows, want none", c.table, len(rows))
					}
				}
				j := decodeReport(t, rep)
				if got, want := tableActions(j), map[string]string{c.table: c.action}; !maps.Equal(got, want) {
					t.Errorf("table_actions %v, want %v", got, want)
				}
				if len(reportLines(r.stderr, "table "+c.table, c.action)) == 0 {
					t.Errorf("no line of the text report names %s with its choice %s:\n%s", c.table, c.action, r.stderr)
				}
				assertTakenTable(t, r.stderr, j, c.taken)
			})
		}
	}

	t.Run("keep on users with a column rule fails to load", func(t *testing.T) {
		dir := t.TempDir()
		cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\ntables:\n  - suffix: users\n    action: keep\n    columns:\n      user_login: keep\n"))
		writeFile(t, dir, "wanonymizer.local.yaml", []byte(plantedLocal))
		configLoadFails(t, cfg, cfg, anyLine, 0)
	})
}

// M-006.AC-04, D-03, D-19: a config table whose suffix ends in a built-in
// suffix takes the dump tables that it fits whole: with the config table
// wp_users ruling only acme_phone, wp_users gets its phone rule
// (acme_phone replaced by a phone number of its length) and none of
// core's users rules (user_activation_key, which core empties, stays
// reset-pending), and the text and JSON reports list the built-in table
// users as taken by wp_users, as the one replaced built-in rule.
func TestAConfigSuffixThatEndsInABuiltInSuffixTakesItsTable(t *testing.T) {
	in := readTestdata(t, configFixture)
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml",
		[]byte("format: 1\ntables:\n  - suffix: wp_users\n    match: [acme_phone]\n    columns:\n      acme_phone: phone\n"))
	r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, "take wp_users", "--config", cfg)
	mustExit(t, r, 0)
	users := wooRows(t, r.stdout, "wp_users")
	if len(users) != 2 || len(users[0]) != 11 {
		t.Fatalf("wp_users has rows %q, want 2 of 11 values", users)
	}
	if phone := users[0][10]; phone == "+1 202-555-0131" || len(phone) != len("+1 202-555-0131") {
		t.Errorf("wp_users 1 acme_phone %q: want the config phone rule's replacement of +1 202-555-0131", phone)
	}
	if key := users[0][7]; key != "reset-pending" {
		t.Errorf("wp_users 1 user_activation_key %q: want reset-pending, as core's empty does not apply to a table that the config takes", key)
	}
	assertTakenTable(t, r.stderr, decodeReport(t, rep), jsonConfigOverride{"users", "table, taken by wp_users"})
}
