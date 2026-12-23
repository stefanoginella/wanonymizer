# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/2.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.7.0] - 2026-12-23

A documentation release: a guide to test the tool on a real dump, and the project files for contributors. The tool itself does not change.

### Added

- A new page, `docs/tester-guide.md`, tells how to test the tool on the dump of a real site and report the result with made-up values.
- `CONTRIBUTING.md` tells how to report a problem or an idea, and how to open a pull request.
- `SECURITY.md` tells which problems to report in private, and how.
- The project now has a code of conduct and a pull request template.

## [0.6.0] - 2026-12-23

A documentation release: two new pages each lead you through a whole task, and the tool itself does not change.

### Added

- A new page, `docs/recipes.md`, gives every step from the export to a copy that is safe to open, for six common cases.
- A new page, `docs/plugin-guide.md`, tells how to write rules for a plugin, for one site or as a built-in pack.

### Fixed

- `docs/restored-copy.md` gives the right commands to change the domain: the old ones left a network on the live domain and skipped the tables of most plugins.

## [0.5.0] - 2026-12-23

A documentation release: the README is now a short start page, and the tool itself does not change.

### Changed

- The README is now short: what the tool does, install, a first run, and what stays in the output.
- The reference moved from the README to pages in `docs/`, one per topic.
- A new page, `docs/restored-copy.md`, tells how to turn off email, scheduled tasks, and payments in a restored copy.

## [0.4.0] - 2026-12-23

A privacy and compatibility release: more plugin secrets and payment data leave the copy, and dumps of older MySQL and MariaDB versions are now tested.

### Changed

- For contributors: 143 Go test files and 91 test functions have new names that say what they check, without internal IDs.
- For contributors: the import check now runs with `-run '^Test(MariaDBImport|StrictKey)'`.

### Fixed

- A MySQL dump with a partitioned table no longer stops the run.
- Dumps of MySQL 5.7 and 8.0 and MariaDB 10.6 and 10.11 are now tested and listed in the README.
- A run now also stops on a `CREATE TABLE` filled by a query that starts with `TABLE`, `VALUES`, or `WITH`, or stands in parentheses: its rows are not read.

### Security

- With `--prefix`, the options and sitemeta tables of every other prefix no longer keep plugin secrets, values under secret-like key names, or values that your config removes or empties.
- Stripe: a stored event no longer keeps the number that pays a Boleto, or the bank account that Stripe gives a customer for transfers.
- Subscriptions: the recipients of the "Payment Retry" email now get the run's email.
- PayPal Payments: the driver's license and check number of an eCheck form in the session are now emptied.

## [0.3.3] - 2026-12-22

A privacy fix release: in Contact Form 7 and Gravity Forms entries, a value that is not one of its field's choices now becomes filler.

### Security

- Contact Form 7: a checkbox, radio, or select value that is not in the form's choices, such as text typed in a `free_text` field, now becomes filler.
- Gravity Forms: a value that is not in the field's choices now becomes filler in select, multiselect, checkbox, and in product, option, shipping, and quantity fields with choices.

## [0.3.2] - 2026-12-21

A privacy fix release: Gravity Forms "Other" answers, report and error names, and more WooCommerce, Stripe, and PayPal places no longer leak personal data, secrets, or payment values.

### Fixed

- The WooCommerce and Subscriptions packs now rule the email-verification reset proof, a disconnected WooCommerce.com account, and the CC and BCC of every Subscriptions email.
- The Stripe pack now empties the values that pay a payment, such as voucher numbers and QR data, and legacy Stripe cards.
- The PayPal Payments pack now rules the session's shipping details, checkout form, and card fields.
- With `--strict`, the WooCommerce, Subscriptions, and Stripe option rows that hold no person now stay.
- The README explains why Gravity Forms refuses the copy's `example.com` emails, and names the filter that allows them.

### Security

- A Gravity Forms radio answer typed in the Other choice no longer stays in the copy: a radio value that is no choice of its field becomes filler.
- The reports hide every IPv4 address and every run that looks like a gateway ID in a key name.
- With `--config`, the reports and stop errors mask each always or never entry in a name, and never show its filler.

## [0.3.1] - 2026-12-21

A fix release: multisite dumps no longer leak WordPress secrets, and `--strict` output imports into MariaDB again.

### Fixed

- With `--strict`, a key column with no rule now gets a distinct filler per value, so MariaDB imports the output.
- Where no such filler fits (a bit, date, enum, or number type, a prefix key, or a short column), the run stops with an error naming the table and column.

### Security

- A multisite dump no longer leaks WordPress keys, salts, or the mailbox password: a default run removes them from `wp_sitemeta`, a `--prefix` run from every other prefix's options and sitemeta.

## [0.3.0] - 2026-12-20

A CI release: checks finish sooner, and the tool itself does not change.

### Changed

- CI checks a pull request or a push to main that changes only Markdown in about 2 minutes.
- The full CI checks run the Linux steps side by side, so they take about 13 minutes instead of 23.

## [0.2.0] - 2026-12-20

A docs release: the README now says what the 0.x releases are fit for.

### Changed

- The README says what the 0.x releases fit: a copy of a real dump that stays with you, with the output and reports kept confidential and checked before sharing.

## [0.1.0] - 2026-12-18

wanonymizer now reads only a dump file, plain or gzip, never stdin, so every run makes its first pass and every value gets its full rules. Output to stdout stays.

### Changed

- **Breaking:** a FILE that is no regular file (a pipe, FIFO, directory, device, `/dev` path, `/proc` descriptor, or a link to one) is refused with exit 1, before any read.
- Every run reads the dump twice, so profile and comment names, known users, shop addresses, and form values always get their full rules.
- The README says to unpack an xz, bzip2, zstd, or zip dump to a file first, and how to keep a raw dump on the server in a private folder.

### Removed

- **Breaking:** `wanonymizer anonymize` no longer reads stdin. Give the dump as a FILE, plain or gzip; no FILE, `-`, or an empty FILE is a usage error (exit 2).
- **Breaking:** the JSON report keys `addresses_replaced_before_rules` and `form_values_filled_before_definition` and their text lines, which only stdin runs made non-zero; the report stays at `format: 1`.

## [0.0.1] - 2026-12-16

The first release of wanonymizer: a command-line filter that reads a WordPress SQL dump and writes one without known personal data or keys, which still imports into a blank site.

It ships rule packs for WordPress core, WooCommerce and its extensions, and five form plugins, a project config, and a best-effort sweep of what no rule names. Each run writes a report.

### Added

- `wanonymizer anonymize [FILE]` reads a dump from mysqldump, mariadb-dump, `wp db export`, phpMyAdmin, Adminer, or UpdraftPlus, plain or gzip, from a file or stdin.
- Rules for every WordPress core table, multisite included, also inside PHP-serialized and JSON values: rows are kept, with personal data replaced, emptied, or removed.
- A sweep of what no rule names replaces emails, phones, public IPs, keys, tokens, and known users' values on all CPU cores; `--strict` removes those rows and values instead.
- A WooCommerce 11.3.1 pack for HPOS and legacy orders, with postcodes redrawn so that tax rates and shipping zones still match.
- Packs for WooCommerce Subscriptions, Stripe, PayPal Payments, Memberships, and Bookings; a copy's Subscriptions staging lock stops gateway renewals.
- Packs for Gravity Forms, WPForms, Contact Form 7 with Flamingo, Fluent Forms, and Ninja Forms: each entry value gets a replacement of its field's kind.
- `--config FILE` adds project rules in the pack format, whole-table `keep`, `sweep`, or `empty`, and local always and never word lists; `docs/packs.md` documents them.
- `--locale en|fr|es` picks realistic names, accents kept where the charset allows; `--style synthetic` gives visibly fake values; IPv4 replacements come from `240.0.0.0/4`.
- Each run prints a report on stderr, and as JSON with `--report FILE`, of what it replaced, emptied, kept, swept, and did not check.
- A statement the tool cannot read safely stops the run with exit 1 and a last line that makes an import fail.
- Release archives for macOS, Linux, and Windows on amd64 and arm64, .deb and .rpm packages, and a Homebrew cask, with checksums, attestations, and third-party notices.
- Building from source or with `go install` needs Go 1.27.5 or later.

[0.7.0]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.7.0
[0.6.0]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.6.0
[0.5.0]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.5.0
[0.4.0]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.4.0
[0.3.3]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.3.3
[0.3.2]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.3.2
[0.3.1]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.3.1
[0.3.0]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.3.0
[0.2.0]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.2.0
[0.1.0]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.1.0
[0.0.1]: https://github.com/stefanoginella/wanonymizer/releases/tag/v0.0.1
