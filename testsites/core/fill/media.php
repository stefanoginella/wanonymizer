<?php
/**
 * The images. This file draws them itself, so that the texts inside the
 * image files also come from the lists. They have few colors, so they are
 * small. WordPress makes the smaller sizes, such as beach-1024x1024.jpg.
 */

require __DIR__ . '/common.php';
require_once ABSPATH . 'wp-admin/includes/file.php';
require_once ABSPATH . 'wp-admin/includes/image.php';
require_once ABSPATH . 'wp-admin/includes/media.php';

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

	$data = "Exif\0\0II*\0" . pack( 'V', 8 ) . $first( $start ) . $second;
	$jpeg = file_get_contents( $file );
	file_put_contents( $file, substr( $jpeg, 0, 2 ) . "\xFF\xE1" . pack( 'n', strlen( $data ) + 2 ) . $data . substr( $jpeg, 2 ) );
}

/** Puts the texts that a photographer adds (IPTC) into a JPEG file. */
function add_photo_texts( $file, $texts ) {
	$data = '';
	foreach ( $texts as list( $tag, $text ) ) {
		$data .= "\x1C\x02" . chr( $tag ) . pack( 'n', strlen( $text ) ) . $text;
	}
	file_put_contents( $file, iptcembed( $data, $file ) );
}

/** Adds an image to the media library. The date also gives the folder. */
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
// without accents.
$title   = sprintf( '%s %s and %s %s', planted( 'media.title' ), planted( 'user.zoe.last_name' ), planted( 'user.reset.first_name' ), planted( 'user.reset.last_name' ) );
$caption = sprintf( '%s %s throws the rope to %s.', planted( 'media.caption' ), planted( 'user.rose2.last_name' ), planted( 'user.reset.first_name' ) );
$photo   = wp_tempnam();
imagejpeg( draw( 400, 300, array( 170, 180, 190 ), array( 60, 90, 110 ) ), $photo, 60 );
add_photo_texts(
	$photo,
	array(
		array( 105, $title ),
		array( 120, $caption ),
		array( 110, planted( 'media.credit' ) ),
		array( 116, '© 2026 ' . planted( 'media.copyright' ) ),
		array( 25, 'harbour' ), // a keyword
		array( 25, planted( 'media.keywords' ) ),
	)
);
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
