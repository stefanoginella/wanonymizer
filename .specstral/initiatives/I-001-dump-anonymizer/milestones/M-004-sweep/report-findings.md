# M-004 report.md: ## Findings

The review of round 1 (diff aaf00f9..823f96d, 8 lenses plus 8 follow-up reviewers on the files the first ones did not read; 5 panels of 3 and 46 single verifiers). Each row as in [report.md](report.md) `## Findings`, with the location, the full text, and the verdict evidence. Results that read "fix round 1" are open until that round closes them.

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | correctness | internal/anonymize/anonymize.go:1409 | wrong-result: a user_url equal to the site URL makes the kept `siteurl` and `home` a known-user URL at example.com on a FILE input; the site breaks | gate 3 → D-27 (amendment); fix round 1 (panel 3/3 confirmed, red repro) |
| F-02 | High | high | no | spec/intent | internal/anonymize/sweep.go:88 | ac-not-met: a hint on a column or key is lost when its value is serialized or JSON (leaves take their own names; list items "0"), so secrets and digit-only phones stay (AC-04) | fix round 1, D-31 (panel 3/3, red repro) |
| F-03 | High | high | no | security | internal/sweep/hints.go:113 | sensitive-data-exposure: `pass`, plurals, one-word compounds, and `mail_key` are no hints; WP Mail SMTP's password and its encryption key stay (AC-08) | fix round 1, D-31 (panel 3/3, red repro) |
| F-04 | High | high | no | data/API contract | internal/anonymize/anonymize.go:897 | contract-undocumented: a kept column's swept rows count only the INSERTs where the sweep changed something; an unchanged kept column is never listed (AC-07) | fix round 1 (panel 3/3, red repro; kept-key sub-claim refuted: README.md:880-881 documents it) |
| F-05 | High | high | no | security | internal/rewrite/walk.go:92 | sensitive-data-exposure: emails and public IPs used as serialized array keys or JSON object keys are never swept (AC-02) | fix round 1 (panel 3/3, red repro) |
| F-06 | Medium | high | no | spec/intent | internal/sweep/phone.go:352 | ac-not-met: a `00` number written as one digit run is never found (D-05) | fix round 1 (confirmed, red repro) |
| F-07 | Medium | high | no | spec/intent | internal/sweep/ip.go:45 | ac-not-met: the version exception matches `version` as a substring, so IPv4 under `conversion_log` stays | fix round 1 (confirmed, red repro) |
| F-08 | Medium | medium | no | spec/intent | internal/anonymize/anonymize.go:1567 | ac-not-met: fields no rule names inside field-rewritten values are not swept (D-21 narrowed D-01) | gate 3 → D-21 withdrawn; fix round 1 (confirmed) |
| F-09 | Medium | medium | no | spec/intent | report.md:42 | ac-not-met: D-26 replaces D-14 outside the spec amendments | rejected: no AC needs flat memory; build-rules: a departure from a spec D-## is a record row that names it (D-26 does); M-002 plan.md:19 accepted email-table growth |
| F-10 | Medium | high | no | data/API contract | internal/anonymize/anonymize.go:1126 | contract-undocumented: an unreadable value with unknown columns is counted with key "" and column "" ("key :") | fix round 1 (confirmed) |
| F-11 | Medium | high | no | spec/intent | internal/anonymize/sweep.go:101 | edge-path: one unreadable serialized-looking leaf empties a whole JSON value (AC-05) | fix round 1 (confirmed, red repro) |
| F-12 | Medium | high | no | correctness | internal/sweep/sweep.go:104 | edge-path: a known user's email in a short column is cut by bytes into no email | fix round 1 (confirmed, red repro) |
| F-13 | Medium | medium | no | correctness | internal/sweep/hints.go:101 | wrong-result: hint words inside setting names replace flags and choices (`email_type`, `geo_ip_enabled`) | fix round 1, D-32 (confirmed, red repro) |
| F-14 | Medium | medium | no | correctness | internal/sweep/ip.go:54 | wrong-result: `Chrome/131.0.0.0` in a user agent is replaced as an IP (AC-02 keeps versions in text) | fix round 1 (confirmed, red repro) |
| F-15 | Medium | high | no | security | internal/sweep/ip.go:40 | sensitive-data-exposure: a public IPv6 right after `IP:` or `IPv6:` stays | fix round 1 (confirmed, red repro) |
| F-16 | Medium | high | no | security | internal/sweep/sweep.go:334 | sensitive-data-exposure: an email in a phone-hinted field stays | fix round 1 (confirmed, red repro) |
| F-17 | Medium | high | no | security | internal/sweep/token.go:68 | sensitive-data-exposure: teams-webhook and jwt-base64 rules cut only a fragment of the token | fix round 1 (confirmed, red repro) |
| F-18 | Medium | high | no | security | internal/anonymize/anonymize.go:1499 | sensitive-data-exposure: --strict keeps hex literals of unnamed columns and reports 0 values emptied | fix round 1, D-33 (confirmed, red repro) |
| F-19 | Medium | high | no | security | internal/anonymize/anonymize.go:656 | insecure-default: under `--prefix`, another prefix's users table keeps logins and hashes while `--help` says no password works | fix round 1 (docs; D-31 empties `user_pass`) (confirmed, docs part) |
| F-20 | Medium | high | no | performance | internal/sweep/phone.go:99 | quadratic: the phone overlap check is O(N²) in one value | fix round 1 (confirmed, timing) |
| F-21 | Medium | high | no | performance | internal/sweep/ip.go:51 | quadratic: IPv4 against IPv6 spans O(N4×N6) | fix round 1 (confirmed, timing) |
| F-22 | Medium | high | no | performance | internal/report/report.go:908 | quadratic: the text report scans every swept and emptied column per table | fix round 1 (confirmed, timing) |
| F-23 | Medium | high | no | data/API contract | internal/sweep/hints.go:11 | breaking-change: a UNIQUE column under a secret hint gets '' in every row; the import fails | gate 3 → D-29; fix round 1 (confirmed, red repro) |
| F-24 | Medium | high | no | data/API contract | internal/sweep/sweep.go:312 | breaking-change: IPv4 replacements collide in a UNIQUE column (768 addresses) | gate 3 → D-29; fix round 1 (confirmed, red repro) |
| F-25 | Medium | high | no | data/API contract | internal/pseudo/phone.go:37 | breaking-change: phone replacements collide (no clash check) | gate 3 → D-29; fix round 1 (plausible; red unit test: 25 of 20,000) |
| F-26 | Medium | high | no | documentation quality | README.md:738 | doc-wrong: `(+44) …` loses its country code and equal numbers differ (pseudo/phone.go:60) | fix round 1 (confirmed, red repro) |
| F-27 | Medium | high | no | documentation quality | README.md:956 | doc-wrong: the JSON lacks the --strict emptied counts, the key tables' swept rows, and a strict mark, against "the same facts" | fix round 1, README wording (confirmed) |
| F-28 | Medium | high | no | documentation quality | THIRD_PARTY_NOTICES:37 | doc-wrong: phonenumbers' Apache-2.0 libphonenumber files and the Go standard library notice are missing | fix round 1 (confirmed) |
| F-29 | Medium | high | no | documentation quality | scripts/gen-token-patterns.py:61 | ac-not-met: name-anchored rules (bitly, amplitude, …) are kept and cut hex digests in text (AC-02) | fix round 1 (confirmed, red repro) |
| F-30 | Medium | medium | no | documentation quality | cmd/wanonymizer/testdata/uat/M-004.AC-08-import-check.md:31 | doc-wrong: with WPForms, step 5 fails by design (data under `value`) | gate 3 → D-28 AC-test commit (confirmed) |
| F-31 | Medium | high | no | spec/intent | internal/sweep/tokens_gen.go:223 | ac-not-met: Stripe `whsec_` secrets are never found (D-08) | gate 3 → D-30; fix round 1 (confirmed, red repro) |
| F-32 | Medium | high | no | spec/intent | cmd/wanonymizer/core_test.go:99 | plan-drift: the AC-04 grid (each hint kind as column, key, serialized key, JSON property) is partly covered | gate 3 → D-28 AC-test commit (confirmed) |
| F-33 | Medium | high | no | spec/intent | cmd/wanonymizer/testdata/wp-single-7.1.sql:400 | plan-drift: AC-01 places hold one detected kind each, and no known-user value | gate 3 → D-28 AC-test commit (confirmed) |
| F-34 | Medium | high | no | correctness | internal/sweep/tokens_gen.go:199 | edge-path: the sentry-org-token cut also removes the byte after the token | fix round 1 (confirmed, red repro) |
| F-35 | Medium | high | no | security | internal/report/report.go:637 | sensitive-data-exposure: on stdin, known-user values before the users table stay and the report says they are replaced | fix round 1 (confirmed) |
| F-36 | Medium | high | no | security | internal/report/report.go:71 | sensitive-data-exposure: no not-checked line for keys without a provider prefix | rejected: AC-07 (spec.md:48) names the three required lines and report.go:71-76 hold them; spec.md:33 puts entropy keys out of scope; README.md:826 lists the limit |
| F-37 | Medium | high | no | test quality | cmd/wanonymizer/testdata/mysqldump-8.4.prefix-wp2.want.sql:129 | tautological-assertion: `{{any}}` cells accept any value | gate 3 → D-28 AC-test commit (confirmed) |
| F-38 | Medium | high | no | test quality | cmd/wanonymizer/core_report_test.go:136 | missing-ac-test: unreadable values in plugin keys and kept values (AC-05) | gate 3 → D-28 AC-test commit (confirmed) |
| F-39 | Medium | high | no | test quality | cmd/wanonymizer/swept_memory_test.go:43 | skip-marker: the swept-table memory test never runs in CI | fix round 1 (confirmed) |
| F-40 | Medium | high | no | test quality | cmd/wanonymizer/edge_cases_test.go:214 | missing-ac-test: the extra not-checked line check was deleted | rejected: edge_cases_test.go:215 runs checkSweepLimits, which failed on both old lines put back |
| F-41 | Medium | high | no | test quality | cmd/wanonymizer/helpers_test.go:500 | missing-ac-test: no non-zero known-user count in the text report | gate 3 → D-28 AC-test commit (confirmed) |
| F-42 | Medium | high | no | test quality | internal/sweep/sweep_test.go:293 | shape-only-assertion: a cut email is checked by shape only | gate 3 → D-28 AC-test commit (confirmed) |
| F-43 | Medium | high | no | test quality | internal/sweep/sweep.go:257 | missing-ac-test: the limit inside longer text and its emptying | gate 3 → D-28 AC-test commit (confirmed, mutants survive) |
| F-44 | Medium | high | no | test quality | internal/sweep/sweep_test.go:263 | missing-ac-test: a version under a version name inside text | gate 3 → D-28 AC-test commit (confirmed, mutant survives) |
| F-45 | Medium | high | no | test quality | internal/anonymize/sweep.go:63 | missing-ac-test: the refit of a serialized/JSON value | gate 3 → D-28 AC-test commit (confirmed, coverage 0) |
| F-46 | Medium | high | no | test quality | internal/rewrite/json.go:388 | missing-ac-test: a changed JSON string with json_encode escapes | gate 3 → D-28 AC-test commit (confirmed, coverage 0) |
| F-47 | Medium | high | no | test quality | internal/anonymize/anonymize.go:1017 | missing-ac-test: --strict on a key table's unnamed column | gate 3 → D-28 AC-test commit (confirmed, mutant survives) |
| F-48 | Medium | high | no | test quality | internal/sweep/ip.go:55 | missing-ac-test: IPv4 at a sentence end vs a five-part number | gate 3 → D-28 AC-test commit (confirmed, mutants survive) |
| F-49 | Medium | high | no | test quality | internal/sweep/sweep.go:178 | missing-ac-test: D-23 counts of secret-hinted values | gate 3 → D-28 AC-test commit (confirmed, mutants survive) |
| F-50 | Medium | high | no | test quality | internal/sweep/sweep.go:304 | missing-ac-test: hinted email/IP column too short | gate 3 → D-28 AC-test commit (confirmed, coverage 0) |
| F-51 | Medium | high | no | test quality | cmd/wanonymizer/testdata/mysqldump-replace-latin1.want.sql:74 | missing-ac-test: a latin1 value swept in part | gate 3 → D-28 AC-test commit (confirmed) |
| F-52 | Low | high | no | documentation quality | README.md:672 | doc-wrong: a whole date under a secret or address hint is emptied, against the flat date rule | fix round 1 |
| F-53 | Low | high | no | documentation quality | README.md:825 | doc-wrong: `\u` escapes inside a JSON value are decoded and swept; only JSON inside text is not read (also report.go:77) | fix round 1 |
| F-54 | Low | high | no | documentation quality | README.md:833 | doc-missing: an email with a non-ASCII local part is only partly replaced | fix round 1 |
| F-55 | Low | high | no | documentation quality | README.md:1038 | doc-wrong: the archive file list leaves out THIRD_PARTY_NOTICES | fix round 1 |
| F-56 | Low | high | no | documentation quality | README.md:919 | doc-wrong: the report example does not add up | fix round 1 |
| F-57 | Low | high | no | documentation quality | .specstral/architecture.md:31 | doc-unclear: "and" dropped in the format line | fix round 1 (session) |
| F-58 | Low | high | no | simplicity | internal/anonymize/anonymize.go:417 | naming: the modeDrop comment leaves out --strict | fix round 1 |
| F-59 | Low | medium | no | security | internal/anonymize/sweep.go:27 | sensitive-data-exposure: hex and bit literals pass unswept with no not-checked line | fix round 1 |
| F-60 | Low | medium | no | security | internal/sweep/email.go:14 | sensitive-data-exposure: domains like `10x.vc` are taken for retina image names | fix round 1 |
| F-61 | Low | high | yes | security | internal/report/report.go:469 | sensitive-data-exposure: a swept key name with an IPv4 of 5 digits or fewer is printed unmasked | listed |
| F-62 | Low | medium | no | data/API contract | internal/anonymize/anonymize.go:698 | breaking-change: no CREATE TABLE or a TEXT column gives no length limit, so a grown value can pass the column (also anonymize.go:964) | listed |
| F-63 | Low | high | no | simplicity | cmd/wanonymizer/swept_memory_test.go:157 | duplicate-logic: the generator copies memory_test.go's Read | listed |
| F-64 | Low | medium | no | simplicity | internal/anonymize/sweep.go:106 | duplicate-logic: looksJSON repeats WalkJSON's first check | listed |
| F-65 | Low | low | no | simplicity | internal/sweep/token.go:79 | unneeded-code: a hand-written keyword automaton | listed (+34 more Low: duplicated count structs, test-helper duplication and comments in AC-test files (S6 to S14, O15 to O22, C10, C11, Q9 to Q13, Q22 to Q27), X13 JSON escapes of `<`, X16 Italian canaries, verifier leads F-08 `.jpg` domain and F-12 login cut, F-40 subtests) |
