<?php
/**
 * Prints an export of phpMyAdmin or Adminer. As a person with a browser, it
 * signs in, opens the export page of the database, and sends the form of
 * that page with no change. The argument is the name of the tool.
 */

require __DIR__ . '/form.php';

/** Opens a page, or sends these fields to it. It keeps the cookies. */
function open_page( $url, $fields = null ) {
	static $browser;
	$browser ??= curl_init();
	curl_setopt_array(
		$browser,
		array(
			CURLOPT_URL            => $url,
			CURLOPT_COOKIEFILE     => '', // no file, only in the memory
			CURLOPT_FAILONERROR    => true,
			CURLOPT_FOLLOWLOCATION => true,
			CURLOPT_RETURNTRANSFER => true,
			CURLOPT_TIMEOUT        => 120,
		)
	);
	if ( null === $fields ) {
		curl_setopt( $browser, CURLOPT_HTTPGET, true );
	} else {
		curl_setopt( $browser, CURLOPT_POSTFIELDS, http_build_query( $fields ) );
	}
	$body = curl_exec( $browser );
	return false === $body ? throw new Exception( "$url: " . curl_error( $browser ) ) : $body;
}

/** Sends the form of a page that has this field, and returns the answer. */
function send_form( $site, $page, $field, $changes = array() ) {
	list( $action, $fields ) = read_form( open_page( $site . $page ), $field );
	return open_page( $site . ( '' === $action ? $page : $action ), array_replace_recursive( $fields, $changes ) );
}

$server   = getenv( 'SITE_SERVER' );
$user     = getenv( 'MYSQL_USER' );
$password = getenv( 'MYSQL_PASSWORD' );
$database = getenv( 'MYSQL_DATABASE' );

switch ( $argv[1] ) {
	case 'phpmyadmin':
		$site = 'http://phpmyadmin/';
		send_form( $site, 'index.php', 'pma_username', array( 'pma_username' => $user, 'pma_password' => $password ) );
		echo send_form( $site, "index.php?route=/database/export&db=$database", 'quick_or_custom' );
		break;

	case 'adminer':
		$site  = 'http://adminer:8080/';
		$login = array( 'server' => $server, 'username' => $user, 'password' => $password, 'db' => $database );
		send_form( $site, '', 'auth[driver]', array( 'auth' => $login ) );
		echo send_form( $site, "?server=$server&username=$user&db=$database&dump=", 'data_style' );
		break;
}
