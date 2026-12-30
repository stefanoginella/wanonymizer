<?php
/**
 * Creates a post, a user, and a comment, and reads each from the database
 * again.
 */

// The copy has no mail server. For a mail about a comment, WordPress also
// looks up the name of an address, which takes seconds without a network.
add_filter( 'pre_wp_mail', '__return_true' );
add_filter( 'notify_moderator', '__return_false' );
add_filter( 'notify_post_author', '__return_false' );

$finding = new Finding();

/**
 * Looks at what a WordPress function returned for a new row, and at the text
 * that the row has now. Returns the ID, or 0.
 */
$created = function ( string $what, $id, callable $read, string $text ) use ( $finding ): int {
	++$finding->looked;
	if ( is_wp_error( $id ) || ! $id ) {
		$finding->problems[] = "WordPress cannot create a $what" . ( $id ? " ({$id->get_error_code()})" : '' );
		return 0;
	}
	wp_cache_flush();
	if ( $read( $id ) !== $text ) {
		$finding->problems[] = "the new $what is not in the database, or its text is another one";
	}
	return $id;
};

$name    = 'sitecheck-' . strtolower( wp_generate_password( 12, false ) );
$text    = "Un essai à l'école";
$post_id = $created(
	'post',
	wp_insert_post( wp_slash( array( 'post_title' => $name, 'post_content' => $text, 'post_status' => 'publish' ) ), true ),
	fn( $id ) => get_post( $id )->post_content ?? '',
	$text
);
$created(
	'user',
	wp_insert_user( array( 'user_login' => $name, 'user_email' => "$name@example.com", 'user_pass' => wp_generate_password() ) ),
	fn( $id ) => get_userdata( $id )->user_login ?? '',
	$name
);
$created(
	'comment',
	wp_new_comment(
		wp_slash(
			array(
				'comment_post_ID'      => $post_id,
				'comment_author'       => $name,
				'comment_author_email' => "$name@example.com",
				'comment_author_url'   => '',
				'comment_author_IP'    => '192.0.2.1', // an address for documentation
				'comment_agent'        => 'sitecheck',
				'comment_content'      => $text,
			)
		),
		true
	),
	fn( $id ) => get_comment( $id )->comment_content ?? '',
	$text
);

print_findings( array( 'writing' => $finding ) );
