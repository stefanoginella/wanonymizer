---
id: R-009
title: woocommerce tax shipping matching
date: 2026-12-09
---

## Summary

Question: how does WooCommerce match an address to tax rates and a shipping zone (postcode, city, state, country), when does it recalculate a stored order, what makes a postcode valid for a country, and which permissively licensed source gives postcode formats for all countries?

Answer, by one researcher agent on 2026-12-09, from the source of WooCommerce 11.3.1 (tag commit `89153b67a27a0bcbf983d4ffd020a86f90e493ec`, released 2026-11-19): a rate or zone matches on the country, the state, and the normalized postcode (upper case, spaces and hyphens removed) against stored exact values, `PREFIX*` wildcards, and `a...b` ranges; tax rates can also name cities (exact, upper case); shipping zones never use cities. A stored order is never recalculated on import or load, only on an explicit admin "Recalculate", a REST create or address update, or checkout. WooCommerce validates a postcode only at checkout, against 33 country formats; every other country passes. Google's libaddressinput data (code Apache-2.0, data CC BY 4.0, attribution required) gives a `zip` regex and `zipex` examples for 181 of 252 countries; 71 have no postcode. Confidence: high for the matching, recalculation, and validation (read at the tag); medium for the no-postcode locale list and the data licence (README only).

## Findings

### Tax rates

- Tables (`includes/class-wc-install.php:1958-1983`): `woocommerce_tax_rates` (`tax_rate_id`, `tax_rate_country` varchar(2), `tax_rate_state` varchar(200), `tax_rate`, `tax_rate_name`, `tax_rate_priority`, `tax_rate_compound`, `tax_rate_shipping`, `tax_rate_order`, `tax_rate_class`) and `woocommerce_tax_rate_locations` (`location_id`, `location_code` varchar(200), `tax_rate_id`, `location_type` varchar(40): `postcode` or `city`).
- A rate with no location rows matches any postcode and city. Country or state '' means any; a `*` input is stored as ''.
- Storage (`class-wc-tax.php`): cities `strtoupper(trim)` (:997-1000, :1216-1224); postcodes `strtoupper(trim)` with the Unicode ellipsis turned into `...` (:1195-1206); a `*` entry is dropped. The admin tax screen first runs `wc_normalize_postcode` (spaces and hyphens removed, upper case; `includes/class-wc-ajax.php:3887-3893`), so admin-entered rules are usually stored without spaces; other writers may store formatted values.
- Matching (`find_rates`, `get_matched_tax_rates`, `class-wc-tax.php:238-460`):
  - The address postcode is `wc_normalize_postcode(wc_clean(x))`: upper case, all whitespace and `-` removed (`includes/wc-formatting-functions.php:1079-1081`).
  - SQL: `tax_rate_country IN (COUNTRY,'')`, `tax_rate_state IN (STATE,'')`, `tax_rate_class` = the class.
  - Candidate postcode strings (`includes/wc-core-functions.php:1586-1612`): the normalized and the formatted postcode, the formatted one + `*`, and every prefix of the formatted postcode (1..n trailing chars dropped) + `*`. A US, PR, or MN ZIP+4 also adds its 5-digit ZIP (`@since 11.4.0` code already in the tag; older shops lack it). Stored values compare by exact string equality (the collation decides case).
  - Ranges `a...b` (`wc-core-functions.php:1620-1665`): both ends numeric: min <= postcode <= max numerically; else each letter becomes 2 digits (A=01 … Z=26, `wc-formatting-functions.php:1302-1320`), the bounds are padded, and compared. A ZIP+4 compares by its first 5 digits.
  - City: `strtoupper` of the address city, exact equality with the stored city; no trim on the address side.
  - Locations (:395-418): no location rows: match; postcode rows: match only if the postcode matches, and if it also has city rows, the city must match too; city rows only: match only if the city matches.
  - Priority (:305-345, :430-455): sorted by priority ascending, then a specific country before '', a specific state before '', more postcode rows, more city rows, lower id; one rate per priority; different priorities stack. `compound` and `shipping` are flags.
- Which address (`src/Enums/TaxBasedOn.php:19-33`, option `woocommerce_tax_based_on`: `shipping`, `billing`, `base`): cart and customer (`includes/class-wc-customer.php:194-230`) take the store base options or the customer's billing or shipping fields, local pickup forces base; an order (`includes/abstracts/abstract-wc-order.php:2379-2428`) takes shipping (billing when the shipping country is empty), billing, or base, and base when the country is empty or for local pickup. Shipping lines use the same location and the class of `woocommerce_shipping_tax_class` (:2485-2521).

### Shipping zones

- Tables (`class-wc-install.php:1984-2008`): `woocommerce_shipping_zones` (`zone_id`, `zone_name`, `zone_order`), `woocommerce_shipping_zone_locations` (`location_id`, `zone_id`, `location_code`, `location_type`: `postcode`, `state`, `country`, `continent`; codes `US`, `US:CA`, `EU`, a postcode string; `includes/class-wc-shipping-zone.php:354`), `woocommerce_shipping_zone_methods` (`zone_id`, `instance_id`, `method_id`, `method_order`, `is_enabled`).
- Postcode storage (`class-wc-shipping-zone.php:365-366`): `strtoupper(trim)`, the ellipsis turned into `...`, not normalized; the same wildcard and range matcher as tax.
- Matching (`includes/data-stores/class-wc-shipping-zone-data-store.php:305-350`): a zone matches when a non-postcode location equals the country, `COUNTRY:STATE`, or the country's continent, or when it has no non-postcode location; a zone with postcode rows also needs one of them to match. `ORDER BY zone_order, zone_id LIMIT 1`: the first match wins; none: zone 0, "Rest of the world". Cities play no part.

### Recalculation and customer addresses

- Nothing recalculates a stored order on import or load. `calculate_taxes` and `calculate_totals` run on the admin "Recalculate" (`src/Internal/Orders/TaxesController.php:34-51`, from `class-wc-ajax.php:1776`), which takes the address posted from the screen; on adding a fee, shipping line, or coupon (`class-wc-ajax.php:1433, 1593, 1690`); on a REST order create (`class-wc-rest-orders-controller.php:276-287`) or an update with billing, shipping, or line items; and at checkout. The admin order save does not calculate or validate postcodes (`class-wc-meta-box-order-data.php`).
- Customer addresses: checkout prefill reads the user meta `billing_*` and `shipping_*` of a logged-in user, else the session customer (`class-wc-checkout.php:1639-1674`); the admin "Load billing/shipping address" returns them (`class-wc-ajax.php:1205-1235`); cart tax uses `WC_Customer::get_taxable_address`. `wc_customer_lookup` (country, postcode, city, state from the billing address) is analytics only.

### Postcode validity

- `WC_Validation::is_postcode` (`includes/class-wc-validation.php:74-83`): false with any char other than letters, digits, whitespace, or `-`; then `src/Internal/Utilities/PostcodeValidation.php:54-76` checks `i18n/postcode-validation-rules.json` (generated from npm `postcode-validator` 3.9.2; part of GPL WooCommerce, not to be copied): a whole-string match after the rule's normalization; a country with no rule is valid; the `woocommerce_validate_postcode` filter can override.
- The 33 countries, in words: AT, BE, CH, HU, NO: 4 digits. EE, ES, FI, FR, IT: 5 digits. DE: 5 digits, first two 01-99. BA: 5 digits starting 7 or 8. NI: 5 digits, first 1-9. SI: 4 digits, first 1-9. BR: 5 digits, optional hyphen, 3 digits. PL: 2 digits, hyphen, 3 digits. PT: 4 digits, hyphen, 3 digits. JP: 3 digits, optional hyphen, 4 digits. CZ, SK: 3 digits, optional space, 2 digits, optional `CZ-`/`SK-` prefix; SE the same with `SE-`. DK: optional `DK`, 4 digits (1000-2999, 3000-3899, 4000-9999). LV: optional `LV`, 4 digits, first 1-9. LI: 948x or 949x. IN: 6 digits, first 1-9, optional space after the third. KH: 6 digits. NL: 4 digits (first 1-9), optional space, 2 letters (not SA, SD, SS). IE: Eircode, a routing key (a letter of `ACDEFHKNPRTVWXY` and 2 digits, or `D6W`) and 4 chars of digits and those letters, spaces and hyphens ignored. CA: letter digit letter, optional space, digit letter digit, with restricted letters. GB: the UK outward and inward forms, `GIR 0AA`, BFPO; spaces ignored, any case. US, PR, MN: 5 digits, optionally `-` and 4 digits. Every other country (AU, ZA, …) is not validated.
- Where it applies: classic checkout formats, then validates, and an invalid postcode blocks the order (`class-wc-checkout.php:975-992`; empty skipped); Store API / blocks return `invalid_postcode` (`src/StoreApi/Schemas/V1/AbstractAddressSchema.php:139-140, 249-252`). Not on admin order save or the REST and order setters.
- No-postcode locales (`class-wc-countries.php` `get_country_locale`, default required at :992-998): `required=false` and hidden: AE, AO, BO, BS, BW, BZ, CW, MZ, NG, QA, SR, UG, ST, WS, ZW; hidden only when the store base is Chile: CL; optional but shown: BD, BH, CO, GH, GT, HK, JM, KN, NP, VN; required: IE, RS. Some other `required=false` blocks could not be tied to the postcode field.
- `wc_format_postcode` (`wc-formatting-functions.php:1022-1076`) normalizes, then: SE space before the last 2; CA, GB space before the last 3; IE space after the 3rd; BR, PL `-` before the last 3; JP `-` after the 3rd; PT `-` after the 4th; US, PR, MN `-` after the 5th; NL space after the 4th; LV `LV-` prefix; CZ, SK `CC-` prefix and a space before the last 2; DK `DK-` prefix; others only normalized.

### A permissive source of formats

- Google libaddressinput / chromium-i18n address data (https://github.com/google/libaddressinput, README "License": "Source code licensed under the Apache 2.0. Data licensed under the CC-BY 4.0"; repo pushed 2026-05-15). https://chromium-i18n.appspot.com/ssl-address/data lists 252 country codes; each redirects to `https://www.gstatic.com/chrome/autofill/libaddressinput/chromium-i18n/ssl-address/data/<CC>`. All fetched on 2026-12-09: 181 have a `zip` regex and `zipex` examples; 71 have none: AE, AG, AO, AQ, AW, BF, BI, BJ, BO, BQ, BS, BV, BW, BZ, CD, CF, CG, CI, CK, CM, CW, DJ, DM, ER, FJ, GA, GD, GH, GM, GQ, GY, HK, JM, KI, KM, KN, KP, LC, LY, ML, MO, MR, MS, MW, MY, NR, NU, PA, PS, QA, RW, SB, SC, SL, SR, SS, ST, SX, SY, TD, TF, TG, TK, TL, TO, TV, UG, VU, WS, YE, ZW. Also `sub_zips`/`sub_zipexs` (per-state prefixes, for example US), `posturl`, `zip_name_type`. An older snapshot is in the repo at `testdata/countryinfo.txt` (about 1.7 MB).
- npm `postcode-validator` (MIT, 3.13.3, modified 2026-12-05; https://github.com/melwynfurtado/postcode-validator): the origin of WooCommerce's rules file.
- CLDR (unicode-org/cldr main) has no postal-code data.

## Notes

- For I-001 D-16: matching is on the normalized postcode, so spaces and hyphens do not matter; a rate without city rows ignores the city; a replacement postcode must match the same set of tax postcode rows and shipping-zone postcode rows as the original, wildcards and ranges included.
- Open: the default of `woocommerce_tax_based_on` (believed `shipping`, not confirmed at a line); how the tax-rate CSV importer stores postcodes; whether a site's MySQL collation makes the stored-versus-address comparison case-insensitive.
