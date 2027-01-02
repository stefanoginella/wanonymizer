package main_test

import (
	"strings"
	"testing"
)

// Up to WordPress 3.7, an administrator could change the two feeds of the
// dashboard. WordPress stores them in the form of the RSS widget, and keeps the
// option on each update. The RSS widget in the same dump is the control.
//
// M-004.AC-01 (F-09)
func TestTheFeedAddressesOfTheOldDashboardAreInvented(t *testing.T) {
	feed := func(url, link string) serialized {
		return php("title", "News", "url", url, "link", link, "items", 5, "error", serialized("b:0;"),
			"show_summary", 1, "show_author", 0, "show_date", 1, "number", 1)
	}
	first := feed("https://odehnal.test/feed?token=abc123", "https://odehnal.test/")
	second := feed("https://kolar.test/feed?token=def456", "https://kolar.test/")
	dump := withUsers(createCore("options", "wp_options"), insertCore("options", "wp_options",
		option("widget_rss", string(php(2, first, 3, second))),
		option("dashboard_widget_options", string(php("dashboard_recent_comments", php("items", 5),
			"dashboard_primary", first, "dashboard_secondary", second)))))

	copied, printed := anonymize(t, dump)

	for _, row := range tablesIn(t, copied)[1].rows {
		name, value := row["option_name"].value(t), row["option_value"].value(t)
		for _, private := range []string{"odehnal.test", "abc123", "kolar.test", "def456"} {
			if strings.Contains(value, private) {
				t.Errorf("%s still holds %q", name, private)
			}
		}
	}
	t.Logf("the report names dashboard_widget_options: %v", strings.Contains(printed, "dashboard_widget_options"))
}
