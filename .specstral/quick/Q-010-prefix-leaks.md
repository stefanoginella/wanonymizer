---
id: Q-010
title: secrets of another prefix
type: feature
rigor: strict
status: released
spec_hash: 1bea66d784b280c748d34763f9869510edc52e84359b278562124613e8e27ad6
ac_test_commits:
  - ac27e1e57c1502b69de60203b68fb8fef8e7a8b2 1bea66d784b2
changelog:
  - "Security: With `--prefix`, the options and sitemeta tables of every other prefix no longer keep plugin secrets, values under secret-like key names, or values that your config removes or empties."
---

## Spec

A run with `--prefix wp_2_` leaves secrets in the options and sitemeta tables of every other prefix, such as `wp_options` and `wp_sitemeta`. Q-004 removes only the rows of the WordPress secrets there. Two gaps stay, both seen on v0.3.3 with a made-up dump. First, the secrets that the built-in packs name (`rg_gforms_key`, `_fluentform_encryption_key`) and those whose key name holds a secret hint (`acme_api_key`, `acme_password`) stay readable, because the sweep reads the column name `option_value` and not the row's key; a run without `--prefix` empties them (B-065). Second, a config that takes the options table whole (`suffix: wp_options` with `action: keep`, or `suffix: options` with `action: sweep`) also turns off the removal of Q-004, so `auth_key` stays in `wp_options`; `docs/packs.md` says that with `--prefix` such a choice fits only PREFIX plus the suffix (B-066). The fix makes a `--prefix` run take out of these tables the secrets that a run without `--prefix` takes out. The rules that replace a value stay limited to PREFIX. The report still lists these tables as tables without a rule, with their removed rows, and counts each value that a rule empties there as a name hint, so its format does not change. With `--strict`, these tables still lose every row. The other tables of another prefix stay as they are today.

### Acceptance criteria

- AC-01: In an options or sitemeta table of another prefix, the output holds no row whose key a built-in rule removes, an empty value or field where a built-in rule empties it, and every other row, its value swept with its key's name when no built-in rule names the key, when a `--prefix` run reads a multisite dump (supersedes Q-004.AC-02).
- AC-02: In an options or sitemeta table of another prefix, the output holds no row whose key a config rule removes, and an empty value or field where a config rule empties it, when the config of a `--prefix` run has such key rules for options or sitemeta.
- AC-03: In an options or sitemeta table of another prefix, every row and value that AC-01 removes or empties is still removed or emptied, when the config of a `--prefix` run takes the options or sitemeta table whole, or gives such a key another rule.

## Route

quick

## Checklist

- [x] AC-01: built-in remove and empty rules, and the sweep by key name, in another prefix's options and sitemeta
- [x] AC-02: config remove and empty rules there too
- [x] AC-03: no config choice or rule turns a built-in one off there
- [x] review (skipped: UI/a11y: no UI; data/API contract: no flag, config key, pack-format key, or report key is added or renamed; agent instructions: no prompts or agent files)
- [x] verify (checker at cd18fd4: make check pass; DoD canary tests and README/pack docs pass against runs of the tool; specstral check 0 errors; ac27e1e red, 8 failing as recorded. CI run 51085287196: every job green, `check-import` included, but `test (macos-latest)` skipped: GitHub gave it no runner (B-094); its two commands pass on a local macOS arm64)

## AC tests

- ac27e1e: go test -count=1 -run 'OtherPrefix|Q004|TestAnonymizePrefix' ./cmd/wanonymizer → 8 failing: removed keys' rows and emptied values of another prefix stay in the output, and a config choice or rule keeps `auth_key` there

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | yes | security, spec/intent, correctness | packs/other_prefix.go:42 | sensitive-data-exposure: with `--prefix wp_2_`, a config's `empty` or `remove` key rule under `suffix: wp_options` does not reach `wp_options` | fixed in d06c094 (red: 2 failing: `acme_blob` and `acme_queue` stay) |
| F-02 | Medium | medium | yes | spec/intent, security | internal/anonymize/anonymize.go:942 | ac-not-met: `--prefix wp_` with `suffix: 2_options` and `action: keep` keeps the secrets of `wp_2_options` | rejected: the suffix plus PREFIX is the table's exact name, so the config rules it in full (docs/packs.md:184, M-006 spec D-19) |
| F-03 | Medium | high | no | documentation quality | docs/packs.md:220 | doc-wrong: "Nothing in a config turns a built-in rule off there" leaves out the case of F-02 | fixed in 2f20715, 35cf575 |
| F-04 | Medium | high | yes | documentation quality | README.md:1737 | doc-wrong: `siteurl` of another prefix is replaced when it equals a known user's URL | listed, B-096 |
| F-05 | Medium | high | no | test quality | internal/anonymize/anonymize.go:1203 | missing-ac-test: a config field rule on a key with a secret hint | fixed in 188b270 (a mutant fails it) |
| F-06 | Medium | high | no | test quality | packs/other_prefix.go:113 | missing-ac-test: rules of one key in two forms (D-05) | fixed in 188b270 (a mutant fails it) |
| F-07 | Medium | high | no | test quality | cmd/wanonymizer/other_prefix_plugin_secrets_test.go:116 | missing-ac-test: the report of a value that cannot be read | fixed in 188b270 (a mutant fails it) |
| F-08 | Low | high | no | test quality | packs/other_prefix.go:66 | missing-ac-test: `empty` and `empty-list` on one field | fixed in 188b270 (lowered from Medium by its verifier) |
| F-09 | Low | high | yes | test quality | internal/anonymize/anonymize.go:1134 | missing-ac-test: the 64 MiB stop on a row of another prefix | fixed in 188b270 (lowered from Medium by its verifier) |
| F-10 | Low | medium | no | spec/intent | packs/other_prefix.go:51 | ac-not-met: a config that empties `woocommerce_default_country` empties the store city and postcode only in the tables of PREFIX | listed |
| F-11 | Low | high | no | spec/intent, correctness | internal/anonymize/anonymize.go:1199 | wrong-result: an unchanged `[]` counts as a name hint | fixed in 3724bbb (red: 3 name hints, want 0) |
| F-12 | Low | high | no | test quality | internal/anonymize/anonymize.go:2856 | missing-ac-test: the count of a field that is already empty | fixed in 3724bbb |
| F-13 | Low | high | no | test quality | packs/other_prefix.go:42 | missing-ac-test: a config table with other match, key, or value columns | fixed in d06c094 |
| F-14 | Low | high | yes | security | internal/anonymize/anonymize.go:1077 | insecure-default: an INSERT that leaves out the key column does not stop a `--prefix` run for another prefix's table | listed |
| F-16 | Low | high | no | documentation quality | docs/packs.md:219 | doc-wrong: when two forms empty the value whole | fixed in 2f20715 |
| F-17 | Low | high | no | documentation quality | README.md:191 | doc-wrong: a value that cannot be read is no name hint | fixed in 2f20715 |
| F-18 | Low | high | no | documentation quality | docs/packs.md:997 | doc-missing: a replaced built-in rule still applies in another prefix's tables | fixed in 2f20715 |
| F-19 | Low | high | no | documentation quality | README.md:159 | doc-unclear: the first sentence on `--prefix` contradicts the rest | fixed in 2f20715 |
| F-20 | Low | low | no | documentation quality | cmd/wanonymizer/anonymize.go:52 | doc-unclear: the `--help` line does not say what "in full" leaves out | listed |
| F-21 | Low | high | no | simplicity | packs/packs.go:797 | duplicate-logic: a `--config` run loads the built-in packs twice | fixed in 114c9fb |
| F-22 | Low | high | no | simplicity | packs/other_prefix.go:117 | unneeded-code: a check for a field that both rules hold | fixed in d06c094 |
| F-23 | Low | high | no | simplicity | internal/anonymize/anonymize.go:1195 | unneeded-code: `replace` for two fixed results | rejected: the call keeps the text `[]` in one place (internal/anonymize/anonymize.go, `replace`) |
| F-24 | Low | high | no | simplicity | internal/anonymize/anonymize.go:1119 | naming: `noRule` has a second meaning | fixed in 3724bbb (its comment) |
| F-25 | Low | high | no | simplicity | cmd/wanonymizer/other_prefix_plugin_secrets_test.go:235 | duplicate-logic: a config written by hand beside its helper, in an AC test file | listed |
| F-26 | Low | high | no | correctness | .specstral/architecture/structure.md:6 | wrong-result: the note says that every other value is swept by its key's name | fixed in 35cf575 |
| F-27 | Medium | high | yes | documentation quality | README.md:1576 | doc-wrong: secrets in `wp_postmeta` of another prefix stay, against the sweep section | listed, B-097 |
| F-28 | Low | high | no | documentation quality | cmd/wanonymizer/other_prefix_plugin_secrets_test.go:39 | doc-wrong: comments of the AC tests that are not exact, which only a new approval may change | listed (+6 more Low) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | In the options and sitemeta tables of another prefix, the built-in rules that remove or empty apply, and each other value is swept with its key's name. The rules that replace a value do not apply. | The user's choice (2026-12-22): it takes out the same secrets as a run without `--prefix`, tokens in cached transients included. | Only the rules that empty (a token in a transient, or `delete_blog_hash`, can stay); every rule (`site_admins` gets new logins while `wp_users` of another prefix keeps the old ones, so the super admins lose their rights). |
| D-02 | A config's key rules that remove or empty apply there too, and nothing in a config turns a built-in removal or emptied value off there. | The user's choice (2026-12-22): a secret that only the config names must not stay, and `docs/packs.md` already says that a config takes no key out of the WordPress secrets. | A config changes only the tables of PREFIX (a secret that only the config names stays readable). |
| D-03 | The template `wp-multisite-7.1.prefix-wp2.want.sql` loses four `wp_sitemeta` rows whose keys a built-in rule removes (`network_admin_hash`, two `_site_transient_*` rows, `auto_core_update_notified`), in the AC-test commit. M-004.AC-01, which its test also names, stays in force. | M-004.AC-01 still holds for plugin tables and plugin keys, and only its `--prefix` case for options and sitemeta changes, as in Q-004. | Supersede M-004.AC-01 (its other tests would lose their AC). |
| D-04 | A config's `empty-list` rule, on a value or on a field, counts as a rule that empties (D-02): it becomes `[]` there too. | It takes the whole value out, as `empty` does, and no built-in options or sitemeta key uses it. | Count only `empty` and `empty-all` (a value that the config empties would stay readable). |
| D-05 | When the built-in rule and the config rule of one key empty fields in different forms (`serialized:` and `json:`), the value is emptied whole there. | No value reads in both forms, and a rule that cannot read a value already empties it whole, so nothing that either rule empties stays. | Apply only the built-in rule (a field that the config empties could stay). |
| D-06 | D-02 also holds for a config table under a longer suffix that the table's name ends in, such as `wp_options`; of several config tables, the strongest rule wins. | A run without `--prefix` empties such a value, and D-02 says that a secret that only the config names must not stay (F-01). | Keep the limit that a full-name suffix fits no table with `--prefix`, and only document it (the value stays readable, and no report line says so). |

## Learnings

- A config merge in `packs` `load` builds a new table and never changes the pack's, so the tables from before the config can serve as the built-in rules without a second load.
- A red `test (macos-latest)` with 0 steps ran no test: the job's annotation says whether GitHub gave it a runner.
