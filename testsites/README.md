# Test sites

A test site is a WordPress site with made-up personal data and secrets in
known places. With it, we can measure a changed copy of a database: how
many of these values are still in the copy, and does WordPress still work
with it?

There is one test site, `core`: WordPress without extra plugins. It is
built three times: on MySQL (`mysql`), on MariaDB (`mariadb`), and on
MariaDB with latin1 tables that hold UTF-8 text (`latin1`). Five tools
export these builds, and the eight exports are in the repository.

The program `cmd/sitecheck` measures. It reads an export of the site and
the changed export that was made from it, and makes two counts:

- **Planted values that stay**: how many of the listed personal values
  and secrets the changed export still holds.
- **Failed checks**: how many checks fail. Most of them look at WordPress
  while it runs on the changed export, because a copy without personal data
  is useless when it is broken. One check finds each change that nobody
  expects.

Both counts must be zero.

`make sites` first runs wanonymizer on each export. Then it gives
`sitecheck` this export and the output of wanonymizer. For now,
wanonymizer changes only values that a rule names. It does not look for
personal data inside texts or in options that it does not know. So some
planted values stay, and each of them has an open mark, which is described
below.

In this file, each path with a folder starts in the main folder of the
repository, and a file name without a folder is in `testsites/core/`. Where
a path starts in another folder, the text says so.

## Commands

Run these commands in the main folder of the repository. They need Docker
with Compose 2.23.1 or newer.

- `make sites` runs wanonymizer on each file in `testsites/core/exports/`,
  and makes both counts for each output. An export is red when wanonymizer
  stops, or when one of the counts is not zero or has no result. The
  command goes on after a red export, and fails at the end. It takes about
  1 minute. `make sites SITE=<folder>` uses another site folder. See [What
  a site folder needs](#what-a-site-folder-needs).
- `make sites-test` runs the tests of `sitecheck` and of wanonymizer, also
  those that need Docker. It leaves out one test with a dump of 1 GB, which
  needs no Docker and is a part of `make check`. It takes about 4 minutes.
- `make sites-build` builds the site again and replaces the exports. It
  takes about 1 minute. See [Build the site again](#build-the-site-again).

GitHub runs `make sites` and `make sites-test` in the check `test sites`.

On a new computer, run `make sites` first. It downloads the Docker images
that `sitecheck` starts. The tests start several copies at the same time,
and each one would try to download them.

These commands need the internet:

- `make sites` and `make sites-build`: only when an image is not on this
  computer yet. The first run also adds a package to the image of WP-CLI,
  the command-line tool of WordPress.
- `make sites-test`: at each run, because two tests ask Docker Hub for an
  image that does not exist, and one test gives the copy a way out to the
  internet. The first run also downloads the images of phpMyAdmin and
  Adminer, which `make sites` does not need.

In all other runs, the WordPress sites have no way out to the internet.

After a change of `scripts/sites.sh`, run `make sites-test`. `make check`
is not enough: `go test` does not see that this script changed, and can
show an old result.

## Read the output

`make sites` prints a report like this for each export:

```text
changed.sql
planted values found in the unchanged export: 240 of 240
planted values that stay: 1
open values that stay: 48
failed checks: 2
stays: user.rose2.url (users.user_url)
open: user.admin.email (users.user_email), until M-005
open mark can be removed: post.draft.phone
failed: harmless values: report.amount (options.option_value) is changed or missing
failed: expected changes: options.option_value (sales_report): different cells: 1, first ID: 132
failed: expected changes: posts.post_content: different cells: 1, first ID: 21
```

This example has only one of its 48 `open:` lines. The first line is the
file name of the changed export. In `make sites`, this is also the name of
the unchanged one. Then come four numbers:

1. **Planted values found in the unchanged export.** Both numbers must be
   the same. If not, a list or the search is wrong, and a zero below would
   mean nothing. So the other three numbers are then `not measured`. They
   are also `not measured` when this one is, for example without Docker.
2. **Planted values that stay.** This is the first count. It has only the
   values without an open mark.
3. **Open values that stay.** No finished part of wanonymizer removes
   these values yet. They do not make a run red.
4. **Failed checks.** This is the second count.

A number that is not known is `not measured`, never 0. When some checks
failed and others have no result, the fourth line gives both numbers, such
as `failed checks: 2, not measured: 3`. A check can be in both: it found a
problem, and it could not look at everything.

The lines after the numbers give the details. They show the name of a
value and one of its places, as `table.column` without the prefix `wp_`,
but never the value itself.

The place does not always say where the value stays. For a common word, it
is a place that still holds the word. For a unique value, it is only the
first place of the list: the search reads the file and does not know in
which table it is. So this place can be clean, and the value stays in
another one. For example, some `open:` lines name the table `users`, which
wanonymizer has already changed. Then look at the other places in the list,
or search the value in the export. Both kinds are described in
[Planted values](#planted-values).

- `stays`: this value must be gone, but the export still holds it.
- `open`: this value stays too, and the named milestone will remove it.
- `open mark can be removed`: this value is gone, so its mark is no longer
  needed.
- `failed`: this check failed, with the reason.
- `not measured`: this count or check has no result, or only a part of
  it, with the reason.

The `open:` lines make the output long. `make sites | grep -v '^open: '`
leaves them out. The exit code is then that of `grep`, so read the line at
the end that starts with `sites:`. It says that both counts are zero, or it
names each red export. After a red run, `make` prints one more line, with
its own error.

### Errors and warnings of wanonymizer

Each run of wanonymizer prints a text on stderr, which the
[main README](../README.md) describes. `make sites` leaves out the lines
that each complete run prints. So in a good run, nothing of this text is
left. Three kinds of lines can still appear, before the report of the
export:

- An error: wanonymizer has stopped. The export is red, and it has no
  report.

  ```text
  wanonymizer: testsites/core/exports/mysql-adminer.sql.gz: line 51: unknown statement
  ```

- The warning about a cut dump, with the file name of the export.

  ```text
  warning: mysql-mysqldump.sql.gz: the dump looks cut, because its last line "-- Dump completed" is missing
  ```

- A value that PHP cannot read, also with the file name of the export.
  wanonymizer has made it empty.

  ```text
  emptied, not readable: mariadb-mariadb-dump.sql.gz: postmeta key _wp_attachment_metadata (1 value)
  ```

After the last two, the report of the export follows, and only the report
decides if the export is red.

### Exit codes

These are the exit codes of `sitecheck`:

- 0: no value without an open mark stays, and no check failed.
- 1: a value without an open mark stays, or a check failed.
- 2: something is not measured. This is also the exit code when another
  check failed. Two more cases have this exit code, and an error text:
  - The call is wrong, or `sitecheck` cannot read a list or an export. Then
    it prints no report.
  - `sitecheck` could not remove its containers. Then the report is
    complete, and its counts are right.

`make sites` ends with an error when one export does not have the exit
code 0, when wanonymizer stops at an export, or when the folder holds no
export.

### Containers that are left

`sitecheck` and `make sites-build` remove their containers at the end, also
after an error or Ctrl-C. They cannot do that when the system kills them,
for example with `kill -9`. The containers of `sitecheck` then keep
running, with both exports in their database. This command lists them:

```sh
docker compose ls --all --filter name=wanonymizer-
```

A name that starts with `wanonymizer-check-` belongs to `sitecheck`, one
with `wanonymizer-core-build-` to the build, and one with
`wanonymizer-import-` to a test of wanonymizer in `make sites-test`. When
no such command runs any more, remove each of them with its data:

```sh
docker compose --project-name <name> down --volumes --rmi local
```

### The checks

- `import`: the database server reads the export without an error, up to
  the end, and stores each value as it is. When a value is too long for its
  column or wrong for it, the server stores only a part of it or another
  value, and gives only a warning. `sitecheck` turns off the commands of
  the database client, such as `\!` for a shell command. An export that
  holds one does not import.
- `structure`: each table has the same columns, keys, engine, and
  character set as before.
- `duplicate users`: no two users have the same login, email, or
  `user_nicename`.
- `start`: the home page opens, and WordPress asks for no database update.
- `pages`: the home page, a post with its comments, the pages, an author
  page, the search, and the feed are complete, and have the expected title
  and no PHP error.
- `links and images`: the links and images of the site on these pages
  open, and the text of each post still has all addresses of the site. An
  image that is named after a person is left out. Why: from `M-005` on,
  wanonymizer changes this name in the dump, but it changes no files, so
  the new name has no file. `sitecheck` knows such an image by a place in
  `planted.json` with the meta key `_wp_attached_file`.
- `login`: the administrator can sign in with a new password that WP-CLI
  has set.
- `admin pages`: seven admin pages open, such as the dashboard and the
  list of the users.
- `rest api`: the REST API returns each published post.
- `writing`: WordPress can create a post, a user, and a comment.
- `readable values`: PHP can read each serialized and each JSON value that
  it could read before. A row can be gone, and a value can be empty when
  `changes.json` names it. In a table without a primary key, nothing tells
  which rows belong together. So such a table is not measured when it still
  has rows.
- `blocks`: each post has the same blocks in the same order.
- `php log`: PHP has written no error and no warning. Only the messages
  about the missing network are left out. When `sitecheck` itself cannot
  read the data, for example because one value is larger than the memory of
  PHP, the check that needs them is `not measured`.
- `harmless values`: each value of `harmless.json` is still in its place.
- `expected changes`: both exports have the same tables, columns, rows, and
  values, except for what `changes.json` names. See [Expected
  changes](#expected-changes).

### Check a single export

`sitecheck` can also run alone. The build is the first part of the name
of the export: `mysql`, `mariadb`, or `latin1`. `changed.sql` stands for
your changed export, plain or gzip, such as an output of wanonymizer.

```sh
go build -o bin/sitecheck ./cmd/sitecheck
bin/sitecheck -build mysql testsites/core \
  testsites/core/exports/mysql-mysqldump.sql.gz changed.sql
```

Do not use `go run` for this when you need the exit code: it turns each
error into 1.

With `-only planted` before `-build`, `sitecheck` makes only the first
count, without Docker and in less than a second. It leaves out the common
words, which are described below, because only a database can tell where
they are. The failed checks are then `not measured`, and the exit code
follows only the first count.

## The files of the core site

All paths in this section start in `testsites/core/`. These files are
written by hand:

- `planted.json`: the planted values.
- `harmless.json`: the harmless values, which must stay.
- `changes.json`: the expected changes, which are all that wanonymizer can
  change in this site.
- `compose.yaml` and `Dockerfile`: the Docker containers, each with an
  exact version. Both the build and `sitecheck` use them.
- `wp-config.php`: the settings of WordPress.
- `build.sh`: the script of `make sites-build`.
- `fill/`: PHP files that put the values of both lists into the site.
- `record/`: PHP files that write `secrets-<build>.json` and `names.txt`.
- `web-export.php`: uses the export forms of phpMyAdmin and Adminer as a
  person with a browser does.
- `form.php`: reads the forms of WordPress, phpMyAdmin, and Adminer.

`make sites-build` writes these files. Do not edit them:

- `exports/<build>-<tool>.sql.gz`: the eight exports. In a file name,
  `wp-cli` stands for the command `wp db export`. These tools export each
  build:
  - `mysql`: mysqldump, phpMyAdmin, and Adminer
  - `mariadb`: mariadb-dump, `wp db export`, phpMyAdmin, and Adminer
  - `latin1`: phpMyAdmin
- `secrets-<build>.json`: the planted values that WordPress makes itself,
  such as password hashes and keys. Each build has other ones. They belong
  to sites that no longer exist, so they are no real secrets.
- `names.txt`: the names of all tables, columns, options, meta keys,
  comment types, and post types of the site.
- `uploads/`: the images and the sound file of the site. See
  [The media files](#the-media-files).

### The media files

`fill/media.php` makes each media file itself when the site is built. So no
file comes from a camera, a person, or another website, and the planted and
harmless values inside the files come from the two lists. PHP draws each
image with only two colors, and the sound is silent, so the largest file has
12 KB:

- `beach.jpg`: 1200 x 1200 pixels, with the data that a camera writes
  (EXIF). These are harmless values: the camera, the time, and the exposure.
- `logo@2x.png`: 96 x 96 pixels, without a text inside.
- `Tobiasz-Wroblowicz.jpg`: 400 x 300 pixels, with the texts of a
  photographer: the title, the caption, the credit, the copyright, and the
  keywords (IPTC), and an alternative text (XMP). The title and the caption in
  the file have one more text than those of the post: `media.file_title` and
  `media.file_caption`. Why: the title and the caption of a post stay until
  `M-005`. So only these two values show that wanonymizer empties the title
  and the caption in `_wp_attachment_metadata`.
- `harbour-talk.mp3`: one second of silence. Its ID3 tag has each field that
  WordPress stores and that can hold a name, a text, or a web address.

WordPress makes the smaller images, such as `beach-150x150.jpg`. In the
database, the sound file is the post 5, and the three images are the posts
11 to 13. All texts and technical data of a file are in its
`_wp_attachment_metadata`.

The planted values of the sound file have the name `media.audio.` and then
the name of the field in the database, such as `media.audio.artist`. An ID3
tag has other names, such as `TPE1`. The list `$fields` in `fill/media.php`
holds both names for each field. They come from the function
`FrameNameShortLookup` of WordPress, in
`wp-includes/ID3/module.tag.id3v2.php`. For a new field, add a line to
`$fields`, an entry to `planted.json`, a rule to `packs/wordpress.yaml`, and
the name of the field to one of the lists `mediaNames`, `mediaTexts`, and
`mediaAddresses` in `cmd/wanonymizer/core_rules_test.go`.

Two fields are not in the list of the ID3 tag, because WordPress 7.2 never
stores them from a file:

- `lyrics`: WordPress stores this field only when a plugin adds it to the form
  in which a person edits an audio file.
- `unsychronised_lyric`, without the first `n`: WordPress up to 5.2 stored the
  lyrics of an old tag under this wrong name.

So `fill/media.php` adds both to this form, with the filter
`wp_get_attachment_id3_keys`, and then saves the form.

### What a site folder needs

`make sites SITE=<folder>` and `sitecheck` also work with another folder.
Without one of these, a run stops, or some checks are not measured:

- The files that this section names. `sitecheck` does not use `build.sh`,
  `fill/`, `record/`, `web-export.php`, `form.php`, and `names.txt`.
- In `compose.yaml`, the services `mysql`, `mariadb`, `wordpress`, and
  `wp-cli`. The last one is built from the `Dockerfile` and shares the
  folder of WordPress. `sitecheck` sets the variables `SITE_SERVER` and
  `SITE_CHARSET`.
- The database has the name `wordpress`. The database servers have the
  variables `MYSQL_USER`, `MYSQL_PASSWORD`, and `MYSQL_ROOT_PASSWORD`. The
  table prefix is `wp_`.
- `wordpress` and `wp-cli` have only one network, and it has the line
  `internal: true`. Why: `sitecheck` looks for a way out to the internet
  only from `wordpress`. In this network, `wordpress` has the host name of
  the site.
- In each export, a table with all ten columns of the WordPress table
  `users`. Without it, wanonymizer stops, and `make sites` is red.
- In the unchanged export, a published post with an approved comment, and a
  published page. Without them, five checks are not measured: `start`,
  `pages`, `links and images`, `rest api`, and `blocks`.

## The lists

### Planted values

An entry of `planted.json` looks like this. The files
`secrets-<build>.json` have the same form.

```json
{
  "name": "setting.delivery_email",
  "value": "delivery.desk@example.net",
  "product": "wordpress",
  "kind": "unique",
  "open": "M-008",
  "places": [
    { "table": "options", "column": "option_value", "where": { "option_name": "delivery_contact" } }
  ]
}
```

- `name`: the output shows this name. It has lowercase letters, digits,
  `_`, and `-`, in parts with a dot between them. Each name is used only
  once.
- `value`: the text as a person reads it, without any escapes of HTML,
  SQL, or URLs. Only JSON itself still needs its escapes, such as `\"` for
  a double quote and `\\` for a backslash.
- `product`: `wordpress`, or later the plugin that stores the value.
- `kind`: `unique` or `common`, see below.
- `open`: the milestone that will remove the value. Leave this field out
  when a finished part of wanonymizer must already remove it.
- `places`: each cell of the database that holds the value. The table has
  no prefix. `where` names the row by columns that wanonymizer does not
  change, such as an ID or the name of an option. All values in `where`
  are strings, also an ID: `"2"`.

`sitecheck` stops when a list has a mistake, such as an unknown field.

**The kinds.** Most values are `unique`: no other text in the site holds
them. `sitecheck` searches such a value in the whole dump file, so it
also finds it in a place that nobody expected. It knows the escapes of
SQL, JSON, HTML, and URLs, UTF-8 text from latin1 tables, and other letter
case. It also finds a value inside a longer word. It does not find a value
in hex or base64, or with accents that are stored as separate characters.
`sitecheck` does not compare the places of a unique value with the
database. A wrong place only gives a wrong place in the output.

`sitecheck` also does not know that a hash belongs to a value. WordPress
puts the MD5 of some values into names and keys, and one guess is enough to
confirm an email. So such a hash is a planted value of its own:

- `setting.cron_hash` is the key of the scheduled task with the email
  `setting.cron_email`. WordPress makes it from the serialized settings of
  the task. When the email changes, put the result of this command into the
  list:

  ```sh
  email=weekly.report@example.net
  printf 'a:1:{i:0;s:%d:"%s";}' "${#email}" "$email" | openssl md5
  ```

- `user.admin.location.ip_hash` is a part of two option names. When
  `user.admin.location.ip` changes, put the result of this command into the
  list, also into the places that name these options:

  ```sh
  printf '%s' 192.0.2.0 | openssl md5
  ```

A test compares both hashes with their values.

Three more hashes are only in the places of planted values. WordPress stores
a copy of each feed in an option, and the name of this option ends with the MD5
of the address of the feed. `fill/settings.php` holds these addresses. When the
token of one of them changes, put the result of this command into the places
of `setting.rss_link` or `setting.dashboard_feed.link`:

```sh
printf '%s' 'https://news.example.net/feed?token=<token>' | openssl md5
```

The third one is in the places of two planted values. When a plugin
stops an admin page with an error, WordPress stores the error in an option.
The name of this option starts with the SHA-1 of a random text.
`fill/forms.php` uses the fixed text `made-up-session` there, so that each
build has the same name. When this text changes, put the result of this
command into the places of `error.plugin.email` and `error.plugin.folder`:

```sh
printf '%s' made-up-session | openssl sha1
```

A `common` value is a word that harmless texts can hold too, such as a
first name that is also the name of a flower. `sitecheck` reads it only in
its places, after the import, as a whole word in any letter case. So each
place must be right: it names exactly one row of the unchanged export, and
the cell holds the word. If not, the values that stay are `not measured`.

**The open marks.** The milestones are in
`.specstral/initiatives/I-001-wordpress-core/plan.md`. `M-003` and `M-004`
are finished. So a value needs no mark when a rule in
`packs/wordpress.yaml` changes or removes it in each of its places. For all
other values of the core site, use the last milestone that one of the
places needs:

- `M-005`: a place without such a rule that holds a value of a known person,
  such as a name in the text of a post.
- `M-008`: values that no rule and no known person covers, such as a phone
  number in a text, or an email in a setting of an unknown plugin.

The milestone that removes a value also removes its mark. From then on,
the run is red when the value stays.

- For a value of `planted.json`, delete the line `open` there.
- The recorded secrets have no marks, because a rule covers each of them. When
  a new secret has no rule yet, `testsites/core/record/secrets.php` must write
  the field `open` for it. Do not write it into `secrets-<build>.json`,
  because the next build replaces this file.

### Harmless values

These values look like personal data or are easy to break, but they must
stay: amounts, image names, roles, and settings. An entry of
`harmless.json` has only a name, a value, and one place:

```json
{
  "name": "setting.delivery_days",
  "value": "3-5",
  "place": { "table": "options", "column": "option_value", "where": { "option_name": "delivery_days" } }
}
```

The cell must hold the value, byte for byte. When the unchanged cell holds
nothing else, the changed cell must not hold anything else either.

WordPress stores some of these values in several places, such as the name
of the theme or of an image. Each place needs its own entry: a tool can
change one of them and not the others. A value that is different after each
build cannot be in this list, such as the time of the last login. When the
list holds no value, the check is `not measured`.

### Expected changes

`changes.json` names all that wanonymizer can change in the site.
`sitecheck` compares each row and each cell of the two imported exports. The
check `expected changes` fails when it finds another difference. The file
has two lists. This is a part of it:

```json
{
  "changes": [
    { "table": "users", "column": "user_login" },
    { "table": "options", "column": "option_value", "where": { "option_name": "connectors_*_api_key" } }
  ],
  "removed": [
    { "table": "options", "where": { "option_name": "_transient_*" } }
  ]
}
```

- `changes`: the cells that can have another value.
- `removed`: the rows that can be missing. Such an entry has no `column`.
- `table`: the table, without a prefix.
- `where`: the rows, by the text that one or more columns have in the
  unchanged export. A `*` stands for any text, and letter case makes no
  difference. A `NULL` fits no text, not even `*`. When `where` has several
  columns, each of them must fit. Without `where`, the entry is for each
  row. An empty `where`, or `null` in its place, is a mistake.

The list says what can change, and not what must change: a value that stays
by mistake is found by the planted values. Write an entry by hand from what
wanonymizer must do, and never copy it from `packs/wordpress.yaml`. Why: a
copy would repeat a mistake of the rules. A test in `make check` compares
the list with the changes that the specification names.

A line about this check shows the table, the column, the name of the option
or key, the number of cells or rows, and the ID of the first one, but never a
value. In the name of an option or key, an IP address, a hash, and a long
number are shown as `*`, also with other signs between their parts. A missing
row and a new row look like this:

```text
failed: expected changes: postmeta (contact_plain): missing rows: 1, first ID: 18
failed: expected changes: terms: new rows: 1, first ID: 900
```

- A table or a column that is missing or new is always a failure. No entry
  can allow it.
- `sitecheck` finds the two rows that belong together by their primary key.
  So a table without one is `not measured`. There are two exceptions: both
  exports have no row in it, or the list names all its rows in `removed` and
  the changed export has none.
- Views are left out, because their rows are those of other tables.
- A mistake in the form of the file, such as an unknown field, ends
  `sitecheck` with the exit code 2. But `sitecheck` does not notice a wrong
  name of a table, a column, or an option. The entry then has no effect, and
  the check fails when this place changes.
- Without the file, the check is `not measured`, and the exit code is 2.
  The check `readable values` can then fail for a value that wanonymizer
  made empty on purpose. With `-only planted`, `sitecheck` does not read the
  file.

The code is in `cmd/sitecheck/changes.go` and `cmd/sitecheck/contents.go`.

## Add a planted value

1. Make up a value. Never use data of a real person or a real secret.
   - Take names of websites and email addresses under `.test` or
     `example.net`. Do not use `example.com`: wanonymizer writes its
     replacements there.
   - Take IP addresses that are reserved for documentation, and phone
     numbers that are reserved for fiction.
   - A made-up key must not have the exact form of a real one. GitHub can
     refuse a push that holds such a key.
2. Add an entry to `testsites/core/planted.json`, such as the one above.
   - When `packs/wordpress.yaml` has a rule that changes or removes the
     value, leave out the field `open`.
   - For a new rule, also add an entry to `testsites/core/changes.json`, as
     in [Expected changes](#expected-changes). Without it, the check
     `expected changes` fails. Add the rule to the list `coreTables` in
     `cmd/wanonymizer/core_rules_test.go` too, because the tests compare
     both with this list.
3. Put the value into the site in one of the files in
   `testsites/core/fill/`, with a function of WordPress and never as an SQL
   row. Why: WordPress then stores it as on a real site. `planted()` reads
   the value from the list by its name. For the entry above, this line goes
   into `testsites/core/fill/settings.php`:

   ```php
   update_option( 'delivery_contact', planted( 'setting.delivery_email' ) );
   ```

4. Run `make sites-build`, and then `git diff testsites/core/names.txt`.
   For this example, the only new line is `option: delivery_contact`.
5. Run `make sites`. Each export must hold one planted value more than
   before, and both counts must be zero. The number of open values also
   grows by one, because the entry has an open mark. Before the build, this
   command is red, because the old exports do not hold the new value.
6. Run `make sites-test` and `make check`.
7. Commit the list, the file in `testsites/core/fill/`, all files that the
   build replaced, and each test in `cmd/sitecheck/` or `cmd/wanonymizer/`
   that needed a change, in one commit.

The lists name users, posts, comments, terms, and one link by their IDs,
so the IDs of the old ones must stay the same. Add a new user, comment,
term, or link after the others. Give a new post a free ID below 10: 6 to 9
are free now. Why: after a higher ID, WordPress would give other IDs to the
posts that follow.

A harmless value needs the same steps. Its entry goes into
`testsites/core/harmless.json`, and `harmless()` reads it:

```php
update_option( 'delivery_days', harmless( 'setting.delivery_days' ) );
```

## Build the site again

Run `make sites-build` after a change of any file of the core site that is
written by hand: a list, a file in `testsites/core/fill/` or
`testsites/core/record/`, `build.sh`, `wp-config.php`, `web-export.php`,
`form.php`, `compose.yaml`, or `Dockerfile`. Commit the result together
with that change. Two changes need no build: a change of `changes.json`, and
a new entry in `harmless.json` for a value that the site already has.

The script builds all three sites from nothing. It replaces the eight
exports, the three files `secrets-<build>.json`, `names.txt`, and
`uploads/` only when all three builds are complete. After an error, the
old files stay.

The exports and the secrets are different after each build, because
WordPress makes new keys and stores the time. `names.txt` and `uploads/`
change only when the site or a version changes.

## Update WordPress

These steps are written for an agent, but a person can do them too. A new
version can store personal data in a new place. The aim is to find each
new place and to plant a value there.

Dependabot looks each week for new versions of the images in
`testsites/core/compose.yaml`: WordPress, MySQL, MariaDB, phpMyAdmin, and
Adminer. It proposes a version when it is at least 7 days old, and puts all
of them into one pull request. MySQL stays on 8.4, MariaDB on 11.8, and
WordPress on PHP 8.3.

**Work on the branch of that pull request**, and add your commit there.
Without a pull request of Dependabot, make a new branch.

A pull request of Dependabot changes only the versions. The exports still
come from the old versions until someone runs `make sites-build`. Until
then:

- The check `test sites` can be red, for example because WordPress asks
  for a database update.
- A green check is not enough, because it measures the old exports. One
  test builds the site with the new versions, but nothing measures the
  exports of that build.

Dependabot does not propose the image of WP-CLI in
`testsites/core/Dockerfile`: it cannot compare version names such as
`cli-3.0.1-php8.3`. This image is updated by hand, in step 3.

1. **Find the two versions.** The new one is in the pull request of
   Dependabot. The old one is the version that made the committed exports.
   Find the last commit that changed them, and read the version there:

   ```sh
   git log -n 1 --format=%h -- testsites/core/exports
   git show <commit>:testsites/core/compose.yaml
   ```

2. **Compare the code of the two versions.** The repository
   `WordPress/wordpress-develop` has a tag for each version. Do not use
   the compare page of GitHub for this: it shows at most 300 files, and a
   large update changes more. Here, 7.1.0 is the old version and 7.2.0 is
   the new one. Git ignores the folder `.specstral/.local/`:

   ```sh
   git clone --bare --depth 1 --branch 7.1.0 \
     https://github.com/WordPress/wordpress-develop.git \
     .specstral/.local/tmp/wordpress
   git -C .specstral/.local/tmp/wordpress fetch --depth 1 origin tag 7.2.0
   ```

   First read the changes of the table definitions and the default
   options, and of the steps that change an old database:

   ```sh
   git -C .specstral/.local/tmp/wordpress diff 7.1.0 7.2.0 -- \
     src/wp-admin/includes/schema.php src/wp-admin/includes/upgrade.php
   ```

   Then list the files in which a call that writes options, metadata,
   comments, posts, users, or terms is new, changed, or gone:

   ```sh
   writes='(add|update|set|insert|new|create|register)_[a-z_]*(option|transient|meta|metadata|metadata_by_mid|post|comment|user|terms?|attachment|link|menu_item|password|theme_mod|post_type|setting)\(|schedule_[a-z_]*event\(|wpdb->(insert|update|replace|query)\('
   git -C .specstral/.local/tmp/wordpress diff -G"$writes" --name-only \
     7.1.0 7.2.0 -- 'src/*.php'
   ```

   Read the changes of each of these files, and write down each new place
   in the database that can hold personal data or a secret.

   The search does not find a new field in a value that WordPress already
   stored before, when the call itself did not change. No other step shows
   such a field. These values of `planted.json` and `secrets-<build>.json`
   have fields, and these files of WordPress make them:

   | Value in the database | File in the folder `src/` of WordPress |
   |---|---|
   | `session_tokens` | `wp-includes/class-wp-session-tokens.php` |
   | `_application_passwords` | `wp-includes/class-wp-application-passwords.php` |
   | `recovery_keys` | `wp-includes/class-wp-recovery-mode-key-service.php` |
   | `_new_email` | `wp-includes/user.php` |
   | `adminhash` | `wp-admin/includes/misc.php` |
   | `community-events-location`, and the stored events | `wp-admin/includes/class-wp-community-events.php` |
   | `_wp_attachment_metadata` | `wp-admin/includes/image.php`, `wp-admin/includes/media.php`, `wp-includes/media.php`, `wp-includes/ID3/module.tag.id3v2.php` |
   | `_export_data_raw` | `wp-admin/includes/privacy-tools.php`, and `user.php`, `comment.php`, and `media.php` in `wp-includes/` |
   | `ftp_credentials` | `wp-admin/includes/file.php` |
   | `auto_core_update_failed`, `auto_core_update_notified` | `wp-admin/includes/class-wp-automatic-updater.php` |
   | `*_paused_extensions` | `wp-includes/class-wp-recovery-mode.php`, `wp-includes/class-wp-paused-extensions-storage.php` |
   | `plugins_delete_result_*` | `wp-admin/plugins.php`, `wp-admin/includes/plugin.php` |
   | `_transient_dirsize_cache` | `wp-includes/functions.php` |
   | `widget_text`, `widget_block`, `widget_rss` | `wp-includes/class-wp-widget.php`, `wp-includes/widgets/`, `wp-includes/widgets.php` |
   | `dashboard_widget_options` | `wp-includes/widgets.php` |
   | `connectors_*_application_password` | `wp-includes/connectors.php`, `wp-includes/class-wp-connector-registry.php` |
   | `recently_edited` | `wp-admin/includes/misc.php` |
   | `cron` | `wp-includes/cron.php` |
   | `footnotes` | `wp-includes/blocks.php` |
   | the menu as blocks | `wp-includes/class-wp-classic-to-block-menu-converter.php` |

   Read the changes of all these files, and look for a new field in a list
   that WordPress stores:

   ```sh
   git -C .specstral/.local/tmp/wordpress diff 7.1.0 7.2.0 -- \
     src/wp-includes/class-wp-session-tokens.php \
     src/wp-includes/class-wp-application-passwords.php \
     src/wp-includes/class-wp-recovery-mode-key-service.php \
     src/wp-includes/class-wp-classic-to-block-menu-converter.php \
     src/wp-includes/class-wp-widget.php src/wp-includes/widgets \
     src/wp-includes/widgets.php src/wp-includes/connectors.php \
     src/wp-includes/class-wp-connector-registry.php \
     src/wp-includes/user.php src/wp-includes/comment.php \
     src/wp-includes/media.php src/wp-includes/cron.php \
     src/wp-includes/blocks.php src/wp-admin/includes/image.php \
     src/wp-admin/includes/media.php src/wp-includes/ID3/module.tag.id3v2.php \
     src/wp-admin/includes/misc.php src/wp-admin/includes/file.php \
     src/wp-admin/includes/privacy-tools.php \
     src/wp-admin/includes/class-wp-community-events.php \
     src/wp-admin/includes/class-wp-automatic-updater.php \
     src/wp-includes/class-wp-recovery-mode.php \
     src/wp-includes/class-wp-paused-extensions-storage.php \
     src/wp-admin/plugins.php src/wp-admin/includes/plugin.php \
     src/wp-includes/functions.php
   ```

   When `testsites/core/record/secrets.php` or a file in
   `testsites/core/fill/` stores a new value with fields, add its file to
   this step. Delete the folder `.specstral/.local/tmp/wordpress` at the
   end.

3. **Change the versions.** Put the new version of WordPress into
   `testsites/core/compose.yaml`, if Dependabot has not done it. Then look
   for a new image of WP-CLI, in the
   [tags on Docker Hub](https://hub.docker.com/_/wordpress/tags?name=cli-)
   or with this command:

   ```sh
   curl -s 'https://hub.docker.com/v2/repositories/library/wordpress/tags?name=cli-&page_size=100' |
     grep -o '"name":"cli-[0-9.]*-php8\.3"'
   ```

   Take the highest version with all three numbers and with the PHP
   version of the WordPress image, such as `cli-3.0.1-php8.3`. Put it into
   the line `FROM` of `testsites/core/Dockerfile`.

4. **Build the site again**, and read the new names:

   ```sh
   make sites-build
   git diff testsites/core/names.txt
   ```

   When the build stops, see
   [What a new version can break](#what-a-new-version-can-break).

5. **Decide about each new place**: each new line of `names.txt`, and each
   place from step 2. `names.txt` shows only what this site uses, and it
   does not show a new field inside a stored value. The code also shows
   features that the site does not use.
   - It can hold personal data or a secret: plant a value there, as in
     [Add a planted value](#add-a-planted-value). When the site does not
     use the feature yet, a file in `testsites/core/fill/` must use it. Add
     a rule for the place to `packs/wordpress.yaml` too, and an entry to
     `testsites/core/changes.json`.
   - It holds a harmless value that looks like personal data: add a
     harmless value, and give the place the rule `keep`.
   - Else: give the place the rule `keep`, name it in the commit message,
     and say why it needs no value. Without a rule, wanonymizer names a
     column, an option, or a key as unknown in each run.
   - A new comment type or post type in `names.txt` needs no rule of its own,
     because the rules are for columns and keys. Only look if its rows hold
     personal data in a column with the rule `keep`.

   The comment at the start of `packs/wordpress.yaml` describes the rules.
   Put a new column of an old table into the list `columns` there, but not
   into the list `match`. Why: a table must have all columns of `match`. So
   the tables of older versions of WordPress would have no rules any more,
   and would lose their rows. For the table `users`, the run would stop. A
   new table of WordPress needs an entry of its own, or it loses its rows.

6. **Check the result.** Run `make sites-build` again when a list or a
   file in `testsites/core/fill/` has changed. Then run `make sites`,
   `make sites-test`, and `make check`.

7. **Commit** the versions, the lists, the files in `testsites/core/fill/`,
   all files that the build replaced, and what you had to change in
   `packs/`, `cmd/`, and `internal/`, in one commit on the same branch.

For a new version of a database server, phpMyAdmin, or Adminer alone, run
`make sites-build`, `make sites`, and `make sites-test`, and commit the
new files. `names.txt` should not change.

### What a new version can break

- **IDs.** The lists name many rows by an ID, and WordPress itself takes
  the first IDs, for its first post and pages. When a new version takes
  more of them, the build stops with `a new row has the ID ... and not
  ...`, or `make sites` says that the unchanged export has no row for a
  value or does not hold it. Change the IDs in `testsites/core/fill/`, in
  both lists, and in the tests in `cmd/sitecheck/` that name a row by its
  ID.
- **The roles.** The entry `role.definitions` of `harmless.json` holds the
  whole option `wp_user_roles`. When a new version adds a right to a role,
  `make sites` says that this value is changed or missing, also in the
  unchanged export. Then put the new text of the option into the entry.
- **The default theme.** The site uses the default theme of its WordPress
  version. `testsites/core/fill/design.php` and the entries of
  `harmless.json` that start with `setting.theme` and `theme.` hold its
  name. With another default theme, the build stops with `the header of the
  theme has no menu, or more than one`.
- **Texts and pages of WordPress that `sitecheck` knows.** When WordPress
  changes one of them, a check fails on a good export. Then correct
  `sitecheck`. They are in these files:
  - `cmd/sitecheck/wordpress.go`: the messages about the missing network
  - `cmd/sitecheck/wordpress/read.php`: the title of the search page, and
    the HTML ID of a comment, such as `comment-2`
  - `cmd/sitecheck/wordpress/common.php`: the class `wp-die-message` of the
    error page
  - `cmd/sitecheck/wordpress/admin.php`: the addresses of the admin pages,
    and the classes of their `body`
- **Forms and texts of the export tools.** `web-export.php` finds the forms
  of phpMyAdmin and Adminer by the names of their fields, such as
  `pma_username`. `build.sh` knows the last line of each export, and how an
  error in an export looks. When a new version changes one of them, the
  build stops, and the old files stay. `sitecheck` also compares the last
  lines of the two exports.
- **Statements of the export tools.** wanonymizer stops at a statement that
  it does not know. `make sites` then prints `unknown statement` with the
  line. Add the statement to the reader in `internal/dump/`.
- **Tests that change an export.** Some tests in `cmd/sitecheck/` look for
  an exact text in an export, such as the definition of a column or a key.
  When it is no longer there, the test stops and names the text.
- **Tests that know the tables.** The tests in `cmd/wanonymizer/` expect
  the names of all tables of the site, seven users, and the names of the
  options and keys that no rule covers.
- **Versions in the tests.** No test expects a version of WordPress,
  WP-CLI, phpMyAdmin, or Adminer. `cmd/sitecheck/exports_test.go` expects
  MySQL 8.4 and MariaDB 11.8 at the start of the exports, with any last
  number. So a step to another series of MySQL or MariaDB needs a change
  there. The versions in `cmd/sitecheck/testdata/`, in
  `cmd/sitecheck/written_forms_test.go`, and in `cmd/wanonymizer/` belong
  to small made-up dumps and to a `compose.yaml` that no test starts. They
  can stay as they are.
