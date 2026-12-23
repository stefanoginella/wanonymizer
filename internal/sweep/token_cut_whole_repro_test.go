package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// M-004 F-17: a token is cut out whole, also by a token rule whose first
// non-empty group is not the secret (AC-02, D-08). Such a rule used to cut
// only a fragment of the token.
func TestTokenCutWhole(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "f17")
	cases := []struct{ name, token, secret string }{
		{"microsoft-teams-webhook", "https://acme.webhook.office.com/webhookb2/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee@ffffffff-abab-cdcd-efef-abcdefabcdef/IncomingWebhook/scnryabcdefabcdefabcdefabcdefabc/bbbbbbbb-cccc-dddd-eeee-ffffffffffff", "IncomingWebhook/scnryabcdefabcdefabcdefabcdefabc"},
		{"jwt-base64", "ZXlKaGJHY2lPaUpJVXpJMU5pSXNJblI1Y0NJNklrcFhWQ0o5LmV5SnpkV0lpT2lKelkyNXllU0o5LmMyTnVjbmx6WTI1eWVYTmpibko1YzJOdWNubHpZMjV5ZVE=", "LmMyTnVjbmx6WTI1eWVYTmpibko1"},
	}
	for _, c := range cases {
		for _, v := range []string{c.token, "see " + c.token + " here"} {
			got, n := s.Value(v, "", 0)
			t.Logf("%s: in=%q out=%q counts=%+v", c.name, v, got, n)
			if strings.Contains(got, c.secret) {
				t.Errorf("%s: token not cut out whole: %q", c.name, got)
			}
			if v == c.token && got != "" {
				t.Errorf("%s: a value that is all token is not empty: %q", c.name, got)
			}
		}
	}
}
