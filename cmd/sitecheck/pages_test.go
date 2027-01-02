//go:build sites

package main

import "testing"

// Each part of these checks needs a page that fails for it alone. One run
// for all of them, because a run is expensive. The dashboard is the page
// that the other admin pages lead to, and
// TestWordPressChecksNameEachDifference has it.
//
// M-002.AC-08, M-002.AC-09 (F-16, F-18, F-19)
func TestEachKindOfPageIsNamedWhenItIsWrong(t *testing.T) {
	t.Parallel()
	const export = "mariadb-adminer"
	changed := editExport(t, export)
	// The REST API answers with the status 200, but no longer has this post.
	changed.change("posts", map[string]string{"ID": "23", "post_type": "post", "post_status": "publish"}, "post_status",
		func(string) string { return "private" })
	site := copySite(t, coreSite)
	addToConfig(t, site, `
add_filter( 'document_title_parts', fn( $parts ) => is_front_page() ? array( 'title' => 'Other' ) : $parts );
add_filter( 'wp_title_rss', fn() => 'Other' );
add_action( 'pre_get_posts', fn( $query ) => $query->is_search() && $query->set( 'post__in', array( 0 ) ) );
add_action( 'wp_footer', fn() => is_page( 2 ) && print( '<b>Warning</b>:  A text in <b>/var/www/html/index.php</b> on line <b>5</b>' ) );
add_action( 'admin_init', fn() => 'index.php' !== $GLOBALS['pagenow'] && wp_safe_redirect( admin_url() ) && exit );
`)

	r := checkSite(t, site, export, changed.save())

	checkCode(t, r, 1)
	checkFailed(t, parseReport(t, "changed.sql", r), r, "admin pages", "expected changes", "pages", "rest api")
	for _, want := range []string{
		`^failed: pages: the home page .*\btitle$`,
		`^failed: pages: the search .*\bpost 10$`,
		`^failed: pages: the feed .*\btitle$`,
		`^failed: pages: the page 2 .*\bPHP error$`,
		`^failed: rest api: the list of the posts does not return each post$`,
		`^failed: admin pages: the list of the users leads to another page$`,
		`^failed: admin pages: the profile of the user 2 leads to another page$`,
		`^failed: admin pages: the list of the posts leads to another page$`,
		`^failed: admin pages: the list of the comments leads to another page$`,
		`^failed: admin pages: the list of the media leads to another page$`,
		`^failed: admin pages: the settings leads to another page$`,
	} {
		checkLine(t, r, want)
	}
}
