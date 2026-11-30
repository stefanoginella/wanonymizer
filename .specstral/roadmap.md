# Roadmap

## Next

- Reversible pseudonymization: a mode that keeps an encrypted map of original and replacement values, and a command that restores them. The output of this mode stays personal data (R-002).
- Companion logs and files: debug.log, WooCommerce logs, Nginx and Apache access and error logs, and any text or CSV file, rewritten with the same replacements as the dump and packed with it.
- More plugin packs: email, security, and log plugins (MailPoet, WP Mail SMTP, Wordfence, Redirection, activity logs); Easy Digital Downloads, LearnDash, MemberPress, BuddyPress, bbPress; the forms of Elementor and Bricks.

## Later

- A WP-CLI command or a WordPress plugin that wraps the tool on a live site.
- winget and Scoop packages for Windows.

## Backlog

- B-001: Rule: the Definition of Done in `constitution.md` names the `make check` steps as the Makefile runs them: gofmt on the files that `./...` walks, vet, lint, and the dependency check per release target and on the host, and `go build -o /dev/null ./...` (added 2026-11-27)
- B-002: Rule: the M-004 row of the I-001 plan names the columns of a ruled table that no rule covers, so M-004 sweeps them and ends the temporary exception of M-002 D-09 before the first release (added 2026-11-27)
- B-003: M-002 F-58, before the first release: the display-name redraw also folds the plane-1 letters and number signs that the collations read as ASCII (the negative circled and squared Latin letters U+1F150 to U+1F1AC, Latin Extended-F, archaic number signs), drops the plane-1 spacing marks that they skip (U+11000, U+1D165 to U+1D172, …), and reads a name's bytes in gb2312, ujis, eucjpms, euckr, dec8, keybcs2, and swe7 (added 2026-11-29)
- B-004: Before the first release, a reader-hardening milestone: the dump reader accepts only the statement forms that the D-06 tools write and stops on every other, instead of modeling where MySQL, MariaDB, and the mysql client end words, strings, and comments; it also covers M-002 F-97 (a MySQL dollar-quoted `$$…$$` routine body that hides a statement) and F-98 (the exempt sandbox line inside a USE under a `//` delimiter, where the mariadb client ends the statement at its `/`) and any later finding of that kind (the user's uat choice for M-002, added 2026-11-29)

## Deferred

- Decide again on a real import into WordPress with WooCommerce in CI (due M-005)
