---
id: M-004
---

## Checklist

- [x] T-01: `internal/pseudo` replacement kinds for the sweep: same-shape phone (D-06) and the name-hint kinds (0d281f5: `Generator.Phone(orig, country)`; name kinds reuse FirstName, LastName, Name; pseudo tests pass under -race, vet and lint clean; later-task AC tests still red)
- [x] T-02: `internal/sweep` email, IP, and token detectors (Betterleaks v1.10.1 generator, patterns, MIT notice) and the name-hint list (809865b: 229 Betterleaks rules kept, 0 dropped for RE2; sweep tests pass but the phone test (T-03); vet, lint, deps, tidy, build clean outside internal/rewrite (T-04))
- [x] T-03: phone detector on `nyaruka/phonenumbers/v2` (D-05) with its region list; `make check` with the D-08 deny check (d9b8fb5: phonenumbers v2.1.0 and protobuf v1.36.11; every AC-02 and AC-04 sweep test passes; gofmt, tidy, build, the D-08 deny check on 6 targets and the host pass; vet and lint clean outside internal/rewrite (T-04); stripped binary +3.3 MB)
- [x] T-04: `internal/rewrite` string-leaf walk for serialized and JSON values, with a fuzz target (c806159: `rewrite.Walk`, `rewrite.WalkJSON`; rewrite tests pass under -race; fuzz by hand 2 min each: walk 49.9M, keep 45.3M, read-back 98.3M execs, no failure; gofmt, vet, lint, tidy, build, deps clean)
- [x] T-05: wire the sweep into `internal/anonymize` (kept rows, unnamed columns, kept values, known users, unreadable values, length cut) (79008a1, d2c9368, 840bd17, 162d67a, 49aad1b: every golden template matches but one cell that T-10 fixes; make fmt, vet, lint, tidy, build, deps clean; cmd tests still red wait on T-06, T-07, T-08, T-10)
- [x] T-10: the M-003 unnamed-column regression test to the swept result (D-01, D-24); the email and IP hints stay as built (D-18) (772b3f3: the test passes at HEAD with no production change; gofmt, vet, lint clean; T-07 keeps `acme_owner_email` named in the text block of `wp_options` and in `swept_columns`)
- [x] T-11: faster phone detector: the matcher on windows around digit runs only (21bd997: same matches as before on 111,105 fixture cases and 4.3M generated strings, 0 differences; sweep.Value on phone-dense rows 0.22 to 1.15 MB/s (170 B), 0.29 to 1.29 MB/s (1 KB); make check passes)
- [x] T-06: `--strict` (D-02) in the CLI and the engine (6874ea4: strict golden tests and `--help` pass in all 8 runs; fmt, vet, lint, tidy, build, deps clean; strict report assertions wait on T-07)
- [x] T-07: `internal/report` swept and strict sections, the `swept` class, the new not-checked lines (07c030c: `go test -race ./...` passes but the 64 MB memory test (T-08); make check steps clean on 6 targets and the host)
- [x] T-08: golden dumps and templates, plugin canaries, memory tests at 128 MB (D-14), swept-table memory test, throughput (D-13) (templates and canaries in 54f97f9, memory tests in a58355d; 7ec69db: `TestAnonymizeSweepsALargePluginTableInBoundedMemory`, 144 MB swept table, peak heap 15 MB, 5.4 s, skipped under -short and -race (112 s under race); make check passes; throughput in `## Learnings`)
- [ ] T-12: skip the phone matcher for ISO dates and datetimes inside text
- [ ] T-09: README, `architecture.md`, `testing.md`, `glossary.md`
- [ ] review
- [ ] verify

## AC tests

- 54f97f9: go test -short ./... → 28 failing in cmd/wanonymizer (rows without a rule still removed, `-strict` not defined, report class still `not_checked`, `rows_removed_without_rule` > 0); internal/sweep has no non-test files; internal/rewrite: undefined `rewrite.Walk`, `rewrite.WalkJSON`
- 939602c: go test -race -run TestAnonymizePrefixGivesRulesOnlyToTheCoreTablesOfThatPrefix ./cmd/wanonymizer/ → green: the code already gives the hinted serialized `email` field of `wp_sitemeta` row 49 the email replacement (D-24, gate 3)
- a58355d: go test -race -run 'TestAnonymizeStreamsALargeDumpInBoundedMemory|TestAnonymizeFirstPassKeepsMemoryBounded' ./cmd/wanonymizer/ → green: T-01 to T-07 already keep and sweep rows without a rule under 128 MB (peak heap 63 MB and 27 MB; D-25, gate 3)

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-15 | Name hints (D-04) apply only to names that no rule names: unnamed columns, keys without a rule, and fields inside swept values; a value that a rule keeps is swept by the value detectors only | Kept core settings such as `require_name_email`, `admin_email_lifespan`, and `welcome_email` hold no personal data under their hint word, and a hint replacement breaks them (AC-08, M-003 kept values) | Hints on every swept name: WordPress settings break |
| D-16 | The bare word `key` is not a hint; `api_key` and the other key compounds of D-04 are | `meta_key`, `cache_key`, and `option_name` style columns hold names, not secrets | `key` as a hint: every meta and cache key emptied |
| D-17 | "Fixed-prefix" (D-11) leaves out Betterleaks' semi-generic rules (a provider word, then `=`, then a value: 185 rules), the `skipReport` rules (43), the generic rules (4), and the rules of one file type (4); 229 rules are kept | The name hints of D-04 cover a value found by its name, and an assignment shape matches config text in post content | Keep the semi-generic rules: more hits on plain text |
| D-18 | An email- or IP-hinted field gets the hint's replacement whatever its value, a D-10 email and a D-07 kept address (`127.0.0.1`) included (spec D-24) | AC-04: a hint replaces "whatever its value"; IP-named plugin fields mostly hold visitor addresses | Keep D-10 emails and D-07 addresses under a hint too: 8 AC tests break (gate 3, the user chose the hints, 2026-12-05) |
| D-19 | The hint list adds `your_name` (Contact Form 7's default field) and `tel`, and `license_key` as a secret | Within the D-04 kinds: a full name, a phone, and a key; AC-08 asks for keys emptied | Only the words of D-04: CF7 names and license keys stay |
| D-20 | The phone matcher stays at VALID (D-05) with a post-filter: 7 or more digits; not inside a longer letter or digit run; a number without `+` is no bare digit run and is grouped as its region writes it (EXACT_GROUPING, or STRICT_GROUPING with the region's first group on its own); overlapping matches: the longest wins | At VALID alone, India's metadata matches 2024–2026 Unix timestamps and Spain's matches ZIP+4 `90210-1234`, which AC-02 keeps | Leniency STRICT_GROUPING: a departure from D-05, and it still matches `90210-1234` |
| D-21 | Inside a value that rules rewrite field by field (`_wp_attachment_metadata`, `site_admins`), the fields no rule names are not swept | The pack chose those fields, and a sweep after the rewrite could replace a replacement again | Sweep the other fields: double replacement of ruled fields |
| D-22 | A whole MySQL date, datetime, or time value is not swept, and a digits-only part skips the phone matcher; the known-user index holds a SHA-256 of each lower-cased value, and a value longer than the longest indexed one is not looked up | The matcher ran 15 regions over each datetime (446 s for the first-pass memory test); the index then grows with the number of users only | Match every value: 10-minute test timeouts, and memory that grows with long display names |
| D-23 | In `sweep.Value`, secret and address hints empty first, then known users, then the other hints, then the detectors; a value that a hint changes counts under each detector that finds something in it, and as a name hint only when none does | AC-07 pins `acme_ip_log` (`8.8.4.4`) as one IP change | Count every hinted change as a name hint |
| D-26 | Replaces M-004.D-14: memory grows with each distinct email that the sweep replaces (about 590 B of heap each, stored so that equal addresses get equal replacements with no clash); the 128 MB ceiling holds for the memory tests, whose swept-table test draws its emails from a fixed pool; the README and the testing.md risk row name the growth | The user's choice at gate 3 (2026-12-05): the no-clash rule of the email replacement stays for every email | B: swept emails made from the run key with no stored entry (memory flat, rare clashes); C: the tables in a temporary file (I/O, and originals on disk) |

## Learnings

- D-13 throughput on a generated ~1 GB dump (FILE, `-o`, 3 runs, median, this machine): before the sweep (aaf00f9) 218 MB/s, 47.8 MB RSS; before T-11 3.99 MB/s, 301.6 MB RSS; at 7ec69db 3.92 MiB/s and 424.7 MB RSS with ISO dates in post text, 16.2 MiB/s with word dates (23.1 MiB/s without the 210 MB plugin table of 402,634 distinct emails and phones). Each phone-like span, and each ISO date inside text, costs about 140 µs in the phone matcher; plain text sweeps at about 280 MB/s. T-12 re-measures.
