package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-020.AC-01 (D-01, D-04), edges: a two-factor name counts in capitals,
// before an index, and beside or under a hint of another kind; a flag
// stays there, but not where an older secret hint covers it too.
func TestSweepReadsATwoFactorNameAtTheEndOfAName(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "two-factor names")
	for _, c := range []struct {
		path        []string
		value, want string
	}{
		{[]string{"MO2F_2FA_QR"}, "Scnry-77", ""},
		{[]string{"backup_code_1"}, "Scnry-77", ""},
		{[]string{"use_email_backup_codes"}, "Scnry-77", ""},
		{[]string{"backup_codes", "phone"}, "Scnry-77", ""},
		{[]string{"acme_phone_book", "backup_codes"}, "1", "1"},
		{[]string{"acme_secret", "backup_codes"}, "1", ""},
		{[]string{"backup_codes", "acme_secret"}, "1", ""},
	} {
		want := sweep.Counts{}
		if c.want != c.value {
			want.NameHint = 1
		}
		if got, n := s.Sweep(c.value, sweep.Field{Path: c.path}); got != c.want || n != want {
			t.Errorf("%q = %q: %q, %+v; want %q, %+v", c.path, c.value, got, n, c.want, want)
		}
	}
}

// Q-020.AC-03 (D-01, D-04), edges: which words count when they are written
// together with another word, in capitals and before an index too, and
// which stay because a common word or a setting ends with them.
func TestSweepReadsASecretWordJoinedToTheLastWordOfAName(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "joined secret words")
	for _, c := range []struct {
		path  []string
		value string
		empty bool
	}{
		{[]string{"apppasswords"}, "Scnry-77", true},
		{[]string{"smtppasswd"}, "Scnry-77", true},
		{[]string{"acme_dbpwd"}, "Scnry-77", true},
		{[]string{"appsecrets"}, "Scnry-77", true},
		{[]string{"googleapikey"}, "Scnry-77", true},
		{[]string{"googleapikeys"}, "Scnry-77", true},
		{[]string{"stripesecretkey"}, "Scnry-77", true},
		{[]string{"awsaccesskey"}, "Scnry-77", true},
		{[]string{"privatekey"}, "Scnry-77", true},
		{[]string{"acmelicensekey"}, "Scnry-77", true},
		{[]string{"acmelicencekey"}, "Scnry-77", true},
		{[]string{"encryptionkey"}, "Scnry-77", true},
		{[]string{"authkey"}, "Scnry-77", true},
		{[]string{"TWILIOTOKEN"}, "Scnry-77", true},
		{[]string{"twiliotoken_2"}, "Scnry-77", true},
		{[]string{"email_twiliotoken"}, "Scnry-77", true},
		{[]string{"twiliotoken", "phone"}, "Scnry-77", true},
		{[]string{"cache_bypass"}, "Kcnry-77", false},
		{[]string{"compass"}, "Kcnry-77", false},
		{[]string{"monkey"}, "Kcnry-77", false},
		{[]string{"hotkey"}, "Kcnry-77", false},
		{[]string{"sitekey"}, "Kcnry-77", false},
		{[]string{"publickey"}, "Kcnry-77", false},
		{[]string{"maxtokens"}, "4096", false},
	} {
		want, counts := c.value, sweep.Counts{}
		if c.empty {
			want, counts.NameHint = "", 1
		}
		if got, n := s.Sweep(c.value, sweep.Field{Path: c.path}); got != want || n != counts {
			t.Errorf("%q = %q: %q, %+v; want %q, %+v", c.path, c.value, got, n, want, counts)
		}
	}
}
