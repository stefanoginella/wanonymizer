package report_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/report"
)

// shown_names_test.go of the command has the usual forms. In these names, one
// form hides only a part of the value, or the value has a rare form.
//
// M-004.AC-07 (F-01)
func TestNoPartOfAPersonalValueStaysInAName(t *testing.T) {
	for name, want := range map[string]string{
		"acme_call_420555.0142":             "acme_call_*", // 420555 is also a run of hex digits
		"acme_seen_10.0.0.7c9f0a1":          "acme_seen_*",
		"acme_seen_::ffff:203.0.113.7":      "acme_seen_*",
		"acme_seen_2001:db8:0:0:0:0:0:17":   "acme_seen_*",
		"acme_limit_2001:DB8:4a:9::_hourly": "acme_limit_*_hourly", // the network of one household
		"acme_list_20261231.zip":            "acme_list_*.zip",
		"acme_1975-03-12":                   "acme_*", // can be a day of birth
		"acme_2026-12-31_203-0-113-61":      "acme_*",
		"acme_call_555-01-42":               "acme_call_*",
		"10-0-0-7_seen":                     "*_seen",
		"acme_00_00_5e_00_53_af_seen":       "acme_*_seen",

		// Phone numbers and IPv4 addresses with other signs.
		"call_420/555/0142":       "call_*",
		`call_420\555\0142_x`:     "call_*_x",
		"acme_0661/12345":         "acme_*",
		"acme_call420-555-0142":   "acme_call*",
		"acme_203/0/113/61":       "acme_*",
		"acme_10.0.0.0/24_block":  "acme_*_block",
		"acme_750312/0142":        "acme_*",
		"acme_call_420_-_555_014": "acme_call_*",

		// IPv6 addresses, in full and in short form.
		"acme_block_2001-db8-85a3-8d3-1319-8a2e-ab-cd": "acme_block_*",
		"lock_2001_db8_85a3_0_0_8a2e_ab_cd_x":          "lock_*_x",
		"lock_2001-db8-a-b-c-d-e-f":                    "lock_*",
		"lock_2001_db8_4a_9__17":                       "lock_*",
		"lock_2001_db8__8a2e_370_7334":                 "lock_*",
		"lock_2001/db8//8a2e/370/7334":                 "lock_*",
		"lock_2001-DB8--BEEF_at":                       "lock_*_at",
		"lock_2001_db8_4a_9__hourly":                   "lock_*__hourly",
		"lock_2001_db8_4a_9":                           "lock_*",
		"lock_fe80--1":                                 "lock_*",
		"lock_fe80__ab_cd":                             "lock_*",
		"lock_ip2001_db8__17":                          "lock_ip*",
		"lock_2a02:ab:cd::":                            "lock_*",
		"acme_feed_2001_db8__17":                       "acme_*", // feed could be a part of the address

		// Hardware addresses.
		"acme_0000.5e00.53af":               "acme_*",
		"acme_0000-5e00-53af_x":             "acme_*_x",
		"acme_dead.beef.53af":               "acme_*",
		"acme_abcdef-00005e":                "acme_*",
		"acme_ab:cd:ef:ab:cd:e1":            "acme_*",
		"acme_ab/cd/ef/ab/cd/e1":            "acme_*",
		"acme_12:30:45:ab:cd:ef":            "acme_*", // starts like a time
		"acme_ab:12:30:45:cd:ef":            "acme_*",
		"acme_00-00-5e-ef-ab-cd-1":          "acme_*",
		"acme_2026-12-31_00-00-5e-ab-cd-ef": "acme_*",
		"acme_2026-12-31_00-00-ab-cd-ef-ab": "acme_*",
		"acme_1_00-00-5e-ab-cd-ef":          "acme_*",

		// An identifier. Before, its parts without a long run stayed.
		"acme_550e8400-e29b-41d4-a716-446655440000_x": "acme_*_x",
	} {
		if got := report.ShownKey(name); got != want {
			t.Errorf("%s is shown as %s, want %s", name, got, want)
		}
	}
}

// The user must see which option it is, so a name without a personal value
// stays.
//
// M-004.AC-06 (F-01)
func TestUsualNameIsShownAsItIs(t *testing.T) {
	for _, name := range []string{
		"acme::field:12:30", "acme_2026-12-31", "acme_2026_12_31_23-59-00_log", "acme_2026/12/31", "acme_uploads/2026/12",
		"acme_at_12:30:45", "acme_feed_2026-12-31", "acme2026-12-31", "acme_at_12:30:45_ad",
		"acme_cache_settings", "acme_cache_2_settings", "widget_2", "widget_2_1_3", "acme__2", "acme_2__settings", "wp_2_options",
		"feed_abc", "feed_2", "acme_feed_12", "acme_db_2026", "dead_beef_cafe", "acme_ab_test_2", "acme_v10.4.12", "theme_mods_acme-3",
		"acme_300x250", "acme_base64_123", "acme_b2b_100",
	} {
		if got := report.ShownKey(name); got != name {
			t.Errorf("%s is shown as %s", name, got)
		}
	}
}
