# The sweep

This page tells which values the sweep reads, what it finds and
replaces in them, and what it leaves.

Rules name the tables, columns, and keys of
[WordPress core](core.md), of
[WooCommerce and five of its extensions](woocommerce.md), of
[five form plugins](forms.md), and of your own plugins in
[a project config](usage.md#the-project-config). Every value that no
rule names goes through the sweep, and so do most values that a rule
keeps. Kept, but not swept, are the form definitions (see
[Form plugins](forms.md#the-risk-that-stays-with-the-form-plugins)), a
shop's location rules (see [Addresses](woocommerce.md#addresses)), and a
table with `action: keep` in the project config. The sweep reads:

- the rows of each table without a rule, such as a plugin's or a
  theme's table, or, with `--prefix`, a core table of another prefix:
  the rows are kept, and each value is swept with its column's name;
  but an options or sitemeta table of another prefix, such as
  `wp_options` with `--prefix wp_2_`, first loses the rows and values
  that the built-in rules and the config's rules remove or empty (see
  `--prefix` in [anonymize](usage.md#anonymize)), and each other value of its keys
  is swept with its key's name, or with no name when a built-in rule names the
  key;
- the rows of each key without a rule in each table of keys (usermeta,
  commentmeta, options, postmeta, termmeta, sitemeta, and blogmeta):
  the rows are kept, and each value is swept with its key's name;
- each column of a table with rules that no rule names, such as a
  plugin's column in a users table or in posts: swept with its name;
- each other value that a rule keeps, such as post content, titles, and
  excerpts, widgets, theme settings, the arguments of scheduled events,
  kept options and meta, and the `meta` of signups: swept with no name
  and with no known user, so only the detectors of emails, IP
  addresses, phone numbers, and tokens apply to it, while the fields
  inside a kept serialized or JSON value take their own names and the
  [name hints](#name-hints) that those names hold.

Sweeping replaces what a detector recognises and keeps every other
byte: nothing is removed because the sweep does not recognise it. Only
string values are swept: numbers, hex and bit literals, NULL, and a
whole date, datetime, or time value pass as they are, but for a name
hint, which comes first: a date under a secret or an address hint,
such as a birth date under `birth_date`, is emptied. Each replacement
fits the length that its column declares in the dump's `CREATE TABLE`:
it is cut to fit, as in the users tables, or emptied where no form of
it fits. A value of a column that the dump does not name, such as a row
of an `INSERT` without a column list and without a `CREATE TABLE`
before it, is swept with no name and no length. With `--strict`, the
rows and columns that no rule names are removed or emptied instead,
and only the values that a rule keeps are swept. A project config can
change this per table (`action: keep`, `sweep`, or `empty`), and its
never list keeps the values that it names where the sweep would
replace them (see [The project config](usage.md#the-project-config)).

A column that a `PRIMARY KEY` or a `UNIQUE` key of its `CREATE TABLE`
holds, also as a part of a key of several columns, must keep its
values distinct, or the import fails. There a value that the sweep
would empty, a secret or an address part under a name hint, a value
that is all token, or one whose replacement does not fit, gets a
distinct filler (16 lowercase letters and digits from the run key,
cut to the column's length) instead of an empty value, and a phone
number or an IP address whose replacement another value of such a
column already got is drawn again, an IPv4 address inside
`240.0.0.0/4`. An address that the sweep keeps in such a column, one
of `240.0.0.0/4` or of the documentation ranges, counts as taken: no
later replacement takes it, so a run on an output keeps its addresses
distinct. One exception: a kept address that an earlier replacement
in the column already holds is drawn again inside `240.0.0.0/4` and
counted, so the column stays unique. The sweep's filler is drawn per
original and cut to the column's length, and a value that finds no
free one in 64 draws keeps the last, so in a short column, such as a
`char(1)` with its 32 fillers, two originals can still share one, and
the import then fails.

With `--strict`, each non-empty string, hex, or bit value of such a
column that no rule names gets a filler of its own instead of an empty
value: 16 lowercase letters and digits drawn per value from the run key
and a counter, never from the value, and cut to the column's length,
so two equal values get two fillers. It equals no other filler of the
run, swept or strict, and it is counted with the column's emptied
values. Where no such filler can import, the run stops with exit code
1 and an error that names the table and the column, and writes no
report:

- the column's type is not a string type (`char`, `varchar`, a text or
  blob type, `binary`, or `varbinary`): a number type, also with its
  values quoted, `bit`, `date`, `datetime`, `timestamp`, `time`,
  `year`, `enum`, `set`, or any other;
- a key holds a prefix of the column's values only, such as
  ``UNIQUE KEY (`ref`(2))``, where two fillers can share the prefix;
- no free filler fits the column's length in 64 draws, as in a
  `char(1)` column, which has 32 fillers, with more values than that,
  or nearly that many.

A run without `--strict` sweeps such a column instead. The sweep reads
these keys from the `CREATE TABLE` only, not from an `ALTER TABLE ...
ADD UNIQUE` after the rows, as phpMyAdmin writes them.

## What the sweep finds

A whole value of a known user, and a field that a
[name hint](#name-hints) covers, get their replacement first. In every
other string, the detectors of keys and tokens, emails, IP addresses,
and phone numbers run in this order, and a later one never reads inside
what an earlier one found:

- Keys and tokens, by the 220 fixed-prefix rules of
  [Betterleaks](https://github.com/betterleaks/betterleaks) v1.10.1
  (regular expressions only, MIT License), and one rule of this
  project for Stripe's webhook signing secrets (`whsec_`), such as the
  keys of Stripe (`sk_live_`, `rk_live_`), AWS (`AKIA`), Google Cloud (`AIza`),
  GitHub (`ghp_`), Slack (`xoxb-`), SendGrid (`SG.`), Brevo
  (`xkeysib-`), OpenAI, and Anthropic (`sk-ant-api03-`), JSON Web
  Tokens, and PEM private keys. A token is cut out of its value, and a
  value that is all token becomes empty. Left out of Betterleaks: its
  generic rules for random-looking strings, its rules that find a value
  by the provider's name before it (`stripe_key = ...`) or by a word
  some characters before it with no prefix of its own (a hex digest
  after the word bitly, or a header after the word curl), its rules that
  it does not report on their own, its rules for one file type, and its
  online checks of a key. A name hint covers a key found by its name.
- Emails: an address at any domain becomes the new address that the
  same address gets everywhere in the run, by the email rule and in the
  style of `--style` and the language of `--locale`, compared without
  case for the letters A to Z, so a swept email equals the replacement
  of the same address in the users tables and comments. An address at the site's own domain is
  replaced too. Kept as they are: the addresses at the reserved domains
  of RFC 2606, which the tool's own replacements use: `example.com`,
  `example.net`, `example.org`, and every domain that ends in `.test`,
  `.example`, `.invalid`, or `.localhost`, with their subdomains. The
  name of a high-density image is no address (see
  [Image file names](#image-file-names)); an address at a domain such as
  `10x.vc` is one.
- Public IP addresses, IPv4 and IPv6: an IPv4 address of
  `240.0.0.0/4` or an IPv6 one of `2001:db8::/32`, the same for the
  same original, as in the comments (see
  [comments and commentmeta](core.md#comments-and-commentmeta)). Kept as they
  are, so that a plugin's Redis or SMTP host keeps working: loopback
  (`127.0.0.0/8`, `::1`), private (`10.0.0.0/8`, `172.16.0.0/12`,
  `192.168.0.0/16`, `fc00::/7`), link-local (`169.254.0.0/16`,
  `fe80::/10`), multicast, broadcast, and unspecified (`0.0.0.0`, `::`)
  addresses, and the ranges of the replacements themselves, so that a
  run on an output keeps its addresses: `240.0.0.0/4` and the
  documentation ranges `192.0.2.0/24`, `198.51.100.0/24`,
  `203.0.113.0/24` (RFC 5737), and `2001:db8::/32`. A dotted quad
  right after a letter or a digit (`v1.2.3.4`), right after a product
  name and a slash as a browser's user agent writes its version
  (`Chrome/131.0.0.0`; not after a host or a path of a URL, as in
  `https://ipinfo.io/81.2.69.143`), next to more dotted numbers, or in
  a value whose own name holds the word `version` (`db_version`, not
  `conversion_log`; in a list, the list's name) is a version number,
  not an address. A name around the value does not count: an address
  under `client` inside `acme_version_info` is replaced.
- Phone numbers, by the text matcher of libphonenumber (its Go port
  `github.com/nyaruka/phonenumbers/v2` v2.1.0, at the leniency VALID,
  as a copy in `internal/phonenumbers` with three changes for speed
  that find the same numbers, which
  `internal/phonenumbers/UPSTREAM.md` lists),
  in a string with 7 digits or more: a number written with `+` and its
  country code, of any country; a number with `00` and a country code,
  of any country; and a national number of one of these 15 regions:
  the United States (US), Canada (CA), the United Kingdom (GB), Ireland
  (IE), Germany (DE), France (FR), Italy (IT), Spain (ES), the
  Netherlands (NL), Belgium (BE), Switzerland (CH), Austria (AT),
  Australia (AU), Brazil (BR), and India (IN). So that IDs, timestamps,
  dates, prices, and ZIP codes stay, a number must also hold 7 digits
  or more and not sit inside a longer run of letters or digits, also
  not one joined by a `.`, `-`, or `/` (`2026-0123-4567`); and a number
  without `+` must be written as `00`, its country code, and a valid
  number, also as one digit run (`00393471234567`), or hold a separator
  and be grouped as its region writes it, with the area code or mobile
  prefix as a group of its own: `(201) 555-0123` and `0412 345 678`
  are found, `2015550123` and the ZIP+4 code `90210-1234` are not. A number becomes one of the same
  shape: its `+` or `00`, its country code, its spaces, dashes, dots,
  and brackets, and its length stay, and every other digit comes from
  the run key, so equal numbers get equal replacements in a run, also
  when they are written with other separators. The new number is not
  checked against any list: it can be a working number of someone else,
  though it links to no one in the dump.

  A value that is a plain decimal number as a whole, such as an amount,
  a rate, or a map coordinate (`0.703279`, `120.491803`,
  `-122.4194155`), stays as it is, and so does a list of them with
  commas between, each maybe with a space after it
  (`43.3625659,13.3453276`). One form is still read as a
  phone number, alone and in such a list, because Italian and US numbers
  are written so: a number from 200 to 999 with exactly 7 decimals and
  no minus sign (`333.1234567`). So an amount or a rate of that form can
  still change; a map coordinate is never over 180. A number with a
  leading zero (`02.1234567`) or a `+` is no plain decimal, and a decimal
  inside longer text is read as any other text. Every
  [name hint](#name-hints) comes first: under `billing_phone`, a decimal
  gets other digits, and under an address hint such as `city`, a map
  coordinate is emptied.

  The date and time in the slug of an order, a refund, or a subscription
  are no phone number, so a slug such as `order-apr-01-2018-0844-pm`
  stays as it is, also inside a URL and with what WordPress adds at its
  end (`-2`, `__trashed`). The word before the month can be in any
  language. The rest must be as WooCommerce writes it: a real date, with
  the English short name of the month, and a time on the 12-hour clock
  with `am` or `pm`, all in lowercase. Digits in any
  other form, such as `order-201-555-0123`, are read as any other text.
- Values of known users: in a value that no rule names (a row of a
  table or key without a rule, a column that the pack does not name,
  and the fields inside them), a whole value equal to the login, email,
  display name, or URL of a user of a users table, compared without
  case (`jane doe` is `Jane Doe`), gets the new value that the user got
  for it, cut to its column's length as the users rules cut it: an
  email, a login, or a URL keeps its tag, and an email stays an address
  at `example.com`. A value that a rule keeps is not
  matched, so `siteurl` and `home` stay as they are when the first
  administrator's URL is the site's, as the WordPress installer sets
  it. Every user of the dump is known, as the first pass reads every
  users table (see
  [The first pass and the names](core.md#the-first-pass-and-the-names)). With
  `--prefix`, only the users tables of PREFIX count. A login or a name
  inside longer text is not matched: in `Hi Jane Doe`, it stays.

### Image file names

The run changes no files, so an image whose file name changes in the dump
is missing in the copy. In the data of an attachment, in post content,
and in every other swept value, these two parts of an image file name are
no phone number and no email address:

- a pixel size, such as `-1024x1024` in `made_up_02-1024x1024.jpg`,
  whatever follows it in the name (`made_up_02-1024x1024-scaled.jpg`);
- a density mark, such as `@2x` in `logo@2x.png` or `@0.5x2` in
  `made-up@0.5x2.png`, also with other text after a hyphen, such as
  `@2x-245x245` or `@2x-min`. That text holds no dot: in
  `logo@2x-studio.it.jpg`, the sweep reads an address.

The name must end in one of these types, or in two of them
(`.jpg.webp`): `png`, `jpg`, `jpeg`, `jpe`, `jfif`, `gif`, `webp`,
`avif`, `svg`, `svgz`, `bmp`, `ico`, `tif`, `tiff`, `heic`, and `heif`.
What the name holds from its pixel size on, or in all with a density
mark, must not be longer than 255 bytes, the limit of the common file
systems.

A phone number or an email address that a detector finds in the rest of
an image file name is still replaced: `333-1234567.jpg` gets other
digits, and `jane@mail.com.jpg` another address. So other numbers in a
name, such as `DSC_0123-2026.jpg`, can also change when they have the
form of a phone number. An address takes the end of the name with it: the
pixel size and the image type of `jane@mail.com-150x150.jpg` go too. The
run does not rename the file, so such an image is missing in the copy.

The name of an image size can hold a word of the
[name hints](#name-hints), such as `et-pb-image--responsive--phone` of
the Divi theme. In `_wp_attachment_metadata` and
`_wp_attachment_backup_sizes`, such a name gives no hint to the image
file names under it, which can hold spaces and folders and are at most
4096 bytes long. Every other string under such a size name keeps the
hint, and so does the same name in the value of a plugin.

The detectors still read the image file names under such a size name.
There, and in a name with other text after its density mark, they also
find a phone number that is joined to other digits, as in
`201-555-0123-1-480x212.jpg`, and one that is written with `_`
(`333_1234567-480x212.jpg`). A date with a time, such as
`20180401-084412` or `01-04-18-08-44-12`, stays there. A phone number
right before or after such a date is replaced, as in
`20180401_084412_201-555-0123-480x212.jpg`, and digits of the date can
change with it.

## Name hints

The sweep also reads the name of each column, key, or field that no
rule names: a column that the pack does not name, a key without a
rule, and an array key or property inside a swept serialized or JSON
value, one that a rule keeps included, such as a form's JSON in
post_content, a kept option, or the meta of signups. A name that holds one of the hints below, as whole words
anywhere in it (split at underscores, hyphens, dots, spaces, and case
changes, so that billing_phone, billingPhone, secret_key, and
address_line_1 hold a hint, and telephone_id holds no ip), gets that
kind's replacement whatever its value. A name that names a setting
holds no hint. A name names a setting when its last word names one, so
that email_type, geo_ip_enabled, email_base_color, first_name_label,
phone_format, woocommerce_myaccount_edit_address_endpoint,
limit_login_trusted_ip_origins, and prevent_sender_email_override keep
their values. These last words name a setting: type, types, enable,
enabled, disable, disabled, required, visibility, color, colour, label,
placeholder, description, text, template, subject, heading, format,
mode, method, provider, service, style, layout, position, align,
alignment, size, width, height, length, font, family, icon, image,
meter, settings, options, config, endpoint, page, name, id,
notifications, origins, interval, expiry, timeout, field, message, and
after. A name that ends with a hint keeps it, and name also ends a
setting only when the words before it end with no hint, so that
first_name, your_name, and street_name keep their hints and
woocommerce_email_from_name its value. The kind that a name's hints
give it (see below) decides the next rule. A name whose kind is no
secret or address part also names a setting when its last word is
override, force, or only, or when one of these words comes before its
first hint, so that force_from_email, from_email_force,
validation-email, require_name_email, and hide_email_address (an
email kind: the word address in it does not count) keep their values:
allow, default, disable, enable, force, generate, hide, invalid,
prevent, require, show, use, and validation. These words never stop
the hint of a name whose kind is a secret or an address part:
default_password, hide_my_site_password, api_key_override,
secret_key_only, default_address, and hide_address are emptied, and
so are
woocommerce_registration_generate_password and
woocommerce_default_customer_address, which hold a flag and a choice.
Words that come before a field of data, such as send in send_to_email
and notify in limit_login_admin_notify_email, are not on this list, so
those names keep the email hint. A number at the end of a
name is an index, so address_1 ends with address and email_template_2
with template. Where a name holds hints of several kinds, the first
kind below wins, so woocommerce_email_from_address gets an email and
ip_address an IP address.

- Passwords, secrets, tokens, and API, license, and encryption keys,
  emptied: `password`, `passwords`, `passwd`, `pwd`, `pass`, `secret`,
  `secrets`, `token`, `tokens`, `api_key`, `api_keys`, `apikey`,
  `apitoken`, `accesstoken`, `secretkey`, `access_key`, `private_key`,
  `license_key`, `mail_key`, `encryption_key`, `auth_key`.
- Emails, the new address that the same address gets everywhere in the
  run: `email`, `e_mail`.
- Phone numbers, a number of the same shape with other digits, also
  for a phone written as digits only; an email, a token, or an IP
  address in such a field gets the replacement that its detector
  gives: `phone`, `telephone`, `tel`.
- IP addresses, an address of 240.0.0.0/4 or 2001:db8::/32, as in the
  comments; an address already in 240.0.0.0/4 or a documentation
  range stays as it is, as the detector keeps it: `ip`, `ipaddress`,
  `remote_addr`.
- Full names, a name of the style and the locale: `full_name`,
  `fullname`, `your_name`.
- First names: `first_name`, `firstname`, `given_name`.
- Last names: `last_name`, `lastname`, `surname`, `family_name`.
- Address parts and birth dates, emptied: `street`, `address`, `city`,
  `postcode`, `postal_code`, `zipcode`, `zip_code`, `birth_date`,
  `birthdate`, `birthday`, `date_of_birth`.

A hint on a column, key, or field covers every string under it (but the
name of an image size gives no hint to an image file name, see
[Image file names](#image-file-names)),
unless a nearer name holds a hint of its own: under acme_phone_book,
first_name gets a first name and city is emptied, while a field with
no hint of its own takes the phone hint: its digits get a phone
number, and a value with no digit stays as it is. A nearer name with
no hint of its own, one that names a setting included, keeps the outer
hint: name under billing_address is emptied. A secret hint covers every
string under it, wherever it sits: each string of a serialized or JSON
value under it is emptied, and the value keeps its structure, lists
and nested arrays included. The keys of its serialized arrays and the
property names of its JSON and serialized objects keep their names, as
field names such as live, smtp, and user_tokens do; only the value
detectors run on them, as on every key. A hint empties a secret or an address
part first. Then a value of a known user gets that user's
replacement, and then the other hints apply. An email or IP hint replaces its value also when it is an
address at example.com or 127.0.0.1, which the sweep keeps everywhere
else. A replacement that does not fit its column is emptied.

The word key alone is no hint: the names of meta keys and cache keys
hold names, not secrets. A column or key whose rule keeps its value
gives no hint either, so that a core setting whose name holds a hint
word, such as require_name_email or admin_email_lifespan, keeps its
value; the fields inside such a value still give theirs.

## Serialized and JSON values

A swept value that WordPress reads as PHP-serialized is read whole:
each string in it is swept with its array key or object property as
its name, and each changed string's `s:` length is written again, in
bytes. A string that holds a serialized or JSON value of its own, as
WordPress writes some values twice, is read again, up to 16 levels
deep, and every length around it is written again. A value whose first
byte other than a space is `{` or `[` and that reads whole as JSON is
swept the same way, each string with its property name, and stays
valid JSON; a value that only looks like JSON is swept as text. Every
byte that the sweep does not change stays as it is.

A plugin can key an array by an email or an IP address, as a log of
failed logins does, or an object that `json_decode()` made and
WordPress serialized. So the string keys of a serialized array and the
property names of a serialized or JSON object go through the detectors
of emails, IP addresses, phone numbers, and tokens too, with no name
hint and no known user, and a changed key's `s:` length is written
again. Integer keys stay integers, and a private or protected
property keeps the class part of its name (`\0Class\0`, `\0*\0`). A
new key that would equal another key of its array or object, or that
PHP would read as an integer key, or a property name of a serialized
object that would be empty, takes a suffix `~2`, `~3`, and so on, so
that the value keeps its elements.

A swept value that starts like a serialized value and cannot be read
whole is emptied, so that nothing inside it leaks; a string inside a
JSON value that does so is emptied alone, and the JSON value keeps its
structure. The report counts each by table and key or column, as for a value that a rule
rewrites (see [Values inside PHP-serialized data](core.md#values-inside-php-serialized-data)).
WordPress reads an empty value as a missing one.

## What the sweep does not find

The sweep finds only what has a pattern or a known name. These stay as
they are, and the report's not-checked lines name the first three, the
hex and bit literals, and the last one:

- names, street addresses, and other personal data without a pattern
  inside text, such as a post, a comment in plugin data, or a form
  message, unless the whole value equals a known user's value or a
  name hint covers its field;
- the login, display name, or URL of a known user inside longer text;
- values in base64, compressed, or URL-encoded form (`jane%40mail.com`),
  and characters written as `\u` escapes in JSON that the sweep does
  not read as JSON, such as JSON inside a longer text or deeper than 16
  levels (`note: {"to":"jane\u0040mail.com"}`); in a value that reads
  whole as JSON, the escapes are decoded and swept;
- keys and passwords without a provider prefix that the Betterleaks
  rules know, such as the secrets of PayPal or reCAPTCHA, unless a name
  hint covers their field: no rule looks for random-looking strings,
  and hashes and nonces stay too;
- the keys of a serialized array and the property names of a JSON or
  serialized object under a secret hint, such as `live` or
  `user_tokens`: they keep their names, and only the detectors of
  emails, IP addresses, phone numbers, and tokens run on them, while
  every string value under the hint is emptied;
- phone numbers written as digits only, grouped in another way than
  their region writes them, or national numbers of a region outside
  the list above, unless a name hint covers their field;
- phone numbers with one point that read as a plain decimal number, when
  they are the whole value or part of a list of decimals: the Spanish
  `612.345678`, the Indian `98765.43210`, or a number that starts with
  its country code and no `+` (`1.2015550123`). Only the form of
  `333.1234567` is found there (see
  [What the sweep finds](#what-the-sweep-finds)), unless a name hint
  covers their field;
- in an image file name (see [Image file names](#image-file-names)):
  - a phone number whose last group, of 1 to 5 digits with no zero at its
    start, reads as the width of a pixel size, as in
    `201-555-1234x1024.jpg`, unless the number is written with `+`, with
    round brackets, or with square brackets;
  - a phone number that is joined to other digits, such as those of a
    pixel size or of a folder: `201-555-0123-1024x1024.jpg` and
    `2026/01/333-1234567.jpg` keep their number, but for the names where
    the sweep reads such numbers;
  - a phone number written as digits only, also under the name of an image
    size that holds a hint word;
- a value with no digit under a phone hint, such as a name in
  `billing_phone` or `N/A`: a phone hint replaces only the digits of a
  value, with a number of the same shape, so such a value stays as it
  is, as a flag such as `on` under a `phone` key does;
- the letters outside ASCII at the start of an email's name: in
  `jörg@mail.de`, the address from `rg` on is replaced, and `jö`
  stays;
- email addresses with a domain in letters outside ASCII
  (`jo@müller.de`);
- hex and bit literals (`0x...`, `b'...'`), such as a blob that
  `mysqldump --hex-blob` or phpMyAdmin writes as hex: kept as they are,
  and emptied with `--strict` in a column that no rule names (in a
  `PRIMARY KEY` or `UNIQUE` key, a value gets a filler of its own
  instead, or, in a column not of a string type, such as `bit`, the
  run stops);
- statements without rows, such as table definitions, triggers, and
  views.

In post content, titles, and excerpts, in widget text, in the arguments
of scheduled events (cron), in the theme settings, and in the tables,
keys, and columns of plugins and themes, names, street addresses, and
other text without a pattern stay as they are.

## What has no rules yet

Rules for other plugins and extensions are planned, not shipped. Until
then, a project config adds the rules of your own plugins and tables
(see [The project config](usage.md#the-project-config)). The packs have
no rules for:

- the data of plugins and themes other than WooCommerce, the five
  extensions that have packs (Subscriptions, Stripe, PayPal Payments,
  Memberships, and Bookings), and the five form plugins that have packs
  (Gravity Forms, WPForms, Contact Form 7 with Flamingo, Fluent Forms,
  and Ninja Forms), other gateways such as WooPayments, Square, and
  Braintree, Teams for Memberships, the paid form add-ons that the form
  packs do not name, and the forms of page builders such as Elementor,
  Divi, Oxygen, and Bricks included: their tables, and their keys that
  no rule names, get the sweep only, or are removed with `--strict`,
  unless your project config rules them;
- the JSON fields of plugins other than WooCommerce, its Subscriptions
  and Stripe extensions, and the five form plugins. Name hints apply to
  the JSON and serialized fields inside every swept value, a value that
  a rule keeps included (post content, kept options, and the `meta` of
  signups), so another plugin's merge tag under a hinted field name is
  emptied or replaced. The form packs name the fields of their
  notifications (see
  [The risk that stays with the form plugins](forms.md#the-risk-that-stays-with-the-form-plugins)).
