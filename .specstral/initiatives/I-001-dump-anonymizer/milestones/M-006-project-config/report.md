---
id: M-006
---

## Summary

M-006 builds the project config: `anonymize --config FILE` with its local sibling `<name>.local<ext>`; the longest-suffix table match (B-020 settled); the config load with built-in rule overrides listed in the report (`packs.LoadWithConfig`, `BuiltinWithConfig`); the whole-table `action: keep | sweep | empty`; `internal/config`; the always list (`internal/always`, its own Aho-Corasick matcher, D-13) and the never list (`internal/sweep`); report keys `config_files`, `table_actions`, `config_overrides`, `always_replaced`, `never_kept`; `docs/packs.md` and a README section. AC tests: 7945060. Review: 8 lenses plus 5 reviewers of the files first left unread, 58 findings, verifiers on every Medium+, 2 fix rounds re-reviewed (combined and security). Verify passed (`make check` in full, AC-test commit red, DoD, `specstral check`).

Open blockers (8), for the user: two gate-3 questions (Q1: config tables over built-in tables, F-02, F-12, F-14; Q2: the always filler of non-ASCII entries, F-01, F-18, an AC-05 test change), and three review findings left after fix round 2 (F-56, F-57, F-58). The saved reproduction tests of the open findings are in `.specstral/.local/tmp/repro/` (kept for the session that decides them).

## Checklist

- [x] T-01: `packs`: the longest-suffix match of D-03 for `Matched` and `ColumnsUnknown`, with tests; roadmap B-020 settled (fc2412e)
- [x] T-02: `packs`: the config document load (override merge returning the replaced rules, D-02), the `action:` table key with its load checks (D-01), a config with no table valid; format tests; architecture.md lists the new key and the override rule (1785700; architecture.md at T-07)
- [x] T-03: `internal/config`: reading `--config` and its `.local` sibling, the local file format and its checks, load errors with `<file>:<line>` and no value from either list (6dce5d6)
- [x] T-04: `cmd/wanonymizer` and `internal/anonymize`: the `--config` flag, help, usage errors, the config pack and lists into the run; the whole-table actions; the report keys `config_files`, `table_actions`, `config_overrides` in text and JSON (379977d)
- [x] T-05: the always list: the filler kind in `internal/pseudo`, the whole-word matcher, its use on every string value that leaves the run, and the `always_replaced` count (80f8cdf)
- [x] T-06: the never list in `internal/sweep` and the `never_kept` count (67abfa8)
- [x] T-07: `docs/packs.md`, the README section, `testing.md`, and `architecture.md` (de0aab7; architecture.md area files `structure.md` and `pack-format.md`)
- [x] review (lenses: spec/intent, correctness, security, simplicity, test quality, performance, data/API contract, documentation quality, and one more reviewer each for simplicity, security, spec/intent, performance, data/API of the files first left unread; skipped: UI/a11y: no UI; agent instructions: no prompt, skill, agent file, AGENTS.md, or CLAUDE.md changed; 2 fix rounds; F-01, F-02, F-12, F-14, F-18, F-56, F-57, F-58 open as blockers)
- [x] verify (checker: `make check` passed in full: gofmt, vet and golangci-lint on 6 targets and the host, tidy, `go test -race ./...` with the memory tests, the memory tests without -race, build, check-deps; the internal and packs race tests rerun fresh; DoD: the config fixture's golden dump with canaries covers each new rule kind, README and docs/packs.md match a run; `specstral check` clean; AC-test commit 7945060 red at its commit; visual check skipped: no UI)
- [x] T-08: a config table takes a built-in table whole, listed in the report (spec D-19) (6462ed6, 0d56ec2)
- [x] T-09: the always filler keeps the entry's shape, lists match in the statement's charset (spec D-20) (7715787)
- [ ] review (amendments D-19, D-20)
- [ ] verify (amendments D-19, D-20)

## AC tests

- 7945060: go test -short ./cmd/wanonymizer/ ./packs/ → 12 failing in cmd/wanonymizer (`--config` is not a flag: exit 2; `docs/packs.md` missing), packs_test does not build (no `packs.LoadWithConfig`, `packs.Override`); green by design: the AC-01 contrast that a run without `--config` ignores a `wanonymizer.yaml` in the working directory
- ce86d27: go test -short -count=1 ./cmd/wanonymizer/ ./packs/ → 10 failing: a config action on a built-in suffix still fails with the D-10 load error, no `table, taken by` override, the always filler of a non-ASCII entry is ASCII only, the latin1 phrase stays, a varchar(24) value comes out at 25 characters (D-19, D-20)

## Blockers

- F-56: a dump name holding a never entry reaches stderr and the JSON report (AC-07); repro saved at `.specstral/.local/tmp/repro/never_name_report_repro_test.go`.
- F-57: a run stop error names a column or table holding an always entry (AC-07: error messages).
- F-58: a name filler in the report next to the kept identifier in the output maps the filler back to its entry; masking the occurrence (as the fallback does) would avoid it.

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | correctness | internal/always/always.go:58 | edge-path: an always entry with a non-ASCII letter is never matched in a latin1 statement or `_latin1` literal (panel: 3 confirmed) | blocker |
| F-02 | High | high | no | security | packs/packs.go:908 | insecure-default: a config suffix that ends in a built-in suffix (`wp_users`) takes the table by the longest suffix with no load error (D-10 bypassed) and no replaced-rule line (panel: 2 confirmed, 1 refuted citing D-03 and the AC-04 test's exact override list) | blocker |
| F-03 | High | high | no | security | packs/packs.go:1046 | sensitive-data-exposure: a config `when` block with other tests replaces core column rules unlisted, and the report calls the kept columns replaced | fixed in 267648e (red: when_override_repro_test.go: originals kept, config_overrides []) |
| F-04 | High | high | no | security | packs/packs.go:1090 | sensitive-data-exposure: a config exact key under a built-in key pattern (and the reverse) replaces the built-in rule unlisted | fixed in 2766f96 (red: config_key_pattern_override_repro_test.go, config_pattern_over_exact_repro_test.go: overrides []) |
| F-05 | Medium | high | no | documentation quality | internal/report/report.go:86 | doc-wrong: the report says the site domain was kept while the always list changed it (also spec/intent at :796) | fixed in 46fc2f7 (red at 6b6dcde: config_report_lines_repro_test.go: the "kept everywhere" line present) |
| F-06 | Low | high | yes | documentation quality | cmd/wanonymizer/anonymize.go:32 | doc-wrong: help "What stays: the site domain" without the always exception (lowered from Medium by its verifier) | fixed in 89a1a77 |
| F-07 | Medium | high | yes | documentation quality | internal/report/report.go:60 | doc-wrong: the not-checked line says only the core and WooCommerce packs have rules in a `--config` run | fixed in b133eef (red: config_report_lines_repro_test.go: the line does not name the config) |
| F-08 | Medium | high | no | documentation quality | docs/packs.md:178 | doc-wrong: an action-only table "never stops the run", but it does with `--prefix` (D-26); also data/API at the same line | fixed in 092b0da (docs), 356e6d8 (D-11, architecture) |
| F-09 | Medium | high | no | data/API contract | README.md:1554 | contract-undocumented: `swept_tables` "empty with --strict" is false with a config `sweep` table | fixed in 092b0da |
| F-10 | Medium | high | no | spec/intent | internal/report/report.go:1222 | ac-not-met: an always entry in a key, column, or table name reaches stderr and the JSON report (also security at :542) | fixed in 46fc2f7, dee4130 (red: always_keyname_repro_test.go, always_name_substring_repro_test.go: stderr and JSON hold the entry) |
| F-11 | Medium | high | no | spec/intent | internal/anonymize/address.go:413 | ac-not-met: the always list skips string literals outside rows (COMMENT, DEFAULT) | fixed in 46fc2f7 (red: always_ddl_repro_test.go: "Zorblex leads" kept) |
| F-12 | Medium | high | no | spec/intent | packs/packs.go:1430 | ac-not-met: a config `keep` or `empty` on a built-in-ruled table fails the load (D-10), while AC-03 and D-01 name any config table | blocker |
| F-13 | Medium | high | no | spec/intent | internal/sweep/sweep.go:216 | ac-not-met: never_kept counts cells, not kept values | fixed in 6b6dcde (red: never_kept_count_repro_test.go: Never = 1, want 2) |
| F-14 | Medium | high | no | test quality | packs/packs.go:920 | missing-ac-test: no test fails when the D-10 load check goes (mutation survived) | blocker |
| F-15 | Medium | high | no | test quality | cmd/wanonymizer/m006_config_test.go:68 | missing-ac-test: the text report of config-ruled core tables is not checked (mutation survived) | fixed in 198c05a (new test config_text_report_test.go) |
| F-16 | Medium | high | no | correctness | internal/always/match.go:190 | edge-path: an entry right after a JSON escape in text (Gutenberg attributes) stays (also security) | fixed in 46fc2f7 (red: escape_repro_test.go: n=1, two left) |
| F-17 | Medium | high | no | correctness | internal/always/match.go:203 | edge-path: a latin1 letter byte counts as a word boundary, so an entry inside a longer word is replaced | fixed in 46fc2f7 (red: always_latin1_word_repro_test.go) |
| F-18 | Medium | high | no | correctness | internal/pseudo/always.go:35 | edge-path: the ASCII filler of a non-ASCII entry has more characters than the entry, past its column (also data/API) | blocker |
| F-19 | Medium | high | no | correctness | internal/sweep/never.go:59 | edge-path: a never entry with a non-ASCII letter never equals a latin1 value | fixed in 6b6dcde (red: never_latin1_repro_test.go: never_kept 0) |
| F-23 | Low | medium | no | simplicity | internal/sweep/never.go:34 | duplicate-logic: new copies of ASCII lower-casing | fixed in 6b6dcde, 46fc2f7 |
| F-24 | Low | medium | no | simplicity | internal/anonymize/anonymize.go:1404 | duplicate-logic: the "--strict unless sweep" rule written twice | fixed in a335d6c |
| F-27 | Low | high | no | documentation quality | docs/packs.md:729 | doc-wrong: the report detail of `empty` and `keep` tables | fixed in 092b0da |
| F-28 | Low | high | no | documentation quality | docs/packs.md:568 | doc-wrong: an `action <action>` override line that never happens | fixed in 092b0da |
| F-29 | Low | high | no | documentation quality | docs/packs.md:707 | doc-unclear: the report example contradicts the quick-start config | fixed in 092b0da |
| F-30 | Low | high | no | documentation quality | docs/packs.md:618 | doc-unclear: the never examples are values the sweep keeps anyway | fixed in f6886fb (red: docs_never_example_repro_test.go) |
| F-31 | Low | high | no | documentation quality | docs/packs.md:687 | doc-wrong: a key named twice names the key | fixed in 092b0da |
| F-32 | Low | high | yes | documentation quality | README.md:1415 | doc-missing: a ruled table described as a core table | fixed in 092b0da |
| F-33 | Low | high | yes | documentation quality | cmd/wanonymizer/anonymize.go:21 | doc-missing: the help says every plugin table is kept and swept | fixed in 89a1a77 |
| F-34 | Low | high | no | data/API contract | README.md:1529 | contract-undocumented: the empty table's removed rows are text-only | fixed in 092b0da |
| F-35 | Low | high | no | data/API contract | packs/packs.go:1129 | contract-undocumented: the `when <cols>: field` override form | fixed in 092b0da |
| F-36 | Low | high | no | data/API contract | packs/packs.go:865 | contract-undocumented: overrides claimed in file order (also correctness at :1089) | fixed in b197e52 (red: override_order_repro_test.go: not sorted) |
| F-37 | Low | medium | no | data/API contract | internal/config/config.go:38 | format-unversioned: the local file's format rule | fixed in 092b0da |
| F-38 | Low | medium | no | data/API contract | cmd/wanonymizer/anonymize.go:144 | contract-undocumented: `--config=` empty silently reads no config | fixed in abd75bf (red: config_empty_flag_repro_test.go: exit 0, want 2) |
| F-39 | Low | low | no | spec/intent | .specstral/roadmap.md:8 | scope-creep: the roadmap's plugin list grew | rejected: a working-tree edit made outside this build, swept into 3057fd8; no unit work |
| F-50 | Medium | high | no | spec/intent | packs/address.go:135 | ac-not-met: a config country rule on a built-in address fails the whole load (D-14) | fixed in 70140cc (red: country_rule_repro_test.go: load fails) |
| F-51 | Medium | high | no | data/API contract | internal/anonymize/address.go:413 | contract-undocumented: the always list rewrote hex literals while the report says they were kept (D-15) | fixed in 46fc2f7 (red: always_hex_repro_test.go) |
| F-52 | Medium | high | no | security | README.md:1393 | insecure-default: the `.gitignore` advice misses local files of `.yml` configs and of names with no extension | fixed in 092b0da |
| F-53 | Low | low | no | security | docs/packs.md:685 | sensitive-data-exposure: a table name holding an entry reaches the report | fixed in dee4130 |
| F-54 | Medium | high | no | correctness | internal/report/report.go:82 | wrong-result: the report says statements without rows were kept while their strings are rewritten | fixed in 4339fca (red: statements_line_always_repro_test.go) |
| F-55 | Medium | high | no | security | packs/packs.go:1432 | sensitive-data-exposure: an override line names a config key pattern holding an always entry | fixed in dee4130 (red: override_name_repro_test.go) |
| F-56 | Medium | high | yes | spec/intent | internal/anonymize/anonymize.go:300 | ac-not-met: a name holding a never entry reaches stderr and the JSON report (also security) | blocker |
| F-57 | Medium | high | yes | spec/intent | internal/anonymize/anonymize.go:2102 | ac-not-met: a run stop error names a column or table holding an always entry (also :1124, :912; also security) | blocker |
| F-58 | Medium | medium | no | security | internal/always/always.go:186 | sensitive-data-exposure: a name filler in the report next to the kept identifier in the output maps the filler back to its entry | blocker |
| F-20 | Low | medium | no | simplicity | packs/packs.go:638 | unneeded-code: the actionLine plumbing | listed |
| F-21 | Low | low | no | simplicity | packs/packs.go:745 | duplicate-logic: each pack document parsed twice | listed |
| F-22 | Low | medium | no | simplicity | internal/config/config.go:279 | duplicate-logic: the YAML error unwrap written twice | listed |
| F-25 | Low | medium | no | simplicity | packs/address.go:128 | duplicate-logic: the address roles listed again | listed |
| F-26 | Low | medium | no | performance | internal/always/match.go:55 | unbounded-read: the matcher's full transition table grows with the list (50,000 entries about 368 MiB) | listed (+16 more Low: F-40 to F-49 in AC-test files and fixtures, read-only after 7945060, and the `.it` fixture domains; F-43 the config path names a brand; two verifier leads: packs/packs.go:1098 and cmd/wanonymizer/m006_helpers_test.go:98, listed: verifier lead, not reviewed) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-10 | (replaced by spec D-19) A config `action: keep` or `empty` on a table that a built-in pack already rules is a load error, as for any table whose merged rules hold column, key, `when`, address, or `locations` rules (B-025) | The plan's load check (`keep` and `empty` take no rules) applied to the merged table; the spec's ACs and D-01 name custom tables | The action replaces the whole built-in table: a second override path beside D-02, with no AC |
| D-11 | A table with an `action`, no match columns, and no column rules is `Matched` by its name alone, also when the dump gives no column names; with `--prefix`, a table of another prefix without column names still stops the run (M-005 D-26) | A one-line config table of suffix and action must cover a custom table without a CREATE TABLE before its rows, instead of stopping the run as `ColumnsUnknown` | `ColumnsUnknown` as for every named table: a config line that stops runs on dumps without column lists |
| D-12 | Every pack load error is a `packs.LoadError` with the YAML line, and the YAML library's message is rebuilt from names and fixed reasons | The constitution forbids an original value in an error, and the library's message can quote a value | Pass the library's message through, as `Load` did before: a value of a config document can reach stderr |
| D-13 | The always matcher is our own Aho-Corasick automaton in `internal/always`, folding ASCII case as it reads, with no new dependency | The constitution and `scripts/check-deps.sh` keep the shipped graph to two modules, and the automaton is about 200 lines | A published Aho-Corasick module: a third runtime dependency in a tool that handles personal data |
| D-14 | When a config rule takes the country of a built-in address out of `keep`, the address is dropped, its city and postcode fields take `empty`, and each changed built-in rule is listed as an override (F-50) | AC-04 and D-02: a config rule replaces the built-in rule and the load does not fail; a city or postcode rule cannot work outside an address, and `empty` leaves nothing of them | The load fails, as it did: D-02's rejected alternative. The city and postcode keep their rules: a load error, as a city rule needs its address |
| D-15 | The always list reads string values only: hex and bit literals keep their bytes (F-51) | D-07 says "every string value", and the project calls hex and bit literals other values (README, report lines); rewriting a blob can change binary data | Rewrite hex too: binary bytes change, and the report's "kept as they are" line is false |
| D-16 | The always and never lists follow the statement's charset (UTF-8, or cp1252 for latin1), and the always filler keeps the entry's shape: an ASCII letter for an ASCII letter, a non-ASCII letter of the same UTF-8 byte length (in cp1252 when the entry's letter is) for a non-ASCII letter, every other character kept (F-01, F-17, F-18, F-19) | One filler text per entry in the run that has the entry's length in bytes in every charset and its length in characters, so AC-05 and D-06's column fit both hold | An ASCII letter per UTF-8 byte: a longer value in characters, and no match in latin1 |
| D-17 | The config's key rules are a tier checked before the built-in key rules: a key that a config rule (exact or pattern) names takes it, and each built-in rule it takes the place of is listed (`key <built-in> for <config>`); a same-length pattern clash is checked only within a tier (F-04) | AC-04: the config rule applies in place of the built-in rule, and the report names it, for exact keys and patterns alike | Exact over pattern as before: a config pattern never applies over a built-in exact key, and a config exact key under a built-in pattern is unlisted |
| D-18 | A column that a config `when` block rules reports the weakest class of its rules (kept, then emptied, then replaced); built-in blocks keep the strongest (F-03) | The report must not call a value replaced when a config block keeps it; built-in classes stay as the M-005 and M-009 base compares pin them | Weakest for all blocks: changes the report of runs without `--config` (AC-01) |
| D-21 | A config table that takes a built-in table of its own suffix by an `action` keeps the built-in table's `match` columns unless it names its own; the name-only match of D-11 stays for config tables that take no built-in table (T-08) | A `keep` on `users` should take the tables that the built-in `users` table would rule, not every plugin table whose name ends in `users` | The config's own match columns only: a keep or empty that reaches plugin tables the user did not name |
| D-22 | The `table, taken by` line names what the config takes (spec D-19: an action on a built-in suffix, or a suffix that ends in one), whatever the dump holds; the docs say so, and that a full-name suffix such as `wp_users` matches nothing under `--prefix` (F-70) | D-19 defines the takeover by the config's suffixes, and the report's config lines are load facts, as every other replaced-rule line | List a takeover only when a dump table is taken: a run-time override list, unlike every other override line |
| D-23 | A dump table that the built-in `users` table would match still gives the sweep its known users when a config takes it; its rows follow the config's choice (F-84) | M-004 D-03: with a FILE, every user of the dump is known; D-19 drops the built-in rules of the taken table's rows, not the known users of the other tables | No known users once `users` is taken: logins and display names stay in every swept table |
| D-24 | (replaces part of spec D-20, the user's choice 2026-12-14, Q3) In the always filler, an ASCII digit becomes a digit drawn from the run key, like a letter; other characters that are not letters stay; an entry with neither a letter nor a digit is a load error; `always_replaced` and the domain line count only occurrences that changed (F-64) | An entry with no letter (a phone or card number, a year, an IP address) stayed as it was in every run and was counted as replaced, against AC-05 and D-06 | Every character that is not a space becomes a letter (shape lost); D-20 as written (letterless entries leak) |
| D-25 | (replaces part of spec D-20, the user's choice 2026-12-14, Q4) In a latin1 statement, each entry is matched both in its cp1252 bytes and in its UTF-8 bytes, each occurrence replaced by the filler in its own form; an entry that cp1252 cannot hold still matches its UTF-8 bytes (F-65) | Old WordPress sites store UTF-8 bytes in latin1 tables; the never list and the JSON path already read both forms, and the code before T-09 replaced the UTF-8 form | cp1252 only, as D-20 says: the UTF-8 form of an accented entry stays in plain and serialized values |

## Learnings

- The Write tool turns `<`-style escapes in a Go raw string into the characters; a test text with literal JSON escapes needs a byte-level check after writing.
- A review of a strict unit with config-driven behaviour finds most of its defects at the seams with earlier packs (key patterns, `when` blocks, addresses), not in the new code paths themselves.
