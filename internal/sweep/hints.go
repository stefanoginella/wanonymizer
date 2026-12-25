package sweep

import (
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// hintKind is what a name hint says that a field holds (D-04). A name
// that holds the hints of several kinds gets the kind that comes first
// here: a secret before an email, an email before an address part. Only
// hintEndSecret stands outside this order: nameKind puts it before every
// kind but hintSecret.
type hintKind uint8

const (
	hintSecret    hintKind = iota // a password, secret, token, or API key: emptied
	hintEmail                     // the email rule's replacement
	hintPhone                     // a number of D-06
	hintIP                        // the IP rule's replacement (M-003 D-07, M-010 D-01)
	hintFullName                  // a first and last name of the style and locale, in the value's charset by Field.Name
	hintFirstName                 // a first name of the style and locale, in the value's charset by Field.Name
	hintLastName                  // a last name of the style and locale, in the value's charset by Field.Name
	hintAddress                   // a part of a postal address or a birth date: emptied
	hintEndSecret                 // a secret by endNames, joinedSecrets, or authNames: emptied, but for a flag
)

// nameHints is the name-hint list of D-04, the one that docs/sweep.md
// prints. A hint matches a name that holds its words (see words) as a
// run of whole words, unless the name names a setting (setting, D-32),
// so that a setting such as email_type or force_from_email keeps its
// value; the bare word key is no hint (D-16), but see holdsKeyName.
var nameHints = [...]struct {
	name string
	kind hintKind
}{
	{"password", hintSecret},
	{"passwords", hintSecret},
	{"passwd", hintSecret},
	{"pwd", hintSecret},
	{"pass", hintSecret},
	{"secret", hintSecret},
	{"secrets", hintSecret},
	{"token", hintSecret},
	{"tokens", hintSecret},
	{"api_key", hintSecret},
	{"api_keys", hintSecret},
	{"apikey", hintSecret},
	{"apitoken", hintSecret},
	{"accesstoken", hintSecret},
	{"secretkey", hintSecret},
	{"access_key", hintSecret},
	{"private_key", hintSecret},
	{"license_key", hintSecret},
	{"mail_key", hintSecret},
	{"encryption_key", hintSecret},
	{"auth_key", hintSecret},
	{"email", hintEmail},
	{"e_mail", hintEmail},
	{"phone", hintPhone},
	{"telephone", hintPhone},
	{"tel", hintPhone},
	{"ip", hintIP},
	{"ipaddress", hintIP},
	{"remote_addr", hintIP},
	{"full_name", hintFullName},
	{"fullname", hintFullName},
	{"your_name", hintFullName},
	{"first_name", hintFirstName},
	{"firstname", hintFirstName},
	{"given_name", hintFirstName},
	{"last_name", hintLastName},
	{"lastname", hintLastName},
	{"surname", hintLastName},
	{"family_name", hintLastName},
	{"street", hintAddress},
	{"address", hintAddress},
	{"city", hintAddress},
	{"postcode", hintAddress},
	{"postal_code", hintAddress},
	{"zipcode", hintAddress},
	{"zip_code", hintAddress},
	{"birth_date", hintAddress},
	{"birthdate", hintAddress},
	{"birthday", hintAddress},
	{"date_of_birth", hintAddress},
}

// hintWords holds the words of each name hint, in the order of
// nameHints.
var hintWords = func() [len(nameHints)][]string {
	var w [len(nameHints)][]string
	for i, h := range nameHints {
		w[i] = strings.Split(h.name, "_")
	}
	return w
}()

// endNames are the secret names that count only at the end of a name
// (Q-020 D-04), so that simba_tfa_priv_key_format keeps its setting, and
// under which a flag stays (Q-020 D-01). docs/sweep.md prints the same
// list. accesskey is also one of joinedSecrets: here it is one of the
// names of Q-020 D-06, there it counts after another word.
var endNames = [...]string{
	// The codes and the keys of a two-factor login.
	"backup_code", "backup_codes", "recovery_code", "recovery_codes",
	"emergency_codes", "totp_key", "totp_pending_key", "two_factor_key",
	"gauth_key", "priv_key", "2fa_qr", "ga_qr_code",
	// The keys and the licenses of services and plugins (Q-020 D-06).
	"service_key", "potential_key", "communication_key",
	"communication_keys", "nossl_key", "activate_key", "production_key",
	"sandbox_key", "transaction_key", "signature_key", "api_signature",
	"merchant_key", "consumer_key", "oauth_key", "encrypt_key",
	"licence_key", "lic_key", "purchase_code", "purchase_key",
	"cron_job_key", "accesskey", "localkeys", "encryptionphrase",
	"cloudflare_key", "protect_key", "unblock_key", "credentials",
}

// publicKeys are the names of a key that is no secret. At the end of a
// name they keep its value also inside a group whose name is one of
// endNames, joinedSecrets, or authNames.
var publicKeys = [][]string{{"site", "key"}, {"public", "key"}, {"publishable", "key"}}

// endWords holds the words of each of endNames by the last of them, also
// as words splits the name in capitals where that differs: 2FA_QR is 2,
// fa, qr. The names of two words that endNames writes together count with
// a capital between them too: localKeys.
var endWords = func() map[string][][]string {
	out := map[string][][]string{}
	add := func(w []string) { out[w[len(w)-1]] = append(out[w[len(w)-1]], w) }
	for _, n := range endNames {
		w := words(n)
		add(w)
		if c := words(strings.ToUpper(n)); !slices.Equal(c, w) {
			add(c)
		}
	}
	add([]string{"local", "keys"})
	add([]string{"encryption", "phrase"})
	return out
}()

// joinedSecrets are the secret words that count also when they are written
// together with a word before them, at the end of the last word of a name:
// twiliotoken, clientsecret (Q-020.AC-03). A flag under such a name stays.
// Left out is key, which ends the name of many other things (monkey,
// hotkey). docs/sweep.md prints the same list.
var joinedSecrets = [...]string{
	"password", "passwords", "passwd", "pwd", "pass", "secret", "secrets",
	"token", "tokens", "apikey", "apikeys", "secretkey", "accesskey",
	"privatekey", "licensekey", "licencekey", "encryptionkey", "authkey",
	"purchasecode",
}

// joinedKept are the common words, the settings, and the counters of
// language models that end in one of joinedSecrets and hold no secret.
// docs/sweep.md prints the same list.
var joinedKept = map[string]bool{
	"bypass": true, "compass": true, "encompass": true, "surpass": true,
	"trespass": true, "overpass": true, "underpass": true, "lowpass": true,
	"highpass": true, "bandpass": true,
	"maxtokens": true, "mintokens": true, "totaltokens": true,
	"inputtokens": true, "outputtokens": true, "prompttokens": true,
	"completiontokens": true, "cachedtokens": true, "reasoningtokens": true,
	"maxinputtokens": true, "maxoutputtokens": true, "maxtotaltokens": true,
	"maxcompletiontokens": true,
}

// flags are the values that stay under a name of endNames, joinedSecrets,
// or authNames.
var flags = map[string]bool{
	"yes": true, "no": true, "on": true, "off": true,
	"true": true, "false": true, "0": true, "1": true,
}

// settingWords are the last words of a name that make it name a
// setting, not data (D-32): email_type, geo_ip_enabled,
// first_name_label, and woocommerce_email_from_name hold hint words and
// keep their values. A setting word that also ends a name hint (name)
// names a setting only when no name hint ends the name, so first_name
// and your_name keep their hints. docs/sweep.md prints the
// same list.
var settingWords = map[string]bool{
	"type": true, "types": true, "enable": true, "enabled": true,
	"disable": true, "disabled": true, "required": true, "visibility": true,
	"color": true, "colour": true, "label": true, "placeholder": true,
	"description": true, "text": true, "template": true, "subject": true,
	"heading": true, "format": true, "mode": true, "method": true,
	"provider": true, "service": true, "style": true, "layout": true,
	"position": true, "align": true, "alignment": true, "size": true,
	"width": true, "height": true, "length": true, "font": true,
	"family": true, "icon": true, "image": true, "meter": true,
	"settings": true, "options": true, "config": true, "endpoint": true,
	"page": true, "name": true, "id": true, "notifications": true,
	"origins": true, "interval": true, "expiry": true, "timeout": true,
	"field": true, "message": true, "after": true,
}

// flagEnds are the last words of a name that make it name a setting only
// when its kind is no secret or address part (D-35, D-37, F-80):
// from_email_force and prevent_sender_email_override hold a flag, while
// api_key_override and secret_key_only hold a secret. docs/sweep.md
// prints the same list.
var flagEnds = map[string]bool{"override": true, "force": true, "only": true}

// leadWords are the words that, before the first name hint of a name
// whose kind is no secret or address part, make it name a setting, not
// data (D-35, D-37, F-79): force_from_email and validation-email hold a
// flag or a message, while default_password and hide_my_site_password
// hold a secret. Words that come before a field of data (send in
// send_to_email, notify in admin_notify_email) are not on it.
// docs/sweep.md prints the same list.
var leadWords = map[string]bool{
	"allow": true, "default": true, "disable": true, "enable": true,
	"force": true, "generate": true, "hide": true, "invalid": true,
	"prevent": true, "require": true, "show": true, "use": true,
	"validation": true,
}

// NameHints returns the name-hint list of D-04: the names that, as
// whole words of a column, key, or field name that names no setting
// (D-32), give the field their kind's replacement whatever its value.
// docs/sweep.md prints the same list.
func NameHints() []string {
	out := make([]string, len(nameHints))
	for i, h := range nameHints {
		out[i] = h.name
	}
	return out
}

// SecretNameLists are the lists of the names that empty their value but
// for a flag, as docs/sweep.md prints them.
type SecretNameLists struct {
	AtEnd      []string // at the end of a name
	Joined     []string // also written together with a word before them
	JoinedKept []string // the words that end in one of Joined and keep their value
	Headers    []string // the whole name of an authorization header
}

// SecretNames returns the lists of the names that empty their value but
// for a flag (Q-020). docs/sweep.md prints the same lists.
func SecretNames() SecretNameLists {
	return SecretNameLists{
		AtEnd: slices.Clone(endNames[:]), Joined: slices.Clone(joinedSecrets[:]),
		JoinedKept: slices.Sorted(maps.Keys(joinedKept)), Headers: slices.Clone(authNames[:]),
	}
}

// nameKind returns the kind of the name hints that name holds, and false
// when it holds none or names a setting (D-32). A name of endNames or a
// word of joinedSecrets at its end comes before every other kind but
// hintSecret. The name of an authorization header holds a secret as they
// do.
func nameKind(name string) (kind hintKind, hinted bool) {
	if name == "" {
		return 0, false
	}
	if isAuthName(name) {
		return hintEndSecret, true
	}
	w := wordsOfName(name)
	if len(w) == 0 {
		return 0, false
	}
	for i, h := range nameHints {
		if (!hinted || h.kind < kind) && holdsRun(w, hintWords[i]) {
			kind, hinted = h.kind, true
		}
	}
	if setting(w, !hinted || kind != hintSecret && kind != hintAddress) {
		kind, hinted = 0, false
	}
	if (!hinted || kind != hintSecret) && endsWithSecret(w) {
		return hintEndSecret, true
	}
	return kind, hinted
}

// hintOfPath returns the kind of the name hints that the names of path,
// the outermost first, hold, and false when they hold none. A secret
// hint covers every string under it, wherever it sits (D-31), and so does
// a name of the kind hintEndSecret when no name holds a secret hint, but
// for the names under it from one that ends in publicKeys on; else
// the innermost name that holds a hint gives the kind, so that first_name
// under acme_phone_book gets a first name (F-76). A name with no hint of
// its own, one that names a setting included, keeps the outer kind (D-36):
// name under billing_address is an address part.
func hintOfPath(path []string) (hintKind, bool) {
	kind, found := hintKind(0), false
	for _, name := range path {
		k, ok := nameKind(name)
		switch {
		case ok && k == hintSecret:
			return hintSecret, true
		case kind == hintEndSecret:
			if endsWith(wordsOfName(name), publicKeys) {
				kind, found = 0, false
			}
		case ok:
			kind, found = k, true
		}
	}
	return kind, found
}

// setting reports whether w, the words of a name, name a setting
// (D-32, D-35): its last word is a setting word and no name hint ends
// it, or, when flags is true, a lead word comes before its first name
// hint or its last word is a flag end. flags is true when the kind
// that the name's hints give it is no secret or address part (D-37),
// so that the word address in hide_email_address, whose kind is an
// email, keeps the lead word (F-86). A setting word that also ends a
// name hint (name) names a setting only when no name hint ends the
// words before it either, so that street_name keeps the hint of street
// and email_from_name its value.
func setting(w []string, flags bool) bool {
	if flags && slices.ContainsFunc(w[:firstHint(w)], func(s string) bool { return leadWords[s] }) {
		return true
	}
	last := w[len(w)-1]
	ends := settingWords[last] || flags && flagEnds[last]
	if !ends || endsWithHint(w) {
		return false
	}
	return !hintEnds[last] || !endsWithHint(w[:len(w)-1])
}

// hintEnds holds the last word of each name hint.
var hintEnds = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range hintWords {
		m[w[len(w)-1]] = true
	}
	return m
}()

// endsWithHint reports whether the last words of w are the words of a
// name hint, as in billing_first_name.
func endsWithHint(w []string) bool { return endsWith(w, hintWords[:]) }

// endsWithSecret reports whether the last words of w are a name of
// endNames, or its last word ends with one of joinedSecrets and is none of
// joinedKept. The 2fa of 2fa_qr counts also at the end of a word:
// google2fa_qr.
func endsWithSecret(w []string) bool {
	last := w[len(w)-1]
	for _, s := range joinedSecrets {
		if strings.HasSuffix(last, s) {
			return !joinedKept[last]
		}
	}
	return endsWith(w, endWords[last]) || last == "qr" && len(w) > 1 && strings.HasSuffix(w[len(w)-2], "2fa")
}

// endsWith reports whether the last words of w are one of runs.
func endsWith(w []string, runs [][]string) bool {
	for _, run := range runs {
		if len(run) <= len(w) && slices.Equal(w[len(w)-len(run):], run) {
			return true
		}
	}
	return false
}

// firstHint returns the index of the first word of w where the words of
// a name hint start, and len(w) when w holds none.
func firstHint(w []string) int {
	first := len(w)
	for _, run := range hintWords {
		for i := 0; i+len(run) <= len(w) && i < first; i++ {
			if slices.Equal(w[i:i+len(run)], run) {
				first = i
			}
		}
	}
	return first
}

// holdsRun reports whether run is a run of consecutive words of w.
func holdsRun(w, run []string) bool {
	for i := 0; i+len(run) <= len(w); i++ {
		if slices.Equal(w[i:i+len(run)], run) {
			return true
		}
	}
	return false
}

// wordsOfName returns the words of name without a number at its end, which
// is an index and no word: address_1 is an address part, as address is.
func wordsOfName(name string) []string {
	w := words(name)
	for len(w) > 0 && digitCount(w[len(w)-1]) == len(w[len(w)-1]) {
		w = w[:len(w)-1]
	}
	return w
}

// words splits a name into its words in lower case: at every ASCII byte
// that is no letter or digit (such as _, -, ., and a space), and at
// each change to a capital letter, after a small letter or a digit
// (billingPhone), or before a small letter after a run of capitals
// (IPAddress). A byte outside ASCII is part of a word.
func words(name string) []string {
	var out []string
	start := -1
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c < utf8.RuneSelf && !isAlnum(rune(c)) {
			if start >= 0 {
				out = append(out, strings.ToLower(name[start:i]))
				start = -1
			}
			continue
		}
		if start >= 0 && isUpper(c) {
			p := name[i-1]
			if isLower(p) || isDigit(p) || isUpper(p) && i+1 < len(name) && isLower(name[i+1]) {
				out = append(out, strings.ToLower(name[start:i]))
				start = i
			}
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, strings.ToLower(name[start:]))
	}
	return out
}

func isUpper(c byte) bool  { return 'A' <= c && c <= 'Z' }
func isLower(c byte) bool  { return 'a' <= c && c <= 'z' }
func isLetter(c byte) bool { return isUpper(c) || isLower(c) }
func isDigit(c byte) bool  { return '0' <= c && c <= '9' }

// isAlnum reports whether c is an ASCII letter or digit.
func isAlnum(c rune) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}
