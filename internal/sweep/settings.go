package sweep

import (
	"crypto/sha256"
	"slices"
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// The values that have the form of a setting (Q-019 AC-01, AC-02): they
// hold no personal data, and a copy whose flags and schedules changed does
// not work, so a name hint leaves them as they are. Each form is compared
// as a whole and as written: No and On are surnames too (Q-019 D-05). Only
// the name of a request header, which has no case, is compared without it.

// flags are the values that stay under every name hint, a secret and an
// address one included (Q-019 D-02), also where they equal a value of a
// known user (D-12) or no hint applies to the value (Field.NoHint).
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

// SettingValues returns the setting words, which stay under an email or
// IP hint (Q-019 AC-01). docs/sweep.md prints the same list.
func SettingValues() []string { return slices.Clone(settingValues[:]) }

// serverAddresses are the server variables of PHP, other than those of the
// request headers, that hold the visitor's address: the one of the
// connection, and the one that the firewall of Sucuri sets.
var serverAddresses = [...]string{"REMOTE_ADDR", "SUCURI_RIP"}

// addressHeaders are the request headers that carry the visitor's
// address, set by a proxy, a CDN, or a firewall. Security and login
// plugins store the name of the one to read (Q-019 AC-02). docs/sweep.md
// prints the same list. No name has 4 characters, and one of 16 starts
// with a letter, as no public IPv6 address in raw bytes does.
var addressHeaders = [...]string{
	"X-Forwarded-For", "X-Forwarded", "Forwarded-For", "Forwarded",
	"X-Original-Forwarded-For", "X-Real-IP", "Client-IP", "X-Client-IP",
	"X-Cluster-Client-IP", "True-Client-IP", "CF-Connecting-IP",
	"CF-Connecting-IPv6", "Fastly-Client-IP", "CloudFront-Viewer-Address",
	"Fly-Client-IP", "DO-Connecting-IP", "X-Vercel-Forwarded-For",
	"X-Azure-ClientIP", "X-Azure-SocketIP", "X-Sucuri-ClientIP",
	"Incap-Client-IP",
}

// isAddressName holds the entries of serverAddresses, and those of
// addressHeaders in lower case.
var isAddressName = func() map[string]bool {
	m := map[string]bool{}
	for _, v := range serverAddresses {
		m[v] = true
	}
	for _, h := range addressHeaders {
		m[pseudo.LowerASCII(h)] = true
	}
	return m
}()

// AddressHeaderNames returns the names that stay under an IP hint by a
// fixed list (Q-019 AC-02): the server variables, and the headers as a
// request writes them. docs/sweep.md prints the same list.
func AddressHeaderNames() []string { return slices.Concat(serverAddresses[:], addressHeaders[:]) }

// isAddressHeader reports whether v is a name of the fixed lists: a server
// variable as PHP writes it, or a header in any case of its ASCII letters.
func isAddressHeader(v string) bool {
	return isAddressName[v] || isAddressName[pseudo.LowerASCII(v)]
}

// isRequestVariable reports whether v has the form of the name that PHP
// gives a request header in $_SERVER, such as HTTP_X_REAL_IP: HTTP_, a
// capital letter, then capital letters, digits, and _ only (Q-019 D-18). A
// plugin can store any of them that holds the address.
func isRequestVariable(v string) bool {
	name, ok := strings.CutPrefix(v, "HTTP_")
	return ok && name != "" && isUpper(name[0]) && strings.Trim(name, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_") == ""
}

// staysSetting reports whether value, at f under a hint of kind, has a
// form of a setting that this hint leaves as it is, but for a flag, which
// stays under every hint (sweep): a setting word, a number of 1 to 5
// digits, or a placeholder under an email or IP hint (Q-019 D-01); and the
// name of an address header under an IP hint. A placeholder or a name in
// which a detector finds something does not stay, nor does a placeholder
// that can be an IPv4 address in 4 raw bytes, such as {ab}, but for {ip}
// (Q-019 D-13, D-19).
func (s *Sweeper) staysSetting(value string, f Field, kind hintKind) bool {
	switch {
	case kind != hintEmail && kind != hintIP:
		return false
	case isSettingValue[value], len(value) <= 5 && value != "" && digitCount(value) == len(value):
	case kind == hintIP && isAddressHeader(value):
	case kind == hintIP && isRequestVariable(value), isPlaceholder(value) && (kind != hintIP || len(value) != 4 || value == "{ip}"):
		if len(s.detect(value, f.Path)) > 0 {
			return false
		}
	default:
		return false
	}
	return s.free(value, f, kind)
}

// free reports whether value, a setting at f under a hint of kind, can
// stay there. In a UNIQUE column it then counts as taken, so that no later
// filler or phone number equals it, and it cannot stay when an earlier one
// of another original already equals it, as a kept IP address (keep).
func (s *Sweeper) free(value string, f Field, kind hintKind) bool {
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
// kind that its own original holds, and reports whether it stays: false
// when an earlier replacement of another original holds it.
func (s *Sweeper) take(kind, value string) bool {
	if s.issued == nil {
		s.issued = map[string][sha256.Size]byte{}
	}
	key := kind + "\x00" + value
	self := sha256.Sum256([]byte(key))
	o, taken := s.issued[key]
	if !taken {
		s.issued[key] = self
	}
	return !taken || o == self
}

// isPlaceholder reports whether v is one name in single or double braces,
// such as {admin_email}: a letter, then letters, digits, _, -, ., and :
// (Q-019 D-06), with at most 5 digits, no point between two of them, and no
// ::, as an IP address, a phone number, a hash, or a GUID has one of these
// (D-20).
func isPlaceholder(v string) bool {
	name, ok := inBraces(v)
	if !ok {
		return false
	}
	if inner, double := inBraces(name); double {
		name = inner
	}
	if name == "" || !isLetter(name[0]) || digitCount(name) > 5 || strings.Contains(name, "::") {
		return false
	}
	for i := 1; i < len(name); i++ {
		c := name[i]
		if !isLetter(c) && !isDigit(c) && strings.IndexByte("_-.:", c) < 0 ||
			c == '.' && isDigit(name[i-1]) && digitAt(name, i+1) {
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
