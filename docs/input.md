# The input

This page tells which dumps wanonymizer reads, how to give it one, and
what a run stops on. FILE is the dump file that you give to
`wanonymizer anonymize` (see [anonymize](usage.md#anonymize)).

## The dump file

The run reads FILE twice, so that the profile and comment names and
the values of known users match their users (see
[The first pass and the names](core.md#the-first-pass-and-the-names)). So it
does not read stdin: no FILE, or `-` as FILE, is a usage error (exit
2). It also refuses a FILE that is not a regular file, with exit 1
before it reads a byte: a pipe, a FIFO, a directory, a device, any
path under `/dev` (`/dev/stdin`, `/dev/fd/3`, also with a file behind
it, and a file under `/dev/shm`), and a descriptor path under `/proc`
(`/proc/self/fd/0`). A symlink is read as the file that it points to,
so a symlink to one of these is refused too. Save the dump to a file
first.

## A run on the server

When the raw dump must not leave the server, make the dump on the
server and run the tool there, then copy only the output, and delete
the raw dump file. Write both files to a private folder outside the
web root, such as one in your home folder: `wp db export` writes to
the current folder, often the WordPress folder itself, where the web
server can serve the raw dump to anyone who guesses its name.

```sh
mkdir -p -m 700 ~/wanonymizer
wp db export ~/wanonymizer/dump.sql
wanonymizer anonymize ~/wanonymizer/dump.sql -o ~/wanonymizer/out.sql
rm ~/wanonymizer/dump.sql
```

## The dumps that it reads

The tool reads dumps from mysqldump (MySQL 5.7, 8.0, 8.4, and 9.x) and
mariadb-dump (MariaDB 10.6, 10.11, 11.4, and 11.8), which covers
`wp db export`, exports of phpMyAdmin 5.2 and Adminer, and UpdraftPlus
backups. [What a run stops on](#what-a-run-stops-on) lists what it does
not read in them, and a limit of partitioned tables. It also reads a
gzip-compressed dump of any of them: it detects gzip by the first bytes
of the input, not by the file name. It writes no compressed output.
Pipe the output through gzip instead:

```sh
wanonymizer anonymize dump.sql.gz | gzip > out.sql.gz
```

### Other compressed formats

The tool does not read an xz, bzip2, zstd, or zip dump: unpack it to a
file first (`unxz -k`, `bunzip2 -k`, `unzstd`, or `unzip`), then give the
tool that file:

```sh
unxz -k dump.sql.xz
wanonymizer anonymize dump.sql -o out.sql
```

## What a run stops on

A run stops with exit 1 when the input holds:

- a statement cut short, or a quote, a quoted name, or a comment that
  is never closed;
- `UPDATE`, `DELETE`, `INSERT ... SELECT`, `INSERT ... SET`,
  `LOAD DATA`, a `CREATE TABLE` that a query fills (a query that
  starts with `SELECT`, `TABLE`, `VALUES`, or `WITH`, also in
  parentheses or in the place of the column list), MariaDB's
  `SET STATEMENT ... FOR`, or any other statement that
  carries data in a form the tool does not read, or whose kind it does
  not know;
- a `CREATE TEMPORARY TABLE`, which hides the table of its name;
- an `INSERT ... ON DUPLICATE KEY UPDATE` whose update clause holds
  anything other than items of the form `col = VALUES(col)`, such as a
  literal value or `col = other_col`;
- an `INSERT` with a conditional comment, a table name with a database
  name, a row value that is not a literal (a charset introducer other
  than `_binary`, `_utf8mb4`, `_utf8mb3`, `_utf8`, `_latin1`, or
  `_ascii` included), or a row whose number of values differs from the
  first row's, from its column list, or from the `CREATE TABLE` of its
  core table;
- a hex or bit literal that is not well formed, such as `X'abc'`, or a
  column list or `CREATE TABLE` of more than 4096 columns, or a
  `CREATE TABLE` or an `ALTER TABLE` whose `PRIMARY KEY` and `UNIQUE`
  keys name more than 4096 columns in all, or a column whose name is
  longer than 256 bytes in such a key, a `MODIFY`, or a `CHANGE`;
- an `INSERT` into a table of a shop's tax or shipping rules
  (`woocommerce_tax_rates`, `woocommerce_tax_rate_locations`,
  `woocommerce_shipping_zone_locations`) whose column list leaves out a
  column that the rules read, such as `tax_rate_id`: its rows could not
  be linked to their rate or zone; the error names the table and the
  column;
- a charset, declared by `SET NAMES` or the like, in which a
  backslash byte can sit inside a character (`big5`, `cp932`,
  `gb18030`, `gbk`, `sjis`), or that is not byte-based (`ucs2`,
  `utf16`, `utf16le`, `utf32`), or `swe7`, also in another
  `character_set_...` variable, which reads ASCII punctuation, such as
  `` ` ``, `{`, and `|`, as letters, so that a word or a name ends where
  the run does not see, or a charset value that is not a plain
  name or string or a charset saved before, or `DEFAULT`
  (`SET NAMES DEFAULT`), which is the server's global charset, not one
  that the dump shows, or a charset or collation name, also of another
  `character_set_...` variable, with a byte other than an ASCII
  letter, a digit, or `_` (such as `big5` and a `0xFF` byte, which
  MariaDB reads as `big5`);
- outside a string, a quoted name, or a comment, a byte `0xA0` or
  `0xFF`, which `latin1` and other charsets read as a space, in a dump
  whose charset is not UTF-8, or that declares none, as an import may
  then read it in `latin1`, also inside a UTF-8 character, and in a
  UTF-8 dump, such a byte that is not part of a UTF-8 character;
- outside a string, a quoted name, or a comment, in a dump whose
  charset is not UTF-8, or that declares none, any byte of `0x80` or
  more in a word or a name, as a collation may read it as a space
  (`latin2_czech_cs` reads `0x88` to `0x8C` and `0x9F` so);
- outside a string, a quoted name, or a comment, `--` before a byte
  of `0x7F` or more, which a client in `latin1` or another charset
  that the dump does not show, or the server (in `latin2`, `hebrew`,
  `hp8`, `latin7`, `macroman`, and others), may read as a space or a
  control byte, so that a comment starts there, and `--` before a
  control byte other than a space byte (`0x00` to `0x08`, `0x0E` to
  `0x1F`), which the server reads as a comment but the `mysql` and
  `mariadb` clients do not, so that they run a command such as `\C`
  later on the line;
- a `SET` of `sql_mode` that turns on `NO_BACKSLASH_ESCAPES` or
  `ANSI_QUOTES` (also through `ANSI` and the other modes that hold
  it), or whose value is not a plain string or a mode saved before;
- a restore of `sql_mode` or of the charset from a user variable that
  no plain top-level `SET @name = ...` gave a checked value or the
  session's own (`@@sql_mode`): a variable never set, set through a
  nested `:=`, a quoted name, or a name after `@` and a space or a
  comment (`SET @ m = ...`, which the server reads as no name), or
  named in a trigger, routine, or event body, which may set it when it
  runs; and a restore from `@ name` or `@@ name`. As MySQL and MariaDB
  evaluate every value of a `SET` before they assign any, a restore
  reads the variable as it was before its own `SET`, so
  `SET @m = '', sql_mode = @m` reads the `@m` of an earlier `SET`.
  A user variable whose name is longer than 64 characters is never
  trusted for a restore and does not count toward these limits. After
  one `SET` of more than 4096 assignments to user variables, or once
  more than 4096 variables are named in trigger, routine, or event
  bodies or given a value by a `SET` that a server may skip, no restore
  from a user variable passes for the rest of the run; once the run has
  recorded 4096 variables, a restore from a variable that is new after
  that stops;
- a system or user variable name, in a `SET`, in a trigger, routine,
  or event body, or in a value that a restore reads, with a byte of
  `0x80` or more (such as `sql_mödé` or `@öld_sql_mode`), or a quoted
  one that starts or ends with a space (``@@`sql_mode ` ``), which
  MySQL may find as another variable;
- a hex or bit literal right after `@`, also after a name and a dot
  (`@x'41'`, `@b'1'`, `@a.x'41'`, `@0x41`), as the server ends the
  variable name at the quote of an `X'...'` or `B'...'` literal, so
  that a word after it, such as `END`, is no part of the name;
- under a `DELIMITER` other than `;`, a second statement before the
  delimiter: a `;` followed by more than spaces and comments, outside
  a compound block (`BEGIN ... END`, `IF`, `WHILE`, `LOOP`, `REPEAT`,
  or `CASE`) of the body of a trigger, a routine, or an event; such a
  body that ends at the delimiter with a compound block still open (a
  word right after `@@` or `.`, such as `@@end` or `t.case`, is a
  name and opens or closes no block, and so is the run of words,
  numbers, and dots right after a single `@`, such as `@end` or
  `@x.end`, up to a space or a comment, after which `END` closes a
  block again: `@ END`, `@x. END`); and in
  such a body, a `DECLARE ... HANDLER FOR` condition that is not
  `SQLSTATE [VALUE] '...'`, a condition name, `SQLWARNING`,
  `NOT FOUND`, `SQLEXCEPTION`, or an error code (`1062`, `0x426`, or
  MariaDB's `+1062`), or a token after a condition that is neither a
  comma nor the start of the handler's statement (a word, a `quoted`
  label, or the `(` of a parenthesized `SELECT`);
- a conditional comment that a supported server may skip (`/*M!...`,
  which MySQL skips, or `/*!...` with a version other than five digits
  below `50700`, which MariaDB skips) around part of a statement, or
  around a `CREATE TABLE`, `ALTER TABLE`, `DROP TABLE`, `USE`, or a
  `SET` of `sql_mode` or the charset; a variable that such a `SET`
  gives a value is not trusted for a restore. The
  `/*!80016 DEFAULT ENCRYPTION='N' */` (or `'Y'`) of mysqldump's
  `CREATE DATABASE` is fine;
- any conditional comment that opens or closes inside a `SET`,
  `CREATE TABLE`, `ALTER TABLE`, `DROP TABLE`, or `USE` (one that holds
  the whole statement, as `/*!40101 SET ... */`, is fine, and so is the
  `/*!80000 '+'*/` of mysqldump's
  `SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ '...';`). Inside a
  `CREATE TABLE`, only the partition rule of mysqldump passes:
  `/*!50100 PARTITION BY ... */` or `/*!50500 PARTITION BY ... */`
  after the column list, as the only conditional comment of the
  statement, with only spaces and plain comments between it and the
  delimiter. So a dump of MySQL 8.0 or 8.4 made with `--all-databases`
  stops at a system table, and a dump stops at a table with an
  invisible column or index, a column with an `SRID`, a `CHECK` that is
  `NOT ENFORCED`, or `PARTITION BY KEY ALGORITHM=1`;
- a backslash outside a string, a quoted name, or a comment; a
  `/*...*/` comment or a conditional comment inside a conditional
  comment (a `#` or `-- ` comment there is fine); a statement that ends
  inside a conditional comment; or a `DELIMITER` line without one
  delimiter of plain characters;
- a backslash right after the version of a `/*!...*/` or `/*M!...*/`
  comment, where the `mariadb` client may run it as a command such as
  `\C` (a later one stops by the rule above), or anywhere inside a
  `/*+...*/` optimizer hint, inside a string too, where the `mysql`
  client may; mariadb-dump's sandbox line, exactly
  `/*M!999999\- enable the sandbox mode */` or, as mariadb-dump 11.4.2
  and 10.11.8 write it, `/*!999999\- enable the sandbox mode */`, is
  fine anywhere but inside another conditional comment;
- rows of a table named like a core table or a WooCommerce table (a
  name that ends in `users`, `posts`, `options`, `site`, `wc_orders`,
  or the name of another table of the core or WooCommerce rules) whose
  columns are unknown:
  no column list, and no `CREATE TABLE` before them, or an
  `ALTER TABLE` that adds, drops, renames, moves, or changes a column
  (every `MODIFY` and `CHANGE`), an `ALTER TABLE IF EXISTS`, a
  `DROP TABLE`, or a `USE`, since; or a `CREATE TABLE IF NOT EXISTS`
  of a table that the dump did not drop first, or a second
  `CREATE TABLE` of a table, which the server may not use. With
  `--prefix`, this holds for such a table of any prefix;
- an `INSERT` into a table of keys, such as usermeta or options, whose
  column list names the value column but not the key column: the rule
  of a value comes from its key;
- an `INSERT` into a core table whose column list, or `CREATE TABLE`
  when it has none, names one column twice, in any case: a rule names
  one column, so the second could not be told apart;
- a comment, a run of spaces, a name, or a `DELIMITER` line longer than
  64 MiB, or a users row whose values, up to the last of its login,
  email, and display name, take more than 64 MiB; a row of another core
  table whose values, up to the last one that its rules need (such as
  the key of a usermeta row, the `post_type` of a post, or the
  `user_id` of a comment), take more
  than 64 MiB; with `--prefix`, a row of an options or sitemeta table
  of another prefix whose values before its key column take more than
  64 MiB, since the run holds the row until its key tells what happens
  to its value (only a column order that puts the value before
  the key, in the `INSERT` column list or the `CREATE TABLE`, does
  that); or an `INSERT` whose bytes outside its rows, before a
  row that stays, take more than 64 MiB. So a posts row whose values
  before its `post_type`, such as a long `post_content`, take more
  than 64 MiB stops the run: the run holds each posts row until its
  `post_type` tells whether it is a privacy request;
- a column that declares too few characters for its replacement, such
  as a `user_url` shorter than `https://example.com`, or an IP column
  shorter than 9 characters, the shortest replacement address.

A dump cut exactly between two statements is not detected: it reads as
a complete dump that ends early.

A table partitioned by a text column that the run changes may not
import. The run keeps the partition rule byte for byte, but for the
always list (below), so a changed value may fit no partition of a
`LIST COLUMNS` or `RANGE COLUMNS` rule. The server then refuses the
row, or, with `INSERT IGNORE`, leaves it out with no error. A value that
the rule names, such as the `IT` of `VALUES IN ('IT')`, stays in the
output, also when it is personal data: check the partition rules before
you share the output.

The always list of a [project config](usage.md#the-project-config) also changes
its words in the strings of a partition rule. The partitions of a
`RANGE COLUMNS` rule may then be out of order, and the server refuses
the `CREATE TABLE`.

`REPLACE INTO`, `INSERT IGNORE`, and an `ON DUPLICATE KEY UPDATE`
clause of `col = VALUES(col)` items only are read like an `INSERT`.

The error goes to stderr. It names the input and, for a statement, its
line and kind; an error of an output also names the output. It holds no
value from the dump:

```text
wanonymizer: dump.sql:1: UPDATE: a statement of a kind that the run does not read
wanonymizer: dump.sql: cannot open the input: no such file or directory
wanonymizer: /dev/stdin: cannot open the input: not a regular file; save the dump to a file first
wanonymizer: dump.sql: out/out.sql: cannot create the output: no such file or directory
wanonymizer: dump.sql: stdout: cannot write the output: broken pipe
```

A failed run never leaves output that looks complete. With `-o`, it
leaves no file, and with `--report`, no report file. On stdout, while
stdout is still writable, the output ends with these lines, so an
import of it fails. SIGINT, SIGTERM, and SIGHUP end a run the same
way; while a write to stdout is blocked (a
pipe that its reader does not read), the run removes its files and
exits 1 within about a second, and stdout cannot take these lines:

```sql
-- wanonymizer: the run failed; this dump is incomplete
wanonymizer: run failed, dump incomplete;
```

The last line ends in the dump's current delimiter. So
`wanonymizer anonymize dump.sql | mysql db` fails at that line, also
without `set -o pipefail`.
