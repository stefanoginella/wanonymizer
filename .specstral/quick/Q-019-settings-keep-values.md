---
id: Q-019
title: settings keep their values
type: feature
rigor: strict
status: done
spec_hash: cb7fb3606474f6975df4957fc577f7d005b5514cac9bd582280e9d308f037e5f
ac_test_commits:
  - 39ec4dd218719a08bf0c7294b57d14a46600c4fe cb7fb3606474
changelog:
  - "Fixed: Settings stay as they are under a name such as `billing_email` or `ip_header`: flags, words such as `weekly`, short numbers, placeholders, the names of address headers, the type and label of a form field, the schedules of cron events, and the types of image sizes. A login or a display name that is a common word, such as `info`, is replaced only in a field that names a user."
---

## Spec

The sweep replaces settings that hold no personal data, so forms, flags, and schedules can break in the copy. A name hint replaces a value whatever it is: a flag such as `send_summary_email: no` and the type, label, and position of a form field named `billing_email` become a new email address, `REMOTE_ADDR` under `ip_header` becomes an IP address, and a scheduled event whose hook name holds `email` loses its schedule. A user whose login is a common word, such as `info`, changes each value in the dump that equals it. A test of v0.7.0 on 9 real exports found these, and main shows each with made-up data. The fix keeps a value that has the form of a setting, and still replaces every other value under a name hint, so that a name, a hash of an address, or an IP address stored as bytes does not stay. Takes B-116.

### Acceptance criteria

- AC-01: A flag (`yes`, `no`, `on`, `off`, `true`, `false`, `0`, `1`) stays as it is under every name hint, and a setting word on the list of docs/sweep.md (`weekly`, `none`), a number of up to 5 digits, or a placeholder (`{admin_email}`) stays under an email or IP hint, when it is the whole value; every other value under a hint still gets the replacement of its kind (supersedes M-004.AC-04).
- AC-02: The name of a server variable or a request header that carries the visitor's address (`REMOTE_ADDR`, `HTTP_X_FORWARDED_FOR`, `X-Real-IP`) stays as it is, when an IP hint covers it; an IP address there is still replaced, also one stored as 4 or 16 raw bytes.
- AC-03: The settings of a form field definition on the list of docs/sweep.md (type, label, placeholder, required flag, position, and others) stay as they are under every name hint, a secret one included, when the group of values that holds them has a type or a label, and also a required flag, a placeholder, or a validation; its default value and every other string in it still get the replacement of the hint.
- AC-04: The schedule of each event in the `cron` option and the `mime-type` of each image size in the attachment data stay as they are, when the name of the hook or of the size holds a hint word.
- AC-05: A value that equals the login or the display name of a user stays as it is, when that login or name is a common word on the list of docs/sweep.md (`info`, `marketing`, `link`) and the field does not name a user; in a field that names a user (`user`, `login`, `author`), and for every other login and name, the value still gets the replacement of that user.

## Route

quick

## Checklist

- [x] AC-01: flags stay under every hint, and setting words, short numbers, and placeholders under an email or IP hint
- [x] AC-02: names of server variables and request headers stay under an IP hint
- [x] AC-03: the listed settings of a form field definition stay under every hint
- [x] AC-04: cron schedules and the mime-type of image sizes stay
- [x] AC-05: a common word that is a login or a display name stays outside of user fields
- [x] review (skipped: UI/a11y: no UI; data/API contract: no flag, report format, or config key changed; agent instructions: none changed; performance: no findings; 2 fix rounds, F-41 open)
- [x] verify (checker at f7b5769: `make check` pass, with a run of the race tests without the cache; specstral check 0 errors; AC-test commit 39ec4dd red, 19 failing as recorded, and no file of it changed after; DoD: canary tests of the command for each AC, the doc tests, and examples of docs/sweep.md for each AC with the built tool; import check into a local MariaDB 11.8: 5 passed. CI on PR #31, run 51687768317: every job green at the second attempt; at the first, the registry refused the MariaDB image, "Data limit exceeded", and `check-import` did not start)

## AC tests

- 39ec4dd: go test -short ./cmd/wanonymizer/ ./internal/sweep/ → 19 failing: the sweep still replaces or empties the values that AC-01 to AC-05 keep, and docs/sweep.md has none of the three lists yet

## Blockers

- F-41: no test checks that the row key of one pair of columns does not reach the value of another pair (a row with `meta_key` `acme_topic`, `key` `user_login`, and `meta_value` `marketing` keeps `marketing`). The code at f7b5769 is right, and both fix rounds are used. A. Add one row to the table of `TestAnonymizeReadsAUserKeyBesideAnotherKeyColumn` (Recommended: one line, no code change, and a later change of `learnKey` could break this unseen): `{"control, the key of another pair names a user", []string{"meta_key", "key", "meta_value"}, []string{o, k, w}, false},`; B. leave it: a break would replace a setting by mistake, and leak nothing.

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | Medium | high | no | spec/intent, correctness | internal/sweep/settings.go:93 | ac-not-met: a header of the visitor's address that is not on the list of 16 (`Fly-Client-IP`, `HTTP_X_ORIGINAL_FORWARDED_FOR`) still becomes an IP address, and no decision names a closed list | fixed in ed90992 (red: 7 names become an IP address) |
| F-02 | Medium | medium | no | spec/intent | internal/sweep/common_words.go:192 | ac-not-met: in a key and value table without a rule, the login `marketing` stays under the row key `user_login`, as only the column name counts | fixed in ed90992 (red: `marketing` stays in 2 rows) |
| F-03 | Medium | medium | no | spec/intent | internal/anonymize/definitions.go:15 | ac-not-met: the strings inside a listed setting that is JSON or serialized text still get the replacement of the hint | fixed in ed90992 (red: the class becomes an email address in 4 mixes) |
| F-04 | Medium | high | no | documentation quality | docs/sweep.md:620 | doc-wrong: the page does not name the exception of F-03 | fixed in ed90992 (red: as F-03) |
| F-05 | Medium | high | no | security | internal/sweep/sweep.go:235 | sensitive-data-exposure: a phone number in digits only in the label or placeholder of a field definition stays, and main replaces it (D-07) | rejected: AC-03 and D-07 ask for it, "as in a field with no hint", and the AC test keeps a number in digits only (`field_definition_settings_test.go:189`); docs and the reason of D-07 corrected |
| F-06 | Medium | high | no | security | internal/sweep/settings.go:160 | sensitive-data-exposure: an IPv4 address of 4 raw bytes in the form of a placeholder (`{ab}`) stays under an IP hint | fixed in ed90992 (red: `{ab}` and `{Z9}` stay) |
| F-07 | Medium | medium | no | documentation quality | docs/sweep.md:434 | doc-wrong: the page says that no common word is a common name in another language, but `link` and `dev` are | fixed in ed90992 |
| F-08 | Low | high | yes | documentation quality | docs/sweep.md:250 | doc-wrong: `woocommerce_default_customer_address` is not emptied, as the WooCommerce pack keeps it | fixed in ed90992 |
| F-09 | Medium | high | no | test quality | internal/sweep/definitions.go:60 | missing-ac-test: `is_required`, `isRequired`, and `validation_rules` as the second condition of a definition | fixed in ed90992 (the new test fails on broken code) |
| F-10 | Medium | high | no | test quality | internal/anonymize/sweep.go:440 | missing-ac-test: the detectors still read a schedule and a mime-type that stay (D-07) | fixed in ed90992 (the new test fails on broken code) |
| F-11 | Medium | high | no | test quality | internal/rewrite/walk.go:249 | missing-ac-test: a field definition in a serialized PHP object | fixed in ed90992 (the new test fails on broken code) |
| F-12 | Medium | high | no | test quality | internal/anonymize/keyed_data.go:85 | missing-ac-test: the two limits of D-15 | fixed in ed90992 (the new tests fail on broken code) |
| F-13 | Low | high | no | security | internal/sweep/sweep.go:327 | sensitive-data-exposure: `{ip:93.184.216.34}` stays under a name with an IP hint and the word `version` | fixed in ed90992 (red: 6 values in braces stay) |
| F-14 | Low | medium | no | security | internal/sweep/settings.go:202 | sensitive-data-exposure: a full name with a dot, a hash, a GUID, or a phone number in digits only stays in braces under an email or IP hint | fixed in ed90992 (red: as F-13; a name with a point (`{scnry.mario}`) still stays, as it has the form of `{contact.email}`) |
| F-15 | Low | low | no | security | internal/sweep/common_words.go:78 | sensitive-data-exposure: the common word `dev` is also a given name | fixed in ed90992 |
| F-16 | Low | medium | no | correctness | internal/sweep/settings.go:160 | edge-path: `{v93.184.216.34}` stays under an IP hint, as no detector reads an address after a letter | fixed in ed90992 (red: as F-13) |
| F-17 | Low | high | no | documentation quality | docs/sweep.md:626 | doc-wrong: a default value or an event argument that is a flag or a setting form stays under the hint, against lines 626 and 650 | fixed in ed90992 |
| F-18 | Low | high | no | documentation quality | docs/sweep.md:809 | doc-wrong: a merge tag with a digit changes under a phone hint | fixed in ed90992 |
| F-19 | Low | high | no | documentation quality | docs/sweep.md:76 | doc-wrong: the placeholder is missing in the forms that count as taken in a UNIQUE column | fixed in ed90992 |
| F-20 | Low | medium | no | documentation quality | docs/sweep.md:79 | doc-wrong: a flag without a digit under a phone hint gets no replacement when a filler equals it | fixed in ed90992 |
| F-21 | Low | medium | no | documentation quality | docs/sweep.md:634 | doc-wrong: in a value that a rule keeps, a setting that equals a known user's value stays | fixed in ed90992 |
| F-22 | Low | medium | no | documentation quality | docs/sweep.md:746 | doc-missing: a flag that is data stays under every hint | fixed in ed90992 |
| F-23 | Low | medium | no | documentation quality | internal/report/report.go:76 | doc-missing: the not-checked lines do not name the common words | listed: the M-011 base pins the text of the report, so a new line is a spec change |
| F-24 | Low | high | no | documentation quality | .specstral/glossary.md:9 | doc-wrong: the entry of the name hint still says "whatever it holds" | fixed in the close commit |
| F-25 | Low | high | yes | documentation quality | cmd/wanonymizer/sweep_decisions_test.go:261 | doc-wrong: comments of AC-test files state old or wrong rules (also `hint_plugin_names_test.go:90`, `sweep_edges_test.go:221,241`, `sweep_test.go:368`, `field_definition_settings_test.go:16`, `setting_values_test.go:126`) | listed: the comments sit in the files of the AC tests, which stay locked |
| F-26 | Low | high | no | documentation quality | .specstral/testing.md:60 | doc-wrong: the Q-019 entry says too much of the helper and of the name check | fixed in the close commit |
| F-27 | Low | medium | no | simplicity | internal/sweep/settings.go:183 | duplicate-logic: `take` repeats `keep`, and tries a taken value 64 times | fixed in ed90992 |
| F-28 | Low | medium | no | simplicity | internal/sweep/settings.go:135 | unneeded-code: `pseudo.LowerASCII` makes the loop needless | fixed in ed90992 |
| F-29 | Low | medium | no | simplicity | internal/sweep/sweep.go:232 | duplicate-logic: the flag rule is in three places | fixed in ed90992 |
| F-30 | Low | high | no | simplicity | internal/anonymize/keyed_data.go:94 | premature-abstraction: `sizeName` returns an index that only a merge with Q-018 needs | rejected: the merge with Q-018 uses the index (`## Learnings`) |
| F-31 | Low | medium | no | simplicity | internal/anonymize/keyed_data.go:64 | duplicate-logic: `sweptData` repeats the key columns of `keyedRows` | fixed in ed90992 |
| F-32 | Low | high | no | simplicity | internal/sweep/settings.go:82 | naming: `SettingWords()` and `settingWords` are two different lists | fixed in ed90992 |
| F-33 | Low | high | no | simplicity | internal/sweep/sweep_test.go:421 | duplicate-logic: an older test keeps its own copy of the parser `testutil.DocsList` | listed: the file holds AC tests, which stay locked |
| F-34 | Low | medium | no | simplicity | internal/sweep/common_words_test.go:17 | duplicate-logic: four tests repeat the compare of a list with the docs | fixed in ed90992 |
| F-35 | Low | high | no | test quality | internal/anonymize/keyed_data.go:71 | missing-ac-test: the AC-04 exception holds only for the columns of WordPress | fixed in ed90992 (the new test fails on broken code) |
| F-36 | Low | high | no | test quality | internal/rewrite/walk.go:204 | missing-ac-test: a setting that is itself a serialized string | fixed in ed90992 (the new test fails on broken code) |
| F-37 | Low | high | no | test quality | cmd/wanonymizer/common_word_users_test.go:123 | missing-ac-test: `post` can come back to the list of common words (D-16) | fixed in ed90992 (the new test fails on broken code) |
| F-38 | Low | medium | no | test quality | cmd/wanonymizer/cron_schedule_and_image_type_test.go:106 | test-bloat: the AC test of the mime-type and `image_type_places_test.go` mostly check the same | listed: the AC test stays locked, and the second test covers other tables |
| F-39 | Medium | high | no | correctness | internal/anonymize/keyed_data.go:87 | regression: in a table without a rule, a column `name` or `key` between the key and the value of a row cancels the key, so a common word stays under `user_login`, and a cron schedule is replaced | fixed in f7b5769 (red: 5 values stay `marketing`, and 2 schedules become an email address) |
| F-40 | Low | high | no | security | internal/sweep/settings.go:212 | sensitive-data-exposure: a short IPv6 address behind a letter in braces (`{v2a00::b}`) stays under an email or IP hint | fixed in f7b5769 (red: `{v2a00::b}` stays) |
| F-41 | Medium | high | no | test quality | cmd/wanonymizer/row_key_beside_other_key_repro_test.go:27 | missing-ac-test: a key that names a user in one pair of columns leaves the value of another pair alone (D-21); the code is right | blocker |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Under an email or IP hint, only the forms of a setting stay, and every other value is replaced as before | The user's choice (2026-12-24). A count on the 9 exports, with no value printed: of 1,981 values without an `@` directly under an email name, 842 have such a form, 24 are hashes, and 39 are longer numbers; under an IP name, 16,506 values are addresses stored as 4 or 16 raw bytes | Replace only a value with an `@` or a readable IP address: names, hashes of addresses, and raw IP addresses stay |
| D-02 | The eight flags also stay under a secret or an address hint, which replaces M-004 D-37 for these values only | The user's choice (2026-12-24): about 8,500 values that are only `yes` or `no` are emptied under secret names in the 9 exports, and none of the flags is a usable secret | Keep emptying them: settings such as `woocommerce_registration_generate_password` are off in the copy |
| D-03 | The listed settings of a field definition also stay under a secret hint | The user's choice (2026-12-24): a registration form keeps its password field, and a string under a name that is not listed, such as `value`, is still emptied | Not under secret names: password fields lose their type and label |
| D-04 | A common word as a login or display name is matched only in a field that names a user, from a fixed list of about 500 words: roles, departments, mailboxes, and settings in English, Italian, Spanish, French, German, Dutch, and Portuguese, and no given name or surname of the shipped name lists (`internal/pseudo/names_<locale>.go`) | The user's choice of a fixed list (2026-12-24), of about 500 words and not 1,000: the next words would be everyday words that are also surnames or nicknames, and such a login would stay. 100 words are not enough. In the 9 exports, 108 words match 11 different logins and names, and 404 more words match 5 others (`contabilita`, `stampa`, `studio`, `tecnico`, `cookie`). `info`, `customer`, `marketing`, `social`, and `link` alone changed over 12,000 values outside of user fields | Every short one-word login: about 19,000 personal logins and names stay; no change: such values stay wrong |
| D-05 | A flag and a setting word stay only as the list writes them, in lower case and with no space around them; a common word (AC-05) is compared without case, as a known user is | `No` and `On` are also surnames, and AC-01 replaces every other value; a login has no case | Compare without case: such a surname under `last_name` stays |
| D-06 | A placeholder is one name in single or double braces: a letter first, then letters, digits, `_`, `-`, `.`, and `:`, with no `@` and no space | The form of `{admin_email}` holds no address and no full name | Also `[your-email]` and `%email%`: AC-01 does not name them, so they are replaced as before |
| D-07 | For a setting that stays by AC-03 or AC-04, the run does not apply the hint, but the detectors still read the value, as in a field with no hint | An email address or a phone number that a detector finds in a label or a placeholder is still replaced; a phone number in digits only stays, as in every field with no hint | Skip the detectors too: such an address stays, though the run replaces it today |
| D-08 | In AC-05, the field is the nearest name around the value that is no list index, and it names a user when it holds the word `user`, `login`, or `author` | A log type or a color under `user_settings` is a setting, and a common word alone names no person | Every name around the value: settings under a name such as `user_menu` change |
| D-09 | A listed setting of a field definition whose value is a list of strings, such as `validate` or `class` of a WooCommerce checkout field, stays too, string by string | AC-03 keeps the setting, and the group of values that holds the setting is the definition; WooCommerce stores these two as lists | Only a setting that is one string: a checkout field loses its validation and its CSS classes |
| D-10 | A common word that is a login, under a name hint: only the match with the user is off, and the hint still replaces the word, unless it is also a form that AC-01 keeps | AC-01 replaces every other value under a hint, and `info` under `contact_email` changes today too | Keep the word: AC-05 would undo AC-01 for about 500 words |
| D-11 | Four raw bytes under an IP hint that are also a short number or a setting word (`1234` is the address 49.50.51.52) stay | AC-01 keeps such a number, and the two forms are the same bytes; docs/sweep.md names the limit | Replace each value of 4 bytes: numbers such as a port and words such as `none` change |
| D-12 | A flag under a name hint stays also when it equals a known user's login or name; a setting word, a short number, or a placeholder there still gets that user's replacement, unless it is a common word (AC-05) | AC-01 keeps a flag under every hint, and AC-05 replaces every other login; a flag names no person | The user first for a flag too: one user with the login `1` changes each flag under a hint |
| D-13 | A placeholder in which a detector finds an address, a phone number, or a key is replaced | `{ip:93.184.216.34}` has the form of D-06 and would leak | Keep every value of the form |
| D-14 | The 32 settings of a field definition leave out `name`, `id`, `title`, `description`, `instructions`, `key`, `options`, `choices`, and each name of a default value | In another array with a type and a placeholder, such a name can hold a person's data or a secret | List them too: a field whose `name` is the only copy of its key can break under a hint |
| D-15 | The schedule of an event stays only under a name of 32 hex digits, the digest that WordPress writes, and only in the serialized value | In the first cron form of WordPress, with no digest, an argument named `schedule` sits at the same depth | The depth alone: such an argument, which can hold data, stays |
| D-16 | The common words leave out `page`, `post`, and `sales` | `Page` is a surname of the shipped lists, `Post` one in Dutch, and `Sales` one in Portuguese, so D-04 excludes them | List them: a person with such a login stays in the copy |
| D-17 | A common word in a value with no known name around it is replaced | Such a column can be a login, and a miss leaks | Keep the word there |
| D-18 | Under an IP hint, each name of `$_SERVER` that starts with `HTTP_` and holds only capital letters, digits, and `_` stays (AC-02), when no detector finds anything in it; the names with no `HTTP_` and the header names with hyphens stay by a fixed list | Patchstack and Solid Security store any key of `$_SERVER` that holds the address; no public IP address and no name of a person has this form | A fixed list for all names: the setting of a site behind another proxy breaks. A general form with hyphens: `Anna-Maria` stays |
| D-19 | Under an IP hint, a placeholder of 4 characters is replaced, but for `{ip}` | Its bytes can be an IPv4 address (`{ab}` is 123.97.98.125), and AC-02 replaces those; `{ip}` is a likely setting there | Keep them all, as D-11 does for numbers: about 3,400 addresses stay |
| D-20 | A placeholder holds at most 5 digits, no point between two digits, and no `::` | This leaves out an IP address behind a letter or under a name with `version`, a phone number, most hashes, and an ID such as a GUID, which no detector finds; a full IPv6 address behind a letter with at most 5 digits (`{v2a00:a:b:c:d:e:f:a}`) still stays, and no known plugin writes one | Only the detectors of D-13: these values stay |
| D-21 | In a key and value table without a rule, the key of the row counts as a name around the value for AC-05, in four pairs of columns (`option_name` and `option_value`, `meta_key` and `meta_value`, `key` and `value`, `name` and `value`), when the key comes before the value; with two keys for one value, one that names a user is enough | The key `user_login` names a user as a column does, and main replaces the login there | Only the name of the column: the login stays there |

## Not added

- The key of a row in other pairs of columns, such as `setting_key` and `setting_value`, or after its value, for the match of a common word: a common word alone names no person, and docs/sweep.md names the limit.

## Learnings

- When this branch and `q-016-unique-keys-after-rows` are both merged: Q-016 picks the fillers of short and prefix-key columns with `FillerRoom`, which does not read `issued`. `free` (`internal/sweep/settings.go`) must then also mark the value that stays as taken in that room, else a filler can equal a kept `no` in a `char(2)`, and the import fails. No test of this branch shows it.
- A merge with `q-018-numbers-files-slugs-stay` has these conflicts. `internal/anonymize/anonymize.go`, the `place{...}` of `sweepRowValue` and of `keyValue`: keep `data:` and `sizes:`. `internal/anonymize/sweep.go`, the fields of `valueSweep`, `newValueSweep`, and the `sweep.Field{...}` call: keep the fields of both sides. `internal/sweep/sweep.go`, the `hintOfPath` line: the form of Q-018 with three results, then the block of the flags (`if hinted && flags[value] && s.free(...)`) and `hinted = hinted && !f.NoHint`. `docs/sweep.md`, the start of "A hint on a column, key, or field covers every string under it": join the exceptions of both. `docs/tester-guide.md`, the table of step 5: keep the rows of both sides. `keyedData` (`internal/anonymize/keyed_data.go`) can also replace `imageSizes` of Q-018, with `SizeName: s.data.sizeName(path)`; a trial merge in this form passed the tests of both quicks.
- A merge with `q-016-unique-keys-after-rows` has these conflicts. `internal/anonymize/anonymize.go`, the `place{...}` of `sweepRowValue`: keep `data:` and `room:`. `internal/anonymize/sweep.go`, the fields of `valueSweep` and `newValueSweep`: keep both; the `Sweep` call: the form of Q-016, with `NoHint` and `RowKey` of this branch added.
- `public.ecr.aws` can refuse the MariaDB image of CI's `check-import` job with "Data limit exceeded"; the job then fails in seconds with no test run, and a rerun of the failed jobs passed.
