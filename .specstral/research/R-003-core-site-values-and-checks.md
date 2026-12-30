---
id: R-003
title: core site values and checks
date: 2026-12-30
---

## Summary

Question: which values must the core test site hold, so that no place of personal data in WordPress 7.2 core is forgotten, which harmless values must it hold, and which checks find a broken copy?

Answer: the first draft of the planted values missed eight important places: keys of AI services, editor notes, forms that WordPress derives from a name (slugs), texts and file names of media, terms, menu links, block attributes, and the table `links`. WordPress 7.2 has the same 12 tables on a single site as 7.1.5. It adds the comment type `reaction`. The harmless values that matter most are role names, block markup, theme names, 10-digit times, and image data. The first draft of the checks missed roles, duplicate logins, table structure, writing, links and media, and block markup.

Two research agents read this from the WordPress code on 2026-12-30. They ran nothing, and they did not read every file of core. One later run showed that WordPress works without a network. A list of all option names and meta keys in the first real export closes that gap.

## Places with personal data or secrets that the first draft missed

Must be planted:

| Place | What it holds | How a script writes it |
|---|---|---|
| options `connectors_ai_{anthropic,google,openai}_api_key` (since 7.0) | A secret key, plain | `wp option update` |
| comments with `comment_type` `note` | The name, email, URL, IP, and browser of a team member; a mention is `<span class="wp-note-mention user-N">@Name</span>`; commentmeta `_wp_note_status` | `wp comment create --comment_type=note`, or `POST /wp/v2/comments` |
| `user_nicename`, `post_name`, terms `slug`, `guid` | A name or an email login as a slug: `jane@example.com` gives `janeexample-com`. Text that is not Latin is percent-encoded | WordPress writes it from the login or the title |
| media: `post_title`, `post_excerpt`, `post_content`, `guid`, postmeta `_wp_attachment_image_alt`, `_wp_attached_file`, and in `_wp_attachment_metadata` the file names, `credit`, `copyright`, `caption`, `title`, `keywords`, `alt` | Names in texts and in file names | `wp media import` |
| terms `name`, term_taxonomy `description`, termmeta | A tag or category that is named after a person | `wp term create`, `wp term meta add` |
| postmeta `_menu_item_url`, and the title of a menu item | A `mailto:` or `tel:` link, a name | `wp menu item add-custom` |
| block attributes in posts, `wp_template_part`, `wp_navigation`, `wp_block`, and option `widget_block` | An email or a phone number, for example `wp:social-link {"url":"mailto:..."}`, with some characters as `\u` escapes | `wp post create` |
| table `links`: `link_url`, `link_name`, `link_description`, `link_notes`, `link_rss`, `link_image` | Names and addresses, on old sites | `wp_insert_link()` |

Useful:

- comments with `comment_type` `reaction` (new in 7.2): the user's name, email, URL, IP, and browser.
- trackbacks and pingbacks: a blog name, a URL, and an IP address.
- widgets of the types block, custom HTML, image, and RSS (its URL can hold a token), `theme_mods_*`, and `customize_changeset`.
- postmeta `footnotes`, `_wp_old_slug`, and `_wp_desired_post_slug`.
- the artist of an audio file in `_wp_attachment_metadata`.
- options `blogname` and `blogdescription` with a person's name, `ftp_credentials`, `auto_core_update_notified`, and the transient of community events.
- option `wordpress_api_key`: the key of Akismet, a plugin, but very common on real sites.

Not needed: `wp_random_base`, `oembed_cache` and `_oembed_*`, posts by email, `to_ping`, `pinged`, `enclosure`, `post_content_filtered`, `recently_edited`, and the screen settings of a user.

## Limits when a script writes the values

- A login can hold only ASCII characters. An email address works as a login, but WordPress removes a `+`.
- A comment over HTTP gets the address of the client. `wp comment create --comment_author_IP=...` sets another one.
- The location of community events comes from the network. `wp user meta` writes it instead.
- An application password needs HTTPS or the environment type `local`. Its last IP address appears only after a request that uses it.
- `_new_email` is written only by the profile form. `adminhash` is written by the form Settings > General; `wp option update new_admin_email` probably writes none.
- A block theme has no sidebar, so a widget goes to `wp_inactive_widgets`.
- Keys and salts are in the options only when the constants are missing in `wp-config.php` or have the default text.
- `recovery_keys` needs a call of the key service of WordPress, or a real PHP error.
- The collected data of an export request (`_export_data_raw`, `_export_data_grouped`) is deleted when the export file is ready. It stays only when the run stops early.
- `disallowed_keys` moves later comments that match to the trash. So the script sets it after the comments. Not checked in the code.

## Harmless values that WordPress 7.2 stores

Table names are without the prefix. "Must" and "useful" are the ranks of the research.

| Rank | Place | Example | What breaks when it changes |
|---|---|---|---|
| must | options `wp_user_roles`, usermeta `wp_capabilities` | `a:1:{s:13:"administrator";b:1;}` | Users lose their rights. A person with the login `editor` or `author` is the test |
| must | posts `post_content`, postmeta `footnotes` | `wp:image {"id":12}`, `wp-image-12`, a footnote ID (UUID), `{"ref":5}` | Images, footnotes, and menus are missing, or a block is invalid |
| must | options `template`, `stylesheet`, `theme_mods_<theme>`; terms `slug` of `wp_theme`; posts `post_name` of templates and global styles | `wp-global-styles-<theme>` | The design is lost |
| must | 10-digit times: keys of `cron`, `admin_email_lifespan`, `_transient_timeout_*`, `_edit_lock`, `_wp_trash_meta_time`, `session_tokens`, `created_timestamp` of an image | `1798000000` | They look like phone numbers. Scheduled tasks and locks break |
| must | postmeta `_wp_attached_file`, `_wp_attachment_metadata`, `_wp_attachment_backup_sizes` | `2026/12/beach-1024x1024.jpg`, `1234567`, `0.0015625`, `Canon EOS 5D` | Images are missing |
| must | options `permalink_structure`, `rewrite_rules`, `category_base`, `tag_base`, `wp_random_base` | `/%year%/%postname%/` | Pages give 404 |
| must | options `siteurl`, `home`, `timezone_string`, `WPLANG`, `db_version` | `Europe/Paris` | Wrong times, or the update screen |
| useful | inner keys of `cron`, postmeta `_oembed_<md5>` | an MD5 hash | A task cannot be removed; an embed becomes a link |
| useful | posts `guid` | `http://site/?p=1` | Feed readers show old posts as new |
| useful | font posts and `wp_global_styles` (JSON) | `"\"Playfair Display\""`, `inter;normal;400;100%;U+0000-10FFFF` | The font is lost |
| useful | comments `comment_type`; the author of a pingback is a page title, not a person | `note`, `reaction`, `pingback` | Comments are shown wrong |

## Ways a copy breaks, with a check

Compare the copy of the changed export with the copy of the unchanged export.

- Must: roles. `wp user list --fields=ID,roles` and `wp cap list administrator`.
- Must: two users with the same login, email, or `user_nicename`. Core has no unique key on them. Count the groups with a query.
- Must: keys, `AUTO_INCREMENT`, character set, collation, and engine. `SHOW CREATE TABLE`, and the row count of each table.
- Must: writing. `wp post create`, `wp user create`, and `wp comment create` succeed.
- Must: links and media. Open each `href`, `src`, and `srcset` of the site itself. This needs the original host name and the uploads folder of the site.
- Must: a page that stops in the middle. Each page has the status 200 and `</html>`, and no `critical error`, `Warning:`, or `Fatal error`.
- Must: block markup. Read all posts with `parse_blocks`, and compare the block names and the attribute keys.
- Must: damaged characters. Compare harmless texts with accents byte for byte.
- Useful: the block editor reports invalid blocks only in a browser.
- Useful: a serialized or JSON value that PHP can read but that lost entries. Compare the keys and the counts.
- Useful: `comment_count` of posts, and `count` of terms.
- Useful: menus, widgets, scheduled tasks, and the global styles of the home page.

Log lines that come only from the missing network are PHP warnings with this text: "An unexpected error occurred. … (WordPress could not establish a secure connection to WordPress.org. …)". They come from `wp_version_check`, `wp_update_plugins`, `wp_update_themes`, `translations_api`, `plugins_api`, `themes_api`, and `get_core_checksums`. `WP_HTTP_BLOCK_EXTERNAL` does not stop them. `DISABLE_WP_CRON` in the copy avoids some of them. The first run on an unchanged export shows if other lines exist.

### A run without a network

Run on 2026-12-30 on the owner's Mac: a new WordPress 7.2.0 (PHP 8.3) with MariaDB 11.8.10 on a Docker network with the option `--internal`.

- The install with WP-CLI worked. An outside address failed at once ("Could not resolve host").
- The home page, a post, the search, the login, seven admin pages, and the REST API opened with the status 200 and complete, each in less than 0.2 seconds.
- The log held only the warnings above, from `wp_version_check`, `wp_update_plugins`, `wp_update_themes`, and `translations_api`, and four warnings "Cannot modify header information". These four came only because PHP also printed the first warnings into the page. So the copy must write errors to the log and not into the page (`WP_DEBUG_DISPLAY` off).

Confidence: medium, except for this run. The names and the log text were read in the code. What breaks, and the checks, are reasoned; none of them was run on a broken copy. The forms of footnotes, pingbacks, and fonts, and the `wp` commands, were not checked in a source.

## Sources

Read on 2026-12-30:

- https://downloads.wordpress.org/release/wordpress-7.2.zip (2026-12-08), the same code as https://github.com/WordPress/wordpress-develop/tree/7.2.0.
- https://api.wordpress.org/core/version-check/1.7/: 7.2 is the current version.
- https://github.com/wp-cli/widget-command (undated): the widget commands.
- The file `wp-core-data` in the research folder of the old project (2026-11-30, WordPress 7.1.5).
- [R-001](R-001-old-project-lessons.md): the wrong changes in the real exports.
