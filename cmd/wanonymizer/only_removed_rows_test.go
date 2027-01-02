package main_test

import "testing"

// A table can lose rows while none of its values changes, such as the postmeta
// table of a site with a data export and without a media file.
//
// M-004.AC-06 (F-17)
func TestTableThatOnlyLosesRowsIsNamedOnceAsChanged(t *testing.T) {
	dump := withUsers(
		createCore("postmeta", "wp_postmeta"), insertCore("postmeta", "wp_postmeta",
			meta("_edit_last", "1"), meta("_export_file_name", "made-up.zip")),
		createCore("options", "wp_options"), insertCore("options", "wp_options",
			option("_transient_made_up", "1")),
	)

	_, printed := anonymize(t, dump)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+
		"changed: wp_postmeta (2 rows, 1 removed)\n"+
		"changed: wp_options (1 row, 1 removed)\n"+
		endWarning)
}
