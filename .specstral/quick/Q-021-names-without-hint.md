---
id: Q-021
title: names under fields without a hint
type: feature
rigor: strict
status: defined
spec_hash: 2a744e5a185bcbfe5b85f76429a7f441a16da66dd09b6724ad0cf04d18fe54a8
---

## Spec

The sweep leaves personal data in the copy when the name of a field, or the form of a value, gives it no sign. A test of v0.7.0 on 9 real exports found such data, and main shows each case with made-up data: names and phone numbers under `f_name`, `l_name`, `contact_no`, `author_name`, and `user_name`; the slug of a user (`user_nicename`), which is often made from the email address; a login that is the key of an array, as in a log of failed logins; the IP address inside a host name (`host-81-2-69-142.example.net`); and a serialized value that the database cut at 65,535 bytes, which docs/sweep.md says is emptied. The fix replaces or empties each of them, and page addresses, roles, and settings stay as they are. Takes B-118.

### Acceptance criteria

- AC-01: A swept value holds a new first name, last name, or full name, or a phone number of the same shape, when the name of its field holds `f_name`, `l_name`, `author_name`, or `contact_no` as a name hint of docs/sweep.md.
- AC-02: A swept value under a field name that holds `user_name` or `username` holds the new value of the user that it equals, else a new email address for an email address, a new full name for a text with a space, and a new login for every other value, when the field's name names no setting.
- AC-03: A swept value holds the new slug that a user gets in the users table, when no rule names the value and it equals that user's `user_nicename` as a whole, without case; the address of a page or a category (`post_name`, `slug`) stays.
- AC-04: The key of an array or an object holds the new value of a user, when it equals that user's login, email, display name, or slug as a whole and a name around it holds the word `login`, `user`, or `author`; a common word such as `customer`, a role, and each key under another name stay.
- AC-05: A public IP address written with hyphens in a host name (`host-81-2-69-142.example.net`) holds the replacement of that address, also written with hyphens, when a swept value holds the host name; the rest of the host name, a private address, a file name such as `photo-10-12-20-24.jpg`, and four numbers with no domain after them stay.
- AC-06: A swept value that starts like serialized data and is cut before its end is empty and counted in both reports as unreadable, when it stands alone or inside a serialized or JSON value, where only the cut string is emptied.

## Route

quick

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Six names count as name hints: `f_name`, `l_name`, `contact_no`, `author_name`, `user_name`, and `username` | The user's choice (2026-12-25). In 3 of the 9 exports, the login log of Wordfence (`wflogins`) keeps about 450 rows of failed logins under `username`, some of them names and phone numbers. About 10 settings change too, such as the account name of an Instagram feed, the title of a product filter under `f_name`, and the names of plugin authors in update data (`AuthorName`) | Without `username`: the failed logins stay |
| D-02 | A value under `user_name` or `username` is replaced by its form (AC-02) | The user's choice (2026-12-25): such a field holds a login in some plugins, and a full name or an email address in others, and the copy stays easy to test | Always a full name: a login or an email address becomes a name. Empty: logs show no user |
| D-03 | A key changes only under a name that names a user, and never when it is a common word | The user's choice (2026-12-25). In the 9 exports, about 60,000 keys equal a login or a display name by chance, while the 2,078 keys of `limit_login_logged` in site H are real logins | Also a key with a space, a dot, or an `@` under any name: a setting can break, and the exports hold 1 such key |
| D-04 | The common words of AC-04 are the list of Q-019 (`internal/sweep/common_words.go`, docs/sweep.md), and a name around a key that holds `role`, `roles`, or `capabilities` names no user | One list for values and keys. A key such as `editor` under `acme_user_roles` is a role | A second list only for keys: the two drift apart |
| D-05 | In a host name, only the numbers of the address change | The user's choice (2026-12-25): the domain of the internet provider names no person | The whole host name: a host name inside a longer text is harder to find in full, and the logs say less |
| D-06 | A host name with an address is four numbers of 0 to 255, or an IPv6 address, with a hyphen between all parts, then a domain of two labels or more that ends in no file type | This covers about 3,300 values with IPv4 and 170 with IPv6 in the 9 exports; about 1,500 image names and SVG paths have a similar form and must stay. An address as 8 hex digits or as 12 digits stays (about 10 values), and docs/sweep.md names the limit | Four numbers with a hyphen anywhere: image names change |
| D-07 | A cut value is emptied whole, at any length, when it starts as an array (`a:5:{`), an object (`O:8:"`, `C:8:"`), or a string (`s:12:"`) and cannot be read whole | M-004 D-09, the user's choice for unreadable values, and docs/sweep.md; WordPress cannot read such a value either. The 9 exports hold 2, both of 65,535 bytes, and no whole value with other text after it | Read the value up to the cut: more code for 2 values, and the string at the cut still has no known end |
| D-08 | A flag (`yes`, `0`) under the six names is replaced on this branch as under the older hints; the rule of Q-019 that flags stay covers these names too once both are merged | One rule for flags in one place | A flag rule of its own here: the merge must then remove one of the two |

## Learnings

- Q-016, Q-018, Q-019, and Q-020 change the same files of `internal/sweep` and `internal/anonymize`, and D-04 and D-08 use code of Q-019. The build is simpler after their release, with the new main merged into this branch. Built before it, this quick must bring the list of common words itself, and the merge must drop one copy.
