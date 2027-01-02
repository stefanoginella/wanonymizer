<?php
/**
 * Reads the forms of WordPress, phpMyAdmin, and Adminer.
 */

/**
 * Returns the address of the form that has this field, the fields that a
 * browser sends when nobody changes them, and the method.
 */
function read_form( $html, $field ) {
	$page = new DOMDocument();
	$page->loadHTML( $html, LIBXML_NOERROR );
	$xpath = new DOMXPath( $page );
	$form  = $xpath->query( sprintf( '//form[.//*[@name="%s"]]', $field ) )->item( 0 );
	if ( ! $form ) {
		throw new Exception( "the page has no form with the field $field" );
	}

	// Without a selected option, a browser sends the first one.
	$sent  = $xpath->query(
		'.//input[@name][not(@type="submit" or @type="button")][not(@type="checkbox" or @type="radio") or @checked]
		| .//textarea[@name]
		| .//select[@name]//option[@selected]
		| .//select[@name][not(@multiple)][not(.//option[@selected])]/descendant::option[1]',
		$form
	);
	$pairs = array();
	foreach ( $sent as $node ) {
		$owner = $xpath->query( 'ancestor-or-self::*[self::input or self::textarea or self::select][1]', $node )->item( 0 );
		if ( $owner->hasAttribute( 'disabled' ) ) {
			continue;
		}
		if ( $node->hasAttribute( 'value' ) ) {
			$value = $node->getAttribute( 'value' );
		} else {
			$value = $node->hasAttribute( 'checked' ) ? 'on' : $node->textContent;
		}
		$pairs[] = rawurlencode( $owner->getAttribute( 'name' ) ) . '=' . rawurlencode( $value );
	}
	parse_str( implode( '&', $pairs ), $fields );
	return array( $form->getAttribute( 'action' ), $fields, strtoupper( $form->getAttribute( 'method' ) ?: 'get' ) );
}
