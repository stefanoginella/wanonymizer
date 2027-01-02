<?php
/**
 * The users, and what WordPress stores about the administrator without a
 * form. The lists name a user by the ID, so the order must stay.
 */

require __DIR__ . '/common.php';

// Old versions of WordPress had fields for the names of a user at these
// services. A plugin can add such fields like this, and WordPress then stores
// them with the user.
const MESSENGERS = array( 'aim', 'icq', 'jabber', 'msn', 'yim' );
add_filter( 'user_contactmethods', fn( $methods ) => $methods + array_combine( MESSENGERS, MESSENGERS ) );

foreach ( PERSONS as $person ) {
	$first = planted( "user.$person.first_name" );
	$last  = planted( "user.$person.last_name" );
	$role  = unserialize( harmless( "role.$person" ), array( 'allowed_classes' => false ) );
	$user  = array(
		'user_email'   => planted( "user.$person.email" ),
		'user_url'     => planted( "user.$person.url" ),
		'first_name'   => $first,
		'last_name'    => $last,
		'nickname'     => planted( "user.$person.nickname" ),
		'description'  => planted( "user.$person.description" ),
		'display_name' => match ( $person ) {
			'japan' => "$last $first",
			'mail'  => planted( 'user.mail.login' ),
			'reset' => planted( 'user.reset.display_name' ),
			default => "$first $last",
		},
		'role'         => array_key_first( $role ),
	);
	if ( 'admin' === $person ) {
		foreach ( MESSENGERS as $service ) {
			$user[ $service ] = planted( "user.admin.messenger.$service" );
		}
		must( wp_update_user( wp_slash( array( 'ID' => 1 ) + $user ) ) );
		continue;
	}
	$user['user_login'] = planted( "user.$person.login" );
	$user['user_pass']  = wp_generate_password();
	must( wp_insert_user( wp_slash( $user ) ) );
}

// The dashboard asks WordPress.org for events near the administrator, and
// stores the place and the events.
require_once ABSPATH . 'wp-admin/includes/class-wp-community-events.php';
$_SERVER['REMOTE_ADDR'] = planted( 'user.admin.location.ip' );
$location               = array(
	'ip'          => planted( 'user.admin.location.ip' ),
	'description' => planted( 'user.admin.location.town' ),
	'latitude'    => planted( 'user.admin.location.latitude' ),
	'longitude'   => planted( 'user.admin.location.longitude' ),
	'country'     => 'AT',
);
answer_requests( wp_json_encode( array( 'location' => $location, 'events' => array() ) ), 'application/json' );
$answer = must( ( new WP_Community_Events( 1 ) )->get_events() );
must( update_user_meta( 1, 'community-events-location', wp_slash( $answer['location'] ) ) );
