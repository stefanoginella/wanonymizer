<?php
/**
 * The menu, the header that shows it on each page, and a font.
 */

require __DIR__ . '/common.php';

wp_set_current_user( 1 );

// A menu of an old theme, and the same menu as blocks. WordPress makes the
// blocks when a site changes to a block theme.
$menu = must( wp_create_nav_menu( 'Main menu' ) );
with_id(
	26,
	wp_update_nav_menu_item(
		$menu,
		0,
		array(
			'menu-item-type'      => 'post_type',
			'menu-item-object'    => 'page',
			'menu-item-object-id' => 18,
			'menu-item-status'    => 'publish',
		)
	)
);
$links = array(
	27 => array( 'Write to ' . planted( 'user.admin.first_name' ) . ' ' . planted( 'user.admin.last_name' ), 'mailto:' . planted( 'menu.email' ) ),
	28 => array( 'Call us', 'tel:' . planted( 'menu.phone' ) ),
);
foreach ( $links as $id => list( $title, $url ) ) {
	with_id(
		$id,
		wp_update_nav_menu_item(
			$menu,
			0,
			wp_slash(
				array(
					'menu-item-title'  => $title,
					'menu-item-url'    => $url,
					'menu-item-status' => 'publish',
				)
			)
		)
	);
}
add_post(
	30,
	'Main menu',
	must( WP_Classic_To_Block_Menu_Converter::convert( wp_get_nav_menu_object( $menu ) ) ),
	array( 'post_type' => 'wp_navigation' )
);

// The header of the theme, changed as in the site editor: it names the menu.
$header = WP_Block_Patterns_Registry::get_instance()->get_registered( 'ipsum/header-default' )['content'];
$header = str_replace( '<!-- wp:navigation {', '<!-- wp:navigation ' . harmless( 'block.menu' ) . ',', $header, $changed );
if ( 1 !== $changed ) {
	throw new Exception( 'the header of the theme has no menu, or more than one' );
}
rest_post( 1, '/wp/v2/template-parts/ipsum//header', array( 'content' => $header ) );

// The name of the font looks like the name of a person.
$font = array(
	'name'       => harmless( 'font.name' ),
	'slug'       => 'playfair-display',
	'fontFamily' => '"' . harmless( 'font.name' ) . '", serif',
);
rest_post( 1, '/wp/v2/font-families', array( 'font_family_settings' => wp_json_encode( $font ) ) );
rest_post(
	1,
	'/wp/v2/global-styles/' . must( WP_Theme_JSON_Resolver::get_user_global_styles_post_id() ),
	array(
		'settings' => array( 'typography' => array( 'fontFamilies' => array( 'custom' => array( $font ) ) ) ),
		'styles'   => array( 'elements' => array( 'heading' => array( 'typography' => array( 'fontFamily' => 'var:preset|font-family|playfair-display' ) ) ) ),
	)
);
