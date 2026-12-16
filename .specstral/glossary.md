# Glossary

**Anonymization**: replacing or removing values so that the tool keeps nothing to restore them. The word names the tool's mode, not a legal status of the output. _Avoid_: scrubbing, sanitizing.
**Canary value**: a made-up, unique value planted in a test fixture; a test fails when it appears in the output, a log, or a report. _Avoid_: marker, sentinel.
**Pack**: a data file of rules for one product (WordPress core, WooCommerce, one plugin): which tables, columns, and keys hold what kind of data. _Avoid_: provider, template, plugin.
**Pseudonymization**: replacing values while keeping an encrypted map to restore them. A later initiative; its output stays personal data. _Avoid_: reversible anonymization.
**Run key**: the random key made at the start of each run and held only in memory; every replacement of the run comes from it, and nothing stores it. _Avoid_: seed, salt.
**Known user**: a user of a users table whose login, email, display name, or URL, found as a whole value without case in swept data, gets that user's replacement (M-004 D-03); with a FILE input every user is known from the first pass, on stdin only the users read so far. _Avoid_: matched user.
**Name hint**: a word in a column, key, or field name (email, phone, first name, password, street…) that gives a swept value that kind's replacement whatever it holds, when no rule names the field (M-004 D-04, report D-15). The README lists them. _Avoid_: field rule.
**Sweep**: the pass that runs the detectors (emails, phone numbers, public IP addresses, keys and tokens, known users, name hints) over every string value that leaves the run without a rule's replacement, and replaces what they find; every other byte stays (M-004 D-01). _Avoid_: scan, auto-detect.
**Table of keys**: a table whose rows each hold one key and its value, such as options, usermeta, postmeta, and sitemeta; a pack gives its rules by key, and a row whose key has no rule is kept and swept, or removed with `--strict` (M-003 D-06, M-004 D-01). _Avoid_: meta table, for options and sitemeta.
**Users table**: a table that the users rules of the core pack match: its name ends in `users` and it has the core user columns, whatever its prefix (M-002 D-07). _Avoid_: `wp_users`, for a table of any prefix.
