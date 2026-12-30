<?php
/**
 * The checks that only read. The arguments are the name of the database with
 * the unchanged export, and the IDs of the images that are named after a
 * person.
 */

hide_own_fatal_errors();

// The start of a table name in each of the two databases.
define( 'UNCHANGED', $args[0] . '.' . $GLOBALS['wpdb']->prefix );
define( 'CHANGED', DB_NAME . '.' . $GLOBALS['wpdb']->prefix );

/** WordPress asks for a database update when the two numbers differ. */
function check_update(): Finding {
	$finding = new Finding( 1 );
	if ( (int) get_option( 'db_version' ) !== $GLOBALS['wp_db_version'] ) {
		$finding->problems[] = 'WordPress asks for a database update';
	}
	return $finding;
}

/** Returns the name of each block, after the names of the blocks around it. */
function block_names( array $blocks, string $around = '' ): array {
	$names = array();
	foreach ( $blocks as $block ) {
		if ( null === $block['blockName'] ) {
			continue; // a text between two blocks
		}
		$name    = $around . $block['blockName'];
		$names[] = null === $block['attrs'] ? "$name with settings that PHP cannot read" : $name;
		$names   = array_merge( $names, block_names( $block['innerBlocks'], "$name " ) );
	}
	return $names;
}

/** Returns how many addresses in a text have this host, also as JSON. */
function count_addresses( string $text, string $host ): int {
	return preg_match_all( '~/\\\\?/' . preg_quote( $host, '~' ) . '(?!-|\.?\w)~i', $text );
}

/**
 * Compares the texts of all posts, also of the menus and of the parts of the
 * theme. The blocks are the first finding. The second one gets the addresses
 * of the site: check_links opens only those that still have its host. An
 * address of a person can change, but only its path when it is on the site.
 */
function check_texts( Finding $blocks, Finding $links ): void {
	$host = wp_parse_url( home_url(), PHP_URL_HOST );
	foreach ( each_row( 'SELECT ID, old.post_content, new.post_content FROM ' . UNCHANGED . 'posts old JOIN ' . CHANGED . 'posts new USING (ID) ORDER BY ID' ) as list( $id, $old, $new ) ) {
		$names           = block_names( parse_blocks( $old ) );
		$blocks->looked += count( $names );
		if ( block_names( parse_blocks( $new ) ) !== $names ) {
			$blocks->problems[] = "posts $id: the names or the order of the blocks changed, or PHP cannot read their settings";
		}
		if ( count_addresses( $new, $host ) < count_addresses( $old, $host ) ) {
			$links->problems[] = "posts $id: an address of the site is missing, or has another host";
		}
	}
}

/** Returns the title that WordPress makes from these parts. */
function document_title( string ...$parts ): string {
	$separator = apply_filters( 'document_title_separator', '-' );
	$title     = apply_filters( 'document_title', implode( " $separator ", array_filter( $parts ) ) );
	return html_entity_decode( $title, ENT_QUOTES | ENT_HTML5 );
}

/**
 * Returns the pages that a visitor opens, by a name for the output: the
 * address, the title, and texts that the page must hold, each with the
 * problem when it does not.
 *
 * The unchanged export tells which pages there are, because the tool changes
 * no ID. The addresses come from the copy, because they can hold a name. The
 * titles come from the unchanged export, except that of the author.
 */
function visitor_pages(): array {
	$posts     = UNCHANGED . 'posts';
	$comments  = UNCHANGED . 'comments';
	$options   = UNCHANGED . 'options';
	$published = "post_status = 'publish' AND post_password = ''";

	list( $site )       = found( rows( "SELECT option_value FROM $options WHERE option_name = 'blogname'" ) )[0];
	list( $id, $title )  = found( rows( "SELECT ID, post_title FROM $posts WHERE $published AND post_type = 'post' AND comment_count > 0 ORDER BY comment_count DESC, ID LIMIT 1" ) )[0];
	list( $author )     = found( rows( "SELECT post_author FROM $posts WHERE $published AND post_type = 'post' GROUP BY post_author ORDER BY COUNT(*) DESC, post_author LIMIT 1" ) )[0];
	$static_pages       = found( rows( "SELECT ID, post_title FROM $posts WHERE $published AND post_type = 'page' ORDER BY ID LIMIT 10" ) );
	$shown              = array();
	foreach ( found( rows( "SELECT comment_ID FROM $comments WHERE comment_post_ID = %d AND comment_approved = '1' AND comment_type IN ('', 'comment') ORDER BY comment_ID LIMIT 10", $id ) ) as list( $comment ) ) {
		$shown[ "id=\"comment-$comment\"" ] = "does not show the comment $comment";
	}

	$home  = document_title( $site, get_option( 'blogdescription' ) );
	$pages = array(
		'the home page' => array( home_url( '/' ), $home, array() ),
		"the post $id"  => array( get_permalink( $id ), document_title( $title, $site ), $shown ),
	);
	foreach ( $static_pages as list( $page, $title ) ) {
		$pages[ "the page $page" ] = array( get_permalink( $page ), document_title( $title, $site ), array() );
	}
	$name  = get_userdata( $author )->display_name ?? '';
	$words = get_post_field( 'post_title', $id );
	return $pages + array(
		"the page of the author $author" => array( get_author_posts_url( $author ), document_title( $name, $site ), array() ),
		'the search'                     => array(
			home_url( '/?s=' . rawurlencode( $words ) ),
			document_title( sprintf( __( 'Search Results for &#8220;%s&#8221;' ), esc_attr( $words ) ), $site ),
			array( esc_url( get_permalink( $id ) ) => "does not find the post $id" ),
		),
		'the feed'                       => array( get_feed_link(), $home, array() ),
	);
}

/** Returns the title of an opened page or feed. */
function title_of( Response $answer ): string {
	if ( str_contains( $answer->body, '</rss>' ) ) {
		$feed = simplexml_load_string( $answer->body, options: LIBXML_NOERROR | LIBXML_NOWARNING );
		return html_entity_decode( (string) ( $feed->channel->title ?? '' ), ENT_QUOTES | ENT_HTML5 );
	}
	$tags = new WP_HTML_Tag_Processor( $answer->body );
	return $tags->next_tag( 'title' ) ? trim( $tags->get_modifiable_text() ) : '';
}

/** Looks at the opened pages. */
function check_pages( array $pages, array $answers ): Finding {
	$finding = new Finding();
	foreach ( $pages as $name => list( , $title, $shows ) ) {
		++$finding->looked;
		$answer  = $answers[ $name ];
		$problem = page_problem( $answer, 'the feed' === $name ? '</rss>' : '</html>' );
		if ( ! $problem && title_of( $answer ) !== $title ) {
			$problem = 'has another title';
		}
		foreach ( $shows as $text => $missing ) {
			$problem = $problem ? $problem : ( str_contains( $answer->body, $text ) ? '' : $missing );
		}
		if ( $problem ) {
			$finding->problems[] = "$name $problem";
		}
	}
	return $finding;
}

/** Returns the addresses in the attributes of a tag, each with its attribute. */
function addresses_of( WP_HTML_Tag_Processor $tags ): array {
	$found = array();
	foreach ( array( 'href', 'src' ) as $attribute ) {
		$value = $tags->get_attribute( $attribute );
		if ( is_string( $value ) ) {
			$found[] = array( trim( $value ), $attribute );
		}
	}
	// Each part is an address and a size, such as "/beach.jpg 1024w".
	foreach ( preg_split( '/,\s+/', (string) $tags->get_attribute( 'srcset' ), -1, PREG_SPLIT_NO_EMPTY ) as $part ) {
		$found[] = array( strtok( trim( $part ), " \t\n" ), 'srcset' );
	}
	return $found;
}

/**
 * Opens each link and each image of the site itself on these pages. It
 * leaves out the images with these IDs: the tool changes the name of such an
 * image, but not its file.
 */
function check_links( array $answers, array $left_out ): Finding {
	$host  = wp_parse_url( home_url(), PHP_URL_HOST );
	$links = array(); // by address: the first place that has it
	foreach ( $answers as $page => $answer ) {
		if ( ! $answer instanceof Response ) {
			continue;
		}
		$tags    = new WP_HTML_Tag_Processor( $answer->body );
		$numbers = array();
		while ( $tags->next_tag() ) {
			$tag             = strtolower( $tags->get_tag() );
			$numbers[ $tag ] = 1 + ( $numbers[ $tag ] ?? 0 );
			if ( 'img' === $tag && array_filter( $left_out, fn( $id ) => $tags->has_class( "wp-image-$id" ) ) ) {
				continue;
			}
			foreach ( addresses_of( $tags ) as list( $address, $attribute ) ) {
				$address = strtok( WP_Http::make_absolute_url( $address, $answer->url ), '#' );
				if ( wp_parse_url( $address, PHP_URL_HOST ) === $host ) {
					$links[ $address ] ??= array( "$tag {$numbers[ $tag ]} on $page ($attribute)", 'img' === $tag );
				}
			}
		}
	}

	$finding   = new Finding( count( $links ) );
	$addresses = array_keys( $links );
	foreach ( open_pages( array_combine( $addresses, $addresses ) ) as $address => $answer ) {
		list( $place, $is_image ) = $links[ $address ];
		if ( ! $answer instanceof Response ) {
			$finding->problems[] = "$place gives no complete answer";
		} elseif ( 200 !== $answer->status_code ) {
			$finding->problems[] = "$place has the status $answer->status_code";
		} elseif ( $is_image && ! str_starts_with( (string) $answer->headers['content-type'], 'image/' ) ) {
			$finding->problems[] = "$place is no image";
		}
	}
	return $finding;
}

/** The REST API returns each published post. */
function check_rest_api(): Finding {
	$ids     = array_map( 'intval', array_column( rows( 'SELECT ID FROM ' . UNCHANGED . "posts WHERE post_type = 'post' AND post_status = 'publish' ORDER BY ID LIMIT 100" ), 0 ) );
	$url     = add_query_arg( array( 'per_page' => 100, 'orderby' => 'id', 'order' => 'asc' ), rest_url( 'wp/v2/posts' ) );
	$answer  = open_pages( array( $url ) )[0];
	$problem = page_problem( $answer, ']' );
	if ( ! $problem ) {
		$posts   = json_decode( $answer->body, true );
		$problem = is_array( $posts ) && array_column( $posts, 'id' ) === $ids ? '' : 'does not return each post';
	}
	return new Finding( count( $ids ), $problem ? array( "the list of the posts $problem" ) : array() );
}

// The check of the PHP log looks for this warning. Without it, an empty log
// would not tell if PHP writes to it.
$test = '/sitecheck-log-test.php';
file_put_contents( ABSPATH . $test, "<?php require 'wp-load.php'; trigger_error( 'sitecheck tests the log', E_USER_WARNING );" );
open_pages( array( site_url( $test ) ) );
unlink( ABSPATH . $test );

$pages   = visitor_pages();
$answers = open_pages( array_map( fn( $page ) => $page[0], $pages ) );
$blocks  = new Finding();
$links   = check_links( $answers, array_slice( $args, 1 ) );
check_texts( $blocks, $links );
print_findings(
	array(
		'start'            => check_update(),
		'blocks'           => $blocks,
		'pages'            => check_pages( $pages, $answers ),
		'links and images' => $links,
		'rest api'         => check_rest_api(),
	)
);
