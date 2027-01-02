---
id: R-001
title: old project lessons
date: 2026-12-30
---

## Summary

Question: what did the old code base of wanonymizer (0.0.1 to 0.8.2) teach, and what can the new one reuse?

Answer: data with rules worked, and data without rules was not safe. The sweep of unknown data had an open goal, so each fix led to new findings. The test on 9 real exports found in one day 11 problems that a month of made-up fixtures had missed. The new code keeps the knowledge (research, packs, fixtures, dump facts), not the code.

Sources: the owner's summary of 2026-12-30, the private test report of 2026-12-23 (version 0.7.0), and the files of `../wanonymizer-old` at tag v0.8.2. The old repository is only on the owner's computer. A fact taken from it is checked against a test site before use.

## Dump facts

The reader and writer must handle these from the start:

- phpMyAdmin adds the unique keys at the end of the file, with `ALTER TABLE ... ADD UNIQUE KEY`.
- A column with a unique key needs a distinct replacement per value. An emptied unique column makes the import fail.
- A PHP-serialized value holds the byte length of each string (`s:N`), and each length must be written again after a change. A serialized value can hold another serialized value. A column can cut a value at 65,535 bytes.
- JSON values hold `\u` escapes and `\/`.
- A latin1 dump holds cp1252 bytes. Old sites also store UTF-8 text in latin1 tables.
- A replacement can be longer than its column allows.
- Some tools write a blob as a hex literal (`0x...`).
- MySQL writes conditional comments inside `CREATE TABLE`, for example for partitions.
- A dump can have several GB, with one very long `INSERT` line. It is read as a stream, with bounded memory.
- Input can be gzip.
- A multisite network has tables under several prefixes and one shared users table. Its `sitemeta` table can hold the WordPress keys and salts.
- A statement that the reader does not know stops the run with an error.
- The output still holds the scheduled tasks, the active plugins, and the live domain. A copy that starts can send email or call a payment service.

## Results on real exports

Version 0.7.0, 9 exports: 6 from phpMyAdmin 5.2, 2 from mysqldump 8.0, 1 from mariadb-dump 11.5.

- No run failed, no serialized value broke, and 8 of 9 outputs imported.
- The largest export (3.5 GB) took 154 seconds. The highest memory use was 469 MB.

Wrong changes:

- Decimal numbers were read as phone numbers, so amounts and map positions changed.
- Image file names changed, because they looked like phone numbers or emails (`name-1024x1024.jpg`, `name@2x.png`), so images were missing.
- Settings under a field name with `email`, `ip`, or `phone` were replaced by fake values, also flags such as `no` and types such as `email`.
- A user with the login `info` changed 9,129 log rows.
- The output of one phpMyAdmin export did not import: the unique keys at the end of the file were not read.
- Order slugs with a date changed, because they looked like phone numbers.

Values that stayed:

- Backup codes and QR links of two-factor plugins, license keys under names without a hint, and keys in logged `Authorization` headers.
- Names in fields without a hint, such as `f_name`, `l_name`, and `author_name`, and user slugs (`user_nicename`).
- Names, streets, and phone numbers in mail logs.
- Emails inside form definitions.

WordPress was never started on a copy. The fixes of 0.8.0 to 0.8.2 never ran on the real exports.

A run of 0.8.2 on a made-up plugin table kept a first name, two street addresses, dates of birth, a tax code, two bank account numbers, a card number, a health note, and full names in a mail log.

## Why the work went in circles

- Two goals at once on unknown data: nothing personal stays, and nothing harmless changes. A fix for one broke the other.
- The goal of the sweep was open, and free text has no end. The sweep grew to 8,763 lines. One finding, a key in a logged `Authorization` header, became about 2,300 lines with 68 review findings.
- Each review finding on made-up input counted as a leak that must be fixed.
- No number said when a part was done.
- The fixtures came from the same process as the code, so they had the same gaps.
- A detector acts on every site. A fix for one site changed harmless data on others.

## What to reuse

All paths are in `../wanonymizer-old`.

- `.specstral/research/`: files on prior art, dump formats, the data of WordPress core, WooCommerce, and the form plugins. Their numbers are not the numbers of this project.
- `packs/*.yaml`: the tables, columns, and keys that hold personal data and secrets. The packs for WooCommerce Memberships, WooCommerce Bookings, and WPForms were never tried with the real plugin.
- `cmd/wanonymizer/testdata/`: made-up dumps of each dump tool and database version, as inputs of the new reader.
- `*_repro_test.go` (241 files): use those on the dump reader and on serialized and JSON values. Do not carry over those on the sweep.
- `docs/restored-copy.md`: how to turn off email, scheduled tasks, and payments in a copy, and how to change the domain.
- `.specstral/roadmap.md`: its backlog is a list of known limits, not a list of work.
- `.specstral/.local/db-tests-2026-12-23/`: the private test report and the compare program. Private: never commit them.

## Advice for the test sites

- A WordPress site in WordPress Playground does not fit, because it uses SQLite.
- A site that can be built again with newer versions also shows when an update adds a table or a key without a rule.
- The content is still made up, so the real exports stay the last check.
