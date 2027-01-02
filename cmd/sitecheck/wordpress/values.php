<?php
/**
 * The check of the serialized and the JSON values. The arguments are the name
 * of the database with the unchanged export, and the list of the expected
 * changes of the site as JSON, or an empty text when the site has none.
 *
 * It uses only the small part of WordPress that reads the database. The rest
 * repairs some values when it starts, such as a broken list of its tasks.
 */

define( 'SHORTINIT', true );
require '/var/www/html/wp-load.php';
hide_own_fatal_errors();

/**
 * Returns the form of a text and what PHP reads from it, or null when it is
 * only a text. In JSON, only a list or an object counts, because each number
 * is JSON too.
 */
function read_value( $text ): ?array {
	if ( ! is_string( $text ) ) {
		return null;
	}
	if ( is_serialized( $text ) ) {
		$text  = trim( $text );
		$value = @unserialize( $text, array( 'allowed_classes' => false ) );
		return false === $value && 'b:0;' !== $text ? null : array( 'serialized', $value );
	}
	$value = json_decode( $text, true );
	return is_array( $value ) ? array( 'JSON', $value ) : null;
}

/**
 * Returns the SQL that tells if the list of expected changes names a cell. A
 * pattern of the list fits in any letter case, and a * in it is any text.
 */
function is_expected( array $changes, string $table, string $column ): string {
	$entries = array( '0' );
	foreach ( $changes as $change ) {
		if ( $GLOBALS['wpdb']->prefix . $change['table'] !== $table || $change['column'] !== $column ) {
			continue;
		}
		$parts = array( '1' );
		foreach ( $change['where'] ?? array() as $name => $text ) {
			$text    = strtr( $text, array( '\\' => '\\\\', '%' => '\%', '_' => '\_', '*' => '%' ) );
			$parts[] = 'old.' . quoted( $name ) . " LIKE '" . mysqli_real_escape_string( $GLOBALS['wpdb']->dbh, $text ) . "'";
		}
		$entries[] = implode( ' AND ', $parts );
	}
	return '(' . implode( ' OR ', $entries ) . ')';
}

/**
 * Says what is wrong with a changed value, or nothing: PHP can read it, and
 * each value inside it, in the same form as the unchanged one. When the list
 * names the cell, an empty value is right too. It adds the number of these
 * values to the last argument.
 */
function value_problem( $old, $new, bool $expected, int &$looked ): string {
	$read = read_value( $old );
	if ( $read ) {
		++$looked;
		if ( $expected && '' === $new ) {
			return '';
		}
		list( $form, $old ) = $read;
		$read               = read_value( $new );
		if ( ! $read || $form !== $read[0] ) {
			return "PHP cannot read a $form value";
		}
		return value_problem( $old, $read[1], $expected, $looked );
	}

	$old = is_object( $old ) ? (array) $old : $old;
	$new = is_object( $new ) ? (array) $new : $new;
	if ( ! is_array( $old ) ) {
		return '';
	}
	if ( ! is_array( $new ) ) {
		return 'a list is no list any more';
	}
	// A key can hold a secret, so it can be another one now. Then the
	// position tells which values belong together.
	if ( count( $old ) === count( $new ) ) {
		$old = array_values( $old );
		$new = array_values( $new );
	}
	// An entry that is gone is no problem.
	foreach ( array_intersect_key( $old, $new ) as $key => $value ) {
		$problem = value_problem( $value, $new[ $key ], $expected, $looked );
		if ( $problem ) {
			return $problem;
		}
	}
	return '';
}

/**
 * Compares each cell that can hold a text, by the primary key of its row. A
 * row that is gone is no problem. Without a primary key, nothing tells which
 * rows belong together.
 */
function check_values( string $unchanged, array $changes ): Finding {
	$finding = new Finding();
	$columns = rows(
		"SELECT TABLE_NAME, COLUMN_NAME, old.COLUMN_KEY, old.DATA_TYPE
		FROM information_schema.COLUMNS old JOIN information_schema.COLUMNS new USING (TABLE_NAME, COLUMN_NAME)
		WHERE old.TABLE_SCHEMA = %s AND new.TABLE_SCHEMA = %s
			AND (old.COLUMN_KEY = 'PRI' OR old.DATA_TYPE REGEXP 'char|text|blob|binary|json')
		ORDER BY TABLE_NAME, old.ORDINAL_POSITION",
		$unchanged,
		DB_NAME
	);
	$tables  = array();
	$text_id = array(); // the tables with a text in the primary key
	foreach ( $columns as list( $table, $column, $key, $type ) ) {
		$tables[ $table ][ 'PRI' === $key ? 'keys' : 'texts' ][] = $column;
		if ( 'PRI' === $key && ! preg_match( '/^(tiny|small|medium|big)?int$/', $type ) ) {
			$text_id[ $table ] = true;
		}
	}
	$no_key = array(); // the tables with rows that nothing can compare
	foreach ( $tables as $table => $columns ) {
		$name = preg_replace( "/^{$GLOBALS['wpdb']->prefix}/", '', $table );
		$new  = quoted( $table );
		if ( empty( $columns['texts'] ) ) {
			continue;
		}
		if ( empty( $columns['keys'] ) ) {
			if ( rows( "SELECT 1 FROM $new LIMIT 1" ) ) {
				$no_key[] = $name;
			}
			continue;
		}
		$keys = implode( ', ', array_map( 'quoted', $columns['keys'] ) );
		// A text in the key can be personal data, such as an email.
		$id    = isset( $text_id[ $table ] ) ? "''" : "CONCAT(' ', CONCAT_WS(' ', $keys))";
		$texts = implode( ', ', array_map( fn( $column ) => 'old.' . quoted( $column ) . ', new.' . quoted( $column ) . ', ' . is_expected( $changes, $table, $column ), $columns['texts'] ) );
		foreach ( each_row( "SELECT $id, $texts FROM " . quoted( $unchanged ) . ".$new old JOIN $new new USING ($keys)" ) as $row ) {
			$row_id = array_shift( $row );
			foreach ( array_chunk( $row, 3 ) as $i => list( $old_text, $new_text, $expected ) ) {
				$problem = value_problem( $old_text, $new_text, (bool) $expected, $finding->looked );
				if ( $problem ) {
					$finding->problems[] = "$name$row_id ({$columns['texts'][ $i ]}): $problem";
				}
			}
		}
	}
	$finding->problems = array_values( array_unique( $finding->problems ) );
	if ( $no_key ) {
		$finding->skipped = 'sitecheck cannot compare the rows of these tables, because they have no primary key: ' . implode( ', ', $no_key );
	}
	return $finding;
}

print_findings( array( 'readable values' => check_values( $argv[1], json_decode( $argv[2], true )['changes'] ?? array() ) ) );
