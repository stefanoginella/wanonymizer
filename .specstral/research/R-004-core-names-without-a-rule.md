---
id: R-004
title: core names without a rule
date: 2027-01-01
---

## Summary

Question: which names can WordPress 7.2 core write on a single site that the core pack of the old project (`../wanonymizer-old/packs/core.yaml`, made for 7.1.5) does not name, and what happens in WordPress when the secrets and private records are empty or missing?

Answer: about 20 names are missing. Three of them are secrets (the keys of AI services and the Akismet key), and five are old messenger names of a user. No table has a new column. WordPress treats an empty key, salt, or password as not set, and it works without the rows of sessions, application passwords, pending changes, recovery keys, FTP data, transients, and personal data exports.

One research agent read the PHP code of 7.2.0 and 7.1.5 on 2027-01-01. It ran nothing. Confidence: medium, because a name that the code builds from variables can be missed.

## Missing names

"New" means that 7.1.5 does not have the name. Files are in the WordPress release.

| Table | Name | Form | Personal data or secret | File |
|---|---|---|---|---|
| options | `connectors_ai_{id}_api_key` (anthropic, google, openai) | plain | secret | `wp-includes/connectors.php` |
| options | `wordpress_api_key`, the Akismet key: core registers it too | plain | secret | `wp-includes/connectors.php` |
| options | `using_application_passwords` | plain | no | `class-wp-application-passwords.php` |
| options | `wp_random_base` (new) | plain | no | `wp-admin/includes/schema.php` |
| options | `deferred_translation_updates` (new) | serialized | no | `wp-includes/update.php` |
| options | `auto_core_update_failed` | serialized | error data, can hold server paths | `class-wp-automatic-updater.php` |
| options | `plugins_delete_result_{user_id}` | plain, or a serialized error | can hold server paths | `wp-admin/plugins.php` |
| options | `{session_id}_paused_extensions` | serialized | PHP errors with paths | `class-wp-paused-extensions-storage.php` |
| options | `theme_switch_menu_locations`, `_split_terms` | serialized | no | `theme.php`, `taxonomy.php` |
| options | `update_comment_type.lock`, `term_split.lock` | plain | no | `comment.php`, `taxonomy.php` |
| usermeta | `{prefix}meta_box_reordering` (new) | plain | no | `wp-admin/includes/ajax-actions.php` |
| usermeta | `icq`, `aim`, `msn`, `yim`, and `jabber` on old sites | plain | messenger names of a person | `wp-admin/includes/upgrade.php` |
| postmeta | `_wp_attachment_edit_root_id` (new) | plain | no | `class-wp-rest-attachments-controller.php` |
| postmeta | `image_meta.alt` inside `_wp_attachment_metadata` | text | a free text | `wp-admin/includes/image.php` |
| commentmeta | `_wp_trash_meta_children` (new) | serialized | no | `wp-includes/comment.php` |

- termmeta: core writes no key.
- Comment types that the old pack does not name: `trackback` and `reaction` (new). Both can hold a name, email, web address, and IP address. A `reaction` stores the code of an emoji in `comment_content`, so a rule that replaces that text breaks it.

## Empty or missing values

- Keys, salts, and `secret_key`: WordPress makes a new one when the value is empty (`wp_salt()` in `pluggable.php`).
- Keys of AI services: an empty text means "not connected".
- `mailserver_pass`: an empty text and a missing row both mean "no password".
- These rows can be missing: `recovery_keys`, `adminhash`, `ftp_credentials`, `auto_core_update_notified`, `session_tokens`, `_application_passwords`, `_new_email`, `community-events-location`, all transients, and `_export_data_raw`.
- A `user_request` post with an empty password and text: its confirmation link no longer works, and an administrator can send the request again. Core empties the password itself when a request expires.
- The image texts in `_wp_attachment_metadata`: core copies title, caption, and alternative text into the post at the upload. Later only the REST API and XML-RPC return them. Not checked: if the block editor shows them.

## Sources

- https://wordpress.org/wordpress-7.2.tar.gz (2026-12-08)
- https://wordpress.org/wordpress-7.1.5.tar.gz (2026-11-18)
- https://api.wordpress.org/core/version-check/1.7/ (read 2027-01-01): 7.2 is the newest version.
