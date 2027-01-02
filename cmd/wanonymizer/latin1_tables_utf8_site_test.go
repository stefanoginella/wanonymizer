package main_test

import (
	"strings"
	"testing"
)

// A site with DB_CHARSET utf8mb4 and latin1 tables: the server turns each
// letter into one byte and back, so WordPress gets the same UTF-8 text again.
// The number before a text then counts the bytes of UTF-8, as in the dump.
//
// M-004.AC-04 (F-12)
func TestLengthOfATextCountsUTF8BytesWhenTheSiteReadsALatin1TableAsUTF8(t *testing.T) {
	before := imageData("Zoë Novékové", "", "", "", "", phpTexts())
	wanted := imageData("", "", "", "", "", phpTexts())
	widget := php(2, php("title", "Café", "url", "https://odehnal.test/feed", "items", 5), "_multiwidget", 1)
	if !strings.Contains(string(before), `s:15:"Zoë Novékové"`) {
		t.Fatalf("PHP writes another length: %q", before)
	}
	latin1 := strings.NewReplacer("CHARSET=utf8mb4", "CHARSET=latin1")
	dump := withUsers(
		latin1.Replace(createCore("postmeta", "wp_postmeta")), insertCore("postmeta", "wp_postmeta", meta("_wp_attachment_metadata", string(before))),
		latin1.Replace(createCore("options", "wp_options")), insertCore("options", "wp_options", option("widget_rss", string(widget))),
	)

	copied, printed := anonymize(t, dump)

	if got := postMetaOf(t, copied, 1)[0]; got != string(wanted) {
		t.Errorf("the new value of the image is\n%q\nwant\n%q", got, wanted)
	}
	for _, table := range tablesIn(t, copied) {
		if coreTableOf(table.columns).name == "options" {
			if got := table.rows[0]["option_value"].value(t); !strings.Contains(got, `s:5:"title";s:5:"Café"`) {
				t.Errorf("the new value of the RSS widget is %q, want it with its title", got)
			}
		}
	}
	if strings.Contains(printed, "not readable") {
		t.Errorf("the report says that a value is not readable:\n%s", printed)
	}
}
