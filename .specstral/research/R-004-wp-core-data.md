---
id: R-004
title: wp core data
date: 2026-11-30
---

## Summary

Question: in WordPress core (7.1.5, released 2026-11-18, the current release by api.wordpress.org on 2026-11-30), which tables, columns, option names, and meta keys hold personal data or secrets, which values are PHP-serialized or JSON, how the serialize format and the tools that fix its lengths behave, and how prior-art anonymizers handle login, the domain, and free text. Read by research agents from the 7.1.5 tag of wordpress-develop, the 7.1.5 zip, php-src, and each tool's source, on 2026-11-30.

Answer: secrets sit in plain options (the nine salts and keys, `recovery_mode_auth_*`, `mailserver_pass`), in usermeta (`session_tokens`, `_application_passwords`, `_new_email`), in `signups.activation_key`, `posts.post_password`, and the serialized `adminhash`, `network_admin_hash`, `recovery_keys`. Personal data sits in the users, comments, and signups columns, in a few plain options and meta keys, and inside serialized values (`session_tokens` ip and ua, `community-events-location`, `site_admins` logins, `_wp_attachment_metadata` image_meta, `auto_core_update_notified`). `user_request` posts hold a requester's email in `post_title`. Core writes about 100 options at install, more at runtime, and many dynamic names (`widget_*`, `theme_mods_*`, transients, screen options), so a list of exact names is not enough: the pack needs name patterns. Every prior-art tool keeps the site domain; most keep post content; their login answers differ. PHP `s:` lengths count bytes; WordPress double-serializes a string that already looks serialized.

## Options (`{prefix}options`, and `sitemeta` on multisite)

- Secrets, plain: `auth_key`, `auth_salt`, `secure_auth_key`, `secure_auth_salt`, `logged_in_key`, `logged_in_salt`, `nonce_key`, `nonce_salt`, `secret_key` (written by `wp_salt()` only when the wp-config constant is missing or a duplicate; core regenerates them when missing), `recovery_mode_auth_key`, `recovery_mode_auth_salt` (regenerated when missing), `mailserver_pass` (default '').
- Secrets, serialized: `recovery_keys` (token => [hashed_key, created_at]), `adminhash` ([hash, newemail]: also an email; deleted once the change is confirmed), `ftp_credentials` (hostname, username, connection_type; no password).
- Personal data, plain: `admin_email`, `new_admin_email`, `mailserver_login` (default login@example.com), `moderation_keys` and `disallowed_keys` (newline lists of words, IPs, emails). Serialized: `auto_core_update_notified` ([type, email, version, timestamp]).
- Site data, not personal by itself: `blogname`, `blogdescription`, `siteurl`, `home`, `mailserver_url`.
- Transients: `_transient_<name>`, `_transient_timeout_<name>`, `_site_transient_<name>`, `_site_transient_timeout_<name>` (the `_site_` forms live in options on single site, in sitemeta on multisite). Core refetches or recomputes all of them on a miss; none is needed for an import. Some hold personal data (`community-events-<md5>` has a location; `feed_*` and `dash_v2_*` hold fetched content). A value row without its timeout row never expires, so they go as a pair. Match `_transient_timeout_` before `_transient_`.
- Serialized options that can carry personal data or free text: `widget_text`, `widget_custom_html`, `widget_block` (block markup in `content`), `widget_rss`, `widget_media_*`, any `widget_<id_base>`; `cron` ([timestamp][hook][md5(args)] => [schedule, args, interval]; plugins can put emails in args; core re-adds its hooks on init); `recently_edited` (file paths). Needed and not personal: `{prefix}user_roles` (not rebuilt on load), `theme_mods_<stylesheet>`, `sidebars_widgets`, `active_plugins`, `sticky_posts`, `nav_menu_options`, `dashboard_widget_options`, `uninstall_plugins`, `https_detection_errors`, `auto_plugin_theme_update_emails`.
- `populate_options` writes 101 names on single site (100 on multisite): `src/wp-admin/includes/schema.php`, function at line 362, `$defaults` about lines 411-566, all values plain. Install and runtime also write `fresh_site`, `WPLANG`, `db_upgraded`, `widget_block`, `sidebars_widgets`, `user_roles`, `cron`, `theme_mods_*`, `current_theme`, `wp_calendar_block_has_published_posts`, `core_updater.lock`, `auto_updater.lock`, `can_compress_scripts`, `finished_updating_comment_type`, `theme_switched`, and others: a pack built only from `populate_options` would remove them.

Sources: github.com/WordPress/wordpress-develop/blob/7.1.5/src/wp-admin/includes/schema.php (tag 2026-11-18); downloads.wordpress.org/release/wordpress-7.1.5.zip (2026-11-18): pluggable.php, option.php, class-wp-recovery-mode-*.php, wp-admin/includes/misc.php, class-wp-automatic-updater.php, cron.php, class-wp-widget.php. Confidence: high for the named keys; medium for completeness of the transient and serialized lists (dynamic names).

## Usermeta

- Personal, plain: `first_name`, `last_name`, `nickname`, `description`, `wporg_favorites` (a wordpress.org username), `locale` (weak).
- Personal or secret, serialized: `session_tokens` (keyed by token hash, each {expiration, ip, ua, login}); `_application_passwords` (list of {uuid, app_id, name, password hash, created, last_used, last_ip}); `community-events-location` ({description (city), latitude, longitude, country, ip}); `_new_email` ({hash, newemail}).
- Not personal, plain: `{prefix}user_level`, `rich_editing`, `syntax_highlighting`, `infinite_scrolling`, `comment_shortcuts`, `admin_color`, `use_ssl`, `show_admin_bar_front`, `default_password_nag`, `show_welcome_panel`, `enable_custom_fields`, `dismissed_wp_pointers`, `{prefix}dashboard_quick_press_last_post_id`, `{prefix}media_library_mode`, `{prefix}user-settings`, `{prefix}user-settings-time`, `nav_menu_recently_edited`, `primary_blog`, `source_domain` (multisite, a domain), `screen_layout_<screen>`, and the screen-option counts `edit_<posttype>_per_page`, `<taxonomy>_per_page`, `users_per_page`, `edit_comments_per_page`, `upload_per_page`, `plugins_per_page`, `*_network_per_page`, `export_personal_data_requests_per_page`, `remove_personal_data_requests_per_page`.
- Not personal, serialized: `{prefix}capabilities`, `{prefix}persisted_preferences`, `closedpostboxes_<screen>`, `metaboxhidden_<screen>`, `manage<screen>columnshidden`, `meta-box-order_<screen>`.
- No JSON usermeta in core. The old contact methods (aim, yim, jabber) are no longer written since 6.9. Core's exporter reads `nickname`, `first_name`, `last_name`, `description`, `community-events-location`, `session_tokens`.

## Posts, postmeta, commentmeta, termmeta

- Core registers 16 post types: post, page, attachment, revision, nav_menu_item, custom_css, customize_changeset, oembed_cache, user_request, wp_block, wp_template, wp_template_part, wp_global_styles, wp_navigation, wp_font_family, wp_font_face.
- `user_request` (privacy requests): `post_title` = the requester's email; `post_name` = the action; `post_content` = JSON of request data (`[]` for admin-made requests); `post_password` = a hash of the confirmation key (secret); `post_author` = the user ID when the email matches a user; meta `_export_data_raw`, `_export_data_grouped` (serialized full personal-data export), `_export_file_name`, `_export_file_path`, `_export_file_url`, `_wp_user_request_confirmed_timestamp`, `_wp_user_request_completed_timestamp`, `_wp_user_notified`, `_wp_admin_notified`.
- Columns: `post_password` is a plain-text post password (secret) on any type; `guid` is a URL (the domain; the upload path for attachments); `post_author` a user ID; `post_content_filtered` can hold personal data.
- `customize_changeset`: `post_content` is pretty-printed JSON {setting_id: {value, type, user_id, date_modified_gmt}}. `oembed_cache`: `post_content` remote embed HTML or `{{unknown}}`, a regenerable cache. `wp_global_styles`, `wp_font_family`, `wp_font_face`: JSON content.
- Postmeta, personal: `_wp_attachment_metadata` (serialized; `image_meta` {credit, copyright, caption, title, keywords, camera, …}; audio and video ID3 fields such as artist); the `_export_*` keys above; `_wp_attached_file` and `_wp_attachment_image_alt` (file names and alt text, free text); `footnotes` (JSON, free text); `_oembed_<md5>` (weak).
- Postmeta, not personal: `_edit_lock`, `_edit_last`, `_wp_old_slug`, `_wp_old_date`, `_wp_desired_post_slug`, `_wp_trash_meta_status`, `_wp_trash_meta_time`, `_wp_trash_meta_comments_status` (serialized), `_wp_page_template`, `_thumbnail_id`, `_encloseme`, `_pingme`, `_trackbackme`, `_oembed_time_<md5>`, `_menu_item_*` (`_menu_item_classes` serialized), `_wp_attachment_backup_sizes` (serialized), `_wp_attachment_is_custom_header`, `_wp_attachment_is_custom_background`, `_wp_attachment_custom_header_last_used_<stylesheet>`, `_wp_attachment_context`, `_wp_sideloaded_file`, `_wp_font_face_file`, `_cover_hash`, `_source_url`, `_customize_changeset_uuid`, `_customize_draft_post_name`, `_customize_restore_dismissed`, `_starter_content_theme`, `_wp_suggested_privacy_policy_content` (serialized), `_wp_ignored_hooked_blocks` (JSON), `wp_pattern_sync_status`, `origin`, `is_wp_suggestion`, `enclosure` (`url\nlength\ntype`), and the post-format keys `_format_*` (free text).
- Commentmeta: `_wp_trash_meta_status`, `_wp_trash_meta_time`, `_wp_note_status` (6.9). Termmeta: core writes no key.
- Core lets users and plugins write any postmeta and usermeta (custom fields box, REST, XML-RPC): removing unknown keys loses those rows.

## Comments

- Personal: `comment_author`, `comment_author_email`, `comment_author_url`, `comment_author_IP`, `comment_agent`, `comment_content`; `comment_date` is exported, not erased; `user_id` links to a user.
- Core's eraser blanks `comment_agent`, `comment_author_email`, `comment_author_url`, sets `user_id` to 0, sets `comment_author` to the anonymous label, anonymizes the IP, and leaves `comment_content`.

Sources for the usermeta, posts, and comments sections: github.com/WordPress/wordpress-develop/tree/7.1.5 (commit 984163c, 2026-11-18): user.php, class-wp-user-meta-session-tokens.php, class-wp-application-passwords.php, comment.php, class-wp-embed.php, post.php, wp-admin/includes/image.php, misc.php, privacy-tools.php, nav-menu.php. Confidence: high for named keys; medium for completeness (dynamic screen-option and meta-box names).

## Multisite tables

- `blogs` (blog_id, site_id, domain, path, registered, last_updated, public, archived, mature, spam, deleted, lang_id): no personal data; domain and path are the site's host and path.
- `blogmeta`: core writes no default row; values are whatever a caller stores.
- `site` (id, domain, path): no personal data.
- `sitemeta`: `populate_network_meta` writes 22 keys (schema.php line 1230). Personal, plain: `admin_email`, `new_admin_email`, `first_comment_email`; site data: `site_name`, `siteurl` (a full URL), `first_comment_author`, `first_comment_url`, `welcome_email`; serialized: `site_admins` (array of logins: must match the replaced `user_login` values), `allowedthemes`, `illegal_names`, `active_sitewide_plugins`; secret and email: `network_admin_hash` ([hash, newemail]). Also `admin_user_id`, `registration`, `upload_filetypes`, `blog_upload_space`, `fileupload_maxk`, `wpmu_upgrade_site`, `first_post`, `first_page`, `first_comment`, `add_new_users`, `upload_space_check_disabled`, `subdomain_install`, `ms_files_rewriting`, `user_count`, `blog_count`, `initial_db_version`, `WPLANG`, `registrationnotification`, `menu_items`, `welcome_user_email`, `limited_email_domains`, `banned_email_domains`, and the site transients.
- `signups` (signup_id, domain, path, title, user_login, user_email, registered, activated, active, activation_key, meta): `user_login`, `user_email` personal; `activation_key` a secret (16 hex chars); `meta` serialized (lang_id, public, WPLANG for a site signup; `a:0:{}` for a user signup; plugins add fields).
- `registration_log` (ID, email, IP varchar(30), blog_id, date_registered): email and IP personal.
- Per-site options (`wp_N_options`) also hold `siteurl`, `home`, `admin_email`, `new_admin_email`, `adminhash`, `delete_blog_hash`.

Sources: wordpress-develop 7.1.5 schema.php (`$ms_global_tables`, `populate_network_meta`), ms-functions.php, wp-signup.php, wp-admin/network/settings.php, capabilities.php. Confidence: high.

## PHP serialize and JSON

- Tokens (php-src master `var_unserializer.re`; PHP 8.6.0, 2026-11-19): `N;`, `b:`, `i:`, `d:` (with NAN, INF), `s:len:"…";`, `S:len:"…";` (escaped `\xx`, len counts decoded bytes; deprecated since 8.4), `a:n:{…}`, `O:len:"Class":n:{…}`, `C:len:"Class":datalen:{raw}`, `E:len:"Class:Case";`, `r:n;`, `R:n;` (1-based slots counting every value in order). `s:` reads exactly len raw bytes with no escapes; `"`, `;`, and newlines inside are legal. Since 8.3, trailing data gives a warning.
- WordPress `is_serialized()` trims whitespace, needs `:` at index 1 and a last char `;` or `}`, accepts top-level `N; s a O E b i d`, not `C S r R`. `maybe_unserialize()` is `@unserialize(trim($data))`. `maybe_serialize()` serializes a string that already looks serialized again (ticket 12930), so `s:N:"a:1:{…}";` is stored, and a change inside changes both lengths.
- Inside a SQL dump the SQL escapes are a third layer: `\'` and `\\` count as one byte each in an `s:` length.
- Tools: WP-CLI `search-replace` unserializes with `allowed_classes => ['stdClass']`, recurses, and re-serializes; on any failure (an invalid length, an incomplete class, SimpleXML) it leaves the value unchanged; it also replaces the JSON-escaped form (`\/`). interconnect/it Search-Replace-DB does the same; its unused regex length fixer counts characters, a documented source of broken lengths (Trac #39811). Automattic go-search-replace replaces in dump bytes and repairs `s:` lengths only (not `O:` or `C:`). Go libraries (elliotchance/phpserialize) do not document `S:`, `r:`, `R:`, `E:`, `C:`.
- JSON in core: block attributes in `post_content` comments (`<!-- wp:name {json} -->`, slashes and non-ASCII raw, `& < > "` and `--` as `\uXXXX`); `customize_changeset` content (slashes raw, non-ASCII as `\uXXXX`); `wp_global_styles`, font types, `footnotes`, `_wp_ignored_hooked_blocks`. Plugins using default flags give `\/` and `\uXXXX`.

Sources: raw.githubusercontent.com/php/php-src/master/ext/standard/var_unserializer.re (read 2026-11-30); php.net/manual/en/function.unserialize.php (undated); wordpress-develop trunk functions.php; developer.wordpress.org maybe_serialize and serialize_block_attributes (undated); wp-cli/search-replace-command SearchReplacer.php (undated); interconnectit/Search-Replace-DB srdb.class.php (undated); github.com/Automattic/go-search-replace (undated). Confidence: medium-high; the tool behavior came from summaries of their code.

## Prior art: login, domain, free text

| Tool | Login after the run | Domain | Comment bodies, post content |
|---|---|---|---|
| bluelabsit/wp-anonimyzer v1.1.1 (2026-09-16) | Every `user_pass` set to `!ANONYMIZED!`; an optional "service administrator" with a random login and password shown once | Kept; the docs say to run `wp search-replace` after import | Comments `[comment redacted #ID]`; posts kept |
| 10up/wp-scrubber (2025-02-27) | Random hash per user; a filter sets a known value; allow-listed email domains skipped | Kept | Comments and commentmeta emptied; posts kept |
| jooplaan/erase-personal-data (2026-05-05) | Hashes untouched; user ID 1 keeps its email and name | Kept | Comment bodies kept; authors "Anonymous"; posts kept |
| deliciousbrains/wp-migrate-db-anonymization 0.3.4 | Random password; a constant sets one known password for all; a login allow-list keeps users intact | Kept (WP Migrate does find and replace separately) | Comment bodies and posts kept |
| williarin/wordpress-anonymizer (2022-02-05) | Faker hash, no known login | Kept | Comment bodies and posts kept |
| Database Anonymization plugin v2.0.3 (2026-05-25) | The activating admin is skipped entirely | Kept | Kept; a Lorem ipsum rule exists |
| Smile-SA/gdpr-dump | No WordPress template | — | — |

Sources: each repository's README and source as named, read 2026-11-30.
