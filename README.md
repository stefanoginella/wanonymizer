# wanonymizer

> **Work in progress: not ready for real data.** There is no release
> yet. The current binary changes only the users tables of a dump and
> removes the rows of every other table. Do not use it on real data
> before the first release.

wanonymizer is meant to be a command-line filter for WordPress SQL
dumps: it will read a dump from a file or stdin and write a dump in
which the personal data and keys that its rules know about (users,
customers, orders, form entries, password hashes, API keys) are
replaced or removed, so that the copy still imports into a blank site
and can be shared to debug, develop locally, or give to an LLM. Each
run will write a report of what it replaced, removed, and swept, and of
the risk that stays. It will work offline and never write to a
database or to its input file. It is a tool, not a legal assessment:
whether a changed dump is fit to share with a given recipient remains
your decision.

## Status

No release yet, and the tool is not ready for real data before the
release. The `anonymize` command works on the users tables only
(`wp_users`, and the users table of each other install in the dump).
For now, it removes the rows of every other table. It does not rewrite
values inside PHP-serialized or JSON data yet. The rest of the features
above is planned, not shipped. See
[What it does not cover yet](#what-it-does-not-cover-yet).

## Usage

The command line has one form:

```text
wanonymizer <command> [flags] [args]
```

Long flags are `--kebab-case`. Only `-o` and `-h` have a one-letter
form. A command's flags go before or after its arguments. `--version`
and `--help` go before the command: `wanonymizer --help` prints the
commands, and `wanonymizer --version` prints `wanonymizer <version>`.
Both exit 0. `wanonymizer anonymize --help` prints the flags of
`anonymize`.

### anonymize

```text
wanonymizer anonymize [FILE] [-o FILE] [--style realistic|synthetic]
                      [--prefix PREFIX] [--report FILE]
```

It reads FILE, or stdin when FILE is absent or `-`. It writes the dump
to stdout, and the run report to stderr:

```sh
wanonymizer anonymize dump.sql > out.sql
wanonymizer anonymize dump.sql -o out.sql --report report.json
wp db export - | wanonymizer anonymize > out.sql
```

It reads dumps from mysqldump (MySQL 8.4 and 9.x) and mariadb-dump
(MariaDB 11.4 and 11.8), which covers `wp db export`, exports of
phpMyAdmin 5.2 and Adminer, and UpdraftPlus backups. It also reads a
gzip-compressed dump of any of them: it detects gzip by the first bytes
of the input, not by the file name. It writes no compressed output.
Pipe the output through gzip instead:

```sh
wanonymizer anonymize dump.sql.gz | gzip > out.sql.gz
```

Flags:

- `-o FILE`, `--output FILE`: write the dump to FILE instead of stdout.
  The run writes a temporary file in the same folder and renames it to
  FILE only when it succeeds, so a failed run leaves no file. The file
  gets mode 0600 (read and write by you only). An `-o` path that names
  the input file is refused, also when the input comes on stdin from
  that file (`< dump.sql`).
- `--style realistic|synthetic`: the look of the replacements, all in
  ASCII, with every email at `example.com`. `realistic`, the default,
  uses names from built-in word lists: `Maria Rossi`,
  `maria.rossi.k7q2`, `maria.rossi.k7q2@example.com`. `synthetic`
  makes the replaced data easy to see: `User k7q2`, `user-k7q2`,
  `user-k7q2@example.com`. In both styles a display name never equals
  the row's own original: where a short column cuts `User k7q2` to the
  original, such as `User`, it becomes `U k7q2` or `k7q2`, cut to fit.
- `--prefix PREFIX`: apply the rules only to the users table of
  PREFIX, such as `wp_`. Without it, the rules apply to each table whose
  name ends in `users` and that has the columns of a WordPress users
  table, for any prefix. With it, a users table of another prefix is a
  table without a rule, and its rows are removed.
- `--report FILE`: also write the run report to FILE as JSON. The file
  is written like `-o`, with mode 0600, and a path that names the input
  file, or the same file as `-o`, is refused; two new paths that differ
  only in case count as the same file. A successful run saves the
  report first, then the dump.
- `-h`, `--help`: print the usage of `anonymize` to stdout.

### Exit codes

- 0: the run succeeded.
- 1: the run failed: the input holds a statement that the tool stops
  on, or the input cannot be read, or the output cannot be written (a
  closed pipe included), or SIGINT, SIGTERM, or SIGHUP stopped it.
- 2: a usage error: no command, an unknown command or flag, a flag
  without its value, a `--style` other than `realistic` or
  `synthetic`, a second FILE, an `-o` or `--report` path that names the
  input file, or `-o` and `--report` that name the same file. The usage
  goes to stderr.

### What a run changes in a users table

| Column | In the output |
|---|---|
| `user_login` | a new login, unique in the run |
| `user_nicename` | the slug of the new login, such as `maria-rossi-k7q2` |
| `user_email` | a new address at `example.com`, unique in the run |
| `user_url` | an address under `example.com`, such as `https://example.com/maria-rossi-k7q2` |
| `display_name` | the name that the new login is built from, except in one rare row (see below) |
| `user_pass` | one fixed value that matches no password |
| `user_activation_key` | emptied |
| `ID`, `user_registered`, `user_status`, `spam`, `deleted` | kept as they are |

An empty or NULL value stays as it is. Each replacement fits the length
that its column declares. Within one run, the same login gets the same
new login, and the same email gets the same new email, also across
users tables. Emails compare without case for the ASCII letters A to Z
only: other letters compare as they are, so `ÉMILE@example.org` and
`émile@example.org` get two different new emails. There is one
exception: in a later users table whose column declares fewer
characters than the earlier value, that value is cut to fit and keeps
its tag, such as `maria.k7q2` for `maria.rossi.k7q2`. In the rare case
that another value already holds the cut form, the cut is shorter, or
the tag longer. Each run makes a new random key and never stores it,
so a second run on the same dump gives other values.
No replacement is a plain hash of its original.

A realistic `display_name` is a name from built-in lists of common
names. It is never the row's own original display name, compared
without case and without the spaces around it, but it can equal the
original display name of another row by chance. The report says so in
its not-checked lines.

A row whose login came earlier in the run gets the name of that login.
When that name is the row's own original display name, only this row's
display name is drawn again: it is then not the name that the login is
built from, and the new login and email stay the same.

The compare folds the Latin letters with accents or variant forms to
their base letters, as the collations of MySQL and MariaDB can: U+00C0
to U+024F (Latin-1 Supplement, Latin Extended-A and B, such as `í` in
`María` or the Romanian `ș` and `ț`) and U+1E00 to U+1EFF (Latin
Extended Additional, such as `ễ` in `Nguyễn`). So `María` and `Maria`,
or `Nguyễn` and `Nguyen`, are one name. A letter of two, such as `ǆ`,
`ǈ`, or `ẞ`, folds to `dz`, `lj`, or `ss`. A character whose Unicode
compatibility decomposition is ASCII letters or digits folds to them,
as the unicode collations compare it: the fullwidth, circled, math,
letterlike, and Roman numeral forms, the ordinal and modifier letters,
and the ligatures, so `Ⓛⓘⓢⓐ`, `ℒisa`, `Lisª`, and `𝐋𝐢𝐬𝐚` are `Lisa`,
and `ﬆ` is `st`. So do the digits of every script, and most letters
that the collations read as ASCII without such a decomposition, such
as the combining small letter `a` U+0363 or the insular `ꝺ`. Not yet
folded: the negative circled and squared letters U+1F150 to U+1F1AC
(such as `🅼` for `M`), a few other letters and number signs above
U+FFFF, and the spacing marks above U+FFFF that the collations skip,
such as U+1D165; a name written with them can get back an equal draw
by chance. Each
Unicode space in the name, such as the no-break space U+00A0 or the
ideographic space U+3000, compares as a plain space, and the
characters that the collations skip, such as the zero-width space
U+200B, the soft hyphen, a control character, or the Arabic tatweel
U+0640, are dropped. The compare also drops combining accent marks,
such as U+0301 after an `a`, and enclosing marks, such as the circle
U+20DD. A letter with no base letter, such as a schwa `ə` or a click
letter, is compared as it is.

A draw that equals the original under any collation's reading of it
is drawn again. The `ß` is read as `ss`, as the unicode collations
compare it, and as `s`, as `utf8mb4_general_ci` does, so `Lißa` is one
name with `Lissa` and with `Lisa`. The Swedish and Danish collations
read `ü` as `y`, the Danish ones also `ű` as `y` and `å` as `aa`, the
German phone-book ones (`german2`, `de_pb`) `ä`, `ö`, and `ü` as `ae`,
`oe`, and `ue`, and `latin1_german1_ci` and `latin1_spanish_ci` `æ` as
`a`. The Lithuanian collations read `y` as `i` and `ch` as `c`, and
the Latin ones (`roman`, `la`) `j` as `i` and `v` as `u`. The bytes of
the name are read as UTF-8, and also as latin1 (which MySQL reads as
cp1252) and as each other single-byte charset with Latin letters
(latin2, latin5, latin7, cp1250, cp1257, cp850, cp852, macce,
macroman, hp8), since a dump can declare one: in a `SET NAMES latin1`
dump, the bytes of `María` are latin1, not UTF-8. The readings are
those of MariaDB 11.8 and of the collations that MySQL shares with it.
The bytes of a name in another charset, such as dec8, keybcs2, or the
multi-byte gb2312, ujis, eucjpms, and euckr, are not read in that
charset.

The kept `ID` and `user_registered` can still link a row to the live
site: on a public WordPress site, `/?author=<ID>` and
`/wp-json/wp/v2/users/<ID>` show the original author's name and slug.
The report says so in its not-checked lines.

Because of the fixed `user_pass`, no one can log in with an old
password after an import of the output. Logging in to the imported
site is not handled yet.

### What a run stops on

A run stops with exit 1 when the input holds:

- a statement cut short, or a quote, a quoted name, or a comment that
  is never closed;
- `UPDATE`, `DELETE`, `INSERT ... SELECT`, `INSERT ... SET`,
  `LOAD DATA`, `CREATE TABLE ... SELECT`, MariaDB's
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
  users table;
- a hex or bit literal that is not well formed, such as `X'abc'`, or a
  column list or `CREATE TABLE` of more than 4096 columns;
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
  `SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ '...';`);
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
- rows of a table named like a users table whose columns are unknown:
  no column list, and no `CREATE TABLE` before them, or an
  `ALTER TABLE` that adds, drops, renames, moves, or changes a column
  (every `MODIFY` and `CHANGE`), an `ALTER TABLE IF EXISTS`, a
  `DROP TABLE`, or a `USE`, since; or a `CREATE TABLE IF NOT EXISTS`
  of a table that the dump did not drop first, or a second
  `CREATE TABLE` of a table, which the server may not use. With
  `--prefix`, this holds for a users table of any prefix;
- a comment, a run of spaces, a name, or a `DELIMITER` line longer than
  64 MiB, or a users row whose values, up to the last of its login,
  email, and display name, take more than 64 MiB;
- a users column that declares too few characters for its replacement,
  such as a `user_url` shorter than `https://example.com`.

A dump cut exactly between two statements is not detected: it reads as
a complete dump that ends early.

`REPLACE INTO`, `INSERT IGNORE`, and an `ON DUPLICATE KEY UPDATE`
clause of `col = VALUES(col)` items only are read like an `INSERT`.

The error goes to stderr. It names the input and, for a statement, its
line and kind; an error of an output also names the output. It holds no
value from the dump:

```text
wanonymizer: dump.sql:1: UPDATE: a statement of a kind that the run does not read
wanonymizer: dump.sql: cannot open the input: no such file or directory
wanonymizer: stdin: out/out.sql: cannot create the output: no such file or directory
wanonymizer: dump.sql: stdout: cannot write the output: broken pipe
```

A failed run never leaves output that looks complete. With `-o`, it
leaves no file, and with `--report`, no report file. On stdout, while
stdout is still writable, the output ends with these lines, so an
import of it fails. SIGINT, SIGTERM, and SIGHUP end a run the same way,
also while it waits for input; while a write to stdout is blocked (a
pipe that its reader does not read), the run removes its files and
exits 1 within about a second, and stdout cannot take these lines:

```sql
-- wanonymizer: the run failed; this dump is incomplete
wanonymizer: run failed, dump incomplete;
```

The last line ends in the dump's current delimiter. So
`wanonymizer anonymize dump.sql | mysql db` fails at that line, also
without `set -o pipefail`.

### The report

At the end of a successful run, the text report goes to stderr. A
failed run prints only its error. The report lists:

- each users table, with its row count and its replaced, emptied, and
  kept columns;
- each column of a users table that no rule names, as not checked;
- each table without a rule, with the number of rows removed;
- the lines on what the run did not check.

For example:

```text
wanonymizer <version> report, realistic style
users table wp_users: 4 rows
  replaced: user_login, user_pass, user_nicename, user_email, user_url, display_name
  emptied: user_activation_key
  kept: ID, user_registered, user_status
  not checked: acme_note
table without a rule wp_acme_visits: 3 rows removed
not checked by this run:
  - ...
```

With `--report FILE`, the JSON report holds the same facts, under the
keys `format`, `version`, `style`, `users_tables` (each with `name`,
`rows`, `replaced`, `emptied`, `kept`, and `not_checked`),
`tables_without_rule` (each with `name` and `rows_removed`), and
`not_checked` (the lines on what the run did not check).

Neither report holds a value from the dump: only table names, column
names, and counts.

### What it does not cover yet

- The other WordPress core tables, such as usermeta, posts, comments,
  and options: their rows are removed for now. Also values inside
  PHP-serialized or JSON data, and logging in after an import.
- A sweep of the tables and columns that no rule names.
- WooCommerce data.
- A project config, for rules of your own plugins' tables and columns.
- The columns of a users table that no rule names, such as a plugin's
  column. They are kept as they are, and the report names them as not
  checked: they can still hold personal data.

Until these are done, check the output yourself before you share it.
What is fit to share with a given recipient remains your decision.

## Install

These are the channels of the first release, which is not out yet.

- Homebrew (macOS):

  ```sh
  brew install --cask stefanoginella/tap/wanonymizer
  ```

  The fully qualified name trusts only this cask, because Homebrew
  requires explicit trust for non-official taps. To use the short name
  `wanonymizer`, first run:

  ```sh
  brew tap stefanoginella/tap
  brew trust --cask stefanoginella/tap/wanonymizer
  ```

- Debian and Ubuntu: download the `.deb` for your CPU (amd64 or arm64)
  from the [releases page](https://github.com/stefanoginella/wanonymizer/releases),
  then run `sudo apt install ./wanonymizer_<version>_linux_<cpu>.deb`.

- Fedora, RHEL, and other RPM systems: download the `.rpm` for your CPU
  (amd64 or arm64), then run
  `sudo dnf install ./wanonymizer_<version>_linux_<cpu>.rpm`.

- Archives: a `.tar.gz` for macOS and Linux and a `.zip` for Windows,
  each for amd64 and arm64, on the releases page. An archive has no top
  folder: it unpacks `LICENSE`, `README.md`, and the binary into the
  folder you unpack it in, where `tar` replaces files of the same name.
  So unpack it into an empty folder:

  ```sh
  mkdir wanonymizer
  tar -xzf wanonymizer_<version>_<os>_<cpu>.tar.gz -C wanonymizer
  ```

  ```powershell
  Expand-Archive wanonymizer_<version>_windows_<cpu>.zip -DestinationPath wanonymizer
  ```

  Then put `wanonymizer` (or `wanonymizer.exe`) on your `PATH`.

- From source, with Go 1.27.4 or later:

  ```sh
  go install github.com/stefanoginella/wanonymizer/cmd/wanonymizer@latest
  ```

A tag with a prerelease suffix, such as `v1.2.0-rc.1`, is published as
a GitHub prerelease, with its files, checksums, and attestations; the
Homebrew cask, like `go install ...@latest`, stays on the last stable
release.

## Verify a download

Each release lists the SHA-256 of every archive and package in
`checksums.txt`. Download it next to your file, then run:

```sh
sha256sum --ignore-missing --check checksums.txt         # Linux
shasum -a 256 --ignore-missing --check checksums.txt     # macOS
```

On Windows, in PowerShell, print the file's SHA-256 and its line of
`checksums.txt`; the two hashes must be equal:

```powershell
(Get-FileHash -Algorithm SHA256 <file>).Hash.ToLower()
Select-String -SimpleMatch <file> checksums.txt
```

Each file of `checksums.txt` also has a GitHub build provenance
attestation. With the [GitHub CLI](https://cli.github.com/), this
command checks that the attestation of your file was signed by the
`release.yml` workflow of this repository:

```sh
gh attestation verify <file> --repo stefanoginella/wanonymizer \
  --signer-workflow stefanoginella/wanonymizer/.github/workflows/release.yml
```

## macOS: unsigned binaries

The macOS binaries are not signed or notarized. The Homebrew cask
removes the quarantine attribute itself. For a direct download, remove
it before the first run, or macOS blocks the binary:

```sh
xattr -dr com.apple.quarantine <path to the binary>
```

`<path to the binary>` is the unpacked `wanonymizer` binary, as in the
cask. Run it on the binary only: on a folder, it would also remove the
attribute from every other download in that folder.

## Development

You need Go 1.27.4 or later, `make`, and `curl`. On Linux and Windows,
you also need a C compiler (such as gcc) for `go test -race`: the race
detector needs cgo there. macOS needs none.

- `make tools` downloads the pinned versions of golangci-lint,
  GoReleaser, actionlint, and zizmor into `./bin/` (gitignored), each
  checked against its SHA-256 first, and replaces the copies that are
  there. It runs on macOS and Linux. The Makefile uses `./bin/` before
  the tools on your `PATH`.
- `make check` runs every check, fast to slow, and stops at the first
  failure: `gofmt -l` on the `.go` files that `./...` walks,
  `go vet ./...`, `golangci-lint run`, `go mod tidy -diff` (fails when
  `go.mod` or `go.sum` would change), `go test -race ./...`,
  `go build -o /dev/null ./...`, and a dependency check that fails when
  the binary's package graph holds `net`, `net/http`, `crypto/tls`,
  `os/exec`, or `database/sql`. `go vet`, `golangci-lint`, and the
  dependency check run once per release target (macOS, Linux, and
  Windows, each on amd64 and arm64), with `CGO_ENABLED=0` as the
  release builds, then once more on your system with cgo as `go env`
  sets it, as `go install` builds: code built only for another system
  is checked, and so is code built only with cgo for your system. A
  file built both only with cgo and only for another system is not
  checked yet.
- `make snapshot` builds the release into `./dist/` (archives,
  packages, checksums, and the cask) and publishes nothing.

## License

[MIT](LICENSE).
