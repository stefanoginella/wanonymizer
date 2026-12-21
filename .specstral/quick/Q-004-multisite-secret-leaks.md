---
id: Q-004
title: multisite secret leaks
type: feature
rigor: strict
status: released
spec_hash: 9dff100180dbd1f8d381c7d2605d077a793651d0a0c198387c70d5a78a277032
ac_test_commits:
  - 5821e321d31bfcdfeae56b1096ee6f7be6eec4c8 9dff100180db
changelog:
  - "Security: WordPress keys, salts, and the mailbox password no longer leak on a multisite dump: a default run removes them from `wp_sitemeta`, and a `--prefix` run removes them from the options and sitemeta tables of every other prefix."
---

## Spec

On a multisite dump, two paths keep WordPress secrets in the output. A default run keeps the keys and salts that `wp_sitemeta` can hold as fallbacks (`nonce_key`, `logged_in_key`, the salts, `secret_key`): the options rules remove them, the sitemeta rules name none (B-046). With `--prefix`, the options table of another prefix keeps `auth_key` and `mailserver_pass`, against the README, which says the sweep empties them: the sweep sees only the column `option_value`, not the row's `option_name` (B-047). The fix removes the WordPress secrets from every options and sitemeta table, whatever the prefix, from one list that both tables share, so the two lists cannot drift apart: the 8 keys and salts, `secret_key`, `recovery_mode_auth_*`, `recovery_keys`, and `mailserver_pass`. The README says what a `--prefix` run removes from the options of another prefix. Source: .specstral/.local/review_external_tmp/wanonymizer-review.md

### Acceptance criteria

- AC-01: The output holds no sitemeta row of a WordPress secret, when a default run reads a multisite dump whose sitemeta holds the keys, salts, and `secret_key`.
- AC-02: The output holds no row of a WordPress secret in an options or sitemeta table of another prefix, and keeps that table's other rows as before, when a `--prefix` run reads a multisite dump.

## Route

quick

## Checklist

- [x] AC-01: no sitemeta row of a WordPress secret in a default run
- [x] AC-02: no secret row in another prefix's options or sitemeta with `--prefix`
- [x] review (skipped: UI/a11y: no UI; data/API contract: no public interface, stored format, or config key changes (D-02); agent instructions: no prompts or agent files)
- [x] verify (checker: make check pass at de80564; DoD golden canary test and README/pack docs pass; specstral check 0 errors; 5821e32 red, 2 failing as recorded; F-11 proof: a 70 MiB option_value before option_name with `--prefix wp_2_` exits 1 with the held-row stop)

## AC tests

- 5821e32: go test -run 'TestQ004' ./cmd/wanonymizer/ → 2 failing: wp_sitemeta keeps every secret row in a default run (AC-01); wp_options, wp_3_options, and wp_sitemeta keep every secret row under `--prefix wp_2_` (AC-02)

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | documentation quality | README.md:176 | doc-wrong: a config that takes the options table whole turns off the secret removal of `--prefix` | rejected: quote not found: docs/packs.md:199; the lead is B-066 |
| F-02 | Medium | high | no | documentation quality | README.md:1961 | doc-wrong: the report section says a table without a rule shows removed rows only with `--strict` | fixed in 650900c |
| F-03 | Low | high | no | documentation quality, spec/intent | README.md:1489 | doc-wrong: the sweep section says every row of a core table of another prefix is kept | fixed in 650900c |
| F-04 | Low | high | no | documentation quality, spec/intent | docs/packs.md:204 | doc-missing: the pack docs omit the secret removal from another prefix's options and sitemeta | fixed in 650900c |
| F-05 | Low | medium | yes | documentation quality | README.md:468 | doc-missing: the options row of the README does not list `secret_key` | fixed in 650900c |
| F-06 | Low | medium | no | documentation quality | README.md:2074 | doc-wrong: the JSON report section says removed rows show a `--strict` run | fixed in 650900c |
| F-07 | Low | high | no | simplicity | internal/anonymize/anonymize.go:1111 | duplicate-logic: keepSweptRow and sweepKeyToken copy the row tail of decide and rowToken | listed |
| F-08 | Low | medium | no | simplicity | packs/secrets.go:22 | duplicate-logic: a second exact-then-glob key matcher beside keyTier.rule | listed |
| F-09 | Low | high | no | simplicity | packs/secrets.go:38 | duplicate-logic: the mapping lookup closure copies the one in linesOf | fixed in 5417818 |
| F-10 | Low | medium | no | simplicity | packs/secrets.go:32 | unneeded-code: the parse and no-document errors of secretsOf cannot happen | listed |
| F-11 | Low | medium | no | correctness | internal/anonymize/anonymize.go:1096 | regression: values over 64 MiB before the key column now stop a `--prefix` run | fixed in 650900c (docs, with F-21; proven at verify: exit 1 with the held-row stop) |
| F-12 | Medium | high | no | test quality | packs/packs.go:799 | surviving-mutant: no test of `--prefix` with `--config` | fixed in d6a1215 |
| F-13 | Medium | high | no | test quality | internal/anonymize/anonymize.go:1040 | surviving-mutant: no test of an INSERT column list that differs from the CREATE TABLE | fixed in d6a1215 |
| F-14 | Medium | high | no | test quality | packs/secrets.go:116 | surviving-mutant: no test that other meta tables of another prefix keep a listed key | fixed in d6a1215 |
| F-15 | Medium | high | no | test quality | packs/secrets.go:129 | surviving-mutant: no test of a secret key in another case | fixed in d6a1215 |
| F-16 | Medium | medium | no | test quality | cmd/wanonymizer/q004_multisite_secrets_test.go:156 | missing-ac-test: no test of one row per INSERT, where an INSERT loses all its rows | fixed in d6a1215 |
| F-17 | Low | high | no | test quality | internal/anonymize/anonymize.go:1472 | surviving-mutant: the removed-row count of the report has no test | fixed in d6a1215 |
| F-18 | Low | medium | no | test quality | cmd/wanonymizer/q004_multisite_secrets_test.go:170 | missing-ac-test: the canaries are not looked for in stderr and the report | fixed in d6a1215 |
| F-19 | Medium | high | yes | security | internal/anonymize/anonymize.go:1102 | sensitive-data-exposure: plugin and hinted secrets of another prefix's options and sitemeta stay with `--prefix` | listed, B-065 |
| F-20 | Low | medium | no | security | packs/secrets.go:130 | sensitive-data-exposure: a listed key with a trailing space is not matched | listed |
| F-21 | Low | high | no | performance | internal/anonymize/anonymize.go:1097 | target-miss: the stop on a held row over 64 MiB is not documented for another prefix's options and sitemeta | fixed in 650900c (lowered from Medium by its verifier: a default run stops the same way) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | With `--prefix`, an options or sitemeta table of another prefix still loses the rows of the shared secret list; its other rows stay kept and swept. The README sentence that says `nonce_key` and `auth_salt` stay changes. | The user's choice: it closes the leak in full, since a salt is a secret whatever the prefix. | Empty by the sweep through the row's key name, as the README says (the salts still leak); stop the run unless `--strict` (existing `--prefix` users notice). |
| D-02 | The shared secret list is the `&secrets` YAML anchor of `packs/core.yaml`, merged into the options and sitemeta rules; `packs/secrets.go` reads it from the embedded core.yaml for the `--prefix` path, through the new Go methods `Pack.SecretKeyColumn` and `Pack.Secret` (no pack-format key, no config field). | One source of truth with no Go copy; the Go methods are internal to the binary, not a user interface. | A Go list beside the YAML, kept equal by a test; a new pack-format key that marks secret rules (a new public interface). |

## Learnings

- go.yaml.in/yaml/v4 resolves a `<<:` merge into `map[string]yaml.Node` with KnownFields and UniqueKeys, so one rule list can serve two pack tables.
- A test-gap finding is proven by a mutant that only the new test kills; the verifiers' repro tests became the regression tests.
