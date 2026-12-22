---
id: R-015
title: form choice corrections
date: 2026-12-21
---

## Summary

This file replaces three findings of [R-014](R-014-form-choice-values.md) and adds four that it does not hold. The review of Q-008 found them on 2026-12-21, in the same sources: Gravity Forms 3.2.3.1 (GPL mirror `pronamic/gravityforms`, commit f259a15), Contact Form 7 6.2.6, Flamingo 2.7.0, and WordPress core (master). The other findings of R-014 stay true.

Replaced:

- R-014, Gravity Forms, "`display_meta` holds the kses form": true for the text of a choice only. The value of a choice keeps a raw `&`.
- R-014, Contact Form 7, "The posted value is an array for radio too": it is an array for `select` too.
- R-014, Contact Form 7, "exactly as the tag writes it": not for a no-break space, a zero-width space, or a backslash.

New: Gravity Forms copies the product values of an entry into other rows of the entry; the suffix, and at times the prefix, of a name field are typed text; an entry of a field with no `inputType`; a Contact Form 7 tag name with a dot.

## Findings

### Gravity Forms 3.2.3.1

- A choice's text is saved through `wp_kses`, which writes `&` as `&amp;`. A choice's value is saved with its scripts removed but nothing encoded (`includes/fields/class-gf-field.php:3604-3612`, called from `includes/save-form/class-gf-form-crud-handler.php:293`). A checkbox and a radio entry value is stored through `wp_kses` (`class-gf-field-checkbox.php:1354`, `class-gf-field-radio.php:724`). So with the text "Snack" and the value "Tea & Cake", `display_meta` holds `Tea & Cake` and the entry holds `Tea &amp; Cake`.
- `GFCommon::get_product_fields` (`common.php:4434-4613`) splits the stored value of a product, option, or shipping field at the pipe, and saves the name in `products[].name`, `options[].option_name`, `options[].option_label`, and `shipping.name` of the entry meta `gform_product_info_*`. `class-gf-payment-addon.php:1589` puts the option names in the line items of a payment add-on's submission data. Not read: whether `gform_order` and `payment_element_order` hold them too.
- A name field writes its suffix (`N.8`) as a text input, and its prefix (`N.2`) too when the prefix has no choices (`class-gf-field-name.php:353,395,577`).
- The form editor always sets an `inputType` for product, option, shipping, and quantity fields (`js.php:1009,1039,1056,1097`). No code was found that adds a missing one to an imported or API-built form. A change of the `inputType` to `singleshipping` does not clear the field's `choices` in the lines that were read (`js.php:1034-1045,1514-1524`), so a list of choices does not prove that a field with another `inputType` is a choice field.

### Contact Form 7 6.2.6 with Flamingo 2.7.0

- `select` also has `selectable-values` (`modules/select.php:19`), so its posted value is an array (`includes/submission.php:383-384`), and Flamingo stores it serialized: `a:1:{i:0;s:11:"Kcnry north";}`, with more elements for `multiple`, `a:0:{}` for none. Not checked: whether an older version stored a plain string.
- The tag scanner turns each run of no-break spaces (U+00A0) and zero-width spaces (U+200B) of a tag into one space (`includes/form-tags-manager.php:593`), so the stored choice holds a plain space.
- Contact Form 7 adds slashes to the form text before it saves it (`includes/contact-form.php:1263`), so `_form` keeps a backslash. Flamingo does not (`includes/class-inbound-message.php:329`), and WordPress removes slashes on save (`wp-includes/meta.php:222`), so the choice `A\B` is stored as `AB`.
- A dot in a tag name becomes `_` (`form-tags-manager.php:532`), so by the source the tag `[tel your.phone]` is stored under `_field_your_phone`. Read, not run.
