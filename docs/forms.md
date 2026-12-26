# What a run changes with the form plugins

This page tells what a run changes in the data of the form plugins
Gravity Forms, WPForms, Contact Form 7 with Flamingo, Fluent Forms, and
Ninja Forms, and which risk stays. Where the text or a table below says
"an address as in the comments", it means the replacement of an IP
address that
[comments and commentmeta](core.md#comments-and-commentmeta) describes.
The rules of an order and of its address are in
[What a run changes in a WooCommerce shop](woocommerce.md#what-a-run-changes-in-a-woocommerce-shop).

Five packs rule the data of the five form plugins, each in its own
file with a comment that says why for each rule. They load after the
packs of the WooCommerce extensions, add their rules to the core
tables (postmeta, posts, options, and sitemeta), and rule the tables of
their own. As the other packs, a pack reads no plugin list, an empty or
NULL value stays as it is, a value that a rule keeps is still swept, but
for the few that [The sweep](sweep.md#the-sweep) lists, such as a plain
amount in a visitor's price field, and a table, key, or field that no
rule names is swept, or removed or emptied with `--strict`.

Each pack was written from one version of its plugin and the sources
below. A later version may store data under keys that the pack does
not know: those are kept and swept, and the report lists them as keys
without a rule (see [The report](report.md)).

| Pack | File | Written for | Read from |
|---|---|---|---|
| Gravity Forms | [`packs/gravity-forms.yaml`](../packs/gravity-forms.yaml) | Gravity Forms 3.2.3.1, with its Stripe, PayPal Checkout, Mailchimp, Signature, reCAPTCHA, and Web API add-ons | its code in the GPL mirror `pronamic/gravityforms`, tag 3.2.3.1, and the add-ons' code in GPL mirrors of 2024 |
| WPForms | [`packs/wpforms.yaml`](../packs/wpforms.yaml) | WPForms Lite 2.0.5.3 and WPForms Pro | the wordpress.org zip of Lite 2.0.5.3, and a third-party copy of Pro 2.0.3, as the current Pro is not public |
| Contact Form 7 | [`packs/contact-form-7.yaml`](../packs/contact-form-7.yaml) | Contact Form 7 6.2.6 and Flamingo 2.7.0 | their released zips |
| Fluent Forms | [`packs/fluent-forms.yaml`](../packs/fluent-forms.yaml) | Fluent Forms 7.0.1 and Fluent Forms Pro | the wordpress.org zip of 7.0.1, and a copy of Pro 6.2.4 |
| Ninja Forms | [`packs/ninja-forms.yaml`](../packs/ninja-forms.yaml) | Ninja Forms 3.16.3, without its paid add-ons | the wordpress.org zip of 3.16.3 |

The packs use rules that a project config can use too (see
[docs/packs.md](packs.md#form-plugins-forms)): the `forms` block,
which gives each entry value the rule of its field's type and links a
payment to its entry with `payment`; `file-url` for an upload;
`emails-in-text` for a text with addresses in it; `name-and-email` for
Flamingo's `Name <address>` lines; `name-or-email` for a WPForms
payment's title; and `email-slug` for a Flamingo contact's slug.

## Entry values

A form plugin stores each entry value under a field ID or a field name
that the site's admin chose, such as `1.3`, `_field_7`, or `names`, so
no rule of a column or key name reaches it. Each pack names where its
plugin keeps its form definitions, which give each field its type, and
each entry value takes the rule of its field's type: Gravity Forms'
`display_meta`, Fluent Forms' `form_fields`, Ninja Forms' `nf3_fields`
(and a repeater's `fields` setting), and the form tags of each Contact
Form 7 form (`_form`), whose names type the fields of Flamingo's
messages on the same site, a `text` tag by its `autocomplete:` option
(`autocomplete:name` is a name). A WPForms entry needs no definition:
each field of the entry carries its own type. The run reads
the definitions first, also those that a dump writes after their
entries (see [The first pass and the names](core.md#the-first-pass-and-the-names)).

| A field of the kind | In the output |
|---|---|
| a name: first, middle, last, or whole | a name in the style and language of the run; where the entry's submitter is a logged-in user and the name equals the user's original account name (`first_name` and `last_name` in usermeta), the user's new name, as in an order, so one person stays one person in the copy; a name given for someone else gets a name of its own |
| the prefix and the suffix of a Gravity Forms name field | a prefix that is a choice of the field's own list of prefixes in the form's current definition kept, and swept; any other prefix, also in a field without such a list, and each suffix, also a common one such as `Jr.`, the whole value ASCII filler words of the original's length in bytes. In a dump whose charset is neither UTF-8 nor latin1, a prefix with a non-ASCII character that is not written as JSON matches no choice |
| an email | the new address that the same address gets everywhere in the run |
| a phone | the number that the sweep gives the same number, as in an address |
| an address | its country and state kept; its street lines `1 Example Street`, its city `Example City`, and its postcode drawn again, still valid for its country when it was (a country's English name, as Gravity Forms stores it, such as `United Kingdom`, or any two letters, read as a country code; a postcode that its country's pattern does not take, or of a code with no pattern, keeps its shape, and one whose pattern allows no other value stays as it is); with no country in the entry, or a name that the run does not know, each digit of the postcode drawn again and its letters kept. While a postcode waits for its country, as in Gravity Forms and Ninja Forms, which keep each part in a row of its own, the run holds the entry's output, at most 64 MiB. The joined address that WPForms keeps beside the parts becomes filler |
| free text: a single line, a paragraph, rich text, a hidden field, an input mask, a post title or content, and the cells of a list or a repeater of such fields | ASCII filler words of the original's length in bytes |
| a website | an address under `https://example.com` |
| a file or image upload (Gravity Forms' URL and its `{path, url, file_name}` row, WPForms' `file`, `file_original`, and `file_user_name`, Fluent Forms' `ff-<md5>-ff-<name>`), and Gravity Forms' signature file | its scheme, host, and folders kept, its file name a new one of 16 lower-case letters and digits, the same for the same original name everywhere in the run, and its extension kept when it is a known file type, such as `.pdf` or `.jpg`, else dropped; a query or fragment after it dropped. The file is not in the dump, so the link opens nothing on the copy either way |
| a choice, number, rating, consent, product, quantity, date, or time | kept, and swept |
| a Gravity Forms product field whose price the visitor enters (its `inputType` is `price`) | a plain amount kept, and not swept, as an amount such as `43517.50` can have the form of a phone number; any other value, such as `Smith 5`, `-5.00`, or `1234.567`, the whole value ASCII filler words of the original's length in bytes. A plain amount is one number of at most 8 digits before the decimal mark and at most 2 decimals, with or without thousands marks (a comma, a point, a space, or `'` before each 3 digits), alone or with one currency before or after it: a symbol or code of Gravity Forms' own list, written as there (`$25.00`, `1.234,50 €`, `25.00 USD`), or one Unicode currency sign (`₹ 1,234.50`). The Canadian dollar can have both, as Gravity Forms writes it (`$ 1,234.50 CAD`). In a dump whose charset is neither UTF-8 nor latin1, an amount with a non-ASCII symbol that is not written as JSON becomes filler |
| a Gravity Forms value that is no choice of its choice field: a `radio`, `select`, `multiselect`, or `checkbox` field, or a `product`, `option`, `shipping`, or `quantity` field whose `inputType` is `select`, `radio`, or `checkbox`, or that has choices and no `inputType`. One example is the answer that a visitor typed in the Other choice of a radio field, whether the field's Other choice is on or not. The choices come only from the form's current definition (`display_meta` of `gf_form_meta`, not `gf_form_revisions`), so in an older entry the stored value of a choice that was later renamed or removed is no choice either, and neither is any value of a list that a plugin fills at page load, such as a list of people: a field of these types that has no choices in the form has no value that is one. In a `product`, `option`, or `shipping` field, a choice with a price after it (`value\|10.5`) is a choice: the price is a plain number, with no currency symbol and no thousands separator, and is not compared with the choice's price. A multiselect value whose choices are joined by commas is kept only when all of it is made of choices. In a dump whose charset is neither UTF-8 nor latin1, a value with a non-ASCII character that is not written as JSON matches no choice | the whole value ASCII filler words of the original's length in bytes, also a value that reads as JSON or serialized data; but in a multiselect's JSON list that holds strings only, only the strings that are no choice |
| a Contact Form 7 `checkbox`, `radio`, or `select` value that is no choice of its tag, such as the choice with the text that a visitor typed in a `free_text` tag. The choices are the quoted values of the tags of that name in the site's current forms (`_form`), also beside a `data:` option, each the part after its first `\|`, if it has one, so the stored value of a choice that was later renamed or removed is no choice either, and neither is any value of a `data:` list that a plugin fills at page load, such as a list of countries or of people. Where the tags of one name have two types or two `autocomplete:` options, a choice of one of them is kept when each of them is a `checkbox`, `radio`, or `select` tag; any other value of that name has no known type (below) | the whole value ASCII filler words of the original's length in bytes, also a value that reads as JSON; but in a serialized list of strings, as Flamingo stores these values, only the strings that are no choice. A serialized value that cannot be read is emptied, and counted as unreadable |
| a password, a card field (the masked number, the cardholder's name, the expiry, and WPForms' whole card block; Gravity Forms' card type is kept), a captcha response, a Ninja Forms signature (a typed name or a drawn image), and WPForms' protection hash of a file | emptied |
| a value of a type that the pack does not map, such as an add-on's field or Gravity Forms' `multi_choice` and `image_choice` (their choices too), of a field deleted from its form, or of a form with no definition in the dump | ASCII filler words of the original's length in bytes; the report counts these values |

Inside a serialized or JSON entry value, such as a Gravity Forms list,
a WPForms entry's `fields`, or a Fluent Forms `response`, each string
takes the rule of its field, and the value keeps its structure, but a
value of a choice field that is no choice of it, a visitor's price that
is no plain amount, or a typed prefix or suffix of a Gravity Forms name
becomes filler whole, as the table says. The
plugin's own keys beside the fields have rules of their own, such as the
Stripe payer fields of Fluent Forms; the rest is swept.

Each IP of an entry, a draft, or a view gets an address as in the
comments, each browser string is emptied, and the page URLs and
referrers are kept, and swept. User, form, post, entry, and payment
IDs, statuses, and dates are kept. A note that staff write on an entry
becomes filler, and its author's name, where the note holds one, a
name, as with an order note; a note that the plugin or an add-on
writes keeps its text, and is swept.

The form settings keep their merge tags: in a notification, the
recipients, copies, sender, and reply-to addresses are lists in which
each literal address gets the run's email and each merge tag
(`{admin_email}`, `[your-email]`, `{inputs.email}`, `{field:email}`,
`{field_id="3"}`) and field ID stays; the sender's name becomes a name,
a merge tag there such as `{site_name}` too. A text that a site admin
types, such as a confirmation message or a Contact Form 7 mail's
`Name <address>` sender and headers, keeps every byte but its email
addresses, which get the run's email, and is swept. The subject and the
message of a notification are kept, and swept. In the copies of the
notifications in Gravity Forms' `display_meta`, only their email
addresses are swept (see [Gravity Forms](#gravity-forms)).

Logs and queued tasks that copy a whole submission as text keep their
rows and IDs with their text emptied: no rule can read a `print_r`
dump or a base64 payload, and an emptied queued email cannot reach its
real recipient from the copy.

## Gravity Forms

| Data | In the output |
|---|---|
| `gf_entry_meta`: a row per field (`5`) or input (`1.3`), and a row per uploaded file, keyed by 128 hex digits | by the field's type, as above |
| the key of a row per uploaded file, the SHA-512 of the file's URL | the SHA-512 of the file's new URL, so that Gravity Forms still finds the file's row and no kept key confirms a guessed file name |
| `gf_entry`: `ip` and `user_agent` | an address as in the comments, and emptied |
| `gf_entry`: `source_url`, the page URL | kept, and swept |
| `gf_entry`: the form, post, and user IDs, statuses, dates, and the payment amount, status, method, and transaction ID | kept |
| `gf_entry_notes` | a note of the type `user` (by staff) filler, and its `user_name` a name; a note by Gravity Forms or an add-on kept, and swept |
| `gf_draft_submissions` (Save and Continue) | the resume token `uuid`, the table's primary key, which opens the draft, a new token of the same 32 hex digits, one per draft (the hash rule); the page URL (`source_url`), which holds the token of a resumed draft (`?gf_token=`), without its query and fragment (the `file-url` rule: a URL that ends in `/` kept, a last path part a new name); `email` and `ip` by their kinds; the `submission` JSON by its fields' types (`submitted_values` by input ID, a multi-input field's inputs inside its field ID), its `partial_entry` IP by the IP rule, its browser string emptied, and its page URL as `source_url` is; the original file names of its uploads (`uploaded_filename`) new names |
| `submission_data` and `order_data` in entry meta (the Stripe and PayPal Checkout add-ons) | the payer's names, email, phone, and address by their kinds; the card's number, expiry, security code, and name emptied; the PayPal order, payer, and capture IDs kept, and swept. In the `line_items` and `discounts` of `submission_data`, each name, description, and option text filler of its byte length; an `id` of only digits, a field ID or a coupon's code of only digits, kept, not swept, and any other `id`, which holds a coupon's code, filler of its byte length (the `filler-or-id` rule); the amounts and the quantities kept, and swept. In the `items` of each purchase unit of `order_data`, which copy the names of products and options, each `name` and `description` filler of its byte length. The run cannot read a value with a number in the place of a text that becomes filler, or with an `id` that is a negative or a decimal number: the whole value of the row is emptied, and counted as unreadable |
| `gform_product_info_*` in entry meta, the product summary, a copy of the names of products and options and of the prices | the row removed, and named in the report. When the row is missing, Gravity Forms builds the summary again from the entry and the current form, so a label or a price that changed after the entry shows as it is now |
| `payment_element_order` in entry meta (the Stripe add-on), a copy of the whole entry | the row removed, and named in the report. The row exists only for a subscription whose payment was pending, and the add-on does not build it again, so a later payment event of the copy finds no such row |
| `userregistration_password` in entry meta, a plain-text password | emptied |
| `feed_<id>_status` in entry meta | each run's message and data emptied; its time, status, and code kept |
| the Stripe customer, checkout session, intent, and subscription IDs in entry meta, and the payment tables `gf_addon_payment_transaction` and `gf_addon_payment_callback` | kept |
| `display_meta` of `gf_form_meta`, the form's fields | kept byte for byte, not swept, but for the copies of the notifications and confirmations that it can hold (`notifications`, `confirmations`, and the older `notification`, `autoResponder`, and `confirmation`). In a copy, each address of the recipients and the sender gets the replacement that it gets in the `notifications` column, `fromName` a name, and each email address in a confirmation's message a new one. In the rest of these five properties, under any key, also one that an add-on writes, each email address gets the replacement of the sweep, as in the columns `notifications` and `confirmations`: an address at a reserved domain such as `example.com`, or on the never list, stays. Nothing else in a copy is swept, so a phone number in a message stays there, while the column gets a new one. The run reads these copies in JSON and in the PHP-serialized data of an old version, also under latin1, where its string lengths can count the bytes of the dump or the UTF-8 bytes. A number in the place of an address, a name, or a text stays. A `display_meta` that the run cannot read, such as a cut one, is emptied, and counted as unreadable |
| `notifications` and `confirmations` of `gf_form_meta` | the addresses of `to`, `toEmail`, `cc`, `bcc`, `from`, `replyTo`, and each routing rule's `email` replaced, their merge tags kept; `fromName` a name; a confirmation message's email addresses replaced; the rest kept, and swept |
| `display_meta` of `gf_form_revisions`, the older versions of a form | the recipients, senders, and confirmation messages of the copies as in `gf_form_meta`; the rest, also of a copy, kept, and swept; one that the run cannot read emptied, and counted as unreadable |
| `gf_addon_feed` (the add-ons' feeds and field mappings) | kept, and swept |
| `gf_rest_api_keys` | the key's hash, the secret, and the nonces emptied, so no client can sign a request to the copy; the user, description, and last seven characters of the key kept |
| options: the license key (`rg_gforms_key`, also in sitemeta, and the setup wizard's copy), `gf_site_secret`, the reCAPTCHA private key, and the secrets of the reCAPTCHA, Web API, Stripe, Mailchimp, and PayPal Checkout add-ons | emptied; the site keys, public and publishable keys, account IDs, and modes kept, and swept. An add-on's settings that Gravity Forms encrypts (with `GF_ENCRYPTION_KEY`) cannot be read: emptied whole, and counted as unreadable |

Every email address that the run replaces gets a new address at
`example.com`. Since version 2.9.15, Gravity Forms refuses a form
submission whose Email field holds an address with `@example.com` or
`@domain.com`, in upper or lower case. It shows the error "The email
address entered is invalid." and does not save the entry. No setting
turns this check off, and the form preview page does not run it. So on
the copy, a user whose new email fills a Gravity Forms Email field, or
who types it there, cannot send the form. The PHP filter `gform_email_field_rejectable_values` changes
the list of refused values. To turn the check off on the copy only,
add a must-use plugin there: a PHP file in `wp-content/mu-plugins/`
with these two lines.

```php
<?php
add_filter( 'gform_email_field_rejectable_values', '__return_empty_array' );
```

The filter also has a form variant,
`gform_email_field_rejectable_values_<form ID>`, and a field variant,
`gform_email_field_rejectable_values_<form ID>_<field ID>`.

## WPForms

WPForms Lite keeps no entry on the site: it sends each entry,
encrypted, to its Lite Connect service, and keeps the payments and
their meta. WPForms Pro keeps each entry.

| Data | In the output |
|---|---|
| `wpforms_entries`: `fields`, a JSON object whose field objects carry their `type` | by each field's type, as above |
| `wpforms_entries`: `ip_address` | an address as in the comments |
| `wpforms_entries`: `user_agent`, and `user_uuid`, the visitor's cookie ID | emptied |
| `wpforms_entry_fields`, a row per field | by the type of the field of its ID in the entries of its form, which the dump writes first; a field that two entries of the form type differently has no known type, filler |
| `wpforms_entry_meta` | a staff note (type `note`) filler; every other row, such as the plugin's log of the entry, kept, and swept |
| `wpforms_payments.title`, the payer's name or email | a name, or the run's email where it holds an `@`; the name follows the submitter of the payment's entry, which the run links to the payment by its `entry_id` |
| `wpforms_payment_meta` | the customer's and payer's names (following the payment's entry, as above) and emails, the PayPal email, and the Venmo user name (a login) by their kinds; the card's name, last 4 digits, and expiry emptied; `fields`, the whole entry when no entry row exists (always with Lite), as an entry; IP, browser string, and cookie ID as in an entry; the PayPal account and order IDs kept |
| the gateway's transaction, customer, and subscription IDs, amounts, statuses, and dates of a payment | kept |
| `wpforms_logs.message`, and `wpforms_tasks_meta.data` (a queued task's base64 JSON, such as an entry email) | emptied |
| `wpforms_protected_files`: `file`, the protected upload's file name | a new file name, the one its entry's file gets |
| `wpforms_protected_files.hash` and `wpforms_file_restrictions.password` | emptied |
| a form's post (`wpforms` and `wpforms-template`): the notifications' `email`, `carboncopy`, `sender_address`, and `replyto` | the literal addresses replaced, merge tags kept; `sender_name` a name; each literal address in a notification's `subject` and `message` and in a confirmation's `message` (and in the `notification_subject` and `confirmation_message` of a form before WPForms 1.4.3) replaced, the rest of that text kept and swept; the legacy notification of a form before 1.4.3 (`settings.notification_email`, `notification_fromaddress`, `notification_replyto`) as the notifications' addresses, its `notification_fromname` a name; the PayPal Standard receiver `payments.paypal_standard.email` replaced; each key at any depth that WPForms' own debug output redacts (`password`, `form_locker_password`, `protection_password`, `protection_password_confirm`, `secret`, `client_secret`, `api_key`, `apikey`, `access_token`, `refresh_token`, `private_key`, `tgm-updater-key`) emptied whole; every other byte kept, not swept: a definition (a field's defaults and placeholders, a provider's field map, another add-on's settings) |
| options: the license key and its hash, the WPForms Connect keys, the crypto key, the captcha, Stripe, and Square secrets and the geolocation keys of `wpforms_settings`, the tokens and secrets of the Stripe, Square, and PayPal connections and of the marketing providers, and Lite Connect's site key, nonce, and token | emptied; the site and publishable keys, account IDs, and modes kept, and swept |
| `email-summaries-recipients` and `email-summaries-from-email` in `wpforms_settings` | the run's email |

## Contact Form 7 and Flamingo

Contact Form 7 stores no submission. Flamingo stores each submission
as a message (a `flamingo_inbound` post) and each sender as a contact
(a `flamingo_contact` post).

| Data | In the output |
|---|---|
| a contact form's `_form`, its form tags | kept byte for byte, not swept; another post's `_form` (another plugin's key) has no rule |
| a contact form's `_mail` and `_mail_2` (the autoresponder), and the copy of every property in its `post_content` | the literal addresses of `recipient` replaced, merge tags kept; the `sender` (`[_site_title] <address>`) and the `Cc:`, `Bcc:`, and `Reply-To:` headers keep every byte but their addresses; the subject and body kept, and swept |
| the `wpcf7` option | the reCAPTCHA and Turnstile secrets, the Brevo API key, the Stripe secret key, and the Constant Contact client and tokens emptied; the site keys and the publishable key kept, and swept |
| a message's `_field_<name>`, and the values by name in its `_fields`, which an older Flamingo kept | by the type of the form tag of that name, as above; a name that no form tag of the site has (a deleted tag) filler, counted as of no known type; another post's `_field_` key (another plugin's) has no rule; a `_field_` key of a post whose type the run does not know (with no row of the post in the dump) is read as a message's, so another plugin's key there becomes filler, counted |
| a message's `_from_name`, `_from_email`, and `_from` (`Name <address>`) | a name and the run's email; a name that is the account name of the message's author, or of the user whose email `_from` holds, that user's new name |
| a message's `_subject`, `post_title` (its subject), and `post_content` (the text of every posted value) | ASCII filler words of the original's length in bytes |
| a message's `post_name`, a slug of its subject | emptied; Flamingo never shows a message's URL |
| a message's `_meta` | the IP by the IP rule, the browser string emptied, the page author's, site admin's, and logged-in user's names, emails, and login by their kinds; the URLs and post ID kept, and swept |
| a message's `_akismet`, Akismet's copy of the request | emptied |
| a contact's `_email`, `_name`, `_props` (first and last name), `post_title` (its email), and `post_content` (its email and name lines) | by their kinds, with the replacements of the same person: where the contact's email is a user's original email, its names that are that user's account name get the user's new names |
| a contact's `post_name`, a slug of its email | made again from the new email, as Flamingo makes it |

## Fluent Forms

| Data | In the output |
|---|---|
| `fluentform_submissions.response`, a JSON object keyed by field name | by each field's `element`, as above; the Stripe payer's name, email, phone, and billing address (`__stripe_*`, `__checkout_billing_address_details`) by their kinds, the country and state kept; the captcha responses and the payment method ID (`__stripe_payment_method_id`) emptied; the rest of the plugin's own keys kept, and swept |
| `fluentform_entry_details`, a row per field and sub-field | by the field's `element` |
| `fluentform_submissions.ip`, `fluentform_form_analytics.ip` | an address as in the comments |
| `fluentform_draft_submissions` (Pro) | the resume `hash` emptied; `response` as a submission's, the Stripe payer's extras and the payment method ID too, its referrer (`_wp_http_referer`, which can hold the resume link) emptied; `source_url`, which can hold it too, without its query and fragment (as Gravity Forms' drafts); `ip` by the IP rule |
| `fluentform_submission_meta` | a staff note (`_notes`) filler, and its author's name a name; `_entry_uid_hash`, which opens the public entry view and the double opt-in link, emptied; the gateways' IDs kept; every other key kept, and swept |
| `form_fields` of `fluentform_forms`, the form's fields | kept byte for byte, not swept |
| `fluentform_form_meta`: `notifications`, and the admin approval's `notification_emails` | the literal addresses replaced, merge tags kept; `fromName` a name; the subject and message kept, and swept |
| `fluentform_form_meta`: the confirmation messages (`messageToShow`) | their email addresses replaced; the rest kept, and swept |
| `fluentform_form_meta`: a form's own Stripe secret key, the Slack webhook, the webhook feed's URL and headers, and the URL or webhook of every other `*_feed`, such as Zapier's | emptied |
| `fluentform_logs.description`, and `ff_scheduled_actions` `data` and `note` (a queued feed with its values) | emptied |
| `fluentform_transactions` | `payer_name` a name and `payer_email` the run's email, following the user of `user_id`; `billing_address` and `shipping_address`, each one joined text, filler; `card_last_4` emptied; `payment_note`, the gateway's object, with the billing names, email, phone, and address by their kinds and the card's last 4 digits, fingerprint, and expiry and the payment method ID emptied; the charge, intent, and customer IDs, amounts, and statuses kept |
| `fluentform_subscriptions.vendor_response`, a Stripe or PayPal object | the customer's or subscriber's names, email, phone, and addresses by their kinds, the country and state kept; the gateway's customer, subscription, and plan IDs kept |
| `fluentform_order_items` | kept |
| options: the captcha and CleanTalk secrets, the Mailchimp key, the OpenAI settings, the encryption key and the security salt, the Stripe webhook secret, the geolocation token, the gateways' secret keys and tokens (Stripe, and Pro's PayPal, Razorpay, Mollie, Paystack, Square, Paddle, and Authorize.net), the credentials of the integrations' settings, and Pro's license key | emptied; the site and publishable keys, account IDs, and modes kept, and swept; the PayPal email, the email summary's recipients, and the license check's customer name and email by their kinds |

## Ninja Forms

| Data | In the output |
|---|---|
| a submission's (`nf_sub` post) `_field_<id>` | by the type of field `<id>` in `nf3_fields`, as above; a repeater's cells by their child's type in the repeater's `fields` setting, the structure kept; another post's `_field_<id>` (another plugin's key) has no rule; a `_field_<id>` of a post whose type the run does not know (with no row of the post in the dump) is read as a submission's |
| `nf3_fields` and every field setting in `nf3_field_meta`, the repeaters' `fields` setting included | kept byte for byte, not swept, in both of its key and value pairs |
| the email actions in `nf3_action_meta` (both key pairs, `key` and `value`, `meta_key` and `meta_value`), and their copies in `nf3_chunks` and in the 2.9 upgrade cache `nf3_upgrades` | the literal addresses of `to`, `reply_to`, `from_address`, `cc`, and `bcc` replaced, merge tags kept; `from_name` a name; the rest kept, and swept. A chunk that holds part of a JSON value, not a whole one, cannot be read: emptied, and counted as unreadable |
| a submission held for a payment (`_wp_session_<id>` in options) | emptied |
| `ninja_forms_settings` | the reCAPTCHA, hCaptcha, and Turnstile secrets and every add-on's license (`<add-on>_license`) emptied; the rest kept, and swept |
| `nf_paypal_connect.credential`, the PayPal signing secret | emptied |
| a submission's PayPal order and transaction IDs, totals, sequence number, and form | kept, and swept |
| `nf3_forms`, `nf3_form_meta`, and `nf3_actions` | no rule: kept and swept, and listed as tables without a rule; with `--strict`, their rows are removed |

## The risk that stays with the form plugins

These stay as they are, on purpose or because no rule can find them,
and can still point to a person together with other records:

- The form definitions keep every byte, not swept, but for the email
  addresses and sender names in the copies of the notifications and
  confirmations in Gravity Forms' `display_meta`. Any other personal
  data in these copies, such as a phone number in a message, stays. Also
  in every definition, a default value or
  a text that a site admin typed into a form, such as Gravity Forms'
  `defaultValue`, a Contact Form 7 tag's default in `_form`, a Ninja
  Forms field's `default` or any other field setting, a WPForms
  field's default values outside its notifications, a label, or an
  HTML block, stays as it is,
  a name or an address in it too.
- The form packs name the fields of their notifications: in a WPForms
  form, `sender_address` keeps `{admin_email}` and each recipient keeps
  its merge tags, while its literal addresses get the run's email; and a
  Fluent Forms form's `form_fields`, a form definition, keeps every
  byte, so the error text in `validation_rules` → `email` → `message`
  stays as it is; so does the rest of a WPForms form's JSON, not swept,
  a provider's field map and an address field's default values included.
- Choices, numbers, consents, and dates stay, beyond what the sweep
  finds: a date of birth in a date field, or a choice that names a
  person, stays (a value of a Gravity Forms choice field or of a Contact
  Form 7 `checkbox`, `radio`, or `select` tag that is no choice of its
  field becomes filler, also the value of a renamed choice or of a list
  that a plugin fills at page load; so does each value of a Gravity
  Forms `multi_choice` or `image_choice` field, whose types the pack
  does not map). So do the gateway IDs of the
  forms' payments
  (Gravity Forms' transaction and Stripe IDs, WPForms' transaction,
  customer, and subscription IDs, Fluent Forms' charge, intent,
  customer, and subscription IDs, Ninja Forms' PayPal IDs), and the
  entry and payment dates: with the site's gateway account, an ID
  opens the payer's record. The report has no line on these for the
  form packs.
- A plain amount in a Gravity Forms product field whose price the visitor
  enters stays, and the sweep does not read it. So a phone number that a
  visitor typed there stays when it has the form of an amount: a number of
  at most 8 digits written as one number, as a phone number of Denmark or
  Norway can be, or a number with a decimal mark in it, with at most 8
  digits before the mark and at most 2 after it, such as `201555.01`. A
  phone number of 9 digits with no decimal mark, such as `612 345 678`, or
  one with more than 2 digits after its one decimal mark, such as
  `201.5550142`, is no amount, and becomes filler.
- The text that the packs keep and sweep: a notification's subject and
  message, a confirmation message, a note by the plugin, the page URLs
  and their query strings, WPForms' entry meta and a protected file's
  access rules, Gravity Forms' add-on feeds, Fluent Forms'
  `chat_gpt_response_*` meta, and the Ninja Forms tables without a
  rule: a name or a street there stays.
- A notification's sender name keeps its merge tags, read as each
  plugin reads its own: a Gravity Forms field tag with any label
  without an `@` and Gravity Forms' own modifiers (`{Phone: Mobile:3}`,
  `{Email:2:value}`) or a date tag with a PHP date format
  (`{date_created:format:d M Y}`), a Fluent Forms date
  (`{date.m/d/Y}`), a Ninja Forms `{field:key}`, a WPForms
  `{field_id="3"}`. A single word in braces, such as `{Ann}`, has the
  shape of a merge tag in all four plugins that have one, so a sender
  name typed as one word in braces stays as it is, and so does braced
  text that fits a plugin's tag with any label, such as `{Ann:
  Lee:3}`. A name in square brackets, or braced words with a space
  that fit no tag (`{Ann Lee}`, `{date.Ann Lee}`, `{X:1:Ann Lee}`),
  gets a name; so does a Gravity Forms field tag whose label holds a
  space and whose modifier Gravity Forms itself does not read (an
  add-on's), which then breaks. Braced text with an `@` is never read
  as a tag, so it gets a name too: a Gravity Forms field tag whose
  label holds an `@` (`{Email @ work:2}`) breaks the same way.
- Flamingo's meta keys have plain names (`_subject`, `_from`,
  `_from_name`, `_from_email`, `_meta`, `_akismet`, `_email`, `_name`,
  `_props`): the pack rules them on every post, so another plugin's key
  of the same name takes the same rule, and its `_meta` or `_props`
  that is not serialized is emptied and counted as unreadable.
- A `_field_` key of a post whose type the run does not know is read
  as a Flamingo message's or a Ninja Forms submission's, so that no
  entry value stays: in a FILE that holds no `wp_posts` row of the
  post, or a `USE` between the tables. Another plugin's `_field_` key
  of such a post becomes filler too, and is counted as of no known
  type. Give the whole dump to keep it. A post whose `wp_posts` row is
  in the FILE is known, as the first pass reads every row: another
  plugin's `_field_` key of a post of another type keeps no form rule.
- Paid add-ons whose code was not read: Ninja Forms' Stripe,
  Mailchimp, and File Uploads; WPForms' Form Abandonment, User
  Journey, Signature, Geolocation, and provider add-ons; and the
  Gravity Forms add-ons not named above. Their tables and keys are kept
  and swept, and their entry values, of a type that no pack maps, such
  as a Ninja Forms `file_upload`, become filler, counted. A WPForms
  add-on's settings inside a form's JSON are part of the form
  definition, so they are kept byte for byte and not swept, also with
  `--strict`: only the PayPal Standard receiver address and the keys
  that WPForms' own debug output redacts (`form_locker_password`,
  `password`, `secret`, `api_key`, `access_token`, and the like, at any
  depth) have rules; any other add-on key that holds a name, an
  address, or a secret stays as it is.
- WPForms Pro was written from a copy of 2.0.3: a key of a later
  version is kept and swept. The WPForms pack is tested on generated
  dumps only, not by an import into a site with WPForms.
- The legacy tables of Gravity Forms before 2.3 (`rg_lead`,
  `rg_lead_detail`, and the other `rg_*` tables), which an old site may
  keep: no rule, kept and swept.
- The forms of page builders, such as Elementor, Divi, Oxygen, and
  Bricks: no pack, kept and swept.
- Files outside the dump: the uploads, the signature images, and the
  WPForms Lite entries kept on the Lite Connect service are not in a
  SQL dump, and the tool does not read them.
