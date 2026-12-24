package sweep

import (
	"crypto/sha256"
	"slices"
	"strings"
)

// The values that have the form of a setting (Q-019 AC-01, AC-02): they
// hold no personal data, and a copy whose flags and schedules changed does
// not work, so a name hint leaves them as they are. Each form is compared
// as a whole and as written: No and On are surnames too (Q-019 D-05). Only
// the name of a request header, which has no case, is compared without it.

// flags are the values that stay under every name hint, a secret and an
// address one included (Q-019 D-02).
var flags = map[string]bool{
	"yes": true, "no": true, "on": true, "off": true,
	"true": true, "false": true, "0": true, "1": true,
}

// settingValues are the setting words: the values that stay under an
// email or IP hint (Q-019 D-01). docs/sweep.md prints the same list. A
// word says nothing of a person, is no flag, is no given name or surname
// of internal/pseudo, and is no common login or mailbox name (admin,
// info), which could be the local part of an address.
var settingValues = [...]string{
	// Schedules and units of time.
	"always", "never", "once", "now", "instant", "instantly",
	"immediate", "immediately", "manual", "manually", "automatic",
	"automatically", "realtime", "real-time", "hourly", "twicedaily",
	"twice_daily", "daily", "nightly", "weekly", "biweekly",
	"fortnightly", "monthly", "quarterly", "yearly", "annually",
	"seconds", "minute", "minutes", "hour", "hours", "days", "week",
	"month", "months", "year", "years", "digest", "summary",
	// Choices.
	"none", "default", "auto", "custom", "both", "all", "any", "either",
	"neither", "inherit", "global", "local", "same", "optional",
	"required", "normal", "standard", "basic", "advanced", "simple",
	"full", "partial", "minimal", "compact", "multiple", "random",
	"unknown", "empty", "null", "undefined", "primary", "secondary",
	// States.
	"enable", "enabled", "disable", "disabled", "active", "inactive",
	"pending", "scheduled", "queued", "processing", "processed", "sent",
	"unsent", "delivered", "failed", "success", "error", "draft",
	"published", "complete", "completed", "canceled", "cancelled",
	"expired", "skipped", "paused", "stopped", "running", "open",
	"closed", "visible", "hidden", "show", "hide", "public", "private",
	"valid", "invalid",
	// Formats and types.
	"html", "plain", "text", "plaintext", "plain_text", "text/html",
	"text/plain", "multipart", "multipart/alternative", "markdown",
	"json", "xml", "csv", "pdf", "inline", "attachment", "button",
	"image", "icon", "logo", "template", "input", "checkbox", "radio",
	"select", "dropdown", "textarea", "number", "string", "boolean",
	"url", "ipv4", "ipv6",
	// Delivery methods, their encryption, and modes.
	"smtp", "sendmail", "phpmail", "wp_mail", "webhook", "queue",
	"background", "ssl", "tls", "starttls", "live", "sandbox", "debug",
	"strict",
	// Places.
	"top", "bottom", "left", "right", "center", "middle", "before",
	"after", "above", "below", "header", "footer", "sidebar", "popup",
	// Actions, and what a plugin does with an address.
	"send", "skip", "ignore", "delete", "keep", "remove", "replace",
	"redirect", "message", "allow", "deny", "allowlist",
	"blocklist", "whitelist", "blacklist", "anonymize", "anonymized",
	"masked", "hashed", "geolocation", "proxy",
}

// isSettingValue holds the entries of settingValues.
var isSettingValue = func() map[string]bool {
	m := make(map[string]bool, len(settingValues))
	for _, w := range settingValues {
		m[w] = true
	}
	return m
}()

// SettingWords returns the setting words, which stay under an email or
// IP hint (Q-019 AC-01). docs/sweep.md prints the same list.
func SettingWords() []string { return slices.Clone(settingValues[:]) }

// remoteAddr is the server variable of PHP that holds the address of the
// connection. It is no request header.
const remoteAddr = "REMOTE_ADDR"

// addressHeaders are the request headers that carry the visitor's
// address, set by a proxy, a CDN, or a firewall. Security and login
// plugins store the name of the one to read (Q-019 AC-02). docs/sweep.md
// prints the same list. No name has 4 characters, and one of 16 starts
// with a letter, as no public IPv6 address in raw bytes does.
var addressHeaders = [...]string{
	"X-Forwarded-For", "X-Forwarded", "Forwarded-For", "Forwarded",
	"X-Real-IP", "Client-IP", "X-Client-IP", "X-Cluster-Client-IP",
	"True-Client-IP", "CF-Connecting-IP", "CF-Connecting-IPv6",
	"Fastly-Client-IP", "CloudFront-Viewer-Address", "X-Azure-ClientIP",
	"X-Sucuri-ClientIP", "Incap-Client-IP",
}

// phpName returns the name that PHP gives a request header in $_SERVER:
// HTTP_X_REAL_IP for X-Real-IP.
func phpName(header string) string {
	return "HTTP_" + strings.ToUpper(strings.ReplaceAll(header, "-", "_"))
}

// phpAddressNames holds the names in $_SERVER, as PHP writes them, and
// lowerAddressHeaders the entries of addressHeaders in lower case.
var phpAddressNames, lowerAddressHeaders = func() (php, lower map[string]bool) {
	php, lower = map[string]bool{remoteAddr: true}, map[string]bool{}
	for _, h := range addressHeaders {
		php[phpName(h)], lower[strings.ToLower(h)] = true, true
	}
	return php, lower
}()

// AddressHeaderNames returns the names that stay under an IP hint (Q-019
// AC-02): REMOTE_ADDR, and each header as a request and as PHP writes it.
// docs/sweep.md prints the same list.
func AddressHeaderNames() []string {
	out := []string{remoteAddr}
	for _, h := range addressHeaders {
		out = append(out, h, phpName(h))
	}
	return out
}

// isAddressHeader reports whether v is the name of a server variable or
// request header that carries the visitor's address: a name in $_SERVER
// as PHP writes it, or a header's name in any case of its ASCII letters.
func isAddressHeader(v string) bool {
	if phpAddressNames[v] {
		return true
	}
	for i := 0; i < len(v); i++ {
		if !isLetter(v[i]) && !isDigit(v[i]) && v[i] != '-' {
			return false
		}
	}
	return lowerAddressHeaders[strings.ToLower(v)]
}

// staysSetting reports whether value, at f under a hint of kind, has a
// form of a setting that this hint leaves as it is: a flag under each
// kind; a setting word, a number of 1 to 5 digits, or a placeholder under
// an email or IP hint (Q-019 D-01, D-02); and the name of an address
// header under an IP hint. A placeholder in which a detector finds
// something, such as an IP address in {ip:81.2.69.143}, does not stay.
//
// In a UNIQUE column the value counts as taken, so that no later filler
// or phone number equals it. It does not stay there when an earlier one
// of another original already equals it, as a kept IP address (keep).
func (s *Sweeper) staysSetting(value string, f Field, kind hintKind) bool {
	switch {
	case flags[value]:
	case kind != hintEmail && kind != hintIP:
		return false
	case kind == hintIP && isAddressHeader(value):
	case isSettingValue[value], len(value) <= 5 && value != "" && digitCount(value) == len(value):
	case isPlaceholder(value) && len(s.detect(value, f.Path)) == 0:
	default:
		return false
	}
	if !f.Unique {
		return true
	}
	if kind == hintPhone && !s.take(uniquePhone, value) {
		return false
	}
	// A filler is as long as its column, at most, so only a value of that
	// length can equal one. Every form is ASCII: a byte is a character.
	return len(value) != f.Limit || s.take(kindFiller, value)
}

// uniquePhone is the kind of the phone numbers of a UNIQUE column in
// issued.
const uniquePhone = "phone"

// take records value, which a UNIQUE column keeps, as a replacement of
// kind that its own original holds, and reports whether it is free: false
// when another original holds it.
func (s *Sweeper) take(kind, value string) bool {
	_, ok := s.claim(kind, sha256.Sum256([]byte(kind+"\x00"+value)), func(int) (string, bool) { return value, true })
	return ok
}

// isPlaceholder reports whether v is one name in single or double braces,
// such as {admin_email}: a letter, then letters, digits, _, -, ., and :
// (Q-019 D-06).
func isPlaceholder(v string) bool {
	name, ok := inBraces(v)
	if !ok {
		return false
	}
	if inner, double := inBraces(name); double {
		name = inner
	}
	if name == "" || !isLetter(name[0]) {
		return false
	}
	for i := 1; i < len(name); i++ {
		if c := name[i]; !isLetter(c) && !isDigit(c) && strings.IndexByte("_-.:", c) < 0 {
			return false
		}
	}
	return true
}

// inBraces returns what v holds between a { at its start and a } at its
// end, and false when it has not both.
func inBraces(v string) (string, bool) {
	if len(v) < 2 || v[0] != '{' || v[len(v)-1] != '}' {
		return "", false
	}
	return v[1 : len(v)-1], true
}
