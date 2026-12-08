---
id: R-007
title: stored IP acceptance
date: 2026-12-08
---

## Summary

Question: does WordPress, WooCommerce, or a common plugin reject, drop, rewrite, or fail on an IP address read back from the database when it is in `240.0.0.0/4` (or `198.18.0.0/15`), the pools of I-001 D-13?

Answer, by one researcher agent on 2026-12-08, from the source code: no such code path in WordPress core (trunk 7.3-alpha, commit ece4008), WooCommerce (trunk 8b94191, stable 11.3.1), Akismet 5.7.2, Wordfence, WP Statistics 14.17.2, Jetpack 16.4, Contact Form 7, Flamingo, or WPForms Lite 2.0.5.3. Every range check found (`FILTER_FLAG_NO_RES_RANGE`, `NO_PRIV_RANGE`) applies to the current request's IP. Gravity Forms and WPForms Pro are closed source: not checked. PHP's `FILTER_FLAG_NO_RES_RANGE` rejects all of `240.0.0.0/4` in every 8.x branch (run on PHP 8.6.0: `240.1.2.3` fails), so a plugin that checked a stored value would refuse it; `198.18.0.0/15` passes it and `NO_PRIV_RANGE`, and only `FILTER_FLAG_GLOBAL_RANGE` (8.2+) rejects it. Confidence high for the code read, medium overall (no live import).

## Findings

- WordPress core: `rest_is_ip_address` is a regex plus `Ipv6::check_ipv6` (`wp-includes/rest-api.php:1636-1644`); the schema `format: ip` is checked on request input only (`rest-api.php:2467-2472`); the comment `author_ip` field returns the raw column (`class-wp-rest-comments-controller.php:1574`). `WP_Http::is_ip_address` is a regex (`class-wp-http.php:1153-1163`), used in comment notification mails before `gethostbyaddr`. `wp_privacy_anonymize_ip` zeroes the last octet as a string (`functions.php:8587-8650`). The comments list prints the IP unfiltered (`class-wp-comments-list-table.php:1079`). Column `comment_author_IP varchar(100)`.
- WooCommerce: `customer_ip_address` is a readonly string with no `format: ip` in the REST v2/v3 schema (`class-wc-rest-orders-v2-controller.php:1430-1435`) and the V4 schema (`OrderSchema.php:262-267`); the order edit screen prints it through `esc_html` (`class-wc-meta-box-order-data.php:361-368`); HPOS `ip_address varchar(100)`, download log `user_ip_address varchar(100)`. `WC_Geolocation::geolocate_ip` is never called with a stored order IP. The only range check is Store API rate limiting on the current request (`src/StoreApi/Authentication.php:482-490`). `OrderReviews/SubmissionHandler.php:225` copies the stored order IP into a review comment unchecked.
- WP Statistics: `IP::isIP` with both flags runs on the current request only (`class-wp-statistics-ip.php:469`, called at `:116`); stored visitors without a location go through `GeolocationService::getGeolocation`, plain `FILTER_VALIDATE_IP` plus a private-subnet list without either pool; a failed MaxMind lookup returns the default location. Column `ip varchar(60)`.
- Wordfence: range checks on current-request parsing only (`lib/wfUtils.php:1237-1238` and others); IPs stored as `binary(16)`, which a text replacement does not reach. Jetpack, CF7, WPForms Lite: current request only. Akismet sends the stored `comment_author_IP` to its API unchecked. Flamingo has no IP check; CF7 stores `remote_ip` inside a serialized `meta` array.

## Import check

What the ddev import check of an imported `240.x` address exercises: the Comments list (`edit-comments.php`, detail mode, search by the IP) and a comment edit screen; REST `GET /wp/v2/comments?context=edit`; the WooCommerce order edit screen and Orders list, REST `GET /wc/v3/orders/<id>`, with HPOS; the customer download log, when the table is in the dump; Tools > Export and Erase Personal Data for an email with a comment and an order.

## Open

- Gravity Forms (`gf_entry` IP column) and WPForms Pro entries: closed source.
- Third-party code on filters such as `get_comment_author_IP`.
