# wanonymizer

wanonymizer is a command-line tool for WordPress developers, agencies, and
support teams who need to share a copy of a site's database. It reads a
SQL dump of the site and writes a new dump, in which personal data is
replaced or removed. The new dump can be imported into a blank site.

**The new dump is not safe to share yet.** For now, the tool changes only
the users tables. All other tables stay as they are, with their personal
data and secrets.

Later versions will cover the other tables of WordPress too. They will not
find everything: some personal data can stay in the new dump, for example
in an option that no rule covers. A report will list what was replaced,
what was emptied, and what was kept, so that you can check the copy before
you share it.

The tool works offline. It never writes to a database or to its input
file.

## Make a new dump

There is no release yet. Build the tool with Go 1.21 or newer in the main
folder of this repository, and run it on a dump:

```sh
go build -o bin/wanonymizer ./cmd/wanonymizer
bin/wanonymizer site.sql -o copy.sql
```

The tool prints on stderr what it changed, and the name of all that it did
not change:

```text
changed: wp_users (7 rows)
not changed: wp_commentmeta
not changed: wp_comments
not changed: wp_links
not changed: wp_options
not changed: wp_postmeta
not changed: wp_posts
not changed: wp_term_relationships
not changed: wp_term_taxonomy
not changed: wp_termmeta
not changed: wp_terms
not changed: wp_usermeta
warning: this version changes only the users table. The output still holds personal data. Do not share it.
```

- When `copy.sql` exists, the run stops. With `--force`, the tool replaces
  the old file, but only after the new one is complete.
- When the name of the new file ends with `.gz`, the tool packs it with
  gzip.
- Only you can read the new file (mode 0600).
- `bin/wanonymizer --version` prints the version.

### Which dumps it reads

- A file from `mysqldump`, `mariadb-dump`, `wp db export`, phpMyAdmin, or
  Adminer, plain or packed with gzip. The tool does not read from a pipe.
- The dump must hold a users table, and the `CREATE TABLE` of each table
  before its rows.
- The dump uses the character set `utf8`, `utf8mb3`, `utf8mb4`, `latin1`,
  `ascii`, or `binary`. It names this set in a line such as
  `SET NAMES utf8mb4`. Another one stops the run.
- The SQL modes `ANSI_QUOTES` and `NO_BACKSLASH_ESCAPES` stop the run, and
  so does a mode that includes one of them, such as `ANSI`.

### What changes, and what stays

A users table is each table that has the ten columns of the WordPress table
`users`. Its name and its prefix do not matter, so the tool also changes an
old copy such as `wp_users_old`. It changes seven columns:

| Column | In the new dump |
|---|---|
| `user_login`, `user_nicename`, `display_name` | Invented words, such as `Lehaze Mutava` for `Rose Paris`. Digits become other digits |
| `user_email`, and an email in `user_login` | An invented address at `example.com` |
| `user_url` | An invented address under `example.com`. A login and a password in the address are left out |
| `user_pass`, `user_activation_key` | Empty |

In one run, the same word becomes the same invented word, and two different
values never get the same replacement. The next run invents other words. In
`user_url`, text that is no web address, such as a `mailto:` or `ftp:`
address, becomes invented words.

Nobody can log in to the copied site with an old password, because
`user_pass` is empty.

All this stays as it is, also when it holds personal data:

- all other tables, for example `usermeta` with the first name, the last
  name, and the application passwords of each user
- triggers, views, and stored programs
- a column that a plugin added to a users table

### When the run stops

The tool stops at each statement that it does not know, and when a dump is
damaged or ends inside a statement. The error names the reason, and the
line in the dump where it can, but never a value of the dump. A stopped
run leaves no new file.

The exit codes:

- 0: the new file is complete. Read the warnings on stderr: one of them
  says when the dump looks cut.
- 1: the run stopped.
- 2: the call is wrong. The tool prints its usage.

When the system kills the tool, for example with `kill -9`, a file such as
`wanonymizer-unfinished-1484680050` can stay in the folder of the new file.
It is not complete and holds personal data, so delete it.

## Run the checks

You need a Git checkout of this repository (a source ZIP file is not
enough), Go 1.21 or newer, `make`, and `curl`, and on Linux also a C
compiler such as `gcc`. If your Go is older than the version that
`go.mod` names, it downloads that version by itself. One test of
`make check` needs 2 GB of free disk space for its files.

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

[MIT](LICENSE)
