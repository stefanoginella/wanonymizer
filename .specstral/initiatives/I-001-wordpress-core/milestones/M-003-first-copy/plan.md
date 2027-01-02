## Approach

Four parts, each with one job. The data goes through them in one pass (D-12):

1. `internal/dump` opens the dump, removes gzip, and splits it into statements, rows, and cells. It gives each cell to the caller and writes the answer. It is the only part that reads the input and writes the output.
2. `internal/users` holds the rules for the users table (D-04, D-17): the ten column names, and what happens to each column. M-004 moves these rules into a pack.
3. `internal/replace` holds the key of the run and makes the replacements. No other part sees the key.
4. `cmd/wanonymizer` reads the call, connects the parts, and prints the text of D-07.

### The reader

- It copies bytes and never builds a statement again. Only a replaced cell gets new bytes. Why: then each part without a rule stays the same byte for byte (AC-02).
- An `INSERT` or `REPLACE` is read cell by cell and never held in memory as a whole. Why: `mysqldump` puts up to 1 MB of rows on a line, and other tools can put all rows on one (AC-10). A cell of a table without a rule is copied in pieces, so its size does not matter.
- All other statements are held in memory up to 16 MB. A larger one stops the run.
- `CREATE TABLE` gives the column names, their order, and their lengths. The reader keeps them for each table and database until a `DROP TABLE`. An `INSERT` with a column list uses the order of that list.
- A fixed list of known statements. Any other statement stops the run:
  - comments of all three forms, conditional comments such as `/*!40101 ... */` and `/*M!100616 ... */`, and the first line of `mariadb-dump` about the sandbox mode;
  - `SET`, `USE`, `DELIMITER`, `LOCK TABLES`, `UNLOCK TABLES`, `START TRANSACTION`, `BEGIN`, and `COMMIT`;
  - `CREATE`, `ALTER`, and `DROP` of a database, table, view, trigger, function, procedure, event, or sequence, and `TRUNCATE`, with or without the word `TABLE`; `DO SETVAL(...)` of `mariadb-dump`, and `ANALYZE TABLE ... UPDATE HISTOGRAM` of `mysqldump`;
  - `INSERT` and `REPLACE`, also with `IGNORE`, and with `ON DUPLICATE KEY UPDATE` when each part has the form `column = VALUES(column)`.
- What a conditional comment holds is read like a normal statement, because the server runs it.
- These forms of known statements stop the run too, because the reader would no longer know the columns or the bytes: `CREATE TABLE ... LIKE` and `... SELECT`, an `ALTER TABLE` that adds, removes, moves, or renames a column or renames the table before the rows of that table, and a `SET` of a character set or SQL mode outside D-15.
- A cell is `NULL`, a number, a quoted text (with `_binary` or a character set name before it), `0x...`, `X'...'`, `b'...'`, or one of the function calls that Adminer writes for binary, bit, spatial, and vector columns: `UNHEX`, `CONVERT(..., UNSIGNED)`, `ST_GeomFromText`, `GeomFromText`, `VEC_FromText`, and `STRING_TO_VECTOR`. A users cell in a hex form is decoded first and written as a quoted text.
- An error is a fixed text with the name of the input and the line number. It never holds bytes of the dump. Why: a statement can hold a personal value (AC-09).

### The replacements

- The key is 32 random bytes from the system, made at the start of each run. Each choice comes from HMAC-SHA256 with this key. Why: the constitution forbids a plain hash, and with a keyed hash the tool needs no list of all words in memory.
- A word is a run of letters. Each byte that is not ASCII counts as a letter. Why: it works for UTF-8, for latin1, and for UTF-8 text in latin1 tables, without knowing which one it is. An apostrophe inside a word belongs to it. HTML codes such as `&amp;` and percent codes in an address are decoded before the words are read.
- The word is compared in lower case, also for letters outside ASCII when the bytes are valid UTF-8. The invented word is made of syllables, such as `tovema`. It never equals the original.
- A run of digits becomes another run of the same length.
- To keep different values apart (D-12), the tool remembers a short keyed hash of each replacement that it gave, per kind of value. A clash gets extra letters or digits. Values are compared without letter case. Why: WordPress and most columns compare them so.
- The five columns: `user_login` is an email when it holds one, else words. `user_nicename` is words. `display_name` is an email when the whole value is one, else words. `user_email` is an email: words before the `@`, then `example.com`. `user_url` is an address: the scheme and port stay, the host becomes one word under `example.com`, and the words in the path, query, and fragment are replaced. Text that is no address is read as words.
- The column length counts characters for text columns. When a replacement is too long, it loses letters at the end of its words, then whole words, and stays different from the others. When a column has no room for that, the run stops.

### Contract: calls and texts

The tests and the code both follow this part.

    Usage: wanonymizer <dump> -o <output> [--force]
           wanonymizer --version

A good run prints on stderr, and nothing on stdout. Tables are in the order of the dump, and a table with rows in several statements has one line:

    changed: wp_users (7 rows)
    not changed: wp_commentmeta
    not changed: wp_comments
    not changed: trigger wp_orders_log
    warning: the dump looks cut, because its last line "-- Dump completed" is missing
    warning: this version changes only the users table. The output still holds personal data. Do not share it.

- Before the name of anything that is not a table stands its kind: `view`, `trigger`, `function`, `procedure`, `event`, or `sequence`. A name with characters that a terminal cannot print is shown with escapes.
- The warning about a cut dump is there only in the case of D-09.

A stopped run prints one line, `wanonymizer: <file>: <reason>`, or `wanonymizer: <file>: line <number>: <reason>`. The reasons:

- With a line: `unknown statement`, `the dump ends inside a statement`, `a row does not have one value for each column`, `rows without a CREATE TABLE before them`, `character set not supported`, `SQL mode not supported`, `a statement is too long`, `a value cannot be shortened to fit its column`.
- Without a line: `no WordPress users table found`, `damaged gzip data`, `the output exists; use --force to replace it`, `the output is the input file`, `not a regular file`, `stopped by a signal (<name>)`, and for errors of the system, its own text.

### Test sites and other files

- `scripts/sites.sh` builds the tool, runs it on each export, and gives the unchanged export and the output to `sitecheck`. A stopped run of the tool makes the export red.
- The mark `M-003` goes away in `planted.json` (12 values) and in `testsites/core/record/secrets.php` (8 values). Then `make sites-build` writes the exports and secrets again. The old exports stay in git history.
- `make sites-test` also runs the tests with the build tag `sites` of `cmd/wanonymizer`. They need a database for AC-04.
- The eleven dumps of D-16 go to `cmd/wanonymizer/testdata/`, without a change. They come from `../wanonymizer-old/cmd/wanonymizer/testdata/`. Before the commit, look through them for anything that is not made up.

## Tasks

- T-01: Add the reader and writer in `internal/dump`: tokens, the list of statements, columns from `CREATE TABLE`, cells as a stream, and errors with a line number.
- T-02: Add the files to `internal/dump`: the checks of input and output, gzip in both directions, the unfinished file, and its removal after an error or Ctrl-C.
- T-03: Add `internal/replace`: the key, words, digits, emails, and web addresses, with column lengths and different replacements for different values.
- T-04: Add `internal/users` and the command: the call, the ten columns, the text on stderr, and the exit codes.
- T-05: Measure memory and time on the dump of AC-10, and fix what is over the limit.
- T-06: Run the tool in `make sites`, remove the marks `M-003`, build the site again, and extend `make sites-test`.
- T-07: Update the README, `testsites/README.md`, and the comment and usage in `main.go`.

## Test design

The AC tests run the built program, as the tests of `--version` do. They read the dumps with a small reader of their own in the test files, not with `internal/dump`. Why: a shared defect would hide itself.

- AC-01: Export level, on the eight exports and the eleven dumps. Cases: each of the seven columns of each user; several users tables with different prefixes in one dump; a renamed table with the ten columns; a plugin table with `user_login`, `user_pass`, and `user_email` only, which stays; an empty website and a `NULL`. Risk: a personal value stays (6).
- AC-02: Export level, same files: cut the seven columns out of the dump and the output, and compare the rest byte for byte. Property level, a Go fuzz test on `internal/dump`: for any input that the reader accepts, the output without a rule equals the input. Seeds: the exports, the dumps, and short texts with quotes, escapes, and comments. Risk: the output does not import (6), harmless data changes (6).
- AC-03: Unit level on `internal/replace`, and one case through the program. Cases: `Rose Paris` and `rose`; `Zoë Müller-O'Connor`; a Japanese name; `rvl-1984`; a login that is an email; an initial; a value of only signs; an address with a path, a query with `&amp;`, a port, and percent codes; a text that is no address; a value as long as its column. Edge: UTF-8 bytes in a latin1 table. Risk: a value stays (6), the value does not fit (6).
- AC-04: Export level: `info@a.test` and `info@b.test`; `Rose` and `ROSE`, which get the same word in other letter case; 20,000 short logins with no equal pair in any column. Site level (Docker, both servers): import of an output with a unique key in `CREATE TABLE`, and of one with the key in an `ALTER TABLE` at the end. Risk: the output does not import (6).
- AC-05: Export level: two runs, and for no user are the five replaced cells together the same. Risk: a replacement can be turned back (3).
- AC-06: Export level: a plain dump, gzip with one and with two parts, gzip without the file ending, and all four pairs of plain and gzip for input and output. The test sets no fixed replacement, so it compares the parts outside the seven columns.
- AC-07: Export level, one case for each reason of the contract that a dump can cause. For each: exit code 1, the exact line on stderr, and no file left in the folder. Edge: an unknown statement inside a conditional comment; an unknown word after the users table; a cut inside a quoted text; an escaped quote at the end of a text. Risk: a partial output looks complete (6).
- AC-08: Export level: an existing output with and without `--force`; the input as output by the same name, by a link, and with `--force`; a folder and a pipe as input. A stopped run with `--force` keeps the old output. Risk: a raw dump is lost.
- AC-09: Export level: the exact text for one export of `mysqldump` and for one old dump with a trigger and a view; a dump without its last line; a phpMyAdmin dump, which gives no such warning. Also search the text of each run of AC-01 and AC-07 for each value of the seven columns and for a value placed next to the error. Values of one common word, such as `editor`, are searched only as whole words, and not in the fixed text. Risk: an original value appears in an error (3).
- AC-10: Export level, left out by `go test -short`: the test writes the dump to a temporary folder, with two `INSERT` lines, one for the users and one for a table without a rule. It runs the program without the race detector, and reads the highest memory use from the system. Risk: memory or time grows without a limit (4).
- AC-11: Site level: `make sites`, on the owner's computer and on GitHub. A test reads the lists and finds no mark `M-003`.
- AC-12: Export level: the tests of M-001.AC-01 get the new ID and the new wrong calls.
