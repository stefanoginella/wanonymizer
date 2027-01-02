package report_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/report"
)

// shown_names_test.go of the command has the usual forms. In these names, one
// form hides only a part of the value, or the value has a rare form.
//
// M-004.AC-07
func TestNoPartOfAPersonalValueStaysInAName(t *testing.T) {
	for name, want := range map[string]string{
		"acme_call_420555.0142":             "acme_call_*", // 420555 is also a run of hex digits
		"acme_seen_10.0.0.7c9f0a1":          "acme_seen_*",
		"acme_seen_::ffff:203.0.113.7":      "acme_seen_*",
		"acme_seen_2001:db8:0:0:0:0:0:17":   "acme_seen_*",
		"acme_limit_2001:DB8:4a:9::_hourly": "acme_limit_*_hourly", // the network of one household
		"acme_list_20261231.zip":            "acme_list_*.zip",
		"acme::field:12:30":                 "acme::field:12:30",
		"acme_2026-12-31":                   "acme_2026-12-31",
		"acme_2026_12_31_23-59-00_log":      "acme_2026_12_31_23-59-00_log",
		"acme_at_12:30:45":                  "acme_at_12:30:45",
		"acme_1975-03-12":                   "acme_*", // can be a day of birth
		"acme_2026-12-31_203-0-113-61":      "acme_*",
		"acme_call_555-01-42":               "acme_call_*",
		"10-0-0-7_seen":                     "*_seen",
		"widget_2_1_3":                      "widget_2_1_3",
		"acme_00_00_5e_00_53_af_seen":       "acme_*_seen",
	} {
		if got := report.ShownKey(name); got != want {
			t.Errorf("%s is shown as %s, want %s", name, got, want)
		}
	}
}
