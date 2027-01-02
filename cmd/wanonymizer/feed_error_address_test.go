package main_test

import (
	"strings"
	"testing"
)

// When WordPress finds no feed at the address of an RSS widget, it stores the
// error of SimplePie with the settings of the widget. Most of these texts hold
// the address, and so its secret. WordPress 7.2 wrote each text below for a
// widget that was saved over the REST API.
//
// M-004.AC-01 (F-03)
func TestErrorOfAFeedKeepsNoAddressOfTheRSSWidget(t *testing.T) {
	const address = "https://odehnal.test/feed?token=zxsecret"
	cases := []struct{ name, text string }{
		{"a login page in place of the feed", "A feed could not be found at `" + address + "`; the status code is `200` and content-type is `text/html; charset=utf-8`"},
		{"an empty answer", "A feed could not be found at `" + address + "`. Empty body."},
		{"broken XML", address + " is invalid XML, likely due to invalid characters. XML error: XML_ERR_NAME_REQUIRED at line 2, column 6639"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			widget := php(2, php("title", "News", "url", address, "link", "", "items", 10, "error", c.text, "show_date", 1), "_multiwidget", 1)
			dump := withUsers(createCore("options", "wp_options"), insertCore("options", "wp_options", option("widget_rss", string(widget))))

			copied, printed := anonymize(t, dump)

			after := tablesIn(t, copied)[1].rows[0]["option_value"].value(t)
			leaves, err := leavesOf(after, false)
			if err != nil {
				t.Fatalf("the new value cannot be read: %v\n%q", err, after)
			}
			for _, part := range leaves {
				for _, secret := range []string{"zxsecret", "odehnal.test"} {
					if strings.Contains(part.text, secret) {
						t.Errorf("%s = %q, want it without %q", part.path, part.text, secret)
					}
				}
			}
			if t.Failed() {
				t.Logf("the report:\n%s", printed)
			}
		})
	}
}
