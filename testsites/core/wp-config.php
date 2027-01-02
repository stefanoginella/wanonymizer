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

// Without HTTPS, only this type of site can have an application password.
// It also turns the debug mode of WordPress on, so that is turned off here.
define( 'WP_ENVIRONMENT_TYPE', 'local' );
define( 'WP_DEBUG', false );

// A request of a page starts no scheduled task. Why: a task can change the
// data between two steps of the build, or during a check.
define( 'DISABLE_WP_CRON', true );

if ( ! defined( 'ABSPATH' ) ) {
	define( 'ABSPATH', __DIR__ . '/' );
}

require_once ABSPATH . 'wp-settings.php';
