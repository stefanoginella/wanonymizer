<?php
/**
 * The comments, and the blocked words. The lists name a comment by the ID,
 * so the order must stay. The first one comes from WordPress itself.
 */

require __DIR__ . '/common.php';

const POST = 10; // of posts.php

// For a mail, WordPress looks up the name of the address of each comment.
// Without a network, that takes seconds.
add_filter( 'notify_moderator', '__return_false' );
add_filter( 'notify_post_author', '__return_false' );

/** Adds a comment as the form below a post does, and returns its ID. */
function add_comment( $fields ) {
	return must( wp_new_comment( wp_slash( array( 'comment_post_ID' => POST ) + $fields ), true ) );
}

// Three people: the comment in the trash is by the author of the approved
// one, with another address and on another device.
$texts = array(
	'approved' => 'We did the same last week. It took us two days.',
	'waiting'  => 'Which tools did you use for the hedge?',
	'spam'     => 'Great post! Visit my page for cheap offers.',
	'trash'    => 'I wrote this one twice, sorry.',
);
$day   = 15;
foreach ( $texts as $status => $text ) {
	$date = '2026-11-' . $day++ . ' 09:30:00';
	$id   = add_comment(
		array(
			'comment_author'       => planted( "comment.$status.name" ),
			'comment_author_email' => planted( "comment.$status.email" ),
			'comment_author_url'   => planted( "comment.$status.url" ),
			'comment_author_IP'    => planted( "comment.$status.ip" ),
			'comment_agent'        => planted( "comment.$status.agent" ),
			'comment_content'      => $text,
			'comment_date'         => $date,
			'comment_date_gmt'     => get_gmt_from_date( $date ),
		)
	);
	// WordPress holds the first comment of a person, so each one waits now.
	match ( $status ) {
		'approved' => must( wp_set_comment_status( $id, 'approve' ) ),
		'waiting'  => null,
		'spam'     => must( wp_spam_comment( $id ) ),
		'trash'    => must( wp_trash_comment( $id ) ),
	};
	$state = wp_get_comment_status( $id );
	if ( $state !== ( 'waiting' === $status ? 'unapproved' : $status ) ) {
		throw new Exception( "the $status comment has the state $state" );
	}
}

// A note of the block editor, which mentions the author of the post, and
// the answer of the author with an emoji. "2764" is the heart.
$author                 = get_userdata( get_post( POST )->post_author );
$_SERVER['REMOTE_ADDR'] = planted( 'comment.note.ip' );
$note                   = rest_post(
	get_user_by( 'login', planted( 'user.zoe.login' ) )->ID,
	'/wp/v2/comments',
	array(
		'post'              => POST,
		'type'              => 'note',
		'status'            => 'hold',
		'content'           => "<span class=\"wp-note-mention user-$author->ID\">@$author->display_name</span> Can you add a photo here?",
		'author_user_agent' => planted( 'comment.note.agent' ),
		'date'              => '2026-11-14T11:00:00',
	)
);
$_SERVER['REMOTE_ADDR'] = planted( 'comment.reaction.ip' );
rest_post(
	$author->ID,
	'/wp/v2/comments',
	array(
		'post'              => POST,
		'type'              => 'reaction',
		'parent'            => $note['id'],
		'content'           => '2764',
		'author_user_agent' => planted( 'comment.reaction.agent' ),
		'date'              => '2026-11-14T11:20:00',
	)
);

// The fields that WordPress fills when another blog links to the post.
$pingback = add_comment(
	array(
		'comment_type'         => 'pingback',
		'comment_author'       => 'Garden notes of the week',
		'comment_author_email' => '',
		'comment_author_url'   => planted( 'comment.pingback.url' ),
		'comment_author_IP'    => planted( 'comment.pingback.ip' ),
		'comment_agent'        => 'The Incutio XML-RPC PHP Library -- WordPress/7.1.5',
		'comment_content'      => '[&#8230;] a good read about a garden in autumn [&#8230;]',
		'comment_date'         => '2026-11-20 08:00:00',
		'comment_date_gmt'     => '2026-11-20 07:00:00',
	)
);
must( wp_set_comment_status( $pingback, 'approve' ) );

// After the comments, because WordPress moves a comment that matches to the
// trash.
update_option(
	'disallowed_keys',
	implode( "\n", array( 'casino', planted( 'setting.blocked_email' ), planted( 'setting.blocked_ip' ) ) )
);
update_option( 'moderation_keys', "lottery\n" . planted( 'setting.moderated_name' ) );
