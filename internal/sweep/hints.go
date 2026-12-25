package sweep

import (
	"slices"
	"strings"
)

// hintKind is what a name hint says that a field holds (D-04). A name
// that holds the hints of several kinds gets the kind that comes first
// here: a secret before an email, an email before an address part. But the
// hints of laterHints are read apart from the others (nameKind).
type hintKind uint8

const (
	hintSecret    hintKind = iota // a password, secret, token, or API key: emptied
	hintEmail                     // the email rule's replacement
	hintUserName                  // an email, a full name, or a login, by the value's form (userName; Q-021 D-02)
	hintPhone                     // a number of D-06
	hintIP                        // the IP rule's replacement (M-003 D-07, M-010 D-01)
	hintFullName                  // a first and last name of the style and locale, in the value's charset by Field.Name
	hintFirstName                 // a first name of the style and locale, in the value's charset by Field.Name
	hintLastName                  // a last name of the style and locale, in the value's charset by Field.Name
	hintAddress                   // a part of a postal address or a birth date: emptied
)

// nameHints is the name-hint list of D-04, the one that docs/sweep.md
// prints. A hint matches a name that holds its words (see words) as a
// run of whole words, unless the name names a setting (setting, D-32),
// so that a setting such as email_type or force_from_email keeps its
// value; the bare word key is no hint (D-16).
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
	{"user_name", hintUserName},
	{"username", hintUserName},
	{"phone", hintPhone},
	{"telephone", hintPhone},
	{"tel", hintPhone},
	{"contact_no", hintPhone},
	{"ip", hintIP},
	{"ipaddress", hintIP},
	{"remote_addr", hintIP},
	{"full_name", hintFullName},
	{"fullname", hintFullName},
	{"your_name", hintFullName},
	{"author_name", hintFullName},
	{"first_name", hintFirstName},
	{"firstname", hintFirstName},
	{"given_name", hintFirstName},
	{"f_name", hintFirstName},
	{"last_name", hintLastName},
	{"lastname", hintLastName},
	{"surname", hintLastName},
	{"family_name", hintLastName},
	{"l_name", hintLastName},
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

// wordHint is a name hint as its words.
type wordHint struct {
	words []string
	kind  hintKind
}

// laterHints are the six name hints of Q-021 (D-01), and olderHints all
// others. A name is read with olderHints first, and with laterHints alone
// when that gives no kind (nameKind).
var olderHints, laterHints = func() (older, later []wordHint) {
	for _, h := range nameHints {
		w := wordHint{strings.Split(h.name, "_"), h.kind}
		switch h.name {
		case "f_name", "l_name", "contact_no", "author_name", "user_name", "username":
			later = append(later, w)
		default:
			older = append(older, w)
		}
	}
	return older, later
}()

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

// nameKind returns the kind of the name hints that name holds, and false
// when it holds none or names a setting (D-32).
//
// The name is read with olderHints first, so that contact_no_address and
// default_username_address are address parts. When they give no kind, as in
// billing_address_f_name, which they make a setting, it is read with
// laterHints alone. But a user name wins over a phone or an IP address,
// which say less of the value of phone_or_username (Q-021 D-19).
func nameKind(name string) (kind hintKind, hinted bool) {
	if name == "" {
		return 0, false
	}
	w := words(name)
	// A number at the end is an index, not a word: address_1 is an
	// address part, as address is.
	for len(w) > 0 && digitCount(w[len(w)-1]) == len(w[len(w)-1]) {
		w = w[:len(w)-1]
	}
	if len(w) == 0 {
		return 0, false
	}
	kind, hinted = readHints(w, olderHints)
	if !hinted {
		return readHints(w, laterHints)
	}
	if kind == hintPhone || kind == hintIP {
		if later, ok := firstKind(w, laterHints); ok && later == hintUserName {
			return hintUserName, true
		}
	}
	return kind, true
}

// readHints returns the first kind of hints that w, the words of a name,
// holds, and false when it holds none or names a setting with them.
func readHints(w []string, hints []wordHint) (hintKind, bool) {
	kind, ok := firstKind(w, hints)
	if !ok || setting(w, hints, kind != hintSecret && kind != hintAddress) {
		return 0, false
	}
	return kind, true
}

// firstKind returns the first kind of hints that w holds, and false when
// it holds none.
func firstKind(w []string, hints []wordHint) (kind hintKind, ok bool) {
	for _, h := range hints {
		if (!ok || h.kind < kind) && holdsRun(w, h.words) {
			kind, ok = h.kind, true
		}
	}
	return kind, ok
}

// hintOfPath returns the kind of the name hints that the names of path,
// the outermost first, hold, and false when they hold none. A secret
// hint covers every string under it, wherever it sits (D-31); else the
// innermost name that holds a hint gives the kind, so that first_name
// under acme_phone_book gets a first name (F-76). A name with no hint
// of its own, one that names a setting included, keeps the outer kind
// (D-36): name under billing_address is an address part.
func hintOfPath(path []string) (hintKind, bool) {
	kind, found := hintKind(0), false
	for _, name := range path {
		k, ok := nameKind(name)
		switch {
		case ok && k == hintSecret:
			return hintSecret, true
		case ok:
			kind, found = k, true
		}
	}
	return kind, found
}

// setting reports whether w, the words of a name, name a setting (D-32,
// D-35), where only hints are name hints: its last word is a setting word
// and no name hint ends it, or, when flags is true, a lead word comes
// before its first name hint or its last word is a flag end. flags is true
// when the kind that the name's hints give it is no secret or address part
// (D-37), so that the word address in hide_email_address, whose kind is an
// email, keeps the lead word (F-86). A setting word that also ends a name
// hint (name) names a setting only when no name hint ends the words before
// it either, so that street_name keeps the hint of street and
// email_from_name its value.
func setting(w []string, hints []wordHint, flags bool) bool {
	if flags && slices.ContainsFunc(w[:firstHint(w, hints)], func(s string) bool { return leadWords[s] }) {
		return true
	}
	last := w[len(w)-1]
	ends := settingWords[last] || flags && flagEnds[last]
	if !ends || endsWithHint(w, hints) {
		return false
	}
	return !hintEnds[last] || !endsWithHint(w[:len(w)-1], hints)
}

// hintEnds holds the last word of each name hint.
var hintEnds = func() map[string]bool {
	m := map[string]bool{}
	for _, h := range slices.Concat(olderHints, laterHints) {
		m[h.words[len(h.words)-1]] = true
	}
	return m
}()

// endsWithHint reports whether the last words of w are the words of one
// of hints, as in billing_first_name.
func endsWithHint(w []string, hints []wordHint) bool {
	for _, h := range hints {
		if len(h.words) <= len(w) && slices.Equal(w[len(w)-len(h.words):], h.words) {
			return true
		}
	}
	return false
}

// firstHint returns the index of the first word of w where the words of
// one of hints start, and len(w) when w holds none.
func firstHint(w []string, hints []wordHint) int {
	first := len(w)
	for _, h := range hints {
		for i := 0; i+len(h.words) <= len(w) && i < first; i++ {
			if slices.Equal(w[i:i+len(h.words)], h.words) {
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
		if c < 0x80 && !isLetter(c) && !isDigit(c) {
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
