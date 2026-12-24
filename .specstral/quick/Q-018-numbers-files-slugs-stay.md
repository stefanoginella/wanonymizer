---
id: Q-018
title: amounts, image names, and order slugs stay
type: feature
rigor: strict
status: defined
spec_hash: 5e47a4fbb88a46ba9e902d23cb24479706f75728b7a94022fb9207ae55f5ba87
---

## Spec

The sweep changes values that are no personal data, so a copy of a real site shows wrong amounts and missing images. A test of v0.7.0 on 9 real exports found three kinds, and main shows each with made-up data. First, the phone detector reads a decimal number as a phone number: tax and order amounts, exchange rates, and map coordinates get new digits (`0.703279`). Second, it changes the image file names of attachments, while the files on disk keep theirs: a pixel size reads as a phone extension (`made_up_02-1024x1024.jpg`), a density mark as an email address (`made-up@2x-245x245.png`), and the image size name `et-pb-image--responsive--phone` of Divi as a phone hint. Third, the date in the slug of an order reads as a phone number (`order-apr-01-2018-0844-pm`). The fix keeps these values wherever the sweep reads them, and still replaces a real phone number or email address. Takes B-115.

### Acceptance criteria

- AC-01: A swept value that is a plain decimal number as a whole (`0.703279`, `120.491803`, `-122.4194155`), or a list of them with commas between (`43.3625659,13.3453276`), stays as it is, when no name hint covers its field; a number from 200 to 999 with exactly 7 decimals and no minus sign (`333.1234567`) is still replaced as a phone number.
- AC-02: An image file name in a swept value, such as `_wp_attached_file`, `_wp_attachment_metadata`, `_wp_attachment_backup_sizes`, or post content, stays as it is, when it ends in a pixel size (`made_up_02-1024x1024.jpg`), holds a density mark (`made-up@2x-245x245.png`, `made-up@0.5x2.png`), or sits in the attachment data under an image size whose name holds a hint word (`et-pb-image--responsive--phone`); a phone number or an email address that a run replaces today in the rest of an image file name (`333-1234567.jpg`) is still replaced.
- AC-03: The slug of an order, a refund, or a subscription stays as it is, when it holds the date and time as WooCommerce writes them (`order-apr-01-2018-0844-pm`).

## Route

quick

## Decisions

| ID | Decision | Why | Rejected alternative |
|---|---|---|---|
| D-01 | Every plain decimal stays but one form: 200 to 999, a point, and 7 digits, with no minus sign | The user's choice (2026-12-24): a probe of main shows this as the one-point form of Italian and US numbers, and WooCommerce rounds amounts to 6 decimals by default. A rarer form such as the Spanish `612.345678` stays | Keep every decimal: Italian and US numbers stay; keep only 1 or 2 digits before the point: amounts of 100 or more change |
| D-02 | The decimal rule covers a whole value, and a list of decimals with commas between them | The user's choice (2026-12-24): map plugins write a point as one value, and main changes it too | A whole value only: map points move; also inside text: more phone numbers in text stay |
| D-03 | A real phone number or email address in an image file name is still replaced, so that image is missing in the copy | The user's choice (2026-12-24): else it stays in the output. B-126 holds the idea to rename the files too | Keep all names in the attachment fields: numbers and addresses stay |
