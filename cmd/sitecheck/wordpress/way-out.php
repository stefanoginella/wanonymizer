<?php
/**
 * Tries to open connections to the internet from the web server of the
 * copy. It runs without WordPress, before the database is ready.
 */

// Different owners, with and without a name, and one address of IPv6. The
// numbers are those of public name servers, which also answer here.
$addresses = array(
	'1.1.1.1:443',
	'8.8.8.8:443',
	'9.9.9.9:443',
	'[2606:4700:4700::1111]:443',
	'wordpress.org:443',
	'www.google.com:443',
);

// The error numbers of Linux: no such network, no such host, no answer in
// time, and no IPv6.
$unreachable = array( 101, 113, 110, 99, 97 );
$refused     = 111;

$reached = array();
foreach ( $addresses as $address ) {
	$connection = @stream_socket_client( "tcp://$address", $error, $text, 3 );
	if ( $connection || $refused === $error ) {
		$reached[] = "it reached $address";
		break;
	}
	$no_such_name = 0 === $error && ctype_alpha( $address[0] );
	if ( ! $no_such_name && ! in_array( $error, $unreachable, true ) ) {
		throw new Exception( "unknown error $error for $address" );
	}
}
echo json_encode( array( 'way out' => array( 'looked' => count( $addresses ), 'problems' => $reached, 'skipped' => '' ) ) );
