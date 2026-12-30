<?php
/**
 * The posts. Each one gets a fixed ID, because the lists name a post by it.
 */

require __DIR__ . '/common.php';

must(
	wp_insert_post(
		wp_slash(
			array(
				'import_id'    => 10,
				'post_author'  => 3,
				'post_date'    => '2026-11-14 10:00:00',
				'post_status'  => 'publish',
				'post_title'   => 'A long weekend in the garden',
				'post_content' => "<!-- wp:paragraph -->\n<p>The beds are ready for the winter.</p>\n<!-- /wp:paragraph -->",
			)
		),
		true
	)
);
