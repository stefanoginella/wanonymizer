package main

// formPostRow returns a wp_posts row of the forms fixture's columns for
// the post id of the post type typ, by user 0: the type that tells a
// form plugin's post from another post (M-008 D-25).
func formPostRow(id, typ string) string {
	const d = "'2026-12-01 10:00:00'"
	return "(" + id + ",0," + d + "," + d + ",'','','','publish','closed','closed',''," + "'" + id + "','',''," + d + "," + d +
		",'',0,'',0,'" + typ + "','',0)"
}
