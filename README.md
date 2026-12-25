# wanonymizer

wanonymizer is a command-line tool for WordPress developers, agencies,
and support teams who need a copy of a real site to debug or develop
locally. It reads a SQL dump of the site and writes a new dump, in which
the personal data and the keys that it finds are replaced or removed.
You import the new dump into a blank site.

```sh
wanonymizer anonymize dump.sql -o out.sql
```

A few values of a small made-up dump, before and after this command:

| Value | In `dump.sql` | In `out.sql` |
|---|---|---|
| a user's name | `Ada Example` | `Ted Hester` |
| the user's email | `ada@mail.test` | `ted.hester.bztg@example.com` |
| the billing street | `12 Sample Road` | `1 Example Street` |
| `acme_api_key`, a plugin's option | `not-a-real-key-either` | (empty) |
| a message in a plugin's table | `Please call Ada at (201) 555-0123.` | `Please call Ada at (300) 826-1749.` |

The last row also shows a limit: the name in the message stays (see
[What stays in the output](#what-stays-in-the-output)).

The tool works offline, and never writes to a database or to its input
file. The 0.x releases fit a copy of a real dump that stays with you, to
debug or develop locally. A 0.x release can still change its flags and
its output, as the [changelog](CHANGELOG.md) marks.

## What it changes

- Rules replace, empty, or remove the personal data and the secrets of:
  - [WordPress core](docs/core.md), also on a multisite network;
  - [WooCommerce](docs/woocommerce.md) and five of its extensions:
    Subscriptions, Stripe, PayPal Payments, Memberships, and Bookings;
  - [five form plugins](docs/forms.md): Gravity Forms, WPForms,
    Contact Form 7 with Flamingo, Fluent Forms, and Ninja Forms.
- [The sweep](docs/sweep.md) reads the data that has no rule, such as
  the tables of other plugins, and most values that a rule keeps, such
  as post content. It replaces emails, phone numbers, public IP addresses,
  and values of known users. It cuts out the tokens of known providers, the
  credentials of authorization headers, and the secrets in links. It also
  uses the names of columns and keys (`acme_api_key`). The rest stays.
- [`--strict`](docs/usage.md#anonymize) removes the data that no rule
  names, instead of sweeping it. The copy then lacks, for example, the
  settings of other plugins.
- [A project config](docs/usage.md#the-project-config) adds rules for
  your own plugins and tables, and lists words to replace everywhere.

## Install

- macOS, with Homebrew:
  `brew install --cask stefanoginella/tap/wanonymizer`
- Debian and Ubuntu: download the `.deb` file for your CPU from the
  [releases page](https://github.com/stefanoginella/wanonymizer/releases),
  then run `sudo apt install ./wanonymizer_<version>_linux_<cpu>.deb`.
- Fedora, RHEL, and other RPM systems: download the `.rpm` file from the
  same page, then run
  `sudo dnf install ./wanonymizer_<version>_linux_<cpu>.rpm`.
- Windows (`.zip`), and macOS or Linux without a package (`.tar.gz`):
  download the archive from the same page, unpack it into an empty
  folder, and put the binary on your `PATH`.
- From source, with Go 1.27.5 or later:
  `go install github.com/stefanoginella/wanonymizer/cmd/wanonymizer@latest`

[Install](docs/install.md) has the commands to unpack an archive and to
verify a download. It also tells how to run a binary that you downloaded
on macOS, which blocks it at first because it is not signed.

## A first run

Each command runs in another place, as its comment says:

```sh
wp db export ~/dump.sql                    # on the server of the real site
wanonymizer anonymize dump.sql -o out.sql  # on your machine
wp db import out.sql                       # in the folder of a blank site
```

Export to a folder outside the web root, so that the web server cannot
serve the raw dump, and copy the file to your machine. The blank site
needs the same table prefix as the real one, and the files of the
plugins and the theme that the copy needs. Do not open the site yet:
first read [Before you start the copy](#before-you-start-the-copy).

The run prints a report on stderr, here a part of it for the dump above:

```text
users table wp_users: 2 rows
  replaced: user_login, user_pass, user_nicename, user_email, user_url, display_name
  emptied: user_activation_key
  kept: ID, user_registered, user_status
  ...
swept table wp_acme_leads: 2 rows; values changed: 0 email, 1 phone, 0 IP, 0 token, 1 known user, 1 name hint
not checked by this run:
  ...
  - The sweep does not find the login, display name, or URL of a known user inside longer text: it replaces only a whole value equal to one.
```

A `swept table` has no rules: only the counted values changed, and every
other value is still there. The lines under `not checked by this run`
tell what to check yourself (see [The report](docs/report.md)).

The tool reads a dump file, plain or gzip, of MySQL 5.7, 8.0, 8.4, or
9.x, or of MariaDB 10.6, 10.11, 11.4, or 11.8. It does not read stdin:
it refuses `-` as the file, a pipe, and any path under `/dev`. When it
meets a statement that it does not read, it stops with an error and
writes no `out.sql` (see [The input](docs/input.md)). Unpack an xz,
bzip2, zstd, or zip dump to a file first, for example:

```sh
unxz -k dump.sql.xz
```

When the raw dump must not leave the server, install the tool there. Run
it in a private folder outside the web root, and copy only the output:

```sh
mkdir -p -m 700 ~/wanonymizer
wp db export ~/wanonymizer/dump.sql
wanonymizer anonymize ~/wanonymizer/dump.sql -o ~/wanonymizer/out.sql
rm ~/wanonymizer/dump.sql
```

## Before you start the copy

The output still holds the site's scheduled tasks, its active plugins,
and its live domain. So a copy that starts can send email, call a
payment service, or send a request to the live site. Do step 1 before
you open a page of the copy, and before any other `wp` command that
loads WordPress, such as the `wp search-replace` of step 2:

1. [Turn off email, scheduled tasks, and payments](docs/restored-copy.md#turn-off-email-scheduled-tasks-and-payments).
   The page gives the exact lines, and what they do not stop. Its last
   step, for payment plugins, comes after the import and the plugin files.
2. [Change the site domain](docs/restored-copy.md#the-site-domain).
3. [Set a password](docs/restored-copy.md#logging-in-after-an-import)
   for a user. No password of the dump works in the copy, unless your
   project config takes the users table whole.

A password-protected post opens with the password `wanonymizer-post`.

## What stays in the output

Treat the output and the reports as confidential. These stay:

- Names, street addresses, and other text without a pattern, in post
  content, messages, and plugin data (see
  [What the sweep does not find](docs/sweep.md#what-the-sweep-does-not-find)).
- Most data of the plugins and themes without rules, as they get only
  the sweep (see [What has no rules yet](docs/sweep.md#what-has-no-rules-yet)).
- The [site domain](docs/restored-copy.md#the-site-domain), in settings,
  links, and content.
- [Dates](docs/core.md#the-dates-that-stay), user IDs,
  [order totals](docs/woocommerce.md#the-risk-that-stays-in-a-shop), and
  [gateway IDs](docs/woocommerce.md#the-risk-that-stays-with-the-extensions),
  such as a Stripe customer ID. Together with other records, they can
  still point to a person.
- In [form plugins](docs/forms.md#the-risk-that-stays-with-the-form-plugins),
  the choices and dates of an entry, such as a date of birth, and the
  text that an admin typed into the form itself.
- Files outside the dump, such as
  [form uploads](docs/forms.md#the-risk-that-stays-with-the-form-plugins).
  The tool does not read them.

Check the output and the report before anyone else gets them, such as an
agency, a support team, or an LLM service. The tool is not a legal
assessment: whether a changed dump is fit to share with a given
recipient stays your decision.

## Documentation

In a release archive, the links to `docs/`, to `CHANGELOG.md`, and to
`CONTRIBUTING.md` do not work. Read these pages at
https://github.com/stefanoginella/wanonymizer.

- [Install](docs/install.md): how to install and verify a download.
- [Recipes](docs/recipes.md): every step to a safe copy, in six cases.
- [Usage](docs/usage.md): the flags, exit codes, speed, and config files.
- [The input](docs/input.md): the dumps it reads, and what stops a run.
- [WordPress core](docs/core.md): the changed tables, and the new names.
- [WooCommerce](docs/woocommerce.md): the changes in a shop and in five
  extensions, and the risk that stays.
- [Form plugins](docs/forms.md): the same for five form plugins.
- [The sweep](docs/sweep.md): what it finds, and what it does not find.
- [The report](docs/report.md): what the text and the JSON report list.
- [A restored copy](docs/restored-copy.md): safe start, domain, and login.
- [Test the tool](docs/tester-guide.md): on a real dump, step by step.
- [Write rules for a plugin](docs/plugin-guide.md): for a site or a pack.
- [Packs and the project config](docs/packs.md): every key of the rule
  files, with examples.
- [Development](docs/development.md): how to build and check the tool.
- [Contribute](CONTRIBUTING.md): report a problem, or change the tool.

## License

[MIT](LICENSE). [`THIRD_PARTY_NOTICES`](THIRD_PARTY_NOTICES) holds the
notices of the code and lists compiled into the binary (see
[Code and lists in the binary](docs/development.md#code-and-lists-in-the-binary)).
