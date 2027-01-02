---
id: M-004
title: core pack
type: feature
rigor: strict
uat: yes
status: building
spec_hash: f162f9bcfd06f75ee72e7c72305aae9be72fecf5a0c4800858ea3cdf584d4022
ac_test_commits:
  - f0bd6b81da20c69001c2497e694f037be306df49 11a56557e1b7
  - daf889e47b50707b58cbd48d8a0ebc78f836f5fa 4e1c5923f9aa
  - bbab349a170614a6441ded8b8924badcecc83891 32e42337b15d
  - bc768d83db0d6df791a3c253110dfe89e2482cc0 f162f9bcfd06
---

## Goal

A single WordPress core site is covered by rules, and the user sees in a report what happened to all other data. Until now, the tool changes only the users table, so the copy still holds commenters, secrets, and sessions. After this milestone, each place of WordPress core that always holds personal data or a secret is clean, a table that the tool does not know loses its rows, and the report names all that stays without a rule. It is for WordPress developers, agencies, and support teams. The output is not safe to share yet: names and emails inside texts stay until M-005, and phone numbers and unknown data until M-008.

## Scope

- The pack format and its loader (D-06), and one built-in pack for the 12 tables of a single site. The rules for the users table move from Go code into it.
- Values inside PHP-serialized data, for the two places of core that need them: the data of media files, and the RSS widget.
- Two new kinds of replacement: an IP address, and the short form of a browser.
- A table without a rule keeps its `CREATE TABLE` and loses its rows (I-001 D-05).
- B-002: a column without a rule in a table that has rules stays, and the report names it (D-04).
- The report as text with colors, and as JSON with `--report <file>` (D-07, D-09).
- The cell-by-cell compare in `cmd/sitecheck`, with a list of expected changes (D-03).
- The core site gets a planted value for each rule that changes or removes a value and has none yet, such as the blocked words of `moderation_keys`, the artist of an audio file, and an old messenger name. No planted value has the mark `M-004` any more.
- The README says what the tool can do now.

### What changes

"Invented" means a replacement in the form of M-003 D-13. Only `post_password` has another form: one invented word that keeps nothing of the old form (D-18). An empty cell stays empty.

| Table | Invented | Emptied | Row removed |
|---|---|---|---|
| `users` | as in M-003 | as in M-003 | |
| `usermeta` | `first_name`, `last_name`, `nickname`, `description` | `wporg_favorites`, `aim`, `icq`, `jabber`, `msn`, `yim` | `session_tokens`, `_application_passwords`, `_new_email`, `community-events-location` |
| `comments` | name, email, website, IP address; the browser gets its short form | | |
| `posts` | `post_password`, so the post stays protected | | |
| `posts` with the type `user_request` | the email in `post_title` | `post_password`, `post_content` | |
| `postmeta` | | in `_wp_attachment_metadata`: credit, copyright, caption, title, alternative text, and keywords of an image, and the names, texts, and web addresses of an audio or video file | `_export_*` |
| `links` | `link_name`, `link_description`, `link_url`, `link_image`, `link_rss` | `link_notes` | |
| `options` | `admin_email`, `new_admin_email`, `mailserver_login`, the web addresses in `widget_rss` and `dashboard_widget_options` | the eight keys and salts, `secret_key`, `recovery_mode_auth_key`, `recovery_mode_auth_salt`, `mailserver_pass`, `connectors_*_api_key`, the username and password in `connectors_*_application_password`, `wordpress_api_key`, `moderation_keys`, `disallowed_keys`, the error texts in `widget_rss` and `dashboard_widget_options` | `adminhash`, `recovery_keys`, `ftp_credentials`, `auto_core_update_notified`, `auto_core_update_failed`, `plugins_delete_result_*`, `*_paused_extensions`, `recently_edited`, all transients |

- An invented IPv4 address is in `240.0.0.0/4`, and an invented IPv6 address in `2001:db8::/32`. No real computer uses them. A text in an IP column that is no IP address becomes empty.
- The short form of a browser is its name and its system without versions, such as `Firefox, Linux`, from a fixed list of common ones. When only one of the two is known, only this one stays. When none is known, the value becomes empty.
- All other columns and keys that core 7.2 writes have the rule `keep`, such as roles, dates, settings, titles, and the texts of posts and comments (I-001 D-19). Their names come from [R-004](../../../../research/R-004-core-names-without-a-rule.md), the old core pack, and `testsites/core/names.txt`.

## Out of scope

- Values inside JSON data: M-005 (D-01, B-003).
- Known names and emails in other places, such as texts, titles, page addresses, and plugin settings: M-005.
- The tables of a network, such as `sitemeta`: M-006. Until then, they are tables without a rule, so they lose their rows.
- `--dry-run`, the project config, a way to keep a table without a rule, and the schema file for editors: M-007 (B-004).
- Emails and phone numbers that no rule and no known value covers, also in the scheduled tasks and widgets: M-008.
- The compare on real exports, which have no list of expected changes: M-009.
- A document about the pack format: M-010. The core pack has comments until then.
- Rules for streets, cities, and orders: the WooCommerce initiative.

## Acceptance criteria

- AC-01: `wanonymizer dump.sql -o copy.sql` exits with 0 and writes an output in which each value of `### What changes` is invented, emptied, or removed as the table says, when the dump holds core tables with any prefix, also under another name such as `wp_comments_old`.
- AC-02: Each byte of the output is the same as in the dump, except the changed values, the removed rows, and the rows of the tables without a rule (supersedes M-003.AC-02).
- AC-03: The data of one person still fits together: a first name, last name, nickname, or comment author gets the same invented words as in `display_name`, and the same email, website, or IP address gets the same replacement in each table, when no column is too short for it.
- AC-04: In a serialized value, only the fields of `### What changes` are different, and PHP can read the new value, also with accents and in latin1 tables. A value that cannot be read becomes empty, and the report names its key.
- AC-05: A table without a rule keeps its `CREATE TABLE`, its keys, and its triggers, and has no rows in the output. The output imports into MySQL and MariaDB.
- AC-06: The text on stderr names each changed table, each emptied table with its removed rows, each column, option, and key without a rule, each value that could not be read by its key, and each view, trigger, and stored program. It ends with the warnings and one line with the number of things to check. It still warns when the dump looks cut, and not to share the output (supersedes M-003.AC-09).
- AC-07: No text or report of the tool holds a value of the dump, also in a stopped run. A part of an option name or key that could be a personal value is shown as `*`, such as an email, an IP address, or a long number.
- AC-08: With `--report <file>`, the tool also writes the report as JSON, with all facts of the text and with what happened to each column and key with a rule. An existing file, or the same file as the dump or the output, stops the run as for `-o`, and a stopped run leaves no new report.
- AC-09: In a terminal, the lines of changed data are green, the lines to check and the warnings are yellow, and the error of a stopped run is red. Without a terminal, or when `NO_COLOR` is set, the text has no color codes.
- AC-10: The tool needs at most 1 GB of memory and 90 seconds for a dump of 1 GB with 1,000,000 users and 1,000,000 comments of other people. A row of more than 64 MB in a table with rules stops the run with exit code 1.
- AC-11: `sitecheck` has one more check, `expected changes`. It fails and names the table, the column, and the key, but no value, when a cell is different or a row is missing that the list of expected changes does not name. It passes for each unchanged export.
- AC-12: `make sites` gives zero for both counts for each of the eight exports, no planted value has the mark `M-004`, and each rule of the pack that changes or removes a value has a planted value.

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Values inside JSON data move to M-005. M-004 reads only PHP-serialized values | No core table needs a rule inside JSON, and no user can give a rule before M-007, so no export could test the code | Build both forms now |
| D-02 | Each row of the options table whose name starts with `_transient_` or `_site_transient_` is removed, also those of plugins | WordPress builds them again. They can hold tokens, and one planted value is in such a name | Remove only the transients of core that hold personal data |
| D-03 | The cell-by-cell compare of `sitecheck` has a list of expected changes in `testsites/core/`. Any other changed cell or missing row is a failed check | A list finds a wrong change without a person, and it shares nothing with the tool | Only print how many cells changed |
| D-04 | B-002 is taken: a column without a rule in a table that has rules stays, and the report names it | Such columns are rare and often needed, such as `spam` and `deleted` of a network. An emptied number can break the import. I-001 D-05 treats options the same way | Empty the column; do nothing |
| D-05 | The values of the core tables change as in `### What changes`. The biography and the description of a link get invented words, so the pages keep their layout | The user's choice. The risk is small that a person compares a public biography with the copy word by word | Empty both texts |
| D-06 | A new small pack format, in the shape of the old one: eight rules (`keep`, `empty`, `remove`, `name`, `email`, `url`, `ip`, `browser`), the columns that identify a table, rules by key, rules for fields inside serialized data, and rules for some rows only. More kinds of rules can follow, and old packs then still load | Only the parts that core needs. Old packs can be copied with small changes | The complete format of the old project, with streets, cities, and orders |
| D-07 | The text report names everything without a rule. `--report <file>` writes JSON, which adds what happened to each column and key with a rule. The form of both is in `plan.md` | The constitution says that the report names each table, option, and key without a rule, and that it holds no original value | Only the first 50 names in the text; all columns with a rule in the text too |
| D-08 | The browser of a comment keeps a short form, such as `Firefox, Linux` | The user's choice: it can help with debugging, and the rule is useful for WooCommerce orders later | Empty it in comments |
| D-09 | Colors in a terminal: green for changed, yellow for what the user must check, red for an error, and none for an emptied table. The yellow lines come last | The user wants to see problems at a glance. Each line also says it in words | Emptied tables yellow too; no colors |
| D-10 | The YAML library is `go.yaml.in/yaml/v4` (v4.0.0), the first library of the tool | It is from the YAML organization and refuses unknown fields and double names. It brings in none of the packages that `scripts/check-deps.sh` forbids (checked 2027-01-01) | `github.com/goccy/go-yaml` |
| D-11 | A table belongs to the pack when it has the listed columns, with any name, as for the users table (M-003 D-04). One sensible option, not asked | The columns of all 12 core tables differ, and backup copies such as `wp_comments_old` are covered too | The end of the table name |
| D-12 | A row of a table with rules is held in memory as a whole, up to 64 MB. A larger one stops the run. One sensible option, not asked | The key or the type of a post can stand behind the value that it decides. 64 MB is the normal limit of MySQL 8 for one statement | No limit |

## Amendments

- D-13: Three corrections in the AC tests of AC-01 and AC-04, with no change of an AC. The hand-written list of media fields also has the 18 names, texts, and web addresses of an audio file that it missed, such as `featured_artist`, `mood`, and `linked_information`. A new case has `unsychronised_lyric`, the misspelled name under which WordPress up to 5.2 stored the lyrics of a file with the old tag format ID3v2.2. The test of the media data also checks the number of rows, because it passed for a table without rows. (no question asked: the spec already says that the names, texts, and web addresses of an audio or video file become empty, and each change makes a test stricter; not taken: keep only the 30 fields and remove the other rules from the pack)
- D-14: Four more places of WordPress itself are in the table `### What changes`, which AC-01 names. The error text of a feed in `widget_rss` can hold the address with its token (F-03). `dashboard_widget_options` of a site from before WordPress 3.8 has feeds in the same form (F-09). `connectors_*_application_password` holds a username and a password (F-04). `recently_edited` holds server paths, which can have a login name in them (F-28). (no question asked: the goal says that each place of WordPress core that holds personal data or a secret is clean, and each change makes AC-01 stricter; not taken: name them in the README as known limits)
- D-17: Corrections in the AC tests, with no change of an AC. They see now when a value is not changed although it has the wanted form (F-42), a lost empty list or another class in a serialized value (F-44), an emptied browser (F-45), and an old word with one more letter (F-46). The test of AC-12 does not count a planted value with an open mark (F-38). PHP reads a new value with an accent (F-43). The import test has the eleventh old dump (F-47). Made-up IP addresses are in the ranges for documentation or for private networks (F-37). The tests know the new places of D-14 and the field `database` of D-16. (no question asked: each makes a test as strict as its AC, or changes only made-up data; not taken: none)
- D-18: A post password becomes one invented word of always the same length, or shorter when its column is shorter. Before, it kept its signs, the places of its capital letters, and its number of digits, so a password such as `!#%&/()=7` could be found with a few tries (F-48). (no question asked: it makes AC-01 stricter, and the user chose in D-15 that nobody can find the password; the form of M-003 D-13 is for the layout of a page, and a password is on no page; not taken: keep the form and change only the signs)
