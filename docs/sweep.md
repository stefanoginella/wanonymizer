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
  [name hints](#name-hints) that those names hold, the
  [secret name](#secret-names-at-the-end-of-a-name) or
  [license name](#license-names-and-the-name-key) that ends them, or
  the [authorization header](#authorization-headers) that they name.

Sweeping replaces what a detector recognises and keeps every other
byte: nothing is removed because the sweep does not recognise it. Only
string values are swept: numbers, hex and bit literals, NULL, and a
whole date, datetime, or time value pass as they are, but for a name
hint, which comes first: a date under a secret or an address hint,
such as a birth date under `birth_date`, is emptied, and so is one under
a [secret name at the end of a name](#secret-names-at-the-end-of-a-name)
or under the name of an [authorization header](#authorization-headers).
Each replacement fits the length that its column declares in the dump's
`CREATE TABLE`: it is cut to fit, as in the users tables, or emptied where no form of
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
would empty, a secret or an address part under a name hint, a secret
under a [secret name](#secret-names-at-the-end-of-a-name), a
[license name](#license-names-and-the-name-key), or the name of an
[authorization header](#authorization-headers), a value
that is all token, or one whose replacement does not fit, gets a
distinct filler (16 lowercase letters and digits from the run key,
cut to the column's length) instead of an empty value. A token, the
credential of a header, or a secret in a link that is a part of a longer
value gets such a filler in its place there, so `https://k.it/?token=A`
and `https://k.it/?token=B` stay two values. A phone
number or an IP address whose replacement another value of such a
column already got is drawn again, an IPv4 address inside
`240.0.0.0/4`, and so is an email address written with `%40` when the
whole new value is the one of another original, as for
`jane%2Bshop%40mail.com` and `jane+shop%40mail.com`, two spellings of one
address. An address that the sweep keeps in such a column, one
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
[name hint](#name-hints), a
[secret name](#secret-names-at-the-end-of-a-name), or the name of an
[authorization header](#authorization-headers) covers, get their
replacement first, and so does a value with the form of a key under a
[license name](#license-names-and-the-name-key). In every other string, the detectors of keys and
tokens (with the credentials of authorization headers and the secrets in
links), emails, IP addresses, and phone numbers run in this order, and a
later one never reads inside what an earlier one found:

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
- The credential of an authorization header inside a text, such as a
  request log: it is cut out as a token is, and counted as one (see
  [Authorization headers](#authorization-headers)).
- The secrets in a link, such as the value of its parameter `token`: they
  are cut out as a token is, and counted as one (see
  [Secrets in links](#secrets-in-links)).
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
  an address at a domain such as `10x.vc` is one. An address written with
  `%40` for its `@`, as in a link, is replaced too (see
  [Email addresses written with %40](#email-addresses-written-with-40)).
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
  at `example.com`. A value that a rule keeps is not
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
property names of its JSON and serialized objects keep their names, as
field names such as live, smtp, and user_tokens do; only the value
detectors run on them, as on every key. A hint empties a secret or an address
part first. Then a value of a known user gets that user's
replacement, and then the other hints apply. An email or IP hint replaces its value also when it is an
address at example.com or 127.0.0.1, which the sweep keeps everywhere
else. A replacement that does not fit its column is emptied.

The word key alone is no hint: a cart, a form definition, and a list of
meta keys hold names and IDs under it, not secrets. Only directly inside
a license or settings group is a value with the form of a key emptied
under it (see [License names and the name key](#license-names-and-the-name-key)). A column or key whose rule keeps its value
gives no hint either, so that a core setting whose name holds a hint
word, such as require_name_email or admin_email_lifespan, keeps its
value; the fields inside such a value still give theirs.

## Secret names at the end of a name

Some secrets have a name that holds none of the hints above. The sweep
also reads the end of each name that it reads for a name hint, and
empties the value when the name ends with one of these names:

- The backup, recovery, and emergency codes of a two-factor login, the
  key of an authenticator app, and the link of its QR image:
  `backup_code`, `backup_codes`, `recovery_code`, `recovery_codes`,
  `emergency_codes`, `totp_key`, `totp_pending_key`, `two_factor_key`,
  `gauth_key`, `priv_key`, `2fa_qr`, `ga_qr_code`.
- The keys, licenses, and credentials of services and plugins:
  `service_key`, `potential_key`, `communication_key`,
  `communication_keys`, `nossl_key`, `activate_key`, `production_key`,
  `sandbox_key`, `transaction_key`, `signature_key`, `api_signature`,
  `merchant_key`, `consumer_key`, `oauth_key`, `encrypt_key`,
  `licence_key`, `lic_key`, `purchase_code`, `purchase_key`,
  `cron_job_key`, `accesskey`, `localkeys`, `encryptionphrase`,
  `cloudflare_key`, `protect_key`, `unblock_key`, `credentials`.

A name is split into words as for a name hint, and a number at its end is
an index here too. So `acme_backup_codes`, `acmeBackupCodes`, and
`backup_code_1` end with a name of the list, and so do `localKeys`,
`encryptionPhrase`, and `google2fa_qr`. These names count only at
the end: `acme_backup_codes_state` and `simba_tfa_priv_key_format` hold a
setting and keep their values. A public key is no secret, so `site_key`,
`public_key`, and `publishable_key` are not on the list and keep their
values, also inside a group with a name of this section, such as
`public_key` inside `credentials`. Inside a group with a password, secret,
token, or key hint of the section above, they are emptied.

Some plugins write a secret word together with the word before it, as in
`twiliotoken`, `clientsecret`, and `smtppassword`. A name whose last word
ends with one of these words is emptied too: `password`, `passwords`,
`passwd`, `pwd`, `pass`, `secret`, `secrets`, `token`, `tokens`, `apikey`,
`apikeys`, `secretkey`, `accesskey`, `privatekey`, `licensekey`,
`licencekey`, `encryptionkey`, `authkey`, `purchasecode`. These words and
names keep their values, because they end in such a word but hold no
secret: `bypass`, `compass`, `encompass`, `surpass`, `trespass`,
`overpass`, `underpass`, `lowpass`, `highpass`, `bandpass`, and the limits
and counters of language models, `maxtokens`, `mintokens`, `totaltokens`,
`inputtokens`, `outputtokens`, `prompttokens`, `completiontokens`,
`cachedtokens`, `reasoningtokens`, `maxinputtokens`, `maxoutputtokens`,
`maxtotaltokens`, `maxcompletiontokens`. The word `key` does not count when
it is joined to another word, as in `hotkey`. Here too
only the end counts: `clientsecret_id` keeps its value.

A flag under such a name stays: `yes`, `no`, `on`, `off`, `true`,
`false`, `0`, or `1`, in lower case and with nothing around it. It says
whether something is set or turned on, and nobody can log in with it.
Under a password, secret, token, or key hint of the section above, a flag
is emptied, also when a name of this section is in the same path.

As a secret hint does, such a name covers every string under it, lists
and nested arrays included, whatever hint a nearer name holds. The report
counts a value that it empties as it counts one under a name hint.

The sweep reads only strings. A code or a key that is stored as a number,
such as `48213907` in a column of the type `int` or as an integer in a
serialized or JSON value, stays under each of these names.

## License names and the name key

Under some names, plugins write a key in one place and a setting in
another: `acf_pro_license` can hold the license key, or a word such as
`valid`. Under these names the sweep empties only a value with the form
of a key:

- a name that ends in `license` or `licence`, such as `license`,
  `acme_licence`, or `acmeLicense`;
- the name `key` directly inside a group whose name ends in `settings` or
  holds `license` or `licence`, such as `acme_settings` or
  `acme_license_data`. The group is a column, a key of a table of keys
  such as an option, or a field of a serialized or JSON value. A column
  or key whose rule keeps its value is no such group.

A value has the form of a key when it is one piece of text without
spaces, and has 16 characters or more, or 8 or more with letters and
digits among them. Spaces and line ends around it do not count. These
values are no key, whatever their length:

- words joined by `_` or `-` with no digit, such as
  `no_activations_left`;
- a date or a time, such as `2026-12-31T23:59:59+00:00`,
  `2026/12/31-23:59`, or `Dec-31-2026`;
- a number, such as `1798675199`;
- a link, such as `https://example.com/license/7f3a9c2e`, also with no
  scheme (`example.com/license/7f3a9c2e`), with `\/` for each `/`, or
  percent-encoded once or more often;
- a path whose parts hold only small letters, digits, `-`, and `_`, such as
  `/my-account/licenses/page2`;
- an email address, which gets its replacement.

A value without the form of a key is swept as if its name were not on
this list. So `valid`, `lifetime`, a flag, and a text with spaces stay,
and an email or a token inside such a text is still replaced. A long
value that is no secret can have the form of a key, such as the name of
a software license with a version, `Apache-2.0`: it is emptied too.

As the name of a field, `key` counts nowhere else (for `key` in a link,
see [Secrets in links](#secrets-in-links)): it keeps its value inside
`acme_cart`, inside `acme_settings_page`, and inside `acme_cart` in
`acme_settings`, where another group is between the two. A license name
covers its own value only, not the fields inside it: `plan` inside
`acme_license` keeps its value. A position in a list, or a number as the
key of an array, is no name and no group: each value of a list under
`license` is read as the value of `license`, and `key` in each element of
a list under `acme_settings` counts as directly inside `acme_settings`. A
number at the end of a name is an index here too.

A value with the form of a key is emptied also when its own name or an
outer one holds a hint of another kind, such as an email. Any other value
follows that hint. Under a password, secret, token, or key hint, or a
[secret name at the end of a name](#secret-names-at-the-end-of-a-name),
anywhere in the path, the value is emptied as those sections say,
whatever its form. The report counts a value that is emptied here as it
counts one under a name hint.

## Authorization headers

The header of an HTTP request that holds its password or token has one
of these names: `Authorization`, `Proxy-Authorization`, or, as PHP and the
web server write them, `HTTP_AUTHORIZATION`, `HTTP_PROXY_AUTHORIZATION`, or
`REDIRECT_HTTP_AUTHORIZATION`. The sweep reads these names in any case, and
only as a whole name: the fields of a payment, such as
`authorization_code` and `payment_authorization`, keep their values.

A column, key, or field with such a name is emptied, with every string
under it. A flag there stays, and the report counts the value, as for a
[secret name at the end of a name](#secret-names-at-the-end-of-a-name).

In a text, such as a log or a post, the credential after such a name is
cut out, and the rest of the text stays. The sweep finds it in these
forms:

- a line of a request, or a part of one:
  `Authorization: Bearer 7f3a9c2e` becomes `Authorization: Bearer `, also
  with quotes around the header, as in a `curl` command, with `=` for the
  `:`, and in a percent-encoded text;
- JSON inside a text: `{"Authorization":"Basic dTpw"}` becomes
  `{"Authorization":"Basic "}`, also with a list of values, over several
  lines, as a pair whose first key is `name`, `key`, or `header`
  (`{"name":"Authorization","value":"Basic dTpw"}`), and when the quotes
  are escaped (`\"` or `\u0022`);
- an array as PHP prints it: `[HTTP_AUTHORIZATION] => Basic dTpw`, also as
  `var_dump()` and `var_export()` write it, and serialized data inside a
  text;
- a call in code that sets a header by its name, such as
  `setRequestHeader("Authorization", "Basic dTpw")` or `headers.set(...)`:
  the name of the call holds `header`, or it is `set`, `append`, or `add`;
- HTML: with tags around the name, the scheme, or the value, with `&quot;`
  or `&#039;` for a quote, with the value in the next cell of a table
  (`<th>Authorization</th><td>Basic dTpw</td>`) or in the `<dd>` after its
  `<dt>`, and in an XML tag of that name.

In any other form, such as a heading before a paragraph, another call, or
another pair of name and value, the name alone does not say that a
credential comes. There the sweep cuts text only after one of the schemes
below, and only a word that can be a secret (see below) or a list of
parameters. So `<h2>Authorization</h2><p>Basic authentication is easy</p>`,
a shortcode after such a heading, and `__( 'Authorization', 'acme-shop' )`
stay.

A variable or a call in code, in PHP and in JavaScript, is no credential
and stays, with the scheme before it: `'Bearer ' . $token`,
`"Bearer $token"`, `` `Bearer ${token}` ``, `{'Authorization': token}`, and
`headers.Authorization = getToken()`. For the same reason, a value with no
quotes after a name in quotes stays, but for a word that can be a secret
after one of the schemes. A placeholder such as `{token}` or `<token>`
after a scheme stays too. A name with no quotes in a script can hide a
secret: in `{Authorization: opensesamePlease}`, the sweep reads the value
as a variable.

How much of the text is the credential depends on what comes before it:

- After one of these schemes, which stay, it is the next word, or the text
  in quotes: Basic, Bearer, Digest, Negotiate, NTLM, OAuth, Token, ApiKey,
  Hawk, AWS, and AWS4-HMAC-SHA256. Where it is a list of parameters, as in
  `Digest username="...", response="..."`, the whole list is cut out, also
  over folded lines, and where a parameter is empty (`opaque=,`). A list of
  parameters is cut out after any other scheme too. A second credential
  after a comma counts as the first one does.
- With no such scheme, the whole value is cut out where it stands in
  quotes, in a list, or after a name in quotes or brackets, as in
  `{"Authorization":"open sesame"}`. A flag, a number, `null`, a link, and a
  variable stay. A text in braces or square brackets inside quotes is a
  credential (`"{7F3A-9C2E}"`), and an object or a list with no quotes
  around it is none.
- With no such scheme in a plain text, such as `Authorization: 7f3a9c2e`,
  only a word that can be a secret is cut out: one of more than 3
  characters with letters and digits, with a capital after its first
  letter, or of 16 letters or more. It can stand in braces:
  `Authorization: {7F3A-9C2E}`. The sweep looks for it up to the first
  mark, such as a full stop, and behind no more than 3 other words. So
  `Authorization: pending` and `Authorization: approved (ID 4821)` stay, and
  so does a password of small letters only, such as
  `Authorization: opensesame`.

Right after a `?`, `&`, or `#`, also written as `&amp;` or percent-encoded,
the name with a `=` right after it is a parameter of a link, which is read
as [Secrets in links](#secrets-in-links) says. With a `:` or a `=>`, it is a
header there too.

## Secrets in links

A link can hold a secret, such as the license key in the update link of a
plugin, or the token of a login link in a log. The sweep empties four
parts of a link, in every value that it reads as text, posts and logs
included:

- the value of a parameter with a secret name:
  `https://example.com/?token=7f3a9c2e&v=2` becomes
  `https://example.com/?token=&v=2`. A name is secret by the rules for the
  name of a field: it holds a password, secret, token, or key hint of
  [Name hints](#name-hints), it ends with a
  [secret name](#secret-names-at-the-end-of-a-name), it is the name of an
  [authorization header](#authorization-headers), or it ends in `license`
  or `licence`. Here a license name empties every value, whatever its
  form. In `data[token]`, the name is `token` inside `data`. After a scheme
  and a space, as in `?authorization=Basic dTpw`, the next word is emptied
  too, also where a percent-encoded link has a `+` for the space;
- the value of `key` inside a license or settings group, such as
  `license[key]`, when it has the
  [form of a key](#license-names-and-the-name-key);
- the value of the parameter `key`, when the same link has a parameter with
  an email name, such as `email` or `user_email`;
- the part of the path after `package_download/`.

The rest of the link stays, such as its domain, its other parameters, and
its fragment. A flag (`yes`, `no`, `on`, `off`, `true`, `false`, `0`, or
`1`) stays, and so does a parameter whose name names a setting, such as
`token_type` or `license_id`. The `secret` that WordPress adds to an
embedded post stays too, as the post's frame and its script need the same
value: 10 letters and digits after `#?secret=`, right after an address that
ends in `/embed/`, `/embed`, or `embed=true`, or after the parameters of such
an address (`/embed/?lang=de#?secret=`). A link that needs its secret
no longer works in the copy.

The sweep reads a link in these forms:

- alone, or inside a text, HTML, or JSON inside a text, also with `&amp;`,
  `&#038;`, or `\u0026` for each `&`, and with `\/` for each `/`;
- percent-encoded, alone or in a parameter of another link, also encoded
  more than once, up to 16 times:
  `https%3A%2F%2Fexample.com%2F%3Ftoken%3D7f3a9c2e` becomes
  `https%3A%2F%2Fexample.com%2F%3Ftoken%3D`;
- with parameters after its `#`, as in `#access_token=7f3a9c2e`;
- without a domain, as in a log of requests: `GET /wp-json/x?token=7f3a9c2e`.
  The text before the `?` or the `#` then holds a `/`, ends in `.php`, or is
  empty;
- with a domain but no scheme and no `/`: `updates.example.com?token=7f3a9c2e`.
  Code can look the same, such as `this.state?token=a:b` in a script: it
  then loses the text after the `=`. Code with a property after the `?`,
  such as `e.id?t.token=a:b`, stays.

A `;` between two parameters is read as an `&` is, but only after a name
and its value (`?v=2;token=7f3a`): in a script, as in `a/b?c:d;token=e`, it
ends a statement. It ends no value: `?token=7f3a;v=2` becomes `?token=`. A
value ends at the next `&` or `#`, or where the link ends: at a space, a `"`,
a `` ` ``, `<`, or `>`, each also percent-encoded in a percent-encoded link or
written as an HTML entity. An apostrophe that stands right before the link
ends it too, as in `load('https://example.com/?token=7f3a'+id)`, when no
letter, digit, or parameter comes right after it. Any other apostrophe, and
each mark outside ASCII such as `–` or `&#8217;`, is a part of the link, so
`q=dogs'%20bowl&token=x` is one link. It ends the link only before a space,
the end, `"`, `<`, `>`, or closing punctuation, such as `,` or `)`.

Punctuation at the end of a link in a text stays:

- the marks `.`, `,`, `;`, `:`, `!`, and `?` before a space or the end, but
  not where the link is the whole value: a mark at its end can be a part of
  a password;
- a closing bracket that only such marks follow, or that closes a bracket
  of the text before the link, with the text after it, as in
  `[button link=https://example.com/?token=7f3a]Read more[/button]`. Any
  other closing bracket is a part of the value.

## Email addresses written with %40

In the parameters of a link, the `@` of an email address is often written
as `%40`. The sweep finds such an address in every value that it reads:
alone, in a text, and in a plain or a percent-encoded link. It becomes the
replacement of the same address written with `@`, and its `@` is written
as `%40` again: when `jane@mail.com` becomes `ann.lee.x7k2@example.com`,
`https://example.com/?user=jane%40mail.com&v=2` becomes
`https://example.com/?user=ann.lee.x7k2%40example.com&v=2`.

- An address in a link inside another link can be encoded more than once.
  `%2540` is read as `%40` is, and written again as `%2540`.
- The name of the address can hold encoded characters of its own:
  `jane%2Bshop%40mail.com` is `jane+shop@mail.com`. The dots and hyphens of
  its domain can be encoded too: `jane%40mail%2Ecom`. The escape of a
  character that the sweep does not read as a part of a name, such as
  `%3D` (`=`), `%26` (`&`), or `%20` (a space), is not a part of the
  address, and it stays.
- A `+` before the address is read as a part of its name, also where it
  stands for a space: in `?text=to+jane%40mail.com`, the whole of
  `to+jane%40mail.com` is replaced, by another address than the one that
  `jane@mail.com` gets.
- Where an address with a plain `@` comes right before a `%40`, as in
  `jane@mail.com%40example.com`, the address with the `@` is replaced.
- The addresses and image names that stay when they are written with `@`
  stay here too, such as `jane%40example.com` and `logo%402x.png`. An entry
  of the never list that is written with `@` also keeps the address written
  with `%40`.
- Under an email hint, and for the email of a known user, a whole value
  written with `%40` gets the replacement of the same value written with
  `@`, also written with `%40`.

The report counts such an address as an email.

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
- values in base64, compressed, or URL-encoded form, such as the phone
  number `%2B1%20202-555-0199`, but for the
  [secrets in a percent-encoded link](#secrets-in-links) and the
  [email addresses written with `%40`](#email-addresses-written-with-40),
  and characters written as `\u` escapes in JSON that the sweep does
  not read as JSON, such as JSON inside a longer text or deeper than 16
  levels (`note: {"to":"jane\u0040mail.com"}`); in a value that reads
  whole as JSON, the escapes are decoded and swept;
- keys and passwords without a provider prefix that the Betterleaks
  rules know, such as the secrets of PayPal or reCAPTCHA, unless a name
  hint or a [secret name](#secret-names-at-the-end-of-a-name) covers
  their field, they have the form of a key under a
  [license name](#license-names-and-the-name-key), they come after the
  name of an [authorization header](#authorization-headers), or they are
  one of the [secrets in links](#secrets-in-links): no rule looks for
  random-looking strings, and hashes and nonces stay too;
- a secret in another part of a link than
  [those above](#secrets-in-links), such as its path
  (`/reset/7f3a9c2e`), a parameter whose name says nothing (`k`), or `key`
  with no email parameter beside it, and one in parameters without a link
  before them, such as the body of a request
  (`action=login&token=7f3a9c2e`);
- a license key without the form of a key under a
  [license name](#license-names-and-the-name-key), such as one of digits
  only or of fewer than 8 characters;
- the credential of an authorization header that a text holds in another
  form than [those above](#authorization-headers), and, in a plain text and
  with no scheme before it, one of small letters only, of fewer than 16;
- a secret that is stored as a number, not as a string, such as a backup
  code in a column of the type `int`, under each name that empties a string;
- a flag, such as `yes` or `1`, under a
  [secret name at the end of a name](#secret-names-at-the-end-of-a-name)
  or the name of an [authorization header](#authorization-headers), or in
  a [link](#secrets-in-links);
- the keys of a serialized array and the property names of a JSON or
  serialized object under a secret hint or name, such as `live` or
  `user_tokens`: they keep their names, and only the detectors of
  emails, IP addresses, phone numbers, and tokens run on them, while
  every string value under the hint is emptied, and every one under the
  name, but for a flag;
- phone numbers written as digits only, grouped in another way than
  their region writes them, or national numbers of a region outside
  the list above, unless a name hint covers their field;
- a value with no digit under a phone hint, such as a name in
  `billing_phone` or `N/A`: a phone hint replaces only the digits of a
  value, with a number of the same shape, so such a value stays as it
  is, as a flag such as `on` under a `phone` key does;
- the letters outside ASCII at the start of an email's name: in
  `jörg@mail.de`, the address from `rg` on is replaced, and `jö`
  stays, also in `j%C3%B6rg%40mail.de`, where `j%C3%B6` stays;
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
