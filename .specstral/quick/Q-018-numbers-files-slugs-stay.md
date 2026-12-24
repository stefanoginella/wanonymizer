---
id: Q-018
title: amounts, image names, and order slugs stay
type: feature
rigor: strict
status: done
spec_hash: 5e47a4fbb88a46ba9e902d23cb24479706f75728b7a94022fb9207ae55f5ba87
ac_test_commits:
  - b165ec4e0b2699574c79effee399d3603b7c3678 5e47a4fbb88a
changelog:
  - "Fixed: Amounts, rates, and map coordinates, image file names with a pixel size or a density mark, and the slugs of orders stay as they are. The run no longer reads them as phone numbers or email addresses, so far fewer images are missing in the copy."
---

## Spec

The sweep changes values that are no personal data, so a copy of a real site shows wrong amounts and missing images. A test of v0.7.0 on 9 real exports found three kinds, and main shows each with made-up data. First, the phone detector reads a decimal number as a phone number: tax and order amounts, exchange rates, and map coordinates get new digits (`0.703279`). Second, it changes the image file names of attachments, while the files on disk keep theirs: a pixel size reads as a phone extension (`made_up_02-1024x1024.jpg`), a density mark as an email address (`made-up@2x-245x245.png`), and the image size name `et-pb-image--responsive--phone` of Divi as a phone hint. Third, the date in the slug of an order reads as a phone number (`order-apr-01-2018-0844-pm`). The fix keeps these values wherever the sweep reads them, and still replaces a real phone number or email address. Takes B-115.

### Acceptance criteria

- AC-01: A swept value that is a plain decimal number as a whole (`0.703279`, `120.491803`, `-122.4194155`), or a list of them with commas between (`43.3625659,13.3453276`), stays as it is, when no name hint covers its field; a number from 200 to 999 with exactly 7 decimals and no minus sign (`333.1234567`) is still replaced as a phone number.
- AC-02: An image file name in a swept value, such as `_wp_attached_file`, `_wp_attachment_metadata`, `_wp_attachment_backup_sizes`, or post content, stays as it is, when it ends in a pixel size (`made_up_02-1024x1024.jpg`), holds a density mark (`made-up@2x-245x245.png`, `made-up@0.5x2.png`), or sits in the attachment data under an image size whose name holds a hint word (`et-pb-image--responsive--phone`); a phone number or an email address that a run replaces today in the rest of an image file name (`333-1234567.jpg`) is still replaced.
- AC-03: The slug of an order, a refund, or a subscription stays as it is, when it holds the date and time as WooCommerce writes them (`order-apr-01-2018-0844-pm`).

## Route

quick

## Checklist

- [x] AC-01: plain decimals and lists of them stay, but the one-point phone form
- [x] AC-02: image file names with a pixel size or a density mark, or under a size name with a hint word, stay
- [x] AC-03: order, refund, and subscription slugs with their date and time stay
- [x] review (skipped: UI/a11y: no UI; data/API contract: no flag, format, or config key changed; agent instructions: none changed; 2 fix rounds, F-31 and F-32 open)
- [x] verify (checker at 68d3c0e: each part of make check pass: fmt vet lint tidy build deps, test-race, test-memory; specstral check 0 errors; AC-test commit b165ec4 red, 12 failing as recorded; DoD: canary tests of the command, and 87 values of the docs match runs of the tool. CI on PR #30, run 51653187483: every job green, `check-import` included, but `test (macos-latest)`: GitHub gave it no runner (B-094); its two commands pass on a local macOS arm64)

## AC tests

- b165ec4: go test ./internal/sweep ./cmd/wanonymizer -run 'PlainDecimal|OnePoint|ImageName|ImageFileNames|OrderSlug' → 12 failing: the sweep still changes decimals, image file names, and order slugs that must stay

## Blockers

- F-31: `2015550123@2x-min.png` was replaced before, as an email address, and now stays. AC-02 asks for both: a name with a density mark stays, and a phone number that is replaced today is still replaced. A. It stays, and D-04 covers it too (Recommended: such a name looks the same as an ID or a time, and `2015550123.jpg` and `2015550123@2x.png` stay today); B. it is replaced, and an image whose name is a long ID can be missing in the copy.
- F-32: in an image name with text after its density mark, or under a size name with a hint word, a date with a time and a short number next to it can still be read as a phone number, so that image is missing in the copy (`Screenshot_2012-01-02-01-28-47-12-480x212.jpg`, `DSC_0123_2020-03-24-11-43-11@2x-min.png`). Before Q-018, every such name changed. `02-01-28-47-12` also has the form of a French number. A. Accept it as a known limit, named in docs/sweep.md (Recommended: it leaks nothing, and a missed number would); B. such a name stays, and a French number right after a date can stay too. The test is in .specstral/.local/tmp/q018/.

## Findings

| ID | Severity | Confidence | Pre-existing | Lens | Location | Text | Result |
|---|---|---|---|---|---|---|---|
| F-01 | High | high | yes | spec/intent, correctness | internal/sweep/imagename.go:36 | ac-not-met: `logo@2x-min.png` still becomes an email address | fixed in b98acab (red: 8 names become an email address) |
| F-02 | Medium | high | yes | correctness, spec/intent | internal/sweep/imagename.go:39 | ac-not-met: `made_up_02-1024x1024-copy-150x150.jpg` still changes | fixed in b98acab (red: 4 names change) |
| F-03 | High | high | no | security, correctness | internal/sweep/imagename.go:36 | sensitive-data-exposure: the number of `2026/01/201-555-0123@2x-300x300.png`, replaced before, stays | fixed in b98acab (red: the number stays in 7 names) |
| F-04 | Medium | high | yes | spec/intent, correctness | internal/sweep/imagename.go:43 | ac-not-met: `.jpe`, `.jfif`, and `.heif` names, and a name with a space under a size name, still change | fixed in b98acab (red: 3 types and the name with a space change) |
| F-05 | Medium | high | no | security, spec/intent, correctness | internal/sweep/imagename.go:122 | sensitive-data-exposure: under a size name with a hint word, separated numbers such as `333_1234567` and `201-555-0123-2026` stay | fixed in b98acab (red: 5 numbers stay) |
| F-06 | Medium | high | no | correctness | internal/sweep/imagename.go:126 | edge-path: under such a size name, a date and time is read as a phone number | fixed in b98acab (red: 2 names change) |
| F-07 | Medium | high | yes | correctness, documentation quality | internal/sweep/imagename.go:39 | edge-path: `made_up_02-1920x1080-scaled.jpg` still changes, against docs/sweep.md | fixed in b98acab (red: 4 names change) |
| F-08 | Medium | high | no | performance | internal/sweep/imagename.go:63 | quadratic: a long chain of pixel sizes takes seconds | fixed in b98acab (red: 40 KB takes over 1 s) |
| F-09 | Medium | high | no | performance | internal/sweep/ahead.go:84 | blocking-call: the workers skip decimals that still need the phone matcher | fixed in b98acab (red: 4 of 5 decimals are matched by the sweep itself; a decimal under a phone hint is still matched on one core) |
| F-10 | Low | high | no | performance, security | internal/sweep/imagename.go:115 | quadratic: a name that ends in many numbers takes seconds (lowered from Medium by its verifier) | fixed in b98acab (red: 2 KB takes 4.3 s) |
| F-11 | Medium | high | no | test quality | internal/sweep/imagename.go:88 | missing-ac-test: two numbers before a pixel size | fixed in b98acab |
| F-12 | Medium | high | no | test quality | internal/sweep/imagename.go:117 | missing-ac-test: numbers after a folder or before `-1`, and D-04, under a size name | fixed in b98acab |
| F-13 | Medium | high | no | test quality | internal/sweep/imagename.go:26 | missing-ac-test: name forms and image types that the docs name | fixed in b98acab |
| F-14 | Medium | high | no | test quality | internal/sweep/orderslug.go:18 | missing-ac-test: the years of an order slug | fixed in b98acab (red with F-18: the years 2009 and 2100 change) |
| F-15 | Medium | high | no | test quality | internal/sweep/decimal.go:63 | missing-ac-test: a decimal of 11 characters with its point elsewhere | fixed in b98acab |
| F-16 | Low | high | no | documentation quality | internal/sweep/imagename.go:59 | regression: `[201] 555-1234x1024.jpg` stays | fixed in b98acab |
| F-17 | Low | high | no | correctness | internal/sweep/orderslug.go:33 | edge-path: a slug after a letter outside ASCII changes | fixed in b98acab |
| F-18 | Low | high | no | simplicity | internal/sweep/orderslug.go:40 | unneeded-code: the year range of an order slug | fixed in b98acab |
| F-19 | Low | high | no | simplicity | internal/sweep/sweep.go:112 | naming: `Field.Size` is an index, not a size | fixed in b98acab |
| F-20 | Low | high | no | documentation quality | docs/sweep.md:230 | doc-wrong, doc-missing: 12 places of docs/sweep.md, docs/core.md, and docs/tester-guide.md | fixed in b98acab |
| F-21 | Low | high | no | performance | internal/sweep/sweep.go:261 | quadratic: two sorted lists of numbers are compared one by one | fixed in b98acab |
| F-22 | Low | high | no | test quality | internal/sweep/imagename.go:20 | missing-ac-test: small bounds of the image, size name, and slug rules | fixed in b98acab |
| F-23 | Low | medium | no | simplicity | internal/sweep/decimal.go:58 | duplicate-logic: two walks of one list, and a check that looks redundant | fixed in b98acab |
| F-24 | Low | high | no | documentation quality | .specstral/architecture/structure.md:18 | doc-wrong: the density mark is not read on the phone cache's result | fixed in the close commit |
| F-25 | Low | high | no | simplicity | cmd/wanonymizer/kept_values_helpers_test.go:7 | duplicate-logic: `assertRowsKept` repeats `assertKeptColumns` | listed: a file of the AC-test commit |
| F-26 | Low | medium | no | test quality | internal/sweep/image_name_test.go:67 | shape-only-assertion: the new address of `jane@scnry-mail.it.jpg` is not read | listed: a file of the AC-test commit |
| F-27 | Low | low | yes | correctness | internal/sweep/orderslug.go:14 | edge-path: a slug with a 24-hour time or a full month name changes | listed: no translation is known to write it |
| F-28 | Low | high | yes | verifier | internal/sweep/sweep.go:607 | doc-wrong: the comment of `phone` has its lines out of order | listed |
| F-29 | High | high | no | correctness, security | internal/sweep/imagename.go:123 | crash: `93.123.45.67 02-1024x1024.jpg` stops the run with a panic (added by b98acab) | fixed in 68d3c0e (red: 3 of 3 values panic) |
| F-30 | Medium | high | no | security | internal/sweep/imagename.go:44 | sensitive-data-exposure: a number right after a date in an image name stays, as in `20180401_084412_201-555-0123-480x212.jpg` (added by b98acab) | fixed in 68d3c0e (red: 7 of 7 names keep their number) |
| F-31 | Medium | medium | no | security | internal/sweep/imagename.go:52 | sensitive-data-exposure: a number in digits only stays before a density mark with other text (`2015550123@2x-min.png`), replaced before as an email address | blocker |
| F-32 | Medium | high | no | correctness | internal/sweep/imagename.go:254 | edge-path: a date with a time next to a counter or a camera number is read as a phone number, as in `Screenshot_2012-01-02-01-28-47-12-480x212.jpg` (added by 68d3c0e) | blocker |
| F-33 | Medium | medium | yes | correctness | cmd/wanonymizer/main.go:64 | unhandled-error: a Go panic skips the failure path: the temporary file of `-o` stays, and the exit code is 2 | listed: no known input panics at 68d3c0e (+1 more Low) |

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Every plain decimal stays but one form: 200 to 999, a point, and 7 digits, with no minus sign | The user's choice (2026-12-24): a probe of main shows this as the one-point form of Italian and US numbers, and WooCommerce rounds amounts to 6 decimals by default. A rarer form such as the Spanish `612.345678` stays | Keep every decimal: Italian and US numbers stay; keep only 1 or 2 digits before the point: amounts of 100 or more change |
| D-02 | The decimal rule covers a whole value, and a list of decimals with commas between them | The user's choice (2026-12-24): map plugins write a point as one value, and main changes it too | A whole value only: map points move; also inside text: more phone numbers in text stay |
| D-03 | A real phone number or email address in an image file name is still replaced, so that image is missing in the copy | The user's choice (2026-12-24): else it stays in the output. B-126 holds the idea to rename the files too | Keep all names in the attachment fields: numbers and addresses stay |
| D-04 | Under a size name with a hint word, a phone number written as digits only (`2015550123-480x212.jpg`) stays | A digit run cannot be told from an ID or an edit time, which must stay (`made-up-e1700000000000-480x212.jpg`), and the same name stays in `_wp_attached_file` today | Replace every digit run there: the images of edited files stay missing |

## Not added

- Match decimals under a phone hint on all cores: a slower run only, for a column of distinct decimals under a phone name.
- A faster read of crafted image names (64 KB full of 2-digit groups takes about 8 s): only a crafted value is slow, and the time grows with the length only.

## Learnings

- The phone cache's key holds only a window of the value, so a rule that reads more text runs on the cache's result.
- A detector gets a part of the value: a walk back over the whole value reads text that an earlier detector took. `claim` now joins overlaps in one place.
- A random test of pieces side by side found the crash that tests of single forms did not.
