## Approach

The data still goes through the tool in one pass. Five parts change or are new:

1. `internal/packs` and `packs/wordpress.yaml`: the loader, and the built-in pack, which is embedded in the program. `internal/users` goes away.
2. `internal/dump` gives each row of a table with rules to the caller as a whole, and writes the changed row, or leaves it out.
3. `internal/rewrite` changes fields inside a PHP-serialized value.
4. `internal/replace` gets IP addresses and the short form of a browser.
5. `internal/report` counts what happened, and writes the text and the JSON. `cmd/wanonymizer` only connects the parts.

### The pack format

```yaml
format: 1
name: WordPress core
tables:
  - table: comments
    match: [comment_ID, comment_post_ID, comment_author, ...]
    columns:
      comment_ID: keep
      comment_author: name
      comment_author_IP: ip
      comment_agent: browser
  - table: options
    match: [option_id, option_name, option_value, autoload]
    columns: {option_id: keep, option_name: keep, autoload: keep}
    keys:
      name: option_name
      value: option_value
      rules:
        admin_email: email
        "_transient_*": remove
        "*user_roles": keep
        widget_rss:
          serialized:
            "*.url": url
  - table: posts
    match: [ID, post_author, ...]
    columns: {post_title: keep, ...}
    when:
      - column: post_type
        is: user_request
        columns: {post_title: email, post_password: empty, post_content: empty}
```

- `table` is the name for people and for the report. `match` decides (D-11). When the columns of a table fit two entries, the pack does not load, or the one with more columns wins when one list holds the other.
- A ninth rule, `password`, is for a password that must stay one (D-15). The password becomes one invented word of 12 small letters, or fewer in a shorter column (D-18). The word comes from the whole password and has nothing in common with other values. Only `post_password` has it.
- A `*` in a key stands for any characters. An exact name wins over a pattern, and a longer pattern over a shorter one.
- `remove` is only for a key. In `serialized`, a path joins the keys with a dot, and `*` is each element. `empty` on a field with a list empties each text in it. Why: audio files store people in several shapes (old core pack).
- The loader refuses an unknown field, an unknown rule, a double name, and a column in `match` without a rule. The error names the file and the line. The built-in pack is checked by a test, so this error reaches a user only from M-007 on.
- The keys of a table with the prefix in front, such as `wp_capabilities`, have a pattern that starts with `*`. The tool does not need to know the prefix.

### Rows

- A row of a table with rules is read completely before anything of it is written, up to 64 MB (D-12). A column without a change keeps its bytes. A table without a rule is still read in pieces, and its rows are not written.
- `INSERT INTO ... VALUES` is written only when its first row stays. So a statement that loses all rows goes away with its line end, and the commas are right when a row in the middle goes. All other statements of the table stay, such as `LOCK TABLES` and `ALTER TABLE`.
- An `INSERT` with a column list that does not hold the key column, or the column of a `when`, stops the run with the new reason `a row does not name its key`.
- A text type without a number has a limit in bytes: `tinytext` 255, `text` 65,535. `comment_author` is a `tinytext`, so a long name must not grow. Today, `Column.Length` is 0 for these types.
- The reader also keeps the character set of a table. Why: see the next part.

### Serialized values

- Our own reader and writer, with the forms of `unserialize` in PHP: null, boolean, number, text, list, object, `enum`, and references. Why: no Go library is known that reads all of them (old research R-004). It keeps the bytes of each part that it does not change.
- The number before a text counts the bytes in the database. In an export of a latin1 table over a UTF-8 connection, one such byte can be two or three bytes in the dump. So the length is counted in characters of the table when it has a one-byte character set and the connection is UTF-8. The export `latin1-phpmyadmin` has this case. But WordPress can also read a latin1 table over a UTF-8 connection, and then the number counts the bytes of UTF-8, as in the dump (F-12). So such a value is read in both ways, and the one that fits counts. When both fit and give different values, it counts as not readable.
- A value with a rule for its fields that cannot be read becomes empty, and is counted for the report. Why: PHP cannot read it either, so WordPress loses nothing, and it can hold a personal value. A value that is not serialized at all counts as not readable too.

### Replacements

- `name` is the rule for `display_name` of M-003: a value that is an email as a whole becomes an email, else words. `email` reads a text without `@` as words.
- `ip`: the keyed hash chooses an address in the range of the spec. The form stays IPv4 or IPv6. Like all replacements, two different addresses get two different ones.
- `browser`: a fixed list for browsers (Edge, Opera, Samsung Internet, Chrome, Firefox, Safari, tested in this order, because Edge also names Chrome) and for systems (Android, iOS, ChromeOS, Windows, macOS, Linux). The result has no part of the original.
- The list of given replacements needs about 74 bytes for each value. One million users and one million commenters stay below 1 GB. T-06 measures it.

### Contract: the text

The tables and names are in the order of the dump. The groups are in this order:

    changed: wp_options (171 rows, 24 removed)
    changed: wp_users (7 rows)
    kept by its rules: wp_terms (8 rows)
    emptied, no rule: wp_acme_leads (1204 rows removed)
    not changed, no rule: column wp_users.user_phone
    not changed, no rule: option sales_report
    not changed, no rule: option acme_cache_* (312 rows)
    not changed, no rule: postmeta key contact_json (1 row)
    not changed: trigger wp_orders_log
    emptied, not readable: postmeta key _wp_attachment_metadata (3 values)
    warning: the dump looks cut, because its last line "-- Dump completed" is missing
    warning: names and emails inside texts, and data without a rule, can still be in the output. Do not share it.
    check: 1 column, 2 options, 1 key, 1 trigger, 3 values that were not readable

- Green: `changed`. No color: `kept by its rules` and `emptied, no rule`. Yellow: all lines after them. Red: the line `wanonymizer: ...` of a stopped run. The last line is missing when there is nothing to count. An option without a number has one row.
- A table with all rows kept is `kept by its rules`. When two tables of one kind are in the dump, such as `wp_options` and `wp_2_options`, ` in <table>` follows the name of an option or key.
- When the dump has tables or other objects of two or more databases, the name of each one has its database in front, such as `shop.wp_options` (D-16). An object before the first `USE` has no database, and its name stays alone. Such objects count as one more database.
- A table that the dump makes a second time, after a `DROP TABLE`, has its own lines and counts (F-05). A view that stands first as a placeholder has one line.
- A color needs a terminal on stderr, no variable `NO_COLOR` with a value, and a `TERM` other than `dumb`. Codes: 32, 33, 31, and 0.
- Names: in the name of an option or key, a run of 6 or more hex digits with at least one digit in it, and a run of digits and dots with 6 or more digits or with the form of an IPv4 address, is `*`. So is a phone number, an IP address, or a hardware address with any of the allowed signs between its parts, but not a date or a time (F-01). A name with a character other than an ASCII letter, a digit, and `_ - . : / \` is `*` as a whole. Equal names then count as one. Names of tables and columns are shown as today.

### Contract: the call and the JSON

    Usage: wanonymizer <dump> -o <output> [--report <file>] [--force]
           wanonymizer --version

```json
{
  "format": 1,
  "version": "0.9.0",
  "tables": [
    { "name": "wp_options", "rows": 171, "removed": 24,
      "columns": [{ "name": "option_name", "rule": "keep", "changed": 0 }],
      "keys": [{ "name": "admin_email", "rule": "email", "rows": 1, "changed": 1 }] }
  ],
  "emptied_tables": [{ "name": "wp_acme_leads", "rows": 1204 }],
  "columns_without_rule": [{ "table": "wp_users", "name": "user_phone" }],
  "keys_without_rule": [{ "table": "wp_options", "name": "acme_cache_*", "rows": 312 }],
  "not_readable": [{ "table": "wp_postmeta", "key": "_wp_attachment_metadata", "values": 3 }],
  "objects": [{ "kind": "trigger", "name": "wp_orders_log" }],
  "warnings": ["..."]
}
```

- The name under `keys` is the name or pattern of the pack, not of the dump.
- When the dump has two or more databases, each entry of the six lists of tables, columns, keys, values, and objects also has the field `database` (D-16). Its `name` or `table` is then still the name alone. The field is missing for an object without a database, and in all other reports.
- The report is checked before the dump is read, and written after the output is complete, with the same unfinished file and the same mode 0600. `--force` also replaces an old report. When it cannot be written at the end, the exit code is 1 and the output stays, as in M-003 D-21.

### The check program

- `testsites/core/changes.json` lists the expected changes: a table, a column, and, for a table of keys, the key or a pattern, plus the rows that may go. It is written by hand from the spec, not from the pack. Why: a copy of the pack would repeat its mistakes.
- `sitecheck` compares the two imported databases by primary key. A changed cell or missing row outside the list is a reason of the check `expected changes`. It prints the table, the column, and the key, and the number of cells. A new row is a reason too. For a site folder without the file, the check is not measured.
- The check `readable values` must not count a row that the list allows to go, or a value that is now empty and is on the list.

## Tasks

- T-01: Change `internal/dump`: rows as a whole with the limit of D-12, removed rows, statements without rows, tables without a rule, the limits of `tinytext` and `text`, and the character set of a table.
- T-02: Add `internal/rewrite` for serialized values, with its fuzz test.
- T-03: Add IP addresses and browsers to `internal/replace`.
- T-04: Add `internal/packs` and `packs/wordpress.yaml` with the library of D-10, connect them, and remove `internal/users`.
- T-05: Add `internal/report`: the text with its colors, the JSON, the names with `*`, and the option `--report`.
- T-06: Measure memory and time on the dump of AC-10, and fix what is over the limit.
- T-07: Add the check `expected changes` to `sitecheck`, and `testsites/core/changes.json`.
- T-08: Add the missing planted values to the core site, remove the marks `M-004` in `planted.json` and `record/secrets.php`, build the site again, and adapt `scripts/sites.sh` to the new text.
- T-09: Update the README, `testsites/README.md`, `architecture.md`, and `testing.md`.

## Test design

As in M-003, the AC tests run the built program, and read the dumps with the reader of the test files, not with the packages of the tool.

- AC-01: Export level, on the eight exports and the five old dumps with all core tables. Cases: one for each entry of `### What changes`, with the expected form; a renamed copy of `comments`; a second prefix; an empty cell and `NULL`; an IPv4, an IPv6, and a text that is no address; a browser with both parts, with one, and with none. Edge: a key in other letter case; an `INSERT` with the columns in another order, and one without its key column, which stops. Unit level on the loader: each mistake that it refuses, and the built-in pack loads. Risk: a personal value stays (6).
- AC-02: Export level, same files: take the changed cells, the removed rows, and the emptied tables out of the dump and the output, and compare the rest byte for byte. The fuzz test of M-003 stays. Edge: the first, a middle, the last, and all rows of an `INSERT` go; one row for each `INSERT`, and all rows in one. Risk: the output does not import (6), harmless data changes (6).
- AC-03: Export level on the core site: each user with `first_name` and `last_name` in the display name; a user who also wrote a comment; the same email in `options` and `users`. Risk: the copy cannot be used for debugging.
- AC-04: Unit level on `internal/rewrite`: each form of a value, nested lists, an object, a text with quotes and accents, keywords as a list, a wrong length, a cut value, and a text that is not serialized. Property level, a fuzz test: each value that the reader accepts is the same after a change of nothing, and can be read after a change of each text. Export level: the image data in all eight exports, also the latin1 one. Site level: PHP reads each value. Risk: a serialized value breaks (6).
- AC-05: Export level on the old dumps with the tables `wp_acme_*`, a trigger, and partitions. Site level (Docker, both servers): import of such an output. Risk: the output does not import (6).
- AC-06: Export level: the exact text for one export of the core site and for one old dump with a trigger and unknown tables; a dump with an extra column in `wp_users`; a dump without its last line; a dump with two options tables. Edge: nothing to check, so no last line.
- AC-07: Export level: search the text and the JSON of each run of AC-01, AC-04, and the stopped runs for each planted value. Cases for names: an email, an IP address, a long number, an MD5 hash, a space, a letter that is not ASCII, and a control character. Risk: an original value appears in a report (3).
- AC-08: Export level: the JSON of one export against the counts that the test makes itself; an existing file with and without `--force`; the report as the dump, as the output, and by a link; a stopped run; a folder that cannot be written. Risk: a raw dump is lost.
- AC-09: Export level with a pseudo terminal of the system: the color of each kind of line, and no code with `NO_COLOR`, with `TERM=dumb`, and into a file.
- AC-10: Export level, left out by `go test -short`: the dump of M-003.AC-10 grows by the comments and user data. A row just below and just above 64 MB. Risk: memory or time grows without a limit (4).
- AC-11: Site level: the unchanged exports; exports with one changed harmless cell, one changed setting, one missing post, and one new row; an export with only expected changes. The output holds no value. Risk: the check program shows a false zero (6).
- AC-12: Site level: `make sites`. A test reads the lists and finds no mark `M-004`, and a test compares the rules of the pack file with the places of the planted values.
- UAT: the user runs the tool in a terminal on one export and on one old dump, and looks at the colors and at the order of the text.
