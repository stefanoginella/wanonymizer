---
id: M-002
title: core site
type: feature
rigor: strict
uat: no
status: done
spec_hash: aba11e8ae20c2be2a7370969d664e7ab5f26a014356c2094738d5dd8a59c08fe
ac_test_commits:
  - d35863acac9a673846c8072e10b0c6ee18e09445 aba11e8ae20c
---

## Goal

The project can measure a copy. Without a number, the work on the old tool went in circles: nobody could say when a part was done. This milestone builds a real WordPress core site with known made-up personal values and secrets, and a check program that gives two counts for a dump: the planted values that stay, and the checks that fail in a WordPress copy that runs on the dump. It is for the owner and the agents who build the tool: M-003 to M-008 use both counts to show that a part works.

## Scope

- One script that builds the core site from nothing, three times: on MySQL, on MariaDB, and on MariaDB with latin1 tables (D-05, D-06). All data goes in through WordPress, never as SQL rows.
- Eight committed, compressed exports from the five tools (D-08), and the few small image files of the site.
- The list of planted values and the list of harmless values, both described below.
- `cmd/sitecheck`, the check program, and the commands `make sites` and `make sites-build` (D-01).
- A GitHub check that runs `make sites` on each pull request that changes code.
- A way to follow new versions of WordPress and the databases: a committed list of all names in the database of the site, and steps for an update (D-14).

### Planted values

All values are made up. Each person has a unique email. The places, and how a script can write them, are in [R-003](../../../../research/R-003-core-site-values-and-checks.md).

- Users, each with an email, names, a nickname, a description, a website, and a password hash:
  - an administrator with an active session, an application password, an unconfirmed email change, and a stored location;
  - `Zoë Müller-O'Connor` with the login `editor`, which is also the name of a role;
  - `Rose Paris` with the login `info`, all common words;
  - a second person with the first name `Rose`;
  - a subscriber whose login is an email address, so WordPress makes a name form of it for the page address;
  - a subscriber with a Japanese name;
  - a user who asked for a password reset.
- Comments: three people who are not users, with name, email, website, browser, and an IPv4 or IPv6 address. One comment each is approved, waiting, spam, and in the trash. Also an editor note that mentions a user, a reaction, and a pingback.
- Posts: texts that name users and commenters with their emails and phone numbers; an older revision with an email that the current text does not have; a post with a password; a draft; a private page; a footnote and an old page address with a name; a social link block with an email.
- Custom fields with an email or a phone number: plain, serialized, serialized twice, and JSON.
- Media: a person's name in the title, caption, alternative text, credit, copyright, and keywords of an image, and in the name of an image file (D-09).
- Terms, menus, and links: a tag that is named after a person, with a description; an email link and a phone link in a menu; one row in the old table `links`.
- One request to export and one request to erase personal data.
- Settings: the admin email and a new one that is not confirmed; the login and password of the mail server; the blocked words with an email and an IP address; a text widget and a block widget with an email and a phone number; an RSS widget whose address holds a token; a scheduled task with an email; FTP login data.
- Secrets: the keys and salts of WordPress, the recovery key, the keys of AI services, the Akismet key, and all password hashes and tokens of the users above.

### Harmless values that must stay

- Image names `beach-1024x1024.jpg` and `logo@2x.png`, and the stored data of a harmless image (file name, size, camera name).
- The amount `1234567.89`, the map position `45.4642035, 9.1899820`, `order-2026-12-24-0815`, the version number `10.4.12.1`, and 10-digit times.
- A setting `email` with the value `no`, and a setting `phone_format` with the value `international`.
- `info` in a page title, `Paris` as a city, and `rose` as a flower, each in a text that names no person, and a text with accents.
- The roles and rights of each user, the theme name, the time zone `Europe/Paris`, and the settings of the page addresses.
- The numbers of an image, a footnote, and a menu in block data, and a font name.
- The site address, the site title, and a post title.

### Checks of the second count

- The import ends without an error. Each table has the same columns, keys, and character set as in the unchanged export.
- No two users have the same login, email, or address name (`user_nicename`).
- WordPress starts, and asks for no database update.
- The home page, a post with its comments, a page, an author page, the search, and the feed open with the expected title. Each page is complete and shows no PHP error.
- The links and images of the site on these pages open, except the image that is named after a person (D-09).
- The login works (D-04), and these admin pages open: dashboard, users, one user profile, posts, comments, media, and settings.
- The REST API returns the posts. A new post, a new user, and a new comment can be created.
- PHP can read each serialized and each JSON value that it can read in the unchanged export.
- The blocks of each post have the same names in the same order.
- The PHP log has no error or warning, except the messages that come only from the missing network.
- Each harmless value is still there.

## Out of scope

- A run of the tool on the exports: M-003 adds it to `make sites`, together with the first command that writes a dump.
- The multisite network: M-006. A plugin with unknown data: M-008. Real plugins: later initiatives.
- The cell-by-cell compare, and the compare of row counts: M-004.
- Runs on the real exports: M-009.
- Names in a text that belong to no user and no commenter: a known limit of this release (D-07), and M-010 names it in the docs.
- New versions of plugins and themes: the plugin initiatives, with the method of D-14.
- A column without a rule in a table that has rules, such as a new column of a WordPress update: M-004 decides what the tool does with it.
- The block editor in a real browser: it needs a browser tool, and the check of the block names covers the main risk.
- The artist of an audio file, and theme settings with personal data: rare in core.

## Acceptance criteria

- AC-01: `make sites-build` builds the three sites from nothing without any input from a person, and replaces the eight exports, the recorded secrets, the image files, and the list of names in `testsites/core/`, when Docker runs.
- AC-02: `testsites/core/` holds eight gzip exports, and the start of each names the tool and the server version of D-05 and D-08, when a person or a test reads them.
- AC-03: `sitecheck` finds every value of the planted list in each of the eight unchanged exports, and the planted list holds at least one value for each item of `### Planted values`.
- AC-04: `sitecheck` counts a unique planted value as one that stays, when the dump holds it in another written form: in SQL, JSON, HTML, or URL escapes, as UTF-8 text from a latin1 table, or in other letter case.
- AC-05: `sitecheck` counts a common word, such as the login `info`, only when the place where it was planted still holds it, and not when only another text holds the word.
- AC-06: `sitecheck` prints a planted value with an open mark apart from the count, with the milestone that will remove it, and such a value alone gives no failed run.
- AC-07: `make sites` prints for each export the planted values that it found in the unchanged export, the values that stay, the open values, and the failed checks, and ends with exit code 0 only when both counts are zero for all exports.
- AC-08: `sitecheck` reports zero failed checks of `### Checks of the second count` for each of the eight unchanged exports.
- AC-09: `sitecheck` names the failed check and ends with a non-zero exit code, when the dump has one of these defects: a statement that does not import, a missing key, a cut serialized value, a changed role, two users with the same login, a changed harmless value, a wrong image path, a broken block, or a setting that causes a PHP error.
- AC-10: `sitecheck` runs the WordPress copy without internet access, and stops with an error before the checks, when a test request from the copy reaches an outside address.
- AC-11: `sitecheck` ends with a non-zero exit code, says what it could not measure, and prints no zero for it, when an unchanged export lacks a planted value, when Docker does not run, or when a check cannot run.
- AC-12: GitHub runs `make sites` as its own check on each pull request that changes code, and the check ends within 20 minutes.

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | `make sites` uses the committed exports, also on each pull request. `make sites-build` builds the site from nothing and replaces the exports; a person runs it when the script or a version changes | The same input each time, so a new red result comes from the code | Build on each run; also build on GitHub when `testsites/` changes |
| D-02 | A planted value that no built part covers yet carries the milestone that will remove it. The program prints these apart, and only an unmarked value that stays gives a red result | The Definition of Done asks for zero only for the built parts | Only print, never red; red until all is built |
| D-03 | The site also has a list of about 25 harmless values that must stay. A changed one is a failed check of the second count | The old tool changed amounts, image names, and settings in the real exports (R-001) | Wait for the cell-by-cell compare of M-004 |
| D-04 | The login check sets a new password for the administrator with WP-CLI, signs in through the login page, and opens admin pages | No old password works in a copy (I-001 D-18), and the docs will show the same way | Also try each old password |
| D-05 | The site runs WordPress 7.2 with PHP 8.3, once on MySQL 8.4 and once on MariaDB 11.8. Each image is pinned to an exact version | Supported long-term versions; MariaDB 11.8 writes the newest dump syntax (R-002). The old made-up dumps cover older servers in M-003 | MariaDB 10.11, the most used; MySQL 5.7 as a third server; PHP 8.4 |
| D-06 | A third build on MariaDB has latin1 tables that hold UTF-8 text, and one tool exports it | Old sites have such tables (R-001), and M-003 needs a real input for them | Only the old made-up latin1 dumps |
| D-07 | Each planted value is one that a rule, a known value, or the fallback sweep must remove. A name in a text that belongs to no user and no commenter is not planted | The outcome of I-001 is a count of zero, and no part of this release can find such a name. The docs list it as a known limit | Plant it with a mark "known limit" |
| D-08 | Eight exports. MySQL: mysqldump, phpMyAdmin, Adminer. MariaDB: mariadb-dump, `wp db export`, phpMyAdmin, Adminer. MariaDB with latin1 tables: phpMyAdmin | The web tools are used with both servers; the user's choice, as long as a run takes minutes and not hours | Six exports, with each web tool on MySQL only |
| D-09 | A person's name in the name of an image file is planted and must be replaced in the dump. That image is then missing in the copy, so the check of images leaves it out | A known value is replaced everywhere (I-001 D-06), and the tool does not change files | Keep all file names, as a known limit; decide in M-005 |
| D-10 | The two lists are JSON files in `testsites/core/`. The build script and `sitecheck` read the same files, and the build adds a file per site with the secrets that WordPress makes itself | One source, so the script and the check cannot differ. Go and PHP read JSON without a library | YAML, which needs a library; values inside the script |
| D-11 | A unique value is searched in the whole dump file. A common word is read from its place in the imported database | A search finds a value in places that nobody expected; a common word appears in many harmless places | Only the database: it misses comments and skipped tables; only the file: it cannot judge common words |
| D-12 | `sitecheck` prints the name and the place of a value from the list, never the value | M-009 runs the same program on real exports (I-001 D-13) | Print the values, because they are made up |
| D-13 | `sitecheck` uses only the Go standard library, and starts Docker through the `docker` command | No new library to keep; the check program needs the network and other programs, which the tool must not contain | Go libraries for Docker and for the databases |
| D-14 | Dependabot proposes new versions of the Docker images. For each new WordPress version, an agent reads the code changes for new places in the database, then `make sites-build` runs. Git shows each new table, column, option, key, and type in the committed list of names | The list shows what the site uses; the code changes also show features that the site does not use | Only the list; a program that reads the code changes; update by hand with no notice |
