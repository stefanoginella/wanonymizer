<?php
/**
 * Prints the names of all that the site stores, one per line and sorted.
 * After an update of WordPress, git shows each new name. It can be a new
 * place with personal data.
 */

global $wpdb;

$names = array();
foreach ( $wpdb->get_col( 'SHOW TABLES' ) as $table ) {
	// The lists name a table without the prefix too.
	$short   = substr( $table, strlen( $wpdb->prefix ) );
	$names[] = "table: $short";
	foreach ( $wpdb->get_col( "SHOW COLUMNS FROM `$table`" ) as $column ) {
		$names[] = "column: $short.$column";
	}
}

// Without DISTINCT, because for that a database takes two names that differ
// only in letter case or accents as one.
$columns = array(
	'option'       => "SELECT option_name FROM $wpdb->options",
	'usermeta'     => "SELECT meta_key FROM $wpdb->usermeta",
	'postmeta'     => "SELECT meta_key FROM $wpdb->postmeta",
	'commentmeta'  => "SELECT meta_key FROM $wpdb->commentmeta",
	'termmeta'     => "SELECT meta_key FROM $wpdb->termmeta",
	'comment type' => "SELECT comment_type FROM $wpdb->comments",
	'post type'    => "SELECT post_type FROM $wpdb->posts",
);
foreach ( $columns as $kind => $query ) {
	foreach ( $wpdb->get_col( $query ) as $name ) {
		// A hash in a name, such as in _site_transient_feed_<hash>, can be
		// another one after each build.
		$names[] = "$kind: " . preg_replace( '/[0-9a-f]{32,}/', '*', $name );
	}
}

$names = array_unique( $names );
sort( $names, SORT_STRING );
echo implode( "\n", $names ), "\n";
