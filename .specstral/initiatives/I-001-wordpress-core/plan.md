---
id: I-001
title: wordpress core
status: active
---

## Summary

A new code base for wanonymizer, a command-line tool that reads a SQL dump of a WordPress site and writes a new dump with the personal data and secrets replaced or removed. This first release (0.9.0) covers WordPress core only, on a single site and on a multisite network. The old code base (0.8.2) is a reference, not the base.

The tool uses rules first, then finds the values that the rules collected everywhere else in the dump, then runs a small fallback sweep. A table without a rule is emptied, so the user can share the copy after reading the report. Work is measured by two counts on real test sites: planted values that stay, and checks that fail in the WordPress copy. WooCommerce and the other plugins follow in later initiatives.

## Problem

- A copy of a production database is the fastest way to debug a WordPress site, but it holds customers, password hashes, and keys, so handing it to an agency, a support team, or an AI service is a risk.
- Version 0.8.2 did not reach its goal. Its sweep of data without rules had an open goal (find personal data in any text), so each fix led to new findings.

## Outcome

- For each core test site, two counts are zero: the planted values that stay in the output, and the checks that fail in a WordPress copy that runs on the output.

## Scope

In:

- Test sites built by scripts, and a check program that gives the two counts.
- The dump reader and writer, the core pack, the pass for known values, multisite, and the fallback sweep.

Out:

- WooCommerce and every other plugin pack: the next initiatives.
- Windows, UpdraftPlus dumps, and .deb and .rpm files.
- Reversible pseudonymization, and log, Markdown, text, and CSV files: later.

## Approach

- Rules first, then known values, then a small fallback sweep. The packs are the main mechanism.
- Known values: collect the logins, emails, names, and IP addresses from the places that rules name, then replace the same values everywhere else in the dump.
- The dump facts, the lessons, and what to reuse from the old repository are in [R-001](../../research/R-001-old-project-lessons.md).

## Milestones

| ID | Slug | Type | Rigor | Goal | Scope sketch |
|---|---|---|---|---|---|
| M-001 | guardrails | guard | strict | The later milestones run under automated checks from their first commit. | Go module, `make check`, GitHub Actions on Linux and macOS, a release dry run for the four targets, the MIT license, a tool that prints its version. The test suite runs in CI, not in a pre-commit hook. Out: a real release, the Homebrew token. |
| M-002 | core-site | feature | strict | The project can measure a copy: a real WordPress core site with known planted values, and a program that gives the two counts. | The script of the single core site, its list of planted values (unique ones and common words), its committed exports from the five tools; `cmd/sitecheck` and `make sites`: count the planted values, import, start WordPress without network access, check a login and pages. On an unchanged export it finds every planted value. Out: multisite, plugins, the cell-by-cell compare. |
| M-003 | first-copy | feature | strict | A user runs one command on a dump and gets a dump with an anonymized users table that imports. | The stream reader and writer (plain and gzip, charsets, unique keys in `CREATE TABLE` and `ALTER TABLE`, column lengths, a stop on an unknown statement), the run key, the replacements of D-07, rules for the users table. With no rule, the output equals the input, for the site exports and the dump fixtures of the old project. Out: the other tables, UpdraftPlus. |
| M-004 | core-pack | feature | strict | A single core site is covered by rules, and the user sees in a report what happened to all other data. | The pack format and its loader, the pack for all core tables of a single site, values inside serialized and JSON data, the report as text and JSON, emptied tables without a rule, a cell-by-cell compare in `cmd/sitecheck`. Out: network tables, known values in other places, the project config. |
| M-005 | known-values | feature | strict | A person that the rules found is replaced everywhere in the dump, also in texts, options, and keys. | The first pass that collects the values, whole-word matching, the rules for short and common words, one replacement per value, memory and time measured on a dump with very many users. Out: the fallback sweep, values that only a table without a rule holds. |
| M-006 | multisite | feature | strict | A multisite network gives a copy with both counts at zero. | The network test site and its exports, rules for the network tables (also the keys and salts in `sitemeta`), several prefixes with one shared users table. Out: a copy of only one site of the network. |
| M-007 | config-and-dry-run | feature | strict | The user sees before the run which data has no rule, and handles a custom plugin with a few lines of config. | The project config in the pack format (keep or empty a table, a rule for a column, an option, or a key), `--dry-run`, the active plugins without a pack, the config lines that keep a table. Out: always and never word lists, a separate inspect command. |
| M-008 | fallback-sweep | feature | strict | Unknown options, keys, and kept tables lose the values that have a fixed format or a clear field name. | The fixed list of formats and name hints, one goal per place (options: do not break the site; kept tables: do not leak), the cut after `Authorization:`, a small custom plugin on the core site that gives unknown data. Under 3,000 lines. Out: reading code inside texts, any format that is not on the list. |
| M-009 | real-exports | feature | strict | The tool works on the 9 private real exports, not only on made-up sites. | Runs with counts only (D-13), the import of each output, the cell-by-cell compare, the limits of D-22, each finding fixed with a made-up case or listed as a known limit. Out: rules for plugins, new detectors without a failing export. |
| M-010 | docs | docs | lean | A new user can install the tool, make a copy, and start it safely. | README, usage, the pack and config format, the known limits, how to start a copy (email, scheduled tasks, payments, domain, a new password). Out: a website, docs for plugin packs. |

## Open questions

- M-002: Which versions of WordPress, MySQL, and MariaDB does the core site use, and which of them does each export tool export?
- M-002: Which people, comments, posts, and secrets does the script plant, and is there a case with latin1 tables?
- M-005: Does a known value also match in other letter case, and from which length is a login long enough to be replaced everywhere?
- M-008: Which formats and name hints are on the fixed list?
- M-009: Where do the real exports live on the computer, and how does the check program get their path?

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | A new code base in a new repository; 0.8.2 is only a reference | The owner's choice: the work on the old code went in circles | Continue from the old code, as three reviews advised |
| D-02 | The first release covers WordPress core only, multisite included | The owner's step 2; two counts at zero give a clear end | Add WooCommerce, or WooCommerce and forms, to the first release |
| D-03 | One Go binary, with packs as YAML data; it runs mostly on local machines | The old version read 3.5 GB in 154 s with at most 469 MB of memory | Rust; a PHP WP-CLI package |
| D-04 | The first version is 0.9.0 | The tags v0.0.1 to v0.8.2 used the same Go module path, and the public Go module service can keep them for good | 1.0.0: promises stable formats; 0.1.0: `go install` can fail |
| D-05 | The user can share the copy after reading the report. A table without a rule keeps its CREATE TABLE and loses its rows; one config line keeps them. An option or key without a rule stays, cleaned by the known values and the fallback sweep | A name that only a plugin table holds cannot be found; most plugin settings are in options | Keep all rows, for a private copy only; a second mode with a flag |
| D-06 | A known value is replaced everywhere, with one replacement per value, also in plugin options, keys, and kept tables | The user's step 2; detectors never find a name in a text | Replace only in places that a rule names |
| D-07 | A replacement is made of invented words. It keeps the structure (words, email, IP version, digits and signs of a phone number) and about the length of the original (within about 3 characters), with a minimum length (about 6) and never more than its column allows. Emails use `example.com` | The user's choice: layouts stay close, and no name lists are needed | Realistic names per language; a marker such as `Name-4f7k` with no length rule |
| D-08 | The seven rules of the old constitution stay. The key per run is never stored; a later reversible mode needs its own decision to change that rule | They protect the user's raw data | Drop some of them |
| D-09 | Four working rules: two counts at zero, the stop rule, the rules for short names, and a fallback sweep with a fixed list under about 3,000 lines in total, tests not counted | Without them, the new code goes in circles like the old one | The line limit only as a goal |
| D-10 | The pre-flight step is a dry run of the normal command (`--dry-run`): the same report and no output dump. The report lists the emptied tables with their rows, the options and keys without a rule, the active plugins without a pack, and the config lines that keep a table | One code path, so the dry run and the real run cannot differ | A separate, faster `inspect` command |
| D-11 | The test sites run on Docker with the official images (WordPress, WP-CLI, MySQL, MariaDB, phpMyAdmin, Adminer) | The same scripts run locally and in GitHub Actions, with any database version | DDEV |
| D-12 | The small exports of the core sites are committed, compressed, as test fixtures | Tests run without Docker, and git shows a change in an export | Build them for each test run |
| D-13 | An agent may run the tool and the check program on the real exports. The programs print only counts, table names, and column names; the agent never opens an export. A finding is shown again with made-up data before its fix | The test of 2026-12-23 worked this way and found 11 problems in one day | Only the user runs them; no real exports in this release |
| D-14 | The release targets are macOS and Linux, on amd64 and arm64 | The user's choice: fewer checks | Windows too, as in the old project |
| D-15 | Users install from GitHub Releases, Homebrew (`stefanoginella/homebrew-tap`), or `go install` | Mostly local use | .deb and .rpm files |
| D-16 | The license is MIT | The old project used MIT, so its parts can be reused | GPL-2.0 or later; Apache-2.0 |
| D-17 | The test sites export with mysqldump, mariadb-dump, `wp db export`, phpMyAdmin, and Adminer. UpdraftPlus is out of this release | The first four cover the 9 real exports; the user wants Adminer tested on a real site | Adminer and UpdraftPlus only through old made-up dumps; all six on real sites |
| D-18 | No old password works in the copy; the docs show how to set one with WP-CLI | A shared copy then holds no working password | A flag that sets one password for all users |
| D-19 | The text of posts and comments stays, cleaned by the known values and the fallback sweep; rules remove private parts such as post passwords and privacy requests | Most of it is public already, and most similar tools keep it (the old project's research on core data, 2026-11-30) | Filler text for comments, or for both |
| D-20 | The project config uses the rule format of the packs: keep or empty a table, a rule for a column, an option, or a key | A leak is fixed with a rule, and one format needs one reader | Only keep or empty tables; extra always and never word lists |
| D-21 | The checks with Docker run on each pull request that changes code | In the old project, WordPress was never started on a copy | Only by hand before a release |
| D-22 | Limits: 1 GB of memory, and 5 minutes for the largest real export (3.5 GB) | Fits a normal laptop, with room for the known values | The values of the old tool (469 MB, 154 s); no limit |
| D-23 | This release has 2 test sites: core and multisite. A later pack extends an existing site when it can, and gets a new site only on a conflict or for another setup | The user's choice: not dozens of sites | One new site for each pack |

## Risks

- A second version tends to grow, because every edge case is now known.
- The reviews of the strict milestones can start the old circles again: the stop rule of `constitution.md` binds them.
- The list of known values can need too much memory or time: M-005 measures it on a dump with very many users.
- The new code can repeat the dump errors of the old code: the old fixtures and the dump facts of R-001 lower this risk.
