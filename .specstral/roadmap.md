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

## Deferred

- Decide again on a real import into WordPress with WooCommerce in CI (due M-005)

## Manual actions

- M-002: Push the unit branch with `git push origin i-001-dump-anonymizer` (this repository's `push-needs-approval` remote helper asks you first), then check that CI is green on draft PR #1.
