---
id: I-001
title: dump anonymizer
status: active
---

## Summary

The first release of wanonymizer: an open-source (MIT) command-line filter in Go that reads a WordPress SQL dump from a file or stdin and writes a dump without known personal data or keys, which still imports into a blank site. It is for WordPress developers, agencies, and support teams who share dumps to debug, investigate, develop locally, or use an LLM.

In this release: a streaming engine that also rewrites inside PHP-serialized and JSON values; rule packs for WordPress core, WooCommerce (HPOS and legacy orders, with shipping and tax rules kept working), four WooCommerce extensions, and five form plugins; a project config in two files (committed rules, and local word lists that are never committed); and a best-effort sweep of tables and keys without a rule, kept by default and emptied with `--strict`, on a phone matcher fast enough for a shop's multi-GB dump; replacement names in English, French, or Spanish (`--locale`), and IP addresses from a pool large enough for a busy shop. Each run writes a report. The tool promises an honest scope and no legal label.

Later initiatives (rows in `roadmap.md`): reversible pseudonymization, companion logs and files, more plugin packs, a WP-CLI or plugin wrapper.

Build order: M-001 guardrails, M-002 the first end-to-end run on `wp_users`, M-003 the WordPress core pack, M-004 the sweep, M-009 a faster phone sweep on a patched copy of the phone library, M-010 replacement names by locale and a wider IP pool, M-005 WooCommerce, M-006 the project config, M-007 and M-008 the plugin packs. All are strict: each touches a sensitive path or a risk of 6 or more. Prior art is in R-001, the GDPR sources in R-002, the name sources in R-005.

## Problem

A WordPress developer, an agency, or a support team needs a copy of a production database to debug, to investigate a fix or a hack, to develop locally, or to give to an LLM. The dump holds customer data, password hashes, and API keys, so sharing it is a privacy and legal risk. The existing tools need a live site, miss WooCommerce HPOS tables, treat serialized values as opaque strings, or delete the customers ([R-001](../../research/R-001-prior-art.md)).

## Outcome

The user pipes a dump through one command and gets a dump that holds no known personal data and no keys, imports into a blank site, and keeps WooCommerce shipping and tax rules working. A report says what was changed and what was removed.

## Scope

In:
- A dump stream filter: SQL dump in (file or stdin), SQL dump out.
- Rule packs for WordPress core, WooCommerce, four WooCommerce extensions, and five form plugins (D-09), in a pack format that others can extend.
- A project config for custom plugins, tables, and columns, with always-anonymize and never-anonymize word lists.
- A best-effort sweep of data that no rule covers.
- Irreversible anonymization.

Out, as roadmap rows:
- Reversible pseudonymization with an encrypted map.
- Companion logs and files (debug.log, WooCommerce logs, Nginx and Apache logs, text, CSV).
- More plugin packs, among them the forms of Elementor and Bricks.
- A WP-CLI command or a WordPress plugin that wraps the tool.
- winget and Scoop packages.

## Approach

A stream filter in Go: it reads a dump statement by statement, rewrites values by the rules of the matching packs, and writes the result. It needs no WordPress and no database, and never writes to one. Replacement values come from a random key made per run, so equal originals get equal replacements in one run, and nothing restores them. A pack is data, not code; the built-in packs and the project config share one format. Data without a rule goes through the sweep. The layout and the boundaries are in `architecture.md`.

## Milestones

| ID | Slug | Type | Rigor | Goal | Scope sketch |
|---|---|---|---|---|---|
| M-001 | guardrails | | | → spec.md | |
| M-002 | users-slice | | | → spec.md | |
| M-003 | wp-core-pack | | | → spec.md | |
| M-004 | sweep | | | → spec.md | |
| M-009 | faster-phone-sweep | feature | strict | The sweep runs several times faster on dumps full of digits, with the same output, so a shop's multi-GB dump does not take hours. | An in-repo copy of `nyaruka/phonenumbers` v2.1.0 under `internal/phonenumbers/` with upstream #286, #287, and our check before the extension regex, each reviewed line by line and its own commit, with a record file of the base and the carried changes (D-14, D-20); a test that it finds the same numbers as the published v2.1.0; matching on all cores, a bounded cache of matches, and the calling code reused (D-15); the weekly upstream-watch workflow (D-19); a committed dump generator and new README speed figures (D-21). Our upstream pull request only on the user's yes. Out: fewer regions, a matcher of our own. |
| M-010 | replacement-values | feature | strict | Replacement names and IP addresses look like a real site's: names of the site's language, with accents where the dump holds them, and distinct IPs on a busy shop. | `uint32` name indexes; US lists regenerated by a committed script from the SSA and Census files; `fr` and `es` lists; a `--locale` flag, `en` by default (D-18, D-22, D-24); accented display, first, and last names where the charset holds them, ASCII logins and emails (D-23); IPv4 from `240.0.0.0/4` after the ddev check, else `198.18.0.0/15` (D-13); the credits in `THIRD_PARTY_NOTICES`; regenerated golden dumps. Out: other locales (a `roadmap.md` row), middle names (D-17). |
| M-005 | woocommerce-pack | feature | strict | A shop's dump comes out without customer data or keys, and the imported shop still calculates shipping and tax. | Rules for HPOS tables and legacy order meta, order addresses, the customer lookup, sessions, API keys, webhooks, payment tokens, download logs, order notes, and Action Scheduler arguments. Tax and shipping tables stay unchanged, and order and customer addresses keep matching their rules: the country and state kept, the postcode swapped for one that matches the same tax rates and shipping zone, the street lines a fixed fake value (D-16). Out: WooCommerce extensions (M-007). |
| M-006 | project-config | feature | strict | A site with custom plugins and tables is covered by a few lines of config, without a new release of the tool. | The committed config file (rules for custom plugins, tables, columns, and keys, in the pack format; a per-table choice to keep, sweep, or empty); the local config file (always-anonymize and never-anonymize word lists) and its gitignore advice; docs on writing a pack and a config. Out: packs loaded from a URL or a registry. |
| M-007 | woocommerce-extensions-pack | feature | strict | Shops with the common paid extensions are covered by rules, not by the detectors alone. | Packs for WooCommerce Subscriptions, the Stripe and PayPal gateway data, Memberships, and Bookings. Out: other gateways and extensions. |
| M-008 | forms-pack | feature | strict | Form entries, the densest personal data outside orders, are covered by rules. | Packs for Gravity Forms, WPForms, Contact Form 7 with Flamingo, Fluent Forms, and Ninja Forms: entries, entry meta, notification settings, and stored keys. Out: the forms of Elementor and Bricks (a roadmap row). |

## Open questions

- M-009: Does the run use all cores always, or take a flag for the number of workers?
- M-009: How large may the cache of matches grow, and is it counted in the memory tests?
- M-010: Does an IPv4 address outside a UNIQUE column still come from the documentation ranges first, or from `240.0.0.0/4` only?
- M-010: Is `--locale` with `--style synthetic` a usage error, or allowed and without effect?
- M-005: Are order dates and totals kept?
- M-005: What does a city become when no tax rate names a city: emptied, or a fixed fake value? When a rate names one, a city that matches the same rate (D-16).
- M-005: Which postcode replaces one that no tax or shipping rule names: a fixed valid postcode of its country, or the original cut to the part that the rules match on?

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The tool is a dump stream filter: a SQL dump in, an anonymized dump out | The user's choice (2026-11-27). It also covers a dump that someone already handed over, runs on the server so raw data need not leave it, and cannot damage a live database | A WP-CLI command or plugin inside WordPress: code on production, and no help for an existing dump. A database connection: a second server that first holds the raw data |
| D-02 | This release has the project config and the best-effort sweep. Reversible pseudonymization and companion logs are later initiatives | The user's choice (2026-11-27): every site has custom tables, and "no personal data, no keys" needs the sweep on a site with an unsupported plugin | All four in one release: more than one release of work |
| D-03 | The project config is two files: one that can be committed (rules for custom plugins, tables, columns), and a local one that is never committed (the always and never word lists, and other values that can be sensitive) | The user's request (2026-11-27): the word lists can hold personal data | One config file: a commit would publish the word lists |
| D-04 | The tool is open source, for WordPress developers, agencies, and support teams | The user's choice (2026-11-27): others add rule packs, and users can audit code that handles personal data | A private tool: no outside packs. A commercial product: licensing and billing work |
| D-05 | Go 1.27, with a new engine | The user's choice (2026-11-27). A prebuilt binary needs no runtime on a shared host; no existing engine has serialized-aware rewriting, deterministic pseudonyms, and detection together (R-001) | PHP: slower on big dumps, bound to the host's PHP. Rust: fewest contributors. A fork of Dekode's tool: GPL-3.0, and most of its core rewritten |
| D-06 | MIT license | The user's choice (2026-11-27): the fewest limits to embed the tool, and GPL-compatible for a later WP-CLI package or plugin | GPL-2.0-or-later: some companies avoid it. Apache-2.0: not compatible with GPL-2.0-only code |
| D-07 | A whole table that no pack or config covers is swept and kept: detectors rewrite what they recognise, the rest stays, and the report names the table. `--strict` empties such tables instead | The user's choice (2026-11-27): a fuller site by default | Empty by default (the recommended option, after R-002 para 36 and wp-anonimyzer): data of unsupported plugins missing until a config line. Keep unchanged: leaks by default |
| D-08 | The tool promises an honest scope: the docs and the run report say what was replaced, removed, and emptied, and the risk that stays. No "GDPR-compliant" or "anonymous" label | The user's choice (2026-11-27), after EDPB Guidelines 02/2026 para 40 and the enforcement cases (R-002). It replaces the "GDPR-compliant" wording of the input | "Anonymous by the EDPB criteria" as the design target: less realistic data by default. A "GDPR-compliant" label: a claim the tool cannot back |
| D-09 | Plugin packs of this release: WooCommerce extensions (Subscriptions, Stripe and PayPal gateway data, Memberships, Bookings) and forms (Gravity Forms, WPForms, Contact Form 7 with Flamingo, Fluent Forms, Ninja Forms) | The user's choice (2026-11-27): the plugins most shops run, and the densest personal data outside orders | Also email, security, and log plugins, EDD, LMS, membership, community, and the forms of Elementor and Bricks: more than one release; they are roadmap rows |
| D-10 | Tests are unit tests (with property tests) and golden dumps with canary values. No real import into WordPress in CI for now; the user tests the import by hand on a local WordPress | The user's choice (2026-11-27): "for now", to re-evaluate later (a deferred row in `roadmap.md`) | A real import into WordPress with WooCommerce in Docker, in CI (the recommended option): slower CI, and fixtures to maintain |
| D-11 | The 7 non-negotiables and the sensitive paths of `constitution.md`, as proposed: the engine, the rewriter, the pseudonym code, the sweep, the packs, and the CI and release files | The user's choice (2026-11-27): a defect in these paths leaks personal data or breaks a dump, and the output does not show it | Only the engine, the pseudonym code, and the release files as sensitive: cheaper, with less review where a miss leaks |
| D-12 | Hosted on GitHub with GitHub Actions. Each release has binaries for macOS, Linux, and Windows with checksums, a Homebrew tap, `go install`, and .deb and .rpm files | The user's choice (2026-11-27): the package files cost a few config lines | winget and Scoop now: a pull request to Microsoft's repo per release, and two more channels that can fail a release; they are a roadmap row. Binaries and Homebrew only: no Linux package files |
| D-13 | IPv4 replacements come from a pool far larger than the 768 addresses of the documentation ranges: `240.0.0.0/4` (about 268M addresses, reserved, never assigned), after a check on the ddev import that WordPress, WooCommerce, and the common plugins accept such an address, else `198.18.0.0/15` (131,072). The sweep keeps an address of the pool as it keeps the documentation ranges, and a UNIQUE column counts a kept address as taken. It changes M-003 D-07 | The user's choice (2026-12-07): with 768 addresses, a shop with 500k distinct customer IPs gets about 650 customers per address, so IP-based behavior (fraud checks, rate limits, orders from one IP) cannot be debugged on the copy | Keep the 768 addresses: no distinct IPs on a busy shop. `198.18.0.0/15` only: about 4 customers per address on the same shop. `100.64.0.0/10`: internet providers give it to real customers (carrier-grade NAT) |
| D-14 | The phone matcher becomes an in-repo copy of `github.com/nyaruka/phonenumbers/v2` v2.1.0 under `internal/`, with its MIT notice: upstream pull requests #286 (anchored regex lookups) and #287 (`FindNumbersInRegions`) and our own check before the extension regex, each after a line-by-line review, each its own commit, recorded with the base version in a file next to the copy. Our fix goes upstream as a pull request, opened only on the user's yes. The tool returns to the published module once upstream holds every carried change | The user's choice (2026-12-07). The session's profile of a generated 200 MB phone-dense dump: 76% of the CPU in the matcher, 24% in its extension regex. #286 and #287 merge onto v2.1.0 without a conflict, and the library's tests and race tests pass (one `regexcache` test fails on a second run, as on v2.1.0 itself, fixed by upstream #290); #287 cut a 15-region match by 16% to 45% in a micro benchmark. Upstream accepts no feature that Java libphonenumber lacks (its README), so #287 may stay ours | A `replace` line in `go.mod`: `go install …@latest` refuses a module with one, and the README offers it. A fork published as its own module: another public repository to maintain. Waiting for upstream: no date |
| D-15 | The phone detector gets four speed-ups together: matching on all CPU cores with the output identical to one core, a bounded in-memory cache of the matches of a text seen before (post revisions repeat their content), the calling code that detection read reused instead of a second parse in a phone-hinted value, and the patched copy of D-14. The 15 regions of M-004 D-05 stay, each one run | The user's choice (2026-12-07). The run is single-threaded today, and a run of digits that is no phone pays for all 15 regions (150 to 170 µs) | A filter that skips a region whose number rules cannot match: declined by the user. A matcher of our own: less accurate, and the numbering rules of every country to maintain |
| D-16 | WooCommerce addresses (M-005): the country and the state are kept; the postcode is swapped for one that matches the same tax rates and shipping zone and is valid for its country; the street lines get a fixed fake value | The user's choice (2026-12-07). Today the sweep empties postcodes, cities, and street lines by their names, so postcode and city rules stop matching, and WooCommerce requires a first address line | Keep the postcodes: a UK postcode covers about 15 households, close to identifying a person. Empty them: postcode rules stop matching |
| D-17 | No middle names: a realistic name stays First Last | The user's choice (2026-12-07): WordPress and WooCommerce have no middle-name field, and `first_name` and `last_name` split the display name at its first space | A middle-name list: realism that no field shows, and longer logins |
| D-18 | The realistic name lists are regenerated from published files by a committed script, about 1,000 given names and 1,000 surnames per list, and a `--locale` flag picks the lists of one locale for the whole run. The name indexes become `uint32` (the memo of a user stays 24 B: the session measured both with `unsafe.Sizeof`) | The user's choice (2026-12-07): `names.go` says its 304 given names and 349 surnames were picked from memory, not from the files; a shop outside the US gets US names | Regenerate the US lists only: a reproducible source, but US names everywhere. Keep the lists: about 106k combinations and an unchecked source |
| D-19 | A weekly scheduled GitHub Actions workflow compares the upstream state of `nyaruka/phonenumbers` (the carried pull requests and its releases) with the record file next to the copy (D-14), and opens or updates one issue when something changed; it uses only `GITHUB_TOKEN` with `issues: write` | The user's choice (2026-12-07): Dependabot does not see a copy inside the repo | A manual-action row checked at each release: easy to forget between releases. A scheduled Claude task: agent runs, outside the repo's CI |
| D-20 | The in-repo copy of the phone library is a sensitive path of `constitution.md` | The user's choice (2026-12-07): a defect there makes the sweep miss phone numbers, as a defect in `internal/sweep/**` does | Not sensitive: cheaper reviews of upstream syncs, less review where a miss leaks |
| D-21 | A committed generator writes a synthetic dump of a chosen size and mix (`mail.test` emails, 555 numbers), so speed is measured before and after a change on the same input | The user's choice (2026-12-07): the generator of the M-004 D-13 measurements is not in the repo, and this session had to write a new one | A local generator per session: each measurement starts by writing one again |
| D-22 | The locales of this release are `en` (the US lists), `fr`, and `es`; each source gets its credit line in `THIRD_PARTY_NOTICES` | The user's choice (2026-12-07): only France (INSEE, Licence Ouverte 2.0) and Spain (INE, CC BY 4.0) publish both lists under a licence that allows shipping them, at high confidence ([R-005](../../research/R-005-name-sources.md)) | Also `en-GB` and `en-IE`: official given names with US or Irish surnames, mixed sources. Also `it` and `de`: only city lists or unconfirmed licences (R-005) |
| D-23 | A realistic display name, first name, and last name keeps its letters outside ASCII (José, Hélène, Núñez) where the dump's charset holds them, and takes the ASCII form of each letter that it does not hold; logins, slugs, and emails stay ASCII. Lengths count characters | The user's choice (2026-12-07): accented names help when working on the UI of a site in another language. WordPress dumps are `utf8mb4` by default since WordPress 4.2, and the dump reader already reads the connection charset | ASCII only (the recommended option): safe in every charset, as `names.go` keeps it today, but no accents to test a UI with. Names with such letters left out: the lists lose their most common names |
| D-24 | Without `--locale`, a run uses `en`, as today | The user's choice (2026-12-07): a run without the flag stays predictable | The site language of the dump (the `WPLANG` option), `en` when unknown: automatic, but one more rule, and the output changes with a site setting |

## Risks

The risk table with its protections is in `testing.md`. Risks of this initiative only:

- The tokenizer meets a dump dialect that it does not know: M-002 fixes the supported dialects, and a parse error stops the run.
- No real import runs in CI (D-10), so a dump that parses but breaks WordPress can pass the tests: the user imports by hand at each UAT, and a deferred row asks again at M-005.
- Sweep-and-keep is the default (D-07), so a detector miss in a table without a rule ships personal data: the report names every swept table, and `--strict` empties them.
- All 10 milestones are strict, which costs agents and time: the user can set a pack milestone to lean in `define`.
