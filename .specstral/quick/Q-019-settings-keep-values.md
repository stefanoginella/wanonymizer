---
id: Q-019
title: settings keep their values
type: feature
rigor: strict
status: defined
spec_hash: cb7fb3606474f6975df4957fc577f7d005b5514cac9bd582280e9d308f037e5f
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

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Under an email or IP hint, only the forms of a setting stay, and every other value is replaced as before | The user's choice (2026-12-24). A count on the 9 exports, with no value printed: of 1,981 values without an `@` directly under an email name, 842 have such a form, 24 are hashes, and 39 are longer numbers; under an IP name, 16,506 values are addresses stored as 4 or 16 raw bytes | Replace only a value with an `@` or a readable IP address: names, hashes of addresses, and raw IP addresses stay |
| D-02 | The eight flags also stay under a secret or an address hint, which replaces M-004 D-37 for these values only | The user's choice (2026-12-24): about 8,500 values that are only `yes` or `no` are emptied under secret names in the 9 exports, and none of the flags is a usable secret | Keep emptying them: settings such as `woocommerce_registration_generate_password` are off in the copy |
| D-03 | The listed settings of a field definition also stay under a secret hint | The user's choice (2026-12-24): a registration form keeps its password field, and a string under a name that is not listed, such as `value`, is still emptied | Not under secret names: password fields lose their type and label |
| D-04 | A common word as a login or display name is matched only in a field that names a user, from a fixed list of about 500 words: roles, departments, mailboxes, and settings in English, Italian, Spanish, French, German, Dutch, and Portuguese, and no given name or surname of the shipped name lists (`internal/pseudo/names_<locale>.go`) | The user's choice of a fixed list (2026-12-24), of about 500 words and not 1,000: the next words would be everyday words that are also surnames or nicknames, and such a login would stay. 100 words are not enough. In the 9 exports, 108 words match 11 different logins and names, and 404 more words match 5 others (`contabilita`, `stampa`, `studio`, `tecnico`, `cookie`). `info`, `customer`, `marketing`, `social`, and `link` alone changed over 12,000 values outside of user fields | Every short one-word login: about 19,000 personal logins and names stay; no change: such values stay wrong |
