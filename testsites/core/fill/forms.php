<?php
/**
 * What WordPress stores only after a request of a browser: the password
 * reset, the last use of an application password, the login session, the
 * two email changes that wait for a confirmation, a name at WordPress.org,
 * the errors of a plugin, and the rules of the page addresses. The first
 * argument is the password of the administrator.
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
	list( $action, $fields, $method ) = read_form( browse( $url, $ip ), array_key_first( $changes ) );
	browse(
		WP_Http::make_absolute_url( $action, $url ),
		$ip,
		array( 'method' => $method, 'body' => array_merge( $fields, $changes ) )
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
send_form( admin_url( 'plugin-install.php?tab=favorites' ), $ip, array( 'user' => planted( 'user.admin.favorites' ) ) );

// A plugin that somebody wrote for this site. It stops each admin page with
// an error, which names a guest.
$folder = WP_PLUGIN_DIR . '/' . planted( 'error.plugin.folder' );
$plugin = planted( 'error.plugin.folder' ) . '/booking.php';
$code   = "<?php\n/* Plugin Name: Booking */\nadd_action( 'admin_init', fn() => throw new Exception( 'No free room for %s' ) );\n";
must( mkdir( $folder ) );
must( file_put_contents( WP_PLUGIN_DIR . "/$plugin", sprintf( $code, planted( 'error.plugin.email' ) ) ) );
activate_plugin( $plugin );

// In the recovery mode, WordPress stores the error and then leaves the plugin
// out. It makes the cookie of this mode from a random text, and the name of
// the option is the hash of this text. Here the text is fixed, because
// planted.json holds the name.
add_filter( 'random_password', fn() => 'made-up-session' );
$cookie = ( new ReflectionMethod( 'WP_Recovery_Mode_Cookie_Service', 'generate_cookie' ) )->invoke( new WP_Recovery_Mode_Cookie_Service() );
browse( admin_url(), $ip, array( 'cookies' => array( RECOVERY_MODE_COOKIE => $cookie ) ) );

// WordPress cannot delete the folder of the plugin. It stores the error until
// it shows the list of the plugins again, and this browser does not open that
// page.
deactivate_plugins( $plugin );
must( chmod( $folder, 0555 ) );
$delete = array( 'action' => 'delete-selected', 'verify-delete' => '1', 'checked' => array( $plugin ) );
send_form( admin_url( 'plugins.php' ), $ip, $delete );

// For the page about the health of the site, WordPress measures the folders,
// and keeps the size of each one with its path.
must( get_dirsize( WP_PLUGIN_DIR ) );

// The form of the settings also deleted the stored rules of the page
// addresses. WordPress makes them again when somebody opens a page.
browse( home_url( '/' ), $ip );

// A form with an error is only a page with a message, so look at the data.
wp_cache_flush();
$stored = array(
	'password reset'              => get_userdata( $reset->ID )->user_activation_key,
	'use of the app password'     => WP_Application_Passwords::get_user_application_passwords( 1 )[0]['last_ip'],
	'login session'               => get_user_meta( 1, 'session_tokens', true ),
	'email change of the user'    => get_user_meta( 1, '_new_email', true ),
	'email change of the website' => get_option( 'adminhash' ),
	'name at WordPress.org'       => get_user_meta( 1, 'wporg_favorites', true ),
	'error of the plugin'         => get_option( sha1( 'made-up-session' ) . '_paused_extensions' ),
	'error of the deletion'       => is_wp_error( get_option( 'plugins_delete_result_1' ) ),
	'rules of the page addresses' => get_option( 'rewrite_rules' ),
);
foreach ( $stored as $what => $value ) {
	if ( ! $value ) {
		throw new Exception( "WordPress stored no $what" );
	}
}
