<?php
/**
 * The settings, the widgets, a scheduled task, the secrets that are settings,
 * and a failed update.
 */

require __DIR__ . '/common.php';

/** Answers the next requests to other sites with a feed of this site. */
function answer_with_feed( $link ) {
	answer_requests( "<rss version=\"2.0\"><channel><title>News</title><link>$link</link><description>All news</description></channel></rss>", 'application/rss+xml' );
}

/** Adds a widget as the page of the widgets does. */
function add_widget( $type, $settings ) {
	rest_post(
		1,
		'/wp/v2/widgets',
		array(
			'id_base'  => $type,
			'sidebar'  => 'wp_inactive_widgets',
			'instance' => array( 'raw' => $settings ),
		)
	);
}

update_option( 'blogname', harmless( 'setting.site_title' ) );
update_option( 'timezone_string', harmless( 'setting.time_zone' ) );
$GLOBALS['wp_rewrite']->set_permalink_structure( harmless( 'setting.permalinks' ) );
flush_rewrite_rules();

update_option( 'admin_email', planted( 'setting.admin_email' ) );
update_option( 'mailserver_login', planted( 'setting.mail_login' ) );
update_option( 'mailserver_pass', planted( 'setting.mail_password' ) );

// Settings as a plugin that no pack knows can have them. They look like
// personal data, and are none.
update_option( 'email', harmless( 'setting.email' ) );
update_option( 'phone_format', harmless( 'setting.phone_format' ) );
update_option(
	'sales_report',
	array(
		'amount'     => harmless( 'report.amount' ),
		'position'   => harmless( 'report.map_position' ),
		'last_order' => harmless( 'report.order' ),
		'version'    => harmless( 'report.version' ),
		'sent'       => (int) harmless( 'report.time' ),
	)
);

must( wp_schedule_event( (int) harmless( 'task.time' ), 'weekly', 'send_sales_report', array( planted( 'setting.cron_email' ) ), true ) );

// The theme has no sidebar, so the widgets are among the inactive ones.
$widgets = array(
	'text'  => array(
		'title' => 'Contact',
		'text'  => sprintf( '<a href="mailto:%1$s">%1$s</a>, %2$s', planted( 'setting.text_widget.email' ), planted( 'setting.text_widget.phone' ) ),
	),
	'block' => array(
		'content' => serialize_blocks(
			array(
				array(
					'blockName'    => 'core/social-link',
					'attrs'        => array(
						'url'     => 'mailto:' . planted( 'setting.block_widget.email' ),
						'service' => 'mail',
					),
					'innerContent' => array(),
				),
				array(
					'blockName'    => 'core/paragraph',
					'attrs'        => array(),
					'innerContent' => array( '<p>' . planted( 'setting.block_widget.phone' ) . '</p>' ),
				),
			)
		),
	),
	'rss'   => array(
		'title' => 'News',
		'url'   => 'https://news.example.net/feed?token=' . planted( 'setting.rss_token' ),
		'items' => 10,
	),
);
answer_with_feed( planted( 'setting.rss_link' ) );
foreach ( $widgets as $type => $settings ) {
	add_widget( $type, $settings );
}

// Up to WordPress 3.7, an administrator could change the two feeds of the
// dashboard, and the option is still there on an updated site. This is the
// function that made its settings then, and it stays in WordPress 7.2.
$feed = array(
	'title'        => 'WordPress Blog',
	'url'          => 'https://blog.example.net/feed?token=' . planted( 'setting.dashboard_feed.token' ),
	'items'        => 2,
	'show_summary' => 1,
	'show_date'    => 1,
);
answer_with_feed( planted( 'setting.dashboard_feed.link' ) );
$feeds = array( 'dashboard_primary' => wp_widget_rss_process( $feed ) + array( 'number' => 1 ) );

// A page that is no feed, as after the end of a token. WordPress stores the
// error, and it names the address.
answer_requests( '<title>Sign in</title>', 'text/html' );
add_widget(
	'rss',
	array(
		'title' => 'Notices',
		'url'   => 'https://notices.example.net/feed?token=' . planted( 'setting.rss_error_token' ),
		'items' => 5,
	)
);
$feed['title']                = 'Notices';
$feed['url']                  ='https://notices.example.net/feed?token=' . planted( 'setting.dashboard_feed.error_token' );
$feeds['dashboard_secondary'] = wp_widget_rss_process( $feed ) + array( 'number' => 1 );
foreach ( array( get_option( 'widget_rss' )[3], $feeds['dashboard_secondary'] ) as $settings ) {
	if ( ! str_contains( $settings['error'], $settings['url'] ) ) {
		throw new Exception( 'the error of a feed does not name its address' );
	}
}
update_option( 'dashboard_widget_options', $feeds, false );

// The form that WordPress shows when it cannot write files itself. It
// stores all fields except the password.
require_once ABSPATH . 'wp-admin/includes/file.php';
$_POST = wp_slash(
	array(
		'hostname'        => planted( 'setting.ftp.host' ),
		'username'        => planted( 'setting.ftp.login' ),
		'password'        => wp_generate_password(),
		'connection_type' => 'ftp',
		'_fs_nonce'       => wp_create_nonce( 'filesystem-credentials' ),
	)
);
must( request_filesystem_credentials( '', 'ftpext' ) );

update_option( 'connectors_ai_anthropic_api_key', planted( 'secret.ai.anthropic' ) );
update_option( 'connectors_ai_google_api_key', planted( 'secret.ai.google' ) );
update_option( 'connectors_ai_openai_api_key', planted( 'secret.ai.openai' ) );
update_option( 'wordpress_api_key', planted( 'secret.akismet' ) ); // Akismet

// A plugin can add a service that needs a login. WordPress asks the plugins
// for their services before this script runs, so here it asks again.
$service = array(
	'name'           => 'Made-up mail',
	'type'           => 'mail_service',
	'authentication' => array( 'method' => 'application_password' ),
);
add_action( 'wp_connectors_init', fn( $registry ) => must( $registry->register( 'made-up', $service ) ) );
do_action( 'wp_connectors_init', WP_Connector_Registry::get_instance() );
_wp_register_default_connector_settings();
$login = array( 'username' => planted( 'secret.connector.login' ), 'password' => planted( 'secret.connector.password' ) );
rest_post( 1, '/wp/v2/settings', array( 'connectors_mail_service_made_up_application_password' => $login ) );

// The first one is for a plugin that asks for a salt of its own, and the
// others are for the recovery mode. WordPress makes a key only when it is
// missing, so it keeps these.
update_option( 'secret_key', planted( 'secret.key' ) );
update_option( 'recovery_mode_auth_key', planted( 'secret.recovery_mode.key' ) );
update_option( 'recovery_mode_auth_salt', planted( 'secret.recovery_mode.salt' ) );

// WordPress makes a key and a salt when something asks for them.
foreach ( array( 'auth', 'secure_auth', 'logged_in', 'nonce' ) as $scheme ) {
	wp_salt( $scheme );
}

// WordPress sends this key to the administrator after a fatal PHP error.
$recovery = new WP_Recovery_Mode_Key_Service();
$recovery->generate_and_store_recovery_mode_key( $recovery->generate_recovery_mode_token() );

// An update of WordPress that could not write a file. WordPress stores the
// error, and the email that it wrote to. The function is protected, and a real
// update would need the internet.
require_once ABSPATH . 'wp-admin/includes/admin.php';
require_once ABSPATH . 'wp-admin/includes/class-wp-upgrader.php';
$update = array(
	'item'   => (object) array(
		'response' => 'autoupdate',
		'version'  => '7.2.9',
		'current'  => '7.2.9',
	),
	'result' => new WP_Error( 'copy_failed_copy_dir', 'Could not copy file.', planted( 'error.update.path' ) . '/wp-admin/about.php' ),
);
( new ReflectionMethod( 'WP_Automatic_Updater', 'after_core_update' ) )->invoke( new WP_Automatic_Updater(), (object) $update );

// The editor for the files of a theme keeps the paths of the last files.
update_recently_edited( planted( 'setting.edited_path' ) . '/wp-content/themes/ipsum/style.css' );
