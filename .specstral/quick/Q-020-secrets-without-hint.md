---
id: Q-020
title: secrets under names without a hint
type: feature
rigor: strict
status: done
spec_hash: 7dc0ceae4086dad1c86dcb8a2f6728969f3f66fcbfdf8d0e0bf3becc9c08ce97
ac_test_commits:
  - d06a5ed2708e0ecdc5bb1646a1079743f85520a3 7dc0ceae4086
changelog:
  - "Security: The sweep now empties secrets that stayed because their field has no secret-like name: two-factor codes, keys, and QR links; `Authorization` headers, also in log texts; names such as `twiliotoken`, `service_key`, and `purchase_code`; license keys under a license name; and the secret parameters and `package_download/` paths of links. An email written with `%40` gets the same replacement as the one written with `@`. A link that needs its token no longer works in the copy."
  - "Fixed: Two values of a `UNIQUE` column that differ only in a provider's token inside them stay two values, so the import no longer fails."
  - "Fixed: The names `REDIRECT_HTTP_AUTHORIZATION` and `HTTP_PROXY_AUTHORIZATION` count as authorization headers too."
---

## Spec

The sweep leaves secrets in the copy when the name of their field holds no secret hint. A test of v0.7.0 on 9 real exports found them, and main shows each with made-up data: the QR link and the backup codes of a two-factor login, the `Authorization` header in a request log, `twiliotoken`, the licenses and service keys of plugins, and the license key and the email address (written with `%40`) in the update link of a plugin. A person who gets the copy could use them on the live site, or on the owner's paid accounts. The fix empties these secrets by more names, by the form of the value under a license name, and inside links. The settings beside them, such as a license status, an expiry date, or a flag, stay. Takes B-117.

### Acceptance criteria

- AC-01: A value is empty, when the name of its field ends in a two-factor name on the list of docs/sweep.md (backup, recovery, and emergency codes, the key of an authenticator app, its QR link); a flag there stays.
- AC-02: The value of a field is empty, when the field is named `Authorization`, `Proxy-Authorization`, or `HTTP_AUTHORIZATION`, and in text the credential after such a header name is cut out; the payment fields that hold the word, such as `authorization_code`, stay.
- AC-03: A value is empty, when the name of its field ends in a secret word written together with another word (`twiliotoken`, `clientsecret`, `purchasecode`) or in a key name on the list of docs/sweep.md (`service_key`, `production_key`, `purchase_code`); a flag there and a public key (`site_key`, `public_key`, `publishable_key`) stay.
- AC-04: A value with the form of a key is empty, when the name of its field ends in `license` or `licence`, or is `key` directly inside a license or settings group; a word such as `valid`, a date, a number, a flag, a link, and text with spaces stay.
- AC-05: In a link, also a percent-encoded one, the value of a parameter with a secret name (`license`, `token`, `api_key`, `authorization`), of `key` beside an email parameter, and the part of the path after `package_download/` are empty, when the sweep reads the value that holds the link; the rest of the link, a flag, and the `secret` that WordPress adds to an embedded post stay.
- AC-06: An email address written with `%40` holds the replacement of the same address written with `@`, also written with `%40`, when a swept value holds it.

## Route

quick

## Checklist

- [x] AC-01: two-factor names empty their value
- [x] AC-02: an authorization header is empty, also in text
- [x] AC-03: joined secret words and key names empty their value
- [x] AC-04: a value with the form of a key is empty under a license name
- [x] AC-05: secrets in the parameters and the path of a link are empty
- [x] AC-06: an email address written with `%40` gets its replacement
- [x] review (7 lenses, 2 fix rounds, 2 re-reviews; a failing test of the session confirmed each code finding, in place of votes; skipped: UI/a11y: no UI; data/API contract: no interface or format changes; agent instructions: none changed)
- [x] verify (`make check` with `-race` and the memory tests, the MariaDB 11.8 import check, 39 spot checks of the docs through the binary, and the red run of d06a5ed: passed, but for the sentence of F-52; CI of pull request 34: green)

## AC tests

- d06a5ed: go test ./cmd/wanonymizer/ -run 'TwoFactor|Authorization|JoinedSecret|SecretKeyNames|LicenseName|LicenseOrSettings|OfALink|EmbeddedPost|PercentEncoded' → 14 failing: each secret and link comes out unchanged, a `%40` address gets no replacement, and docs/sweep.md does not list the 39 new names

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | no | security | internal/sweep/authheader.go:220 | ac-not-met: in a `Digest` or `OAuth` header with no space after its commas, `bareWord` ends at the second quoted parameter, so the rest of the credential stays (`oauth_token="…"`, `response="…"`); an automated security check of the commit found it, and a probe on ada0520 reproduced it | fixed in 471ca96 (red: `response=…` stays after a comma with no space) |
| F-02 | Medium | medium | no | security | internal/sweep/licensekey.go:88 | edge-path: a key written in groups of letters with no digit (`QWRTY-PSDFG-HJKLZ-XCVBN`) counts as words joined by `-` and stays under a license name; an automated security check of the commit found it; D-05 says that words joined by `_` or `-` with no digit are no key | rejected: D-05 (the spec) says that words joined by `_` or `-` with no digit are no key; the verifier refuted it |
| F-03 | Medium | high | no | security | internal/sweep/link.go:457 | edge-path: a secret at the end of a link stays in part when it holds a closing bracket with a punctuation mark right after it (`?token=ab)!cd` gives `?token=)!cd`); an automated security check of the commit found it, and a probe on 6444951 reproduced it | fixed in 471ca96 (red: `)!scnry…` stays) |
| F-04 | Medium | high | yes | security | internal/sweep/link.go | scope: the `key` of a WordPress password reset link stays, as `login` is no email parameter; AC-05 names only `key` beside an email parameter | listed, B-129 |
| F-05 | High | high | no | correctness | internal/sweep/sweep.go:183 | regression: in a UNIQUE column, two links or headers that differ only in their secret become equal, so the import fails (docs/sweep.md:67 says that values stay distinct) | fixed in 471ca96 (red: two links become `?token=`) |
| F-06 | Medium | high | no | correctness | internal/sweep/email.go:150 | edge-path: in a UNIQUE column, two spellings of one `%40` address (`%2B` and `+`) become equal | fixed in 471ca96 (red: `%2B` and `+` give one value) |
| F-07 | High | high | no | security | internal/sweep/authheader.go:108 | ac-not-met: the credential stays when the header's value is a list over several lines, an array that PHP prints, or the second value of a list | fixed in 471ca96 (red: the credential in each list stays) |
| F-08 | High | high | no | security | internal/sweep/email.go:110 | ac-not-met: a `%40` address stays when a dot or a hyphen of its domain is encoded too | fixed in 471ca96 (red: `%40mail%2ecom` stays) |
| F-09 | High | high | no | security | internal/sweep/authheader.go:169 | ac-not-met: after a plain word, a second scheme, or a mark (`**Authorization:** Bearer …`), only the first word is cut and the credential stays | fixed in 471ca96 (red: the credential after the first word stays) |
| F-10 | High | high | no | security | internal/sweep/authheader.go:204 | quadratic: a text that repeats `authorization:` with no space takes time by the square of its length (1 MB: 106 s) | fixed in 471ca96 (red: 100 KB take 0.97 s) |
| F-11 | Medium | high | no | security | internal/sweep/authheader.go:173 | edge-path: the later parameters of a credential stay when the header is folded, or has a space before a comma, no comma, or spaces around `=` | fixed in 471ca96 (red: the later parameters stay) |
| F-12 | Medium | high | no | security | internal/sweep/authheader.go:239 | edge-path: a quoted parameter that starts with a mark ends the credential, and a credential in quotes after its scheme stays | fixed in 471ca96 (red: the parameters after `.shop` stay); open again: a last parameter that starts with a mark, before `<`, `)`, or `.`, fixed in 296ca63 (red: `mac="+scnry7="` stays) |
| F-13 | Medium | high | no | security | internal/sweep/authheader.go:256 | edge-path: a backslash before `r` or `n` in a quoted parameter (`CORP\rossi`) counts as a line end, so the rest stays | fixed in 471ca96 (red: the text from `\rossi` on stays) |
| F-14 | Medium | high | no | correctness | internal/sweep/authheader.go:107 | wrong-result: a JSON object under `authorization` in a text loses its opening bracket | fixed in 471ca96 (red: the `{` is lost) |
| F-15 | Medium | high | no | security | internal/sweep/authheader.go:83 | ac-not-met: HTML tags, HTML entities, or `\u0022` around the name or the value keep the credential, or cost the text after it | fixed in 471ca96 (red: the credential stays in 3 of 4 forms); a scheme alone in a tag, fixed in 296ca63 (red: the key in the next tag stays) |
| F-16 | Medium | medium | no | security | internal/sweep/authheader.go:94 | ac-not-met: only `:` and `=>` right after the name count, so `NAME=…`, `var_dump()`, a function call, a HAR pair, and serialized data in a text keep the credential | fixed in 471ca96 (red: the credential stays in 5 forms) |
| F-17 | Medium | high | no | correctness | internal/sweep/authheader.go:206 | edge-path: a credential with a letter outside ASCII stays | fixed in 471ca96 (red: the credential stays) |
| F-18 | Medium | medium | no | correctness | internal/sweep/authheader.go:137 | wrong-result: D-08 cuts numbers and amounts out of a sentence, and keeps a credential of small letters in quotes | fixed in 471ca96 (red: `1042` is cut, `"scnryhorse"` stays) |
| F-19 | Medium | high | no | security | internal/sweep/link.go:408 | ac-not-met: an apostrophe or a mark outside ASCII ends a link, so each later secret stays; a space after the scheme in `?authorization=Basic …` keeps the credential | fixed in 471ca96 (red: the token after `O'Brien` stays); open again: a mark before `%`, `-`, or `+`, and an entity such as `&#8217;` (a regression), fixed in 296ca63 (red: the token after `dogs'%20bowl` stays) |
| F-20 | Medium | high | no | correctness | internal/sweep/link.go:469 | wrong-result: the text right after the closing bracket of a shortcode is cut with the secret | fixed in 471ca96 (red: `]Read` is lost) |
| F-21 | Medium | high | no | correctness | internal/sweep/sweep.go:340 | regression: in `jane@corp.it%40host.it` the name of the plain address stays; main replaced it | fixed in 471ca96 (red: `scnryjane@` stays) |
| F-22 | Medium | high | yes | security | docs/sweep.md:44 | ac-not-met: a two-factor or purchase code that is stored as a number stays, as the sweep reads only strings | listed, B-130 |
| F-23 | Medium | high | no | security | internal/sweep/link.go:289 | edge-path: a parameter whose name holds a space, a colon, or another mark is not read, so its secret stays | fixed in 471ca96 (red: the token stays) |
| F-24 | Medium | high | no | security | internal/sweep/link.go:101 | edge-path: a link right after another one, or with a quote or a space in its path, is not read | fixed in 471ca96 (red: the second token stays) |
| F-25 | Medium | high | no | documentation quality | docs/sweep.md:484 | ac-not-met: a link with a domain but no scheme and no slash is not read, and the page does not say so | fixed in 471ca96 (red: the license stays) |
| F-26 | Medium | medium | no | spec/intent | internal/sweep/hints.go:138 | ac-not-met: D-09 leaves out `pass` and `tokens`, so `smtppass`, `dbpass`, and `accesstokens` keep their secret | fixed in 471ca96 (red: `smtppass` keeps its value) |
| F-27 | Medium | high | no | spec/intent | internal/sweep/licensekey.go:103 | ac-not-met: some forms of a date (`Dec-31-2026`) and of a link (no scheme, a path) are emptied under a license name | fixed in 471ca96 (red: `Dec-31-2026` is emptied) |
| F-28 | Medium | medium | no | spec/intent | internal/sweep/hints.go:112 | ac-not-met: a public key inside a group such as `credentials` is emptied, but AC-03 says that it stays | fixed in 471ca96 (red: `credentials/public_key` is emptied) |
| F-29 | Medium | medium | yes | security | internal/sweep/authheader.go:11 | scope: `REDIRECT_HTTP_AUTHORIZATION` and `HTTP_PROXY_AUTHORIZATION`, the names of the same headers in PHP, keep the credential | fixed in 471ca96 (red: the credential stays under both names) |
| F-30 | Medium | medium | yes | documentation quality | docs/sweep.md:67 | edge-path: in a UNIQUE column, two values that differ only in a provider's token inside a longer text become equal (F-05 in the token detector) | fixed in 471ca96 (red: two values with other tokens become equal) |
| F-31 | Medium | high | no | test quality | internal/sweep/encoded_email_test.go:65 | missing-ac-test: no test reads the replacement of a `%40` address of no known user under an email name | fixed in 471ca96 (its mutants are killed) |
| F-32 | Medium | high | no | test quality | internal/sweep/encoded_email_test.go:86 | shape-only-assertion: the test of the column length accepts an empty value at each limit | fixed in 471ca96 (its mutants are killed) |
| F-33 | Medium | high | no | test quality | internal/sweep/authheader.go:18 | surviving-mutant: seven of the eleven schemes have no test | fixed in 471ca96 (its mutants are killed) |
| F-34 | Medium | high | no | test quality | internal/sweep/authheader.go:155 | surviving-mutant: two of the limits of D-08 (16 letters, an inner capital) have no test | fixed in 471ca96 (its mutants are killed) |
| F-35 | Medium | high | no | test quality | internal/sweep/link.go:347 | surviving-mutant: the limit of 16 encodings and its guard have no test | fixed in 471ca96 (its mutants are killed) |
| F-36 | Medium | high | no | test quality | internal/sweep/link.go:95 | missing-ac-test: no test holds a link that is encoded twice and stands alone | fixed in 471ca96 (its mutants are killed) |
| F-37 | Medium | high | no | test quality | internal/sweep/link.go:265 | missing-ac-test: no link test uses a name of the new lists or `licence` | fixed in 471ca96 (its mutants are killed) |
| F-38 | Medium | high | no | test quality | internal/sweep/link.go:469 | surviving-mutant: no test ends a link with a closing bracket and nothing after it | fixed in 471ca96 (its mutants are killed) |
| F-39 | Medium | high | no | test quality | internal/sweep/licensekey.go:92 | surviving-mutant: some forms of a date, a time, and a number under a license name have no test | fixed in 471ca96 (its mutants are killed) |
| F-40 | Medium | medium | no | simplicity | internal/sweep/authheader.go:137 | unneeded-code: the rule of D-08 that plain words stay is asked by no AC | rejected: quote not found: internal/sweep/authheader_test.go:44 (F-18 holds the behavior) |
| F-41 | Medium | high | no | security | internal/sweep/link.go | edge-path: in a percent-encoded link, the credential after `Basic+` stays (`%3Fauthorization%3DBasic+…`), as the `+` is not read as a space there | fixed in 296ca63 (red: the credential after `Basic+` stays) |
| F-42 | Medium | high | no | security | internal/sweep/authheader.go | regression: since 471ca96, a header name right after `?`, `&`, or `#` keeps its credential (`#Authorization: Bearer …`) | fixed in 296ca63 (red: `#Authorization: Bearer scnry…` stays); open in part: after `.` or `#`, with no space after the colon (`headers.authorization:Bearer …`): blocker |
| F-43 | Medium | high | no | security | internal/sweep/authheader.go | regression: since 471ca96, an empty parameter with no quotes (`opaque=,`) ends the credential, so the later parameters stay | fixed in 296ca63 (red: `response=…` after `opaque=,` stays) |
| F-44 | Medium | high | no | correctness | internal/sweep/authheader.go:229 | regression: after a heading that ends in "Authorization", the attributes of a shortcode or a word of the next paragraph are cut | fixed in 296ca63 (red: `[gravityform ]`) |
| F-45 | Medium | high | no | correctness | internal/sweep/authheader.go:226 | regression: any two tags count as a name cell and its value cell, so a brand name (`PayPal`) after such a heading is cut | fixed in 296ca63 (red: `PayPal` is cut) |
| F-46 | Medium | high | no | correctness | internal/sweep/authheader.go:302 | wrong-result: a script that sets the header from a variable loses the variable and the code after it | fixed in 296ca63 (red: `auth` is cut); open in part: a name with no quotes (`authorization = userToken;`): blocker |
| F-47 | Medium | high | no | correctness | internal/sweep/authheader.go:304 | wrong-result: a `null` or a number under `authorization` in a list of objects is cut with the brackets after it | fixed in 296ca63 (red: `null},{` is cut) |
| F-48 | Medium | high | no | correctness | internal/sweep/authheader.go:219 | regression: the second argument of any call, and the `value` beside any label that ends in "Authorization", are emptied | fixed in 296ca63 (red: `'acme-shop'` is emptied) |
| F-49 | Medium | high | no | spec/intent | internal/sweep/authheader.go:116 | ac-not-met: `authorization` after `&amp;` in a link is read as a header, so the rest of the link and a flag are lost | fixed in 296ca63 (red: `&amp;page=kcnry2` is lost) |
| F-50 | Medium | high | no | correctness | internal/sweep/link.go:296 | regression: in minified code, an assignment to `token` or `pass` after `a/b?c:d;` is read as a parameter, and the code after it is cut | fixed in 296ca63 (red: `e;f(1);g(2)` is lost) |
| F-51 | Medium | high | no | security | internal/sweep/authheader.go:154 | regression: since 471ca96, a credential in braces or square brackets counts as an object and stays (`"Authorization":"{7F3A…}"`) | fixed in 296ca63 (red: the key in braces stays) |
| F-52 | Medium | high | no | documentation quality | docs/sweep.md:501 | doc-wrong: the page says that a value with no scheme is cut after a name in quotes, but since 296ca63 it stays when it has no quotes itself | blocker |
| F-53 | Medium | high | no | security | internal/sweep/authheader.go:374 | quadratic: a text made on purpose, such as `'authorization',[0] => ` repeated, takes time by the square of its length (32 KB: 2.3 s, 240 KB: 123 s); and a value of 14 MB made for it stops the run (`schemed` calls itself) | blocker |
| F-54 | Low | medium | no | security | internal/sweep/licensekey.go:115 | edge-path: two license keys in one field, one per line, stay | listed |
| F-55 | Low | medium | no | correctness | internal/sweep/licensekey.go:118 | wrong-result: an ID such as `field_5f3a9c2e51d8b` under `key` in a settings group has the form of a key (D-05) and is emptied | listed |
| F-56 | Low | high | no | spec/intent | internal/sweep/authheader.go:131 | wrong-result: the word after a scheme is cut in a sentence too (`Authorization: Basic authentication failed`) | listed |
| F-57 | Low | high | yes | correctness | internal/sweep/sweep.go:629 | doc-wrong: the lines of the comment on `phone` are in the wrong order | listed |
| F-58 | Low | high | no | documentation quality | cmd/wanonymizer/link_secrets_test.go:85 | doc-wrong: the comments of three AC tests say more than the tests check | listed (+5 more Low) |

## Blockers

- F-42: after a dot or a `#`, a header name with a colon and no space after it keeps its credential in a text (`headers.authorization:Bearer …`, `"headers.authorization":"…"` in a log). Rare. main leaves every such header in the copy.
- F-46: a script that is stored as text loses its variable when the header name has no quotes (`authorization = userToken;`), so the script fails in the copy. Rare; main keeps it.
- F-52: one sentence of docs/sweep.md (line 501) promises that a value with no quotes is cut after a name in quotes; it stays.
- F-53: a text that somebody makes on purpose can hold the run for minutes or hours, for example through a form that a plugin stores (240 KB: 2 minutes). main takes no extra time. (The failing cases of all four blockers are in the local file `.specstral/.local/tmp/Q-020-blockers_test.go.txt`; `Q-020-probe.sh` beside it runs such a file, renamed to `…_test.go`, on a commit.)

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | A flag (`yes`, `no`, `on`, `off`, `true`, `false`, `0`, `1`) stays under each name that this quick adds | Q-019 D-02, the user's choice of 2026-12-24: a flag is no usable secret, and Q-019 keeps flags under every hint | Empty it, as main does under the older secret names: settings change until Q-019 is merged |
| D-02 | The word `key` alone stays no hint, but for a value with the form of a key directly inside a license or settings group | M-004 D-16. In the 9 exports, `key` holds about 45,000 cart item keys and over 900,000 plain words, while `key` with such a value directly inside a group whose name ends in `settings` or holds `license` was a secret each time (13 values of 7 plugins) | `key` as a hint: carts and form definitions break |
| D-03 | The report keeps its line that the sweep does not read URL-encoded values; docs/sweep.md says which encoded forms it reads | M-004.AC-07 asks for the line, and it stays true for every other encoded value | Change the line: a change of the report text, which the recorded base outputs pin |
| D-04 | The names that this quick adds count only at the end of a field's name, and docs/sweep.md gives them a list of their own | In the exports, `mwp_potential_key_time`, `lic_key_id`, and `simba_tfa_priv_key_format` hold settings; with a list of their own, M-004.AC-04 still holds for the older names | Anywhere in the name, as the older hints: such settings are emptied |
| D-05 | The form of a key is one piece of text without spaces, of 16 or more characters, or of 8 or more with letters and digits; words joined by `_` or `-` with no digit, dates, numbers, and links do not count | The user's choice (2026-12-25): the exports hold keys (`acf_pro_license`, `facetwp_license`) and settings (`valid`, a time in `wp_rocket_settings`) under these names | Empty each value: a license status or date is lost |
| D-06 | The list holds the names of B-117 and the other secret names found in the exports and in the code of plugins (2026-12-25). Two-factor: `backup_code(s)`, `recovery_code(s)`, `emergency_codes`, `totp_key`, `totp_pending_key`, `two_factor_key`, `gauth_key`, `priv_key`, `2fa_qr`, `ga_qr_code`. Keys: `service_key`, `potential_key`, `communication_key(s)`, `nossl_key`, `activate_key`, `production_key`, `sandbox_key`, `transaction_key`, `signature_key`, `api_signature`, `merchant_key`, `consumer_key`, `oauth_key`, `encrypt_key`, `licence_key`, `lic_key`, `purchase_code`, `purchase_key`, `cron_job_key`, `accesskey`, `localkeys`, `encryptionphrase`, `cloudflare_key`, `protect_key`, `unblock_key`, `credentials` | The user's choice (2026-12-25): it is the same gap. In the exports, one of these names holds something else: `PayPal Transaction Key` in 27 rows of site A, which are emptied | Only the names of B-117: `consumer_key` (the license of WP Rocket) and `transaction_key` (Authorize.net) stay |
| D-07 | Secret parameters are emptied in every link of a swept value, posts and logs included | The user's choice (2026-12-25): an activity log of site I holds 474 links with `auth_key`. A link that needs its token no longer works in the copy | Only update and download links: login tokens in logs stay |
| D-08 | In a text, a header name counts by the sign of a value after it. A strong sign (`Name:`, a value in quotes, a PHP list, a call that sets a header, a table cell): the scheme (`Basic`, `Bearer`, and nine more) stays and what follows it is cut; with no scheme, a value in quotes or in a list is cut whole, and in a sentence only a word that can be a secret (letters with digits, a capital inside, 16 letters or more). A weak sign (a heading, another call): only such a word after a known scheme. A flag, a number, an object, and a variable of code stay | AC-02 leaves this open. A sentence, a shortcode, and a script must stay as they are (F-18, F-44 to F-48) | Cut up to the end of the line: texts and scripts break. The cost: a secret of small letters with no scheme and no quotes stays, and so does one with no scheme after a weak sign |
| D-09 | A secret word of the older list counts also when it is written together with a word before it, `pass` and `tokens` included; a list of exceptions keeps common words and settings (`bypass`, `compass`, `maxtokens`, `totaltokens`). `key` alone does not count | AC-03 names no full list. Too many common words end in `key` (`monkey`, `hotkey`), and few in the others (F-26) | Leave out `pass` and `tokens`, as the first build did: a password under `smtppass` stays |
| D-10 | A position in a list counts as no group, so `key` in each element of a list directly under a license or settings group is emptied too; the spelling `licence` counts for a group as for a field | The path of a JSON value holds no list positions, so the sweep cannot tell the two apart, and one rule for both forms is easier to predict | Only a `key` with no list between: serialized and JSON values would differ |
| D-11 | The name of an address written with `%40` starts after an escape that no name holds (`%3D`, `%26`, `%20`), and an escape that writes a character of a name (`%2B`, `%2E`, `%5F`) belongs to it; a `+` belongs to it too | `jane%2Bshop%40mail.com` is one address, and a cut inside its name would leave a part of it in the copy | Read `+` as a space: `jane+` of `jane+shop%40mail.com` stays |

## Not added

- One home for the flags: the branch of Q-019 also defines `flags`, in `internal/sweep/settings.go`, so the second of the two branches that is merged must drop one: it is work of the merge.
- An exception for the names of software licenses (`Apache-2.0`) under a license name: D-05 is the user's rule, and docs/sweep.md names the case.
- The license key of WP Rocket in the path of its update link, and the parameter `k` of the update link of ACF: the names say nothing, no export held one, and WordPress keeps update links in transients, which the run removes.
- The headers `Cookie` and `Set-Cookie` of a request log: no field with these names is in the 9 exports.

## Learnings

- A reader of free text loses normal text as easily as it leaves secrets: fix round 1 changed 89 of 231 normal texts, and no test showed it (B-131).
