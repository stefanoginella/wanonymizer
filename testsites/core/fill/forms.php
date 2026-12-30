<?php
/**
 * What WordPress stores only after a request of a browser: the password
 * reset, the last use of an application password, the login session, the
 * two email changes that wait for a confirmation, and the rules of the page
 * addresses. The first argument is the password of the administrator.
 */

require __DIR__ . '/common.php';
require dirname( __DIR__ ) . '/form.php';

/**
 * Opens a page of the site as a browser that keeps its cookies. The web
 * server takes the address from the header, as behind a proxy.
 */
function browse( $url, $ip, $args = array() ) {
	static $cookies = array();

	$response = must(
		wp_remote_request(
			$url,
			array_merge_recursive(
				array(
					'headers'     => array( 'X-Forwarded-For' => $ip ),
					'user-agent'  => planted( 'user.admin.session_agent' ),
					'cookies'     => $cookies,
					'redirection' => 0,
					'timeout'     => 30,
				),
				$args
			)
		)
	);
	foreach ( wp_remote_retrieve_cookies( $response ) as $cookie ) {
		$cookies[ $cookie->name ] = $cookie;
	}
	return wp_remote_retrieve_body( $response );
}

/** Opens a page, changes fields of its form, and sends the form. */
function send_form( $url, $ip, $changes ) {
	list( $action, $fields ) = read_form( browse( $url, $ip ), array_key_first( $changes ) );
	browse(
		WP_Http::make_absolute_url( $action, $url ),
		$ip,
		array( 'method' => 'POST', 'body' => array_merge( $fields, $changes ) )
	);
}

$reset = get_user_by( 'login', planted( 'user.reset.login' ) );
$ip    = planted( 'user.admin.session_ip' );

send_form( wp_lostpassword_url(), $ip, array( 'user_login' => $reset->user_login ) );

list( $password ) = must( WP_Application_Passwords::create_new_application_password( 1, array( 'name' => 'Phone' ) ) );
browse(
	rest_url( 'wp/v2/users/me' ),
	planted( 'user.admin.app_password_ip' ),
	array( 'headers' => array( 'Authorization' => 'Basic ' . base64_encode( "admin:$password" ) ) )
);

send_form( wp_login_url(), $ip, array( 'log' => 'admin', 'pwd' => $args[0], 'rememberme' => 'forever' ) );
send_form( admin_url( 'profile.php' ), $ip, array( 'email' => planted( 'user.admin.new_email' ) ) );
send_form( admin_url( 'options-general.php' ), $ip, array( 'new_admin_email' => planted( 'setting.new_admin_email' ) ) );

// The last form also deletes the stored rules of the page addresses.
// WordPress makes them again when somebody opens a page.
browse( home_url( '/' ), $ip );

// A form with an error is only a page with a message, so look at the data.
wp_cache_flush();
$stored = array(
	'password reset'              => get_userdata( $reset->ID )->user_activation_key,
	'use of the app password'     => WP_Application_Passwords::get_user_application_passwords( 1 )[0]['last_ip'],
	'login session'               => get_user_meta( 1, 'session_tokens', true ),
	'email change of the user'    => get_user_meta( 1, '_new_email', true ),
	'email change of the website' => get_option( 'adminhash' ),
	'rules of the page addresses' => get_option( 'rewrite_rules' ),
);
foreach ( $stored as $what => $value ) {
	if ( ! $value ) {
		throw new Exception( "WordPress stored no $what" );
	}
}
