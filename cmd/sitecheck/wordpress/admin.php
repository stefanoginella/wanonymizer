<?php
/**
 * The login of the administrator, and the pages that need it.
 */

/**
 * Gives the user a new password and signs in through the login page. Says
 * what is wrong, or nothing, and puts the cookies into the last argument.
 */
function login_problem( ?WP_User $user, string &$cookies ): string {
	if ( ! $user ) {
		return 'the site has no administrator';
	}
	// No old password works in a copy, so a person sets a new one like this.
	$password = wp_generate_password( 24, false );
	$status   = WP_CLI::runcommand(
		"user update $user->ID --user_pass=$password --skip-email",
		array(
			'return'     => 'return_code',
			'exit_error' => false,
		)
	);
	if ( 0 !== $status ) {
		return "WP-CLI cannot set a new password for the user $user->ID";
	}

	$form    = open_pages( array( wp_login_url() ) )[0];
	$problem = page_problem( $form );
	if ( $problem ) {
		return "the login page $problem";
	}
	$fields = array(
		'log'         => $user->user_login,
		'pwd'         => $password,
		'testcookie'  => '1',
		'redirect_to' => admin_url(),
	);
	try {
		// WordPress needs its test cookie back, which came with the form.
		Requests::post( wp_login_url(), array(), $fields, array( 'cookies' => $form->cookies, 'follow_redirects' => false, 'timeout' => 30 ) );
	} catch ( Exception ) {
		return 'the login gives no complete answer';
	}
	$jar = array();
	foreach ( $form->cookies as $cookie ) {
		$jar[ $cookie->name ] = $cookie->format_for_header();
	}
	$cookies = implode( '; ', $jar );
	return isset( $jar[ LOGGED_IN_COOKIE ] ) ? '' : "WordPress does not accept the new password of the user $user->ID";
}

/** Opens the admin pages. The body of each one has a class of its own. */
function check_admin_pages( int $user_id, string $cookies ): Finding {
	$pages   = array(
		'the dashboard'                    => array( 'index.php', 'index-php' ),
		'the list of the users'            => array( 'users.php', 'users-php' ),
		"the profile of the user $user_id" => array( "user-edit.php?user_id=$user_id", 'user-edit-php' ),
		'the list of the posts'            => array( 'edit.php', 'edit-php' ),
		'the list of the comments'         => array( 'edit-comments.php', 'edit-comments-php' ),
		'the list of the media'            => array( 'upload.php?mode=list', 'upload-php' ),
		'the settings'                     => array( 'options-general.php', 'options-general-php' ),
	);
	$finding = new Finding();
	$answers = open_pages( array_map( fn( $page ) => admin_url( $page[0] ), $pages ), array( 'Cookie' => $cookies ) );
	foreach ( $pages as $name => list( , $class ) ) {
		++$finding->looked;
		$problem = page_problem( $answers[ $name ] );
		if ( ! $problem ) {
			$tags    = new WP_HTML_Tag_Processor( $answers[ $name ]->body );
			$problem = $tags->next_tag( 'body' ) && $tags->has_class( $class ) ? '' : 'leads to another page';
		}
		if ( $problem ) {
			$finding->problems[] = "$name $problem";
		}
	}
	return $finding;
}

$user    = get_users( array( 'role' => 'administrator', 'orderby' => 'ID', 'number' => 1 ) )[0] ?? null;
$cookies = '';
$problem = login_problem( $user, $cookies );

if ( $problem ) {
	$login = new Finding( 1, array( $problem ) );
	$pages = new Finding( skipped: 'nobody can sign in' );
} else {
	$login = new Finding( 1 );
	$other = get_users( array( 'exclude' => array( $user->ID ), 'orderby' => 'ID', 'number' => 1 ) )[0] ?? $user;
	$pages = check_admin_pages( $other->ID, $cookies );
}
print_findings( array( 'login' => $login, 'admin pages' => $pages ) );
