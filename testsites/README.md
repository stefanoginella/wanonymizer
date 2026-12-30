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
- **Failed checks**: how many checks fail when WordPress runs on the
  changed export. A copy without personal data is useless when it is
  broken.

Both counts must be zero.

For now, no program changes the exports, because wanonymizer cannot read
a dump yet. So `make sites` gives `sitecheck` the same file as the
unchanged and as the changed export. Each planted value stays, and each
one has an open mark, which is described below.

## Commands

Run these commands in the main folder of the repository. They need Docker
with Compose 2.23.1 or newer.

- `make sites` makes both counts for each file in `core/exports/`. An
  export is red when one of its counts is not zero or has no result. The
  command goes on after a red export, and fails at the end. It takes about
  1 minute. `make sites SITE=<folder>` uses another site folder.
- `make sites-test` runs all tests of `sitecheck`, also those that need
  Docker. It takes about 2 minutes.
- `make sites-build` builds the site again and replaces the exports. It
  takes about 1 minute. See [Build the site again](#build-the-site-again).

GitHub runs `make sites` and `make sites-test` in the check `test sites`.

On a new computer, run `make sites` first. It downloads the Docker images
one time. The tests start several copies at the same time, and each one
would try to download them.

The first run also needs the network to add a package to the image of
WP-CLI, the command-line tool of WordPress. The WordPress sites
themselves never have a way out to the internet.

After a change of `scripts/sites.sh`, run `make sites-test`. `make check`
is not enough: `go test` does not see that this script changed, and can
show an old result.

## Read the output

`make sites` prints a report like this for each export:

```text
changed.sql
planted values found in the unchanged export: 158 of 158
planted values that stay: 1
open values that stay: 156
failed checks: 1
stays: setting.delivery_email (options.option_value)
open: user.admin.email (users.user_email), until M-005
open mark can be removed: user.rose2.nickname
failed: harmless values: report.amount (options.option_value) is changed or missing
```

This example has only one of its 156 `open:` lines. The first line is the
file name of the changed export. Then come four numbers:

1. **Planted values found in the unchanged export.** Both numbers must be
   the same. If not, a list or the search is wrong, and a zero below would
   mean nothing. So the other three numbers are then `not measured`.
2. **Planted values that stay.** This is the first count. It has only the
   values without an open mark.
3. **Open values that stay.** No finished part of wanonymizer removes
   these values yet. They do not make a run red.
4. **Failed checks.** This is the second count.

A number that is not known is `not measured`, never 0. When some checks
failed and others have no result, the fourth line gives both numbers, such
as `failed checks: 2, not measured: 3`.

The lines after the numbers give the details. They show the name of a
value and one of its places, as `table.column` without the prefix `wp_`,
but never the value itself.

- `stays`: this value must be gone, but the export still holds it.
- `open`: this value stays too, and the named milestone will remove it.
- `open mark can be removed`: this value is gone, so its mark is no longer
  needed.
- `failed`: this check failed, with the reason.
- `not measured`: this count or check has no result, with the reason.

The `open:` lines make the output long. `make sites | grep -v '^open: '`
leaves them out. The exit code is then that of `grep`, so read the last
line. It says that both counts are zero, or it names each red export.

### Exit codes

- 0: no value without an open mark stays, and no check failed.
- 1: a value without an open mark stays, or a check failed.
- 2: the call is wrong, or something is not measured. This is also the
  exit code when another check failed.

`make sites` ends with an error when one export does not have the exit
code 0, or when the folder holds no export.

### The checks

- `import`: the database server reads the export without an error, up to
  the end.
- `structure`: each table has the same columns, keys, engine, and
  character set as before.
- `duplicate users`: no two users have the same login, email, or
  `user_nicename`.
- `start`: the home page opens, and WordPress asks for no database update.
- `pages`: the home page, a post with its comments, the pages, an author
  page, the search, and the feed are complete, and have the expected title
  and no PHP error.
- `links and images`: the links and images of the site on these pages
  open. An image that is named after a person is left out: wanonymizer
  changes a dump and no files, so the new name has no file. `sitecheck`
  knows such an image by a place in `planted.json` with the meta key
  `_wp_attached_file`.
- `login`: the administrator can sign in with a new password that WP-CLI
  has set.
- `admin pages`: seven admin pages open, such as the dashboard and the
  list of the users.
- `rest api`: the REST API returns each published post.
- `writing`: WordPress can create a post, a user, and a comment.
- `readable values`: PHP can read each serialized and each JSON value that
  it could read before.
- `blocks`: each post has the same blocks in the same order.
- `php log`: PHP has written no error and no warning. Only the messages
  about the missing network are left out.
- `harmless values`: each value of `harmless.json` is still in its place.

### Check a single export

`sitecheck` can also run alone. The build is the first part of the name
of the export: `mysql`, `mariadb`, or `latin1`. `changed.sql` stands for
your changed export, plain or gzip.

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

These files are written by hand:

- `planted.json`: the planted values.
- `harmless.json`: the harmless values, which must stay.
- `compose.yaml` and `Dockerfile`: the Docker containers, each with an
  exact version. Both the build and `sitecheck` use them.
- `wp-config.php`: the settings of WordPress.
- `build.sh`: the script of `make sites-build`.
- `fill/`: PHP files that put the values of both lists into the site.
- `record/`: PHP files that write `secrets-<build>.json` and `names.txt`.
- `web-export.php` and `form.php`: they use the export forms of phpMyAdmin
  and Adminer as a person with a browser does.

`make sites-build` writes these files. Do not edit them:

- `exports/<build>-<tool>.sql.gz`: the eight exports. The tools are
  mysqldump, mariadb-dump, `wp db export`, phpMyAdmin, and Adminer.
- `secrets-<build>.json`: the planted values that WordPress makes itself,
  such as password hashes and keys. Each build has other ones. They belong
  to sites that no longer exist, so they are no real secrets.
- `names.txt`: the names of all tables, columns, options, meta keys,
  comment types, and post types of the site.
- `uploads/`: the images of the site.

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
- `value`: the text as a person reads it, without any escapes.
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

A `common` value is a word that harmless texts can hold too, such as a
first name that is also the name of a flower. `sitecheck` reads it only in
its places, after the import, as a whole word in any letter case. So each
place must be right: it names exactly one row of the unchanged export, and
the cell holds the word. If not, the values that stay are `not measured`.

**The open marks.** The milestones are in
`.specstral/initiatives/I-001-wordpress-core/plan.md`. For the core site,
use the last milestone that one of the places needs:

- `M-003`: the table `users`.
- `M-004`: all other places that a rule for WordPress can name.
- `M-005`: other places with a value of a known person, such as a name in
  the text of a post.
- `M-008`: values that no rule and no known person covers, such as a phone
  number in a text, or an email in a setting of an unknown plugin.

The milestone that removes a value also removes its mark. From then on,
the run is red when the value stays.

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

## Add a planted value

1. Make up a value. Never use data of a real person or a real secret.
   - Take names of websites and email addresses under `.test` or
     `example.net`. Do not use `example.com` for an email: wanonymizer
     will write its replacements there.
   - Take IP addresses that are reserved for documentation, and phone
     numbers that are reserved for fiction.
   - A made-up key must not have the exact form of a real one. GitHub can
     refuse a push that holds such a key.
2. Add an entry to `core/planted.json`, such as the one above.
3. Put the value into the site in one of the files in `core/fill/`, with a
   function of WordPress and never as an SQL row. Why: WordPress then
   stores it as on a real site. `planted()` reads the value from the list
   by its name. For the entry above, this line goes into
   `core/fill/settings.php`:

   ```php
   update_option( 'delivery_contact', planted( 'setting.delivery_email' ) );
   ```

4. Run `make sites-build`, and then `git diff testsites/core/names.txt`.
   For this example, the only new line is `option: delivery_contact`.
5. Run `make sites`. Each export must hold one planted value more than
   before, and both counts must be zero. Before the build, this command is
   red, because the old exports do not hold the new value.
6. Run `make sites-test` and `make check`.
7. Commit the list, the file in `fill/`, and all files that the build
   replaced, in one commit.

The lists name users, posts, and comments by their IDs, so the IDs of the
old ones must stay the same. Add a new user or a new comment after the
others. Give a new post a free ID below 10: 5 to 9 are free now. Why: after
a higher ID, WordPress would give other IDs to the posts that follow.

A harmless value needs the same steps. Its entry goes into
`core/harmless.json`, and `harmless()` reads it:

```php
update_option( 'delivery_days', harmless( 'setting.delivery_days' ) );
```

## Build the site again

Run `make sites-build` after a change of a list, of a file in `fill/` or
`record/`, of `build.sh`, or of a version in `compose.yaml` or
`Dockerfile`. Commit the result together with that change.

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
`core/compose.yaml`: WordPress, MySQL, MariaDB, phpMyAdmin, and Adminer.
It proposes a version when it is at least 7 days old. MySQL stays on 8.4,
MariaDB on 11.8, and WordPress on PHP 8.3.

A pull request of Dependabot changes only the version. The exports still
come from the old version until someone runs `make sites-build`. Until
then:

- The check `test sites` can be red, for example because WordPress asks
  for a database update.
- A green check is not enough. `make sites` does not start phpMyAdmin and
  Adminer, so it does not test their new versions.

Dependabot does not propose the image of WP-CLI in `core/Dockerfile`: it
cannot compare version names such as `cli-3.0.1-php8.3`. This image is
updated by hand, in step 3.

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
   writes='(add|update|set|insert|new|create|register)_[a-z_]*(option|transient|meta|metadata|post|comment|user|term|attachment|link|theme_mod|post_type|setting)\(|schedule_[a-z_]*event\(|wpdb->(insert|update|replace|query)\('
   git -C .specstral/.local/tmp/wordpress diff -G"$writes" --name-only \
     7.1.0 7.2.0 -- 'src/*.php'
   ```

   Read the changes of each of these files, and write down each new place
   in the database that can hold personal data or a secret. The search
   does not find a new field in a value that WordPress already stored
   before, such as a login session, when the call itself did not change.
   So also look at the changes of the code that makes the values of
   `planted.json`. Delete the folder `.specstral/.local/tmp/wordpress` at
   the end.

3. **Change the versions.** Put the new version of WordPress into
   `core/compose.yaml`, if Dependabot has not done it. Then look for a new
   image of WP-CLI, in the
   [tags on Docker Hub](https://hub.docker.com/_/wordpress/tags?name=cli-)
   or with this command:

   ```sh
   curl -s 'https://hub.docker.com/v2/repositories/library/wordpress/tags?name=cli-&page_size=100' |
     grep -o '"name":"cli-[0-9.]*-php8\.3"'
   ```

   Take the highest version with all three numbers and with the PHP
   version of the WordPress image, such as `cli-3.0.1-php8.3`. Put it into
   the line `FROM` of `core/Dockerfile`.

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
     use the feature yet, a file in `fill/` must use it. Add a rule for the
     place too, as soon as wanonymizer has rules (M-004).
   - It holds a harmless value that looks like personal data: add a
     harmless value.
   - Else: do nothing. Name the place in the commit message, and say why
     it needs no value.

6. **Check the result.** Run `make sites-build` again when a list or a
   file in `fill/` has changed. Then run `make sites`, `make sites-test`,
   and `make check`.

7. **Commit** the versions, the lists, the files in `fill/`, and all files
   that the build replaced, in one commit.

For a new version of a database server, phpMyAdmin, or Adminer, run
`make sites-build`, `make sites`, and `make sites-test`, and commit the
new files. `names.txt` should not change.

### What a new version can break

- **IDs.** The lists name many rows by an ID, and WordPress itself takes
  the first IDs, for its first post and pages. When a new version takes
  more of them, the build stops with `a new row has the ID ... and not
  ...`, or `make sites` says that the unchanged export has no row for a
  value or does not hold it. Change the IDs in `fill/` and in both lists.
- **The default theme.** The site uses the default theme of its WordPress
  version. `fill/design.php` and the entry `setting.theme` of
  `harmless.json` hold its name. With another default theme, the build
  stops with `the header of the theme has no menu, or more than one`.
- **Texts and pages of WordPress that `sitecheck` knows.** These are the
  messages about the missing network (`wordpress.go`), the title of the
  search page (`wordpress/read.php`), and the addresses of the admin pages
  (`wordpress/admin.php`), all in `cmd/sitecheck/`. When WordPress changes
  one of them, a check fails on a good export. Then correct `sitecheck`.
- **Tests that change an export.** Some tests in `cmd/sitecheck/` look for
  an exact text in an export, such as the definition of a column or a key.
  When it is no longer there, the test stops and names the text.
- **Versions in the tests.** No test expects a version of WordPress,
  WP-CLI, phpMyAdmin, or Adminer. `exports_test.go` expects MySQL 8.4 and
  MariaDB 11.8 at the start of the exports, with any last number. So a
  step to another series of MySQL or MariaDB needs a change there. The
  versions in `cmd/sitecheck/testdata/` belong to small made-up dumps and
  to a `compose.yaml` that no test starts. They can stay as they are.
