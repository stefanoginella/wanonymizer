# WordPress core

This page tells what a run changes in the tables of WordPress core, and
where the new names come from. The `anonymize` command has rules for
every core table of WordPress 7.1: users, usermeta, posts, postmeta,
comments, commentmeta, options, the terms tables, links, and the tables
of a multisite network.

## Realistic names

With `--style realistic`, the default, every name that the run writes
comes from the lists of the language that `--locale` picks: the
display, first, and last names of the users, their nicknames, the
comment authors, the names that the sweep writes under a name hint or
for a known user, and the logins, slugs, emails, and URLs built from
them. Each locale has a list of about 1,000 given names, about half of
them female and half male, and a list of about 1,000 surnames, and a
name is drawn evenly from them:

| `--locale` | Display names | Logins | Lists |
|---|---|---|---|
| `en`, the default | `Mary Johnson`, `Shannon O'Brien` | `mary.johnson.k7q2`, `shannon.obrien.k7q2` | the most frequent given names of births of 1940 to 2005 of the U.S. Social Security Administration (SSA), and surnames of the U.S. Census Bureau's 2010 Census |
| `fr` | `Hélène Lefèvre`, `Jean-Pierre Le Gall` | `helene.lefevre.k7q2`, `jean-pierre.le-gall.k7q2` | the most frequent given names of births of 1940 to 2005, and surnames of births of 1941 to 2000, of INSEE |
| `es` | `María García López` | `maria.garcia-lopez.k7q2` | the most frequent given names and surnames of INE's population register, as published |

An `es` name has a given name and two surnames, both from the surname
list, as Spanish users write their names: `last_name` holds both
(`García López`), and a login joins them with a hyphen. The `fr` lists
hold hyphenated given names, such as `Jean-Pierre`, and surnames with a
particle, such as `Le Gall` or `Da Silva`; no list holds a given name
with a space, such as `María Carmen`, as `first_name` takes the first
word of a display name. The `en` lists are ASCII, some names with an
apostrophe (`O'Brien`).

Display, first, and last names keep their accented letters, such as
`é`, `è`, `ç`, `ñ`, `í`, and `œ`, when the dump's connection charset,
which `SET NAMES` or the like declares, is utf8mb4, utf8mb3, utf8, or
latin1: as UTF-8 under the first three, and under latin1, which MySQL
reads as cp1252, as cp1252 bytes (`é` as `0xE9`, `œ` as `0x9C`). Under
latin1, a name inside a PHP-serialized value keeps its cp1252 bytes,
and its `s:` length, and that of each serialized string around it,
counts the name's UTF-8 bytes (`Zoé` as `s:4:`), as a WordPress that
reads latin1 tables over a UTF-8 connection writes it; the other
strings of the value keep their lengths. A name inside a JSON value
under latin1 is written with a `\u` escape for each accented letter
(`Zo\u00e9`), as PHP's `json_encode()` writes it, and so is one under
any charset in a JSON string that already writes such escapes. Under
any other charset, or when the dump declares none, each such letter
takes its ASCII form: `Hélène Lefèvre` becomes `Helene Lefevre`, and
`œ` becomes `oe`. A dump that switches its charset midway gets the
form of the charset in force at each statement. The charset that a
column declares for itself is not read: in a `SET NAMES utf8mb4` dump,
a name column of its own narrower charset still gets the accents.
Logins, slugs, emails, and URLs are ASCII in every charset: lower case,
each accented letter as its base letter, a hyphen for a space, and no
apostrophe (`jean-pierre.le-gall.k7q2`, `shannon.obrien.k7q2`). Each
name fits the length that its column declares, counted in characters,
as MySQL counts them: an accented letter is one character, and a cut
never splits one. Inside a serialized or JSON value too long for its
column, a name is cut to what is written, at every level of the value:
each `\u` escape counts its six characters, and a name whose escapes
do not fit is cut between whole characters to the longest start whose
escapes fit, accents kept (`Angélique Lah` in 13 characters becomes
`Angéliqu`, written `Ang\u00e9liqu`); the `s:` length that a name
replaces, and each one around it, keeps its digits.

`scripts/gen-names.py` makes the lists, `internal/pseudo/names_en.go`,
`names_fr.go`, and `names_es.go`, from the published files of each
source, whose SHA-256 it pins: the SSA's baby names and the Census
Bureau's surnames (`en`), INSEE's "Fichier des prénoms" and "Fichier
des noms" (`fr`), and INE's "Apellidos y nombres más frecuentes"
(`es`). Where a source file writes a name without its accents or
marks, the script restores them from the labels of the given-name and
family-name items of Wikidata (CC0), read from committed tables
(`scripts/names/wikidata-<locale>.tsv`) that `scripts/wikidata-names.py`
writes, so that a run of the script opens no connection.
[`THIRD_PARTY_NOTICES`](../THIRD_PARTY_NOTICES) credits each source and
names its license.

## What a run changes in a users table

| Column | In the output |
|---|---|
| `user_login` | a new login, unique in the run |
| `user_nicename` | the slug of the new login, such as `mary-johnson-k7q2` |
| `user_email` | a new address at `example.com`, unique in the run |
| `user_url` | an address under `example.com`, such as `https://example.com/mary-johnson-k7q2` |
| `display_name` | the name that the new login is built from, except in one rare row (see below) |
| `user_pass` | one fixed value that matches no password |
| `user_activation_key` | emptied |
| `ID`, `user_registered`, `user_status`, `spam`, `deleted` | kept as they are |
| a column that no rule names, such as a plugin's | swept with its column's name (see [The sweep](sweep.md)); its strings, hex, and bit values emptied with `--strict`, except in a `PRIMARY KEY` or `UNIQUE` key, where each value gets a filler of its own, or the run stops (see [The sweep](sweep.md)) |

An empty or NULL value stays as it is. Each replacement fits the length
that its column declares, counted in characters. Within one run, the
same login gets the same new login, and the same email gets the same
new email, also across users tables. Emails compare without case for the ASCII letters A to Z
only: other letters compare as they are, so `ÉMILE@example.org` and
`émile@example.org` get two different new emails. There is one
exception: in a later users table whose column declares fewer
characters than the earlier value, that value is cut to fit and keeps
its tag, such as `mary.k7q2` for `mary.johnson.k7q2`. In the rare case
that another value already holds the cut form, the cut is shorter, or
the tag longer. Each run makes a new random key and never stores it,
so a second run on the same dump gives other values.
No replacement is a plain hash of its original.

A realistic `display_name` is a name from the lists of `--locale` (see
[Realistic names](#realistic-names)). It is never the row's own
original display name, compared without case and without the spaces
around it, but it can equal the original display name of another row
by chance. The report says so in
its not-checked lines.

A row whose login came earlier in the run gets the name of that login.
When that name is the row's own original display name, only this row's
display name is drawn again: it is then not the name that the login is
built from, and the new login and email stay the same.

The compare folds the Latin letters with accents or variant forms to
their base letters, as the collations of MySQL and MariaDB can: U+00C0
to U+024F (Latin-1 Supplement, Latin Extended-A and B, such as `í` in
`María` or the Romanian `ș` and `ț`) and U+1E00 to U+1EFF (Latin
Extended Additional, such as `ễ` in `Nguyễn`). So `María` and `Maria`,
or `Nguyễn` and `Nguyen`, are one name. A letter of two, such as `ǆ`,
`ǈ`, or `ẞ`, folds to `dz`, `lj`, or `ss`. A character whose Unicode
compatibility decomposition is ASCII letters or digits folds to them,
as the unicode collations compare it: the fullwidth, circled, math,
letterlike, and Roman numeral forms, the ordinal and modifier letters,
and the ligatures, so `Ⓛⓘⓢⓐ`, `ℒisa`, `Lisª`, and `𝐋𝐢𝐬𝐚` are `Lisa`,
and `ﬆ` is `st`. So do the digits of every script, and most letters
that the collations read as ASCII without such a decomposition, such
as the combining small letter `a` U+0363 or the insular `ꝺ`. Not yet
folded: the negative circled and squared letters U+1F150 to U+1F1AC
(such as `🅼` for `M`), a few other letters and number signs above
U+FFFF, and the spacing marks above U+FFFF that the collations skip,
such as U+1D165; a name written with them can get back an equal draw
by chance. Each
Unicode space in the name, such as the no-break space U+00A0 or the
ideographic space U+3000, compares as a plain space, and the
characters that the collations skip, such as the zero-width space
U+200B, the soft hyphen, a control character, or the Arabic tatweel
U+0640, are dropped. The compare also drops combining accent marks,
such as U+0301 after an `a`, and enclosing marks, such as the circle
U+20DD. A letter with no base letter, such as a schwa `ə` or a click
letter, is compared as it is.

A draw that equals the original under any collation's reading of it
is drawn again. The `ß` is read as `ss`, as the unicode collations
compare it, and as `s`, as `utf8mb4_general_ci` does, so `Lißa` is one
name with `Lissa` and with `Lisa`. The Swedish and Danish collations
read `ü` as `y`, the Danish ones also `ű` as `y` and `å` as `aa`, the
German phone-book ones (`german2`, `de_pb`) `ä`, `ö`, and `ü` as `ae`,
`oe`, and `ue`, and `latin1_german1_ci` and `latin1_spanish_ci` `æ` as
`a`. The Lithuanian collations read `y` as `i` and `ch` as `c`, and
the Latin ones (`roman`, `la`) `j` as `i` and `v` as `u`. The bytes of
the name are read as UTF-8, and also as latin1 (which MySQL reads as
cp1252) and as each other single-byte charset with Latin letters
(latin2, latin5, latin7, cp1250, cp1257, cp850, cp852, macce,
macroman, hp8), since a dump can declare one: in a `SET NAMES latin1`
dump, the bytes of `María` are latin1, not UTF-8. The readings are
those of MariaDB 11.8 and of the collations that MySQL shares with it.
The bytes of a name in another charset, such as dec8, keybcs2, or the
multi-byte gb2312, ujis, eucjpms, and euckr, are not read in that
charset.

The kept `ID` and `user_registered` can still link a row to the live
site: on a public WordPress site, `/?author=<ID>` and
`/wp-json/wp/v2/users/<ID>` show the original author's name and slug.
The report says so in its not-checked lines.

Because of the fixed `user_pass`, no one can log in with an old
password after an import of the output, as long as the built-in users
rules apply: a project config that takes the users table whole keeps
its password hashes, or leaves them to the sweep, instead (see
[Logging in after an import](restored-copy.md#logging-in-after-an-import)). To log in, set a password with
WP-CLI: see [Logging in after an import](restored-copy.md#logging-in-after-an-import).

## What a run changes in the other core tables

The rules are in [`packs/core.yaml`](../packs/core.yaml), each with a
comment that says why. Under every rule but `remove`, an empty or NULL
value stays as it is; `remove` drops the row whatever its value. A
column that a table below does not name, such as a plugin's column, is
swept with its column's name, and the report names it as swept; with
`--strict`, its strings, hex, and bit values are emptied, except in a
`PRIMARY KEY` or `UNIQUE` key, where each value gets a filler of its
own, or the run stops (see [The sweep](sweep.md)). A value
that a rule keeps, "kept" below, keeps its rule but is still swept,
with no name hint from its
column or key (see [The sweep](sweep.md)): an email, a phone number,
a public IP address, or a key that the sweep finds in it is replaced
or cut out, and every other byte stays.

usermeta, commentmeta, options, postmeta, termmeta, blogmeta, and
sitemeta hold one key and its value per row. The pack gives a rule to
the keys that WordPress 7.1 core writes. The row of a key without a
rule, such as most settings of a plugin, is kept and its value swept
with the key's name, and the report names the key; with `--strict`,
the row is removed. The widget settings (`widget_*`, a plugin's
widgets included) and the theme settings (`theme_mods_*` and
`customize_stashed_theme_mods`) are core keys: they are kept, and
swept. An exact key name wins over a pattern, such as
`_transient_*`. The WooCommerce pack adds the rules of its own keys,
options, and order posts to these tables, such as the `billing_*` keys
of usermeta (see
[What a run changes in a WooCommerce shop](woocommerce.md#what-a-run-changes-in-a-woocommerce-shop)).

### usermeta: the profiles

| Key | In the output |
|---|---|
| `first_name`, `last_name` | the first word and the rest of the user's new `display_name` (see [The first pass and the names](#the-first-pass-and-the-names)) |
| `nickname` | the user's new login |
| `description` (the biography), `wporg_favorites` | emptied |
| `session_tokens`, `_application_passwords`, `_new_email`, `community-events-location` | the row is removed |
| the roles and levels (`wp_capabilities`, `wp_user_level`, and the `wp_2_capabilities` of the other sites of a network), the editor and admin settings, the screen options, `primary_blog`, `source_domain` | kept |
| any other key | the row is kept and swept with the key's name; removed with `--strict` |

### comments and commentmeta

| Column | In the output |
|---|---|
| `comment_author` | the new `display_name` of the user that `user_id` names (see [The first pass and the names](#the-first-pass-and-the-names)); for a guest, a name of its own in the style of `--style` and the language of `--locale`, the same for the same original |
| `comment_author_email` | the new address that the same address gets everywhere in the run, in the users tables too, compared without case |
| `comment_author_url` | `https://example.com` |
| `comment_author_IP` | an IPv4 address of `240.0.0.0/4` or an IPv6 one of `2001:db8::/32`, the same for the same original (see below) |
| `comment_agent` | emptied |
| `comment_content` | ASCII filler words (lorem ipsum) of the original's length in bytes, cut to the length that the column declares |
| `comment_ID`, `comment_post_ID`, `comment_parent`, `user_id`, the dates, `comment_karma`, `comment_approved`, `comment_type` | kept |

An IPv4 address becomes one of `240.0.0.0/4`, a range that RFC 1112
reserves for future use and that is never assigned, in a UNIQUE column
or not, and an IPv6 address one of `2001:db8::/32` (RFC 3849, for
documentation), or IPv4 where the column declares fewer than 29
characters. These addresses name no real host. The IPv4 range holds
268,435,456 addresses, so two visitors share one only by chance; a
column shorter than 15 characters (`255.255.255.255`) gets only those
that fit it, such as the 16,000 of `240.0.0.0` to `255.9.9.9` in a
column of 9, and a column shorter than 9 characters (`240.0.0.0`)
stops the run, whatever the address.

An order note that WooCommerce writes itself keeps its author, agent,
and body (see
[What a run changes in a WooCommerce shop](woocommerce.md#what-a-run-changes-in-a-woocommerce-shop)).

In commentmeta, the trash and note keys (`_wp_trash_meta_status`,
`_wp_trash_meta_time`, `_wp_note_status`) are kept, and the rows of
every other key, such as a spam filter's, are kept and swept, or
removed with `--strict`.

### options: the settings

| Option | In the output |
|---|---|
| `admin_email`, `new_admin_email`, `mailserver_login` | the new address that the same address gets everywhere in the run |
| `moderation_keys`, `disallowed_keys` | emptied |
| the salts and keys (`auth_key`, `auth_salt`, and the others), `secret_key`, `recovery_mode_auth_*`, `recovery_keys`, `mailserver_pass`, `adminhash`, `delete_blog_hash`, `auto_core_update_notified`, `ftp_credentials` | the row is removed; WordPress makes new salts and keys when they are missing |
| every transient: `_transient_*`, `_site_transient_*`, and their `_timeout_` rows | the row is removed; WordPress fetches or computes them again |
| `siteurl`, `home` | kept (see [The site domain](restored-copy.md#the-site-domain)) |
| `wp_user_roles` (under the table's prefix), `widget_*`, `theme_mods_*`, and every other option that core writes, such as `blogname`, `active_plugins`, `sidebars_widgets`, and `cron` | kept (for the schedules in `cron`, see [Schedules of events and types of image sizes](sweep.md#schedules-of-events-and-types-of-image-sizes)) |
| any other option | the row is kept and swept with the option's name; removed with `--strict` |

### posts and postmeta

| Column | In the output |
|---|---|
| `post_password` | `wanonymizer-post` in every post that has a password, so a protected post stays protected and opens with that password |
| `post_content`, `post_title`, `post_excerpt`, `post_content_filtered` | kept, and swept: the emails, phone numbers, public IP addresses, and keys that the sweep finds are replaced or cut out; names, addresses, and other personal data without a pattern stay |
| `guid` | kept (see [The site domain](restored-copy.md#the-site-domain)) |
| every other column | kept |

A privacy request (Tools > Export Personal Data or Erase Personal Data,
a post of type `user_request`) stays, so the privacy screens work in
the copy: its `post_title`, the requester's email, gets the new address
that the same address gets everywhere in the run, its `post_content`
becomes `[]`, and its `post_password`, a hash of the confirmation key,
is emptied.

| postmeta key | In the output |
|---|---|
| `_wp_attachment_metadata` | in its `image_meta`, the `credit`, `copyright`, `caption`, and `title` emptied, and each of the `keywords` emptied (the list keeps its length); for an audio or video file, the ID3 text fields `artist`, `album`, `title`, `band`, `composer`, `comment`, `lyrics`, `publisher`, `copyright`, and `encoded_by` emptied, and the ID3 frame fields that WordPress copies next to them, `unsynchronised_lyric`, `copyright_message`, `file_owner`, `original_artist`, `lyricist`, `original_lyricist`, `conductor`, `remixer`, `involved_people_list`, `musician_credits_list`, `content_group_description`, `subtitle`, `text`, `url_user`, `url_artist`, `url_file`, `url_publisher`, `url_source`, `performer_sort_order`, `album_artist_sort_order`, `composer_sort_order`, `title_sort_order`, `album_sort_order`, `original_album`, `set_subtitle`, `internet_radio_station_owner`, `produced_notice`, `terms_of_use`, `url_station`, `url_payment`, `commercial_information`, `original_filename`, `featured_artist`, `recording_studio`, `internet_radio_station_name`, `linked_information`, `mood`, and `recording_dates`, emptied too, and in `involved_people_list`, which getID3 writes as a string or as a list of names, of position and person pairs, or of one-element lists, each string emptied, with its keys and elements kept; the sizes, the file names, the camera data, and the technical fields, such as `length`, `bitrate`, `genre`, and `year`, kept |
| `_export_*` (a personal data export and its file) | the row is removed |
| the other keys of core, such as `_edit_lock`, `_wp_page_template`, `_thumbnail_id`, `_wp_attached_file`, `_wp_attachment_image_alt`, `_menu_item_*`, `_oembed_*`, and `footnotes` | kept |
| any other key, such as a custom field | the row is kept and swept with the key's name; removed with `--strict` |

### terms and links

- terms, term_taxonomy, and term_relationships: kept.
- termmeta: core writes no key there, so every row is kept and swept
  (removed with `--strict`), and the report names its keys.
- links: kept, but `link_notes`, the private notes, is emptied.

### Multisite

The per-site tables of a network, such as `wp_2_posts` and
`wp_2_options`, follow the rules of their single-site form. The
network's one usermeta table also holds the keys of the other sites,
such as `wp_2_capabilities`, which are kept.

| Table | In the output |
|---|---|
| blogs, site | kept |
| blogmeta | core writes no key there, so every row is kept and swept; removed with `--strict` |
| sitemeta | `admin_email`, `new_admin_email`, and `first_comment_email` get the new address that the same address gets everywhere in the run; in `site_admins`, each login becomes the new login that the same login gets in the users table, so the super admins keep their rights; the rows of the WordPress secrets that the options rules remove (the salts and keys, which WordPress reads here as fallbacks on a network, `secret_key`, `recovery_mode_auth_*`, `recovery_keys`, and `mailserver_pass`, one list for both tables), of `network_admin_hash`, `auto_core_update_notified`, and of every `_site_transient_*` are removed; every other key that core writes, such as `site_name` and `siteurl`, is kept; the rows of any other key are kept and swept, or removed with `--strict` |
| signups | `user_login` and `user_email` get the new login and address that the same originals get in the users table; `activation_key` is emptied; the other columns, the domain, path, and title of the new site included, are kept |
| registration_log | `email` gets the new address that the same address gets everywhere in the run, and `IP` an address as in the comments (see [comments and commentmeta](#comments-and-commentmeta)); `ID`, `blog_id`, and `date_registered` are kept |

### Values inside PHP-serialized data

Where a rule names a field inside a PHP-serialized value
(`site_admins` and `_wp_attachment_metadata`), the run changes only
that field and writes each changed string's `s:` length again, in
bytes. Every other byte of the value stays as it is. A string that
holds a serialized value of its own, as WordPress writes some values
twice, is read again where the field is inside it, and both lengths are
written again. As WordPress does, a value is read inside the spaces and
line ends around it, which stay as they are. The fields of these two
values that no rule names are swept after the rules, with the key's
name and with no known user, as the fields of a kept value are; a
field that a rule replaced is not swept again. The `mime-type` of an
image size stays under every name hint (see
[Schedules of events and types of image sizes](sweep.md#schedules-of-events-and-types-of-image-sizes)).
Every other serialized or JSON value is swept, field by field (see
[Serialized and JSON values](sweep.md#serialized-and-json-values)).

A value that the run cannot read whole (a wrong `s:` length, an
unknown token, a `C:` object, data after the end, or more than 4096
levels) is emptied, so that nothing inside it leaks. So is a value
where a ruled field holds something other than a string: a list, an
object, or a number where the rule expects a string, or a plain string
where it expects a list, such as `keywords`, or a list keyed by
strings, such as `site_admins` keyed by login, where WordPress writes
integer keys. The one field that may take any shape is
`involved_people_list` in `_wp_attachment_metadata`: each string in
it is emptied, at any depth, and its keys, numbers, booleans, and
nulls stay, so its list keeps its elements. A field that is missing,
`NULL`, or a boolean changes nothing. The run goes on,
and the report counts these values by table and key. With `--prefix`,
in the options and `sitemeta` tables of another prefix, it counts them by
table and column. WordPress reads an empty value as a missing one.

### The dates that stay

The dates, such as `user_registered`, `post_date`, and `comment_date`,
are kept as they are, on purpose. So are the dates of orders and the
order totals (see
[The risk that stays in a shop](woocommerce.md#the-risk-that-stays-in-a-shop)),
the gateway IDs and the subscription, membership, and booking dates (see
[The risk that stays with the extensions](woocommerce.md#the-risk-that-stays-with-the-extensions)),
and the form entries' dates, choices, and gateway IDs (see
[The risk that stays with the form plugins](forms.md#the-risk-that-stays-with-the-form-plugins)).

## The first pass and the names

The profile names of a user match the user's new names: in usermeta,
`first_name` and `last_name` are the two parts of the new
`display_name` at its first space (`Mary` and `Johnson`, with
`--locale es` `María` and `García López`, or `User` and `k7q2` in the
synthetic style), and `nickname` is the new login; the `comment_author`
of a comment with a `user_id` is the new `display_name`. mysqldump
writes usermeta and comments before users, so to find these names the
run reads the FILE twice: a first pass reads only the users tables and
keeps each user's new display name and login (some tens of bytes per
user, not per row of usermeta or comments), then the run reads the
whole dump. A gzip-compressed FILE is read twice too. A table takes the
names of the users table of the longest prefix that its own name starts
with, in the same database: `wp_2_comments` takes those of `wp_users`.
A user ID without a users row gets names of its own. The first pass
also gives the sweep its known users: the login, email, display name,
and URL of every user of every users table, also of one that a project
config takes whole, whose rows then follow the config's choice (see
[What the sweep finds](sweep.md#what-the-sweep-finds)), so a user's login,
display name, or URL in a plugin table that the dump holds before its
users table, as mysqldump writes `wp_actionscheduler_logs` before
`wp_users`, is found too. A login or a display name that is a common word,
such as `info`, is replaced there only in a field that names a user (see
[Common words](sweep.md#common-words)). A pipe or stdin cannot be read
twice, so the tool refuses them (see
[The dump file](input.md#the-dump-file)).

A shop's dump needs the first pass too. The first pass also reads the
shop's tax and shipping rules (the rows of `woocommerce_tax_rates`,
`woocommerce_tax_rate_locations`, and
`woocommerce_shipping_zone_locations`), the customer of each order
(`wc_orders.customer_id`, the legacy `_customer_user`), and each
user's original `first_name` and `last_name`, so that each postcode
and city keeps the rules that it matches, and an order's billing and
shipping names follow its customer, also where mysqldump writes the
orders and the addresses (`wp_postmeta`, `wp_usermeta`, `wp_wc_*`)
before the `wp_woocommerce_*` tables. Each site of a network has its
own rules: an address matches only the rules of its own site's tables
(`wp_2_` for `wp_2_postmeta`, `wp_` for the shared `wp_usermeta`),
never another site's, also when its own site has none.

A site with a form plugin needs the first pass too. The first pass
also reads the form definitions of the form packs, the
submitter of each entry (the user of `gf_entry`, `wpforms_entries`,
and `fluentform_submissions`, and the author of a Flamingo message or
a Ninja Forms submission), the entry of each WPForms payment, and the
user whose original email each Flamingo contact holds, so that each
entry value takes the rule of its field's type, and its names follow
its submitter, also where mysqldump writes the entry values of Gravity
Forms (`wp_gf_entry_meta`, `wp_gf_draft_submissions`) and some of
Fluent Forms (`wp_fluentform_entry_details`,
`wp_fluentform_draft_submissions`) before their form definitions
(`wp_gf_form_meta`, `wp_fluentform_forms`) (see
[What a run changes with the form plugins](forms.md)).
These take some bytes per form field and per entry or post with a
user, not per row of entry values.
