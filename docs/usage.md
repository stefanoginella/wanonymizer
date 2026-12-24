# Usage

This page holds the command line of wanonymizer: the `anonymize` command
with its flags, the exit codes, the speed and the memory of a run, and
the two files of the project config.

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

## anonymize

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

[The input](input.md) tells which dumps FILE can hold, what the tool
refuses as FILE, and what a run stops on.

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
  (see [Realistic names](core.md#realistic-names)). `synthetic` makes the
  replaced data easy to see, all in ASCII: `User k7q2`, `user-k7q2`,
  `user-k7q2@example.com`. In both styles a display name never equals
  the row's own original: where a short column cuts `User k7q2` to the
  original, such as `User`, it becomes `U k7q2` or `k7q2`, cut to fit.
- `--locale en|fr|es`: the language of the realistic names, and of the
  logins, slugs, emails, and URLs built from them: `en`, the default,
  `fr`, or `es` (see [Realistic names](core.md#realistic-names)). With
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
  [How a dump table gets its rules](packs.md#how-a-dump-table-gets-its-rules)).
  Every other row is kept and swept.
  The sweep reads the name of a key that no built-in rule
  names, so it empties the value of `acme_api_key` (see
  [Name hints](sweep.md#name-hints)). The report counts the removed rows under
  the table without a rule, and each value that a rule changes there as
  a name hint. A value that the rule of one of its fields cannot read is
  emptied too: the report counts it as an unreadable value, by table and
  column and not by key, and not as a name hint. Add `--strict` to
  remove every row of these tables. The
  comment authors of `wp_2_comments` get names of their own (see
  [The first pass and the names](core.md#the-first-pass-and-the-names)), and only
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
  for a free filler (see [The sweep](sweep.md)). The values with a
  rule are still swept: a value that a rule keeps, such as post
  content, as without the flag. The report counts the rows removed and
  the values emptied.
- `-h`, `--help`: print the usage of `anonymize` to stdout.

## Exit codes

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

## Speed and memory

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
[The first pass and the names](core.md#the-first-pass-and-the-names)), and each
distinct email address that the sweep replaces, about 600 B to 800 B
each, which the run keeps so that equal addresses get equal
replacements and no two get the same one. So a dump with a million
distinct emails in plugin data needs about 0.6 GB to 0.8 GB more. It
also grows with the replacements in the columns that a `PRIMARY KEY` or
a `UNIQUE` key holds, as no two may be equal there: each distinct
[filler](sweep.md#the-sweep), phone number, and IP address takes about
200 B to 300 B, and a filler about 150 B more in a column, or under a
key prefix, of less than 16 characters. Each table with rows to which an
`ALTER TABLE` adds such a key takes about 30 B, and 4 B for each column
of these keys. In a shop, the memory also grows with
what the first pass reads: the rows of the tax and shipping rules, the customer of each order, and each user's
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

## The project config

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
lists. [Packs and the project config](packs.md) documents every
key of both files and of the pack format, with examples.
