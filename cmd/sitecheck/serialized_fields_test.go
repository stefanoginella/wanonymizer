//go:build sites

package main

import (
	"strings"
	"testing"
)

// Only the web addresses of an RSS widget can have another value. Its title
// and its settings must stay, and it must not become empty.
//
// M-004.AC-04, M-004.AC-11 (F-13)
func TestDamagedRSSWidgetFailsACheck(t *testing.T) {
	widget := map[string]string{"option_name": "widget_rss"}
	for name, change := range map[string]func(string) string{
		"empty": func(string) string { return "" },
		"other title and settings": func(old string) string {
			return strings.NewReplacer(
				`s:5:"title";s:4:"News";`, `s:5:"title";s:0:"";`,
				`s:5:"items";i:10;`, `s:5:"items";i:1;`,
				`s:9:"show_date";i:0;`, `s:9:"show_date";i:1;`,
			).Replace(old)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			const export = "mysql-mysqldump"
			changed := editExport(t, export)
			changed.change("options", widget, "option_value", change)

			r := checkSite(t, coreSite, export, changed.save())

			if got := parseReport(t, "changed.sql", r); got.failed == "0" {
				t.Errorf("failed checks: 0, want another number, because the widget is damaged\n%s", r.stdout)
			}
		})
	}
}
