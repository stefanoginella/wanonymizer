---
id: Q-020
title: secrets under names without a hint
type: feature
rigor: strict
status: defined
spec_hash: 7dc0ceae4086dad1c86dcb8a2f6728969f3f66fcbfdf8d0e0bf3becc9c08ce97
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

## Not added

- The license key of WP Rocket in the path of its update link, and the parameter `k` of the update link of ACF: the names say nothing, no export held one, and WordPress keeps update links in transients, which the run removes.
- The headers `Cookie` and `Set-Cookie` of a request log: no field with these names is in the 9 exports.
