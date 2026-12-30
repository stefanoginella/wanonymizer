<?php
/**
 * The posts and pages, their custom fields and tags, and the old list of
 * links. A text with a name comes from planted.json, and the other texts
 * name no person.
 */

require __DIR__ . '/common.php';
require_once ABSPATH . 'wp-admin/includes/bookmark.php';

// Without a user who may write any HTML, WordPress changes the texts.
wp_set_current_user( 1 );

/** Returns a paragraph block for each text. */
function paragraphs( ...$texts ) {
	return implode( "\n\n", array_map( fn( $text ) => "<!-- wp:paragraph -->\n<p>$text</p>\n<!-- /wp:paragraph -->", $texts ) );
}

function image_block( $id, $size ) {
	return sprintf(
		'<!-- wp:image {"id":%1$d,"sizeSlug":"%2$s","linkDestination":"none"} -->
<figure class="wp-block-image size-%2$s"><img src="%3$s" alt="%4$s" class="wp-image-%1$d"/></figure>
<!-- /wp:image -->',
		$id,
		$size,
		esc_url( wp_get_attachment_image_url( $id, $size ) ),
		esc_attr( get_post_meta( $id, '_wp_attachment_image_alt', true ) )
	);
}

function mail_link( $email ) {
	return sprintf( '<a href="mailto:%1$s">%1$s</a>', $email );
}

$admin     = planted( 'user.admin.first_name' ) . ' ' . planted( 'user.admin.last_name' );
$zoe       = planted( 'user.zoe.first_name' ) . ' ' . planted( 'user.zoe.last_name' );
$reset     = planted( 'user.reset.first_name' ) . ' ' . planted( 'user.reset.last_name' );
$japan     = planted( 'user.japan.last_name' ) . ' ' . planted( 'user.japan.first_name' );
$commenter = planted( 'comment.approved.name' );

// The post with the comments.
add_post(
	10,
	harmless( 'post.title' ),
	paragraphs( 'The beds are ready for the winter.' ),
	array(
		'post_author' => 3,
		'post_date'   => '2026-11-14 10:00:00',
	)
);

// The name in the title is not Latin, so the page address is percent-encoded.
add_post(
	14,
	"A letter from $japan",
	paragraphs( "The letter of $japan came on Monday. The stamp shows a small bird." ),
	array(
		'post_author' => 2,
		'post_date'   => '2026-11-06 09:00:00',
	)
);
$fields = array(
	'contact_plain'      => planted( 'field.plain' ),
	'contact_serialized' => array(
		'name'  => $zoe,
		'email' => planted( 'field.serialized' ),
		'since' => 2009,
	),
	// WordPress serializes a text that is already serialized once more.
	'contact_double'     => serialize(
		array(
			'name'  => $japan,
			'email' => planted( 'field.double' ),
		)
	),
	'contact_json'       => wp_json_encode(
		array(
			'name'  => $zoe,
			'page'  => planted( 'user.zoe.url' ),
			'phone' => planted( 'field.json' ),
		)
	),
);
foreach ( $fields as $key => $value ) {
	must( add_post_meta( 14, $key, wp_slash( $value ) ) );
}

$tag       = must(
	wp_insert_term(
		wp_slash( planted( 'term.name' ) . ' ' . planted( 'user.zoe.last_name' ) ),
		'post_tag',
		array( 'description' => wp_slash( sprintf( 'Readings by %s. Dates: %s', $zoe, planted( 'term.description' ) ) ) )
	)
);
$zoe_tag   = with_id( 2, $tag['term_id'] );
$tag       = must( wp_insert_term( $japan, 'post_tag' ) );
$japan_tag = with_id( 3, $tag['term_id'] );

add_post(
	15,
	'An open day at the harbour',
	paragraphs(
		sprintf( '%s opens the doors at ten. Questions? Write to %s or call %s.', $admin, mail_link( planted( 'user.admin.email' ) ), planted( 'post.text.user_phone' ) ),
		sprintf( '%s shows photos of the fjord. Orders go to %s or %s.', $commenter, mail_link( planted( 'comment.approved.email' ) ), planted( 'post.text.commenter_phone' ) ),
		sprintf( 'The programme is on <a href="%s">the page of %s</a>. Please read <a href="%s">the letter</a> too.', esc_url( planted( 'user.zoe.url' ) ), esc_html( $zoe ), esc_url( get_permalink( 14 ) ) )
	) . "\n\n" . image_block( 13, 'medium' ),
	array(
		'post_author' => 2,
		'post_date'   => '2026-11-21 10:00:00',
		'tags_input'  => array( $zoe_tag, $japan_tag ),
	)
);

// A block that several pages can show. Its links are only in the attributes.
add_post(
	16,
	'Contact box',
	sprintf(
		"<!-- wp:social-links -->\n<ul class=\"wp-block-social-links\">%s\n\n%s</ul>\n<!-- /wp:social-links -->",
		get_comment_delimited_block_content( 'social-link', array( 'url' => 'mailto:' . planted( 'post.social_link.email' ), 'service' => 'mail' ), '' ),
		get_comment_delimited_block_content( 'social-link', array( 'url' => planted( 'user.zoe.url' ), 'service' => 'chain' ), '' )
	),
	array(
		'post_type' => 'wp_block',
		'post_date' => '2026-11-03 10:00:00',
	)
);
add_post(
	17,
	harmless( 'text.info' ),
	image_block( 12, 'full' ) . "\n\n" . paragraphs( 'The house is open from April to October, each day except Monday.' ) . "\n\n<!-- wp:block {\"ref\":16} /-->",
	array(
		'post_type' => 'page',
		'post_date' => '2026-11-03 11:00:00',
	)
);

$note = harmless( 'block.footnote' );
add_post(
	18,
	'The old mill',
	image_block( 11, 'large' ) . "\n\n" . paragraphs( "The wheel turns again.<sup data-fn=\"$note\" class=\"fn\"><a id=\"$note-link\" href=\"#$note\">1</a></sup>" ) . "\n\n<!-- wp:footnotes /-->",
	array(
		'post_type'  => 'page',
		'post_date'  => '2026-11-04 10:00:00',
		// The block editor writes the text in this form.
		'meta_input' => array(
			'footnotes' => json_encode(
				array(
					array(
						'content' => sprintf( '%s found the plans. Copies: %s', $zoe, mail_link( planted( 'post.footnote.email' ) ) ),
						'id'      => $note,
					),
				),
				JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE
			),
		),
	)
);

add_post(
	19,
	harmless( 'text.paris' ),
	paragraphs( 'The first café opens at six.', 'At noon, ' . harmless( 'text.accents' ) . ' is on each menu.' ),
	array(
		'post_author' => 2,
		'post_date'   => '2026-11-08 10:00:00',
	)
);

add_post(
	20,
	'The plan for the spring',
	paragraphs( 'In March, ' . harmless( 'text.rose' ) . ' moves to the south wall.' ),
	array(
		'post_author'   => 3,
		'post_date'     => '2026-11-09 10:00:00',
		'post_password' => planted( 'post.password' ),
	)
);

add_post(
	21,
	'Questions for the interview',
	paragraphs( sprintf( 'Ask %s about the first workshop: %s, %s.', $reset, mail_link( planted( 'user.reset.email' ) ), planted( 'post.draft.phone' ) ) ),
	array(
		'post_author' => 4,
		'post_date'   => '2026-11-22 10:00:00',
		'post_status' => 'draft',
	)
);

add_post(
	22,
	'Agreement with ' . planted( 'comment.waiting.name' ),
	paragraphs( sprintf( 'Signed on 2 November. Contact: %s, %s.', mail_link( planted( 'comment.waiting.email' ) ), planted( 'post.private.phone' ) ) ),
	array(
		'post_type'   => 'page',
		'post_date'   => '2026-11-05 10:00:00',
		'post_status' => 'private',
	)
);

// A post that gets another title, address, and text. WordPress keeps the
// old address, and both versions as revisions.
add_post(
	23,
	"A visit to $commenter",
	paragraphs( 'We met at the lighthouse. Write to ' . mail_link( planted( 'post.revision.email' ) ) . ' for a tour.' ),
	array(
		'post_author' => 2,
		'post_date'   => '2026-11-07 10:00:00',
	)
);
with_id( 24, wp_save_post_revision( 23 ) );
must(
	wp_update_post(
		wp_slash(
			array(
				'ID'           => 23,
				'post_title'   => 'A visit to the lighthouse',
				'post_name'    => 'a-visit-to-the-lighthouse',
				'post_content' => paragraphs( 'We met at the lighthouse. The tours start again in May.' ),
			)
		),
		true
	)
);

// Old sites have such a list. WordPress still has the table and the function.
with_id(
	1,
	wp_insert_link(
		wp_slash(
			array(
				'link_name'        => "$commenter, " . planted( 'link.name' ),
				'link_url'         => planted( 'link.url' ),
				'link_description' => "Photos by $commenter, " . planted( 'link.description' ),
				'link_notes'       => 'Phone: ' . planted( 'link.phone' ),
				'link_image'       => planted( 'link.image' ),
				'link_rss'         => planted( 'link.rss' ),
				'link_category'    => array( must( wp_insert_term( 'Blogroll', 'link_category' ) )['term_id'] ),
			)
		),
		true
	)
);
