<?php
/**
 * The images and a sound file. This file makes them itself, so that the
 * texts inside the files also come from the lists. The images have few
 * colors, so they are small. WordPress makes the smaller sizes, such as
 * beach-1024x1024.jpg.
 */

require __DIR__ . '/common.php';
require_once ABSPATH . 'wp-admin/includes/file.php';
require_once ABSPATH . 'wp-admin/includes/image.php';
require_once ABSPATH . 'wp-admin/includes/media.php';
require_once ABSPATH . 'wp-admin/includes/post.php';

wp_set_current_user( 1 );
add_filter( 'image_save_progressive', '__return_true' ); // smaller files

/** Draws the sky above the ground, and returns the image. */
function draw( $width, $height, $sky, $ground ) {
	$image = imagecreatetruecolor( $width, $height );
	imagefill( $image, 0, 0, imagecolorallocate( $image, ...$sky ) );
	imagefilledrectangle( $image, 0, intdiv( $height, 2 ), $width, $height, imagecolorallocate( $image, ...$ground ) );
	imageinterlace( $image, true );
	return $image;
}

// The types of EXIF data.
const EXIF_TEXT     = 2;
const EXIF_NUMBER   = 4;
const EXIF_FRACTION = 5;

/**
 * Returns a table of EXIF data that begins at this place. Each entry has a
 * type, a count, and its bytes. More than four bytes go behind the table.
 */
function exif_table( $start, $entries ) {
	$table  = pack( 'v', count( $entries ) );
	$behind = '';
	$end    = $start + 2 + 12 * count( $entries ) + 4;
	foreach ( $entries as $tag => list( $type, $count, $bytes ) ) {
		if ( strlen( $bytes ) > 4 ) {
			$place   = pack( 'V', $end + strlen( $behind ) );
			$behind .= $bytes;
			$bytes   = $place;
		}
		$table .= pack( 'vvV', $tag, $type, $count ) . str_pad( $bytes, 4, "\0" );
	}
	return $table . pack( 'V', 0 ) . $behind;
}

/** Puts a part with this data (APP1) at the start of a JPEG file. */
function add_part( $file, $data ) {
	$jpeg = file_get_contents( $file );
	file_put_contents( $file, substr( $jpeg, 0, 2 ) . "\xFF\xE1" . pack( 'n', strlen( $data ) + 2 ) . $data . substr( $jpeg, 2 ) );
}

/** Puts the data that a camera writes into a JPEG file. */
function add_camera_data( $file, $camera, $time, $seconds ) {
	$camera .= "\0";
	$date    = gmdate( 'Y:m:d H:i:s', $time ) . "\0";
	$first   = fn( $second_start ) => exif_table(
		8,
		array(
			0x0110 => array( EXIF_TEXT, strlen( $camera ), $camera ),
			0x8769 => array( EXIF_NUMBER, 1, pack( 'V', $second_start ) ),
		)
	);
	$start   = 8 + strlen( $first( 0 ) );
	$second  = exif_table(
		$start,
		array(
			0x829A => array( EXIF_FRACTION, 1, pack( 'VV', 1, 1 / $seconds ) ), // the exposure time
			0x9004 => array( EXIF_TEXT, strlen( $date ), $date ),
		)
	);

	add_part( $file, "Exif\0\0II*\0" . pack( 'V', 8 ) . $first( $start ) . $second );
}

/** Puts the texts that a photographer adds (IPTC) into a JPEG file. */
function add_photo_texts( $file, $texts ) {
	$data = '';
	foreach ( $texts as list( $tag, $text ) ) {
		$data .= "\x1C\x02" . chr( $tag ) . pack( 'n', strlen( $text ) ) . $text;
	}
	file_put_contents( $file, iptcembed( $data, $file ) );
}

/** Puts an alternative text, which newer programs add (XMP), into a JPEG file. */
function add_file_alt( $file, $text ) {
	$xml = '<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
<rdf:Description rdf:about="" xmlns:Iptc4xmpCore="http://iptc.org/std/Iptc4xmpCore/1.0/xmlns/">
<Iptc4xmpCore:AltTextAccessibility><rdf:Alt><rdf:li xml:lang="x-default">%s</rdf:li></rdf:Alt></Iptc4xmpCore:AltTextAccessibility>
</rdf:Description></rdf:RDF></x:xmpmeta>';
	add_part( $file, "http://ns.adobe.com/xap/1.0/\0" . sprintf( $xml, esc_xml( $text ) ) );
}

/** Returns a number as an ID3 tag stores it: seven bits in each byte. */
function id3_number( $number ) {
	return pack( 'C4', $number >> 21 & 127, $number >> 14 & 127, $number >> 7 & 127, $number & 127 );
}

/**
 * Makes an MP3 file with one second of silence, and with these frames in its
 * ID3 tag (version 2.4).
 */
function make_sound( $file, $frames ) {
	$tag = '';
	foreach ( $frames as $frame => $data ) {
		$tag .= $frame . id3_number( strlen( $data ) ) . "\0\0" . $data;
	}
	// 144 bytes are 36 ms, at 32 kbit/s and 32 kHz, with one channel.
	$silence = "\xFF\xFB\x18\xC0" . str_repeat( "\0", 140 );
	file_put_contents( $file, "ID3\4\0\0" . id3_number( strlen( $tag ) ) . $tag . str_repeat( $silence, 28 ) );
}

/** Adds a file to the media library. The date also gives the folder. */
function upload( $id, $name, $file, $fields ) {
	$fields += array(
		'import_id'   => $id,
		'post_author' => 2,
		'post_date'   => '2026-11-02 12:00:00',
	);
	return with_id( $id, media_handle_sideload( array( 'name' => $name, 'tmp_name' => $file ), 0, null, wp_slash( $fields ) ) );
}

$beach = wp_tempnam();
imagejpeg( draw( 1200, 1200, array( 150, 200, 230 ), array( 230, 210, 160 ) ), $beach, 60 );
add_camera_data( $beach, harmless( 'image.beach.camera' ), (int) harmless( 'image.beach.time' ), (float) harmless( 'image.beach.shutter' ) );
upload( 11, 'beach.jpg', $beach, array( 'post_title' => 'The beach in the morning' ) );

$logo = wp_tempnam();
imagepng( draw( 96, 96, array( 40, 90, 120 ), array( 250, 250, 250 ) ), $logo );
upload( 12, harmless( 'image.logo.name' ), $logo, array( 'post_title' => 'Logo' ) );

// The photo of a person. The credit, the copyright, and one keyword name
// people of the comments in another form, as "last name, first name" or
// without accents. The title and the caption in the file have one more text
// than those of the post.
$title   = sprintf( '%s %s and %s %s', planted( 'media.title' ), planted( 'user.zoe.last_name' ), planted( 'user.reset.first_name' ), planted( 'user.reset.last_name' ) );
$caption = sprintf( '%s %s throws the rope to %s.', planted( 'media.caption' ), planted( 'user.rose2.last_name' ), planted( 'user.reset.first_name' ) );
$photo   = wp_tempnam();
imagejpeg( draw( 400, 300, array( 170, 180, 190 ), array( 60, 90, 110 ) ), $photo, 60 );
add_photo_texts(
	$photo,
	array(
		array( 105, $title . ', ' . planted( 'media.file_title' ) ),
		array( 120, $caption . ' ' . planted( 'media.file_caption' ) ),
		array( 110, planted( 'media.credit' ) ),
		array( 116, '© 2026 ' . planted( 'media.copyright' ) ),
		array( 25, 'harbour' ), // a keyword
		array( 25, planted( 'media.keywords' ) ),
	)
);
add_file_alt( $photo, planted( 'media.file_alt' ) );
upload(
	13,
	planted( 'user.reset.first_name' ) . '-' . planted( 'media.file_name' ) . '.jpg',
	$photo,
	array(
		'post_title'   => $title,
		'post_excerpt' => $caption,
		'post_content' => '',
	)
);
$alt = sprintf( '%s %s laughs on the quay', planted( 'user.rose.first_name' ), planted( 'media.alt' ) );
must( update_post_meta( 13, '_wp_attachment_image_alt', wp_slash( $alt ) ) );

// The sound file has each field of an ID3 tag that WordPress stores and that
// can hold a name, a text, or a web address.
$fields = array(
	'TPE1' => 'artist',
	'TPE2' => 'band',
	'TPE3' => 'conductor',
	'TPE4' => 'remixer',
	'TCOM' => 'composer',
	'TEXT' => 'lyricist',
	'TOPE' => 'original_artist',
	'TOLY' => 'original_lyricist',
	'TFEA' => 'featured_artist',
	'TSOP' => 'performer_sort_order',
	'TSO2' => 'album_artist_sort_order',
	'TSOC' => 'composer_sort_order',
	'TIPL' => 'involved_people_list',
	'TMCL' => 'musician_credits_list',
	'TPUB' => 'publisher',
	'TENC' => 'encoded_by',
	'TOWN' => 'file_owner',
	'TSTU' => 'recording_studio',
	'TRSN' => 'internet_radio_station_name',
	'TRSO' => 'internet_radio_station_owner',
	'TIT2' => 'title',
	'TIT3' => 'subtitle',
	'TALB' => 'album',
	'TSOT' => 'title_sort_order',
	'TSOA' => 'album_sort_order',
	'TOAL' => 'original_album',
	'TOFN' => 'original_filename',
	'TSST' => 'set_subtitle',
	'TIT1' => 'content_group_description',
	'COMM' => 'comment',
	'USLT' => 'unsynchronised_lyric',
	'TMOO' => 'mood',
	'TRDA' => 'recording_dates',
	'WCOP' => 'copyright',
	'TCOP' => 'copyright_message',
	'TPRO' => 'produced_notice',
	'USER' => 'terms_of_use',
	'TXXX' => 'text',
	'WOAR' => 'url_artist',
	'WOAF' => 'url_file',
	'WOAS' => 'url_source',
	'WORS' => 'url_station',
	'WPAY' => 'url_payment',
	'WPUB' => 'url_publisher',
	'WXXX' => 'url_user',
	'WCOM' => 'commercial_information',
	'LINK' => 'linked_information',
);
// What stands before the value. A 3 says that the text is UTF-8.
$before = array(
	'TIPL' => "\3producer\0",
	'TMCL' => "\3piano\0",
	'COMM' => "\3eng\0", // the language, and an empty description
	'USLT' => "\3eng\0",
	'USER' => "\3eng",
	'TXXX' => "\3\0", // an empty description
	'WXXX' => "\3\0",
	'LINK' => 'WOAR', // the frame in the other file
);
$frames = array( 'TCON' => "\3" . harmless( 'media.audio.genre' ) );
foreach ( $fields as $frame => $field ) {
	$frames[ $frame ] = ( $before[ $frame ] ?? ( 'T' === $frame[0] ? "\3" : '' ) ) . planted( "media.audio.$field" );
}
$frames['LINK'] .= "\0"; // the end of the address

$sound = wp_tempnam();
make_sound( $sound, $frames );
upload( 5, 'harbour-talk.mp3', $sound, array( 'post_title' => 'A talk at the harbour' ) );

// WordPress 7.2 stores no field with these two names itself: "lyrics", and the
// name with a mistake under which WordPress up to 5.2 stored the lyrics of an
// old tag. It does when a plugin adds them to the form of an audio file.
$fields = array( 'lyrics', 'unsychronised_lyric' );
add_filter( 'wp_get_attachment_id3_keys', fn( $keys ) => $keys + array_combine( $fields, $fields ) );
$form = array( 'post_ID' => 5 );
foreach ( $fields as $field ) {
	$form[ "id3_$field" ] = planted( "media.audio.$field" );
}
edit_post( wp_slash( $form ) );
