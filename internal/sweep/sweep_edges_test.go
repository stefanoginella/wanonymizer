package sweep_test

import (
	"net/netip"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// emailRuleIn returns the replacement that the email rule gives the
// original in a column of limit characters in the run of gen (M-002
// D-10, D-31).
func emailRuleIn(t *testing.T, gen *pseudo.Generator, orig string, limit int) string {
	t.Helper()
	u, err := gen.User(pseudo.Original{Email: orig}, pseudo.Lengths{Email: limit})
	if err != nil {
		t.Fatalf("the email rule gives %q no replacement of %d characters: %v", orig, limit, err)
	}
	return u.Email
}

// splitEmail returns the name part and the tag (with its . or -) of an
// email replacement.
func splitEmail(t *testing.T, v string) (name, tag string) {
	t.Helper()
	local, ok := strings.CutSuffix(v, "@example.com")
	i := strings.LastIndexAny(local, ".-")
	if !ok || i <= 0 {
		t.Fatalf("%q is no email replacement", v)
	}
	return local[:i], local[i:]
}

// M-004.AC-02 (each value fits its column; M-002 D-31): an email swept
// in a column of 20 characters holds the email rule's replacement of
// that address in 20 characters, alone; an address whose replacement
// the run gave before with no limit is that replacement cut to 20,
// keeping its tag and a prefix of its name.
func TestSweepCutsAnEmailToItsColumnAsTheEmailRuleDoes(t *testing.T) {
	for _, st := range styles {
		t.Run(st.name, func(t *testing.T) {
			s, gen := newSweeper(t, st.style, "cut rule "+st.name)
			got, c := s.Value("a@scnry-mail.it", "", 20)
			if want := emailRuleIn(t, gen, "a@scnry-mail.it", 20); got != want || len(got) > 20 || c != (sweep.Counts{Email: 1}) {
				t.Errorf("first seen in a varchar(20): %q, %+v; want the email rule's %q, 1 email", got, c, want)
			}

			const orig = "long.name.scnry@scnry-shop.com"
			text, _ := s.Value("mail "+orig+" now", "", 0)
			full := emailRule(t, gen, orig)
			if text != "mail "+full+" now" || len(full) <= 20 {
				t.Fatalf("with no limit: %q; want the email rule's %q, longer than 20", text, full)
			}
			got, c = s.Value(orig, "", 20)
			if want := emailRuleIn(t, gen, orig, 20); got != want || len(got) > 20 || c != (sweep.Counts{Email: 1}) {
				t.Errorf("seen before, then in a varchar(20): %q, %+v; want the email rule's %q, 1 email", got, c, want)
			}
			name, tag := splitEmail(t, full)
			gotName, gotTag := splitEmail(t, got)
			if !strings.HasPrefix(gotTag, tag) || !strings.HasPrefix(name, gotName) {
				t.Errorf("the cut %q does not keep the tag %q and a prefix of the name %q of %q", got, tag, name, full)
			}
		})
	}
}

// M-004.AC-02 (each value fits its column): inside longer text, a
// replacement gets, in characters, what the column's length leaves after
// the rest of the value: an email cut by the email rule to that room, an
// IP address and a phone number whole when they fit; a replacement that
// does not fit is emptied, and the rest of the value stays as it is.
func TestSweepFitsAReplacementInsideLongerTextToItsColumn(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "fit in text")
	const email, ip, phone = "a@scnry-mail.it", "8.8.4.4", "+39 312 345 6789"
	ipRule := func(limit int) string {
		v, err := gen.IP(ip, limit)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	cases := []struct {
		value  string
		limit  int
		want   func() string
		counts sweep.Counts
	}{
		{"Mail " + email + " now", 9 + 25, func() string { return "Mail " + emailRuleIn(t, gen, email, 25) + " now" }, sweep.Counts{Email: 1}},
		{"Café " + email + " ✓", 7 + 25, func() string { return "Café " + emailRuleIn(t, gen, email, 25) + " ✓" }, sweep.Counts{Email: 1}},
		{"Mail " + email + " now", 9 + 5, func() string { return "Mail  now" }, sweep.Counts{Email: 1}},
		{"Mail " + email + " now", 9, func() string { return "Mail  now" }, sweep.Counts{Email: 1}},
		{"from " + ip + " ok", 8 + 15, func() string { return "from " + ipRule(15) + " ok" }, sweep.Counts{IP: 1}},
		{"from " + ip + " ok", 8 + 6, func() string { return "from  ok" }, sweep.Counts{IP: 1}},
		{"call " + phone + " ok", 8 + len(phone) - 1, func() string { return "call  ok" }, sweep.Counts{Phone: 1}},
	}
	for _, c := range cases {
		got, n := s.Value(c.value, "", c.limit)
		if want := c.want(); got != want || n != c.counts || utf8.RuneCountInString(got) > c.limit {
			t.Errorf("Value(%q, limit %d) = %q, %+v; want %q, %+v", c.value, c.limit, got, n, want, c.counts)
		}
	}
	got, n := s.Value("call "+phone+" ok", "", 8+len(phone))
	if !strings.HasPrefix(got, "call +39 ") || !strings.HasSuffix(got, " ok") || len(got) != 8+len(phone) || got == "call "+phone+" ok" ||
		n != (sweep.Counts{Phone: 1}) {
		t.Errorf("a phone number with room for it: %q, %+v; want a D-06 number of its length in its place", got, n)
	}
}

// M-004.AC-02: a four-part version number stays under a name that holds
// version also inside longer text, and nothing is counted.
func TestSweepKeepsAVersionNumberInsideTextUnderAVersionName(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "version in text")
	for _, name := range []string{"my_plugin_version", "db_version", "acme_version_info"} {
		for _, v := range []string{"requires 4.2.1.0 or later", "4.2.1.0 (build 7)", "from 3.1.4.1 to 4.2.1.0."} {
			if got, c := s.Value(v, name, 0); got != v || c != (sweep.Counts{}) {
				t.Errorf("%s = %q: %q, %+v; want it as it is", name, v, got, c)
			}
		}
	}
}

// M-004.AC-02 (D-07): a public IPv4 address at the end of a sentence,
// before its full stop, is an address; five dotted numbers are none.
func TestSweepTellsAnAddressAtASentenceEndFromAFivePartNumber(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "sentence end")
	repl, err := gen.IP("8.8.4.4", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ value, want string }{
		{"Blocked 8.8.4.4.", "Blocked " + repl + "."},
		{"Blocked 8.8.4.4.\nNext line", "Blocked " + repl + ".\nNext line"},
		{"Seen 8.8.4.4. Then 8.8.4.4", "Seen " + repl + ". Then " + repl},
	} {
		if got, n := s.Value(c.value, "", 0); got != c.want || n != (sweep.Counts{IP: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %q, 1 IP", c.value, got, n, c.want)
		}
	}
	for _, v := range []string{"8.8.4.4.1", "build 8.8.4.4.1 done", "release 1.8.8.4.4.", "1.8.8.4.4"} {
		if got, n := s.Value(v, "", 0); got != v || n != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, n)
		}
	}
}

// M-004.AC-07 (D-23): a value that a secret or address hint empties
// counts under each detector that finds something in it (a token, an
// email, a phone number, an IP address), and as a name hint only when
// none does; an email-hinted value that holds an email counts as an
// email.
func TestSweepCountsAHintedValueByWhatItHolds(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "hinted counts")
	for _, c := range []struct {
		name, value string
		want        sweep.Counts
	}{
		{"smtp_password", tokens["Stripe"], sweep.Counts{Token: 1}},
		{"client_secret", "mail jo@scnry-mail.it", sweep.Counts{Email: 1}},
		{"api_token", "+39 312 345 6789", sweep.Counts{Phone: 1}},
		{"street", "from 8.8.4.4", sweep.Counts{IP: 1}},
		{"api_key", tokens["GitHub"] + " jo@scnry-mail.it", sweep.Counts{Token: 1, Email: 1}},
		{"smtp_password", "Scnry-pass-77", sweep.Counts{NameHint: 1}},
	} {
		if got, n := s.Value(c.value, c.name, 0); got != "" || n != c.want {
			t.Errorf("%s = %q: %q, %+v; want empty, %+v", c.name, c.value, got, n, c.want)
		}
	}
	got, n := s.Value("jo@scnry-mail.it", "contact_email", 0)
	if want := emailRule(t, gen, "jo@scnry-mail.it"); got != want || n != (sweep.Counts{Email: 1}) {
		t.Errorf("contact_email = jo@scnry-mail.it: %q, %+v; want %q, 1 email", got, n, want)
	}
}

// M-004.AC-02 (each value fits its column), AC-04: an email- or
// IP-hinted value whose replacement does not fit its column is empty;
// one that fits holds the replacement in the column's length.
func TestSweepEmptiesAHintedEmailOrIPThatDoesNotFitItsColumn(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "short hinted")
	for _, c := range []struct {
		name, value string
		limit       int
		want        sweep.Counts
	}{
		{"contact_email", "Scnry Mario", 5, sweep.Counts{NameHint: 1}},
		{"contact_email", "jo@scnry-mail.it", 5, sweep.Counts{Email: 1}},
		{"client_ip", "n/a", 6, sweep.Counts{NameHint: 1}},
		{"client_ip", "8.8.4.4", 6, sweep.Counts{IP: 1}},
	} {
		if got, n := s.Value(c.value, c.name, c.limit); got != "" || n != c.want {
			t.Errorf("%s = %q in %d characters: %q, %+v; want empty, %+v", c.name, c.value, c.limit, got, n, c.want)
		}
	}
	got, n := s.Value("Scnry Mario", "contact_email", 40)
	if want := emailRuleIn(t, gen, "Scnry Mario", 40); got != want || len(got) > 40 || n != (sweep.Counts{NameHint: 1}) {
		t.Errorf("contact_email = Scnry Mario in 40 characters: %q, %+v; want %q, 1 name hint", got, n, want)
	}
}

// M-004.AC-02 as M-004 D-30 amends D-11: a Stripe webhook signing
// secret (whsec_) is a token of D-08: cut out of text, and a value that
// is all token is empty.
func TestSweepCutsOutAStripeWebhookSecret(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "whsec")
	tok := "whsec_" + "FakeScnryJ8eC4mT0qL7xV2nB9wR5hK3"
	if got, c := s.Value(tok, "", 0); got != "" || c != (sweep.Counts{Token: 1}) {
		t.Errorf("the whole-token value: %q, %+v; want empty, 1 token", got, c)
	}
	if got, c := s.Value("hook secret "+tok+" set", "", 0); got != "hook secret  set" || c != (sweep.Counts{Token: 1}) {
		t.Errorf("in text: %q, %+v; want the token cut out, 1 token", got, c)
	}
}

// Q-019.AC-01 (supersedes M-004.AC-04) as M-004 D-31 amends D-04: pass,
// the plurals passwords, tokens, secrets, and api_keys, the one-word
// compounds apitoken, secretkey, and accesstoken, and the key compounds
// mail_key, encryption_key, and auth_key are secret hints: a name that
// ends with one is emptied, but for a flag; the bare word key, and pass
// inside another word or before other words, are none.
func TestSweepEmptiesTheValuesOfSecretHints(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "d31 hints")
	for _, name := range []string{
		"pass", "smtp_pass", "user_pass", "passwords", "application_passwords", "tokens", "user_tokens", "secrets",
		"client_secrets", "api_keys", "apitoken", "acme_apitoken", "secretkey", "accesstoken", "mail_key",
		"wp_mail_smtp_mail_key", "encryption_key", "auth_key", "smtpPass",
	} {
		if got, c := s.Value("Scnry-secret-77", name, 0); got != "" || c != (sweep.Counts{NameHint: 1}) {
			t.Errorf("%s = Scnry-secret-77: %q, %+v; want empty, 1 name hint", name, got, c)
		}
	}
	for _, name := range []string{"user_activation_key", "cache_key", "passport", "pass_through_mode"} {
		if got, c := s.Value("Kcnry-77", name, 0); got != "Kcnry-77" || c != (sweep.Counts{}) {
			t.Errorf("%s = Kcnry-77: %q, %+v; want it as it is", name, got, c)
		}
	}
}

// Q-019.AC-01 (supersedes M-004.AC-04) as M-004 D-32 amends D-04: a
// name hint applies only when its words end the name, so a setting
// whose name holds a hint word before other words keeps its value; a
// name that ends with a hint still gets the hint's replacement.
func TestSweepAppliesANameHintOnlyWhenItsWordsEndTheName(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "d32 hints")
	for _, c := range [][2]string{
		{"email_type", "html"}, {"geo_ip_enabled", "1"}, {"woocommerce_email_base_color", "#7f54b3"},
		{"email_base_color", "#7f54b3"}, {"phone_format", "national"}, {"ip_lookup_service", "kcnry-lookup"},
		{"city_list_enabled", "yes"}, {"api_key_enabled", "yes"}, {"password_strength_meter", "on"},
		{"first_name_label", "Kcnry First"}, {"secret_question_label", "Kcnry pet"},
	} {
		if got, n := s.Value(c[1], c[0], 0); got != c[1] || n != (sweep.Counts{}) {
			t.Errorf("%s = %q: %q, %+v; want it as it is", c[0], c[1], got, n)
		}
	}
	if got, n := s.Value("5550100", "billing_phone", 0); samePhoneShape(got, "5550100") != "" || n != (sweep.Counts{NameHint: 1}) {
		t.Errorf("billing_phone = 5550100: %q, %+v; want a number of D-06, 1 name hint", got, n)
	}
	if got, n := s.Value("Scnry Mario", "billing_contact_email", 0); got != emailRule(t, gen, "Scnry Mario") || n != (sweep.Counts{NameHint: 1}) {
		t.Errorf("billing_contact_email = Scnry Mario: %q, %+v; want the email rule's replacement", got, n)
	}
	if got, n := s.Value("Scnry-key-77", "acme_api_key", 0); got != "" || n != (sweep.Counts{NameHint: 1}) {
		t.Errorf("acme_api_key = Scnry-key-77: %q, %+v; want empty", got, n)
	}
	if got, n := s.Value("n/a", "order_ip", 0); !isReplacementAddr(got) || n != (sweep.Counts{NameHint: 1}) {
		t.Errorf("order_ip = n/a: %q, %+v; want an address of 240.0.0.0/4 or 2001:db8::/32", got, n)
	}
}

// isReplacementAddr reports whether v is an address of the IP rule's
// ranges: 240.0.0.0/4 for IPv4 (M-010.AC-05, D-01), 2001:db8::/32 for
// IPv6 (M-003 D-07).
func isReplacementAddr(v string) bool {
	a, err := netip.ParseAddr(v)
	if err != nil {
		return false
	}
	for _, p := range []string{"240.0.0.0/4", "2001:db8::/32"} {
		if netip.MustParsePrefix(p).Contains(a) {
			return true
		}
	}
	return false
}
