//go:build sites

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// One run for all cases, because a run is expensive. A database compares two
// texts without their letter case and the spaces at their end, and a NULL
// with nothing. The check must find these changes too.
//
// M-004.AC-11
func TestChangeThatTheListDoesNotNameIsNamedWithoutItsValue(t *testing.T) {
	t.Parallel()
	const export = "mysql-mysqldump"
	changed := editExport(t, export)
	set := func(name, value string) {
		t.Helper()
		changed.change("options", map[string]string{"option_name": name}, "option_value", func(string) string { return value })
	}
	set("date_format", "d.m.Y in Kocourkov")
	set("blog_charset", "utf-8")
	set("time_format", "g:i a ")
	for _, user := range []string{"3", "5"} {
		changed.change("usermeta", map[string]string{"user_id": user, "meta_key": "admin_color"}, "meta_value",
			func(string) string { return "Kocourkov" })
	}
	locale := changed.find("usermeta", map[string]string{"user_id": "4", "meta_key": "locale"})[0].cells["meta_value"]
	changed.text = changed.text[:locale.start] + "NULL" + changed.text[locale.end:]
	changed.change("links", map[string]string{"link_id": "1"}, "link_rel", func(string) string { return "Kocourkov" })
	changed.remove("posts", map[string]string{"ID": "21"}) // a draft
	changed.replace("\nINSERT INTO `wp_terms` VALUES",
		"\nINSERT INTO `wp_terms` VALUES (99,'Kocourkov','kocourkov',0);\nINSERT INTO `wp_terms` VALUES")
	// The list names this place.
	changed.change("users", map[string]string{"ID": "1"}, "user_email", func(string) string { return "kocourkov@example.com" })

	r := checkSite(t, coreSite, export, changed.save())

	checkCode(t, r, 1)
	checkFailed(t, parseReport(t, "changed.sql", r), r, "expected changes")
	for _, want := range []string{
		`\boptions\.option_value\b.*\bdate_format\b`,
		`\boptions\.option_value\b.*\bblog_charset\b`,
		`\boptions\.option_value\b.*\btime_format\b`,
		`\busermeta\.meta_value\b.*\badmin_color\b.*\b2\b`,
		`\busermeta\.meta_value\b.*\blocale\b`,
		`\blinks\.link_rel\b`,
		`\bposts\b.*\bmissing\b`,
		`\bterms\b.*\bnew\b`,
	} {
		checkLine(t, r, `^failed: expected changes: .*`+want)
	}
	if line := regexp.MustCompile(`(?m)^failed: expected changes: .*\busers\b.*$`).FindString(r.stdout); line != "" {
		t.Errorf("the output names a change that is in the list: %s", line)
	}
	if regexp.MustCompile(`(?i)kocourkov|d\.m\.Y|F j, Y`).MatchString(r.stdout + r.stderr) {
		t.Errorf("the output holds a value of a changed cell:\n%s%s", r.stdout, r.stderr)
	}
}

// One cell or row for each table of the spec. A serialized value that is now
// empty is no broken value, because the list names its place.
//
// M-004.AC-11
func TestOnlyExpectedChangesFailNoCheck(t *testing.T) {
	t.Parallel()
	const export = "mariadb-adminer"
	changed := editExport(t, export)
	to := func(table string, where map[string]string, column, value string) {
		t.Helper()
		changed.change(table, where, column, func(string) string { return value })
	}
	request := map[string]string{"post_type": "user_request", "post_name": "remove_personal_data"}
	to("users", map[string]string{"ID": "5"}, "user_email", "tovema@example.com")
	to("usermeta", map[string]string{"user_id": "5", "meta_key": "nickname"}, "meta_value", "Tovema")
	to("comments", map[string]string{"comment_ID": "4"}, "comment_author", "Tovema")
	to("comments", map[string]string{"comment_ID": "4"}, "comment_author_IP", "240.1.2.3")
	to("posts", map[string]string{"ID": "20"}, "post_password", "Tovema")
	to("posts", request, "post_title", "tovema@example.com")
	to("posts", request, "post_password", "")
	to("links", map[string]string{"link_id": "1"}, "link_notes", "")
	to("options", map[string]string{"option_name": "admin_email"}, "option_value", "tovema@example.com")
	to("options", map[string]string{"option_name": "connectors_ai_google_api_key"}, "option_value", "")
	to("postmeta", map[string]string{"post_id": "13", "meta_key": "_wp_attachment_metadata"}, "meta_value", "")
	for _, name := range []string{"adminhash", "recovery_keys", "_transient_settings_errors", "_transient_timeout_settings_errors"} {
		changed.remove("options", map[string]string{"option_name": name})
	}
	changed.remove("usermeta", map[string]string{"meta_key": "session_tokens"})
	changed.remove("postmeta", map[string]string{"meta_key": "_export_data_raw"})

	r := checkSite(t, coreSite, export, changed.save())

	got := parseReport(t, "changed.sql", r)
	checkFailed(t, got, r)
	if got.failed != "0" {
		t.Errorf("failed checks: %s, want 0\n%s", got.failed, r.stdout)
	}
}

// A zero without the list would look like a good result.
//
// M-004.AC-11
func TestSiteWithoutAListOfExpectedChangesIsNotMeasured(t *testing.T) {
	t.Parallel()
	const export = "mariadb-mariadb-dump"
	site := copySite(t, coreSite)
	if err := os.RemoveAll(filepath.Join(site, "changes.json")); err != nil {
		t.Fatal(err)
	}

	r := checkSite(t, site, export, exportPath(site, export))

	got := parseReport(t, export+".sql.gz", r)
	checkCode(t, r, 2)
	checkFailed(t, got, r)
	if got.failed != "not measured" || len(got.detailsOf("not measured")) != 1 {
		t.Errorf("failed checks: %s, want only one check that is not measured\n%s", got.failed, strings.Join(got.details, "\n"))
	}
	checkLine(t, r, `^not measured: expected changes: .*\bchanges\.json\b`)
}
