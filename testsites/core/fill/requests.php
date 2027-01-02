<?php
/**
 * A request to export personal data, and one to erase them.
 */

require __DIR__ . '/common.php';
require_once ABSPATH . 'wp-admin/includes/privacy-tools.php';

wp_set_current_user( 1 );

// Each person gets an email with a key, and WordPress stores its hash. The
// second one has no account here, and the request has data of its own, as a
// plugin can add them.
$email  = planted( 'user.mail.email' );
$export = must( wp_create_user_request( $email, 'export_personal_data' ) );
must( wp_send_user_request( $export ) );
$erase = must( wp_create_user_request( planted( 'request.erase' ), 'remove_personal_data', array( 'phone' => planted( 'request.phone' ) ) ) );
must( wp_send_user_request( $erase ) );

// The first person confirmed the request. The export of it stopped before
// the last step, because that one deletes the collected data.
do_action( 'user_request_action_confirmed', $export );
$step = 0;
foreach ( array_slice( apply_filters( 'wp_privacy_personal_data_exporters', array() ), 0, -1 ) as $key => $exporter ) {
	wp_privacy_process_personal_data_export_page( $exporter['callback']( $email, 1 ), ++$step, $email, 1, $export, false, $key );
}
must( get_post_meta( $export, '_export_data_raw', true ) );
