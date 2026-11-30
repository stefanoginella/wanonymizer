---
id: M-003
---

## Summary

M-003 (feature, strict, uat: yes) gives every WordPress 7.1 core table its rules. AC-test commits: f279d97 (AC-01 to AC-08), a517fc5 (the AC-03 tag, D-20), 34b07d3 (a lint-only fix, D-24). AC-09 is the manual import check of `uat`; its procedure file in `cmd/wanonymizer/testdata/uat/` (T-07) names it, so `specstral check` reports its traceability error until then. Done: T-01 pack format (2796ee1), T-02 `internal/rewrite` (4eaa1a4), T-03 `internal/pseudo` kinds (27de82e). Build decisions D-14 to D-28 below; implementer briefs carry the ones their task touches.

## Checklist

- [x] T-01: `packs/` format 1 additions of D-06 (keys, patterns, remove, serialized paths, when blocks, new rule names), loader tests, the pack-format line of `architecture.md` (2796ee1: packs tests pass under -race; vet and lint clean outside internal/rewrite, which has no package until T-02; `architecture.md` line by the session)
- [x] T-02: `internal/rewrite`, the serialized reader and writer with field paths, double serialization, and the unreadable cases; unit, fuzz, and PHP-seed tests (4eaa1a4: the AC-06 rewrite tests pass under -race; fuzz by hand 3 min each, 56.8M and 50.5M execs, no failure; vet and build clean; golangci-lint: 2 issues in the AC test file, fixed by the D-24 AC-test commit)
- [x] T-03: `internal/pseudo` kinds name, first and last name, nickname, ip, filler, post-password (27de82e: pseudo tests pass under -race; vet, build, deps clean; lint only the 2 known AC-test issues)
- [x] T-04: `internal/anonymize` keys tables, when rules, serialized rules with D-05 emptying, report counts; `internal/report` additions of D-12 and AC-07 (267e116, cc1755f, 720ce66: internal/* and packs pass under -race, the M-002 tests and memory tests pass; vet, lint, tidy, build, deps clean; 11 core AC tests wait on T-05 to T-07; with a throwaway core pack outside the tree, every stdin template case and the report, insert-form, latin1, and prefix tests passed)
- [ ] T-05: `internal/anonymize` first pass over a regular file (D-09), user maps, prefix link, stdin fallback; memory test
- [ ] T-06: `packs/core.yaml`: every table, column, key, and pattern of the spec's Scope from R-004
- [ ] T-07: golden fixtures, README, `testing.md`, and the AC-09 procedure in `cmd/wanonymizer/testdata/uat/`
- [ ] review
- [ ] verify

## AC tests

- f279d97: go test -count=1 ./... → 11 failing in cmd/wanonymizer (core tables have no rules yet, so their rows are removed: templates differ at the first kept key-table row; no ruled_tables, key_tables, or unreadable_values in the report; no D-02, D-03, D-04, D-09 not-checked lines; the first-pass memory test finds no names), and internal/rewrite fails to build (no non-test Go files)
- a517fc5: go test -count=1 -run TestAnonymizeCoreDumpsMatchTheirTemplates ./cmd/wanonymizer/ → 9 failing at core_test.go:92: the output differs from the templates, the core rules do not exist yet (D-20, a tag-only change)
- 34b07d3: go test -count=1 ./internal/rewrite/ → green: the rewriter of T-02 (4eaa1a4) exists, and the commit only fixes two lint issues with no assertion change (D-24)


## Blockers

- Gate 3: the AC test `TestAnonymizeFirstPassKeepsMemoryBounded` (`cmd/wanonymizer/core_memory_test.go:71`, f279d97) writes `Rcnry-meta-N` into every usermeta row, `rich_editing` too, then scans the output for `rcnry` without case (line 155); AC-01 keeps `rich_editing` byte for byte, so correct code cannot pass. Give the kept key a non-canary value in a new AC-test commit (spec amendment, new approval)?

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-14 | New `--report` JSON keys under `"format": 1`: `ruled_tables` (the shape of `users_tables`), `key_tables` (`name`, `rows`, `rows_kept`, `rows_rewritten`, `rows_removed_by_rule`, `rows_removed_without_rule`, `keys_without_rule[{name,rows}]`, `other_keys_without_rule{keys,rows}`), and `unreadable_values[{table,key,values}]` | Set by the AC-test commit; new keys do not raise `format` (`architecture.md`) | One flat `tables` list for every kind: a reader cannot tell key counts from column counts |
| D-15 | A key row counts as rewritten when its key's rule replaces or empties, also when the value is empty or NULL | Counts follow the pack, so a user can audit them against it | Count only changed values: the counts depend on the data |
| D-16 | termmeta and blogmeta are key tables with no core key: their rows count as removed without a rule | The report names each key, as for any key table (constitution: never silent) | A plain table without a rule: its keys are not named |
| D-17 | `image_meta.keywords` is emptied element by element (`a:2:{i:0;s:0:"";i:1;s:0:"";}`); no element is removed | No element added or removed keeps every `r:`/`R:` slot in place (plan, `internal/rewrite`) | An empty array: changes the structure |
| D-18 | The multisite `wp_usermeta` keys of other sites (`wp_2_capabilities`, `wp_2_user_level`) are core keys and kept; the pack needs a pattern such as `{prefix}*capabilities` | WordPress stores them in the network's one usermeta table; AC-01 keeps every core key | `{prefix}capabilities` alone: the site-2 roles are removed and those users lose access |
| D-19 | A double-serialized value with a broken inner length is unreadable only when a rule's path goes through that string; with no rule it passes as a plain string | The rewriter reads a string as serialized only when a path enters it (plan) | Read every inner string: values that happen to look serialized are emptied |
| D-21 | A privacy-request post's `post_content` gets `[]` from a new rule `empty-list` in the fixed list, used in the posts table's `when:` block for `user_request` | D-06 grows the fixed rule list inside `format: 1`; one name per value shape keeps a pack readable and auditable, like `empty` (T-01 report) | A literal-value rule (`set: "[]"`): lets any pack hard-code values. A case in the engine for `user_request`: the pack stops being pure data |
| D-22 | Pack key names and `when` values compare in ASCII without case, like column names; `{prefix}` is allowed only at the start of a key name; a pattern's length counts its characters other than `*` and `{prefix}` | Matches how M-002 compares names; one place for the prefix keeps the overlap check simple (T-01) | Case-sensitive keys: a pack misses a key a plugin wrote in another case |
| D-23 | The rewriter reads a string again as serialized only when WordPress's strict `is_serialized()` (after `trim`) takes it so; a path walks into `O:` properties like array keys (private and protected names without their `\0Class\0` part) and follows `r:`/`R:` to the value they name; a replaced `S:` string is written as `s:` with its byte length | WordPress reads values the same way; the change lands in the referenced slot, and `serialize()` writes `s:` (T-02, checked with PHP 8.6) | Read every inner string that parses: plain text that looks serialized would be emptied when unreadable |
| D-25 | A guest comment author gets a name drawn from the original author name, equal for equal originals; the plan's "name of that email's identity" is not built | Spec AC-02 and D-09 say equal originals get equal names, and the AC-test fixture holds two guests with different emails and the same author name (T-03) | The email's identity: two equal author names get two names, against AC-02 |
| D-26 | `post-password` is the fixed value `wanonymizer-post` (`pseudo.PostPassword`); the README names it in backticks | A value that no other README text holds, so the AC-04 README check proves the README names it (T-03) | `wanonymizer`: the README already holds it in backticks |
| D-27 | `ip`: an original with `:` gets `2001:db8::` and 64 bits of the HMAC (at most 29 characters), else IPv4 where the column is too short; any other original one of the 768 IPv4 addresses of D-07 | D-07's "same family where it fits"; registration_log's `IP` is varchar(30) (T-03) | Always IPv4: IPv6 visitors lose their family |
| D-28 | Own-drawn first names, last names, nicknames, and names are drawn again while they fold as their original, as M-002 D-30 does for display names | A real "Maria" never comes back as "Maria" (T-03) | No redraw: a short word list gives the original back by chance |
| D-29 | Outside a users row, the `url` rule writes the fixed `https://example.com`; the email rule asks the users-row generator with the email only, so one address gets one replacement in every table | No identity is made per pingback, so memory does not grow with comments; AC-02 asks only for an address under `example.com` (T-04) | A per-original URL: one memo entry per comment |
| D-30 | The D-02 and D-03 not-checked lines show only when the run has a ruled table or a table of keys; the D-04 line also needs a users table and stays last; the lines on other tables and on serialized data are reworded to stay true with the core pack | A users-only dump keeps the M-002 lines (T-04) | Always show them: lines about tables the dump does not hold |
| D-31 | An unreadable value under a key that D-12 does not name is counted under the key `(a key that the report does not name)`; a serialized rewrite that changes nothing keeps the original bytes | No unsafe key name reaches a report; an unchanged value stays byte-identical (T-04) | Drop the count: an emptied value goes unreported |
