# wanonymizer

> **Status: the 0.x releases fit a developer copy.** Use a release on
> a copy of a real dump that stays with you, to debug or develop
> locally. Treat the output and the reports as confidential, and check
> both before anyone else gets them, such as an agency, a support
> team, or an LLM service: the sweep leaves names, street addresses,
> and other text without a pattern (see
> [What the sweep does not find](docs/sweep.md#what-the-sweep-does-not-find)). A 0.x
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
without a pattern stay (see [The sweep](docs/sweep.md)). `--strict`
removes instead what no rule names. Each password-protected post gets
the password `wanonymizer-post`. A second pack has rules for
WooCommerce 11.3.1: its orders, customers, addresses, sessions, keys,
and settings (see
[What a run changes in a WooCommerce shop](docs/woocommerce.md#what-a-run-changes-in-a-woocommerce-shop)).
Five more packs have rules for WooCommerce Subscriptions, Stripe,
PayPal Payments, Memberships, and Bookings (see
[What a run changes with the WooCommerce extensions](docs/woocommerce.md#what-a-run-changes-with-the-woocommerce-extensions)).
Five more have rules for the form plugins Gravity Forms, WPForms,
Contact Form 7 with Flamingo, Fluent Forms, and Ninja Forms: each
entry value by the type of its field, and their settings and secrets
(see
[What a run changes with the form plugins](docs/forms.md)).
Rules for other plugins and extensions are planned, not shipped; a
project config adds the rules of your own plugins and tables (see
[The project config](docs/usage.md#the-project-config)). See
[What has no rules yet](docs/sweep.md#what-has-no-rules-yet).

## Usage

```sh
wanonymizer anonymize dump.sql -o out.sql
```

It reads a dump file, plain or gzip. It does not read stdin: it refuses
`-` as FILE, a pipe, and any path under `/dev`. Unpack an xz, bzip2,
zstd, or zip dump to a file first, such as with `unxz -k dump.sql.xz`:

```sh
unxz -k dump.sql.xz
```

When the raw dump must not leave the server, make the dump and run the
tool there, in a private folder outside the web root, and copy only the
output:

```sh
mkdir -p -m 700 ~/wanonymizer
wp db export ~/wanonymizer/dump.sql
wanonymizer anonymize ~/wanonymizer/dump.sql -o ~/wanonymizer/out.sql
rm ~/wanonymizer/dump.sql
```

## Before you start the copy

Turn off outgoing email, scheduled tasks, and payments before you open
a page of the copy, and before the first `wp` command that loads
WordPress, such as `wp search-replace`. The output still holds the
site's scheduled tasks, its active plugins, and its live domain, so a
copy that starts can send email, call a payment service, or send a
request to the live site. In this order:

1. [Turn off email, scheduled tasks, and payments](docs/restored-copy.md#turn-off-email-scheduled-tasks-and-payments):
   the exact lines, and what they do not stop.
2. [Change the site domain](docs/restored-copy.md#the-site-domain).
3. [Set a password](docs/restored-copy.md#logging-in-after-an-import), as
   no password of the dump works in the copy.

## Documentation

- [Install](docs/install.md): each way to install the tool, how to
  verify a download, and the unsigned binaries on macOS.
- [Usage](docs/usage.md): the `anonymize` command with all its flags,
  the exit codes, the speed and memory, and the project config.
- [The input](docs/input.md): the dumps that the tool reads, and what a
  run stops on.
- [WordPress core](docs/core.md): what a run changes in the core tables,
  and where the new names come from.
- [WooCommerce](docs/woocommerce.md): what a run changes in a shop and
  in the data of five extensions, and the risk that stays.
- [Form plugins](docs/forms.md): what a run changes in the data of five
  form plugins, and the risk that stays.
- [The sweep](docs/sweep.md): what the sweep finds in the values that no
  rule changes, and what it does not find.
- [The report](docs/report.md): what the text and the JSON report list.
- [A restored copy](docs/restored-copy.md): how to turn off email,
  scheduled tasks, and payments, the site domain, and how to log in
  after an import.
- [Packs and the project config](docs/packs.md): every key of the pack
  format and of the project config, with examples.
- [Development](docs/development.md): how to build and check the tool.

## License

[MIT](LICENSE). [`THIRD_PARTY_NOTICES`](THIRD_PARTY_NOTICES) holds the
notices of the code and lists compiled into the binary (see
[Code and lists in the binary](docs/development.md#code-and-lists-in-the-binary)).
