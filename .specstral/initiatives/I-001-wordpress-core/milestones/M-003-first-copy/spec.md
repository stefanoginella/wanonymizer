---
id: M-003
title: first copy
type: feature
rigor: strict
uat: no
status: done
spec_hash: a28c51605cb809bfd0341bc1f7b29d16577915faa40b98885637b3e49ad616e5
ac_test_commits:
  - ba551062533cc4ba652cb513edc80d4c5506d6f4 231cc0a70796
  - 860131c29f2ec882f9f033f24762e6d009028984 a28c51605cb8
---

## Goal

A user runs one command on a dump and gets a new dump that imports, in which nobody can recognize the users of the site. This is the first command that reads and writes a dump. It proves the whole path on the most sensitive table: read the dump as a stream, replace values, and write a dump that a database accepts. It is for WordPress developers, agencies, and support teams. The output is not safe to share yet, because the other tables stay as they are until M-004 to M-008.

## Scope

- The command `wanonymizer <dump> -o <output>` with the option `--force` (D-01, D-02).
- The reader and writer of dumps from `mysqldump`, `mariadb-dump`, `wp db export`, phpMyAdmin, and Adminer, plain and gzip, as a stream. It copies each byte that no rule changes, and stops at a statement that it does not know.
- The key of the run, and the replacements: names, logins, emails, website addresses, and page addresses (`user_nicename`).
- The rules for each users table in the dump (D-04): five columns are replaced, and two are emptied.
- A short text on stderr: what was changed, what was not, and a warning not to share the output (D-07).
- `make sites` runs the tool on the eight exports of the core site. The 20 planted values with the mark `M-003` lose it.
- Eleven dumps of the old project become test files (D-16).
- The README says what the tool can do now.

## Out of scope

- All other tables, also `usermeta` with the first name, last name, and nickname: M-004.
- The pack format: M-004. Until then, the rules for the users table are Go code (D-17).
- The report as text and JSON: M-004 replaces the short text of D-07.
- A column that a plugin added to a users table: it stays, and M-004 decides about it (B-002).
- The same names and emails in other places, such as comments and posts: M-005.
- The multisite test site: M-006. A users table of a network already works here, because it has the same ten columns.
- `--dry-run` and the project config: M-007.
- Personal data inside triggers, views, and stored programs: a known limit, and M-010 names it in the docs.
- Runs on the real exports: M-009.
- Dumps of UpdraftPlus, a dump from a pipe, and packed files other than gzip: not in this release.

## Acceptance criteria

- AC-01: `wanonymizer dump.sql -o copy.sql` exits with 0 and writes an output in which `user_login`, `user_nicename`, `user_email`, `user_url`, and `display_name` of each user are replaced and `user_pass` and `user_activation_key` are empty, when the dump holds one or more users tables with any name and prefix. An empty or `NULL` cell stays as it is.
- AC-02: Each byte of the output outside the seven columns of AC-01 is the same as in the dump, for the eight exports of the core site and the eleven dumps of D-16.
- AC-03: A replacement has the form of D-13 and fits its column: `Rose Paris` becomes two invented words, an email becomes an address at `example.com`, a website becomes an address under `example.com`, and the same word gives the same invented word in all five columns.
- AC-04: Two values of one column that differ by more than letter case get two replacements that also differ by more than letter case, and the same value gets the same one. So the output imports into MySQL and MariaDB, when a replaced column has a unique key, in `CREATE TABLE` or in an `ALTER TABLE` at the end of the dump.
- AC-05: Two runs on the same dump give different replacements.
- AC-06: The tool reads a gzip dump, also one of several gzip parts and one without `.gz` in its name, and writes a gzip output when the name of the output ends with `.gz`. The unpacked output has the same form as that of a plain dump.
- AC-07: The run ends with exit code 1, names the line in the dump where it can, and leaves no new file, when the dump has an unknown statement, ends inside a statement, has a row with more or fewer values than columns, has rows of a table without its `CREATE TABLE` before them, uses a character set or SQL mode outside D-15, is damaged gzip data, or holds no users table.
- AC-08: The run ends with exit code 1 before it reads the dump, and changes no file, when the output exists and `--force` is missing, when the output is the input file under any name, or when the input is not a regular file. With `--force`, the old output is replaced only after the new one is complete.
- AC-09: The run prints on stderr each changed table with its number of rows, the name of each table, view, trigger, and stored program that it did not change, and a warning not to share the output. It also warns when the dump looks cut (D-09). No text that the tool prints holds a value of the dump, also in a stopped run.
- AC-10: The tool needs at most 1 GB of memory and 90 seconds for a dump of 1 GB with 1,000,000 users, when all rows of a table are in one `INSERT` line.
- AC-11: `make sites` runs the tool on each of the eight exports and gives zero for both counts, and no planted value has the open mark `M-003` any more.
- AC-12: `wanonymizer --version` prints `wanonymizer <version>` on stdout and exits with 0, as in M-001. A call without a dump or without `-o`, with a second dump, or with an unknown option prints the usage on stderr, nothing on stdout, and exits with 2 (supersedes M-001.AC-01).

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | The command is `wanonymizer <dump> -o <output>`, with no command word. The options can stand before or after the dump. Exit codes: 0 for a complete output, 1 for a stopped run, 2 for a wrong call | The initiative has one normal command and no separate `inspect` (I-001 D-10) | `wanonymizer anonymize <dump> -o <output>`; two file names without `-o` |
| D-02 | An output file that exists stops the run before any work. `--force` replaces it. An output that is the input file always stops the run | A wrong name could delete another raw dump | Always replace; always stop, with no option |
| D-03 | A name is replaced word by word: the same word gets the same invented word in the whole run, in any letter case. So `Rose` in `Rose Paris` and `Rose` alone match | The display name, first name, and last name still match in M-004, and M-005 can replace a part of a name | One replacement for the whole value: it shows less, but the names no longer match |
| D-04 | A table is a users table when it has all ten columns of the WordPress table `users`: `ID`, `user_login`, `user_pass`, `user_nicename`, `user_email`, `user_url`, `user_registered`, `user_activation_key`, `user_status`, and `display_name`. Its name and prefix do not matter, and it can have more columns | It also covers a renamed table and a backup copy such as `wp_users_old`. The user wants more than three columns, so that a plugin table is not taken for it | Three columns; the name and the columns; a `--prefix` option |
| D-05 | A website is replaced by an invented address with an invented path, such as `https://tovema.example.com/kilano`. Words in the query are replaced too. The code works for any web address, not only for this column. The address of the site itself is replaced here too | The user wants to reuse it for addresses in plugin data. `example.com` is reserved, so no real site gets a visit | An invented address without a path; an empty value |
| D-06 | A dump without a users table stops the run | An unchanged output that looks finished is the most dangerous result, and later milestones collect the known people from this table | Go on with a warning |
| D-07 | Until M-004, the run prints the changed tables with their rows, the name of each table that it did not change, and a warning not to share the output | The constitution says that the tool names each table without a rule | Only a count of the tables |
| D-08 | Triggers, views, and stored programs stay as they are, and the text names each one | Five of the old dumps hold a trigger. Plain WordPress has none | Stop; leave them out |
| D-09 | A dump that starts as one of `mysqldump` or `mariadb-dump` and has no `-- Dump completed` line at its end gives a warning, and the run goes on. A cut inside a statement stops the run | The user's choice. The warning keeps the rule that a partial output is never presented as complete | Stop; do not check |
| D-10 | `user_pass` and `user_activation_key` become empty | WordPress 7.2 accepts no login when the password value is empty (read in `wp_check_password` of the image 7.2.0), and everyone sees that no hash is left. An empty key is the normal state | The fixed text `!removed!`; a random hash |
| D-11 | The reader is our own code, and the tool still has no library | No maintained Go library reads the output of these tools as a stream (research of the old project, 2026-11-27). One sensible option, not asked | A SQL parser that needs each statement in memory |
| D-12 | The tool reads the dump once, and gives different values different replacements in every column. So it does not need to know which columns have a unique key | phpMyAdmin writes the keys at the end of the file, and core has no unique key on login and email but needs them unique. M-005 adds the first pass | Read the keys in a first pass, and make only those columns unique |
| D-13 | The form of I-001 D-07 in detail: Latin letters, at least 6 letters for each word, about the length of the original, and the same spaces, signs, and capital letters. An initial stays one letter, and digits become other digits. A clash gets extra letters or digits. An email keeps its form before the `@`. A value that is too long for its column gets shorter | It is the same rule for all five columns, and Latin letters fit in each character set | Keep the script of the original, such as Japanese |
| D-14 | The output is written to an unfinished file next to its final place, which only the owner can read, and gets its name when it is complete. An error or Ctrl-C removes it | A stopped run then never leaves a file that looks complete. The unfinished file holds only what the finished one would hold | Write directly to the final name |
| D-15 | Accepted character sets of the connection: `utf8`, `utf8mb3`, `utf8mb4`, `latin1`, `ascii`, and `binary`. The SQL modes `ANSI_QUOTES` and `NO_BACKSLASH_ESCAPES` stop the run | In other sets, a byte inside a letter can look like a quote, so the reader could lose its place. None of the five tools writes another one for a normal WordPress site | Read all character sets |
| D-16 | These made-up dumps of the old project become test files: `adminer-6.3`, `mariadb-dump-10.6`, `-10.11`, and `-11.8`, `mysqldump-5.7`, `-8.0`, and `-8.4`, `mysqldump-replace-latin1`, `phpmyadmin-5.2`, `wp-multisite-7.1`, and `wp-single-7.1` | They cover older servers, triggers, views, partitions, binary values, and `REPLACE`, which the core site does not have | All dumps: those of UpdraftPlus, WooCommerce, and forms belong to later work |
| D-17 | The rules for the users table are Go code in this milestone, in one place | M-004 designs the pack format with all core tables in view, and moves these rules into it | Start the pack format now with one table |

## Amendments

- D-23: Three corrections in the AC tests, with no change of an AC. The test of AC-03 accepts only an address at `example.com` for a display name that is an email, as AC-03 says; before, it also accepted an invented domain (F-05). The tests of AC-03 and AC-07 use `odeh.test` and `odehnal.test`, because `odehnal.cz` is a real website (F-17). Wrong comments in the AC tests of this milestone are corrected (F-18). (no question asked: the first makes a test as strict as its AC, the others change only made-up data and comments; not taken: keep both forms of the address and change AC-03)
