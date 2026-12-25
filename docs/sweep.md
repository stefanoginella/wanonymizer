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
that is all token, one that
[cannot be read](#values-that-cannot-be-read), or one whose replacement
does not fit, gets a
distinct filler (16 lowercase letters and digits from the run key,
cut to the column's length) instead of an empty value. So does a value
with an IP address in a host name when the new address does not fit, and so
does a string inside a serialized or JSON value that cannot be read. A phone
number or an IP address whose replacement another value of such a
column already got is drawn again, an IPv4 address inside
`240.0.0.0/4`. A full, first, or last name that a name hint gives is
drawn again too when another value of the column already has it. Names
that differ only in case or accents count as equal there. A list holds
about 950 first names, so a value that finds no free name in 64 draws
gets a filler, and after that each other value of the column has one draw
only. The new value of a known user becomes a filler when another value of the
column already has it: with `--style synthetic`, the new login and the
new slug of one user are equal. An address that the sweep
keeps in such a column, one of `240.0.0.0/4` or of the documentation ranges, counts as taken: no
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
- Public IP addresses in a host name, written with a hyphen between all
  their parts, as an internet provider names the computer of a customer:
  `host-81-2-69-142.example.net` or `2a00-1450-4001-82a--200e.example.net`.
  Only the address changes, and the rest of the host name stays. The new
  address is the one that the plain address (`81.2.69.142`) gets in the
  run, also written with hyphens. For an IPv6 address, that is the plain
  address in its shortest form, in lower case. In a column of a `UNIQUE`
  key, another form of the same address, such as one with extra zeros,
  gets a new address of its own, so that the values stay distinct.
  - An IPv4 address is four numbers of 0 to 255. Extra zeros at the start
    of a number do not count: `081-002-069-142.example.net` gets the new
    address of `81.2.69.142`, written without extra zeros. A letter can
    come right before the address, as in
    `ip81-2-69-142.example.net`. When more than four numbers with hyphens
    come before the dot, the last four are the address: in
    `host-5-81-2-69-142.example.net`, the 5 stays.
  - An IPv6 address is eight groups of hex digits, or fewer groups with
    one double hyphen in the place of the double colon. Its first group
    has four digits. In the short form, that group also starts with 2 or
    3, as every public IPv6 address in use does, so words such as
    `a--b.example.com` stay.
  - A domain of two names or more must come right after the address.
    `host-81-2-69-142` and `host-81-2-69-142.lan` stay. A name can also
    hold `_` or a letter outside ASCII. A dot and a number can follow the
    domain (`81-2-69-142.example.net.51234`), and so can a hyphen and a
    word, as in the key `81-2-69-142.example.net-login`.
  - A domain does not end in a file type, so `photo-81-2-69-142.jpg` and
    `photo-81-2-69-142.min.webp` stay. An ending that is both a file type
    and the domain of a country, such as `.pl`, `.sh`, or `.md`, counts as
    a domain, and so does `.mobi`.
  - An address with hyphens and a plain address can share a number, as the
    81 in `1-2-3-81.2.69.142.example.net`. Then both are replaced: the plain
    address `81.2.69.142` gets its new address, and the numbers `1-2-3` become
    the first numbers of the new address of `1.2.3.81`.
  - The addresses that the sweep keeps in their plain form, such as
    private ones, stay here too. But the phone detector reads their digits,
    as a phone number before a domain can have the same form:
    `06-10-20-30-40.example.fr` and `010-20-30-40.example.it` hold a phone
    number. So a private address in a host name can change when a number or
    a time stands before it, as in `10:00:01 10-44-42-51.example.net`.
  - A value whose own name holds the word `version` is no exception here:
    a host name is no version number.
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
  display name, slug (`user_nicename`), or URL of a user of a users
  table, compared without case (`jane doe` is `Jane Doe`), gets the new
  value that the user got for it, cut to its column's length as the users rules cut it: an
  email, a login, a slug, or a URL keeps its tag, and an email stays an
  address at `example.com`. When a slug equals a login, an email, or a
  display name, of the same user or of another one, the value gets the
  new login, email, or display name. But when the name of its own column,
  key, or field holds the word nicename, as in `user_nicename`, a value
  that is a slug or a login gets the new slug. A value that a rule keeps is not
  matched, so `siteurl` and `home` stay as they are when the first
  administrator's URL is the site's, as the WordPress installer sets
  it. A rule also keeps the address of a page (`post_name`) and of a
  category (`slug`), so it stays when it equals the slug of a user. In the
  data of a plugin, a value of a column, a key, or a field named
  `post_name` is not matched with a slug either, as it is the address of a
  page. A field named `slug` is matched there, as plugins also store the
  slug of a user under this name. In a list, the name of the list counts as
  the name of the value. Every
  user of the dump is known, as the first pass reads every users table (see
  [The first pass and the names](core.md#the-first-pass-and-the-names)). With
  `--prefix`, only the users tables of PREFIX count. A login, a slug, or
  a name inside longer text is not matched: in `Hi Jane Doe`, it stays.
  The key of an array or an object is matched too, but only under a name
  of a user (see [Keys that are a value of a user](#keys-that-are-a-value-of-a-user)).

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

The sweep reads six hints apart from the others: f_name, l_name,
author_name, contact_no, user_name, and username. When a name holds one of
these six and another hint, the sweep first reads the name with the other
hints only, and the six are ordinary words there. If that gives a kind, it
is the kind of the name. So contact_no_address and
default_username_address are emptied, and full_name_contact_no gets a full
name. If the name is a setting in this first reading, the sweep reads it
again with the six hints only. So billing_address_f_name, whose last word
is name, gets a first name, and contact_email_author_name gets a full name.
A name that is a setting in both readings, such as username_email_label,
keeps its value. There is one exception: user_name and username come before
the hint of a phone number or an IP address, so phone_or_username gets the
replacement of a user name.

- Passwords, secrets, tokens, and API, license, and encryption keys,
  emptied: `password`, `passwords`, `passwd`, `pwd`, `pass`, `secret`,
  `secrets`, `token`, `tokens`, `api_key`, `api_keys`, `apikey`,
  `apitoken`, `accesstoken`, `secretkey`, `access_key`, `private_key`,
  `license_key`, `mail_key`, `encryption_key`, `auth_key`.
- Emails, the new address that the same address gets everywhere in the
  run: `email`, `e_mail`.
- User names, replaced by the form of the value: `user_name`,
  `username`. An email address gets the new address that the same
  address gets everywhere in the run. A text with a space between two
  words gets a new full name, also when it is a phone number with
  spaces. Every other value gets a new login, the one that the same
  login gets everywhere in the run. A value is an email address only
  when the email detector reads all of it as one address. Spaces at the
  start and the end of one word do not count as a part of it, and they
  stay.
- Phone numbers, a number of the same shape with other digits, also
  for a phone written as digits only; an email, a token, or an IP
  address in such a field gets the replacement that its detector
  gives: `phone`, `telephone`, `tel`, `contact_no`.
- IP addresses, an address of 240.0.0.0/4 or 2001:db8::/32, as in the
  comments; an address already in 240.0.0.0/4 or a documentation
  range stays as it is, as the detector keeps it: `ip`, `ipaddress`,
  `remote_addr`.
- Full names, a name of the style and the locale: `full_name`,
  `fullname`, `your_name`, `author_name`.
- First names: `first_name`, `firstname`, `given_name`, `f_name`.
- Last names: `last_name`, `lastname`, `surname`, `family_name`,
  `l_name`.
- Address parts and birth dates, emptied: `street`, `address`, `city`,
  `postcode`, `postal_code`, `zipcode`, `zip_code`, `birth_date`,
  `birthdate`, `birthday`, `date_of_birth`.

A hint on a column, key, or field covers every string under it,
unless a nearer name holds a hint of its own: under acme_phone_book,
first_name gets a first name and city is emptied, while a field with
no hint of its own takes the phone hint: its digits get a phone
number, and a value with no digit stays as it is. A nearer name with
no hint of its own, one that names a setting included, keeps the outer
hint: name under billing_address is emptied. A secret hint covers every
string under it, wherever it sits: each string of a serialized or JSON
value under it is emptied, and the value keeps its structure, lists
and nested arrays included. The keys of its serialized arrays and the
property names of its JSON and serialized objects take no hint, so
field names such as live, smtp, and user_tokens stay. These keys are swept
as every other key is (see
[Serialized and JSON values](#serialized-and-json-values)). A hint empties
a secret or an address part first. Then a value of a known user gets that user's
replacement, and then the other hints apply. An email, IP, or user name
hint replaces its value also when it is an address at example.com or
127.0.0.1, which the sweep keeps everywhere else. A replacement that
does not fit its column is emptied.

The word key alone is no hint: the names of meta keys and cache keys
hold names, not secrets. A column or key whose rule keeps its value
gives no hint either, so that a core setting whose name holds a hint
word, such as require_name_email or admin_email_lifespan, keeps its
value; the fields inside such a value still give theirs.

## Common words

A site often has a user whose login or display name is a common word, such
as customer or support. Plugins use the same words as the keys of an array:
the name of a role, a type, or a state. So a key that equals one of the
words below, compared without case, always stays, also when it is the login
or the display name of a user and a name around it names a user (see
[Keys that are a value of a user](#keys-that-are-a-value-of-a-user)).

The list is for keys only. A value that equals a common word still gets the
replacement of the user whose login or display name it is.

None of these words is a given name or a surname of the name lists of the
three locales, so page and sales, two surnames there, are not on the list.
Two more names are left out: post, a surname in Dutch, and dev, a given
name. But some words of the list, such as link, are also names
of persons in other languages. A login or a display name that is such a
word stays where it is a key.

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
property names of a serialized or JSON object are swept too. A key that
is a value of a user gets the new value of that user, but only under a
name of a user (see
[Keys that are a value of a user](#keys-that-are-a-value-of-a-user)).
Every other key goes through the detectors of emails, IP addresses, phone
numbers, and tokens. No name hint applies to a key. A changed key's `s:`
length is written again. An integer key stays, but for a login of 7 digits
or more under a name of a user, which becomes a string key. A private or protected
property keeps the class part of its name (`\0Class\0`, `\0*\0`). A
new key that would equal another key of its array or object, or that
PHP would read as an integer key, or a property name of a serialized
object that would be empty, takes a suffix `~2`, `~3`, and so on, so
that the value keeps its elements. Where the value has no room for the
suffix in its column, the new key is cut before it.

### Keys that are a value of a user

A plugin can also key an array by the login of a user, as a log of failed
logins does. A key gets the new value of a user when all of these are true:

- the whole key equals the login, email, display name, or slug of a user of
  a users table, compared without case. A key that equals the URL of a user
  stays;
- the names around the key name a user;
- the key is not on the list of [Common words](#common-words);
- no rule keeps the value that holds the key, and no rule names a field
  inside that value. In such a value, a string that equals a value of a
  user is not matched either.

The names around a key are the name with which the whole value is swept,
of its column or, in a table of keys, of its row's key, and the name of each
array key and property that holds the key. The key itself is not one of
them. A name is split into words as for a name hint. The sweep reads these
names from the nearest one to the farthest one:

- A name with the word role, roles, or capabilities names no user, so the
  key stays. This is so also when the same name holds a word of the next
  list, as in user_roles.
- A name with the word user, users, username, usernames, login, logins,
  author, or authors names a user, so the key changes.
- A name with none of these words decides nothing, and the sweep reads the
  next name. When no name is left, the key stays.

So `jane` in the array of the option `acme_login_log` gets the new login of
the user jane, also when the array sits under the key `today`. Under
`acme_counts`, `jane` stays. The login `shop_manager` stays in the array
`roles` of the option `acme_users`, and it changes in the array `users` of
the option `acme_roles`.

When PHP writes an array, it stores a key that is a whole number, such as a
login of only digits, as an integer. Such a key changes by the same
conditions when it has 7 digits or more, as a phone number has, and it
becomes a string key. A shorter integer key always stays: it can also be the
ID of a user or a place in a list, and a change could break the array. PHP
keeps three kinds of logins of digits as strings, so these change at any
length: one that starts with a zero, one that is too long for an integer,
and one that is a property name in JSON.

### Values that cannot be read

A swept value that starts like a serialized value and cannot be read
whole is emptied, so that nothing inside it leaks. One cause is a value
that was too long for its column: the database then stored only the first
part of it, such as the first 65,535 bytes in a `text` column.

A value starts like a serialized value when it begins with one of these
texts, with any numbers in them. Spaces and line ends before the text do
not count.

- `a:5:{` starts an array.
- `O:8:"` and `C:8:"` start an object. The run cannot read an object that
  starts with `C:`, so it empties such a value also when it is whole.
- `s:12:"` starts a string.

The value is emptied at any length, wherever it is cut, and also when more
text comes after its end. In a column of a `PRIMARY KEY` or a `UNIQUE` key,
the value gets a filler instead, so that two such values stay distinct, and
the report counts it as an emptied one. A post that begins with exactly one of these
texts is emptied too. A text that only resembles one of them, such as `a:5`
or `s: note`, is swept as text. A value that WordPress takes for a
serialized one by its first and last characters, such as `d:1.2.3;`, is
emptied too when it cannot be read whole.

A string inside a serialized or JSON value is emptied alone when it starts
like a serialized value and cannot be read whole. In a column of a `PRIMARY
KEY` or a `UNIQUE` key, the string gets a filler instead, as a whole value
does. The value around it keeps its structure, its other strings are swept,
and each `s:` length around the string is written again.

The report counts each emptied value and string by table and key or
column, as for a value that a rule rewrites (see
[Values inside PHP-serialized data](core.md#values-inside-php-serialized-data)).
WordPress reads an empty value as a missing one.

## What the sweep does not find

The sweep finds only what has a pattern or a known name. These stay as
they are, and the report's not-checked lines name the first three, the
hex and bit literals, and the last one:

- names, street addresses, and other personal data without a pattern
  inside text, such as a post, a comment in plugin data, or a form
  message, unless the whole value equals a known user's value or a
  name hint covers its field;
- the login, display name, slug, or URL of a known user inside longer
  text;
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
  `user_tokens`: a key takes no name hint, so it stays unless it is a value
  of a user or a detector finds something in it (see
  [Serialized and JSON values](#serialized-and-json-values)), while
  every string value under the hint is emptied;
- a key that is the login, email, display name, or slug of a user, when no
  name around it names a user, when it is a common word, or when PHP stores
  it as an integer of fewer than 7 digits (see
  [Keys that are a value of a user](#keys-that-are-a-value-of-a-user)). An
  email that a detector finds is replaced in every key;
- a string or a key that is the login, display name, slug, or URL of a user,
  in a value that a rule keeps or in which a rule names a field, unless a
  name hint covers the string;
- the slug of a user under the name `post_name`, which holds the address of
  a page;
- phone numbers written as digits only, grouped in another way than
  their region writes them, or national numbers of a region outside
  the list above, unless a name hint covers their field;
- a value with no digit under a phone hint, such as a name in
  `billing_phone` or `N/A`: a phone hint replaces only the digits of a
  value, with a number of the same shape, so such a value stays as it
  is, as a flag such as `on` under a `phone` key does;
- the letters outside ASCII at the start of an email's name: in
  `jörg@mail.de`, the address from `rg` on is replaced, and `jö`
  stays;
- email addresses with a domain in letters outside ASCII
  (`jo@müller.de`);
- an IP address in a host name in another form than the one with hyphens
  between all its parts (see [What the sweep finds](#what-the-sweep-finds)):
  as 8 hex digits (`5102458e.example.net`), as 12 digits
  (`081002069142.example.net`), or with a word between the address and
  the first dot (`81-2-69-142-dsl.example.net`). Some providers write the
  four numbers in reverse order. The sweep reads them as they are written,
  so such an address stays when it then looks like a private one or like one
  of the ranges that the sweep keeps: `240-69-2-81.dsl.example.net` stands for
  `81.2.69.240`. An address also stays in
  a file name that starts with a host name, such as
  `81-2-69-142.example.net.log`;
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
