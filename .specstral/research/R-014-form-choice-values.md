---
id: R-014
title: form choice values
date: 2026-12-21
---

## Summary

Question (Q-008; backlog rows B-067 and B-068): in which choice fields of Gravity Forms and Contact Form 7 can the stored entry value hold text that the visitor typed, or any other value that is not in the form's list of choices, and what exactly does the entry store for a real choice? Two researchers answered on 2026-12-21, from Gravity Forms 3.2.3.1 (GPL mirror `pronamic/gravityforms`, commit f259a15), Contact Form 7 6.2.6, and Flamingo 2.7.0 (the wordpress.org zips).

Answer:

- Gravity Forms: a visitor can type an answer only in the Other choice of a `radio` field, or of a `multi_choice` field in its single-choice mode, and in a product field with a price that the visitor enters. `select`, `multiselect`, `checkbox`, `option`, `shipping`, and `quantity` have no typed answer. They can still hold a value outside the form's list: an old, imported, or API-built form without state validation, a list that a filter or a plugin fills at page load, or a choice that was renamed or removed later.
- Contact Form 7: a `checkbox` or `radio` tag with `free_text` stores `<last option> <typed text>`, and the plugin then skips its check of the choices, so any value can be stored. Without `free_text`, version 6.2.6 refuses a value outside the list, for `select` too.
- The stored form of a real choice differs per type: `value|price`, comma-joined, JSON, the part after a pipe. The findings below give each one.

## Findings

### Gravity Forms 3.2.3.1

`F/` is `includes/fields/`; `base` is `F/class-gf-field.php`, and `X.php` is `F/class-gf-field-X.php`.

- The field's class comes from its `inputType` when it is set, not from its `type` (`F/class-gf-fields.php:69-97`): a `product`, `option`, `shipping`, or `quantity` field is a select, a radio, a checkbox, or no choice field by its `inputType`.
- State validation refuses a value that is not a choice (`form_display.php:2867-2871`, `class-state-handler.php:490-534`), but only with `validateState` on and dynamic population (`allowsPrepopulate`) off (`base:2973-2975`). The editor sets it on new select, multiselect, checkbox, radio, multi_choice, and image_choice fields (`js.php:748,759,785,812,833`); product fields have it by default (`base:3768-3774`). An entry from the API, an import, or an add-on is never checked. A "Select All" toggle posts nothing (`checkbox.php:1031`). A select's placeholder is stored as `""` (`select.php:96-98`).
- `multi_choice` and `image_choice` are types of their own, with the `inputType` radio (default) or checkbox (`js.php:767-769,798-800`). Only `multi_choice` as radio offers Other (`form_editor.js:3667-3674`, `radio.php:92,624`).
- `product` by `inputType`: select and radio have choices; `singleproduct`, `hiddenproduct`, and `calculation` store `N.1` name, `N.2` price, `N.3` quantity, none typed but the quantity, digits only (`js.php:1012-1016`, `singleproduct.php:60-71,275-306`); `price` is a price that the visitor types, stored raw as typed when it holds one digit (`price.php:51-57`, `currency.php:46-57`).
- `option`: select, radio, or checkbox (`js.php:1053-1062`). `shipping`: `singleshipping`, a read-only money string (`singleshipping.php:128-149`), or select or radio. `quantity`: number (digits only), select, or hidden.
- What a choice stores: its `value`, or its `text` when the value is empty and `enableChoiceValue` is off (`base:3036-3047`); radio also for the value `0` (`radio.php:330`); a checkbox always its `value` (`checkbox.php:1089`).
- Fields with prices (`enablePrice`: product, option, and shipping as select, radio, or checkbox) store `value|price`, the price a plain number with no symbol, no thousands separator, and no zeros at its end (`10`, `10.5`, `0`), `0` when it is empty (`base:3044-3046`, `checkbox.php:1091-1094`, `radio.php:332-335`, `currency.php:94-96`). Gravity Forms splits at the last pipe (`gravityforms.php:7361-7371`, `forms_model.php:5073`), so the choice's value may hold a pipe.
- A checkbox stores one row per checked input `N.k`, the value of that choice (`forms_model.php:3606-3614`). `k` skips each number that ends in 0 (`checkbox.php:1068-1078`), and in `multi_choice` and `image_choice` it comes from the choice's `key` (`checkbox.php:592-594`): compare with all choices of the field, not by position. Not read: what `k` is after an admin reorders the choices.
- A multiselect stores one row under `N`: joined by `,` with nothing escaped (`multiselect.php:403`), so a choice that holds a comma cannot be told apart by splitting; or, with `storageType` `json` (new fields, `js.php:828`), a JSON array (`:400-401`).
- Save cleaning: radio and checkbox values pass kses, so `&` is stored as `&amp;` (`radio.php:683`, `checkbox.php:1299`); select and multiselect values are stored raw (`base:3371-3373,3394-3403`). `display_meta` holds the kses form. Gravity Forms' own matcher trims both sides and decodes `wp_specialchars` in both (`forms_model.php:5055-5094`).
- A draft's `submission` JSON: `partial_entry` has the format of the entry rows (`form_display.php:239-252`, `forms_model.php:4296`). `submitted_values` holds the raw posted value, trimmed, by field ID (`forms_model.php:4275-4296`, `base:1266-1307`): a multiselect is a JSON array of its values whatever its `storageType`; a checkbox an object `{"5.1": "value", "5.2": ""}`; a single product an object of its three inputs, `N.2` a money string such as `$10.00`; the others a string; a value that failed state validation `null` (`base:1299`).

### Contact Form 7 6.2.6 with Flamingo 2.7.0

- `free_text`: only checkbox, checkbox*, and radio tags take it. The posted-data filter (`modules/checkbox.php:332-348`) adds the typed text to the last posted value: `sprintf('%s %s', last value, typed text)`, trimmed. So `Other hello`; with nothing typed `Other`, the plain choice. The script turns the text input off while another option is chosen; a direct POST can still send text, which is added to that option (`B hello`).
- Any tag of a name with `free_text` turns the check of the choices off for that name (`checkbox.php:251-253,282-284`), so any value can be stored.
- Without `free_text`, a value outside the list fails validation, for checkbox, radio (`checkbox.php:243-314`), and select (`select.php:162-222`). Flamingo stores only the statuses `spam`, `mail_sent`, and `mail_failed` (`modules/flamingo.php:24-31`), and the spam check runs after validation (`includes/submission.php:92-105`). The check came for select and checkbox in version 5.9 (a search snippet of the release notes, not read whole); not known: since when for radio. An older message can hold a value outside the list.
- What a choice stores: the tag's quoted value split at its first `|` (`includes/pipe.php:21-28`), the part after it (`includes/submission.php:386-393`), or the whole text with no pipe, the spaces at its ends trimmed, exactly as the tag writes it: entities are not decoded (`"Tom &amp; Jerry"` is stored as `Tom &amp; Jerry`). A posted value that matches no choice is stored as the browser posted it, trimmed.
- The posted value is an array for radio too (`selectable-values`, `checkbox.php:19`; `submission.php:383-384`). Flamingo stores `_field_<name>` as a PHP-serialized array, `a:1:{i:0;s:11:"Other hello";}`, `a:0:{}` for none (`flamingo/includes/class-inbound-message.php:327-329`). `update_metadata` removes backslashes before it serializes the value (WordPress core `meta.php`, master).
- Other sources of choices: the `data:` option (`includes/form-tag.php:516-520`), which only a filter answers; in the plugin itself only `data:` lists of the separate Listo plugin (`modules/listo.php:10-39`). These values are in no dump. `default:` only checks an existing choice. The filters `wpcf7_form_tag` and `wpcf7_posted_data` can change any value.
- Two tags of one name in one form: their pipes are merged (`pipe.php:126-144`).
