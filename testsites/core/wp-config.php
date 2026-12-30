<?php
/**
 * The settings of the core test site. The database values are those of
 * compose.yaml, which also sets the two variables.
 */

define( 'DB_NAME', 'wordpress' );
define( 'DB_USER', 'wordpress' );
define( 'DB_PASSWORD', 'local-site-word' );
define( 'DB_HOST', getenv( 'SITE_SERVER' ) );
define( 'DB_CHARSET', getenv( 'SITE_CHARSET' ) );
define( 'DB_COLLATE', '' );

$table_prefix = 'wp_';

// The keys and salts are left out on purpose. WordPress then makes them and
// stores them in the options, as on some old sites.

if ( ! defined( 'ABSPATH' ) ) {
	define( 'ABSPATH', __DIR__ . '/' );
}

require_once ABSPATH . 'wp-settings.php';
