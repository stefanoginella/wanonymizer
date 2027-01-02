package main_test

import "testing"

// WordPress writes each of these names itself, but almost no dump of the tests
// has one. It makes some of them from the name of a kind of category, such as
// genre. The report still names an option of a plugin that looks like these.
//
// M-004.AC-06 (F-25, F-27)
func TestRareNameOfWordPressStaysAndIsNotInTheReport(t *testing.T) {
	values := func(row func(name, value string) rowOf, names ...string) []rowOf {
		var rows []rowOf
		for _, name := range names {
			rows = append(rows, row(name, "made-up"))
		}
		return rows
	}
	dump := withUsers(
		createCore("usermeta", "wp_usermeta"), insertCore("usermeta", "wp_usermeta", values(meta, "wp_meta_box_reordering")...),
		createCore("commentmeta", "wp_commentmeta"), insertCore("commentmeta", "wp_commentmeta", values(meta, "_wp_trash_meta_children")...),
		createCore("postmeta", "wp_postmeta"), insertCore("postmeta", "wp_postmeta",
			values(meta, "_wp_attachment_edit_root_id", "_menu_item_orphaned")...),
		createCore("options", "wp_options"), insertCore("options", "wp_options",
			values(option, "update_comment_type.lock", "term_split.lock", "_split_terms", "theme_switch_menu_locations",
				"deferred_translation_updates", "widget_links", "category_children", "genre_children", "product-tag_children",
				"default_term_genre", "acme_children_names")...),
	)

	copied, printed := anonymize(t, dump)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+
		"kept by its rules: wp_usermeta (1 row)\n"+
		"kept by its rules: wp_commentmeta (1 row)\n"+
		"kept by its rules: wp_postmeta (2 rows)\n"+
		"kept by its rules: wp_options (11 rows)\n"+
		"not changed, no rule: option acme_children_names\n"+
		endWarning+"check: 1 option\n")
	checkRest(t, dump, copied)
}
