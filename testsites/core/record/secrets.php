<?php
/**
 * Prints the secrets that WordPress made itself, in the form of
 * planted.json. Each build has other ones, so build.sh writes this list to
 * a file of the build.
 */

require dirname( __DIR__ ) . '/fill/common.php';

/**
 * Returns an entry of the list. Each secret is in one place only. The open
 * mark is the milestone that will remove the secret, or null after that.
 */
function secret( $name, $value, $open, $table, $column, $where ) {
	return array(
		'name'    => "secret.$name",
		'value'   => must( $value ),
		'product' => 'wordpress',
		'kind'    => 'unique',
		...( $open ? array( 'open' => $open ) : array() ),
		'places'  => array(
			array(
				'table'  => $table,
				'column' => $column,
				'where'  => $where,
			),
		),
	);
}

function user_secret( $name, $value, $user_id, $column ) {
	return secret( $name, $value, 'M-003', 'users', $column, array( 'ID' => (string) $user_id ) );
}

function admin_meta_secret( $name, $value, $key ) {
	return secret( $name, $value, 'M-004', 'usermeta', 'meta_value', array( 'user_id' => '1', 'meta_key' => $key ) );
}

function option_secret( $name, $value, $option ) {
	return secret( $name, $value, 'M-004', 'options', 'option_value', array( 'option_name' => $option ) );
}

$list = array();

foreach ( PERSONS as $id => $person ) {
	$list[] = user_secret( "pass.$person", get_userdata( $id )->user_pass, $id, 'user_pass' );
}

// The part before the hash is the time of the request.
$id     = array_search( 'reset', PERSONS, true );
$hash   = explode( ':', get_userdata( $id )->user_activation_key, 2 )[1];
$list[] = user_secret( 'reset_key', $hash, $id, 'user_activation_key' );

$app_password = WP_Application_Passwords::get_user_application_passwords( 1 )[0]['password'];
$list[]       = admin_meta_secret( 'session', array_key_first( get_user_meta( 1, 'session_tokens', true ) ), 'session_tokens' );
$list[]       = admin_meta_secret( 'app_password', $app_password, '_application_passwords' );
$list[]       = admin_meta_secret( 'email_change.user', get_user_meta( 1, '_new_email', true )['hash'], '_new_email' );
$list[]       = option_secret( 'email_change.site', get_option( 'adminhash' )['hash'], 'adminhash' );

foreach ( get_option( 'recovery_keys' ) as $token => $record ) {
	$list[] = option_secret( 'recovery_key.token', $token, 'recovery_keys' );
	$list[] = option_secret( 'recovery_key.hash', $record['hashed_key'], 'recovery_keys' );
}

foreach ( array( 'auth', 'secure_auth', 'logged_in', 'nonce' ) as $scheme ) {
	foreach ( array( "{$scheme}_key", "{$scheme}_salt" ) as $option ) {
		$list[] = option_secret( "keys.$option", get_option( $option ), $option );
	}
}

// Each person who asked for their data, or for its removal, got a key.
foreach ( array( 'export' => 'export_personal_data', 'erase' => 'remove_personal_data' ) as $request => $action ) {
	$post   = must( get_page_by_path( $action, OBJECT, 'user_request' ) );
	$where  = array( 'post_type' => 'user_request', 'post_name' => $action );
	$list[] = secret( "request_key.$request", $post->post_password, 'M-004', 'posts', 'post_password', $where );
}

echo wp_json_encode( array( 'values' => $list ), JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_THROW_ON_ERROR ), "\n";
