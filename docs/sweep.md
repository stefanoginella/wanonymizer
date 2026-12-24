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

A flag, a setting word, a short number, a placeholder, or the name of an
address header that stays under a name hint (see
[Name hints](#name-hints)) counts as taken in such a column too: no later
filler and no later phone number equals it. When an earlier filler
or phone number of the run already equals it, the value does not stay: it
gets a replacement, or a filler where that one does not fit, and it is
counted. This happens only with a filler in a column as short as the
value, such as `no` in a `char(2)`, or with `0` and `1` under a phone
hint. A flag with no digit under a phone hint, such as `no`, stays there
also when a filler equals it, as that hint replaces only digits, unless it
equals the login or another value of a known user.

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
  name of a high-density image, such as `logo@2x.png`, is no address;
  an address at a domain such as `10x.vc` is one.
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
- Values of known users: in a value that no rule names (a row of a
  table or key without a rule, a column that the pack does not name,
  and the fields inside them), a whole value equal to the login, email,
  display name, or URL of a user of a users table, compared without
  case (`jane doe` is `Jane Doe`), gets the new value that the user got
  for it, cut to its column's length as the users rules cut it: an
  email, a login, or a URL keeps its tag, and an email stays an address
  at `example.com`. A login or a display name that is a common word, such
  as `info`, is matched only in a field that names a user (see
  [Common words](#common-words)). A value that a rule keeps is not
  matched, so `siteurl` and `home` stay as they are when the first
  administrator's URL is the site's, as the WordPress installer sets
  it. Every user of the dump is known, as the first pass reads every
  users table (see
  [The first pass and the names](core.md#the-first-pass-and-the-names)). With
  `--prefix`, only the users tables of PREFIX count. A login or a name
  inside longer text is not matched: in `Hi Jane Doe`, it stays.

## Name hints

The sweep also reads the name of each column, key, or field that no
rule names: a column that the pack does not name, a key without a
rule, and an array key or property inside a swept serialized or JSON
value, one that a rule keeps included, such as a form's JSON in
post_content, a kept option, or the meta of signups. A name that holds one of the hints below, as whole words
anywhere in it (split at underscores, hyphens, dots, spaces, and case
changes, so that billing_phone, billingPhone, secret_key, and
address_line_1 hold a hint, and telephone_id holds no ip), gets that
kind's replacement, unless the value has the form of a setting (see
[below](#values-that-stay-under-a-hint)), is a setting of a form field
definition (see
[Settings of a form field definition](#settings-of-a-form-field-definition)),
or is the schedule of an event or the type of an image size (see
[Schedules of events and types of image sizes](#schedules-of-events-and-types-of-image-sizes)).
A name that names a setting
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
secret_key_only, default_address, and hide_address are emptied, and so
is acme_default_customer_address, which can hold a choice such as
geolocation. Only these stay there: a flag, such as the yes or no of
acme_registration_generate_password, the settings of a form
field definition, and the schedules and types of images of
[Schedules of events and types of image sizes](#schedules-of-events-and-types-of-image-sizes).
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

A hint on a column, key, or field covers every string under it,
unless a nearer name holds a hint of its own, or the string is a setting
of a form field definition, the schedule of an event, or the type of an
image size. No hint covers these three, a secret one included (see
[Settings of a form field definition](#settings-of-a-form-field-definition)
and
[Schedules of events and types of image sizes](#schedules-of-events-and-types-of-image-sizes)).
The rest of this section is about every other string. Under acme_phone_book,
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
part first, but for a flag. Then a value of a known user gets that user's
replacement, but for a flag, and for a common word in a field that names no
user (see [Common words](#common-words)). Then the other hints apply, also
to such a common word: info under contact_email gets a new address. An
email or IP hint replaces its value also when it is an address at
example.com or 127.0.0.1, which the sweep keeps everywhere else. A
replacement that does not fit its column is emptied.

The word key alone is no hint: the names of meta keys and cache keys
hold names, not secrets. A column or key whose rule keeps its value
gives no hint either, so that a core setting whose name holds a hint
word, such as require_name_email or admin_email_lifespan, keeps its
value; the fields inside such a value still give theirs.

### Values that stay under a hint

A value that has the form of a setting holds no personal data, and the
copy needs it. So it stays as it is, and the report does not count it,
when it is the whole value:

- under every hint, a secret and an address one included, a flag: yes,
  no, on, off, true, false, 0, or 1;
- under an email or IP hint only, a word of the list in
  [Setting words](#setting-words), such as weekly or none;
- under an email or IP hint only, a number of 1 to 5 digits, such as 7 or
  10234;
- under an email or IP hint only, a placeholder: one name in single or
  double braces, such as {admin_email} or {{admin_email}}. The name starts
  with a letter A to Z, in either case, and holds only such letters,
  digits, and the characters _ - . and :. It has at most 5 digits, no
  point between two digits, and no two colons in a row, so
  {v93.184.216.34}, {tel:3471234567}, {fe80::1}, and a hash with more than
  5 digits in braces do not stay. Nor does a placeholder in which a detector
  finds an email, an IP address, a phone number, or a key. Under an IP
  hint, a placeholder of 4 characters, such as {ab}, does not stay either,
  but for {ip}: it can be an IP address stored as 4 raw bytes;
- under an IP hint only, the name of a server variable or a request
  header that carries the visitor's address, such as REMOTE_ADDR,
  HTTP_X_REAL_IP, or X-Real-IP (see
  [Names of address headers](#names-of-address-headers)).

A flag and a setting word stay only in lower case and with no space
around them, as No and On are also surnames. Every other value under a
hint gets the replacement of its kind, which under a phone hint changes
only the digits: a longer number, a text that holds
such a form and more, and a placeholder in another form, such as
[your-email] or %email%. Only the settings of a form field definition,
the schedules of events, and the types of image sizes stay whatever
their form is (see
[Settings of a form field definition](#settings-of-a-form-field-definition)
and
[Schedules of events and types of image sizes](#schedules-of-events-and-types-of-image-sizes)).
A flag stays also when it equals the login or another value of a known
user, such as the login 1. A setting word, a short number, a placeholder,
or the name of an address header that equals such a value gets that user's
replacement first. A setting word that is also one of the
[common words](#common-words), such as default, gets it only in a field that
names a user: under an email or IP hint in any other field, it stays.

An IP address can be stored as 4 raw bytes, and these can be the same
bytes as a setting of 4 characters. Under an IP hint, such an address
stays when the setting is a flag, a setting word, a number, or {ip}:
49.50.51.52 is stored as the text 1234, and it stays. It is replaced when
the setting is any other placeholder: 123.97.98.125 is stored as the text
{ab} (see [What the sweep does not find](#what-the-sweep-does-not-find)).

## Setting words

Plugins store these words as the value of an option, also under a name
that holds an email or IP hint, such as a schedule under
acme_digest_email. So such a word stays as it is there, in lower case and
as the whole value (see
[Values that stay under a hint](#values-that-stay-under-a-hint)). None of
them is a given name or a surname of the name lists of the three locales,
and common logins and mailbox names, such as admin and info, are not on
the list.

- Schedules and units of time: `always`, `never`, `once`, `now`,
  `instant`, `instantly`, `immediate`, `immediately`, `manual`,
  `manually`, `automatic`, `automatically`, `realtime`, `real-time`,
  `hourly`, `twicedaily`, `twice_daily`, `daily`, `nightly`, `weekly`,
  `biweekly`, `fortnightly`, `monthly`, `quarterly`, `yearly`,
  `annually`, `seconds`, `minute`, `minutes`, `hour`, `hours`, `days`,
  `week`, `month`, `months`, `year`, `years`, `digest`,
  `summary`.
- Choices: `none`, `default`, `auto`, `custom`, `both`, `all`, `any`,
  `either`, `neither`, `inherit`, `global`, `local`, `same`, `optional`,
  `required`, `normal`, `standard`, `basic`, `advanced`, `simple`,
  `full`, `partial`, `minimal`, `compact`, `multiple`, `random`,
  `unknown`, `empty`, `null`, `undefined`, `primary`, `secondary`.
- States: `enable`, `enabled`, `disable`, `disabled`, `active`,
  `inactive`, `pending`, `scheduled`, `queued`, `processing`,
  `processed`, `sent`, `unsent`, `delivered`, `failed`, `success`,
  `error`, `draft`, `published`, `complete`, `completed`, `canceled`,
  `cancelled`, `expired`, `skipped`, `paused`, `stopped`, `running`,
  `open`, `closed`, `visible`, `hidden`, `show`, `hide`, `public`,
  `private`, `valid`, `invalid`.
- Formats and types: `html`, `plain`, `text`, `plaintext`, `plain_text`,
  `text/html`, `text/plain`, `multipart`, `multipart/alternative`,
  `markdown`, `json`, `xml`, `csv`, `pdf`, `inline`, `attachment`,
  `button`, `image`, `icon`, `logo`, `template`, `input`, `checkbox`,
  `radio`, `select`, `dropdown`, `textarea`, `number`, `string`,
  `boolean`, `url`, `ipv4`, `ipv6`.
- Delivery methods, their encryption, and modes: `smtp`, `sendmail`,
  `phpmail`, `wp_mail`, `webhook`, `queue`, `background`, `ssl`, `tls`,
  `starttls`, `live`, `sandbox`, `debug`, `strict`.
- Places in a page: `top`, `bottom`, `left`, `right`, `center`,
  `middle`, `before`, `after`, `above`, `below`, `header`, `footer`,
  `sidebar`, `popup`.
- Actions, and what a plugin does with an address: `send`, `skip`,
  `ignore`, `delete`, `keep`, `remove`, `replace`, `redirect`,
  `message`, `allow`, `deny`, `allowlist`, `blocklist`,
  `whitelist`, `blacklist`, `anonymize`, `anonymized`, `masked`,
  `hashed`, `geolocation`, `proxy`.

## Common words

A site often has a user whose login or display name is a common word, such
as info or marketing. Plugins store the same words as a setting: a type, a
state, or a choice. So where such a word is a login or a display name of a
user, a value that equals it, compared without case, gets the replacement
of that user only in a field that names a user. In every other field it is
no value of a known user and stays as it is, unless a name hint covers the
field (see [Name hints](#name-hints)).

A field names a user when its name holds one of these words, as a whole
word: user, users, username, usernames, login, logins, author, or authors.
A name is split into words as for a name hint, so post_author, acme_login,
and createdByUser name a user, and authority does not. Only the nearest
name counts, the one of the array key or property that holds the value: a
color under user_settings is a setting. A name that is a whole number, such
as the index in a list, does not count, and the next name around it does.
Where the run knows no name, as for a column that the dump does not name,
the value gets the replacement of the user.

In a key and value table without a rule, such as a plugin's table or the
postmeta table of another prefix in a run with --prefix, the key of the row
names the value too: in a row with the key user_login, a common word gets
the replacement of the user. This holds for these pairs of columns:
option_name and option_value, meta_key and meta_value, key and value, and
name and value, in any mix of capital and small letters, and only when the
key comes before the value in the row. Other columns can stand between the
two, also the key column of another pair. When the columns key and name
both come before the column value, it is enough that the key in one of the
two names a user. Inside a serialized or a JSON value, the nearest name
still decides: under the key user_login, a string of a list gets the
replacement, and a string named kind stays. The key gives the
value no name hint in these tables: only the name of its column does. The
options and sitemeta tables of another prefix are swept with the name of
the key instead, for the name hints too (see the start of this page).

These are the common words. None of them is a given name or a surname of
the name lists of the three locales, so page, a surname there, is not on
the list. Three more names are left out: post, a surname in Dutch, sales,
one in Portuguese, and dev, a given name. So a login that is one of these
four is matched in the same fields as any other login. But some words of
the list, such as link, are also names of persons in other languages. A
login or a display name that is such a word stays in a field that names no
user.

- Roles in English: `admin`, `administrator`, `superadmin`, `sysadmin`,
  `root`, `webmaster`, `hostmaster`, `postmaster`, `owner`, `manager`,
  `editor`, `author`, `contributor`, `subscriber`, `customer`,
  `customers`, `client`, `clients`, `member`, `members`, `user`,
  `users`, `guest`, `guests`, `visitor`, `moderator`, `operator`,
  `developer`, `designer`, `photographer`, `publisher`, `assistant`,
  `secretary`, `treasurer`, `president`, `director`, `teacher`,
  `trainer`, `student`, `students`, `staff`, `team`, `agent`, `agency`,
  `partner`, `partners`, `supplier`, `suppliers`, `vendor`, `vendors`,
  `affiliate`, `volunteer`.
- Departments and mailboxes in English: `info`, `information`, `office`,
  `support`, `help`, `helpdesk`, `contact`, `contacts`, `hello`, `mail`,
  `mailbox`, `mailer`, `noreply`, `no-reply`, `newsletter`, `news`,
  `press`, `media`, `marketing`, `social`, `communication`, `community`,
  `service`, `services`, `reception`, `booking`, `bookings`,
  `reservation`, `reservations`, `events`, `orders`, `billing`,
  `invoice`, `invoices`, `accounting`, `accounts`, `finance`, `legal`,
  `privacy`, `security`, `jobs`, `hr`, `it`, `seo`, `administration`,
  `management`, `shop`, `store`, `webshop`, `warehouse`, `logistics`,
  `shipping`, `delivery`, `production`, `quality`, `education`,
  `school`, `library`, `company`, `business`, `studio`, `workshop`,
  `website`, `web`, `blog`.
- Types of content: `text`, `link`, `image`, `video`, `audio`,
  `gallery`, `file`, `files`, `document`, `documents`, `folder`,
  `category`, `categories`, `tag`, `tags`, `menu`, `widget`, `form`,
  `forms`, `title`, `content`, `comment`, `comments`, `product`,
  `products`, `order`, `coupon`, `cart`, `checkout`, `payment`,
  `payments`, `refund`, `subscription`, `membership`, `event`, `course`,
  `project`, `slider`, `popup`, `header`, `footer`, `sidebar`,
  `profile`, `dashboard`, `home`, `homepage`, `search`, `email`, `sms`,
  `phone`, `mobile`.
- States and choices: `default`, `custom`, `none`, `all`, `auto`,
  `automatic`, `manual`, `general`, `standard`, `basic`, `premium`,
  `free`, `trial`, `public`, `private`, `active`, `inactive`, `enabled`,
  `disabled`, `pending`, `draft`, `published`, `approved`, `spam`,
  `open`, `closed`, `new`, `daily`, `weekly`, `monthly`, `yearly`,
  `external`, `internal`, `local`, `global`, `primary`, `secondary`,
  `anonymous`, `unknown`, `other`.
- Settings and technical words: `error`, `warning`, `notice`, `success`,
  `debug`, `log`, `logs`, `login`, `logout`, `register`, `registration`,
  `account`, `settings`, `option`, `options`, `plugin`, `theme`,
  `template`, `module`, `system`, `server`, `database`, `backup`,
  `update`, `cron`, `cache`, `cookie`, `cookies`, `session`, `token`,
  `api`, `app`, `cms`, `crm`, `ftp`, `smtp`, `wordpress`, `woocommerce`,
  `test`, `tests`, `demo`, `example`, `staging`, `development`,
  `sandbox`, `temp`, `import`, `export`, `download`, `upload`.
- Italian: `amministrazione`, `amministratore`, `segreteria`,
  `segretaria`, `contabilita`, `contabilità`, `stampa`, `ufficio`,
  `ufficiostampa`, `redazione`, `direzione`, `direttore`, `vendite`,
  `acquisti`, `magazzino`, `spedizioni`, `logistica`, `produzione`,
  `qualita`, `qualità`, `sicurezza`, `assistenza`, `supporto`,
  `tecnico`, `commerciale`, `clienti`, `cliente`, `fornitori`,
  `fornitore`, `utente`, `utenti`, `ospite`, `formazione`, `docente`,
  `studenti`, `scuola`, `biblioteca`, `eventi`, `evento`,
  `prenotazioni`, `ordini`, `ordine`, `fatture`, `fatturazione`,
  `pagamenti`, `negozio`, `azienda`, `notizie`, `comunicazione`,
  `contatti`, `contatto`, `informazioni`, `collaboratore`, `presidente`,
  `gestione`, `autore`, `servizi`.
- Spanish: `administracion`, `administración`, `administrador`,
  `administradora`, `secretaria`, `contabilidad`, `facturacion`,
  `facturación`, `facturas`, `ventas`, `compras`, `pedidos`, `tienda`,
  `almacen`, `soporte`, `ayuda`, `clientes`, `proveedor`, `usuario`,
  `usuarios`, `invitado`, `redaccion`, `prensa`, `comunicacion`,
  `comunicación`, `noticias`, `contacto`, `correo`, `informacion`,
  `información`, `direccion`, `gerente`, `recepcion`, `reservas`,
  `eventos`, `formacion`, `formación`, `cursos`, `alumno`, `profesor`,
  `escuela`, `calidad`, `seguridad`, `empresa`, `sistemas`, `prueba`,
  `colaborador`, `autor`.
- French: `administrateur`, `administratrice`, `accueil`,
  `comptabilite`, `comptabilité`, `compta`, `facturation`, `factures`,
  `ventes`, `achats`, `commande`, `commandes`, `boutique`, `magasin`,
  `livraison`, `assistance`, `aide`, `fournisseur`, `membre`, `membres`,
  `utilisateur`, `redaction`, `rédaction`, `redacteur`, `presse`,
  `actualites`, `actualités`, `informations`, `direction`, `directeur`,
  `directrice`, `evenements`, `formation`, `etudiant`, `professeur`,
  `ecole`, `qualite`, `securite`, `atelier`, `association`, `mairie`,
  `informatique`, `recrutement`, `abonne`, `contributeur`, `auteur`,
  `gestion`, `gestionnaire`.
- German: `verwaltung`, `sekretariat`, `buchhaltung`, `rechnung`,
  `rechnungen`, `vertrieb`, `verkauf`, `einkauf`, `bestellungen`,
  `versand`, `kundendienst`, `kundenservice`, `kunden`, `mitglied`,
  `mitglieder`, `benutzer`, `redaktion`, `nachrichten`, `aktuelles`,
  `kontakt`, `leitung`, `geschaeftsfuehrung`, `geschäftsführung`,
  `empfang`, `reservierung`, `buchungen`, `veranstaltungen`,
  `ausbildung`, `schule`, `sicherheit`, `datenschutz`, `produktion`,
  `firma`, `technik`, `entwicklung`, `personal`, `vorstand`, `verein`,
  `hilfe`, `werbung`, `mitarbeiter`, `gemeinde`, `praxis`, `kanzlei`.
- Dutch: `beheer`, `beheerder`, `administratie`, `secretariaat`,
  `boekhouding`, `facturen`, `factuur`, `verkoop`, `inkoop`,
  `bestelling`, `bestellingen`, `webwinkel`, `magazijn`, `verzending`,
  `klantenservice`, `klanten`, `leden`, `gebruiker`, `gebruikers`,
  `redactie`, `nieuws`, `nieuwsbrief`, `informatie`, `directie`,
  `receptie`, `reserveringen`, `bedrijf`, `bestuur`, `vereniging`,
  `kantoor`, `medewerker`.
- Portuguese: `administracao`, `administração`, `contabilidade`,
  `faturamento`, `vendas`, `loja`, `suporte`, `ajuda`, `atendimento`,
  `fornecedor`, `utilizador`, `convidado`, `redacao`, `imprensa`,
  `comunicacao`, `comunicação`, `contato`, `direcao`, `diretoria`,
  `diretor`, `recepcao`, `formacao`, `aluno`, `professor`, `escola`,
  `qualidade`, `seguranca`, `teste`, `pagamentos`, `financeiro`,
  `comercial`, `cadastro`.

## Names of address headers

A site behind a proxy, a CDN, or a firewall gets the visitor's address in
a request header. A security, login, or firewall plugin stores the name
of the header to read, under a name such as ip_header. This name is a
setting and no address, so it stays as it is under an IP hint, as the
whole value (see
[Values that stay under a hint](#values-that-stay-under-a-hint)). An IP
address there is replaced, and so is a name in any other form than these
three:

- the name that PHP gives a request header in $_SERVER, such as
  HTTP_X_REAL_IP for X-Real-IP: each name that starts with HTTP_ and a
  capital letter and then holds only capital letters, digits, and _. There
  is no list of these names, as a plugin can store the name of any header
  that holds the address. A name in which a detector finds something, such as a phone
  number, does not stay;
- a server variable that is no request header, only as it is written here,
  in capital letters: `REMOTE_ADDR`, the address of the connection, and
  `SUCURI_RIP`, which the firewall of Sucuri sets;
- a request header of the list below, in any mix of capital and small
  letters, such as x-real-ip, as the name of a header has no case. Another
  name with hyphens is replaced, as Anna-Maria has the same form.

These are the request headers:

- Common names: `X-Forwarded-For`, `X-Forwarded`, `Forwarded-For`,
  `Forwarded`, `X-Original-Forwarded-For`, `X-Real-IP`, `Client-IP`,
  `X-Client-IP`, `X-Cluster-Client-IP`, `True-Client-IP`.
- Names of one CDN, host, or firewall: `CF-Connecting-IP`,
  `CF-Connecting-IPv6`, `Fastly-Client-IP`, `CloudFront-Viewer-Address`,
  `Fly-Client-IP`, `DO-Connecting-IP`, `X-Vercel-Forwarded-For`,
  `X-Azure-ClientIP`, `X-Azure-SocketIP`, `X-Sucuri-ClientIP`,
  `Incap-Client-IP`.

An IPv6 address can be stored as 16 raw bytes, and some of these names,
such as CF-Connecting-IP, have 16 characters. No public address has the
same bytes as such a name: public IPv6 addresses start with 2 or 3 in
hexadecimal, and these names, which start with a letter, would start with
4, 5, 6, or 7. No name in one of the three forms has 4 characters, the
length of an IPv4 address in raw bytes.

## Settings of a form field definition

A plugin that edits the fields of a checkout, a registration, or another
form stores each field as an array of settings, often under the field's
name, such as billing_email or account_password. That name holds a hint,
but the settings are no personal data, and the form in the copy needs
them. So in a serialized or a JSON value, a string stays under every name
hint, a secret and an address one included, when both of these are true:

- its name is on the list below, written in the same way, with the same
  capital and small letters;
- the array or object that holds it is a form field definition: it has a
  type or a label, and also a required flag, a placeholder, or a
  validation. The order of these names does not matter. Only the nearest
  array or object counts: a label beside a definition, or in an array of
  its own inside it, still gets the replacement of the hint.

These are the settings that stay:

- What the field is: `type`, `metakey`.
- The texts around it: `label`, `placeholder`, `help`, `prepend`,
  `append`.
- What the form checks: `required`, `is_required`, `isRequired`,
  `validate`, `validation`, `validation_rules`, `minlength`,
  `maxlength`, `min_chars`, `max_chars`.
- Its place and its look: `position`, `priority`, `in_row`,
  `in_sub_row`, `in_column`, `in_group`, `class`, `label_class`,
  `input_class`, `cssready`, `layout`, `icon`.
- How the browser fills it, and how the site prints its value:
  `autocomplete`, `display_format`, `return_format`.

The first three names of the third group are the required flags, and the
next three are the validations. The value of such a flag does not matter:
a field that is not required has a required flag too.

When a setting of the list holds a list, as WooCommerce stores the
validations and the CSS classes of a checkout field, each string of that
list stays too. A list is an array whose keys are all integers. The same
holds when the setting holds the list as text, serialized or JSON, such as
the text ["form-row-wide"] in class. The strings of a list inside that
list, and those of an array with names of its own, get the replacement of
the hint, also when they are stored as text.

Every other string of a definition gets the replacement of the hint: the
default value, the options of a choice field, and each name that is not
on the list. Only a value that the hint leaves in every place stays there
too, such as a default value that is a flag, or one that is a setting word
under an email or IP hint (see
[Values that stay under a hint](#values-that-stay-under-a-hint)). Some of
the names that are not on the list are settings too, such as the name, the
title, the description, and the instructions of a field, but in other
data they can hold what a person typed.

A setting that stays is swept as a value under a name with no hint. So an
email address, a phone number, a public IP address, or a key that the site
owner typed in a label is still replaced or cut out. What no detector
finds stays, also under a phone or an email hint: a phone number in digits
only, and an email address at a domain in letters outside ASCII. A whole
value that equals a value of a known user gets that user's replacement, but
for a flag under a hint and a [common word](#common-words). In a value that
a rule keeps, no known user is matched, so a setting that equals such a
value stays there.

## Schedules of events and types of image sizes

In two kinds of values of WordPress, a developer chose the names around a
setting: the name of a hook, such as `acme_send_email`, and the name of an
image size, such as `acme_email_header`. Such a name can hold a hint word,
but it says nothing of the setting, and WordPress needs the setting to run
the event or to show the image. So these strings stay under every name
hint, a secret and an address one included:

- the `schedule` of each event in the option `cron`, such as `daily` or a
  schedule of the site's own. An event sits under a time, a hook, and the
  digest of its arguments (32 hexadecimal digits). Its arguments, `args`,
  still get the replacement of the hint, also one that is named
  `schedule`, but for a value that the hint leaves in every place, such as
  a flag (see
  [Values that stay under a hint](#values-that-stay-under-a-hint));
- the `mime-type` of each image size, such as `image/jpeg`, in two
  postmeta keys: in `_wp_attachment_metadata`, the sizes under `sizes`,
  and in `_wp_attachment_backup_sizes`, the sizes that an image had before
  an edit in WordPress. Every other string of a size still gets the
  replacement of the hint, but for the same values.

This holds only in a serialized value, as WordPress stores these. It holds
in each table without a rule too, such as the options and postmeta tables
of another prefix in a run with `--prefix`, when the columns have the names
that WordPress gives them (`option_name` and `option_value`, or `meta_key`
and `meta_value`) and the key comes before the value in the row. The same
names in another option or another key get the replacement of the hint.

A string that stays here is swept as a value under a name with no hint, as
a setting of a form field definition is: the detectors still read it, and
in a table without a rule, a whole value that equals a value of a known
user gets that user's replacement, but for a flag under a hint and a
[common word](#common-words).

## Serialized and JSON values

A swept value that WordPress reads as PHP-serialized is read whole:
each string in it is swept with its array key or object property as
its name (see also
[Settings of a form field definition](#settings-of-a-form-field-definition)
and
[Schedules of events and types of image sizes](#schedules-of-events-and-types-of-image-sizes)),
and each changed string's `s:` length is written again, in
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
- a login or a display name that is one of the
  [common words](#common-words), such as `info` or `marketing`, in a field
  whose name does not name a user, such as `created_by` or `display_name`,
  and that no name hint covers. In some key and value tables, the key of
  the row is such a name too (see [Common words](#common-words));
- keys and passwords without a provider prefix that the Betterleaks
  rules know, such as the secrets of PayPal or reCAPTCHA, unless a name
  hint covers their field: no rule looks for random-looking strings,
  and hashes and nonces stay too;
- the keys of a serialized array and the property names of a JSON or
  serialized object under a secret hint, such as `live` or
  `user_tokens`: they keep their names, and only the detectors of
  emails, IP addresses, phone numbers, and tokens run on them, while
  every string value under the hint is emptied, but for a flag, a
  setting of a form field definition, the schedule of an event, and the
  type of an image size;
- phone numbers written as digits only, grouped in another way than
  their region writes them, or national numbers of a region outside
  the list above, unless a name hint covers their field;
- a value with no digit under a phone hint, such as a name in
  `billing_phone` or `N/A`: a phone hint replaces only the digits of a
  value, with a number of the same shape, so such a value stays as it
  is, as a flag such as `on` under a `phone` key does;
- a flag (`yes`, `no`, `on`, `off`, `true`, `false`, `0`, or `1`) under
  every name hint. It stays also when it is data, such as a password that
  is `1`;
- a value under an email or IP hint that has the form of a setting: a
  word of [Setting words](#setting-words), a number of 1 to 5 digits, or a
  placeholder such as `{admin_email}`. It stays also when it is data, such
  as a customer number of 5 digits in a field named `email`, or a name in
  braces with a point, `{ann.example}`;
- an IP address stored as 4 raw bytes, under an IP hint, when these bytes
  are also the text of a flag, a setting word, a number, or `{ip}`: `1234`
  is the address `49.50.51.52`, and `none` is `110.111.110.101`. The name
  of an address header, which stays under an IP hint too, never has the
  bytes of a public IP address (see
  [Names of address headers](#names-of-address-headers));
- the settings of a form field definition under a name hint, such as its
  label, its placeholder, and its CSS classes, but for what a detector
  finds in them and, outside of a value that a rule keeps, a known user's
  whole value. They stay also when the site owner typed a name, a
  password, a phone number in digits only, or an email address at a domain
  in letters outside ASCII there. The same goes for each
  array with these names that is no form field, such as an entry with a
  `type`, a `label`, and a `required` flag (see
  [Settings of a form field definition](#settings-of-a-form-field-definition));
- the schedule of an event and the type of an image size under a name
  hint, whatever they hold, but for what a detector finds in them and,
  outside of a value that a rule keeps, a known user's whole value (see
  [Schedules of events and types of image sizes](#schedules-of-events-and-types-of-image-sizes));
- the letters outside ASCII at the start of an email's name: in
  `jörg@mail.de`, the address from `rg` on is replaced, and `jö`
  stays;
- email addresses with a domain in letters outside ASCII
  (`jo@müller.de`), unless a name hint other than a phone one covers their
  field;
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
  signups). There, another plugin's merge tag that is a whole value in
  braces, such as `{admin_email}`, stays under an email or IP hint (see
  [Values that stay under a hint](#values-that-stay-under-a-hint)). Under a
  phone hint, only the digits of a merge tag change, so `{field_3}` gets
  another digit and `{admin_email}` stays. Under every other hint, a merge
  tag is emptied or replaced, and so is one in another form, or one with
  other text around it, under an email or IP hint, unless it is a setting
  of a form field definition (see
  [Settings of a form field definition](#settings-of-a-form-field-definition)).
  The form packs name the fields of their
  notifications (see
  [The risk that stays with the form plugins](forms.md#the-risk-that-stays-with-the-form-plugins)).
