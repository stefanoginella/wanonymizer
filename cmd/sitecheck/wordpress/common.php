<?php
/**
 * What the next files share. sitecheck puts this file before each of them,
 * and runs the text inside the copy of the site. Each file prints what its
 * checks found, as JSON.
 */

use WpOrg\Requests\Exception;
use WpOrg\Requests\Requests;
use WpOrg\Requests\Response;

/**
 * What a check looked at, and what is wrong. sitecheck prints each problem,
 * so it names a page by its kind and a row by its table and ID. It holds no
 * data of the site, and no address, because an address can hold a name.
 */
final class Finding {
	/** The last argument says what a check could not look at, and why. */
	public function __construct( public int $looked = 0, public array $problems = array(), public string $skipped = '' ) {}
}

/**
 * Returns the rows of a query, and stops when the database has an error. Each
 * column needs a name of its own.
 */
function rows( string $sql, ...$values ): array {
	global $wpdb;
	$rows = $wpdb->get_results( $values ? $wpdb->prepare( $sql, ...$values ) : $sql, ARRAY_N );
	return '' === $wpdb->last_error ? $rows : throw new RuntimeException( 'the database cannot answer a query' );
}

/**
 * Returns the rows of a query one after the other. Why: all rows of a large
 * table do not fit into the memory of PHP. Until the last row, the database
 * answers no other query on the same connection, so this one has its own.
 */
function each_row( string $sql ): Generator {
	$connection = ( new wpdb( DB_USER, DB_PASSWORD, DB_NAME, DB_HOST ) )->dbh;
	$rows       = mysqli_query( $connection, $sql, MYSQLI_USE_RESULT );
	while ( $rows && $row = mysqli_fetch_row( $rows ) ) {
		yield $row;
	}
	if ( mysqli_errno( $connection ) ) { // also when only a part of the rows came
		throw new RuntimeException( 'the database cannot answer a query' );
	}
}

/** Returns the name of a table or a column as SQL needs it. */
function quoted( string $name ): string {
	return '`' . str_replace( '`', '``', $name ) . '`';
}

/**
 * Keeps a fatal error of this program out of the PHP log, such as a query
 * that the database cannot answer. Why: the log is for the errors of the
 * copy. sitecheck sees that the program did not end well, and its checks are
 * not measured.
 */
function hide_own_fatal_errors(): void {
	error_reporting( error_reporting() & ~E_ERROR );
}

/** Returns the rows, and stops when there is none. */
function found( array $rows ): array {
	return $rows ? $rows : throw new RuntimeException( 'a query finds no row' );
}

/**
 * Opens these addresses and returns the answers by the same keys, in the
 * same order. Only four at a time, because each one needs a PHP process of
 * its own.
 */
function open_pages( array $urls, array $headers = array() ): array {
	$answers = array();
	// WordPress returns no address for a post that is missing.
	foreach ( array_chunk( array_filter( $urls ), 4, true ) as $some ) {
		$requests = array_map( fn( $url ) => array( 'url' => $url, 'headers' => $headers ), $some );
		$answers += Requests::request_multiple( $requests, array( 'timeout' => 30 ) );
	}
	return array_replace( $urls, $answers );
}

/** Says what is wrong with an opened page, or nothing. */
function page_problem( $answer, string $end = '</html>' ): string {
	// The text of PHP itself, with or without HTML.
	$php_error = '~\b(?:Warning|Notice|Deprecated|\w+ error)(?:</b>)?: [^\n]* in (?:<b>)?/[^\n]* on line (?:<b>)?\d~';
	return match ( true ) {
		false === $answer => 'is missing',
		! $answer instanceof Response => 'gives no complete answer',
		200 !== $answer->status_code => "has the status $answer->status_code",
		1 === preg_match( $php_error, $answer->body ) => 'shows a PHP error',
		// After a fatal error, WordPress can end a broken page with this text.
		str_contains( $answer->body, 'class="wp-die-message"' ) => 'shows an error of WordPress',
		! str_contains( $answer->body, $end ) => 'is not complete',
		default => '',
	};
}

/** Prints the findings by the name of the check. */
function print_findings( array $findings ): void {
	echo wp_json_encode( $findings, JSON_THROW_ON_ERROR );
}
