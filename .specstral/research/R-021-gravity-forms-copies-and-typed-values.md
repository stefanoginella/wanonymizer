---
id: R-021
title: gravity forms copies and typed values
date: 2026-12-25
---

## Summary

Questions (Q-022; backlog rows B-085, B-086, B-088, and B-119): which rows of a Gravity Forms entry hold a copy of its values, and does the plugin build them again? What can a visitor type in a price, a prefix, and a suffix? Where does `display_meta` hold a copy of the notifications? Two researchers answered on 2026-12-25 from the sources below. They read code and ran nothing.

Answer:

- `gform_product_info_*` is a cache. Gravity Forms builds it again from the entry and the current form when the row is missing, and deletes it itself when an entry is updated.
- `payment_element_order` (Stripe add-on) holds a copy of the whole entry: every field value, the IP, the browser string, and the page URL. It exists only for a subscription whose payment was pending. Only a later payment webhook reads it.
- `submission_data` (Stripe add-on) holds the item names, the option names, and the coupon codes of a payment, beside the billing address. It exists for a checkout that was not finished, or that had nothing to pay.
- `gform_order` holds no value that a visitor typed.
- A visitor's price is stored as typed. A normal browser changes it to a money string first, such as `$1,234.50`; a draft, a browser without JavaScript, the API, and an import can store any text.
- A suffix is always typed text. A prefix is a choice of the field's own list, or typed text in a form without that list.
- `display_meta` can hold `notifications` and `confirmations`, and the older keys `notification`, `autoResponder`, and `confirmation`. Gravity Forms reads the separate columns, not these copies.

## Findings

`F/` is `includes/fields/`; `PA` is `includes/addon/class-gf-payment-addon.php`; `S` is `class-gf-stripe.php` and `PES` is `includes/payment-element/class-gf-payment-element-submission.php`, both of the Stripe add-on 5.7.0. Every other path is of Gravity Forms 3.2.3.1.

### Copies of the values in an entry's rows

All four rows are PHP-serialized arrays.

- `gform_product_info_*`:
  - The keys are `gform_product_info__`, `gform_product_info__1`, `gform_product_info_1_`, and `gform_product_info_1_1`, as PHP writes false as an empty text (`common.php:4440`, `forms_model.php:3783-3792`). R-011 writes them as `<0|1>_<0|1>`, which is wrong. This follows from PHP's rules, not from a real dump.
  - Shape: `{products: {3: {name, price, quantity, options: [{id, field_label, option_name, option_label, price}]}}, shipping: {id, name, price}}`. `option_label` is `<field label>: <option name>`, and `shipping.name` is `<field label> (<method>)`. A repeater's product has a key such as `3_0` (`common.php:4659`).
  - A price that the visitor typed is in `products[].price` (`common.php:4479-4589`).
  - With no row, the plugin builds it (`common.php:4443-4444`: "if no static copy, generate from form/lead info"). It deletes the rows itself at an entry update (`forms_model.php:3781-3796`, `includes/api.php:1095-1096`) and in the personal data eraser (`includes/personal-data/class-personal-data.php:1182-1183`).
  - A new row comes from the current form: a field, a label, or a price that the admin changed later shows as it is now. The Coupons add-on adds its discounts again from its current coupons.
- `gform_order` (`PA:1168-1173`): the items of the form hold an ID and flags only, no name and no price (`includes/orders/exporters/class-gf-save-entry-order-exporter.php:28-47`). A trial or a discount item holds the name and the text of the add-on's feed, which the admin wrote.
- `payment_element_order` (`S:4852-4853`, `PES:459-470`): `{line_items: [{name, description, unit_amount, quantity}], subTotal, total, shipping, discountTotal, setup_fee, trial_days, temp_lead, submission}`. `temp_lead` is the whole entry (`1.3`, `ip`, `source_url`, `user_agent`, `created_by`, and the rest). `submission` is the data of `submission_data`. The plugin never builds the row again. Its only reader takes `total` when the webhook of a pending subscription arrives.
- `submission_data` (`S:4595`): `{form_title, address_line1, address_line2, address_city, address_state, address_zip, address_country, payment_amount, setup_fee, trial, line_items, discounts}`. The older card field adds `card_number`, `card_expiration_date`, `card_security_code`, and `card_name` (`PA:1477-1484`).
  - `line_items` and `discounts` are lists of `{id, name, description, quantity, unit_price, options}` (`PA:1625-1640`). `description` is `options: ` and the option names. `options` is the list of `gform_product_info_*`. The shipping item has `is_shipping` (`PA:1650-1657`). A coupon's code is in `id`, `name`, and `options`.
  - Stripe deletes the row when the payment is complete (`S:5378-5387`), and its only reader is that webhook (`S:5330`).
- Not known: whether version 7 of the Stripe add-on changed the last two rows, and what site code adds to them through filters.

### A price that the visitor types

- The check (`F/class-gf-field-price.php:51-57`, `currency.php:29-83`) removes each character but digits, the decimal mark, and `-`. It accepts a text with one digit or more, at most one decimal mark, and no `-`. So `john1@example.com` passes. A draft skips the check (`form_display.php:133,237-252`).
- The value is stored trimmed and not changed in any other way, in the entry row and in a draft's `partial_entry` and `submitted_values` (`forms_model.php:4276-4296,4593-4605`).
- The money string is the symbol on the left, a space, and the number, or the number, a space, and the symbol on the right (`currency.php:98-129`). USD, HKD, and ZAR have no space. JPY has no decimals.
- The currencies of `RGCurrency::get_currencies()` (`currency.php:161-413`), thousands mark first:
  - `,` and `.`: `$1,234.50` (USD), `HK$`, `R` (ZAR), `£ ` (GBP), `$ ` (AUD, MXN, NZD, SGD, TWD), `$ 1,234.50 CAD`, `₪ `, `RM `, `Php `, `฿ `, `¥ 1,235`.
  - `.` and `,`: `1.234,50 €`, `R$ 1.234,50`, `1.234,50 kr.` (DKK), `1.234,50 Ft`, `Kr 1.234,50` (NOK), `zł 1.234,50`.
  - a space and `,`: `1 234,50 Kč`, `1 234,50 Kr` (SEK). A space and `.`: `1 234.50 pyб` (RUB, written with a Latin p and y and a Cyrillic б).
  - `'` and `.`: `CHF 1'234.50`, in older versions with the symbol `Fr.`.
  - The filter `gform_currencies` can add others.
- The old field type `donation` stores the same (`F/class-gf-field-donation.php:7-9,55-61`). The pack does not map this type, so its values become filler already.

### The prefix and the suffix of a name field

- The field's `inputs` list holds `N.2` (prefix), `N.3`, `N.4`, `N.6`, and `N.8` (suffix). The prefix has `inputType: "radio"` and its own `choices` list, `[{"text": "Dr.", "value": "Dr."}, …]` (`js.php:729-737,1149-1190`). The default list is Dr., Miss, Mr., Mrs., Ms., Mx., Prof., and Rev., translated (`common.php:6172-6183`).
- An entry stores the choice's `text`, or its `value` when the input's `enableChoiceValue` is on (`F/class-gf-field-name.php:558-567`). It is stored raw, so an `&amp;` of the text is stored as `&`.
- The suffix is always a text input. The editor offers no choices for it (`F/class-gf-field-name.php:353,395`; `form_detail.php:2543-2554`).
- Before version 1.9, the format `extended` had a typed prefix and a typed suffix. Version 3.2.3.1 still shows such a field with a typed prefix.

### Notification copies in display_meta

- Before version 1.7, `display_meta` was the only store: `notification`, `autoResponder`, and `confirmation`. The upgrade wrote the new column and left the old keys (`forms_model.php:1336-1390`).
- A save of the form settings, or of an add-on's form settings, writes the whole form with `notifications` and `confirmations` (`form_settings.php:962,1071`; `includes/addon/class-gf-addon.php:4527-4535`). A save in the editor and `GFAPI::update_form` drop these two and keep the older keys (`form_detail.php:172-175`, `includes/api.php:251-256,508-536`).
- `notifications.<ID>`: addresses in `to`, `toEmail`, `cc`, `bcc`, `replyTo`, `from`, and `routing[].email` (lists with merge tags; `to` can be a field ID); the sender in `fromName`; free text in `name`, `subject`, and `message` (`notification.php:590-616,994-1012`).
- `notification`: `to`, `from`, `fromName`, `replyTo`, `bcc`, `subject`, `message`, and `routing[].email`. `autoResponder`: `toField` (a field ID), `from`, `fromName`, `replyTo`, `bcc`, `subject`, and `message`.
- `confirmations.<ID>` and `confirmation`: free text in `message`, `url`, and `queryString`.
- A notification and a confirmation hold their condition twice (found in the review of Q-022): in `conditionalLogic.rules[].value`, and in `notification_conditional_logic_object` or `confirmation_conditional_logic_object`, which stays when the condition is switched off. The save copies every posted value of the settings screen into them, so an add-on can add any key (`notification.php:568,588,611`; `form_settings.php:1784-1797`; `includes/class-confirmation.php:552,568`).
- The columns win over the copies (`forms_model.php:1005-1007,1049-1076`). The older keys are read only for the upgrade, when the column is empty (`forms_model.php:7144-7159,7232-7262`).
- Version 1.6.12 stored `display_meta` as PHP-serialized data (`forms_model.php:536` of the tag 1.6.12), and version 1.8 stored it as JSON (`forms_model.php:820` of the tag 1.8). Version 3.2.3.1 still reads both (`forms_model.php:1005-1015`), so a form that nobody saved since then can hold serialized data.
- `gf_form_revisions.display_meta` holds the same JSON, for forms with a consent field (`forms_model.php:2174-2248`).

## Sources

- https://github.com/pronamic/gravityforms, commit f259a15 (2026-11-18): Gravity Forms 3.2.3.1; its tags 1.6.12, 1.7.8, 1.8, 1.9, and 2.4.20 for the older behavior.
- https://github.com/codewurker/gravityformsstripe, commit 05f64b7 (2024-06-18): the Stripe add-on 5.7.0.
- https://github.com/labboy0276/gravityformsstripe (2025-03-30): the Stripe add-on 5.9.0 writes the same rows.
- https://github.com/codewurker/gravityformscoupons (2024-04-22): the Coupons add-on.
- https://docs.gravityforms.com/stripe-change-log/ (2026-12-17): the Stripe add-on is now at 7.0.2, which nobody read.

Confidence: high for Gravity Forms itself; medium for the Stripe rows, as the add-on that was read is two major versions old.
