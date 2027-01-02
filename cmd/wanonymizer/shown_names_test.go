package main_test

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A plugin can put an email, an address, or a hash of one into the name of an
// option or key. Names that then look the same count as one.
//
// M-004.AC-07
func TestPartOfANameThatCanBePersonalIsShownAsAStar(t *testing.T) {
	cases := []struct {
		names []string
		shown string
		count string
	}{
		{[]string{"bozena@post.test", "acme_bozena@post.test_seen", "acme bozena", "acme_božena", "acme\x1b[2J", "acme\n(1)"}, "*", "6 rows"},
		{[]string{"acme_cache_9f86d081884c7d659a2feaa0c55ad015", "acme_cache_57cf3e05d1f6931f4c16f910aeab601d"}, "acme_cache_*", "2 rows"},
		{[]string{"acme_seen_10.0.0.7_at", "acme_seen_203.0.113.61_at"}, "acme_seen_*_at", "2 rows"},
		{[]string{"acme_visit_2001:db8:4a:9::17"}, "acme_visit_*", "1 row"},
		{[]string{"acme_call_420.555.0142"}, "acme_call_*", "1 row"},
		{[]string{"acme_order_20261231"}, "acme_order_*", "1 row"},
		{[]string{"acme_key_5D41402ABC_x"}, "acme_key_*_x", "1 row"},
		{[]string{"acme_123456"}, "acme_*", "1 row"},
		// Names without such a part.
		{[]string{"acme_12345"}, "acme_12345", "1 row"},
		{[]string{"acme_v10.4.12"}, "acme_v10.4.12", "1 row"},
		{[]string{"acme_facade"}, "acme_facade", "1 row"},
		{[]string{`Acme-a/b\c:d.e`}, `Acme-a/b\c:d.e`, "1 row"},
	}
	var rows, options []rowOf
	var wantKeys, wantOptions strings.Builder
	for _, c := range cases {
		for _, name := range c.names {
			rows = append(rows, meta(name, "a made-up value"))
			options = append(options, option(name, "a made-up value"))
		}
		wantKeys.WriteString("not changed, no rule: usermeta key " + c.shown + " (" + c.count + ")\n")
		wantOptions.WriteString("not changed, no rule: option " + c.shown)
		if len(c.names) > 1 {
			wantOptions.WriteString(" (" + c.count + ")")
		}
		wantOptions.WriteString("\n")
	}
	dump := withUsers(createCore("usermeta", "wp_usermeta"), insertCore("usermeta", "wp_usermeta", rows...),
		createCore("options", "wp_options"), insertCore("options", "wp_options", options...))

	_, printed, text := anonymizeWithReport(t, dump)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+
		"kept by its rules: wp_usermeta ("+number(len(rows), "row")+")\n"+
		"kept by its rules: wp_options ("+number(len(rows), "row")+")\n"+
		wantOptions.String()+wantKeys.String()+endWarning+
		"check: 12 options, 12 keys\n")
	checkText(t, textOf(t, readReport(t, text), dump), printed)
}

// The text and the report hold no value that the run changes or removes, and
// none of an unknown column, option, or key. A short value can also be a part
// of a normal word.
//
// M-004.AC-07
func TestTextAndReportHoldNoValueOfTheDump(t *testing.T) {
	for _, f := range fixtures {
		t.Run(f.name(), func(t *testing.T) {
			t.Parallel()
			dump := readDump(t, f.path)
			values := map[string]string{} // the place of each value
			for _, table := range tablesIn(t, dump) {
				core := coreTableOf(table.columns)
				for _, row := range table.rows {
					for column, c := range row {
						if core != nil && slices.Contains(core.columns, column) && core.changeOf(t, row, column) == stays {
							isValue := core.key != "" && column == core.value
							if !isValue || !core.removes(t, row) && !plugin.MatchString(row[core.key].value(t)) {
								continue // an ID, a date, a name, or a text that the spec keeps
							}
						}
						if column == "meta_key" {
							continue // the tables of a network have names that wp_options has too
						}
						if value := c.value(t); len(value) >= 6 {
							values[value] = table.name + "." + column
						}
					}
				}
			}
			if strings.HasPrefix(f.path, coreSite) {
				build, _, _ := strings.Cut(f.name(), "-")
				for name, value := range plantedValues(t, build) {
					values[value] = name
				}
			}
			if len(values) < 10 {
				t.Fatalf("the reader of the test finds %d values, want more", len(values))
			}

			_, printed, report := anonymizeWithReport(t, dump)

			checkHidesUsers(t, dump, printed)
			for value, place := range values {
				// In JSON, a quote and a line break have an escape.
				escaped, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(printed, value) {
					t.Errorf("the printed text holds the value of %s", place)
				}
				if strings.Contains(report, value) || strings.Contains(report, string(escaped[1:len(escaped)-1])) {
					t.Errorf("the report holds the value of %s", place)
				}
			}
		})
	}
}

// The names of unknown options and keys in the old dumps and the core site.
var plugin = regexp.MustCompile("^(acme|contact|akismet|sales)_")

// A plantedValue is an entry of planted.json or secrets-<build>.json.
type plantedValue struct {
	Name, Value, Kind, Open string
	Places                  []struct {
		Table, Column string
		Where         map[string]string
	}
}

// readPlanted reads the lists of planted values of a build of the core site.
func readPlanted(t *testing.T, build string) []plantedValue {
	t.Helper()
	var values []plantedValue
	for _, name := range []string{"planted.json", "secrets-" + build + ".json"} {
		var list struct{ Values []plantedValue }
		if err := json.Unmarshal([]byte(readDump(t, filepath.Join(coreSite, name))), &list); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(list.Values) == 0 {
			t.Fatalf("%s holds no value", name)
		}
		values = append(values, list.Values...)
	}
	return values
}

// plantedValues returns the values that no other text of the site holds, by
// their name.
func plantedValues(t *testing.T, build string) map[string]string {
	t.Helper()
	values := map[string]string{}
	for _, v := range readPlanted(t, build) {
		if v.Kind == "unique" {
			values[v.Name] = v.Value
		}
	}
	return values
}

// The error names the line and the reason. Each of these dumps has a value
// next to the place where the run stops.
//
// M-004.AC-07
func TestErrorOfAStoppedRunHoldsNoValueOfTheDump(t *testing.T) {
	const name, mail = "Svatava Dvorska", "svatava@post.test"
	start := strings.TrimSuffix(smallDump, dumpEnd)
	dumps := map[string]string{
		"row without its key": start + createCore("usermeta", "wp_usermeta") +
			"INSERT INTO `wp_usermeta` (`user_id`, `meta_value`) VALUES (1,'" + name + "');\n",
		"column without room": start + strings.Replace(createCore("comments", "wp_comments"), "`comment_author_email` varchar(100)", "`comment_author_email` varchar(8)", 1) +
			insertCore("comments", "wp_comments", rowOf{"comment_author": name, "comment_author_email": mail}),
		"row with too few values": start + createCore("options", "wp_options") +
			"INSERT INTO `wp_options` VALUES (1,'" + mail + "','" + name + "');\n",
		"unknown call in a row": start + createCore("options", "wp_options") +
			"INSERT INTO `wp_options` VALUES (1,'" + mail + "',CONCAT('" + name + "',''),'on');\n",
		"cut inside a serialized value": start + createCore("options", "wp_options") +
			"INSERT INTO `wp_options` VALUES (1,'widget_rss','a:1:{s:3:\"url\";s:17:\"" + mail,
	}
	for reason, dump := range dumps {
		t.Run(reason, func(t *testing.T) {
			folder := newFolder(t, map[string]string{"dump.sql": dump})

			r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql", "--report", "report.json")

			if r.code != 1 || r.stdout != "" || strings.Count(r.stderr, "\n") != 1 || !strings.HasPrefix(r.stderr, "wanonymizer: dump.sql: line ") {
				t.Errorf("result = %+v, want the exit code 1 and one line that names the line of the dump", r)
			}
			for _, word := range []string{"Svatava", "Dvorska", "svatava", "post.test", "CONCAT", "widget_rss"} {
				if strings.Contains(r.stderr, word) {
					t.Errorf("the error holds the word %s of the dump: %s", word, r.stderr)
				}
			}
			checkFiles(t, folder, map[string]string{"dump.sql": dump})
		})
	}
}
