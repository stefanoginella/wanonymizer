# Roadmap

## Next

- Reversible pseudonymization: a mode that keeps an encrypted map of original and replacement values, and a command that restores them. The output of this mode stays personal data (R-002).
- Companion logs and files: debug.log, WooCommerce logs, Nginx and Apache access and error logs, and any text or CSV file, rewritten with the same replacements as the dump and packed with it.
- More name locales for `--locale`: `it`, `de`, `nl`, `pt-BR`, `en-GB`, `en-IE`, `en-AU`, `en-CA`, and others, each once a source with a licence that allows shipping is found for both its given names and its surnames ([R-005](research/R-005-name-sources.md) lists the gaps).
- More plugin packs: email, security, and log plugins (MailPoet, WP Mail SMTP, Wordfence, Redirection, activity logs); Easy Digital Downloads, LearnDash, MemberPress, BuddyPress, bbPress; the forms of Elementor and Bricks.

## Later

- A WP-CLI command or a WordPress plugin that wraps the tool on a live site.
- winget and Scoop packages for Windows.

## Backlog

- B-016: An email, phone, or token that the sweep's fit pass replaces in a JSON string written in mixed style (a raw é beside a `\u` escape, or a bare `/` beside `\/`) makes the walk write the whole string again, and that growth is not counted against the column; names go through `place()` since M-010's uat (F-50, F-51), the other kinds do not; also for names: a short name in a mixed-style string whose restyle costs more than emptying it frees is emptied unchecked (M-010 F-52), and a charset other than utf8 or latin1, or none declared, skips `place()`, so a known user's URL in a `\/` string goes over (M-010 F-53) (`internal/anonymize/sweep.go`, M-004 code) (added 2026-12-09)
- B-015: A latin1 dump of a site whose WordPress reads latin1 tables over a UTF-8 connection holds serialized values whose `s:N` counts UTF-8 bytes against fewer cp1252 bytes in the dump; the rewriter reads them as unreadable and empties them (`internal/rewrite/parse.go`; a lead of M-010 F-06's verifier, older than M-010) (added 2026-12-08)
- B-003: M-002 F-58, before the first release: the display-name redraw also folds the plane-1 letters and number signs that the collations read as ASCII (the negative circled and squared Latin letters U+1F150 to U+1F1AC, Latin Extended-F, archaic number signs), drops the plane-1 spacing marks that they skip (U+11000, U+1D165 to U+1D172, …), and reads a name's bytes in gb2312, ujis, eucjpms, euckr, dec8, keybcs2, and swe7 (added 2026-11-29)
- B-004: Before the first release, a reader-hardening milestone: the dump reader accepts only the statement forms that the D-06 tools write and stops on every other, instead of modeling where MySQL, MariaDB, and the mysql client end words, strings, and comments; it also covers M-002 F-97 (a MySQL dollar-quoted `$$…$$` routine body that hides a statement) and F-98 (the exempt sandbox line inside a USE under a `//` delimiter, where the mariadb client ends the statement at its `/`) and any later finding of that kind; the user's uat choice for M-002 (added 2026-11-29)
- B-005: Plugin fields inside a kept core serialized column (for example BuddyPress's hashed password and profile fields in `signups.meta`, M-003 F-14) belong to no milestone: the M-004 sweep covers tables and keys without a rule, and `meta` has a rule (`keep`); decide in M-004 or a plugin pack whether the sweep also reads inside kept serialized columns (added 2026-11-30)
- B-007: M-008 forms pack: Flamingo keeps a Contact Form 7 submitter's name outside the hinted `_field_your-name`: in the post meta `_from_name`, `_from` ("Name <email>"), and the contact's `_name`, in the search text of the `flamingo_inbound` and `flamingo_contact` posts' post_content (with a digit-only phone), and in their post_name slugs made from the email (`marguerite-v-kcnry-mail-dev`); seen in the M-004 AC-08 run on ddev (added 2026-12-06)

- B-008: A tripwire test that pins `extnPatternsForParsing` in `internal/phonenumbers`, so that an upstream sync that changes the extension labels forces a recheck of the proof of `extnPatternCannotMatch`; the differential test against v2.1.0 would not see a new label (M-009 T-03) (added 2026-12-07)
- B-009: Script and CI hygiene: the piped `run:` steps of `.github/workflows/ci.yml` have no pipefail, actionlint reports SC2337 on the `grep -q` of its release-dry-run step, and `scripts/speed-floor.sh` is committed without its executable bit (M-009 review) (added 2026-12-07)
- B-010: The phone-match cache can evict the entry it has just stored when every reference bit of a shard is set; evicting before storing keeps the hit rate (the output does not change) (M-009 fix round 1) (added 2026-12-07)
- B-011: The ordered stage decodes each value again after a worker has decoded it; passing the decoded value along saves about 0.17 s per 256 MiB (M-009 T-06) (added 2026-12-07)
- B-012: The macOS and Windows CI jobs run none of the memory tests that skip under -race (swept table, phone cache, users first); one more step costs about 40 s per runner (M-009 T-07) (added 2026-12-07)
- B-013: The tokenizer, the rules, and the writer still run on one goroutine, which caps the speed-up at about 3.8 times where few values hold digits (the no-plugin mix measured 3.35); M-009 left them out of scope (M-009 T-06) (added 2026-12-07)
- B-014: Switch the record line of our extension-regex check in `internal/phonenumbers/UPSTREAM.md` from `ours` to https://github.com/nyaruka/phonenumbers/pull/291, with the AC-05 test of `scripts/phonenumbers_copy_test.go` that requires an `ours` line, so the weekly watch follows the PR (M-009 D-10) (added 2026-12-07)
- B-017: The sweep's phone replacement draws only ASCII digits, so a phone in Arabic-Indic or full-width digits under a phone hint stays whole; the `phone` rule already draws any script (M-005 D-40, D-46); extending the sweep changes the M-009 base values it pins (M-005 fix round 1) (added 2026-12-10)
- B-018: The sweep's email pattern is ASCII-only: an address with an IDN domain, or a local part with `&` or `'` (which WordPress accepts), stays whole or in part wherever no email rule applies (M-005 review, F-49) (added 2026-12-10)
- B-019: R-008:23 lists the session `customer` keys with the `billing_` prefix that WooCommerce strips before it stores them, and R-009:24 says a ZIP+4 always compares by its ZIP; both were wrong against WooCommerce 11.3.1 (M-005 F-01, F-41); correct the research files, and the AC-04 reference matcher in `cmd/wanonymizer/woo_matching_test.go` still copies the old ZIP+4 reading (an AC-test change) (added 2026-12-10)
- B-020: With several packs, a later pack's table whose suffix ends in an earlier one (`acme_postmeta` after core `postmeta`) never matches without `--prefix`, though the package comment says no pack wins by order; settle it before the project config of M-006 (M-005 F-07) (added 2026-12-10)
- B-021: A city that a tax rate names is kept only where that rate's country and state fit the address; D-11 and AC-05 read it as kept wherever a rate names it (M-005 F-37) (added 2026-12-10)
- B-022: WooCommerce 11.3.1 writes the user meta `_wc_email_verification_reset_proof_<pfx>` (`key_hash`, `email_hash`, sha256 values), which R-008 and the WooCommerce pack do not name; the sweep's email hint turns both hashes into fake emails, so nothing original stays, but the key should be emptied beside `_wc_email_verification_key_*` and added to R-008 (M-005 uat, AC-08 run) (added 2026-12-11)
- B-023: WooCommerce 11.3.1 `WC_Helper::disconnect()` (includes/admin/helper/class-wc-helper.php:3216-3217) copies `auth_user_data` into `woocommerce_helper_data` as `last_disconnected_user_data`; the pack rules only `auth_user_data.name` (packs/woocommerce.yaml:428), so after a disconnect the WooCommerce.com account holder's name under `last_disconnected_user_data.name` is only swept and stays (its email is replaced by the email hint); pre-existing, found in the M-005 uat fix review (added 2026-12-11)

## Deferred

- Decide again on a real import into WordPress with WooCommerce in CI (due the first release; M-005 D-04)
