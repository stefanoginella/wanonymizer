# wanonymizer

> **Work in progress: not ready for real data.** There is no release
> yet. The current binary changes the tables of WordPress core, on a
> single site and on a multisite network, and removes the rows of every
> other table, the tables of plugins and themes included. Do not use it
> on real data before the first release.

wanonymizer is meant to be a command-line filter for WordPress SQL
dumps: it will read a dump from a file or stdin and write a dump in
which the personal data and keys that its rules know about (users,
customers, orders, form entries, password hashes, API keys) are
replaced or removed, so that the copy still imports into a blank site
and can be shared to debug, develop locally, or give to an LLM. Each
run will write a report of what it replaced, removed, and swept, and of
the risk that stays. It will work offline and never write to a
database or to its input file. It is a tool, not a legal assessment:
whether a changed dump is fit to share with a given recipient remains
your decision.

## Status

No release yet, and the tool is not ready for real data before the
release. The `anonymize` command has rules for every core table of
WordPress 7.1: users, usermeta, posts, postmeta, comments, commentmeta,
options, the terms tables, links, and the tables of a multisite
network. For now, it removes the rows of every other table, and the
rows of each key that no rule names, such as a plugin's options. It
rewrites fields inside PHP-serialized values only where a rule names
them, and nothing inside JSON values. It keeps post content, titles,
and excerpts as they are, unchecked, and gives each password-protected
post the password `wanonymizer-post`. The rest of the features above is
planned, not shipped. See
[What it does not cover yet](#what-it-does-not-cover-yet).

## Usage

The command line has one form:

```text
wanonymizer <command> [flags] [args]
```

Long flags are `--kebab-case`. Only `-o` and `-h` have a one-letter
form. A command's flags go before or after its arguments. `--version`
and `--help` go before the command: `wanonymizer --help` prints the
commands, and `wanonymizer --version` prints `wanonymizer <version>`.
Both exit 0. `wanonymizer anonymize --help` prints the flags of
`anonymize`.

### anonymize

```text
wanonymizer anonymize [FILE] [-o FILE] [--style realistic|synthetic]
                      [--prefix PREFIX] [--report FILE]
```

It reads FILE, or stdin when FILE is absent or `-`. It writes the dump
to stdout, and the run report to stderr:

```sh
wanonymizer anonymize dump.sql > out.sql
wanonymizer anonymize dump.sql -o out.sql --report report.json
wp db export - | wanonymizer anonymize > out.sql
```

It reads dumps from mysqldump (MySQL 8.4 and 9.x) and mariadb-dump
(MariaDB 11.4 and 11.8), which covers `wp db export`, exports of
phpMyAdmin 5.2 and Adminer, and UpdraftPlus backups. It also reads a
gzip-compressed dump of any of them: it detects gzip by the first bytes
of the input, not by the file name. It writes no compressed output.
Pipe the output through gzip instead:

```sh
wanonymizer anonymize dump.sql.gz | gzip > out.sql.gz
```

Flags:

- `-o FILE`, `--output FILE`: write the dump to FILE instead of stdout.
  The run writes a temporary file in the same folder and renames it to
  FILE only when it succeeds, so a failed run leaves no file. The file
  gets mode 0600 (read and write by you only). An `-o` path that names
  the input file is refused, also when the input comes on stdin from
  that file (`< dump.sql`).
- `--style realistic|synthetic`: the look of the replacements, all in
  ASCII, with every email at `example.com`. `realistic`, the default,
  uses names from built-in word lists: `Maria Rossi`,
  `maria.rossi.k7q2`, `maria.rossi.k7q2@example.com`. `synthetic`
  makes the replaced data easy to see: `User k7q2`, `user-k7q2`,
  `user-k7q2@example.com`. In both styles a display name never equals
  the row's own original: where a short column cuts `User k7q2` to the
  original, such as `User`, it becomes `U k7q2` or `k7q2`, cut to fit.
- `--prefix PREFIX`: apply the rules only to the core tables of
  PREFIX, such as `wp_` or `wp_2_`: the tables named PREFIX plus a core
  table's name, such as `wp_2_posts`. Without it, the rules apply to
  each table whose name ends in a core table's name, such as `users`,
  `posts`, or `options`, and that has the columns of that WordPress
  table, for any prefix. So the per-site tables of a network
  (`wp_2_posts`, `wp_2_options`) follow the rules of their single-site
  form. With it, a core table of another prefix is a table without a
  rule, and its rows are removed: `--prefix wp_2_` removes the rows of
  `wp_users`, `wp_usermeta`, and the network tables, and the comment
  authors of `wp_2_comments` get names of their own (see
  [FILE, stdin, and the names](#file-stdin-and-the-names)).
- `--report FILE`: also write the run report to FILE as JSON. The file
  is written like `-o`, with mode 0600, and a path that names the input
  file, or the same file as `-o`, is refused; two new paths that differ
  only in case count as the same file. A successful run saves the
  report first, then the dump.
- `-h`, `--help`: print the usage of `anonymize` to stdout.

### Exit codes

- 0: the run succeeded.
- 1: the run failed: the input holds a statement that the tool stops
  on, or the input cannot be read, or the output cannot be written (a
  closed pipe included), or SIGINT, SIGTERM, or SIGHUP stopped it.
- 2: a usage error: no command, an unknown command or flag, a flag
  without its value, a `--style` other than `realistic` or
  `synthetic`, a second FILE, an `-o` or `--report` path that names the
  input file, or `-o` and `--report` that name the same file. The usage
  goes to stderr.

### What a run changes in a users table

| Column | In the output |
|---|---|
| `user_login` | a new login, unique in the run |
| `user_nicename` | the slug of the new login, such as `maria-rossi-k7q2` |
| `user_email` | a new address at `example.com`, unique in the run |
| `user_url` | an address under `example.com`, such as `https://example.com/maria-rossi-k7q2` |
| `display_name` | the name that the new login is built from, except in one rare row (see below) |
| `user_pass` | one fixed value that matches no password |
| `user_activation_key` | emptied |
| `ID`, `user_registered`, `user_status`, `spam`, `deleted` | kept as they are |

An empty or NULL value stays as it is. Each replacement fits the length
that its column declares. Within one run, the same login gets the same
new login, and the same email gets the same new email, also across
users tables. Emails compare without case for the ASCII letters A to Z
only: other letters compare as they are, so `ÉMILE@example.org` and
`émile@example.org` get two different new emails. There is one
exception: in a later users table whose column declares fewer
characters than the earlier value, that value is cut to fit and keeps
its tag, such as `maria.k7q2` for `maria.rossi.k7q2`. In the rare case
that another value already holds the cut form, the cut is shorter, or
the tag longer. Each run makes a new random key and never stores it,
so a second run on the same dump gives other values.
No replacement is a plain hash of its original.

A realistic `display_name` is a name from built-in lists of common
names. It is never the row's own original display name, compared
without case and without the spaces around it, but it can equal the
original display name of another row by chance. The report says so in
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
password after an import of the output. To log in, set a password with
WP-CLI: see [Logging in after an import](#logging-in-after-an-import).

### What a run changes in the other core tables

The rules are in [`packs/core.yaml`](packs/core.yaml), each with a
comment that says why. Under every rule but `remove`, an empty or NULL
value stays as it is; `remove` drops the row whatever its value. A column that a table below does not name, such as a
plugin's column, is kept as it is, and the report names it as not
checked.

usermeta, commentmeta, options, postmeta, termmeta, blogmeta, and
sitemeta hold one key and its value per row. The pack gives a rule to
the keys that WordPress 7.1 core writes. The row of a key without a
rule, such as most settings of a plugin, is removed, and the report
names the key. The widget settings (`widget_*`, a plugin's widgets
included) and the theme settings (`theme_mods_*` and
`customize_stashed_theme_mods`) are core keys: they are kept as they
are. An exact key name wins over a pattern, such as
`_transient_*`.

#### usermeta: the profiles

| Key | In the output |
|---|---|
| `first_name`, `last_name` | the first word and the rest of the user's new `display_name` (see [FILE, stdin, and the names](#file-stdin-and-the-names)) |
| `nickname` | the user's new login |
| `description` (the biography), `wporg_favorites` | emptied |
| `session_tokens`, `_application_passwords`, `_new_email`, `community-events-location` | the row is removed |
| the roles and levels (`wp_capabilities`, `wp_user_level`, and the `wp_2_capabilities` of the other sites of a network), the editor and admin settings, the screen options, `primary_blog`, `source_domain` | kept as they are |
| any other key | the row is removed |

#### comments and commentmeta

| Column | In the output |
|---|---|
| `comment_author` | the new `display_name` of the user that `user_id` names (see [FILE, stdin, and the names](#file-stdin-and-the-names)); for a guest, a name of its own in the style of `--style`, the same for the same original |
| `comment_author_email` | the new address that the same address gets everywhere in the run, in the users tables too, compared without case |
| `comment_author_url` | `https://example.com` |
| `comment_author_IP` | an address of the documentation ranges, the same for the same original (see below) |
| `comment_agent` | emptied |
| `comment_content` | ASCII filler words (lorem ipsum) of the original's length in bytes, cut to the length that the column declares |
| `comment_ID`, `comment_post_ID`, `comment_parent`, `user_id`, the dates, `comment_karma`, `comment_approved`, `comment_type` | kept as they are |

An IPv4 address becomes one of 192.0.2.0/24, 198.51.100.0/24, and
203.0.113.0/24 (RFC 5737), and an IPv6 address one of 2001:db8::/32
(RFC 3849), or IPv4 where the column declares fewer than 29
characters. These addresses name no real host. IPv4 has 768 of them,
so two visitors can share one; a column shorter than 14 characters
gets only those that fit it, and a column shorter than 9 characters
(`192.0.2.1`) stops the run, whatever the address.

In commentmeta, the trash and note keys (`_wp_trash_meta_status`,
`_wp_trash_meta_time`, `_wp_note_status`) are kept, and the rows of
every other key, such as a spam filter's, are removed.

#### options: the settings

| Option | In the output |
|---|---|
| `admin_email`, `new_admin_email`, `mailserver_login` | the new address that the same address gets everywhere in the run |
| `moderation_keys`, `disallowed_keys` | emptied |
| the salts and keys (`auth_key`, `auth_salt`, and the others), `recovery_mode_auth_*`, `recovery_keys`, `mailserver_pass`, `adminhash`, `delete_blog_hash`, `auto_core_update_notified`, `ftp_credentials` | the row is removed; WordPress makes new salts and keys when they are missing |
| every transient: `_transient_*`, `_site_transient_*`, and their `_timeout_` rows | the row is removed; WordPress fetches or computes them again |
| `siteurl`, `home` | kept as they are (see [The site domain](#the-site-domain)) |
| `wp_user_roles` (under the table's prefix), `widget_*`, `theme_mods_*`, and every other option that core writes, such as `blogname`, `active_plugins`, `sidebars_widgets`, and `cron` | kept as they are |
| any other option | the row is removed |

#### posts and postmeta

| Column | In the output |
|---|---|
| `post_password` | `wanonymizer-post` in every post that has a password, so a protected post stays protected and opens with that password |
| `post_content`, `post_title`, `post_excerpt`, `post_content_filtered` | kept as they are, not checked: they can still hold personal data |
| `guid` | kept as it is (see [The site domain](#the-site-domain)) |
| every other column | kept as it is |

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
| the other keys of core, such as `_edit_lock`, `_wp_page_template`, `_thumbnail_id`, `_wp_attached_file`, `_wp_attachment_image_alt`, `_menu_item_*`, `_oembed_*`, and `footnotes` | kept as they are |
| any other key, such as a custom field | the row is removed |

#### terms and links

- terms, term_taxonomy, and term_relationships: kept as they are.
- termmeta: core writes no key there, so every row is removed, and
  the report names its keys.
- links: kept as they are, but `link_notes`, the private notes, is
  emptied.

#### Multisite

The per-site tables of a network, such as `wp_2_posts` and
`wp_2_options`, follow the rules of their single-site form. The
network's one usermeta table also holds the keys of the other sites,
such as `wp_2_capabilities`, which are kept.

| Table | In the output |
|---|---|
| blogs, site | kept as they are |
| blogmeta | core writes no key there, so every row is removed |
| sitemeta | `admin_email`, `new_admin_email`, and `first_comment_email` get the new address that the same address gets everywhere in the run; in `site_admins`, each login becomes the new login that the same login gets in the users table, so the super admins keep their rights; the rows of `network_admin_hash`, `auto_core_update_notified`, and every `_site_transient_*` are removed; every other key that core writes, such as `site_name` and `siteurl`, is kept; the rows of any other key are removed |
| signups | `user_login` and `user_email` get the new login and address that the same originals get in the users table; `activation_key` is emptied; the other columns, the domain, path, and title of the new site included, are kept |
| registration_log | `email` gets the new address that the same address gets everywhere in the run, and `IP` an address of the documentation ranges; `ID`, `blog_id`, and `date_registered` are kept |

#### Values inside PHP-serialized data

Where a rule names a field inside a PHP-serialized value
(`site_admins` and `_wp_attachment_metadata`), the run changes only
that field and writes each changed string's `s:` length again, in
bytes. Every other byte of the value stays as it is. A string that
holds a serialized value of its own, as WordPress writes some values
twice, is read again where the field is inside it, and both lengths are
written again. As WordPress does, a value is read inside the spaces and
line ends around it, which stay as they are. Every other serialized or
JSON value is kept as it is, not checked.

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
and the report counts these values by table and key. WordPress reads
an empty value as a missing one.

### The site domain

The site's domain stays everywhere: in `siteurl` and `home`, in each
`guid`, in the links inside content and settings, and in the domains of
a network (blogs, site, signups, `source_domain`). A domain usually
names the business, not a person; if it names a person, that stays in
the copy. To run the copy on a local address, change the domain after
the import with WP-CLI, which also fixes serialized values:

```sh
wp search-replace <old-url> <new-url>
```

On a network, add `--network`.

### Logging in after an import

No password of the dump works in the output: every `user_pass` holds
one fixed value that matches no password. After the import, find a
user's ID and its new login, then set a password for it with WP-CLI:

```sh
wp user list --fields=ID,user_login,user_email,roles
wp user update <ID> --user_pass=<new>
```

Then log in to wp-admin with that user's new login or email and the new
password. Neither the output nor the report holds a working login
password.

### FILE, stdin, and the names

The profile names of a user match the user's new names: in usermeta,
`first_name` and `last_name` are the two parts of the new
`display_name` (`Maria` and `Rossi`, or `User` and `k7q2` in the
synthetic style), and `nickname` is the new login; the `comment_author`
of a comment with a `user_id` is the new `display_name`. mysqldump
writes usermeta and comments before users, so to find these names the
run reads a FILE twice: a first pass reads only the users tables and
keeps each user's new display name and login (some tens of bytes per
user, not per row of usermeta or comments), then the run reads the
whole dump. A gzip-compressed FILE is read twice too. A table takes the
names of the users table of the longest prefix that its own name starts
with, in the same database: `wp_2_comments` takes those of `wp_users`.
A user ID without a users row gets names of its own.

On stdin, from a pipe, or from another input that is not a regular
file, such as a path under `/dev` (`/dev/stdin` or `/dev/fd/3`, also
with a file behind it), the dump is read once. Then these names are drawn on their own,
like a guest's: in the style of `--style` (realistic, or synthetic
with `--style synthetic`), and the same for the same original, but they
do not match the new names of their users, and the report says so. To
match them, save the dump to a file first:

```sh
wp db export dump.sql
wanonymizer anonymize dump.sql -o out.sql
```

### What a run stops on

A run stops with exit 1 when the input holds:

- a statement cut short, or a quote, a quoted name, or a comment that
  is never closed;
- `UPDATE`, `DELETE`, `INSERT ... SELECT`, `INSERT ... SET`,
  `LOAD DATA`, `CREATE TABLE ... SELECT`, MariaDB's
  `SET STATEMENT ... FOR`, or any other statement that
  carries data in a form the tool does not read, or whose kind it does
  not know;
- a `CREATE TEMPORARY TABLE`, which hides the table of its name;
- an `INSERT ... ON DUPLICATE KEY UPDATE` whose update clause holds
  anything other than items of the form `col = VALUES(col)`, such as a
  literal value or `col = other_col`;
- an `INSERT` with a conditional comment, a table name with a database
  name, a row value that is not a literal (a charset introducer other
  than `_binary`, `_utf8mb4`, `_utf8mb3`, `_utf8`, `_latin1`, or
  `_ascii` included), or a row whose number of values differs from the
  first row's, from its column list, or from the `CREATE TABLE` of its
  core table;
- a hex or bit literal that is not well formed, such as `X'abc'`, or a
  column list or `CREATE TABLE` of more than 4096 columns;
- a charset, declared by `SET NAMES` or the like, in which a
  backslash byte can sit inside a character (`big5`, `cp932`,
  `gb18030`, `gbk`, `sjis`), or that is not byte-based (`ucs2`,
  `utf16`, `utf16le`, `utf32`), or `swe7`, also in another
  `character_set_...` variable, which reads ASCII punctuation, such as
  `` ` ``, `{`, and `|`, as letters, so that a word or a name ends where
  the run does not see, or a charset value that is not a plain
  name or string or a charset saved before, or `DEFAULT`
  (`SET NAMES DEFAULT`), which is the server's global charset, not one
  that the dump shows, or a charset or collation name, also of another
  `character_set_...` variable, with a byte other than an ASCII
  letter, a digit, or `_` (such as `big5` and a `0xFF` byte, which
  MariaDB reads as `big5`);
- outside a string, a quoted name, or a comment, a byte `0xA0` or
  `0xFF`, which `latin1` and other charsets read as a space, in a dump
  whose charset is not UTF-8, or that declares none, as an import may
  then read it in `latin1`, also inside a UTF-8 character, and in a
  UTF-8 dump, such a byte that is not part of a UTF-8 character;
- outside a string, a quoted name, or a comment, in a dump whose
  charset is not UTF-8, or that declares none, any byte of `0x80` or
  more in a word or a name, as a collation may read it as a space
  (`latin2_czech_cs` reads `0x88` to `0x8C` and `0x9F` so);
- outside a string, a quoted name, or a comment, `--` before a byte
  of `0x7F` or more, which a client in `latin1` or another charset
  that the dump does not show, or the server (in `latin2`, `hebrew`,
  `hp8`, `latin7`, `macroman`, and others), may read as a space or a
  control byte, so that a comment starts there, and `--` before a
  control byte other than a space byte (`0x00` to `0x08`, `0x0E` to
  `0x1F`), which the server reads as a comment but the `mysql` and
  `mariadb` clients do not, so that they run a command such as `\C`
  later on the line;
- a `SET` of `sql_mode` that turns on `NO_BACKSLASH_ESCAPES` or
  `ANSI_QUOTES` (also through `ANSI` and the other modes that hold
  it), or whose value is not a plain string or a mode saved before;
- a restore of `sql_mode` or of the charset from a user variable that
  no plain top-level `SET @name = ...` gave a checked value or the
  session's own (`@@sql_mode`): a variable never set, set through a
  nested `:=`, a quoted name, or a name after `@` and a space or a
  comment (`SET @ m = ...`, which the server reads as no name), or
  named in a trigger, routine, or event body, which may set it when it
  runs; and a restore from `@ name` or `@@ name`. As MySQL and MariaDB
  evaluate every value of a `SET` before they assign any, a restore
  reads the variable as it was before its own `SET`, so
  `SET @m = '', sql_mode = @m` reads the `@m` of an earlier `SET`.
  A user variable whose name is longer than 64 characters is never
  trusted for a restore and does not count toward these limits. After
  one `SET` of more than 4096 assignments to user variables, or once
  more than 4096 variables are named in trigger, routine, or event
  bodies or given a value by a `SET` that a server may skip, no restore
  from a user variable passes for the rest of the run; once the run has
  recorded 4096 variables, a restore from a variable that is new after
  that stops;
- a system or user variable name, in a `SET`, in a trigger, routine,
  or event body, or in a value that a restore reads, with a byte of
  `0x80` or more (such as `sql_mödé` or `@öld_sql_mode`), or a quoted
  one that starts or ends with a space (``@@`sql_mode ` ``), which
  MySQL may find as another variable;
- a hex or bit literal right after `@`, also after a name and a dot
  (`@x'41'`, `@b'1'`, `@a.x'41'`, `@0x41`), as the server ends the
  variable name at the quote of an `X'...'` or `B'...'` literal, so
  that a word after it, such as `END`, is no part of the name;
- under a `DELIMITER` other than `;`, a second statement before the
  delimiter: a `;` followed by more than spaces and comments, outside
  a compound block (`BEGIN ... END`, `IF`, `WHILE`, `LOOP`, `REPEAT`,
  or `CASE`) of the body of a trigger, a routine, or an event; such a
  body that ends at the delimiter with a compound block still open (a
  word right after `@@` or `.`, such as `@@end` or `t.case`, is a
  name and opens or closes no block, and so is the run of words,
  numbers, and dots right after a single `@`, such as `@end` or
  `@x.end`, up to a space or a comment, after which `END` closes a
  block again: `@ END`, `@x. END`); and in
  such a body, a `DECLARE ... HANDLER FOR` condition that is not
  `SQLSTATE [VALUE] '...'`, a condition name, `SQLWARNING`,
  `NOT FOUND`, `SQLEXCEPTION`, or an error code (`1062`, `0x426`, or
  MariaDB's `+1062`), or a token after a condition that is neither a
  comma nor the start of the handler's statement (a word, a `quoted`
  label, or the `(` of a parenthesized `SELECT`);
- a conditional comment that a supported server may skip (`/*M!...`,
  which MySQL skips, or `/*!...` with a version other than five digits
  below `50700`, which MariaDB skips) around part of a statement, or
  around a `CREATE TABLE`, `ALTER TABLE`, `DROP TABLE`, `USE`, or a
  `SET` of `sql_mode` or the charset; a variable that such a `SET`
  gives a value is not trusted for a restore. The
  `/*!80016 DEFAULT ENCRYPTION='N' */` (or `'Y'`) of mysqldump's
  `CREATE DATABASE` is fine;
- any conditional comment that opens or closes inside a `SET`,
  `CREATE TABLE`, `ALTER TABLE`, `DROP TABLE`, or `USE` (one that holds
  the whole statement, as `/*!40101 SET ... */`, is fine, and so is the
  `/*!80000 '+'*/` of mysqldump's
  `SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ '...';`);
- a backslash outside a string, a quoted name, or a comment; a
  `/*...*/` comment or a conditional comment inside a conditional
  comment (a `#` or `-- ` comment there is fine); a statement that ends
  inside a conditional comment; or a `DELIMITER` line without one
  delimiter of plain characters;
- a backslash right after the version of a `/*!...*/` or `/*M!...*/`
  comment, where the `mariadb` client may run it as a command such as
  `\C` (a later one stops by the rule above), or anywhere inside a
  `/*+...*/` optimizer hint, inside a string too, where the `mysql`
  client may; mariadb-dump's sandbox line, exactly
  `/*M!999999\- enable the sandbox mode */` or, as mariadb-dump 11.4.2
  and 10.11.8 write it, `/*!999999\- enable the sandbox mode */`, is
  fine anywhere but inside another conditional comment;
- rows of a table named like a core table (a name that ends in
  `users`, `posts`, `options`, `site`, or the name of another core
  table) whose columns are unknown:
  no column list, and no `CREATE TABLE` before them, or an
  `ALTER TABLE` that adds, drops, renames, moves, or changes a column
  (every `MODIFY` and `CHANGE`), an `ALTER TABLE IF EXISTS`, a
  `DROP TABLE`, or a `USE`, since; or a `CREATE TABLE IF NOT EXISTS`
  of a table that the dump did not drop first, or a second
  `CREATE TABLE` of a table, which the server may not use. With
  `--prefix`, this holds for a core table of any prefix;
- an `INSERT` into a table of keys, such as usermeta or options, whose
  column list names the value column but not the key column: the rule
  of a value comes from its key;
- an `INSERT` into a core table whose column list, or `CREATE TABLE`
  when it has none, names one column twice, in any case: a rule names
  one column, so the second could not be told apart;
- a comment, a run of spaces, a name, or a `DELIMITER` line longer than
  64 MiB, or a users row whose values, up to the last of its login,
  email, and display name, take more than 64 MiB; a row of another core
  table whose values, up to the last one that its rules need (such as
  the key of a usermeta row, the `post_type` of a post, or the
  `user_id` of a comment), take more
  than 64 MiB; or an `INSERT` whose bytes outside its rows, before a
  row that stays, take more than 64 MiB. So a posts row whose values
  before its `post_type`, such as a long `post_content`, take more
  than 64 MiB stops the run: the run holds each posts row until its
  `post_type` tells whether it is a privacy request;
- a column that declares too few characters for its replacement, such
  as a `user_url` shorter than `https://example.com`, or an IP column
  shorter than 9 characters, the shortest replacement address.

A dump cut exactly between two statements is not detected: it reads as
a complete dump that ends early.

`REPLACE INTO`, `INSERT IGNORE`, and an `ON DUPLICATE KEY UPDATE`
clause of `col = VALUES(col)` items only are read like an `INSERT`.

The error goes to stderr. It names the input and, for a statement, its
line and kind; an error of an output also names the output. It holds no
value from the dump:

```text
wanonymizer: dump.sql:1: UPDATE: a statement of a kind that the run does not read
wanonymizer: dump.sql: cannot open the input: no such file or directory
wanonymizer: stdin: out/out.sql: cannot create the output: no such file or directory
wanonymizer: dump.sql: stdout: cannot write the output: broken pipe
```

A failed run never leaves output that looks complete. With `-o`, it
leaves no file, and with `--report`, no report file. On stdout, while
stdout is still writable, the output ends with these lines, so an
import of it fails. SIGINT, SIGTERM, and SIGHUP end a run the same way,
also while it waits for input; while a write to stdout is blocked (a
pipe that its reader does not read), the run removes its files and
exits 1 within about a second, and stdout cannot take these lines:

```sql
-- wanonymizer: the run failed; this dump is incomplete
wanonymizer: run failed, dump incomplete;
```

The last line ends in the dump's current delimiter. So
`wanonymizer anonymize dump.sql | mysql db` fails at that line, also
without `set -o pipefail`.

### The report

At the end of a successful run, the text report goes to stderr. A
failed run prints only its error. The report lists:

- each users table, with its row count and its replaced, emptied, kept,
  and not-checked columns (the columns that no rule names);
- each ruled table, a core table whose rows have no key, such as posts
  or comments, the same way; a column is listed by every rule that can
  change it, so `post_title` and `post_content`, which privacy
  requests replace and empty, are listed as replaced and emptied;
- each table of keys, such as usermeta or options, with its rows: kept,
  rewritten (the key's rule replaced or emptied the value, also when it
  was empty or NULL), removed by a rule, and removed without a rule,
  the names of the keys without a rule (see below), and its
  not-checked columns, which the not-checked line also names as
  `table.column`;
- the values emptied because they could not be read, by table and key
  (see [Values inside PHP-serialized data](#values-inside-php-serialized-data));
- each table without a rule, with the number of rows removed;
- the lines on what the run did not check: among them, that post
  content, titles, and excerpts, widgets, and cron arguments were kept;
  that the domain was kept, with the `wp search-replace` command; on
  stdin, that the profile and comment names do not match the users;
  and, last, how to set a password with `wp user update`.

For example:

```text
wanonymizer <version> report, realistic style
users table wp_users: 4 rows
  replaced: user_login, user_pass, user_nicename, user_email, user_url, display_name
  emptied: user_activation_key
  kept: ID, user_registered, user_status
  not checked: acme_note
ruled table wp_comments: 7 rows
  replaced: comment_author, comment_author_email, comment_author_url, comment_author_IP, comment_content
  emptied: comment_agent
  kept: comment_ID, comment_post_ID, comment_date, comment_date_gmt, comment_karma, comment_approved, comment_type, comment_parent, user_id
  not checked: none
table of keys wp_options: 148 rows: 117 kept, 5 rewritten, 23 removed by a rule, 3 removed without a rule
  keys without a rule: acme_license_key (1 row), acme_plugin_settings (1 row), widget (1 row)
table without a rule wp_acme_visits: 3 rows removed
unreadable values emptied in wp_postmeta, key _wp_attachment_metadata: 3 values
not checked by this run:
  - ...
```

A key name is data from the dump too, and a plugin can build one from
an email or an ID. So the report names a key without a rule only when
the name is made of ASCII letters, digits, `_`, `-`, and `.`, and shows
each run of 6 or more hex digits (`0`-`9`, `a`-`f`, `A`-`F`) as `*`, so that
such names group: `_transient_feed_9f86d081884c` shows as
`_transient_feed_*`. A run of digits and the `.` or `-` between them
shows as `*` too when it holds 6 or more digits in total, so that an
IP address or a phone number in a name does not show:
`llar_blocked_203.0.113.45` shows as `llar_blocked_*`, and
`callback_555-867-5309` as `callback_*`, while `ver_12.345` stays as
it is. A name with any other character, such as an `@`,
is only counted, among the other keys. The text report names the 50
keys with the most rows in each table, and says how many more there
are; the JSON report names them all. An unreadable value under a key
that the report does not name is counted under
`(a key that the report does not name)`.

With `--report FILE`, the JSON report holds the same facts, under the
keys:

- `format` (1), `version`, `style`;
- `users_tables` and `ruled_tables`, each with `name`, `rows`,
  `replaced`, `emptied`, `kept`, and `not_checked`;
- `key_tables`, each with `name`, `rows`, `rows_kept`,
  `rows_rewritten`, `rows_removed_by_rule`,
  `rows_removed_without_rule`, `keys_without_rule` (each with `name`
  and `rows`), and `other_keys_without_rule` (with `keys` and `rows`);
- `unreadable_values`, each with `table`, `key`, and `values`;
- `tables_without_rule`, each with `name` and `rows_removed`;
- `not_checked`: the lines on what the run did not check.

A key added to the JSON report does not change its `format`.

Neither report holds a value from the dump: only table names, column
names, the key names above, and counts.

### Name hints

The sweep reads the name of each column, key, or field inside a
serialized or JSON value that no rule names. A name that holds one of
the hints below, as whole words (split at underscores, hyphens, dots,
spaces, and case changes, so that billing_phone and billingPhone hold
phone, and telephone_id holds no ip), gets that kind's replacement
whatever its value. Where a name holds hints of several kinds, the first kind below
wins.

- Passwords, secrets, tokens, and API and license keys, emptied:
  `password`, `passwd`, `pwd`, `secret`, `token`, `api_key`, `apikey`,
  `access_key`, `private_key`, `license_key`.
- Emails, the new address that the same address gets everywhere in the
  run: `email`, `e_mail`.
- Phone numbers, a number of the same shape with other digits: `phone`,
  `telephone`, `tel`.
- IP addresses, an address of the documentation ranges: `ip`,
  `ipaddress`, `remote_addr`.
- Full names, a name of the style: `full_name`, `fullname`,
  `your_name`.
- First names: `first_name`, `firstname`, `given_name`.
- Last names: `last_name`, `lastname`, `surname`, `family_name`.
- Address parts and birth dates, emptied: `street`, `address`, `city`,
  `postcode`, `postal_code`, `zipcode`, `zip_code`, `birth_date`,
  `birthdate`, `birthday`, `date_of_birth`.

### What it does not cover yet

- Personal data in the text that the run keeps: post content, titles,
  and excerpts, widget text, and the arguments of scheduled events
  (cron), which the report names as not checked, and the theme
  settings (`theme_mods_*` and `customize_stashed_theme_mods`). They
  are kept as they are.
- A sweep of the tables, columns, and keys that no rule names. For now,
  the rows of a table or a key without a rule are removed, and a column
  without a rule, such as a plugin's column in a users table, is kept
  as it is and named as not checked: it can still hold personal data.
- Values inside JSON data, and the fields of PHP-serialized values that
  no rule names.
- The dates, such as `user_registered`, `post_date`, and
  `comment_date`: they are kept as they are.
- Replacing the site domain: the run keeps it on purpose (see
  [The site domain](#the-site-domain)).
- The data of plugins and themes, WooCommerce included: their tables,
  and their keys that no core rule names, are removed for now. Their
  widgets (`widget_*`) and the theme settings (`theme_mods_*` and
  `customize_stashed_theme_mods`) are kept as they are, not checked.
- A project config, for rules of your own plugins' tables and columns.

Until these are done, check the output yourself before you share it.
What is fit to share with a given recipient remains your decision.

## Install

These are the channels of the first release, which is not out yet.

- Homebrew (macOS):

  ```sh
  brew install --cask stefanoginella/tap/wanonymizer
  ```

  The fully qualified name trusts only this cask, because Homebrew
  requires explicit trust for non-official taps. To use the short name
  `wanonymizer`, first run:

  ```sh
  brew tap stefanoginella/tap
  brew trust --cask stefanoginella/tap/wanonymizer
  ```

- Debian and Ubuntu: download the `.deb` for your CPU (amd64 or arm64)
  from the [releases page](https://github.com/stefanoginella/wanonymizer/releases),
  then run `sudo apt install ./wanonymizer_<version>_linux_<cpu>.deb`.

- Fedora, RHEL, and other RPM systems: download the `.rpm` for your CPU
  (amd64 or arm64), then run
  `sudo dnf install ./wanonymizer_<version>_linux_<cpu>.rpm`.

- Archives: a `.tar.gz` for macOS and Linux and a `.zip` for Windows,
  each for amd64 and arm64, on the releases page. An archive has no top
  folder: it unpacks `LICENSE`, `README.md`, and the binary into the
  folder you unpack it in, where `tar` replaces files of the same name.
  So unpack it into an empty folder:

  ```sh
  mkdir wanonymizer
  tar -xzf wanonymizer_<version>_<os>_<cpu>.tar.gz -C wanonymizer
  ```

  ```powershell
  Expand-Archive wanonymizer_<version>_windows_<cpu>.zip -DestinationPath wanonymizer
  ```

  Then put `wanonymizer` (or `wanonymizer.exe`) on your `PATH`.

- From source, with Go 1.27.4 or later:

  ```sh
  go install github.com/stefanoginella/wanonymizer/cmd/wanonymizer@latest
  ```

A tag with a prerelease suffix, such as `v1.2.0-rc.1`, is published as
a GitHub prerelease, with its files, checksums, and attestations; the
Homebrew cask, like `go install ...@latest`, stays on the last stable
release.

## Verify a download

Each release lists the SHA-256 of every archive and package in
`checksums.txt`. Download it next to your file, then run:

```sh
sha256sum --ignore-missing --check checksums.txt         # Linux
shasum -a 256 --ignore-missing --check checksums.txt     # macOS
```

On Windows, in PowerShell, print the file's SHA-256 and its line of
`checksums.txt`; the two hashes must be equal:

```powershell
(Get-FileHash -Algorithm SHA256 <file>).Hash.ToLower()
Select-String -SimpleMatch <file> checksums.txt
```

Each file of `checksums.txt` also has a GitHub build provenance
attestation. With the [GitHub CLI](https://cli.github.com/), this
command checks that the attestation of your file was signed by the
`release.yml` workflow of this repository:

```sh
gh attestation verify <file> --repo stefanoginella/wanonymizer \
  --signer-workflow stefanoginella/wanonymizer/.github/workflows/release.yml
```

## macOS: unsigned binaries

The macOS binaries are not signed or notarized. The Homebrew cask
removes the quarantine attribute itself. For a direct download, remove
it before the first run, or macOS blocks the binary:

```sh
xattr -dr com.apple.quarantine <path to the binary>
```

`<path to the binary>` is the unpacked `wanonymizer` binary, as in the
cask. Run it on the binary only: on a folder, it would also remove the
attribute from every other download in that folder.

## Development

You need Go 1.27.4 or later, `make`, and `curl`. On Linux and Windows,
you also need a C compiler (such as gcc) for `go test -race`: the race
detector needs cgo there. macOS needs none.

- `make tools` downloads the pinned versions of golangci-lint,
  GoReleaser, actionlint, and zizmor into `./bin/` (gitignored), each
  checked against its SHA-256 first, and replaces the copies that are
  there. It runs on macOS and Linux. The Makefile uses `./bin/` before
  the tools on your `PATH`.
- `make check` runs every check, fast to slow, and stops at the first
  failure: `gofmt -l` on the `.go` files that `./...` walks,
  `go vet ./...`, `golangci-lint run`, `go mod tidy -diff` (fails when
  `go.mod` or `go.sum` would change), `go test -race ./...`,
  `go build -o /dev/null ./...`, and a dependency check that fails when
  the binary's package graph holds `net`, `net/http`, `crypto/tls`,
  `os/exec`, or `database/sql`. `go vet`, `golangci-lint`, and the
  dependency check run once per release target (macOS, Linux, and
  Windows, each on amd64 and arm64), with `CGO_ENABLED=0` as the
  release builds, then once more on your system with cgo as `go env`
  sets it, as `go install` builds: code built only for another system
  is checked, and so is code built only with cgo for your system. A
  file built both only with cgo and only for another system is not
  checked yet.
- `make snapshot` builds the release into `./dist/` (archives,
  packages, checksums, and the cask) and publishes nothing.

## License

[MIT](LICENSE).
