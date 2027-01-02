<?php
/**
 * What all files of this folder share. build.sh runs them inside the
 * WordPress of the test site. They name an entry of the two lists, and take
 * its value from there.
 */

/** The users, by the ID that WordPress gives them. */
const PERSONS = array( 1 => 'admin', 'zoe', 'rose', 'rose2', 'mail', 'japan', 'reset' );

// The site has no mail server.
add_filter( 'pre_wp_mail', '__return_true' );

/** Returns the value of an entry of planted.json. */
function planted( $name ) {
	return listed( 'planted', $name );
}

/** Returns the value of an entry of harmless.json. */
function harmless( $name ) {
	return listed( 'harmless', $name );
}

function listed( $list, $name ) {
	static $values = array();
	if ( ! isset( $values[ $list ] ) ) {
		$content         = file_get_contents( dirname( __DIR__ ) . "/$list.json" );
		$values[ $list ] = array_column( json_decode( $content, true, 512, JSON_THROW_ON_ERROR )['values'], 'value', 'name' );
	}
	return $values[ $list ][ $name ] ?? throw new Exception( "$list.json has no entry $name" );
}

/** Returns the result of a WordPress function, and stops when it failed. */
function must( $result ) {
	if ( is_wp_error( $result ) ) {
		throw new Exception( $result->get_error_message() );
	}
	return $result ? $result : throw new Exception( 'a WordPress function failed' );
}

/**
 * Returns the ID that WordPress gave to a new row. The lists name a row by
 * its ID, so another one stops the build.
 */
function with_id( $id, $result ) {
	if ( must( $result ) !== $id ) {
		throw new Exception( "a new row has the ID $result and not $id" );
	}
	return $id;
}

/** Adds a published post with this ID, and returns the ID. */
function add_post( $id, $title, $content, $fields = array() ) {
	$post = $fields + array(
		'import_id'    => $id,
		'post_status'  => 'publish',
		'post_title'   => $title,
		'post_content' => $content,
	);
	return with_id( $id, wp_insert_post( wp_slash( $post ), true ) );
}

/** Sends a request to the REST API as this user, without a web server. */
function rest_post( $user_id, $route, $params ) {
	wp_set_current_user( $user_id );
	$request = new WP_REST_Request( 'POST', $route );
	$request->set_body_params( $params );
	$response = rest_do_request( $request );
	if ( $response->is_error() ) {
		throw new Exception( "$route: " . $response->as_error()->get_error_message() );
	}
	return $response->get_data();
}

/**
 * Answers the next requests to other sites with this text. The build has no
 * way out to the internet.
 */
function answer_requests( $body, $type ) {
	add_filter(
		'pre_http_request',
		fn() => array(
			'headers'  => array( 'content-type' => $type ),
			'body'     => $body,
			'response' => array( 'code' => 200, 'message' => 'OK' ),
			'cookies'  => array(),
		)
	);
}
