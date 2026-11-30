package main

import (
	"bytes"
	"cmp"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The columns of the core tables (WordPress 7.1 schema.php), by class
// as the report lists them (M-003 Scope).
var (
	commentsReplaced = []string{"comment_author", "comment_author_email", "comment_author_url", "comment_author_IP", "comment_content"}
	commentsEmptied  = []string{"comment_agent"}
	commentsKept     = []string{"comment_ID", "comment_post_ID", "comment_date", "comment_date_gmt", "comment_karma",
		"comment_approved", "comment_type", "comment_parent", "user_id"}
	linksKept = []string{"link_id", "link_url", "link_name", "link_image", "link_target", "link_description", "link_visible",
		"link_owner", "link_rating", "link_updated", "link_rel", "link_rss"}
	// postsKept are the columns of posts that keep their bytes in every
	// row; post_title, post_content, and post_password change in
	// privacy requests (D-10), so their class is not pinned beyond
	// post_password being replaced.
	postsKept = []string{"ID", "post_author", "post_date", "post_date_gmt", "post_excerpt", "post_status", "comment_status",
		"ping_status", "post_name", "to_ping", "pinged", "post_modified", "post_modified_gmt", "post_content_filtered",
		"post_parent", "guid", "menu_order", "post_type", "post_mime_type", "comment_count"}
	postsAll = append([]string{"post_content", "post_title", "post_password"}, postsKept...)
)

// ruledWant is what the report must say of a ruled table that is not a
// users table and has no keys.
type ruledWant struct {
	rows                                int
	replaced, emptied, kept, notChecked []string
	// all, when set, are the table's columns: the four classes hold
	// each exactly once, and replaced, emptied, and kept are only
	// checked to hold their lists.
	all []string
}

func commentsWant(rows int) ruledWant {
	return ruledWant{rows: rows, replaced: commentsReplaced, emptied: commentsEmptied, kept: commentsKept, notChecked: []string{}}
}

func keptWant(rows int, cols ...string) ruledWant {
	return ruledWant{rows: rows, replaced: []string{}, emptied: []string{}, kept: cols, notChecked: []string{}}
}

// keyWant is what the report must say of a table of keys.
type keyWant struct {
	rows, kept, rewritten, byRule, withoutRule int
	names                                      map[string]int // keys_without_rule
	otherKeys, otherRows                       int
}

// coreReportWant is the report of one run on a core fixture.
type coreReportWant struct {
	users       []usersTable
	ruled       map[string]ruledWant
	keys        map[string]keyWant
	unreadable  []jsonUnreadable
	withoutRule []tableWithoutRule
}

var coreReports = map[string]coreReportWant{
	"wp-single-7.1": {
		users: []usersTable{{name: "hand_users", rows: 2}, {name: "wp_users", rows: 3}},
		ruled: map[string]ruledWant{
			"hand_comments": commentsWant(2),
			"wp_comments":   commentsWant(7),
			"wp_links": {rows: 2, replaced: []string{}, emptied: []string{"link_notes"}, kept: linksKept,
				notChecked: []string{"acme_rating"}},
			"wp_posts":              {rows: 20, replaced: []string{"post_password"}, kept: postsKept, notChecked: []string{}, all: postsAll},
			"wp_term_relationships": keptWant(2, "object_id", "term_taxonomy_id", "term_order"),
			"wp_term_taxonomy":      keptWant(2, "term_taxonomy_id", "term_id", "taxonomy", "description", "parent", "count"),
			"wp_terms":              keptWant(2, "term_id", "name", "slug", "term_group"),
		},
		keys: map[string]keyWant{
			"hand_usermeta":  {rows: 7, kept: 2, rewritten: 4, byRule: 1, names: map[string]int{}},
			"wp_commentmeta": {rows: 5, kept: 3, withoutRule: 2, names: map[string]int{"akismet_result": 1, "akismet_history": 1}},
			"wp_options": {rows: 163, kept: 132, rewritten: 5, byRule: 23, withoutRule: 3,
				names: map[string]int{"acme_plugin_settings": 1, "widget": 1, "acme_license_key": 1}},
			"wp_postmeta": {rows: 58, kept: 45, rewritten: 7, byRule: 5, withoutRule: 1, names: map[string]int{"acme_custom_field": 1}},
			"wp_termmeta": {rows: 2, withoutRule: 2, names: map[string]int{"acme_term_color": 1, "acme_term_owner": 1}},
			"wp_usermeta": {rows: 58, kept: 37, rewritten: 15, byRule: 4, withoutRule: 2,
				names: map[string]int{"acme_last_login": 1, "acme_profile": 1}},
		},
		unreadable:  []jsonUnreadable{{Table: "wp_postmeta", Key: "_wp_attachment_metadata", Values: 3}},
		withoutRule: []tableWithoutRule{{name: "wp_acme_orders", rowsRemoved: 2}},
	},
	"wp-multisite-7.1": {
		users: []usersTable{{name: "wp_users", rows: 4, multisite: true}},
		ruled: map[string]ruledWant{
			"wp_2_comments":           commentsWant(2),
			"wp_2_links":              {rows: 1, replaced: []string{}, emptied: []string{"link_notes"}, kept: linksKept, notChecked: []string{}},
			"wp_2_posts":              {rows: 3, replaced: []string{"post_password"}, kept: postsKept, notChecked: []string{}, all: postsAll},
			"wp_2_term_relationships": keptWant(1, "object_id", "term_taxonomy_id", "term_order"),
			"wp_2_term_taxonomy":      keptWant(1, "term_taxonomy_id", "term_id", "taxonomy", "description", "parent", "count"),
			"wp_2_terms":              keptWant(1, "term_id", "name", "slug", "term_group"),
			"wp_blogs": keptWant(2, "blog_id", "site_id", "domain", "path", "registered", "last_updated", "public",
				"archived", "mature", "spam", "deleted", "lang_id"),
			"wp_site": keptWant(1, "id", "domain", "path"),
			"wp_signups": {rows: 2, replaced: []string{"user_login", "user_email"}, emptied: []string{"activation_key"},
				kept:       []string{"signup_id", "domain", "path", "title", "registered", "activated", "active", "meta"},
				notChecked: []string{}},
			"wp_registration_log": {rows: 1, replaced: []string{"email", "IP"}, emptied: []string{},
				kept: []string{"ID", "blog_id", "date_registered"}, notChecked: []string{}},
		},
		keys: map[string]keyWant{
			"wp_2_commentmeta": {rows: 2, kept: 1, withoutRule: 1, names: map[string]int{"akismet_result": 1}},
			"wp_2_options": {rows: 11, kept: 4, rewritten: 2, byRule: 4, withoutRule: 1,
				names: map[string]int{"acme_site_two_setting": 1}},
			"wp_2_postmeta": {rows: 3, kept: 1, rewritten: 1, byRule: 1, names: map[string]int{}},
			"wp_2_termmeta": {rows: 1, withoutRule: 1, names: map[string]int{"acme_term_color": 1}},
			"wp_blogmeta":   {rows: 2, withoutRule: 2, names: map[string]int{"acme_blog_owner": 1, "acme_blog_flag": 1}},
			"wp_options": {rows: 7, kept: 4, rewritten: 1, byRule: 1, withoutRule: 1,
				names: map[string]int{"acme_network_option": 1}},
			"wp_sitemeta": {rows: 49, kept: 38, rewritten: 6, byRule: 4, withoutRule: 1,
				names: map[string]int{"acme_network_license": 1}},
			"wp_usermeta": {rows: 15, kept: 9, rewritten: 4, byRule: 1, withoutRule: 1,
				names: map[string]int{"acme_dana_pref": 1}},
		},
		unreadable:  []jsonUnreadable{{Table: "wp_2_postmeta", Key: "_wp_attachment_metadata", Values: 1}},
		withoutRule: []tableWithoutRule{},
	},
}

// coreReportRun runs a core fixture with --report and returns the run,
// the report file, and its decoded JSON.
func coreReportRun(t *testing.T, fx coreFixture, input string) (result, []byte, jsonReport) {
	t.Helper()
	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := coreRun(t, fx, testutil.Realistic, input, "core report "+fx.name, "--report", reportFile)
	mustExit(t, r, 0)
	data := readFile(t, reportFile)
	return r, data, decodeReport(t, data)
}

// M-003.AC-07: on each core fixture, the --report JSON lists each users
// table, each ruled table with its rows and its replaced, emptied, kept,
// and not-checked columns, each table of keys with the rows kept,
// rewritten, removed by D-08, and removed without a rule and the key
// names of D-12, the unreadable values of D-05 by table and key, and
// the tables without a rule; the text report on stderr names the same
// tables, counts, keys, and not-checked lines; neither holds a value of
// the dump.
func TestAnonymizeReportsEachCoreTableItsKeysAndItsUnreadableValues(t *testing.T) {
	for _, fx := range coreFixtures {
		for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
			t.Run(fx.name+"/"+input, func(t *testing.T) {
				want := coreReports[fx.name]
				in := readTestdata(t, fx.name+".sql")
				r, data, rep := coreReportRun(t, fx, input)
				for what, b := range map[string][]byte{"stderr": r.stderr, "the --report file": data} {
					assertNoCanary(t, what, b, ruledCanary, keptCanary, removedCanary)
					assertNoValue(t, what, b, fx.ips)
					assertNoValue(t, what, b, dateValues(in))
				}
				checkCoreJSON(t, rep, want)
				checkCoreText(t, string(r.stderr), rep, want)
			})
		}
	}
}

func checkCoreJSON(t *testing.T, rep jsonReport, want coreReportWant) {
	t.Helper()
	checkJSONReport(t, rep, reportCase{style: testutil.Realistic, users: want.users, withoutRule: want.withoutRule}, rep.Version)

	if len(rep.RuledTables) != len(want.ruled) {
		t.Errorf("ruled_tables lists %d tables, want %d", len(rep.RuledTables), len(want.ruled))
	}
	for name, w := range want.ruled {
		i := slices.IndexFunc(rep.RuledTables, func(r jsonUsersTable) bool { return r.Name == name })
		if i < 0 {
			t.Errorf("ruled_tables does not list %s", name)
			continue
		}
		got := rep.RuledTables[i]
		if got.Rows != w.rows {
			t.Errorf("%s: rows = %d, want %d", name, got.Rows, w.rows)
		}
		if w.all != nil {
			all := slices.Concat(got.Replaced, got.Emptied, got.Kept, got.NotChecked)
			if !sameSet(all, w.all) {
				t.Errorf("%s: the column classes hold %q, want each of %q once", name, all, w.all)
			}
			for _, c := range [][2][]string{{got.Replaced, w.replaced}, {got.Kept, w.kept}} {
				for _, col := range c[1] {
					if !slices.Contains(c[0], col) {
						t.Errorf("%s: %q is not in its class %q", name, col, c[0])
					}
				}
			}
			if !sameSet(got.NotChecked, w.notChecked) {
				t.Errorf("%s: not_checked = %q, want %q", name, got.NotChecked, w.notChecked)
			}
			continue
		}
		for _, c := range []struct {
			key       string
			got, want []string
		}{
			{"replaced", got.Replaced, w.replaced},
			{"emptied", got.Emptied, w.emptied},
			{"kept", got.Kept, w.kept},
			{"not_checked", got.NotChecked, w.notChecked},
		} {
			if !sameSet(c.got, c.want) {
				t.Errorf("%s: %s = %q, want %q", name, c.key, c.got, c.want)
			}
		}
	}

	if len(rep.KeyTables) != len(want.keys) {
		t.Errorf("key_tables lists %d tables, want %d", len(rep.KeyTables), len(want.keys))
	}
	for name, w := range want.keys {
		i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == name })
		if i < 0 {
			t.Errorf("key_tables does not list %s", name)
			continue
		}
		got := rep.KeyTables[i]
		gotCounts := [7]int{got.Rows, got.RowsKept, got.RowsRewritten, got.RowsRemovedByRule, got.RowsRemovedWithoutRule,
			got.OtherKeysWithoutRule.Keys, got.OtherKeysWithoutRule.Rows}
		wantCounts := [7]int{w.rows, w.kept, w.rewritten, w.byRule, w.withoutRule, w.otherKeys, w.otherRows}
		if gotCounts != wantCounts {
			t.Errorf("%s: rows, kept, rewritten, removed by rule, removed without rule, other keys, other rows = %v, want %v",
				name, gotCounts, wantCounts)
		}
		names := map[string]int{}
		for _, k := range got.KeysWithoutRule {
			names[k.Name] += k.Rows
		}
		if len(got.KeysWithoutRule) != len(w.names) || fmt.Sprint(names) != fmt.Sprint(w.names) {
			t.Errorf("%s: keys_without_rule = %+v, want %v", name, got.KeysWithoutRule, w.names)
		}
	}

	if !sameUnreadable(rep.UnreadableValues, want.unreadable) {
		t.Errorf("unreadable_values = %+v, want %+v", rep.UnreadableValues, want.unreadable)
	}
}

func sameUnreadable(a, b []jsonUnreadable) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range b {
		if !slices.Contains(a, x) {
			return false
		}
	}
	return true
}

// checkCoreText checks the text report with only the words that AC-07
// names. A table's block is the first line that names it and the
// indented lines under it. The block of each ruled table holds its rows
// on that line, and a line per column class, the class's name and a
// colon before the columns, which are the JSON's; the block of each
// table of keys holds its rows, the rows kept, rewritten, removed by a
// rule, and removed without a rule, each count before its class's words,
// and each key without a rule on a line that says "without a rule". Each
// unreadable table and key is on one line with its count; each
// not_checked line of the JSON is in the text.
func checkCoreText(t *testing.T, stderr string, rep jsonReport, want coreReportWant) {
	t.Helper()
	lines := strings.Split(stderr, "\n")
	block := func(name string) []string {
		re := word(name)
		for i, l := range lines {
			if !re.MatchString(l) {
				continue
			}
			j := i + 1
			for j < len(lines) && strings.HasPrefix(lines[j], " ") {
				j++
			}
			return lines[i:j]
		}
		t.Errorf("the text report does not name %s; stderr:\n%s", name, stderr)
		return nil
	}
	for name, w := range want.ruled {
		b := block(name)
		if b == nil {
			continue
		}
		if !word(strconv.Itoa(w.rows)).MatchString(b[0]) {
			t.Errorf("the text report line %q does not hold the %d rows of %s", b[0], w.rows, name)
		}
		i := slices.IndexFunc(rep.RuledTables, func(r jsonUsersTable) bool { return r.Name == name })
		if i < 0 {
			continue // reported by checkCoreJSON
		}
		got := rep.RuledTables[i]
		all := slices.Concat(got.Replaced, got.Emptied, got.Kept, got.NotChecked)
		for _, c := range []struct {
			class string
			cols  []string
		}{
			{"replaced", got.Replaced},
			{"emptied", got.Emptied},
			{"kept", got.Kept},
			{"not checked", got.NotChecked},
		} {
			var items []string
			found := 0
			for _, l := range b[1:] {
				rest, ok := strings.CutPrefix(strings.TrimSpace(l), c.class+":")
				if !ok {
					continue
				}
				found++
				for _, it := range strings.Split(rest, ",") {
					if it = strings.TrimSpace(it); it != "" {
						items = append(items, it)
					}
				}
			}
			switch {
			case found != 1:
				t.Errorf("the text report block of %s has %d lines of the %s columns, want 1:\n%s",
					name, found, c.class, strings.Join(b, "\n"))
			case len(c.cols) == 0 && slices.ContainsFunc(items, func(it string) bool { return slices.Contains(all, it) }):
				t.Errorf("%s: the text report lists %q as %s, want no column", name, items, c.class)
			case len(c.cols) > 0 && !sameSet(items, c.cols):
				t.Errorf("%s: the text report lists %q as %s, want %q", name, items, c.class, c.cols)
			}
		}
	}
	for name, w := range want.keys {
		b := block(name)
		if b == nil {
			continue
		}
		for _, c := range []struct {
			n     int
			class string
		}{
			{w.rows, ""},
			{w.kept, "kept"},
			{w.rewritten, "rewritten"},
			{w.byRule, "removed by"},
			{w.withoutRule, "removed without a rule"},
		} {
			if !countOf(c.n, c.class).MatchString(b[0]) {
				t.Errorf("the text report line %q does not hold %d %s of %s", b[0], c.n, cmp.Or(c.class, "rows"), name)
			}
		}
		for key := range w.names {
			found := false
			for _, l := range b {
				found = found || strings.Contains(l, "without a rule") && word(key).MatchString(l)
			}
			if !found {
				t.Errorf("no line of the text report block of %s names the key without a rule %q:\n%s",
					name, key, strings.Join(b, "\n"))
			}
		}
	}
	for _, u := range want.unreadable {
		found := false
		for _, l := range lines {
			found = found || word(u.Table).MatchString(l) && strings.Contains(l, u.Key) &&
				word(strconv.Itoa(u.Values)).MatchString(l)
		}
		if !found {
			t.Errorf("no line of the text report names %s, %s, and its %d unreadable values; stderr:\n%s",
				u.Table, u.Key, u.Values, stderr)
		}
	}
	for _, line := range rep.NotChecked {
		if !strings.Contains(stderr, line) {
			t.Errorf("the text report does not hold the not_checked line %q", line)
		}
	}
}

// countOf matches the count n as a number, followed by the words of its
// class or after them and a colon; with no class, n as a number.
func countOf(n int, class string) *regexp.Regexp {
	num := strconv.Itoa(n)
	if class == "" {
		return word(num)
	}
	c := regexp.QuoteMeta(class)
	return regexp.MustCompile(`(^|[^0-9])` + num + ` ` + c + `\b|\b` + c + `: ` + num + `([^0-9]|$)`)
}

// M-003.AC-07 (D-02, D-03, D-04, D-09): the not-checked lines say that
// post content, titles, excerpts, widgets, and cron arguments were kept,
// give the wp search-replace hint for the kept domain and the wp user
// update step for a password, and, on stdin only, add one line on the
// names that do not match the users.
func TestAnonymizeReportSaysWhatTheCorePackKeepsAndHowToLogIn(t *testing.T) {
	fx := coreFixtures[0]
	_, _, file := coreReportRun(t, fx, testutil.FileInput)
	_, _, stdin := coreReportRun(t, fx, testutil.StdinInput)

	text := strings.ToLower(strings.Join(file.NotChecked, "\n"))
	for _, s := range []string{"content", "title", "excerpt", "widget", "cron", "wp search-replace", "wp user update"} {
		if !strings.Contains(text, s) {
			t.Errorf("no not_checked line names %q: %q", s, file.NotChecked)
		}
	}
	for _, line := range file.NotChecked {
		if !slices.Contains(stdin.NotChecked, line) {
			t.Errorf("the stdin run lacks the not_checked line %q of the FILE run", line)
		}
	}
	var extra []string
	for _, line := range stdin.NotChecked {
		if !slices.Contains(file.NotChecked, line) {
			extra = append(extra, line)
		}
	}
	if len(extra) != 1 || len(stdin.NotChecked) != len(file.NotChecked)+1 {
		t.Fatalf("the stdin run has %d not_checked lines, want the FILE run's %d and one on the names of D-09:\nfile  %q\nstdin %q",
			len(stdin.NotChecked), len(file.NotChecked), file.NotChecked, stdin.NotChecked)
	}
	// The words of AC-07: profile and comment names do not match the
	// users.
	line := strings.ToLower(extra[0])
	for _, s := range []string{"names", "comment", "not match", "users"} {
		if !strings.Contains(line, s) {
			t.Errorf("the stdin not_checked line does not say %q: %q", s, extra[0])
		}
	}
}

// M-003.AC-07 (D-12): the keys without a rule are named only when the
// name is safe, with each run of 6 or more digits or hex digits as *,
// so names group, and a run of 5 as it is; a name with an @ or another
// character is counted as another key. The JSON lists every name; the
// text shows the 50 with the most rows and how many more. No raw name
// part reaches a report.
func TestAnonymizeReportNamesKeysWithoutARuleOnlyWhenTheNameIsSafe(t *testing.T) {
	const usermeta = "CREATE TABLE `wp_usermeta` (\n" +
		"  `umeta_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `user_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
		"  `meta_key` varchar(255) DEFAULT NULL,\n" +
		"  `meta_value` longtext,\n" +
		"  PRIMARY KEY (`umeta_id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	var rows []string
	id := 0
	add := func(key string, n int) {
		for range n {
			id++
			rows = append(rows, fmt.Sprintf("(%d,%d,'%s','xcnry-value-%d')", id, id%3+1, key, id))
		}
	}
	add("rich_editing", 1)
	wantNames := map[string]int{}
	for i := 1; i <= 50; i++ {
		k := fmt.Sprintf("acme_top_%02d", i)
		add(k, 3)
		wantNames[k] = 3
	}
	for i := 1; i <= 17; i++ {
		k := fmt.Sprintf("acme_low_%02d", i)
		add(k, 1)
		wantNames[k] = 1
	}
	add("_transient_feed_9f86d081884c", 1)
	add("_transient_feed_0123456789ab", 1)
	wantNames["_transient_feed_*"] = 2
	add("cache_1234567", 1)
	// The boundary of D-12: a run of 6 digits or hex digits shows as *,
	// a run of 5 as it is.
	add("cache_123456", 1)
	wantNames["cache_*"] = 2
	add("cache_12345", 1)
	wantNames["cache_12345"] = 1
	add("etag_abcdef", 1)
	wantNames["etag_*"] = 1
	add("etag_abcde", 1)
	wantNames["etag_abcde"] = 1
	add("wpf_user_jane@example.org", 1)
	add("acme key/1", 1)
	in := stopHeader + usermeta + "INSERT INTO `wp_usermeta` VALUES " + strings.Join(rows, ",") + ";\n"
	raw := []string{"9f86d081884c", "0123456789ab", "123456", "abcdef", "jane@example.org", "acme key/1"}

	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runCLI(t, []string{"anonymize", "--report", reportFile}, bytes.NewReader([]byte(in)), testutil.SeededReader("key names"))
	mustExit(t, r, 0)
	data := readFile(t, reportFile)
	for what, b := range map[string][]byte{"stderr": r.stderr, "the --report file": data} {
		assertNoCanary(t, what, b, removedCanary)
		assertNoValue(t, what, b, raw)
	}
	rep := decodeReport(t, data)
	i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == "wp_usermeta" })
	if i < 0 {
		t.Fatalf("key_tables does not list wp_usermeta: %+v", rep.KeyTables)
	}
	got := rep.KeyTables[i]
	names := map[string]int{}
	for _, k := range got.KeysWithoutRule {
		names[k.Name] += k.Rows
	}
	if len(got.KeysWithoutRule) != len(wantNames) || fmt.Sprint(names) != fmt.Sprint(wantNames) {
		t.Errorf("keys_without_rule = %v (%d entries), want %v", names, len(got.KeysWithoutRule), wantNames)
	}
	if got.OtherKeysWithoutRule != (jsonOtherKeyRows{Keys: 2, Rows: 2}) {
		t.Errorf("other_keys_without_rule = %+v, want 2 keys, 2 rows", got.OtherKeysWithoutRule)
	}
	if got.Rows != id || got.RowsKept != 1 || got.RowsRemovedWithoutRule != id-1 {
		t.Errorf("rows %d, kept %d, removed without a rule %d; want %d, 1, %d",
			got.Rows, got.RowsKept, got.RowsRemovedWithoutRule, id, id-1)
	}

	stderr := string(r.stderr)
	for i := 1; i <= 50; i++ {
		if k := fmt.Sprintf("acme_top_%02d", i); !word(k).MatchString(stderr) {
			t.Errorf("the text report does not show %s, one of the 50 keys with the most rows", k)
		}
	}
	for i := 1; i <= 17; i++ {
		if k := fmt.Sprintf("acme_low_%02d", i); word(k).MatchString(stderr) {
			t.Errorf("the text report shows %s, which is not one of the 50 keys with the most rows", k)
		}
	}
	more := word(strconv.Itoa(len(wantNames) - 50))
	found := false
	for _, l := range strings.Split(stderr, "\n") {
		found = found || more.MatchString(l) && !strings.Contains(l, "acme_")
	}
	if !found {
		t.Errorf("no line of the text report says how many more keys (%d) it does not show; stderr:\n%s",
			len(wantNames)-50, stderr)
	}
}

// M-003.AC-07 (D-37): in the name of a key without a rule, a run of
// digits and the . or - between them shows as * when it holds 6 or
// more digits in total, so a dotted IPv4 address or a dashed phone
// number never reaches a report; a run of 5 digits in total stays as it
// is. Neither report holds the original digit groups.
func TestAnonymizeReportMasksDigitGroupsInKeyNames(t *testing.T) {
	const usermeta = "CREATE TABLE `wp_usermeta` (\n" +
		"  `umeta_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `user_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
		"  `meta_key` varchar(255) DEFAULT NULL,\n" +
		"  `meta_value` longtext,\n" +
		"  PRIMARY KEY (`umeta_id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	keys := []string{
		"llar_blocked_203.0.113.45", // an IPv4 address: 9 digits
		"llar_blocked_198.51.100.7", // another one, which groups with it
		"callback_555-867-5309",     // a phone number: 10 digits
		"ver_123.456",               // 6 digits in total
		"ver_12.345",                // 5 digits in total
		"tel_123-456",
		"tel_12-345",
	}
	wantNames := map[string]int{
		"llar_blocked_*": 2,
		"callback_*":     1,
		"ver_*":          1,
		"ver_12.345":     1,
		"tel_*":          1,
		"tel_12-345":     1,
	}
	raw := []string{"203.0.113.45", "198.51.100.7", "555-867-5309", "123.456", "123-456"}
	var rows []string
	for i, k := range keys {
		rows = append(rows, fmt.Sprintf("(%d,1,'%s','xcnry-value-%d')", i+1, k, i+1))
	}
	in := stopHeader + usermeta + "INSERT INTO `wp_usermeta` VALUES " + strings.Join(rows, ",") + ";\n"

	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runCLI(t, []string{"anonymize", "--report", reportFile}, bytes.NewReader([]byte(in)), testutil.SeededReader("digit groups"))
	mustExit(t, r, 0)
	data := readFile(t, reportFile)
	for what, b := range map[string][]byte{"stderr": r.stderr, "the --report file": data} {
		assertNoCanary(t, what, b, removedCanary)
		assertNoValue(t, what, b, raw)
	}
	rep := decodeReport(t, data)
	i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == "wp_usermeta" })
	if i < 0 {
		t.Fatalf("key_tables does not list wp_usermeta: %+v", rep.KeyTables)
	}
	got := rep.KeyTables[i]
	names := map[string]int{}
	for _, k := range got.KeysWithoutRule {
		names[k.Name] += k.Rows
	}
	if len(got.KeysWithoutRule) != len(wantNames) || fmt.Sprint(names) != fmt.Sprint(wantNames) {
		t.Errorf("keys_without_rule = %v (%d entries), want %v", names, len(got.KeysWithoutRule), wantNames)
	}
	if got.OtherKeysWithoutRule != (jsonOtherKeyRows{}) || got.RowsRemovedWithoutRule != len(keys) {
		t.Errorf("other_keys_without_rule = %+v, removed without a rule %d; want none, %d",
			got.OtherKeysWithoutRule, got.RowsRemovedWithoutRule, len(keys))
	}
	stderr := string(r.stderr)
	for name := range wantNames {
		if !word(name).MatchString(stderr) {
			t.Errorf("the text report does not name the key without a rule %q; stderr:\n%s", name, stderr)
		}
	}
}
