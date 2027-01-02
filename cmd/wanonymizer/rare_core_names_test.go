package main_test

import "testing"

// WordPress writes each of these names itself, but almost no dump of the tests
// has one. It makes some names from the name of a kind of category, such as
// genre. A plugin can have such a name too, so the report names these.
//
// M-004.AC-06 (F-25, F-27, F-49)
func TestRareNameOfWordPressStaysAndIsNotInTheReport(t *testing.T) {
	values := func(row func(name, value string) rowOf, names ...string) []rowOf {
		var rows []rowOf
		for _, name := range names {
			rows = append(rows, row(name, "made-up"))
		}
		return rows
	}
	dump := withUsers(
		createCore("usermeta", "wp_usermeta"), insertCore("usermeta", "wp_usermeta", values(meta, "wp_meta_box_reordering",
			"sites_network_per_page", "users_network_per_page", "site_users_network_per_page", "plugins_network_per_page",
			"themes_network_per_page", "site_themes_network_per_page")...),
		createCore("commentmeta", "wp_commentmeta"), insertCore("commentmeta", "wp_commentmeta", values(meta, "_wp_trash_meta_children")...),
		createCore("postmeta", "wp_postmeta"), insertCore("postmeta", "wp_postmeta",
			values(meta, "_wp_attachment_edit_root_id", "_menu_item_orphaned", "_format_url", "_format_link_url",
				"_format_quote", "_format_quote_source_name", "_format_quote_source_url", "_format_image", "_format_gallery",
				"_format_audio_embed", "_format_video_embed")...),
		createCore("options", "wp_options"), insertCore("options", "wp_options",
			values(option, "update_comment_type.lock", "term_split.lock", "_split_terms", "theme_switch_menu_locations",
				"deferred_translation_updates", "widget_links", "category_children", "genre_children", "default_term_genre")...),
	)

	copied, printed := anonymize(t, dump)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+
		"kept by its rules: wp_usermeta (7 rows)\n"+
		"kept by its rules: wp_commentmeta (1 row)\n"+
		"kept by its rules: wp_postmeta (11 rows)\n"+
		"kept by its rules: wp_options (9 rows)\n"+
		"not changed, no rule: option genre_children\n"+
		"not changed, no rule: option default_term_genre\n"+
		endWarning+"check: 2 options\n")
	checkRest(t, dump, copied)
}
