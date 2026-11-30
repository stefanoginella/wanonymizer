# Glossary

**Anonymization**: replacing or removing values so that the tool keeps nothing to restore them. The word names the tool's mode, not a legal status of the output. _Avoid_: scrubbing, sanitizing.
**Canary value**: a made-up, unique value planted in a test fixture; a test fails when it appears in the output, a log, or a report. _Avoid_: marker, sentinel.
**Pack**: a data file of rules for one product (WordPress core, WooCommerce, one plugin): which tables, columns, and keys hold what kind of data. _Avoid_: provider, template, plugin.
**Pseudonymization**: replacing values while keeping an encrypted map to restore them. A later initiative; its output stays personal data. _Avoid_: reversible anonymization.
**Run key**: the random key made at the start of each run and held only in memory; every replacement of the run comes from it, and nothing stores it. _Avoid_: seed, salt.
**Sweep**: the pass that runs detectors over tables and keys that no pack or config covers. _Avoid_: scan, auto-detect.
**Table of keys**: a table whose rows each hold one key and its value, such as options, usermeta, postmeta, and sitemeta; a pack gives its rules by key, and a row whose key has no rule is removed until M-004 (M-003 D-06). _Avoid_: meta table, for options and sitemeta.
**Users table**: a table that the users rules of the core pack match: its name ends in `users` and it has the core user columns, whatever its prefix (M-002 D-07). _Avoid_: `wp_users`, for a table of any prefix.
