# wanonymizer

wanonymizer is a command-line tool for WordPress developers, agencies, and
support teams who need to share a copy of a site's database. It reads a
SQL dump of the site and writes a new dump, in which personal data and
secrets are replaced or removed. The new dump can be imported into a blank
site.

**The new dump is not safe to share yet.** The tool has rules for the 12
tables of a single WordPress site, and it removes the rows of all other
tables. But it does not look for names, emails, and phone numbers inside
texts yet. An option, a key, or a column that no rule covers also stays as
it is. [What can still stay](#what-can-still-stay) lists these places.

Later versions will look for such values too, but they will not find
everything. So each run prints what it changed, and what stays without a
rule. Read what it prints before you use the copy.

The tool works offline. It never writes to a database or to its input
file.

## Make a new dump

There is no release yet. Build the tool with Go 1.21 or newer in the main
folder of this repository, and run it on a dump. The first build needs the
internet, because it downloads one library:

```sh
go build -o bin/wanonymizer ./cmd/wanonymizer
bin/wanonymizer site.sql -o copy.sql
```

- When `copy.sql` exists, the run stops. With `--force`, the tool replaces
  the old file, but only after the new one is complete. When `copy.sql` is a
  link, it replaces the link, and the file that the link leads to stays.
- When the name of the new file ends with `.gz`, the tool packs it with
  gzip.
- Only you can read the new file (mode 0600).
- `bin/wanonymizer --version` prints the version.

### Read the text of a run

The tool prints on stderr what it did. This repository has a small dump with
made-up data, with which you can try it:

```sh
bin/wanonymizer cmd/wanonymizer/testdata/mysqldump-8.0.sql -o copy.sql
```

```text
changed: wp_comments (2 rows)
changed: wp_links (1 row)
changed: wp_options (13 rows, 2 removed)
changed: wp_posts (3 rows)
changed: wp_usermeta (14 rows, 2 removed)
changed: wp_users (3 rows)
kept by its rules: wp_commentmeta (2 rows)
kept by its rules: wp_postmeta (4 rows)
kept by its rules: wp_term_relationships (1 row)
kept by its rules: wp_term_taxonomy (1 row)
kept by its rules: wp_termmeta (1 row)
kept by its rules: wp_terms (1 row)
emptied, no rule: wp_acme_leads (2 rows removed)
emptied, no rule: wp_acme_members (2 rows removed)
emptied, no rule: wp_acme_visits (3 rows removed)
not changed, no rule: column wp_users.acme_note
not changed, no rule: option acme_settings
not changed, no rule: option acme_log
not changed, no rule: commentmeta key acme_mail (1 row)
not changed, no rule: postmeta key acme_seen_from (1 row)
not changed, no rule: postmeta key acme_reply_to (1 row)
not changed, no rule: termmeta key acme_term_contact (1 row)
not changed, no rule: usermeta key acme_contact (1 row)
not changed, no rule: usermeta key acme_empty (1 row)
not changed: trigger acme_leads_created
not changed: view wp_acme_open_leads
warning: names and emails inside texts, and data without a rule, can still be in the output. Do not share it.
check: 1 column, 2 options, 6 keys, 1 trigger, 1 view
```

The lines start with these words:

| Start of the line | Meaning |
|---|---|
| `changed` | The table has rules, and a value is different now, or a row is gone. The number of rows is that of the old dump |
| `kept by its rules` | The table has rules, and all its values are the same as before |
| `emptied, no rule` | No rule covers the table. The new dump has the table, but not its rows. There is no way to keep the rows yet |
| `not changed, no rule` | No rule covers this column, option, or key. **Its values stay as they are** |
| `not changed` | A view, a trigger, a stored program, or a sequence. The tool never changes one |
| `emptied, not readable` | A value that should have a fixed form, but PHP cannot read it. The tool cannot look for personal data in it, so the value is empty now |
| `warning` | What you must know before you use the new dump |
| `check` | The number of things that you must check: what has no rule, what the tool never changes, and what was not readable |

Look at each value that a line with `not changed` names. The text never
shows a value, and neither does an error. But a plugin can put a personal
value into the name of an option or key. So an IP address, a hash, or a long
number in such a name is shown as `*`. A name with an unusual character, such
as the `@` of an email, is shown as `*` as a whole. Other personal values in
a name are still shown, such as the name of a person. So read the names
before you give the text to somebody.

In a terminal, the lines with `changed` are green, and the lines that you
must check are yellow. They come last. An error is red. There are no colors
when the text goes into a file, when the variable `NO_COLOR` has a value, or
when the variable `TERM` is `dumb`.

### Write the report as JSON

With `--report <file>`, the tool also writes a report for programs. It has
all facts of the text, and also what happened to each column and key that has
a rule:

```sh
bin/wanonymizer site.sql -o copy.sql --report report.json
```

| Field | What it holds |
|---|---|
| `format` | The version of this form, now 1 |
| `version` | The version of wanonymizer |
| `tables` | Each table with rules: its `name`, its `rows` in the old dump, the number of `removed` rows, its `columns`, and its `keys` |
| `emptied_tables` | Each table without a rule: its `name`, and the number of `rows` that it lost |
| `columns_without_rule` | The `table` and the `name` of each column without a rule |
| `keys_without_rule` | The same for each option or key without a rule, and its number of `rows` |
| `not_readable` | The `table`, the `key`, and the number of `values` that PHP cannot read |
| `objects` | The `kind` and the `name` of each view, trigger, stored program, and sequence |
| `warnings` | The texts of the warnings |

Each entry of `columns` and `keys` has the `name`, the `rule`, and the number
of values that `changed`. An entry of `keys` also has its `rows`. For the
dump above, this is the entry of the option with the email of the site:

```json
{
  "name": "admin_email",
  "rule": "email",
  "rows": 1,
  "changed": 1
}
```

- The beginning of [packs/wordpress.yaml](packs/wordpress.yaml) describes
  the rules, such as `keep` and `email`.
- The `name` in `keys` is that of the rule. So it can be a pattern, such as
  `_transient_*`, which is for several options.
- In the table `posts`, some rows have other rules: those of people who
  asked for their data, or for its removal. So the column `post_title` has
  the rule `keep`, and can still have changed values.
- An existing report stops the run, as an existing new dump does. `--force`
  replaces both. The report cannot have the name of one of the dumps.
- Only you can read the report (mode 0600).

### Which dumps it reads

- A file from `mysqldump`, `mariadb-dump`, `wp db export`, phpMyAdmin, or
  Adminer, plain or packed with gzip. The tool does not read from a pipe.
- The dump must hold a users table, and the `CREATE TABLE` of each table
  before its rows.
- The dump uses the character set `utf8`, `utf8mb3`, `utf8mb4`, `latin1`,
  `ascii`, or `binary`. It names this set in a line such as
  `SET NAMES utf8mb4`. Another one stops the run.
- The SQL modes `ANSI_QUOTES` and `NO_BACKSLASH_ESCAPES` stop the run. So
  does a mode that includes one of them, such as `ANSI`, and a mode that the
  tool does not know.

**Do not use the tool for a network of sites (multisite) yet.** The tables of
the network itself, such as `wp_blogs` and `wp_sitemeta`, have no rule until
a later version, so they lose their rows.

## What changes

The tool knows the 12 tables of WordPress by their columns. The name and the
prefix of a table do not matter. So it also changes an old copy such as
`wp_users_old`, and a table of a plugin that has the same columns.

Five of the 12 tables keep all their values: `commentmeta`, `terms`,
`term_taxonomy`, `term_relationships`, and `termmeta`. In the other seven,
these values change:

| Table | Gets an invented value | Becomes empty | The row is removed |
|---|---|---|---|
| `users` | `user_login`, `user_nicename`, `display_name`, `user_email`, `user_url` | `user_pass`, `user_activation_key` | |
| `usermeta` | `first_name`, `last_name`, `nickname`, `description` | The name at WordPress.org (`wporg_favorites`), and the names at old messengers: `aim`, `icq`, `jabber`, `msn`, `yim` | `session_tokens`, `_application_passwords`, `_new_email`, `community-events-location` |
| `comments` | The name, the email, the website, and the IP address of the commenter. The browser gets a short form | | |
| `posts` | `post_password` | | |
| `posts`, when a person asked for their data or for its removal | The email in `post_title` | `post_password`, `post_content` | |
| `postmeta` | | In `_wp_attachment_metadata`: the texts that a photographer wrote into an image, and the names, texts, and web addresses in an audio or video file | `_export_*` |
| `links` | `link_name`, `link_description`, `link_url`, `link_image`, `link_rss` | `link_notes` | |
| `options` | `admin_email`, `new_admin_email`, `mailserver_login`, the web addresses in `widget_rss` | The keys and salts of WordPress, `mailserver_pass`, `connectors_*_api_key`, `wordpress_api_key`, `moderation_keys`, `disallowed_keys` | `adminhash`, `recovery_keys`, `ftp_credentials`, `auto_core_update_notified`, `auto_core_update_failed`, `plugins_delete_result_*`, `*_paused_extensions`, and all transients |

An empty value stays empty. [packs/wordpress.yaml](packs/wordpress.yaml) has
the complete list, also of the values that stay.

The invented values have these forms:

| Old value | New value |
|---|---|
| A name or another text | Invented words, such as `Lehaze Mutava` for `Rose Paris`. Digits become other digits |
| An email, also as a login or as a whole name | An invented address at `example.com` |
| A web address | An invented address under `example.com`. A login and a password in the address are left out |
| An IP address | An address in `240.0.0.0/4`, or in `2001:db8::/32` for IPv6. No real computer uses them. Text that is no IP address becomes empty |
| The browser of a commenter | Its name and its system, such as `Firefox, Linux`. When the tool knows only one of the two, only this one stays. When it knows none, the value becomes empty |

In one run, the same word becomes the same invented word in all tables. So
the first name of a person still fits the display name. Only the end of a
word can differ, when two values would become equal or when a value is too
long for its column. A server name has its own word. Two different values
never get the same replacement, except the short forms of browsers. But
values that differ only in letter case can become equal. The next run
invents other words. Where a web address is expected, other text, such as a
`mailto:` or `ftp:` address, becomes invented words.

### What can still stay

All this stays as it is, also when it holds personal data or a secret:

- Names, emails, and phone numbers inside texts: in posts and their titles,
  in comments, widgets, menus, categories, and tags, and in the scheduled
  tasks.
- Names in the addresses of pages, also in old ones.
- The names of files, such as `rose-paris.jpg`, and the alternative text of
  an image.
- The title and the caption of an image, and the title, the album, and the
  artist of an audio file. The tool empties them in
  `_wp_attachment_metadata`. But at a normal upload, WordPress also copies
  them into the title and the text of the media page, and there they stay.
- Each option, key, and column without a rule, for example the settings and
  the license key of a plugin. The tool prints their names.
- Views, triggers, and stored programs.
- The address and the title of the site, the settings of WordPress, and the
  ID, the role, and the date of registration of each user.
- The comments of the dump. For example, `mysqldump` writes the names of the
  server and the database into the first lines.
- The port of a web address, and a value that has only signs.

### What is different on the copy

- Nobody is logged in, and no old password works. This is also true for
  application passwords. The IDs of the users stay, so you can set a new
  password with WP-CLI, such as
  `wp user update 1 --user_pass=<new password> --skip-email`.
- A post with a password stays protected, but it has another password.
- These connections need their keys or passwords again: the AI services,
  Akismet, and the mail server from which WordPress reads new posts.
- The lists of blocked words, emails, and IP addresses for comments are
  empty.
- A change of an email that waits for its confirmation is gone.
- All transients are gone. WordPress and plugins keep data there only for
  some time, and make it again when they need it.
- WordPress makes new keys and salts in the database. Those in the file
  `wp-config.php` are not a part of a dump.

## When the run stops

The tool stops at each statement that it does not know, and when a dump is
damaged or ends inside a statement. It also stops in these cases:

- A row has a wrong number of values, or does not name its key.
- A row in a table with rules has more than 64 MB, or a statement has more
  than 16 MB. An `INSERT` can be longer.
- A column is too short for a replacement.

The error names the reason, and the line in the dump where it can, but never
a value of the dump. A stopped run leaves no new file.

The tool needs at most 1 GB of memory for a dump of 1 GB with one million
users and one million comments of other people. It can need more when a dump
has many millions of different names, emails, and addresses.

The tool cannot read these dumps yet:

- a dump of a whole server from `mysqldump --all-databases` of MySQL 8.0 or
  newer, or from `mariadb-dump` with the option `--system=all`, because of
  the statements for the server itself
- a dump in which two tables have the same name but other columns, without a
  `USE` or a `DROP TABLE` between them
- a dump with a line comment that ends with the delimiter of its stored
  program, such as `-- a note ;;`
- a dump with a stored program in which a line of a text or comment starts
  with `DELIMITER`

The exit codes:

- 0: the new dump is complete, and so is the file of `--report`. Read the
  warnings on stderr. For a dump from `mysqldump`, `mariadb-dump`, or
  `wp db export`, one of them says when the dump looks cut. In a dump from
  phpMyAdmin or Adminer, the tool does not notice a cut between two
  statements.
- 1: the run stopped. It is also 1 when the tool could not write the report,
  or could not print its text on stderr. Then the new dump is complete and
  stays.
- 2: the call is wrong. The tool prints its usage.

When the system kills the tool, for example with `kill -9`, a file such as
`wanonymizer-unfinished-1484680050` can stay in the folder of the new file.
It is not complete and holds personal data, so delete it.

## Run the checks

You need a Git checkout of this repository (a source ZIP file is not
enough), Go 1.21 or newer, `make`, and `curl`, and on Linux also a C
compiler such as `gcc`. If your Go is older than the version that
`go.mod` names, it downloads that version by itself. One test of
`make check` needs 2 GB of free disk space in the temporary folder.

Run `make tools` first, and again after a version in
`scripts/install-tools.sh` changes.

```sh
make tools      # install the check tools into bin/
make check      # format, vet, lint, go.mod, tests, build, no-network check
make workflows  # check the GitHub Actions files
make snapshot   # test the release build, without publishing anything
```

Three more commands work with a WordPress test site that has made-up
personal data. They need Docker with Compose 2.23.1 or newer:

```sh
make sites        # run wanonymizer on the exports of the site, and look for
                  # personal data that stays, and for broken copies
make sites-test   # test the two programs that "make sites" uses
make sites-build  # build the test site again and replace its exports
```

On a new computer, run `make sites` before `make sites-test`: it downloads
the Docker images. [testsites/README.md](testsites/README.md) describes
the test site, the output of `make sites`, and the steps for a new version
of WordPress.

## License

wanonymizer has the license [MIT](LICENSE). The program also contains parts of
Go and a library that reads YAML files. Their licenses are in
[THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES).
