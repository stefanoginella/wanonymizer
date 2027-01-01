//go:build sites

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// addToConfig puts PHP code into the wp-config.php of a site folder. It runs
// before WordPress, so it can only add hooks and change settings.
func addToConfig(t *testing.T, site, code string) {
	t.Helper()
	path := filepath.Join(site, "wp-config.php")
	const last = "require_once ABSPATH . 'wp-settings.php';"
	before, _, ok := strings.Cut(readFile(t, path), last)
	if !ok {
		t.Fatalf("wp-config.php does not hold %s", last)
	}
	changed := before + "require_once ABSPATH . 'wp-includes/plugin.php';\n" + code + "\n" + last + "\n"
	if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
}

// One run for all cases, because a run is expensive.
//
// M-002.AC-09
func TestWordPressChecksNameEachDifference(t *testing.T) {
	t.Parallel()
	const export = "mariadb-adminer"
	values := map[string]string{}
	for _, v := range readPlanted(t, coreSite, buildOf(export)) {
		values[v.Name] = v.Value
	}
	changed := editExport(t, export)
	edit := func(table string, where map[string]string, column, old, new string) {
		t.Helper()
		changed.change(table, where, column, func(cell string) string { return strings.Replace(cell, old, new, 1) })
	}
	edit("posts", map[string]string{"ID": "17"}, "post_content", `{"ref":16}`, `{"ref":16,}`)
	edit("posts", map[string]string{"ID": "18"}, "post_title", "mill", "hall")
	edit("comments", map[string]string{"comment_ID": "2"}, "comment_approved", "1", "0")
	// The value around it is still good, because the length is the same.
	edit("postmeta", map[string]string{"meta_key": "contact_double"}, "meta_value", `"a:2:{`, `"a:3:{`)
	edit("postmeta", map[string]string{"meta_key": "contact_json"}, "meta_value", `}`, ``)
	// WordPress makes a new list of tasks when it cannot read this one.
	edit("options", map[string]string{"option_name": "cron"}, "option_value", `}`, ``)

	site := copySite(t, coreSite)
	addToConfig(t, site, `
add_action( 'wp_footer', fn() => is_author() && exit );
add_action( 'admin_footer', fn() => no_such_function() );
add_action( 'wp_footer', fn() => is_search() && error_log( 'WordPress database error for query `+values["user.zoe.email"]+`' ) );
add_action( 'wp_footer', fn() => is_page( 2 ) && trigger_error( 'wp_version_check(): An unexpected error occurred.', E_USER_WARNING ) );
add_filter( 'rest_authentication_errors', fn() => new WP_Error( 'off', '', array( 'status' => 401 ) ) );
add_filter( 'pre_comment_approved', fn() => new WP_Error( 'off' ) );
`)

	r := checkSite(t, site, export, changed.save())

	checkCode(t, r, 1)
	checkFailed(t, parseReport(t, "changed.sql", r), r, "admin pages", "blocks", "expected changes",
		"links and images", "pages", "php log", "readable values", "rest api", "writing")
	for _, want := range []string{
		`^failed: pages: the post 10 .*\bcomment 2$`,
		`^failed: pages: the page 18 .*\btitle$`,
		`^failed: pages: the page of the author 2 .*\bnot complete$`,
		`^failed: links and images: link \d+ on the home page \(href\) .*\b401$`,
		`^failed: admin pages: the dashboard .*\berror\b`,
		`^failed: rest api: .*\b401$`,
		`^failed: writing: .*\bcomment\b`,
		`^failed: readable values: postmeta \d+ \(meta_value\): .*\bserialized\b`,
		`^failed: readable values: postmeta \d+ \(meta_value\): .*\bJSON\b`,
		`^failed: readable values: options \d+ \(option_value\): .*\bserialized\b`,
		`^failed: blocks: posts 17: `,
		`^failed: php log: .*\bdatabase\b`,
		`^failed: php log: Fatal error in wp-config\.php on line \d+\b`,
		`^failed: php log: Warning in wp-config\.php on line \d+\b`,
	} {
		checkLine(t, r, want)
	}
}

// The tool will change the names, the page addresses, and the name of an
// image file, and the exports grow old. No check may fail for that, when the
// list of expected changes names these places. In the debug mode, WordPress
// also writes the messages of the missing network.
//
// M-002.AC-08, M-002.AC-10
func TestGoodCopyWithOtherNamesAndOldTimesHasNoFailedCheck(t *testing.T) {
	t.Parallel()
	const export = "mysql-adminer"
	changed := editExport(t, export)
	// Each new text is as long as the old one, so the serialized data fits.
	changed.replace("Wroblowicz", "Vexandrilo")
	changed.replace("a-letter-from-%e5%b0%8f%e9%b3%a5%e9%81%8a", "a-letter-from-%e5%b1%b1%e7%94%b0%e8%8a%b1")
	zoe := map[string]string{"ID": "2"}
	for column, value := range map[string]string{
		"user_login": "tavolir", "user_nicename": "tavolir", "display_name": `Mira "Lu" O'Vandel`,
	} {
		changed.change("users", zoe, column, func(string) string { return value })
	}
	changed.change("users", map[string]string{"ID": "1"}, "user_login", func(string) string { return "belorin" })
	changed.change("options", map[string]string{"option_name": "admin_email_lifespan"}, "option_value",
		func(string) string { return "1700000000" })
	lastChecks := regexp.MustCompile(`(last_checked\\?";i:)\d{10};`)
	if !lastChecks.MatchString(changed.text) {
		t.Fatal("the export does not hold the time of a check for updates")
	}
	changed.text = lastChecks.ReplaceAllString(changed.text, "${1}1700000000;")

	site := copySite(t, coreSite)
	path := filepath.Join(site, "wp-config.php")
	old := readFile(t, path)
	config := strings.Replace(old, "define( 'WP_DEBUG', false );",
		"define( 'WP_DEBUG', true );\ndefine( 'WP_DEBUG_DISPLAY', false );", 1)
	if config == old {
		t.Fatal("wp-config.php does not turn the debug mode off")
	}
	if err := os.WriteFile(path, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	expect(t, site, `
		{ "table": "users", "column": "user_login" },
		{ "table": "users", "column": "user_nicename" },
		{ "table": "users", "column": "display_name" },
		{ "table": "posts", "column": "post_content" },
		{ "table": "posts", "column": "post_name" },
		{ "table": "posts", "column": "guid" },
		{ "table": "postmeta", "column": "meta_value", "where": { "meta_key": "_wp_att*" } },
		{ "table": "options", "column": "option_value", "where": { "option_name": "admin_email_lifespan" } },
		{ "table": "options", "column": "option_value", "where": { "option_name": "_site_transient_update_*" } }`, ``)

	r := checkSite(t, site, export, changed.save())

	got := parseReport(t, "changed.sql", r)
	checkFailed(t, got, r)
	if got.failed != "0" {
		t.Errorf("failed checks: %s, want 0\n%s", got.failed, r.stdout)
	}
}

// A copy that says nothing looks like a good one.
//
// M-002.AC-11
func TestSilentWordPressIsNotMeasured(t *testing.T) {
	t.Parallel()
	const export = "mariadb-mariadb-dump"
	site := copySite(t, coreSite)
	addToConfig(t, site, `
ini_set( 'error_log', '/dev/null' );
add_filter( 'authenticate', fn() => new WP_Error( 'off' ), 99 );
add_action( 'user_register', fn() => exit );
`)

	changed := editExport(t, export)
	changed.change("options", map[string]string{"option_name": "db_version"}, "option_value",
		func(string) string { return "60000" })

	r := checkSite(t, site, export, changed.save())

	got := parseReport(t, "changed.sql", r)
	checkCode(t, r, 2)
	checkFailed(t, got, r, "expected changes", "login", "start")
	if want := "3, not measured: 3"; got.failed != want {
		t.Errorf("failed checks: %s, want %s", got.failed, want)
	}
	for _, want := range []string{
		`^failed: start: .*\bdatabase update$`,
		`^not measured: admin pages: \S`,
		`^not measured: php log: \S`,
		`^not measured: writing: \S`,
	} {
		checkLine(t, r, want)
	}
}
