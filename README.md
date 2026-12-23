# wanonymizer

> **Status: the 0.x releases fit a developer copy.** Use a release on
> a copy of a real dump that stays with you, to debug or develop
> locally. Treat the output and the reports as confidential, and check
> both before anyone else gets them, such as an agency, a support
> team, or an LLM service: the sweep leaves names, street addresses,
> and other text without a pattern (see
> [What it does not cover yet](#what-it-does-not-cover-yet)). A 0.x
> release can still change its flags and output between releases, as
> the [changelog](CHANGELOG.md) marks.

wanonymizer is a command-line tool for WordPress SQL dumps: it reads
a dump file, plain or gzip, and writes a dump in which the personal
data and keys that its rules know about (users, customers, orders,
form entries, password hashes, API keys) are replaced or removed, so
that the copy still imports into a blank site to debug or develop
locally. Each run writes a report of what it replaced, removed, and
swept, and of the risk that stays. It works offline and never writes
to a database or to its input file. It is a tool, not a legal
assessment: a run alone does not make a copy fit to give to others,
such as an LLM service. Check the output first; whether a changed
dump is fit to share with a given recipient remains your decision.

## Status

The [0.x releases](CHANGELOG.md) fit a copy of a real dump that stays
with you, to debug or develop locally. Treat the output and the
reports as confidential, and check both before anyone else gets them.
The `anonymize` command has rules for every core table of WordPress
7.1: users, usermeta, posts, postmeta, comments, commentmeta, options,
the terms tables, links, and the tables of a multisite network. Every
value that no rule changes goes through the sweep: the rows of the
tables of plugins and themes, the rows of each key that no rule names,
such as a plugin's options, the columns that no rule names, and the
values that a rule keeps, such as post content, titles, and excerpts.
The sweep replaces the emails, phone numbers, public IP addresses, and
values of known users that it recognises, also inside PHP-serialized
and JSON values, cuts out the keys and tokens of known providers, and
keeps every other byte, so names, street addresses, and other text
without a pattern stay (see [The sweep](#the-sweep)). `--strict`
removes instead what no rule names. Each password-protected post gets
the password `wanonymizer-post`. A second pack has rules for
WooCommerce 11.3.1: its orders, customers, addresses, sessions, keys,
and settings (see
[What a run changes in a WooCommerce shop](#what-a-run-changes-in-a-woocommerce-shop)).
Five more packs have rules for WooCommerce Subscriptions, Stripe,
PayPal Payments, Memberships, and Bookings (see
[What a run changes with the WooCommerce extensions](#what-a-run-changes-with-the-woocommerce-extensions)).
Five more have rules for the form plugins Gravity Forms, WPForms,
Contact Form 7 with Flamingo, Fluent Forms, and Ninja Forms: each
entry value by the type of its field, and their settings and secrets
(see
[What a run changes with the form plugins](#what-a-run-changes-with-the-form-plugins)).
Rules for other plugins and extensions are planned, not shipped; a
project config adds the rules of your own plugins and tables (see
[The project config](#the-project-config)). See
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
wanonymizer anonymize FILE [-o FILE] [--style realistic|synthetic]
                      [--locale en|fr|es] [--prefix PREFIX]
                      [--report FILE] [--config FILE] [--strict]
```

It reads the dump FILE, which must be a regular file. It writes the
dump to stdout, and the run report to stderr:

```sh
wanonymizer anonymize dump.sql > out.sql
wanonymizer anonymize dump.sql -o out.sql --report report.json
```

The run reads FILE twice, so that the profile and comment names and
the values of known users match their users (see
[The first pass and the names](#the-first-pass-and-the-names)). So it
does not read stdin: no FILE, or `-` as FILE, is a usage error (exit
2). It also refuses a FILE that is not a regular file, with exit 1
before it reads a byte: a pipe, a FIFO, a directory, a device, any
path under `/dev` (`/dev/stdin`, `/dev/fd/3`, also with a file behind
it, and a file under `/dev/shm`), and a descriptor path under `/proc`
(`/proc/self/fd/0`). A symlink is read as the file that it points to,
so a symlink to one of these is refused too. Save the dump to a file
first.

When the raw dump must not leave the server, make the dump on the
server and run the tool there, then copy only the output, and delete
the raw dump file. Write both files to a private folder outside the
web root, such as one in your home folder: `wp db export` writes to
the current folder, often the WordPress folder itself, where the web
server can serve the raw dump to anyone who guesses its name.

```sh
mkdir -p -m 700 ~/wanonymizer
wp db export ~/wanonymizer/dump.sql
wanonymizer anonymize ~/wanonymizer/dump.sql -o ~/wanonymizer/out.sql
rm ~/wanonymizer/dump.sql
```

It reads dumps from mysqldump (MySQL 5.7, 8.0, 8.4, and 9.x) and
mariadb-dump (MariaDB 10.6, 10.11, 11.4, and 11.8), which covers
`wp db export`, exports of phpMyAdmin 5.2 and Adminer, and UpdraftPlus
backups. [What a run stops on](#what-a-run-stops-on) lists what it does
not read in them, and a limit of partitioned tables. It also reads a
gzip-compressed dump of any of them: it detects gzip by the first bytes
of the input, not by the file name. It writes no compressed output.
Pipe the output through gzip instead:

```sh
wanonymizer anonymize dump.sql.gz | gzip > out.sql.gz
```

It does not read an xz, bzip2, zstd, or zip dump: unpack it to a file
first (`unxz -k`, `bunzip2 -k`, `unzstd`, or `unzip`), then give the
tool that file:

```sh
unxz -k dump.sql.xz
wanonymizer anonymize dump.sql -o out.sql
```

Flags:

- `-o FILE`, `--output FILE`: write the dump to FILE instead of stdout.
  The run writes a temporary file in the same folder and renames it to
  FILE only when it succeeds, so a failed run leaves no file. The file
  gets mode 0600 (read and write by you only). An `-o` path that names
  the input file is refused.
- `--style realistic|synthetic`: the look of the replacements, with
  every email at `example.com`. `realistic`, the default, uses names
  from published lists of the language that `--locale` picks:
  `Mary Johnson`, `mary.johnson.k7q2`, `mary.johnson.k7q2@example.com`
  (see [Realistic names](#realistic-names)). `synthetic` makes the
  replaced data easy to see, all in ASCII: `User k7q2`, `user-k7q2`,
  `user-k7q2@example.com`. In both styles a display name never equals
  the row's own original: where a short column cuts `User k7q2` to the
  original, such as `User`, it becomes `U k7q2` or `k7q2`, cut to fit.
- `--locale en|fr|es`: the language of the realistic names, and of the
  logins, slugs, emails, and URLs built from them: `en`, the default,
  `fr`, or `es` (see [Realistic names](#realistic-names)). With
  `--style synthetic` it changes nothing: the output and the report
  are the same, byte for byte, as without it. Any other value, such as
  `FR`, `fr_FR`, or `de`, is a usage error.
- `--prefix PREFIX`: apply the rules in full only to the core tables of
  PREFIX, such as `wp_` or `wp_2_`: the tables named PREFIX plus a core
  table's name, such as `wp_2_posts`, and the same for the tables of
  WooCommerce and its extensions, such as `wp_2_wc_orders`. Without it,
  the rules apply to
  each table whose name ends in a core table's name, such as `users`,
  `posts`, or `options`, or in the name of a WooCommerce table, such as
  `wc_orders`, and that has the columns of that table, for any prefix. So the per-site tables of a network
  (`wp_2_posts`, `wp_2_options`) follow the rules of their single-site
  form. With it, a core table of another prefix is a table without a
  rule: its rows are kept and swept like the rows of a plugin's table,
  or removed with `--strict`. The sweep has no rule of a users table
  for them: `--prefix wp_2_` keeps the logins, display names, and URLs
  of `wp_users` as they are, and replaces only what the sweep finds,
  such as each `user_email`, which a name hint covers, and each
  `user_pass`, which the password hint `pass` empties. The options and
  `sitemeta` tables of another prefix, such as `wp_options` and
  `wp_sitemeta` with `--prefix wp_2_`, still lose the secrets that the
  built-in rules take out. A row whose key a built-in rule removes is
  removed, such as `auth_key`, `mailserver_pass`, `delete_blog_hash`,
  and each transient. A value, or a field inside a value, that a
  built-in rule empties is emptied, such as `rg_gforms_key`. The rules
  that replace a value do not apply there: `admin_email` and
  `site_admins` get only what the sweep finds. With `--config`, the key
  rules of the config that remove or empty apply there too: those under
  `suffix: options` or `suffix: sitemeta`, and those under a longer
  suffix that the table's name ends in, such as `wp_options`. The config
  turns no built-in rule off there, with one exception: a config table
  whose suffix plus PREFIX is the exact name of the table, such as
  `suffix: 2_options` with `--prefix wp_` for `wp_2_options`, rules that
  table in full, so `action: keep` there keeps its secrets (see
  [How a dump table gets its rules](docs/packs.md#how-a-dump-table-gets-its-rules)).
  Every other row is kept and swept.
  The sweep reads the name of a key that no built-in rule
  names, so it empties the value of `acme_api_key` (see
  [Name hints](#name-hints)). The report counts the removed rows under
  the table without a rule, and each value that a rule changes there as
  a name hint. A value that the rule of one of its fields cannot read is
  emptied too: the report counts it as an unreadable value, by table and
  column and not by key, and not as a name hint. Add `--strict` to
  remove every row of these tables. The
  comment authors of `wp_2_comments` get names of their own (see
  [The first pass and the names](#the-first-pass-and-the-names)), and only
  the users tables of PREFIX give known users to the sweep.
- `--report FILE`: also write the run report to FILE as JSON. The file
  is written like `-o`, with mode 0600, and a path that names the input
  file, or the same file as `-o`, is refused; two new paths that differ
  only in case count as the same file. A successful run saves the
  report first, then the dump.
- `--config FILE`: also apply the project config FILE, and the always
  and never lists of its local file beside it, such as
  `wanonymizer.local.yaml` for `wanonymizer.yaml` (see
  [The project config](#the-project-config)). Without it, the run reads
  no config. An `-o` or `--report` path that names the config file or
  its local file is refused.
- `--strict`: remove what no rule names, instead of sweeping it. A
  table without a rule keeps its `CREATE TABLE` and its other
  statements but loses its rows, the rows of each key without a rule
  are removed, and each string, hex, or bit value of a column that no
  rule names is emptied, as a blob written as hex holds text (numbers
  and NULL stay), except in a `PRIMARY KEY` or `UNIQUE` key: there each
  value gets a filler of its own, and the run stops when the column is
  not of a string type, a key holds a prefix of it, or it is too short
  for a free filler (see [The sweep](#the-sweep)). The values with a
  rule are still swept: a value that a rule keeps, such as post
  content, as without the flag. The report counts the rows removed and
  the values emptied.
- `-h`, `--help`: print the usage of `anonymize` to stdout.

### Exit codes

- 0: the run succeeded.
- 1: the run failed: the input holds a statement that the tool stops
  on, or the input cannot be read or is not a regular file, or a
  `--config` file or its local file fails to load, or the output
  cannot be written (a closed pipe included), or SIGINT, SIGTERM, or
  SIGHUP stopped it.
- 2: a usage error: no command, an unknown command or flag, a flag
  without its value, a `--style` other than `realistic` or
  `synthetic`, a `--locale` other than `en`, `fr`, or `es`, no FILE or
  `-` as FILE, a second FILE, an `-o` or `--report` path that names the
  input file, the config file, or its local file, or `-o` and
  `--report` that name the same file. The usage goes to stderr.

### Realistic names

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
[`THIRD_PARTY_NOTICES`](THIRD_PARTY_NOTICES) credits each source and
names its license.

### What a run changes in a users table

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
| a column that no rule names, such as a plugin's | swept with its column's name (see [The sweep](#the-sweep)); its strings, hex, and bit values emptied with `--strict`, except in a `PRIMARY KEY` or `UNIQUE` key, where each value gets a filler of its own, or the run stops (see [The sweep](#the-sweep)) |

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
[Logging in after an import](#logging-in-after-an-import)). To log in, set a password with
WP-CLI: see [Logging in after an import](#logging-in-after-an-import).

### What a run changes in the other core tables

The rules are in [`packs/core.yaml`](packs/core.yaml), each with a
comment that says why. Under every rule but `remove`, an empty or NULL
value stays as it is; `remove` drops the row whatever its value. A
column that a table below does not name, such as a plugin's column, is
swept with its column's name, and the report names it as swept; with
`--strict`, its strings, hex, and bit values are emptied, except in a
`PRIMARY KEY` or `UNIQUE` key, where each value gets a filler of its
own, or the run stops (see [The sweep](#the-sweep)). A value
that a rule keeps, "kept" below, keeps its rule but is still swept,
with no name hint from its
column or key (see [The sweep](#the-sweep)): an email, a phone number,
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
[What a run changes in a WooCommerce shop](#what-a-run-changes-in-a-woocommerce-shop)).

#### usermeta: the profiles

| Key | In the output |
|---|---|
| `first_name`, `last_name` | the first word and the rest of the user's new `display_name` (see [The first pass and the names](#the-first-pass-and-the-names)) |
| `nickname` | the user's new login |
| `description` (the biography), `wporg_favorites` | emptied |
| `session_tokens`, `_application_passwords`, `_new_email`, `community-events-location` | the row is removed |
| the roles and levels (`wp_capabilities`, `wp_user_level`, and the `wp_2_capabilities` of the other sites of a network), the editor and admin settings, the screen options, `primary_blog`, `source_domain` | kept |
| any other key | the row is kept and swept with the key's name; removed with `--strict` |

#### comments and commentmeta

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
[What a run changes in a WooCommerce shop](#what-a-run-changes-in-a-woocommerce-shop)).

In commentmeta, the trash and note keys (`_wp_trash_meta_status`,
`_wp_trash_meta_time`, `_wp_note_status`) are kept, and the rows of
every other key, such as a spam filter's, are kept and swept, or
removed with `--strict`.

#### options: the settings

| Option | In the output |
|---|---|
| `admin_email`, `new_admin_email`, `mailserver_login` | the new address that the same address gets everywhere in the run |
| `moderation_keys`, `disallowed_keys` | emptied |
| the salts and keys (`auth_key`, `auth_salt`, and the others), `secret_key`, `recovery_mode_auth_*`, `recovery_keys`, `mailserver_pass`, `adminhash`, `delete_blog_hash`, `auto_core_update_notified`, `ftp_credentials` | the row is removed; WordPress makes new salts and keys when they are missing |
| every transient: `_transient_*`, `_site_transient_*`, and their `_timeout_` rows | the row is removed; WordPress fetches or computes them again |
| `siteurl`, `home` | kept (see [The site domain](#the-site-domain)) |
| `wp_user_roles` (under the table's prefix), `widget_*`, `theme_mods_*`, and every other option that core writes, such as `blogname`, `active_plugins`, `sidebars_widgets`, and `cron` | kept |
| any other option | the row is kept and swept with the option's name; removed with `--strict` |

#### posts and postmeta

| Column | In the output |
|---|---|
| `post_password` | `wanonymizer-post` in every post that has a password, so a protected post stays protected and opens with that password |
| `post_content`, `post_title`, `post_excerpt`, `post_content_filtered` | kept, and swept: the emails, phone numbers, public IP addresses, and keys that the sweep finds are replaced or cut out; names, addresses, and other personal data without a pattern stay |
| `guid` | kept (see [The site domain](#the-site-domain)) |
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

#### terms and links

- terms, term_taxonomy, and term_relationships: kept.
- termmeta: core writes no key there, so every row is kept and swept
  (removed with `--strict`), and the report names its keys.
- links: kept, but `link_notes`, the private notes, is emptied.

#### Multisite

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

#### Values inside PHP-serialized data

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
field that a rule replaced is not swept again. Every other serialized
or JSON value is swept, field by field (see
[Serialized and JSON values](#serialized-and-json-values)).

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

### What a run changes in a WooCommerce shop

The rules for WooCommerce 11.3.1 and the Action Scheduler 4.1.0 that
it bundles are in [`packs/woocommerce.yaml`](packs/woocommerce.yaml),
each with a comment that says why. They cover orders stored in HPOS
(`wp_wc_orders` and its tables), in posts (legacy), or in both, with
data sync on: both copies of an order get the same replacements. The
pack rules WooCommerce's own tables, and its keys, options, and
columns in the core tables (usermeta, postmeta, options, posts,
comments, and commentmeta). As in the core tables, an empty or NULL
value stays as it is, a value that a rule keeps is still swept (a
kept field inside a serialized or JSON value too, with no name hint,
as a kept column is), and a
table, key, or column that no rule names is swept, or removed or
emptied with `--strict` (see [The sweep](#the-sweep)).

#### Addresses

These rules apply to each billing and shipping address: of an order
(`wc_order_addresses`, and the `_billing_*` and `_shipping_*` keys of
a legacy order), of a customer (the `billing_*` and `shipping_*` keys
of usermeta), of `wc_customer_lookup`, of the customer inside a cart
session, and to the store's own address (`woocommerce_store_address`,
`woocommerce_store_address_2`, `woocommerce_store_city`, and
`woocommerce_store_postcode`, and the street, email, and phone of the
point-of-sale store, whose name, the shop's own, is kept) and to the address
of each local pickup location
(`pickup_location_pickup_locations`).

| Field | In the output |
|---|---|
| first name, last name | the new name of the address's user (in a customer's own address, the customer lookup, and a session) or of the order's customer (in an order), where the name equals that person's original account name (`first_name` and `last_name` in usermeta), byte for byte; any other name, such as a guest's or a gift's recipient's, also one saved in a customer's own address, a name of its own, the same for the same original everywhere in the run |
| company | `Example Company` |
| street lines (`address_1`, `address_2`) | `1 Example Street` |
| city | kept when a tax rate of the shop that fits the address names it; else the first of `Example City`, `Sample City`, `Example Town`, `Example City 2`, `Example City 3`, and so on, that no tax rate of the shop names |
| postcode | kept when the shop's rules name it, else drawn again in its shape (see below) |
| country, state | kept |
| email | the new address that the same address gets everywhere in the run |
| phone | the number that the sweep gives the same number: the same shape with other digits (see [What the sweep finds](#what-the-sweep-finds)); a digit of another script, such as `٤` or `４`, is drawn again in its own script here, which the sweep of other values does not do |

The fixed values are the same in every `--style` and `--locale`, and
are cut to fit their column. So a business customer still shows a
company, and a reorder on the copy finds a street and a city.

The postcodes and cities keep the tax rates and the shipping zone that
WooCommerce picks for their address. The run reads the shop's rules
from `woocommerce_tax_rates`, `woocommerce_tax_rate_locations`, and
`woocommerce_shipping_zone_locations`, which it keeps byte for byte,
and matches each address against them as WooCommerce does: exact
postcodes, wildcards such as `CB1*`, numeric and letter ranges such as
`90210...90299`, a US ZIP+4 against its 5-digit form (in a range, only
one of digits up to 99999; any other range compares it whole), a tax rate's
country, state, and cities, and a zone's continent, country, and
state. Where WooCommerce's matching leaves a case open, the run reads
it toward a match, so a few more postcodes stay than WooCommerce needs.

- A postcode that a rule names exactly stays as it is. So does one
  that a wildcard or a range leaves no other value for, and one whose
  country's pattern allows no other value of its shape, such as
  `STHL 1ZZ` or `GIR 0AA`; the report counts these as kept.
- Every other postcode is drawn again in its shape: the start that a
  matched wildcard needs, such as `CB1` of `CB1 2AB` under `CB1*`, or
  the 5-digit ZIP of a ZIP+4, stays; each other letter, of any script,
  becomes an ASCII upper-case letter (`Е` of a Cyrillic `ЕК 123`
  becomes one of `A` to `Z`), and each other digit a digit of its own
  script (`٣` stays an Arabic-Indic digit), inside a matched range; spaces
  and hyphens stay in place. A draw is taken when it differs from the
  original, matches the same tax rates and zone, and passes its
  country's pattern of the `postcode-validator` package, which
  WooCommerce's checkout uses (when the original passes it; a DK, CZ,
  or SK postcode may carry its country prefix, such as `DK-`; a
  country without a pattern needs only the shape). When no draw passes
  the pattern, the first letter or digit stays and the rest is drawn
  again, then the first two, and so on, so that a fixed start of the
  pattern, such as `LV-`, `SE-`, `JE`, `D6W`, `980`, or `BFPO`, stays.
  The same postcode in the same country gets the same new postcode in
  a run.
- An empty postcode stays empty, and one with no letter or digit stays
  as it is, counted as kept. So does one that finds no draw with up to
  its first 15 letters and digits kept, which only a value longer than
  any country's postcode can.

The report counts the addresses whose postcode or city a rule kept
(see [The report](#the-report)). The first pass reads the tax and
shipping rules before any address, also when the dump writes them
after the addresses (see
[The first pass and the names](#the-first-pass-and-the-names)).

#### Orders, notes, sessions, and emails

| Data | In the output |
|---|---|
| an order's IP (`wc_orders.ip_address`, `_customer_ip_address`) and a download's IP (`wc_download_log`) | an address as in the comments, the same for the same original (see [comments and commentmeta](#comments-and-commentmeta)) |
| an order's browser string (`user_agent`, `_customer_user_agent`), and that of order attribution | emptied |
| the customer's checkout note (`wc_orders.customer_note`, a legacy order's `post_excerpt`), a refund's reason (`_refund_reason`, an older refund's `post_excerpt`) | ASCII filler words of the original's length in bytes |
| `_billing_address_index`, `_shipping_address_index` | emptied; WooCommerce rebuilds them on the next save of the order |
| the payer of a legacy PayPal Standard order (`Payer first name`, `Payer last name`, `Payer PayPal address`) | names as in an order's address, and the new address that the same address gets everywhere in the run |
| order and refund keys (`_order_key`, `order_key`, and the `post_password` of a legacy order or refund), transaction IDs, the PayPal capture, authorization, and order IDs, dates, totals, statuses, currency, payment method, and the links to the customer and the parent order | kept |
| order attribution (`_wc_order_attribution_*`): the source, referrer, and UTM values | kept, and swept |
| an order note that WooCommerce writes itself (comment type `order_note` and author `WooCommerce`) | its author, agent, and body kept, and swept; its email by the core comment rule |
| an order note that staff write, and a product review or a comment, also one whose author is named `WooCommerce` | the core comment rules: the body becomes filler and the agent is emptied |
| a cart session (`woocommerce_sessions`) | inside `session_value`, the customer's fields by the address rules (the billing fields under the names that WooCommerce 11.3.1 writes, `first_name`, `company`, `address_1`, `city`, `postcode`, and so on, and under the `billing_` names of older stores) and the checkout note filler; the cart and the rest kept, and swept, so the cart can be replayed on the copy |
| a saved cart (`_woocommerce_persistent_cart_*`) | kept, and swept |
| `wc_customer_lookup` | `username` the user's new login; the names, email, phones, city, and postcode by the address rules; the dates kept |
| the emails of download permissions, back-in-stock sign-ups, a coupon's `customer_email`, `_wc_email_verified_*`, the store's sender, reply-to, and stock alert addresses, the store email of the setup wizard's answers (`store_email` in `woocommerce_onboarding_profile`), and the recipients, CC, and BCC of each email of WooCommerce itself, to the shop or to a customer (`woocommerce_<id>_settings`) | the new address that the same address gets everywhere in the run, so a download link still checks the order's email; in a list of recipients (the stock alert recipients, and the recipients, CC, or BCC of an email) separated by commas, each address on its own, the commas and spaces kept; the other settings of each email (its subject, heading, preheader, and additional content) are kept, and swept, also with `--strict`, so a name or street that the shop wrote there stays |
| who used a coupon (`_used_by`, `_maybe_used_by_*`, `_coupon_held_*`) | a user ID kept, a guest's email replaced as above; in `_used_by_email`, `<user ID>:<email>`, the ID kept and the email replaced |
| a rate-limit key that ends in a hash of an IP or an email (`wc_rate_limits`) | the hash drawn again from the run key, in hex of its length, unique in the table; a key that ends in a user ID is kept, and swept |
| the `args` and `extended_args` of a queued email (`woocommerce_send_queued_transactional_email`) | the customer note filler; a new customer's login and email by their kinds, and their first and last name the new names of the user whom that login or email names where they are that user's account name, else names of their own; each cut to fit the room that the column leaves; the rest kept, and swept |
| the `args` of an action whose JSON sits in `extended_args` | `args` holds the MD5 of that JSON, and someone who guesses the args could confirm the guess with it: it becomes a hash drawn from the run key |
| the other actions' args, the action logs, and the database log (`woocommerce_log`) | kept, and swept |
| the tax and shipping tables, order items and their meta, and the lookup and stats tables | kept |
| WooCommerce's own settings, by name (pages, flags, units, formats, endpoints, stock and tax settings, the HPOS and feature switches, versions), and its user meta of no person (`_woocommerce_tracks_anon_id`, `dismissed_*_notice`, `wc_admin_*`, and the `woocommerce_admin_*` screen settings) | kept, and swept, also with `--strict`; the store's sender and reply-to names, email footer, store notice, and privacy policy texts have no rule, and an extension's option has one only in the extension's pack (see [What a run changes with the WooCommerce extensions](#what-a-run-changes-with-the-woocommerce-extensions)) |

#### Keys and secrets

Each of these is emptied, so that no key of the live shop works on the
copy:

- REST API keys (`woocommerce_api_keys`): `consumer_key`,
  `consumer_secret`, `truncated_key`, and `nonces`; the description
  becomes filler.
- Webhooks (`wc_webhooks`): `secret`; the name becomes filler, and
  `delivery_url` becomes `https://example.com`, so the copy never calls
  the live endpoint.
- Saved cards (`woocommerce_payment_tokens`): `token`, and the
  `last4`, `expiry_year`, and `expiry_month` meta; the card type stays.
- Shipments (`wc_order_fulfillment_meta`): `_tracking_number` and
  `_tracking_url`, which lead to the delivery address at the carrier;
  the fulfillment's order, status, items, provider, and dates stay.
- Back-in-stock sign-ups: `verification_action_key` and
  `unsubscribe_action_key`; and a pending email verification,
  `_wc_email_verification_key_*`, with its reset proof,
  `_wc_email_verification_reset_proof_*` (a hash of the user's
  password reset key, `user_activation_key`, and a hash of the
  recipient's email).
- Options: in `woocommerce_bacs_accounts`, each account's
  `account_name`, `account_number`, `sort_code`, `iban`, and `bic` (the
  `bank_name` stays); in `woocommerce_paypal_settings`, the identity
  token and the live and sandbox API credentials (its `email` and
  `receiver_email` are replaced); `woocommerce_share_key`; in
  `woocommerce_helper_data`, the access token and its secret (the
  account's email is replaced, and its name gets a name of its own, as
  do the email and name of the account that was last disconnected,
  `last_disconnected_user_data`);
  and the MaxMind `license_key` of
  `woocommerce_maxmind_geolocation_settings`.

#### The risk that stays in a shop

These stay as they are, on purpose, and can still point to a person
together with other records:

- Order dates and totals: reports, refunds, and scheduled actions need
  them, but a date and a total can still match a bank statement or a
  card payment; the report says so in a run that met orders.
- Transaction IDs and the PayPal IDs: payment debugging needs them, and
  the order notes that WooCommerce writes quote them; someone with the
  shop's gateway account can look up the payer by one.
- The postcodes that the shop's rules name exactly, or so narrowly
  that no other postcode fits, and the cities that a tax rate names:
  a customer at such an address keeps their postcode or city. The
  report counts these addresses. A redrawn postcode keeps the start
  that a matched wildcard needs, such as `CB1`, and stays inside a
  matched range, so it still names the area that the rule names.
- Countries, states, and order keys, and the text of WooCommerce's own
  order notes, of order attribution, of order item meta, and of the
  logs, beyond what the sweep finds.

Not covered by this pack: the WooCommerce extensions, which have packs
of their own for Subscriptions, Stripe, PayPal Payments, Memberships,
and Bookings (see the next section); any other extension, such as
WooPayments, Square, or Braintree, and its options, whose tables and
keys get the sweep only, or are removed with `--strict`, until a pack
for it or your project config rules them; a plugin's data inside
order item meta and cart items, such as a product add-on's text, kept
and swept; and the older Action Scheduler stores
(`scheduled-action` posts and `action_log` comments), kept and swept.

### What a run changes with the WooCommerce extensions

Five more packs rule the data of paid WooCommerce extensions, each in
its own file with a comment that says why for each rule. They load
after the WooCommerce pack and add their rules to the core and
WooCommerce tables (usermeta, postmeta, options, posts, comments,
commentmeta, `wc_orders_meta`, order item meta, payment token meta,
sessions, and the Action Scheduler args), and rule the few tables of
their own. A pack reads no plugin list: it changes the rows of its
extension wherever the dump holds them, and nothing in a dump without
them. As in the WooCommerce pack, an empty or NULL value stays as it
is, a value that a rule keeps is still swept (a field inside a
serialized or JSON value too), and a table, key, or field that no rule
names is swept, or removed or emptied with `--strict`.

Each pack was written from one version of its extension and the
sources below. A later version may store data under keys that the pack
does not know: those are kept and swept, and the report lists them as
keys without a rule (see [The report](#the-report)).

| Pack | File | Written for | Read from |
|---|---|---|---|
| Subscriptions | [`packs/woocommerce-subscriptions.yaml`](packs/woocommerce-subscriptions.yaml) | WooCommerce Subscriptions 9.5.0 | its code in the GPL mirror `pronamic/woocommerce-subscriptions`, tag v9.5.0 |
| Stripe | [`packs/woocommerce-stripe.yaml`](packs/woocommerce-stripe.yaml) | WooCommerce Stripe Payment Gateway 11.3.0 | its public code, tag 11.3.0 |
| PayPal Payments | [`packs/woocommerce-paypal-payments.yaml`](packs/woocommerce-paypal-payments.yaml) | WooCommerce PayPal Payments 4.2.3, and the data that the retired PayPal Express Checkout left | the public code of PayPal Payments, tag 4.2.3, and the last public code of PayPal Express Checkout (2023) |
| Memberships | [`packs/woocommerce-memberships.yaml`](packs/woocommerce-memberships.yaml) | WooCommerce Memberships 1.30.4 | closed source: the 1.26.11 code of a GPL mirror (2025) and WooCommerce's data-structure document of Memberships |
| Bookings | [`packs/woocommerce-bookings.yaml`](packs/woocommerce-bookings.yaml) | WooCommerce Bookings 3.19.0 | closed source: the 2.2.0 code of a GPL mirror (2024), the official changelog up to 3.19.0, and Automattic's public list of the 3.x booking meta keys |

The payment method IDs and recurring agreements of the gateways are
emptied, so that no card or PayPal account of the live shop can be
charged from the copy; their customer, intent, charge, order, and
refund IDs are kept, as they open a record only with the shop's own
gateway account. A run that meets a row of one of these packs says in
its report that these IDs and the subscription, membership, and
booking dates were kept.

#### Subscriptions

A subscription is an order of the type `shop_subscription`, in HPOS,
as a legacy post with its postmeta, or both. It gets the order rules
of the WooCommerce pack (see [Addresses](#addresses) and
[Orders, notes, sessions, and emails](#orders-notes-sessions-and-emails)),
with the subscription's customer: the names, `Example Company`,
`1 Example Street`, the city and postcode against the same tax and
shipping rules, the email, phone, and IP replaced, the browser string
emptied, and the checkout note filler. A renewal, resubscribe, or
switch order is an order, with the same rules.

| Data | In the output |
|---|---|
| the staging lock, `wc_subscriptions_siteurl` and `wcs_ignore_duplicate_siteurl_notice` | the fixed URL `https://example.invalid` in the form that Subscriptions stores, `https://example_[wc_subscriptions_siteurl]_.invalid`, whatever the live URL; an empty option stays empty |
| a gift's recipient email (`_recipient_user_email_address`) | the new address that the same address gets everywhere in the run, as in the recipient's users row; a recipient is a user, with the core and WooCommerce rules |
| a deleted gift recipient's data on a line item (`wcsg_deleted_recipient_data`) | emptied |
| the PayPal Standard subscription profile IDs (`_paypal_subscription_id`, `_old_paypal_subscriber_id`, `_old_paypal_subscription_id`, `_switched_paypal_subscription_id`) in order meta, and `_paypal_subscription_id` in user meta | emptied |
| the external trigger token (`woocommerce_subscriptions_external_trigger_token`), the PayPal API usernames of `wcs_paypal_rt_enabled_accounts`, and the PayPal profile IDs of `wcs_paypal_credentials_error_affected_profiles` | emptied, each string of a list; the list kept |
| the recipients of the seven admin emails of Subscriptions (new renewal and switch orders, cancelled, expired, suspended, and reactivated subscriptions, and payment retries), and the CC and BCC of every Subscriptions email, to the shop, to a customer, or to a gift recipient (`woocommerce_<id>_settings`) | as the recipients, CC, and BCC of WooCommerce's own emails |
| the failed scheduled actions (`woocommerce_subscriptions_failed_scheduled_actions`) and the early renewal locks (`woocommerce_subscriptions_early_renewal_lock_*`) | kept, and swept, also with `--strict` |
| the order key, the transaction ID, the schedule dates (`_schedule_*`), the billing period and interval, the statuses, the PayPal IPN tracking IDs, and the links between subscriptions, orders, users, and products | kept |
| the tables `wcs_payment_retries`, `wcs_health_check_candidates`, `wcs_health_check_runs`, and `woocommerce_subscription_downloads` | kept, and swept |

Subscriptions compares the host and path of the staging lock with the
site's URL, and treats a site where they differ as a duplicate. So
every copy, also one at the live site's host, is a duplicate:
Subscriptions shows its duplicate-site notice, a renewal becomes a
manual order with no gateway charge, and no subscription email is
sent. Code on the copy can undo this: the filter
`woocommerce_subscriptions_is_duplicate_site` changes the check, and
the constant `WCS_FORCE_EMAIL` sends the subscription emails again.

#### Stripe

| Data | In the output |
|---|---|
| the payment method IDs of an order or a subscription (`_stripe_source_id`, `_stripe_card_id`, `_wc_stripe_express_checkout_payment_method_id`), and a user's legacy saved one (`<prefix>_stripe_source_id`) | emptied |
| the customer (`_stripe_customer_id`, and a user's `<prefix>_stripe_customer_id`), intent, setup intent, checkout session, mandate, and refund IDs, and the fees, statuses, and flags of a payment | kept |
| `_stripe_multibanco` in order meta, a Multibanco payment's `amount`, `entity`, and `reference` | the `reference`, with which anyone pays the order at an ATM, emptied; the amount and the entity kept, and swept |
| `account_password` in order meta, a customer's password in plain text that older versions stored | the row is removed |
| in `woocommerce_stripe_settings`: `publishable_key`, `secret_key`, `webhook_secret`, and `refresh_token`, and their `test_` forms; `webhook_data` and `test_webhook_data`; and the option `wc_stripe_agentic_commerce_webhook_secret` | emptied (each string of the webhook data, its keys kept), so the copy shows no connected account; the other settings kept, and swept |
| the caches: `wcstripe_cache_*` (the Stripe account, payment methods with their billing details, checkout sessions), `wcstripe_prefetch_*`, and the transients `stripe_customer_*`, `stripe_sources_*`, and `stripe_payment_methods_*` with their timeout rows | removed; Stripe fetches them again |
| the options `wc_stripe_wh_*` (the webhook state), `wc_stripe_oauth_*` and `wc_stripe_test_oauth_*` (the OAuth state), and `woocommerce_stripe_<method>_settings` (a payment method's settings) for each of the 19 methods whose settings Stripe 11.3.0 deletes when it is uninstalled (`affirm`, `afterpay_clearpay`, `alipay`, `bancontact`, `boleto`, `cashapp`, `card`, `eps`, `giropay`, `ideal`, `klarna`, `link`, `multibanco`, `oxxo`, `p24`, `sepa`, `sepa_debit`, `sofort`, `wechat_pay`) | kept, and swept, also with `--strict`. Another option of the same shape, such as `woocommerce_stripe_api_settings` of another Stripe plugin, has no rule: kept, and swept, listed as a key without a rule, and removed with `--strict` |
| the session value `wc_stripe_checkout_session` (the cart's Checkout Session) | its `client_secret`, with which a client finishes the Checkout Session, emptied; the session ID and the rest kept, and swept |
| payment token meta: `fingerprint`, `dob` (Klarna), and `cashtag` (Cash App) | emptied |
| payment token meta: `email` (Link, Amazon Pay) | the new address that the same address gets everywhere in the run |
| the args of the actions `wc_stripe_deferred_webhook` (a whole Stripe event) and `wc_stripe_process_payment_intent_metadata`, in `args` and `extended_args` | at any depth: each `name`, `customer_name`, `verified_name` (a bank payment's or a source owner's verified name), and `payer_name` (a PayPal payment through Stripe) a name (the new display name of the user whom the value's email names, where it is that user's first and last name joined by a space, else a name of its own), each `email`, `receipt_email`, and `customer_email` the run's email, each `phone` the phone rule, each `line1` and `line2` (and, in an event, `address_line1` and `address_line2`) `1 Example Street`, each `payment_method` and `source` emptied, a string, or an object that Stripe expanded, such as a payment intent's `last_payment_error.payment_method` or a charge's `source`, with every string in it, its `id` included, but one that another rule here names, which gets that rule's value, its customer (`cus_`) and charge IDs emptied with it, as these IDs stay at their own places (the intent's `customer`, `last_payment_error.charge`); each `generated_sepa_debit`, `generated_card`, `last4`, and `fingerprint` string emptied, as a legacy card's `address_city` and `address_zip` in an event; in an event, a legacy card's ID (`card_`) outside a source emptied too: a charge's `card.id` in a payment intent's `charges` list and a customer's `default_source`, and a customer's `sources` list emptied whole, as an expanded source is; the same for a customer of the API versions from 2013-07-05 to 2015-02-18, its `default_card` emptied and its `cards` list emptied whole, at any depth, and the `card.id` of a charge of that time at the event's object; each `receipt_url`, `hosted_voucher_url`, and `hosted_instructions_url` (a receipt, voucher, or bank transfer page that opens without the shop's account), Cash App `cashtag`, Boleto `tax_id`, and `iban_last4` (the last 4 digits of an IBAN) emptied; in an event, the event's own `next_action.boleto_display_details.pdf` (a Boleto voucher as a PDF) and `next_action.boleto_display_details.number` (the number that pays the Boleto), `next_action.verify_with_microdeposits.hosted_verification_url` (the page that verifies a bank account by microdeposits), and `next_action.redirect_to_url.url` (a redirect URL that carries the payment intent's client secret) emptied too, as `next_action.use_stripe_sdk.three_d_secure_2_source` (a 3-D Secure 2 source ID, `src_`) and the values that open or pay the payment without the shop's account: `next_action.use_stripe_sdk.stripe_js` (a card's 3-D Secure page), `next_action.alipay_handle_redirect.url` (Alipay's redirect), `next_action.cashapp_handle_redirect_or_display_qr_code.mobile_auth_url` and its `qr_code.image_url_png` and `qr_code.image_url_svg` (Cash App), `next_action.wechat_pay_display_qr_code` `data`, `image_url_png`, `image_url_svg`, and `image_data_url` (WeChat Pay's QR code), `next_action.alipay_handle_redirect.native_url` and `native_data` (Alipay's app values), Swish's mobile authorization URL (`next_action.swish_handle_redirect_or_display_qr_code.mobile_auth_url`), the QR code `data`, `image_url_png`, and `image_url_svg` of Swish (`next_action.swish_handle_redirect_or_display_qr_code.qr_code`), PayNow, PromptPay, and Pix (`next_action.paynow_display_qr_code`, `promptpay_display_qr_code`, `pix_display_qr_code`), and UPI's `image_url_png` and `image_url_svg` (`next_action.upi_handle_redirect_or_display_qr_code.qr_code`), WeChat Pay's app values (`next_action.wechat_pay_redirect_to_ios_app.native_url`, and `app_id`, `nonce_str`, `package`, `partner_id`, `prepay_id`, `sign`, and `timestamp` of `next_action.wechat_pay_redirect_to_android_app`), the voucher numbers of Konbini (`next_action.konbini_display_details.stores.*.confirmation_number` and `payment_code`, every store), Multibanco (`next_action.multibanco_display_details.reference`), and OXXO (`next_action.oxxo_display_details.number`), and a bank transfer's `reference` (`next_action.display_bank_transfer_instructions.reference`, the code that matches the transfer to the payment); in an event, every string of a bank transfer's `financial_addresses`, the bank account that the customer sends the money to, emptied, as Stripe gives each customer an account of their own, but a `line1` or `line2` in it, which gets `1 Example Street`; in an event, the city and postcode of a billing or shipping address that holds its country beside it (`billing_details.address` and `shipping.address` of the event's object and of each charge of an older payment intent) by the address rules, and those of the event's other address places (a customer's address, a checkout session's customer and shipping details, a source's owner) emptied; the rest kept, and swept. The MD5 in `args` of args that sit in `extended_args` becomes a hash drawn from the run key |

#### PayPal Payments

| Data | In the output |
|---|---|
| the payer's, contact, and billing emails of an order or a subscription (`_ppcp_paypal_payer_email`, `_ppcp_paypal_contact_email`, `_ppcp_paypal_billing_email`), and the email of a saved PayPal account in payment token meta | the new address that the same address gets everywhere in the run |
| the contact and billing phones (`_ppcp_paypal_contact_phone`, `_ppcp_paypal_billing_phone`) | the phone rule, as in an address |
| the card's last digits (`_ppcp_paypal_card_last_digits`, `card_last_digits` inside `_ppcp_paypal_fraud_result`, and `_ppcp_card_last4` in payment token meta) | emptied; the fraud result's AVS, CVV, and response codes and card brand kept, and swept |
| the 3-D Secure and free-trial nonces (`_ppcp_card_3ds_resume`, `_ppcp_free_trial_vault_nonce`), the free trial's setup token, and the OXXO payer-action URL | emptied |
| the PayPal subscription ID (`ppcp_subscription`), and PayPal Express Checkout's billing agreement ID (`_ppec_billing_agreement_id`) and the vault token converted from it (`_ppec_ba_converted_to_vault_v3`) | emptied |
| the PayPal order, refund, and tracking IDs, Express Checkout's transaction data, and a user's PayPal customer IDs (`_ppcp_target_customer_id`, `ppcp_customer_id`, `ppcp_guest_customer_id`) | kept |
| `woocommerce-ppcp-data-common`, and the older `woocommerce-ppcp-settings`: `client_id` and `client_secret`, and in the older option also their `_production` and `_sandbox` forms (the 2.x copies of the connection for each environment) | emptied, so the copy shows no connected account; `merchant_email`, and in the older option `merchant_email_production` and `merchant_email_sandbox`, the run's email; the merchant IDs and the other settings kept, and swept |
| `ppcp_oauth_connection_details` and `ppcp_agentic_registration_token`, and `secret_key_v2` and `secret_key_v3` of `woocommerce_ppcp-recaptcha_settings` | emptied; the reCAPTCHA site keys, which are public, kept |
| `woocommerce_ppec_paypal_settings` of PayPal Express Checkout: `api_username`, `api_password`, `api_signature`, `api_certificate`, and `api_subject`, and their `sandbox_api_` forms | emptied; the other settings kept, and swept |
| the transients of the bearer token, the client credentials, ID token, and vault client token caches, the return URL of a PayPal order (`ppcp_ru_*`), and the cart of a PayPal order (`ppcp_cart_by_order_*`), with their timeout rows | removed; PayPal Payments fetches them again |
| the session value `ppcp` (`woocommerce_sessions`): the PayPal order, a serialized PHP object, and the posted checkout form | the payer's given name and surname as the names of an address, email, and phone by their rules, street lines `1 Example Street`, city and postcode by the address rules with the country beside them, the birth date, a PHP `DateTime`, the date `1970-01-01 00:00:00.000000` with its time zone kept, so PHP still reads the session, and the tax ID emptied; the shipping of each purchase unit by the payer's rules: its `name` (the recipient's full name) a name, its email and phone by their rules, its street lines `1 Example Street`, and its city and postcode by the address rules with its country and state kept beside them; each string of the payment source's `properties` (PayPal's raw account data: a name, an email, a phone, an address, the account ID) emptied, its keys and objects kept; the checkout form's billing and shipping fields by the rules of an order's address, its `account_username` the new login that the same string gets in the run, which is the users row's new login where the typed name is that user's `user_login` (WordPress stores `sanitize_user()` of the typed name, so a name that it changed, such as one whose accent it removed, gets a different new login), its `account_password` (a password in plain text) and nonces (`woocommerce-process-checkout-nonce`, `woocommerce-pay-nonce`) emptied, its `order_comments` filler of the same length, the card holder's name (`ppcp-credit-card-gateway-card-name`) a name, and the card, bank, and driver's license fields that another payment form posts emptied: the card number, expiry, and CVC of WooCommerce's card form (`<gateway ID>-card-number`, `-card-expiry`, and `-card-cvc`), the card number, expiry, and security code of a SkyVerge (GoDaddy) framework gateway's form (`wc-<gateway ID>-account-number`, `-expiry` or `-exp-month` and `-exp-year`, and `-csc`), the account and routing numbers of an eCheck form (`-account-number` and `-routing-number`), and the driver's license number, its state, and the check number of a SkyVerge framework gateway's eCheck form (`wc-<gateway ID>-drivers-license-number`, `-drivers-license-state`, and `-check-number`), while a card, bank, or license field under any other name is only swept; the class names and the rest kept, and swept |

#### Memberships

| Data | In the output |
|---|---|
| the renewal login token (`_renewal_login_token`), which logs the member in through the renew link | emptied |
| a membership's status, its lock (`post_password`, `um_` and a random ID), and its links to the member and plan (the post's author and parent) | kept |
| a membership's dates (`_start_date`, `_end_date`, `_cancelled_date`, `_paused_date`, `_free_trial_end_date`), paused intervals, `_locked`, and links to its order, product, subscription, group, and previous owners (`_order_id`, `_product_id`, `_subscription_id`, `_has_installment_plan`, `_group_id`, `_previous_owners`), and a note's `notified` | no rule, as other plugins write the same keys on their own posts: kept, and swept, which leaves a date or an ID as it is, and listed as keys without a rule; with `--strict`, removed |
| a membership note (comment type `user_membership_note`) that WooCommerce writes itself, author `WooCommerce` | its author, agent, and body kept, and swept; its email by the core comment rule. A transfer note keeps the two usernames it quotes |
| a membership note that staff write | the core comment rules (see [comments and commentmeta](#comments-and-commentmeta)): the body becomes filler and the agent is emptied |
| the profile field values in user meta, `_wc_memberships_profile_field_<slug>` | no rule, as the slugs are the site's own: kept, and swept with the name hints of the slug, so a `date_of_birth` or `home_address` field is emptied and a `full_name` field gets a name, and listed as keys without a rule; with `--strict`, removed; a project config can rule a site's own field |
| the profile field values in order item meta, `_wc_memberships_member_profile_fields`, and in the session's `member_profile_fields` | kept, and swept, so a select or checkbox value still matches its options |
| the content rules and the profile field definitions (`wc_memberships_rules`, `wc_memberships_profile_fields`), and the memberships an order granted (`_wc_memberships_access_granted`) | kept |
| the Memberships settings of products and posts (`_wc_memberships_*` in postmeta) | no rule: kept, and swept, and listed as keys without a rule; with `--strict`, removed |

#### Bookings

| Data | In the output |
|---|---|
| bookings (`wc_booking` posts), person types, and resources: the dates (`_booking_start`, `_booking_end`), the shopper's time zone (`_local_timezone`), the cost, persons, and cancel date, and the links to the order, line item, customer, product, resource, and Google Calendar event | kept, as an order's dates are |
| a booking's attendance (`_booking_attendance_status`, 3.x), and a bookable product's settings (`_wc_booking_*`) | no rule: kept, and swept, and listed as keys without a rule; with `--strict`, removed |
| `wc_booking_relationships`, and the availability rules of `wc_bookings_availability` but their title | kept |
| an availability rule's title, the summary of an event imported from Google Calendar | ASCII filler words of the original's length in bytes |
| `wc_bookings_availabilitymeta` | kept, and swept |
| `client_id`, `client_secret`, and `calendar_id` of the Google Calendar settings (`wc_bookings_google_calendar_wooconnect_settings`, and the older `wc_bookings_google_calendar_settings`) | emptied, so the copy shows no connected calendar |
| the refresh token (`wc_bookings_gcalendar_refresh_token`), the stored encryption key and salt (`BOOKINGS_ENCRYPTION_KEY`, `BOOKINGS_ENCRYPTION_SALT`), and the access and sync token transients with their timeout rows | removed; Bookings asks for a new connection |
| the recipients of the new booking and cancelled booking admin emails | as the recipients of WooCommerce's own emails |

A booking holds no name, email, or phone of its own: Bookings reads
them from the order or the user, which have their rules.

#### The risk that stays with the extensions

These stay as they are, on purpose or because no rule can find them,
and can still point to a person together with other records:

- The gateway customer, intent, charge, order, and refund IDs, and the
  PayPal customer IDs: someone with the shop's Stripe or PayPal
  account opens the payer's record with one. A Stripe customer or
  charge ID inside an expanded payment method or source is emptied
  with it; the same IDs stay at their own places. The subscription,
  membership, and booking dates and the booking's time zone: they can
  match a bank statement or a calendar. The report says so.
- Stripe: a city or postcode at a place of a Stripe event that no rule
  names, such as an invoice's `customer_address`, is not redrawn: the
  sweep reads it, and empties it by its name hint (`city`,
  `postal_code`, or the `address` above it; see
  [Name hints](#name-hints)), so a field there under a
  name without a hint stays. A legacy card's `address_country` and
  `address_state` are swept the same way. The `id` of an event whose
  own object is a payment method or a source (such as
  `payment_method.attached`) has no rule, as no rule tells it from the
  ID of a charge or an intent: kept, and swept. Of a `next_action`,
  only the values named above are emptied: another one, such as the
  QR code of a wallet that Stripe adds later, has no rule: kept, and
  swept. A bank transfer's amount, currency, and kind (such as
  `eu_bank_transfer`) stay without its `reference` and its
  `financial_addresses`. A Multibanco payment's
  `entity` and amount stay without its `reference`. The site's own
  checkout fields that express checkout copies into order meta have no
  rule: kept, and swept. An option of another Stripe plugin, such as
  `woocommerce_stripe_api_settings`, has no rule: kept, and swept, and
  listed as a key without a rule; with `--strict`, removed.
- PayPal Payments: in the session's `ppcp` value, the payer, the
  shipping of each purchase unit, the payment source's properties, and
  the checkout form have rules. The payee of a purchase unit is swept:
  its email is replaced. The checkout form's fields that no rule names
  (such as a field that the site or another plugin adds) are kept and
  swept; the card, bank, and driver's license fields that another
  payment form posts are emptied by their names (`*-card-number`,
  `*-expiry`, `*-exp-month`, `*-exp-year`, `*-card-cvc`, `*-csc`,
  `*-account-number`, `*-routing-number`, `*-drivers-license-number`,
  `*-drivers-license-state`, `*-check-number`: WooCommerce's card and
  eCheck forms and a SkyVerge framework gateway's card and eCheck
  forms), but a card, bank, or license field under any other name is
  only swept.
  The other session keys of PayPal Payments (`ppcp_guest_customer_id`,
  `ppcp_fraudnet_session_id`, `ppcp_guest_payment_for_free_trial`) are
  kept and swept, and those whose names hold `token`
  (`ppcp_card_payment_token_for_free_trial`,
  `ppcp_setup_token_bindings`) are emptied by the sweep. The older
  `woocommerce-ppcp-settings` has rules only for its client IDs,
  secrets, and merchant emails, with and without their `_production`
  and `_sandbox` suffixes. The options `ppcp-webhook`,
  `ppcp-last-webhook`, `ppcp-webhook-simulation`, and
  `woocommerce_ppec_payer_id_*` are kept and swept. Order notes that
  quote a card's brand and last 4 digits follow the rules of order
  notes: a note that WooCommerce writes keeps them.
- Memberships: the profile field values beyond what the sweep finds
  (in user meta, with the name hints of their slugs),
  and the usernames that a transfer note by WooCommerce quotes.
- Memberships and Bookings were written from older public code
  (1.26.11 and 2.2.0): a key that a later version added and the sources
  do not name, such as the 3.x Bookings keys of the analytics customer
  ID, the attendance values, and the team members' contact details, is
  kept and swept, and the report lists it as a key without a rule.
- Files outside the dump: the Memberships profile field uploads and
  CSV exports under `uploads/` are not in a SQL dump, and the tool does
  not read them.

### What a run changes with the form plugins

Five more packs rule the data of five form plugins, each in its own
file with a comment that says why for each rule. They load after the
packs of the WooCommerce extensions, add their rules to the core
tables (postmeta, posts, options, and sitemeta), and rule the tables of
their own. As the other packs, a pack reads no plugin list, an empty or
NULL value stays as it is, a value that a rule keeps is still swept,
and a table, key, or field that no rule names is swept, or removed or
emptied with `--strict`.

Each pack was written from one version of its plugin and the sources
below. A later version may store data under keys that the pack does
not know: those are kept and swept, and the report lists them as keys
without a rule (see [The report](#the-report)).

| Pack | File | Written for | Read from |
|---|---|---|---|
| Gravity Forms | [`packs/gravity-forms.yaml`](packs/gravity-forms.yaml) | Gravity Forms 3.2.3.1, with its Stripe, PayPal Checkout, Mailchimp, Signature, reCAPTCHA, and Web API add-ons | its code in the GPL mirror `pronamic/gravityforms`, tag 3.2.3.1, and the add-ons' code in GPL mirrors of 2024 |
| WPForms | [`packs/wpforms.yaml`](packs/wpforms.yaml) | WPForms Lite 2.0.5.3 and WPForms Pro | the wordpress.org zip of Lite 2.0.5.3, and a third-party copy of Pro 2.0.3, as the current Pro is not public |
| Contact Form 7 | [`packs/contact-form-7.yaml`](packs/contact-form-7.yaml) | Contact Form 7 6.2.6 and Flamingo 2.7.0 | their released zips |
| Fluent Forms | [`packs/fluent-forms.yaml`](packs/fluent-forms.yaml) | Fluent Forms 7.0.1 and Fluent Forms Pro | the wordpress.org zip of 7.0.1, and a copy of Pro 6.2.4 |
| Ninja Forms | [`packs/ninja-forms.yaml`](packs/ninja-forms.yaml) | Ninja Forms 3.16.3, without its paid add-ons | the wordpress.org zip of 3.16.3 |

The packs use rules that a project config can use too (see
[docs/packs.md](docs/packs.md#form-plugins-forms)): the `forms` block,
which gives each entry value the rule of its field's type and links a
payment to its entry with `payment`; `file-url` for an upload;
`emails-in-text` for a text with addresses in it; `name-and-email` for
Flamingo's `Name <address>` lines; `name-or-email` for a WPForms
payment's title; and `email-slug` for a Flamingo contact's slug.

#### Entry values

A form plugin stores each entry value under a field ID or a field name
that the site's admin chose, such as `1.3`, `_field_7`, or `names`, so
no rule of a column or key name reaches it. Each pack names where its
plugin keeps its form definitions, which give each field its type, and
each entry value takes the rule of its field's type: Gravity Forms'
`display_meta`, Fluent Forms' `form_fields`, Ninja Forms' `nf3_fields`
(and a repeater's `fields` setting), and the form tags of each Contact
Form 7 form (`_form`), whose names type the fields of Flamingo's
messages on the same site, a `text` tag by its `autocomplete:` option
(`autocomplete:name` is a name). A WPForms entry needs no definition:
each field of the entry carries its own type. The run reads
the definitions first, also those that a dump writes after their
entries (see [The first pass and the names](#the-first-pass-and-the-names)).

| A field of the kind | In the output |
|---|---|
| a name: first, middle, last, or whole | a name in the style and language of the run; where the entry's submitter is a logged-in user and the name equals the user's original account name (`first_name` and `last_name` in usermeta), the user's new name, as in an order, so one person stays one person in the copy; a name given for someone else gets a name of its own |
| an email | the new address that the same address gets everywhere in the run |
| a phone | the number that the sweep gives the same number, as in an address |
| an address | its country and state kept; its street lines `1 Example Street`, its city `Example City`, and its postcode drawn again, still valid for its country when it was (a country's English name, as Gravity Forms stores it, such as `United Kingdom`, or any two letters, read as a country code; a postcode that its country's pattern does not take, or of a code with no pattern, keeps its shape, and one whose pattern allows no other value stays as it is); with no country in the entry, or a name that the run does not know, each digit of the postcode drawn again and its letters kept. While a postcode waits for its country, as in Gravity Forms and Ninja Forms, which keep each part in a row of its own, the run holds the entry's output, at most 64 MiB. The joined address that WPForms keeps beside the parts becomes filler |
| free text: a single line, a paragraph, rich text, a hidden field, an input mask, a post title or content, and the cells of a list or a repeater of such fields | ASCII filler words of the original's length in bytes |
| a website | an address under `https://example.com` |
| a file or image upload (Gravity Forms' URL and its `{path, url, file_name}` row, WPForms' `file`, `file_original`, and `file_user_name`, Fluent Forms' `ff-<md5>-ff-<name>`), and Gravity Forms' signature file | its scheme, host, and folders kept, its file name a new one of 16 lower-case letters and digits, the same for the same original name everywhere in the run, and its extension kept when it is a known file type, such as `.pdf` or `.jpg`, else dropped; a query or fragment after it dropped. The file is not in the dump, so the link opens nothing on the copy either way |
| a choice, number, rating, consent, product, quantity, date, or time | kept, and swept |
| a Gravity Forms value that is no choice of its choice field: a `radio`, `select`, `multiselect`, or `checkbox` field, or a `product`, `option`, `shipping`, or `quantity` field whose `inputType` is `select`, `radio`, or `checkbox`, or that has choices and no `inputType`. One example is the answer that a visitor typed in the Other choice of a radio field, whether the field's Other choice is on or not. The choices come only from the form's current definition (`display_meta` of `gf_form_meta`, not `gf_form_revisions`), so in an older entry the stored value of a choice that was later renamed or removed is no choice either, and neither is any value of a list that a plugin fills at page load, such as a list of people: a field of these types that has no choices in the form has no value that is one. In a `product`, `option`, or `shipping` field, a choice with a price after it (`value\|10.5`) is a choice: the price is a plain number, with no currency symbol and no thousands separator, and is not compared with the choice's price. A multiselect value whose choices are joined by commas is kept only when all of it is made of choices. In a dump whose charset is neither UTF-8 nor latin1, a value with a non-ASCII character that is not written as JSON matches no choice | the whole value ASCII filler words of the original's length in bytes, also a value that reads as JSON or serialized data; but in a multiselect's JSON list that holds strings only, only the strings that are no choice |
| a Contact Form 7 `checkbox`, `radio`, or `select` value that is no choice of its tag, such as the choice with the text that a visitor typed in a `free_text` tag. The choices are the quoted values of the tags of that name in the site's current forms (`_form`), also beside a `data:` option, each the part after its first `\|`, if it has one, so the stored value of a choice that was later renamed or removed is no choice either, and neither is any value of a `data:` list that a plugin fills at page load, such as a list of countries or of people. Where the tags of one name have two types or two `autocomplete:` options, a choice of one of them is kept when each of them is a `checkbox`, `radio`, or `select` tag; any other value of that name has no known type (below) | the whole value ASCII filler words of the original's length in bytes, also a value that reads as JSON; but in a serialized list of strings, as Flamingo stores these values, only the strings that are no choice. A serialized value that cannot be read is emptied, and counted as unreadable |
| a password, a card field (the masked number, the cardholder's name, the expiry, and WPForms' whole card block; Gravity Forms' card type is kept), a captcha response, a Ninja Forms signature (a typed name or a drawn image), and WPForms' protection hash of a file | emptied |
| a value of a type that the pack does not map, such as an add-on's field or Gravity Forms' `multi_choice` and `image_choice` (their choices too), of a field deleted from its form, or of a form with no definition in the dump | ASCII filler words of the original's length in bytes; the report counts these values |

Inside a serialized or JSON entry value, such as a Gravity Forms list,
a WPForms entry's `fields`, or a Fluent Forms `response`, each string
takes the rule of its field, and the value keeps its structure, but a
value of a choice field that is no choice of it becomes filler whole, as
the table says. The plugin's own keys beside the fields have rules of
their own, such as the Stripe payer fields of Fluent Forms; the rest is
swept.

Each IP of an entry, a draft, or a view gets an address as in the
comments, each browser string is emptied, and the page URLs and
referrers are kept, and swept. User, form, post, entry, and payment
IDs, statuses, and dates are kept. A note that staff write on an entry
becomes filler, and its author's name, where the note holds one, a
name, as with an order note; a note that the plugin or an add-on
writes keeps its text, and is swept.

The form settings keep their merge tags: in a notification, the
recipients, copies, sender, and reply-to addresses are lists in which
each literal address gets the run's email and each merge tag
(`{admin_email}`, `[your-email]`, `{inputs.email}`, `{field:email}`,
`{field_id="3"}`) and field ID stays; the sender's name becomes a name,
a merge tag there such as `{site_name}` too. A text that a site admin
types, such as a confirmation message or a Contact Form 7 mail's
`Name <address>` sender and headers, keeps every byte but its email
addresses, which get the run's email, and is swept. The subject and the
message of a notification are kept, and swept.

Logs and queued tasks that copy a whole submission as text keep their
rows and IDs with their text emptied: no rule can read a `print_r`
dump or a base64 payload, and an emptied queued email cannot reach its
real recipient from the copy.

#### Gravity Forms

| Data | In the output |
|---|---|
| `gf_entry_meta`: a row per field (`5`) or input (`1.3`), and a row per uploaded file, keyed by 128 hex digits | by the field's type, as above |
| the key of a row per uploaded file, the SHA-512 of the file's URL | the SHA-512 of the file's new URL, so that Gravity Forms still finds the file's row and no kept key confirms a guessed file name |
| `gf_entry`: `ip` and `user_agent` | an address as in the comments, and emptied |
| `gf_entry`: `source_url`, the page URL | kept, and swept |
| `gf_entry`: the form, post, and user IDs, statuses, dates, and the payment amount, status, method, and transaction ID | kept |
| `gf_entry_notes` | a note of the type `user` (by staff) filler, and its `user_name` a name; a note by Gravity Forms or an add-on kept, and swept |
| `gf_draft_submissions` (Save and Continue) | the resume token `uuid`, the table's primary key, which opens the draft, a new token of the same 32 hex digits, one per draft (the hash rule); the page URL (`source_url`), which holds the token of a resumed draft (`?gf_token=`), without its query and fragment (the `file-url` rule: a URL that ends in `/` kept, a last path part a new name); `email` and `ip` by their kinds; the `submission` JSON by its fields' types (`submitted_values` by input ID, a multi-input field's inputs inside its field ID), its `partial_entry` IP by the IP rule, its browser string emptied, and its page URL as `source_url` is; the original file names of its uploads (`uploaded_filename`) new names |
| `submission_data` and `order_data` in entry meta (the Stripe and PayPal Checkout add-ons) | the payer's names, email, phone, and address by their kinds; the card's number, expiry, security code, and name emptied; the PayPal order, payer, and capture IDs kept, and swept |
| `userregistration_password` in entry meta, a plain-text password | emptied |
| `feed_<id>_status` in entry meta | each run's message and data emptied; its time, status, and code kept |
| the Stripe customer, checkout session, intent, and subscription IDs in entry meta, and the payment tables `gf_addon_payment_transaction` and `gf_addon_payment_callback` | kept |
| `display_meta` of `gf_form_meta`, the form's fields | kept byte for byte, not swept |
| `notifications` and `confirmations` of `gf_form_meta` | the addresses of `to`, `toEmail`, `cc`, `bcc`, `from`, `replyTo`, and each routing rule's `email` replaced, their merge tags kept; `fromName` a name; a confirmation message's email addresses replaced; the rest kept, and swept |
| `gf_form_revisions`, `gf_addon_feed` (the add-ons' feeds and field mappings) | kept, and swept |
| `gf_rest_api_keys` | the key's hash, the secret, and the nonces emptied, so no client can sign a request to the copy; the user, description, and last seven characters of the key kept |
| options: the license key (`rg_gforms_key`, also in sitemeta, and the setup wizard's copy), `gf_site_secret`, the reCAPTCHA private key, and the secrets of the reCAPTCHA, Web API, Stripe, Mailchimp, and PayPal Checkout add-ons | emptied; the site keys, public and publishable keys, account IDs, and modes kept, and swept. An add-on's settings that Gravity Forms encrypts (with `GF_ENCRYPTION_KEY`) cannot be read: emptied whole, and counted as unreadable |

Every email address that the run replaces gets a new address at
`example.com`. Since version 2.9.15, Gravity Forms refuses a form
submission whose Email field holds an address with `@example.com` or
`@domain.com`, in upper or lower case. It shows the error "The email
address entered is invalid." and does not save the entry. No setting
turns this check off, and the form preview page does not run it. So on
the copy, a user whose new email fills a Gravity Forms Email field, or
who types it there, cannot send the form. The PHP filter `gform_email_field_rejectable_values` changes
the list of refused values. To turn the check off on the copy only,
add a must-use plugin there: a PHP file in `wp-content/mu-plugins/`
with these two lines.

```php
<?php
add_filter( 'gform_email_field_rejectable_values', '__return_empty_array' );
```

The filter also has a form variant,
`gform_email_field_rejectable_values_<form ID>`, and a field variant,
`gform_email_field_rejectable_values_<form ID>_<field ID>`.

#### WPForms

WPForms Lite keeps no entry on the site: it sends each entry,
encrypted, to its Lite Connect service, and keeps the payments and
their meta. WPForms Pro keeps each entry.

| Data | In the output |
|---|---|
| `wpforms_entries`: `fields`, a JSON object whose field objects carry their `type` | by each field's type, as above |
| `wpforms_entries`: `ip_address` | an address as in the comments |
| `wpforms_entries`: `user_agent`, and `user_uuid`, the visitor's cookie ID | emptied |
| `wpforms_entry_fields`, a row per field | by the type of the field of its ID in the entries of its form, which the dump writes first; a field that two entries of the form type differently has no known type, filler |
| `wpforms_entry_meta` | a staff note (type `note`) filler; every other row, such as the plugin's log of the entry, kept, and swept |
| `wpforms_payments.title`, the payer's name or email | a name, or the run's email where it holds an `@`; the name follows the submitter of the payment's entry, which the run links to the payment by its `entry_id` |
| `wpforms_payment_meta` | the customer's and payer's names (following the payment's entry, as above) and emails, the PayPal email, and the Venmo user name (a login) by their kinds; the card's name, last 4 digits, and expiry emptied; `fields`, the whole entry when no entry row exists (always with Lite), as an entry; IP, browser string, and cookie ID as in an entry; the PayPal account and order IDs kept |
| the gateway's transaction, customer, and subscription IDs, amounts, statuses, and dates of a payment | kept |
| `wpforms_logs.message`, and `wpforms_tasks_meta.data` (a queued task's base64 JSON, such as an entry email) | emptied |
| `wpforms_protected_files`: `file`, the protected upload's file name | a new file name, the one its entry's file gets |
| `wpforms_protected_files.hash` and `wpforms_file_restrictions.password` | emptied |
| a form's post (`wpforms` and `wpforms-template`): the notifications' `email`, `carboncopy`, `sender_address`, and `replyto` | the literal addresses replaced, merge tags kept; `sender_name` a name; each literal address in a notification's `subject` and `message` and in a confirmation's `message` (and in the `notification_subject` and `confirmation_message` of a form before WPForms 1.4.3) replaced, the rest of that text kept and swept; the legacy notification of a form before 1.4.3 (`settings.notification_email`, `notification_fromaddress`, `notification_replyto`) as the notifications' addresses, its `notification_fromname` a name; the PayPal Standard receiver `payments.paypal_standard.email` replaced; each key at any depth that WPForms' own debug output redacts (`password`, `form_locker_password`, `protection_password`, `protection_password_confirm`, `secret`, `client_secret`, `api_key`, `apikey`, `access_token`, `refresh_token`, `private_key`, `tgm-updater-key`) emptied whole; every other byte kept, not swept: a definition (a field's defaults and placeholders, a provider's field map, another add-on's settings) |
| options: the license key and its hash, the WPForms Connect keys, the crypto key, the captcha, Stripe, and Square secrets and the geolocation keys of `wpforms_settings`, the tokens and secrets of the Stripe, Square, and PayPal connections and of the marketing providers, and Lite Connect's site key, nonce, and token | emptied; the site and publishable keys, account IDs, and modes kept, and swept |
| `email-summaries-recipients` and `email-summaries-from-email` in `wpforms_settings` | the run's email |

#### Contact Form 7 and Flamingo

Contact Form 7 stores no submission. Flamingo stores each submission
as a message (a `flamingo_inbound` post) and each sender as a contact
(a `flamingo_contact` post).

| Data | In the output |
|---|---|
| a contact form's `_form`, its form tags | kept byte for byte, not swept; another post's `_form` (another plugin's key) has no rule |
| a contact form's `_mail` and `_mail_2` (the autoresponder), and the copy of every property in its `post_content` | the literal addresses of `recipient` replaced, merge tags kept; the `sender` (`[_site_title] <address>`) and the `Cc:`, `Bcc:`, and `Reply-To:` headers keep every byte but their addresses; the subject and body kept, and swept |
| the `wpcf7` option | the reCAPTCHA and Turnstile secrets, the Brevo API key, the Stripe secret key, and the Constant Contact client and tokens emptied; the site keys and the publishable key kept, and swept |
| a message's `_field_<name>`, and the values by name in its `_fields`, which an older Flamingo kept | by the type of the form tag of that name, as above; a name that no form tag of the site has (a deleted tag) filler, counted as of no known type; another post's `_field_` key (another plugin's) has no rule; a `_field_` key of a post whose type the run does not know (with no row of the post in the dump) is read as a message's, so another plugin's key there becomes filler, counted |
| a message's `_from_name`, `_from_email`, and `_from` (`Name <address>`) | a name and the run's email; a name that is the account name of the message's author, or of the user whose email `_from` holds, that user's new name |
| a message's `_subject`, `post_title` (its subject), and `post_content` (the text of every posted value) | ASCII filler words of the original's length in bytes |
| a message's `post_name`, a slug of its subject | emptied; Flamingo never shows a message's URL |
| a message's `_meta` | the IP by the IP rule, the browser string emptied, the page author's, site admin's, and logged-in user's names, emails, and login by their kinds; the URLs and post ID kept, and swept |
| a message's `_akismet`, Akismet's copy of the request | emptied |
| a contact's `_email`, `_name`, `_props` (first and last name), `post_title` (its email), and `post_content` (its email and name lines) | by their kinds, with the replacements of the same person: where the contact's email is a user's original email, its names that are that user's account name get the user's new names |
| a contact's `post_name`, a slug of its email | made again from the new email, as Flamingo makes it |

#### Fluent Forms

| Data | In the output |
|---|---|
| `fluentform_submissions.response`, a JSON object keyed by field name | by each field's `element`, as above; the Stripe payer's name, email, phone, and billing address (`__stripe_*`, `__checkout_billing_address_details`) by their kinds, the country and state kept; the captcha responses and the payment method ID (`__stripe_payment_method_id`) emptied; the rest of the plugin's own keys kept, and swept |
| `fluentform_entry_details`, a row per field and sub-field | by the field's `element` |
| `fluentform_submissions.ip`, `fluentform_form_analytics.ip` | an address as in the comments |
| `fluentform_draft_submissions` (Pro) | the resume `hash` emptied; `response` as a submission's, the Stripe payer's extras and the payment method ID too, its referrer (`_wp_http_referer`, which can hold the resume link) emptied; `source_url`, which can hold it too, without its query and fragment (as Gravity Forms' drafts); `ip` by the IP rule |
| `fluentform_submission_meta` | a staff note (`_notes`) filler, and its author's name a name; `_entry_uid_hash`, which opens the public entry view and the double opt-in link, emptied; the gateways' IDs kept; every other key kept, and swept |
| `form_fields` of `fluentform_forms`, the form's fields | kept byte for byte, not swept |
| `fluentform_form_meta`: `notifications`, and the admin approval's `notification_emails` | the literal addresses replaced, merge tags kept; `fromName` a name; the subject and message kept, and swept |
| `fluentform_form_meta`: the confirmation messages (`messageToShow`) | their email addresses replaced; the rest kept, and swept |
| `fluentform_form_meta`: a form's own Stripe secret key, the Slack webhook, the webhook feed's URL and headers, and the URL or webhook of every other `*_feed`, such as Zapier's | emptied |
| `fluentform_logs.description`, and `ff_scheduled_actions` `data` and `note` (a queued feed with its values) | emptied |
| `fluentform_transactions` | `payer_name` a name and `payer_email` the run's email, following the user of `user_id`; `billing_address` and `shipping_address`, each one joined text, filler; `card_last_4` emptied; `payment_note`, the gateway's object, with the billing names, email, phone, and address by their kinds and the card's last 4 digits, fingerprint, and expiry and the payment method ID emptied; the charge, intent, and customer IDs, amounts, and statuses kept |
| `fluentform_subscriptions.vendor_response`, a Stripe or PayPal object | the customer's or subscriber's names, email, phone, and addresses by their kinds, the country and state kept; the gateway's customer, subscription, and plan IDs kept |
| `fluentform_order_items` | kept |
| options: the captcha and CleanTalk secrets, the Mailchimp key, the OpenAI settings, the encryption key and the security salt, the Stripe webhook secret, the geolocation token, the gateways' secret keys and tokens (Stripe, and Pro's PayPal, Razorpay, Mollie, Paystack, Square, Paddle, and Authorize.net), the credentials of the integrations' settings, and Pro's license key | emptied; the site and publishable keys, account IDs, and modes kept, and swept; the PayPal email, the email summary's recipients, and the license check's customer name and email by their kinds |

#### Ninja Forms

| Data | In the output |
|---|---|
| a submission's (`nf_sub` post) `_field_<id>` | by the type of field `<id>` in `nf3_fields`, as above; a repeater's cells by their child's type in the repeater's `fields` setting, the structure kept; another post's `_field_<id>` (another plugin's key) has no rule; a `_field_<id>` of a post whose type the run does not know (with no row of the post in the dump) is read as a submission's |
| `nf3_fields` and every field setting in `nf3_field_meta`, the repeaters' `fields` setting included | kept byte for byte, not swept, in both of its key and value pairs |
| the email actions in `nf3_action_meta` (both key pairs, `key` and `value`, `meta_key` and `meta_value`), and their copies in `nf3_chunks` and in the 2.9 upgrade cache `nf3_upgrades` | the literal addresses of `to`, `reply_to`, `from_address`, `cc`, and `bcc` replaced, merge tags kept; `from_name` a name; the rest kept, and swept. A chunk that holds part of a JSON value, not a whole one, cannot be read: emptied, and counted as unreadable |
| a submission held for a payment (`_wp_session_<id>` in options) | emptied |
| `ninja_forms_settings` | the reCAPTCHA, hCaptcha, and Turnstile secrets and every add-on's license (`<add-on>_license`) emptied; the rest kept, and swept |
| `nf_paypal_connect.credential`, the PayPal signing secret | emptied |
| a submission's PayPal order and transaction IDs, totals, sequence number, and form | kept, and swept |
| `nf3_forms`, `nf3_form_meta`, and `nf3_actions` | no rule: kept and swept, and listed as tables without a rule; with `--strict`, their rows are removed |

#### The risk that stays with the form plugins

These stay as they are, on purpose or because no rule can find them,
and can still point to a person together with other records:

- The form definitions keep every byte, not swept: a default value or
  a text that a site admin typed into a form, such as Gravity Forms'
  `defaultValue`, a Contact Form 7 tag's default in `_form`, a Ninja
  Forms field's `default` or any other field setting, a WPForms
  field's default values outside its notifications, a label, or an
  HTML block, stays as it is,
  a name or an address in it too.
- Choices, numbers, consents, and dates stay, beyond what the sweep
  finds: a date of birth in a date field, or a choice that names a
  person, stays (a value of a Gravity Forms choice field or of a Contact
  Form 7 `checkbox`, `radio`, or `select` tag that is no choice of its
  field becomes filler, also the value of a renamed choice or of a list
  that a plugin fills at page load; so does each value of a Gravity
  Forms `multi_choice` or `image_choice` field, whose types the pack
  does not map). So do the gateway IDs of the
  forms' payments
  (Gravity Forms' transaction and Stripe IDs, WPForms' transaction,
  customer, and subscription IDs, Fluent Forms' charge, intent,
  customer, and subscription IDs, Ninja Forms' PayPal IDs), and the
  entry and payment dates: with the site's gateway account, an ID
  opens the payer's record. The report has no line on these for the
  form packs.
- Three places in a Gravity Forms entry keep text that can be typed, or
  a value that is no choice of its field, beyond what the sweep finds:
  - Gravity Forms copies the value of a product, option, or shipping
    field into the entry's `gform_product_info_*` and `submission_data`
    rows. The copy stays, also where the field's own value is no choice
    and becomes filler.
  - The text that a visitor typed in a product field whose price the
    visitor enters stays.
  - The prefix and the suffix of a name field stay. The suffix is a text
    that the visitor types, and so is a prefix without choices.
- The text that the packs keep and sweep: a notification's subject and
  message, a confirmation message, a note by the plugin, the page URLs
  and their query strings, WPForms' entry meta and a protected file's
  access rules, Gravity Forms' add-on feeds, Fluent Forms'
  `chat_gpt_response_*` meta, and the Ninja Forms tables without a
  rule: a name or a street there stays.
- A notification's sender name keeps its merge tags, read as each
  plugin reads its own: a Gravity Forms field tag with any label
  without an `@` and Gravity Forms' own modifiers (`{Phone: Mobile:3}`,
  `{Email:2:value}`) or a date tag with a PHP date format
  (`{date_created:format:d M Y}`), a Fluent Forms date
  (`{date.m/d/Y}`), a Ninja Forms `{field:key}`, a WPForms
  `{field_id="3"}`. A single word in braces, such as `{Ann}`, has the
  shape of a merge tag in all four plugins that have one, so a sender
  name typed as one word in braces stays as it is, and so does braced
  text that fits a plugin's tag with any label, such as `{Ann:
  Lee:3}`. A name in square brackets, or braced words with a space
  that fit no tag (`{Ann Lee}`, `{date.Ann Lee}`, `{X:1:Ann Lee}`),
  gets a name; so does a Gravity Forms field tag whose label holds a
  space and whose modifier Gravity Forms itself does not read (an
  add-on's), which then breaks. Braced text with an `@` is never read
  as a tag, so it gets a name too: a Gravity Forms field tag whose
  label holds an `@` (`{Email @ work:2}`) breaks the same way.
- Flamingo's meta keys have plain names (`_subject`, `_from`,
  `_from_name`, `_from_email`, `_meta`, `_akismet`, `_email`, `_name`,
  `_props`): the pack rules them on every post, so another plugin's key
  of the same name takes the same rule, and its `_meta` or `_props`
  that is not serialized is emptied and counted as unreadable.
- A `_field_` key of a post whose type the run does not know is read
  as a Flamingo message's or a Ninja Forms submission's, so that no
  entry value stays: in a FILE that holds no `wp_posts` row of the
  post, or a `USE` between the tables. Another plugin's `_field_` key
  of such a post becomes filler too, and is counted as of no known
  type. Give the whole dump to keep it. A post whose `wp_posts` row is
  in the FILE is known, as the first pass reads every row: another
  plugin's `_field_` key of a post of another type keeps no form rule.
- Paid add-ons whose code was not read: Ninja Forms' Stripe,
  Mailchimp, and File Uploads; WPForms' Form Abandonment, User
  Journey, Signature, Geolocation, and provider add-ons; and the
  Gravity Forms add-ons not named above. Their tables and keys are kept
  and swept, and their entry values, of a type that no pack maps, such
  as a Ninja Forms `file_upload`, become filler, counted. A WPForms
  add-on's settings inside a form's JSON are part of the form
  definition, so they are kept byte for byte and not swept, also with
  `--strict`: only the PayPal Standard receiver address and the keys
  that WPForms' own debug output redacts (`form_locker_password`,
  `password`, `secret`, `api_key`, `access_token`, and the like, at any
  depth) have rules; any other add-on key that holds a name, an
  address, or a secret stays as it is.
- WPForms Pro was written from a copy of 2.0.3: a key of a later
  version is kept and swept. The WPForms pack is tested on generated
  dumps only, not by an import into a site with WPForms.
- The legacy tables of Gravity Forms before 2.3 (`rg_lead`,
  `rg_lead_detail`, and the other `rg_*` tables), which an old site may
  keep: no rule, kept and swept.
- The forms of page builders, such as Elementor, Divi, Oxygen, and
  Bricks: no pack, kept and swept.
- Files outside the dump: the uploads, the signature images, and the
  WPForms Lite entries kept on the Lite Connect service are not in a
  SQL dump, and the tool does not read them.

### The site domain

The site's domain stays everywhere: in `siteurl` and `home`, in each
`guid`, in the links inside content and settings, and in the domains of
a network (blogs, site, signups, `source_domain`). A domain usually
names the business, not a person; if it names a person, that stays in
the copy. The sweep keeps the domain in links too, but it replaces each
email address at the site's domain, such as a staff mailbox, and a site
address written as a public IP address, such as `http://8.8.8.8/`.
To run the copy on a local address, change the domain after
the import with WP-CLI, which also fixes serialized values:

```sh
wp search-replace <old-url> <new-url>
```

On a network, add `--network`.

An entry of the always list of a project config that is a word of the
domain, such as a brand, is replaced in the domain too, so the copy
gets a domain that does not exist (see
[The project config](#the-project-config)). `wp search-replace` stays
the way to move the copy to another domain.

### Logging in after an import

No password of the dump works in the output: every `user_pass` of a
users table that the rules cover holds one fixed value that matches no
password, and with `--prefix`, the sweep empties the `user_pass` of a
users table of another prefix, which matches no password either. This
holds while the built-in users rules apply. A project config that
takes the users table whole drops them: with `action: keep`, its logins,
emails, and password hashes stay as they are, so the old passwords
work in the copy, and with `action: sweep`, or a suffix such as
`wp_users`, the sweep reads them in place of the rules (see
[docs/packs.md](docs/packs.md#taking-a-built-in-table-whole)).
After the import, find a user's ID and its new login, then set a
password for it with WP-CLI:

```sh
wp user list --fields=ID,user_login,user_email,roles
wp user update <ID> --user_pass=<new>
```

Then log in to wp-admin with that user's new login or email and the new
password. With the built-in users rules, neither the output nor the
report holds a working login password.

### The first pass and the names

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
[What the sweep finds](#what-the-sweep-finds)), so a user's login,
display name, or URL in a plugin table that the dump holds before its
users table, as mysqldump writes `wp_actionscheduler_logs` before
`wp_users`, is found too. A pipe or stdin cannot be read twice, so the
tool refuses them (see [anonymize](#anonymize)).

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
[What a run changes with the form plugins](#what-a-run-changes-with-the-form-plugins)).
These take some bytes per form field and per entry or post with a
user, not per row of entry values.

### What a run stops on

A run stops with exit 1 when the input holds:

- a statement cut short, or a quote, a quoted name, or a comment that
  is never closed;
- `UPDATE`, `DELETE`, `INSERT ... SELECT`, `INSERT ... SET`,
  `LOAD DATA`, a `CREATE TABLE` that a query fills (a query that
  starts with `SELECT`, `TABLE`, `VALUES`, or `WITH`, also in
  parentheses or in the place of the column list), MariaDB's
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
- an `INSERT` into a table of a shop's tax or shipping rules
  (`woocommerce_tax_rates`, `woocommerce_tax_rate_locations`,
  `woocommerce_shipping_zone_locations`) whose column list leaves out a
  column that the rules read, such as `tax_rate_id`: its rows could not
  be linked to their rate or zone; the error names the table and the
  column;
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
  `SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ '...';`). Inside a
  `CREATE TABLE`, only the partition rule of mysqldump passes:
  `/*!50100 PARTITION BY ... */` or `/*!50500 PARTITION BY ... */`
  after the column list, as the only conditional comment of the
  statement, with only spaces and plain comments between it and the
  delimiter. So a dump of MySQL 8.0 or 8.4 made with `--all-databases`
  stops at a system table, and a dump stops at a table with an
  invisible column or index, a column with an `SRID`, a `CHECK` that is
  `NOT ENFORCED`, or `PARTITION BY KEY ALGORITHM=1`;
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
- rows of a table named like a core table or a WooCommerce table (a
  name that ends in `users`, `posts`, `options`, `site`, `wc_orders`,
  or the name of another table of the core or WooCommerce rules) whose
  columns are unknown:
  no column list, and no `CREATE TABLE` before them, or an
  `ALTER TABLE` that adds, drops, renames, moves, or changes a column
  (every `MODIFY` and `CHANGE`), an `ALTER TABLE IF EXISTS`, a
  `DROP TABLE`, or a `USE`, since; or a `CREATE TABLE IF NOT EXISTS`
  of a table that the dump did not drop first, or a second
  `CREATE TABLE` of a table, which the server may not use. With
  `--prefix`, this holds for such a table of any prefix;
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
  than 64 MiB; with `--prefix`, a row of an options or sitemeta table
  of another prefix whose values before its key column take more than
  64 MiB, since the run holds the row until its key tells what happens
  to its value (only a column order that puts the value before
  the key, in the `INSERT` column list or the `CREATE TABLE`, does
  that); or an `INSERT` whose bytes outside its rows, before a
  row that stays, take more than 64 MiB. So a posts row whose values
  before its `post_type`, such as a long `post_content`, take more
  than 64 MiB stops the run: the run holds each posts row until its
  `post_type` tells whether it is a privacy request;
- a column that declares too few characters for its replacement, such
  as a `user_url` shorter than `https://example.com`, or an IP column
  shorter than 9 characters, the shortest replacement address.

A dump cut exactly between two statements is not detected: it reads as
a complete dump that ends early.

A table partitioned by a text column that the run changes may not
import. The run keeps the partition rule byte for byte, but for the
always list (below), so a changed value may fit no partition of a
`LIST COLUMNS` or `RANGE COLUMNS` rule. The server then refuses the
row, or, with `INSERT IGNORE`, leaves it out with no error. A value that
the rule names, such as the `IT` of `VALUES IN ('IT')`, stays in the
output, also when it is personal data: check the partition rules before
you share the output.

The always list of a [project config](#the-project-config) also changes
its words in the strings of a partition rule. The partitions of a
`RANGE COLUMNS` rule may then be out of order, and the server refuses
the `CREATE TABLE`.

`REPLACE INTO`, `INSERT IGNORE`, and an `ON DUPLICATE KEY UPDATE`
clause of `col = VALUES(col)` items only are read like an `INSERT`.

The error goes to stderr. It names the input and, for a statement, its
line and kind; an error of an output also names the output. It holds no
value from the dump:

```text
wanonymizer: dump.sql:1: UPDATE: a statement of a kind that the run does not read
wanonymizer: dump.sql: cannot open the input: no such file or directory
wanonymizer: /dev/stdin: cannot open the input: not a regular file; save the dump to a file first
wanonymizer: dump.sql: out/out.sql: cannot create the output: no such file or directory
wanonymizer: dump.sql: stdout: cannot write the output: broken pipe
```

A failed run never leaves output that looks complete. With `-o`, it
leaves no file, and with `--report`, no report file. On stdout, while
stdout is still writable, the output ends with these lines, so an
import of it fails. SIGINT, SIGTERM, and SIGHUP end a run the same
way; while a write to stdout is blocked (a
pipe that its reader does not read), the run removes its files and
exits 1 within about a second, and stdout cannot take these lines:

```sql
-- wanonymizer: the run failed; this dump is incomplete
wanonymizer: run failed, dump incomplete;
```

The last line ends in the dump's current delimiter. So
`wanonymizer anonymize dump.sql | mysql db` fails at that line, also
without `set -o pipefail`.

### The sweep

The rules above name the tables, columns, and keys of WordPress core.
Every other value, and every value that a rule keeps, goes through the
sweep:

- the rows of each table without a rule, such as a plugin's or a
  theme's table, or, with `--prefix`, a core table of another prefix:
  the rows are kept, and each value is swept with its column's name;
  but an options or sitemeta table of another prefix, such as
  `wp_options` with `--prefix wp_2_`, first loses the rows and values
  that the built-in rules and the config's rules remove or empty (see
  `--prefix` in [anonymize](#anonymize)), and each other value of its keys
  is swept with its key's name, or with no name when a built-in rule names the
  key;
- the rows of each key without a rule in each table of keys (usermeta,
  commentmeta, options, postmeta, termmeta, sitemeta, and blogmeta):
  the rows are kept, and each value is swept with its key's name;
- each column of a core table that the pack does not name, such as a
  plugin's column in a users table or in posts: swept with its name;
- each value that a rule keeps, such as post content, titles, and
  excerpts, widgets, theme settings, the arguments of scheduled events,
  kept options and meta, and the `meta` of signups: swept with no name
  and with no known user, so only the detectors of emails, IP
  addresses, phone numbers, and tokens apply to it, while the fields
  inside a kept serialized or JSON value take their own names and the
  [name hints](#name-hints) that those names hold.

Sweeping replaces what a detector recognises and keeps every other
byte: nothing is removed because the sweep does not recognise it. Only
string values are swept: numbers, hex and bit literals, NULL, and a
whole date, datetime, or time value pass as they are, but for a name
hint, which comes first: a date under a secret or an address hint,
such as a birth date under `birth_date`, is emptied. Each replacement
fits the length that its column declares in the dump's `CREATE TABLE`:
it is cut to fit, as in the users tables, or emptied where no form of
it fits. A value of a column that the dump does not name, such as a row
of an `INSERT` without a column list and without a `CREATE TABLE`
before it, is swept with no name and no length. With `--strict`, the
rows and columns that no rule names are removed or emptied instead,
and only the values that a rule keeps are swept. A project config can
change this per table (`action: keep`, `sweep`, or `empty`), and its
never list keeps the values that it names where the sweep would
replace them (see [The project config](#the-project-config)).

A column that a `PRIMARY KEY` or a `UNIQUE` key of its `CREATE TABLE`
holds, also as a part of a key of several columns, must keep its
values distinct, or the import fails. There a value that the sweep
would empty, a secret or an address part under a name hint, a value
that is all token, or one whose replacement does not fit, gets a
distinct filler (16 lowercase letters and digits from the run key,
cut to the column's length) instead of an empty value, and a phone
number or an IP address whose replacement another value of such a
column already got is drawn again, an IPv4 address inside
`240.0.0.0/4`. An address that the sweep keeps in such a column, one
of `240.0.0.0/4` or of the documentation ranges, counts as taken: no
later replacement takes it, so a run on an output keeps its addresses
distinct. One exception: a kept address that an earlier replacement
in the column already holds is drawn again inside `240.0.0.0/4` and
counted, so the column stays unique. The sweep's filler is drawn per
original and cut to the column's length, and a value that finds no
free one in 64 draws keeps the last, so in a short column, such as a
`char(1)` with its 32 fillers, two originals can still share one, and
the import then fails.

With `--strict`, each non-empty string, hex, or bit value of such a
column that no rule names gets a filler of its own instead of an empty
value: 16 lowercase letters and digits drawn per value from the run key
and a counter, never from the value, and cut to the column's length,
so two equal values get two fillers. It equals no other filler of the
run, swept or strict, and it is counted with the column's emptied
values. Where no such filler can import, the run stops with exit code
1 and an error that names the table and the column, and writes no
report:

- the column's type is not a string type (`char`, `varchar`, a text or
  blob type, `binary`, or `varbinary`): a number type, also with its
  values quoted, `bit`, `date`, `datetime`, `timestamp`, `time`,
  `year`, `enum`, `set`, or any other;
- a key holds a prefix of the column's values only, such as
  ``UNIQUE KEY (`ref`(2))``, where two fillers can share the prefix;
- no free filler fits the column's length in 64 draws, as in a
  `char(1)` column, which has 32 fillers, with more values than that,
  or nearly that many.

A run without `--strict` sweeps such a column instead. The sweep reads
these keys from the `CREATE TABLE` only, not from an `ALTER TABLE ...
ADD UNIQUE` after the rows, as phpMyAdmin writes them.

#### What the sweep finds

A whole value of a known user, and a field that a
[name hint](#name-hints) covers, get their replacement first. In every
other string, the detectors of keys and tokens, emails, IP addresses,
and phone numbers run in this order, and a later one never reads inside
what an earlier one found:

- Keys and tokens, by the 220 fixed-prefix rules of
  [Betterleaks](https://github.com/betterleaks/betterleaks) v1.10.1
  (regular expressions only, MIT License), and one rule of this
  project for Stripe's webhook signing secrets (`whsec_`), such as the
  keys of Stripe (`sk_live_`, `rk_live_`), AWS (`AKIA`), Google Cloud (`AIza`),
  GitHub (`ghp_`), Slack (`xoxb-`), SendGrid (`SG.`), Brevo
  (`xkeysib-`), OpenAI, and Anthropic (`sk-ant-api03-`), JSON Web
  Tokens, and PEM private keys. A token is cut out of its value, and a
  value that is all token becomes empty. Left out of Betterleaks: its
  generic rules for random-looking strings, its rules that find a value
  by the provider's name before it (`stripe_key = ...`) or by a word
  some characters before it with no prefix of its own (a hex digest
  after the word bitly, or a header after the word curl), its rules that
  it does not report on their own, its rules for one file type, and its
  online checks of a key. A name hint covers a key found by its name.
- Emails: an address at any domain becomes the new address that the
  same address gets everywhere in the run, by the email rule and in the
  style of `--style` and the language of `--locale`, compared without
  case for the letters A to Z, so a swept email equals the replacement
  of the same address in the users tables and comments. An address at the site's own domain is
  replaced too. Kept as they are: the addresses at the reserved domains
  of RFC 2606, which the tool's own replacements use: `example.com`,
  `example.net`, `example.org`, and every domain that ends in `.test`,
  `.example`, `.invalid`, or `.localhost`, with their subdomains. The
  name of a high-density image, such as `logo@2x.png`, is no address;
  an address at a domain such as `10x.vc` is one.
- Public IP addresses, IPv4 and IPv6: an IPv4 address of
  `240.0.0.0/4` or an IPv6 one of `2001:db8::/32`, the same for the
  same original, as in the comments (see
  [comments and commentmeta](#comments-and-commentmeta)). Kept as they
  are, so that a plugin's Redis or SMTP host keeps working: loopback
  (`127.0.0.0/8`, `::1`), private (`10.0.0.0/8`, `172.16.0.0/12`,
  `192.168.0.0/16`, `fc00::/7`), link-local (`169.254.0.0/16`,
  `fe80::/10`), multicast, broadcast, and unspecified (`0.0.0.0`, `::`)
  addresses, and the ranges of the replacements themselves, so that a
  run on an output keeps its addresses: `240.0.0.0/4` and the
  documentation ranges `192.0.2.0/24`, `198.51.100.0/24`,
  `203.0.113.0/24` (RFC 5737), and `2001:db8::/32`. A dotted quad
  right after a letter or a digit (`v1.2.3.4`), right after a product
  name and a slash as a browser's user agent writes its version
  (`Chrome/131.0.0.0`; not after a host or a path of a URL, as in
  `https://ipinfo.io/81.2.69.143`), next to more dotted numbers, or in
  a value whose own name holds the word `version` (`db_version`, not
  `conversion_log`; in a list, the list's name) is a version number,
  not an address. A name around the value does not count: an address
  under `client` inside `acme_version_info` is replaced.
- Phone numbers, by the text matcher of libphonenumber (its Go port
  `github.com/nyaruka/phonenumbers/v2` v2.1.0, at the leniency VALID,
  as a copy in `internal/phonenumbers` with three changes for speed
  that find the same numbers, which
  `internal/phonenumbers/UPSTREAM.md` lists),
  in a string with 7 digits or more: a number written with `+` and its
  country code, of any country; a number with `00` and a country code,
  of any country; and a national number of one of these 15 regions:
  the United States (US), Canada (CA), the United Kingdom (GB), Ireland
  (IE), Germany (DE), France (FR), Italy (IT), Spain (ES), the
  Netherlands (NL), Belgium (BE), Switzerland (CH), Austria (AT),
  Australia (AU), Brazil (BR), and India (IN). So that IDs, timestamps,
  dates, prices, and ZIP codes stay, a number must also hold 7 digits
  or more and not sit inside a longer run of letters or digits, also
  not one joined by a `.`, `-`, or `/` (`2026-0123-4567`); and a number
  without `+` must be written as `00`, its country code, and a valid
  number, also as one digit run (`00393471234567`), or hold a separator
  and be grouped as its region writes it, with the area code or mobile
  prefix as a group of its own: `(201) 555-0123` and `0412 345 678`
  are found, `2015550123` and the ZIP+4 code `90210-1234` are not. A number becomes one of the same
  shape: its `+` or `00`, its country code, its spaces, dashes, dots,
  and brackets, and its length stay, and every other digit comes from
  the run key, so equal numbers get equal replacements in a run, also
  when they are written with other separators. The new number is not
  checked against any list: it can be a working number of someone else,
  though it links to no one in the dump.
- Values of known users: in a value that no rule names (a row of a
  table or key without a rule, a column that the pack does not name,
  and the fields inside them), a whole value equal to the login, email,
  display name, or URL of a user of a users table, compared without
  case (`jane doe` is `Jane Doe`), gets the new value that the user got
  for it, cut to its column's length as the users rules cut it: an
  email, a login, or a URL keeps its tag, and an email stays an address
  at `example.com`. A value that a rule keeps is not
  matched, so `siteurl` and `home` stay as they are when the first
  administrator's URL is the site's, as the WordPress installer sets
  it. Every user of the dump is known, as the first pass reads every
  users table (see
  [The first pass and the names](#the-first-pass-and-the-names)). With
  `--prefix`, only the users tables of PREFIX count. A login or a name
  inside longer text is not matched: in `Hi Jane Doe`, it stays.

#### Name hints

The sweep also reads the name of each column, key, or field that no
rule names: a column that the pack does not name, a key without a
rule, and an array key or property inside a swept serialized or JSON
value, one that a rule keeps included, such as a form's JSON in
post_content, a kept option, or the meta of signups. A name that holds one of the hints below, as whole words
anywhere in it (split at underscores, hyphens, dots, spaces, and case
changes, so that billing_phone, billingPhone, secret_key, and
address_line_1 hold a hint, and telephone_id holds no ip), gets that
kind's replacement whatever its value. A name that names a setting
holds no hint. A name names a setting when its last word names one, so
that email_type, geo_ip_enabled, email_base_color, first_name_label,
phone_format, woocommerce_myaccount_edit_address_endpoint,
limit_login_trusted_ip_origins, and prevent_sender_email_override keep
their values. These last words name a setting: type, types, enable,
enabled, disable, disabled, required, visibility, color, colour, label,
placeholder, description, text, template, subject, heading, format,
mode, method, provider, service, style, layout, position, align,
alignment, size, width, height, length, font, family, icon, image,
meter, settings, options, config, endpoint, page, name, id,
notifications, origins, interval, expiry, timeout, field, message, and
after. A name that ends with a hint keeps it, and name also ends a
setting only when the words before it end with no hint, so that
first_name, your_name, and street_name keep their hints and
woocommerce_email_from_name its value. The kind that a name's hints
give it (see below) decides the next rule. A name whose kind is no
secret or address part also names a setting when its last word is
override, force, or only, or when one of these words comes before its
first hint, so that force_from_email, from_email_force,
validation-email, require_name_email, and hide_email_address (an
email kind: the word address in it does not count) keep their values:
allow, default, disable, enable, force, generate, hide, invalid,
prevent, require, show, use, and validation. These words never stop
the hint of a name whose kind is a secret or an address part:
default_password, hide_my_site_password, api_key_override,
secret_key_only, default_address, and hide_address are emptied, and
so are
woocommerce_registration_generate_password and
woocommerce_default_customer_address, which hold a flag and a choice.
Words that come before a field of data, such as send in send_to_email
and notify in limit_login_admin_notify_email, are not on this list, so
those names keep the email hint. A number at the end of a
name is an index, so address_1 ends with address and email_template_2
with template. Where a name holds hints of several kinds, the first
kind below wins, so woocommerce_email_from_address gets an email and
ip_address an IP address.

- Passwords, secrets, tokens, and API, license, and encryption keys,
  emptied: `password`, `passwords`, `passwd`, `pwd`, `pass`, `secret`,
  `secrets`, `token`, `tokens`, `api_key`, `api_keys`, `apikey`,
  `apitoken`, `accesstoken`, `secretkey`, `access_key`, `private_key`,
  `license_key`, `mail_key`, `encryption_key`, `auth_key`.
- Emails, the new address that the same address gets everywhere in the
  run: `email`, `e_mail`.
- Phone numbers, a number of the same shape with other digits, also
  for a phone written as digits only; an email, a token, or an IP
  address in such a field gets the replacement that its detector
  gives: `phone`, `telephone`, `tel`.
- IP addresses, an address of 240.0.0.0/4 or 2001:db8::/32, as in the
  comments; an address already in 240.0.0.0/4 or a documentation
  range stays as it is, as the detector keeps it: `ip`, `ipaddress`,
  `remote_addr`.
- Full names, a name of the style and the locale: `full_name`,
  `fullname`, `your_name`.
- First names: `first_name`, `firstname`, `given_name`.
- Last names: `last_name`, `lastname`, `surname`, `family_name`.
- Address parts and birth dates, emptied: `street`, `address`, `city`,
  `postcode`, `postal_code`, `zipcode`, `zip_code`, `birth_date`,
  `birthdate`, `birthday`, `date_of_birth`.

A hint on a column, key, or field covers every string under it,
unless a nearer name holds a hint of its own: under acme_phone_book,
first_name gets a first name and city is emptied, while a field with
no hint of its own takes the phone hint: its digits get a phone
number, and a value with no digit stays as it is. A nearer name with
no hint of its own, one that names a setting included, keeps the outer
hint: name under billing_address is emptied. A secret hint covers every
string under it, wherever it sits: each string of a serialized or JSON
value under it is emptied, and the value keeps its structure, lists
and nested arrays included. The keys of its serialized arrays and the
property names of its JSON and serialized objects keep their names, as
field names such as live, smtp, and user_tokens do; only the value
detectors run on them, as on every key. A hint empties a secret or an address
part first. Then a value of a known user gets that user's
replacement, and then the other hints apply. An email or IP hint replaces its value also when it is an
address at example.com or 127.0.0.1, which the sweep keeps everywhere
else. A replacement that does not fit its column is emptied.

The word key alone is no hint: the names of meta keys and cache keys
hold names, not secrets. A column or key whose rule keeps its value
gives no hint either, so that a core setting whose name holds a hint
word, such as require_name_email or admin_email_lifespan, keeps its
value; the fields inside such a value still give theirs.

#### Serialized and JSON values

A swept value that WordPress reads as PHP-serialized is read whole:
each string in it is swept with its array key or object property as
its name, and each changed string's `s:` length is written again, in
bytes. A string that holds a serialized or JSON value of its own, as
WordPress writes some values twice, is read again, up to 16 levels
deep, and every length around it is written again. A value whose first
byte other than a space is `{` or `[` and that reads whole as JSON is
swept the same way, each string with its property name, and stays
valid JSON; a value that only looks like JSON is swept as text. Every
byte that the sweep does not change stays as it is.

A plugin can key an array by an email or an IP address, as a log of
failed logins does, or an object that `json_decode()` made and
WordPress serialized. So the string keys of a serialized array and the
property names of a serialized or JSON object go through the detectors
of emails, IP addresses, phone numbers, and tokens too, with no name
hint and no known user, and a changed key's `s:` length is written
again. Integer keys stay integers, and a private or protected
property keeps the class part of its name (`\0Class\0`, `\0*\0`). A
new key that would equal another key of its array or object, or that
PHP would read as an integer key, or a property name of a serialized
object that would be empty, takes a suffix `~2`, `~3`, and so on, so
that the value keeps its elements.

A swept value that starts like a serialized value and cannot be read
whole is emptied, so that nothing inside it leaks; a string inside a
JSON value that does so is emptied alone, and the JSON value keeps its
structure. The report counts each by table and key or column, as for a value that a rule
rewrites (see [Values inside PHP-serialized data](#values-inside-php-serialized-data)).
WordPress reads an empty value as a missing one.

#### What the sweep does not find

The sweep finds only what has a pattern or a known name. These stay as
they are, and the report's not-checked lines name the first three, the
hex and bit literals, and the last one:

- names, street addresses, and other personal data without a pattern
  inside text, such as a post, a comment in plugin data, or a form
  message, unless the whole value equals a known user's value or a
  name hint covers its field;
- the login, display name, or URL of a known user inside longer text;
- values in base64, compressed, or URL-encoded form (`jane%40mail.com`),
  and characters written as `\u` escapes in JSON that the sweep does
  not read as JSON, such as JSON inside a longer text or deeper than 16
  levels (`note: {"to":"jane\u0040mail.com"}`); in a value that reads
  whole as JSON, the escapes are decoded and swept;
- keys and passwords without a provider prefix that the Betterleaks
  rules know, such as the secrets of PayPal or reCAPTCHA, unless a name
  hint covers their field: no rule looks for random-looking strings,
  and hashes and nonces stay too;
- the keys of a serialized array and the property names of a JSON or
  serialized object under a secret hint, such as `live` or
  `user_tokens`: they keep their names, and only the detectors of
  emails, IP addresses, phone numbers, and tokens run on them, while
  every string value under the hint is emptied;
- phone numbers written as digits only, grouped in another way than
  their region writes them, or national numbers of a region outside
  the list above, unless a name hint covers their field;
- a value with no digit under a phone hint, such as a name in
  `billing_phone` or `N/A`: a phone hint replaces only the digits of a
  value, with a number of the same shape, so such a value stays as it
  is, as a flag such as `on` under a `phone` key does;
- the letters outside ASCII at the start of an email's name: in
  `jörg@mail.de`, the address from `rg` on is replaced, and `jö`
  stays;
- email addresses with a domain in letters outside ASCII
  (`jo@müller.de`);
- hex and bit literals (`0x...`, `b'...'`), such as a blob that
  `mysqldump --hex-blob` or phpMyAdmin writes as hex: kept as they are,
  and emptied with `--strict` in a column that no rule names (in a
  `PRIMARY KEY` or `UNIQUE` key, a value gets a filler of its own
  instead, or, in a column not of a string type, such as `bit`, the
  run stops);
- statements without rows, such as table definitions, triggers, and
  views.

#### Speed and memory

The sweep costs time, most of it in the phone matcher, on text with
many digits. The dump generator of this repository writes two mixes:
`phone-dense`, with a plugin table of form entries that each hold a
name, an email, a phone number, a date, and a message, dates in every
post, and post revisions that repeat their post; and
`phone-dense-no-plugin`, the same without the plugin table. On one
16-core machine, a generated dump of 1 GiB of each mix ran at these
speeds, each the median of 3 runs with a FILE and `-o`, before the
phone sweep got faster (commit `f9d5840`) and after (all cores, a cache
of phone matches, and a faster copy of the matcher):

| Mix | Before | After |
| --- | --- | --- |
| `phone-dense` | 5.16 MiB/s | 42.92 MiB/s |
| `phone-dense-no-plugin` | 12.23 MiB/s | 40.99 MiB/s |

Your speed depends on your data and your machine. The run finds the
values to sweep on all cores, and its output is the same, byte for
byte, on any number of them. There is no flag for the number of cores:
the `GOMAXPROCS` environment variable limits them, as in
`GOMAXPROCS=4 wanonymizer anonymize -o out.sql dump.sql`, and in a
Linux container, Go follows the container's CPU limit. Reading the
dump, the rules, and writing the output still run on one core, in the
dump's order. So the speed-up is smallest where few values hold
digits, as in `phone-dense-no-plugin`, where the phone matcher took a
smaller part of the time to begin with: 3.4 times as fast there,
against 8.3 times on `phone-dense`.

To measure your machine, generate a dump in a clone of this repository
and run on it:

```sh
go run ./scripts/gendump -size 1GiB -mix phone-dense -seed 1 -o dump.sql
time wanonymizer anonymize -o out.sql dump.sql
```

There, `sh scripts/speed-floor.sh <base ref>` compares two builds: it
builds `<base ref>`, a commit, branch, or tag, and the working tree,
runs each 3 times in turn on a generated dump of 1 GiB, and prints
both medians in MiB/s and their ratio. It takes about 15 minutes on a
16-core machine, and writes a git worktree of `<base ref>`, the 1 GiB
dump, and the output, about 2 GiB in all, in a folder under
`.specstral/.local/tmp/` that it removes when it ends. It exits 1
when the working tree is less than 4 times as fast, the floor that
these speed-ups had to meet on `phone-dense`.
`WANONYMIZER_SPEED_FLOOR_MIX=phone-dense-no-plugin` picks the other
mix.

The run streams the dump, so its memory does not grow with the dump's
size, but with two things: the users (see
[The first pass and the names](#the-first-pass-and-the-names)), and each
distinct email address that the sweep replaces, about 600 B to 800 B
each, which the run keeps so that equal addresses get equal
replacements and no two get the same one. So a dump with a million
distinct emails in plugin data needs about 0.6 GB to 0.8 GB more. In a
shop, it also grows with what the first pass reads: the rows of the
tax and shipping rules, the customer of each order, and each user's
original first and last name, login, and email; and with each distinct
hash that the `hash` rule draws again, such as a rate-limit key or a
long action's args, about 40 bytes each, so that equal hashes get equal
replacements and no two get the same one. With the form packs, it
grows with the form definitions, by form and field, not by entry; with
each choice of the Gravity Forms and Contact Form 7 choice fields, about
140 bytes each, as the run compares the entries with them; and with
about 25 to 75 bytes for each entry with a user (a Ninja Forms
submission or a Flamingo message with an author among them, never
another post), each WPForms payment, and each Ninja Forms submission,
Flamingo message and contact, and contact form, whose post type it
keeps: a million Gravity Forms entries with a user need about 70 MB
more, so a dump with more than about three million such entries can
pass the 256 MB that the tests hold a run to. While an order's, a user's, or a form entry's
postcode waits for its country, the run holds the output of that
order, user, or entry, at most 64 MiB.
Beyond these, it holds a few batches of the dump of about 256 KiB
each, read ahead for the cores, and a cache of the phone matches of the
texts it has seen, so that a post's revisions or a repeated form
entry cost a look-up instead of a run of the phone matcher. The cache
is bounded at 64 MiB. The memory tests run dumps larger than 256 MiB
on 1 core and on 16 or more, a shop of 1,000,000 orders among them,
and the heap of each run stays under 256 MiB at its peak.

### The project config

A site with plugins or tables of its own covers them with a few lines
of project config, without waiting for a new release. The config is
two files:

- `wanonymizer.yaml`, which you commit: the rules of your plugins'
  tables, columns, and keys, in the format of the built-in packs; a
  change to a built-in rule, or a built-in table taken whole, which the
  report names; and a choice per table to keep its rows as they are,
  sweep them, or empty the table;
- `wanonymizer.local.yaml`, beside it, which you never commit: the
  always list, words and phrases to replace wherever they stand, such
  as a client's brand, and the never list, values that the sweep must
  leave as they are, such as the shop's support address.

```sh
wanonymizer anonymize dump.sql -o out.sql --config wanonymizer.yaml
```

The local file can hold personal data. Keep it out of git with this
line in your `.gitignore`:

```text
*.local.yaml
```

That line covers a config named `*.yaml`. For a config named `*.yml`,
the line is `*.local.yml`; for one with no extension, such as
`wanonymizer`, it is the local file's exact name, `wanonymizer.local`.
The report of each run names the local file that it read, so you can
check that git ignores it.

The report names the config files that it read, the tables with a
whole-table choice, and the built-in rules and tables that the config
replaced, and counts the always and never hits; it never prints a word of the
lists. [Packs and the project config](docs/packs.md) documents every
key of both files and of the pack format, with examples.

### The report

At the end of a successful run, the text report goes to stderr. A
failed run prints only its error. The report lists:

- with `--config`, first, the config files read, the built-in rules
  and tables that the config replaced, and the occurrences of the always list
  replaced and the values that the never list kept, and, after the
  tables, a line per table with a whole-table choice (see
  [Packs and the project config](docs/packs.md#what-the-report-shows));
- each users table, with its row count and its replaced, emptied, kept,
  and swept columns (the columns that no rule names; with `--strict`,
  they are listed as emptied);
- each ruled table, a table of a pack or of the project config whose
  rows have no key, such as posts, comments, or a plugin's table that
  the config rules, the same way; a column is listed by every rule that
  can change it, so `post_title` and `post_content`, which privacy
  requests replace and empty, are listed as replaced and emptied (a
  column that a `when` block of the config rules is listed by the
  weakest of its rules instead); a table with the whole-table choice
  `keep` is listed as a ruled table whose every column is kept;
- under a users table, a ruled table, or a table of keys, a line per
  swept column, the columns that no rule names and those whose rule
  keeps their values, with the rows swept (those whose value is a
  string that is not empty, as the sweep reads strings only) and the
  values that each detector changed; with
  `--strict`, a line per column whose values it emptied, with the
  values emptied;
- each table of keys, such as usermeta or options, with its rows: kept,
  rewritten (the key's rule replaced or emptied the value, also when it
  was empty or NULL), removed by a rule, swept without a rule, and
  removed without a rule (with `--strict`); its columns that no rule
  names, swept or, with `--strict`, emptied; the values that each
  detector changed in the whole table; and the keys without a rule
  (see below), each with its rows and, without `--strict`, the values
  that each detector changed in them;
- each table without a rule, with the rows removed (without
  `--strict`, none, but for the rows that a built-in rule or a config
  rule removes, with `--prefix`, from an options or sitemeta table of
  another prefix), and, without `--strict`, the rows swept and the
  values that each detector changed (a value that such a rule changes in
  such a table of another prefix counts as a name hint); a table whose
  whole-table choice is `sweep` and that no rule names is listed the
  same way, with its rows swept also with `--strict`;
- the values emptied because they could not be read, by table and key
  or column (see
  [Values inside PHP-serialized data](#values-inside-php-serialized-data)
  and [Serialized and JSON values](#serialized-and-json-values));
- in a run that met a WooCommerce address with a postcode or a city,
  the addresses whose postcode or city a tax or shipping rule kept,
  each stored copy of an address counted once (an order's address in
  HPOS and in its legacy post meta counts twice) (see
  [What a run changes in a WooCommerce shop](#what-a-run-changes-in-a-woocommerce-shop));
- in a run that met an entry value of a form pack, the entry values
  filled with no known field type (a field deleted from its form, a form with no
  definition in the dump, or a type that the pack does not map); each
  value counts once, and each string inside a serialized or JSON entry
  value once (see
  [What a run changes with the form plugins](#what-a-run-changes-with-the-form-plugins));
- the lines on what the run did not check: first, the packs whose
  tables have rules, by name, core first and WooCommerce last ("Only
  the tables of the core, Subscriptions, Stripe, PayPal Payments,
  Memberships, Bookings, Gravity Forms, WPForms, Contact Form 7, Fluent
  Forms, Ninja Forms, and WooCommerce packs have rules: every other
  table, the tables of other plugins and themes included, is a table
  without a rule."), with "and of the project config" after them in a
  run with `--config`; among the others, what the sweep
  does not find; with `--strict`, what it removed and emptied without a
  sweep; that the domain was kept, with the `wp search-replace`
  command, or, when the always list of the project config changed
  `siteurl` or `home`, that the domain changed; in a run that met a
  shop's orders, that order dates, totals,
  and transaction IDs were kept and can match a payment record; in a
  run that met a row that a pack of a WooCommerce extension rules, that
  gateway customer, intent, charge, order, and refund IDs and
  subscription, membership, and booking dates were kept (see
  [What a run changes with the WooCommerce extensions](#what-a-run-changes-with-the-woocommerce-extensions));
  and, last, how to set a password with `wp user update`.

The detectors are email, phone, IP, token, known user, and name hint.
A value counts once per detector that changed it, however many times
that detector changed it. A value that a name hint changed counts under
each detector that finds something in it, and as a name hint only when
none does.

For example:

```text
wanonymizer <version> report, realistic style
users table wp_users: 3 rows
  replaced: user_login, user_pass, user_nicename, user_email, user_url, display_name
  emptied: user_activation_key
  kept: ID, user_registered, user_status
  swept: acme_note
  swept column acme_note: 3 rows; values changed: 0 email, 1 phone, 0 IP, 0 token, 0 known user, 0 name hint
ruled table wp_posts: 21 rows
  replaced: post_title, post_password
  emptied: post_content
  kept: ID, post_author, post_date, ...
  swept: none
  swept column post_date: 21 rows; values changed: 0 email, 0 phone, 0 IP, 0 token, 0 known user, 0 name hint
  swept column post_content: 18 rows; values changed: 1 email, 1 phone, 1 IP, 0 token, 0 known user, 0 name hint
  swept column post_title: 19 rows; values changed: 1 email, 0 phone, 0 IP, 0 token, 0 known user, 0 name hint
  ...
table of keys wp_options: 165 rows: 132 kept, 5 rewritten, 23 removed by a rule, 5 swept without a rule, 0 removed without a rule
  whole table: values changed: 2 email, 1 phone, 0 IP, 0 token, 0 known user, 3 name hint
  keys without a rule, rows kept and swept:
    acme_form_entries: 4 rows; values changed: 1 email, 1 phone, 0 IP, 0 token, 0 known user, 2 name hint
    acme_smtp_settings: 1 row; values changed: 1 email, 0 phone, 0 IP, 0 token, 0 known user, 1 name hint
table without a rule wp_acme_leads: 0 rows removed
swept table wp_acme_leads: 2 rows; values changed: 4 email, 3 phone, 2 IP, 0 token, 0 known user, 8 name hint
unreadable values emptied in wp_acme_leads, column fields: 1 value
unreadable values emptied in wp_postmeta, key _wp_attachment_metadata: 3 values
addresses whose postcode or city a tax or shipping rule kept: 2
not checked by this run:
  - ...
```

A run that met an entry value of a form pack prints a line such as
this one before `not checked by this run:`, with no reason when the
count is 0:

```text
form entry values filled with no known field type: 4; their field was deleted from its form, its form has no definition in the dump, or the form pack does not map its type.
```

With `--strict`, the same run reports
`emptied column acme_note (--strict): 3 values` under `wp_users`,
`5 removed without a rule` in `wp_options`, with its keys under
`keys without a rule, rows removed:`, and
`table without a rule wp_acme_leads: 2 rows removed`, with no swept
table.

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
it is. Each IPv4 address of 4 groups of digits split by `.` shows as
`*` whatever its digit count: `llar_blocked_10.0.0.1` shows as
`llar_blocked_*`. A run of 8 or more letters and digits between `_`,
`-`, or `.` shows as `*` when it holds a digit, or when it is not
camelCase, that is, when one of its capitals does not start a word of
one capital and 2 or more lowercase letters. So a gateway ID does not
show: `_stripe_cus_NffrFeUfNVHib` shows as `_stripe_cus_*`, and
`_stripe_pi_3MtwBwLkdIwHu7ix` as `_stripe_pi_*`. A camelCase or
lowercase run stays: `acme_lastLoginDate` and `acme_WooCommerce_notice`
show as they are, and `acme_getHTTPResponse` shows as `acme_*`. A
short ID of a gateway can still look like a camelCase word, and then
shows. A name with any other character, such as an `@`,
is only counted, among the other keys. The text report names the 50
keys with the most rows in each table, and says how many more there
are; the JSON report names them all. An unreadable value under a key
that the report does not name is counted under
`(a key that the report does not name)`.

With `--report FILE`, the JSON report holds the facts of the text
report but four, under the keys below. It has no key for whether the
run had `--strict` (the run's `not_checked` lines show it; rows removed
from a table without a rule do not, since with `--prefix` an options or
sitemeta table of another prefix loses the rows that a built-in rule or
a config rule removes also without `--strict`), none for how many values `--strict` emptied in each column
(a column that it emptied is listed under `emptied`, and those of a
table of keys in a `not_checked` line), none for the rows of a
table of keys swept without a rule in all (`keys_without_rule` and
`other_keys_without_rule` give them per key), and none for the rows
that the whole-table choice `empty` removed (`table_actions` names the
table and its choice). The keys:

- `format` (1), `version`, `style`;
- `users_tables` and `ruled_tables`, each with `name`, `rows`,
  `replaced`, `emptied`, `kept`, and `swept`;
- `key_tables`, each with `name`, `rows`, `rows_kept`,
  `rows_rewritten`, `rows_removed_by_rule`,
  `rows_removed_without_rule`, `keys_without_rule` (each with `name`,
  `rows`, and `values_changed`), `other_keys_without_rule` (with
  `keys`, `rows`, and `values_changed`), and `values_changed`, for the
  whole table;
- `unreadable_values`, each with `table`, `key`, `column`, and
  `values`, where `key` is empty for a column and `column` for a key;
  a column that the dump does not name, as in an `INSERT` without a
  column list and no `CREATE TABLE` before it, is named by its place
  in the row, such as `(value 2)`;
- `tables_without_rule`, each with `name` and `rows_removed`, which,
  with `--prefix`, also without `--strict`, counts the rows that a
  built-in rule or a config rule removed from an options or sitemeta
  table of another prefix;
- `swept_tables`, each with `name`, `rows`, and `values_changed`
  (with `--strict`, only the tables whose whole-table choice is
  `sweep`; a run with one also keeps the `not_checked` line on the hex
  and bit literals that the sweep does not read); with `--prefix`, the
  `name_hint` of an options or sitemeta table of another prefix also
  counts the values that a built-in rule or a config rule changed there;
- `swept_columns`, each with `table`, `column`, `rows`, and
  `values_changed`: the columns that no rule names and those whose rule
  keeps their values;
- `not_checked`: the lines on what the run did not check;
- `addresses_kept_by_rule`: the address count of the text report,
  only in a run that met a WooCommerce address with a postcode or a
  city;
- `form_values_without_type`: the form count of the text report, only
  in a run that met an entry value of a form pack;
- `config_files`, `table_actions` (each with `name` and `action`),
  `config_overrides` (each with `suffix` and `what`), `always_replaced`,
  and `never_kept`: the facts of the project config, only in a run with
  `--config`.

Each `values_changed` holds the values changed per detector: `email`,
`phone`, `ip`, `token`, `known_user`, and `name_hint`. With
`--strict`, a column whose values it emptied is listed under
`emptied`. A key added to the JSON report does not change its
`format`.

Neither report holds a value from the dump: only table names, column
names, the key names above, the paths of the config files and the
names of the rules that the config replaced, and counts. Neither takes
a word of the always or never list from the local file, but a name of
the dump can hold one. In a table, key, or column name, and in the
name of a replaced rule, each occurrence of an entry of the always or
the never list, in any ASCII case and whole word or not, shows as a
mask of its length: `zentrino_banner` shows as `********_banner`. The
mask is never the entry's filler, which the output's values hold, so a
reader of both cannot map the filler back to its entry. An error that
stops a run and names a table or a column of the dump masks each entry
of either list in that name the same way.

### What it does not cover yet

- Personal data that the sweep does not find (see
  [What the sweep does not find](#what-the-sweep-does-not-find)): in
  post content, titles, and excerpts, in widget text, in the arguments
  of scheduled events (cron), in the theme settings, and in the tables,
  keys, and columns of plugins and themes, names, street addresses, and
  other text without a pattern stay as they are.
- Rules for the data of plugins and themes other than WooCommerce, the
  five extensions that have packs (Subscriptions, Stripe, PayPal
  Payments, Memberships, and Bookings), and the five form plugins that
  have packs (Gravity Forms, WPForms, Contact Form 7 with Flamingo,
  Fluent Forms, and Ninja Forms), other gateways such as
  WooPayments, Square, and Braintree, Teams for Memberships, the paid
  form add-ons that the form packs do not name, and the forms of page
  builders such as Elementor, Divi, Oxygen, and Bricks
  included: their tables, and their
  keys that no rule names, get the sweep only, or are removed with
  `--strict`, unless your project config rules them (see
  [The project config](#the-project-config)).
- Files outside the dump, such as the Memberships profile field uploads
  and CSV exports, and the files and signature images of form entries,
  under `uploads/`: the tool reads a SQL dump only.
- Rules for the JSON fields of plugins other than WooCommerce, its
  Subscriptions and Stripe extensions, and the five form plugins. Name
  hints apply to the JSON and serialized fields inside every swept
  value, a value that a rule keeps included (post content, kept
  options, and the `meta` of signups), so another plugin's merge tag
  under a hinted field name is emptied or replaced. The form packs name
  the fields of their notifications: in a WPForms form, `sender_address`
  keeps `{admin_email}` and each recipient keeps its merge tags, while
  its literal addresses get the run's email; and a Fluent Forms form's
  `form_fields`, a form definition, keeps every byte, so the error text
  in `validation_rules` → `email` → `message` stays as it is; so does
  the rest of a WPForms form's JSON, not swept, a provider's field map
  and an address field's default values included.
- The dates, such as `user_registered`, `post_date`, `comment_date`,
  and the dates of orders, and the order totals: they are kept as they
  are, on purpose (see
  [The risk that stays in a shop](#the-risk-that-stays-in-a-shop)); so
  are the gateway IDs and the subscription, membership, and booking
  dates (see
  [The risk that stays with the extensions](#the-risk-that-stays-with-the-extensions)),
  and the form entries' dates, choices, and gateway IDs (see
  [The risk that stays with the form plugins](#the-risk-that-stays-with-the-form-plugins)).
- Replacing the site domain: the run keeps it on purpose (see
  [The site domain](#the-site-domain)).

Until these are done, check the output yourself before you share it.
What is fit to share with a given recipient remains your decision.

## Install

Each release is published on these channels.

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
  folder: it unpacks `LICENSE`, `LICENSE-betterleaks`, `README.md`,
  `THIRD_PARTY_NOTICES`, and the binary into the folder you unpack it
  in, where `tar` replaces
  files of the same name.
  So unpack it into an empty folder:

  ```sh
  mkdir wanonymizer
  tar -xzf wanonymizer_<version>_<os>_<cpu>.tar.gz -C wanonymizer
  ```

  ```powershell
  Expand-Archive wanonymizer_<version>_windows_<cpu>.zip -DestinationPath wanonymizer
  ```

  Then put `wanonymizer` (or `wanonymizer.exe`) on your `PATH`.

- From source, with Go 1.27.5 or later:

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

You need Go 1.27.5 or later, `make`, and `curl`. On Linux and Windows,
you also need a C compiler (such as gcc) for `go test -race`: the race
detector needs cgo there. macOS needs none. The speed-floor check,
`scripts/speed-floor.sh`, also needs a `time` program on the `PATH`, not
only the shell's keyword: `/usr/bin/time`, which macOS has, or on
Debian and Ubuntu the `time` package.

- `make tools` downloads the pinned versions of golangci-lint,
  GoReleaser, actionlint, and zizmor into `./bin/` (gitignored), each
  checked against its SHA-256 first, and replaces the copies that are
  there. It runs on macOS and Linux. The Makefile uses `./bin/` before
  the tools on your `PATH`.
- `make check` runs every check, fast to slow, and stops at the first
  failure: `gofmt -l` on the `.go` files that `./...` walks,
  `go vet ./...`, `golangci-lint run`, `go mod tidy -diff` (fails when
  `go.mod` or `go.sum` would change), `go test -race ./...` and then,
  without the race detector, the memory tests of a large swept table,
  of the phone-match cache, and of a large table after 50,000 users,
  which skip themselves under it,
  `go build -o /dev/null ./...`, and a dependency check that fails when
  the binary's package graph holds `net`, `net/http`, `crypto/tls`,
  `os/exec`, `database/sql`, the tests' `internal/testutil`, or a
  package of the published `github.com/nyaruka/phonenumbers/v2`, which
  only a test links.
  `go vet`, `golangci-lint`, and the dependency check run once per
  release target (macOS, Linux, and Windows, each on amd64 and arm64),
  with `CGO_ENABLED=0` as the release builds, then once more on your
  system with cgo as `go env` sets it, as `go install` builds: code
  built only for another system is checked, and so is code built only
  with cgo for your system. A file built both only with cgo and only
  for another system is not checked yet.
- The import tests import each golden fixture of
  `cmd/wanonymizer/testdata/` and its default and `--strict` outputs
  into MariaDB 11.8, each into a new database; CI runs them on each
  full check. They skip while `WANONYMIZER_IMPORT_CONTAINER` is unset,
  so `make check` needs no Docker. To run them, start a MariaDB 11.8
  container whose root user has an empty password, wait until it
  accepts connections, and name it in that variable. CI pins the image
  by its digest in `.github/workflows/ci.yml`; the `mariadb:11.8` tag
  below can be a later 11.8 patch release, so use CI's image to run
  what CI runs:

  ```sh
  docker run --detach --name wanonymizer-mariadb \
    --env MARIADB_ALLOW_EMPTY_ROOT_PASSWORD=1 mariadb:11.8
  ready=no
  for _ in $(seq 60); do
    if docker exec wanonymizer-mariadb \
      healthcheck.sh --connect --innodb_initialized; then
      ready=yes; break
    fi
    sleep 2
  done
  if [ "$ready" = yes ]; then
    WANONYMIZER_IMPORT_CONTAINER=wanonymizer-mariadb \
      go test -count=1 -run '^Test(MariaDBImport|StrictKey)' ./cmd/wanonymizer/
  else
    echo "MariaDB was not ready after 2 minutes" >&2
  fi
  docker rm --force wanonymizer-mariadb
  ```

- MySQL 5.7 and 8.0 and MariaDB 10.6 and 10.11 have an import test of
  their own, which you start by hand: CI does not run it. It imports
  the default and `--strict` outputs of each version's dump into a
  server of that version. The dumps are in `cmd/wanonymizer/testdata/`,
  written by its `gen-older-versions.py`. Start a container of the
  version whose root user has an empty password, wait until it accepts
  connections, and name it in the version's variable:
  `WANONYMIZER_IMPORT_MYSQL_5_7`, `WANONYMIZER_IMPORT_MYSQL_8_0`,
  `WANONYMIZER_IMPORT_MARIADB_10_6`, or
  `WANONYMIZER_IMPORT_MARIADB_10_11`. A version whose variable is unset
  is skipped:

  ```sh
  docker run --detach --name older-mysql \
    --env MYSQL_ALLOW_EMPTY_PASSWORD=1 mysql:8.0
  for _ in $(seq 60); do
    docker exec older-mysql \
      mysql -h127.0.0.1 -uroot -e 'SELECT 1' && break
    sleep 2
  done
  WANONYMIZER_IMPORT_MYSQL_8_0=older-mysql \
    go test -count=1 -run '^TestQ012' ./cmd/wanonymizer/
  docker rm --force older-mysql
  ```

  The check connects over TCP (`-h127.0.0.1`), because during its first
  start the image runs a temporary server that answers on the socket
  only. For MariaDB, set `MARIADB_ALLOW_EMPTY_ROOT_PASSWORD=1` and use
  the client `mariadb`.

- `make snapshot` builds the release into `./dist/` (archives,
  packages, checksums, and the cask) and publishes nothing.

## License

[MIT](LICENSE).

The key and token patterns of the sweep, in
`internal/sweep/tokens_gen.go`, are adapted from the rules of
[Betterleaks](https://github.com/betterleaks/betterleaks) v1.10.1,
Copyright (c) 2026 Zachary Rice, under the MIT License. Its notice is
in [`internal/sweep/LICENSE-betterleaks`](internal/sweep/LICENSE-betterleaks),
and each release archive holds it as `LICENSE-betterleaks`.

[`THIRD_PARTY_NOTICES`](THIRD_PARTY_NOTICES) holds the notices of the
code compiled into the binary: Betterleaks; `internal/phonenumbers`, the
copy of the Go module `github.com/nyaruka/phonenumbers/v2` v2.1.0 with
the changes that it carries, and the parts of libphonenumber that it
holds under the Apache License 2.0; the Go modules
`google.golang.org/protobuf` and `go.yaml.in/yaml/v4`, each with its
version; the sources of the name lists of `--locale`, compiled in
`internal/pseudo/names_en.go`, `names_fr.go`, and `names_es.go`: the
SSA and the Census Bureau, INSEE ("Source : Insee"), INE, and
Wikidata, each with its license (see
[Realistic names](#realistic-names)); and the Go standard library.
Each release archive holds
it, and the .deb and .rpm packages install it in
`/usr/share/doc/wanonymizer/`.
