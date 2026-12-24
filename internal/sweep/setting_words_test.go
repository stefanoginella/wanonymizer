package sweep_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-019.AC-01 (risk: personal data stays in the output): the setting words
// of the sweep are those of docs/sweep.md, each once, and none is a flag,
// a common login or mailbox name, or a given name or surname of a shipped
// name list, compared without case and accents.
func TestTheSettingWordsAreThoseOfTheDocsAndHoldNoName(t *testing.T) {
	words := sweep.SettingValues()
	checkDocsList(t, testutil.SettingWordsHeading, words)
	not := map[string]string{}
	for _, l := range testutil.Locales {
		for _, n := range append(pseudo.GivenNames(pseudo.Locale(l)), pseudo.Surnames(pseudo.Locale(l))...) {
			not[testutil.LoginForm(n)] = "the name " + n + " (" + l + ")"
		}
	}
	for _, w := range []string{"yes", "no", "on", "off", "true", "false", "0", "1"} {
		not[w] = "a flag"
	}
	for _, w := range []string{"admin", "info", "support", "sales"} {
		not[w] = "a common login or mailbox name"
	}
	for _, w := range words {
		if why, ok := not[testutil.LoginForm(w)]; ok {
			t.Errorf("the setting word %q is %s", w, why)
		}
	}
}

// Q-019.AC-01 (D-06; risk: personal data stays in the output): a value in
// the form of a placeholder in which a detector finds something is
// replaced under an email and an IP hint.
func TestSweepReplacesAPlaceholderThatHoldsAnAddressOrAKey(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "placeholder data")
	for _, h := range []hintedName{emailHint, ipHint} {
		for _, v := range []string{
			"{ip:93.184.216.34}", "{{ip:93.184.216.34}}", "{tel:00393471234567}", "{ghp_" + "FakeScnrymvK9Q6A7QEWqayCOv4cxGjEXw1n}",
		} {
			checkReplaced(t, s, gen, h, v)
		}
	}
}

// Q-019.AC-02 (D-19): under an IP hint, a placeholder of 4 characters is
// replaced, as its bytes can be an IPv4 address, but {ip} stays; one of
// another length, and each under an email hint, stays.
func TestSweepReplacesAPlaceholderOfFourBytesUnderAnIPHint(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "placeholders of 4 bytes")
	for _, v := range []string{"{ab}", "{IP}", "{a1}"} {
		checkReplaced(t, s, gen, ipHint, v)
		checkKept(t, s, emailHint, v)
	}
	for _, v := range []string{"{ip}", "{{ip}}", "{a}", "{abc}", "{{a}}"} {
		checkKept(t, s, ipHint, v)
	}
}

// Q-019.AC-01 (AC-05: a user's login still gets the replacement of that
// user): a value in the form of a setting that is a login gets the new
// login of its user under an email and an IP hint.
func TestSweepReplacesAKnownLoginInTheFormOfASettingUnderAHint(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "known setting forms")
	s.Know("10234", "new.login-abcd")
	for _, name := range []string{"contact_email", "client_ip"} {
		if got, c := s.Value("10234", name, 0); got != "new.login-abcd" || c != (sweep.Counts{KnownUser: 1}) {
			t.Errorf("the login 10234 under %s: %q, %+v; want the new login of its user", name, got, c)
		}
	}
}

// Q-019.AC-01 as M-004 D-29 keeps a UNIQUE column distinct (risk: the
// output does not import): a value that stays there and the replacements
// of the other originals differ, whether it comes before or after them.
func TestAUniqueColumnStaysDistinctAroundTheSettingsThatStay(t *testing.T) {
	digits := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
	var long []string
	for i := range 20 {
		long = append(long, "scnry"+strconv.Itoa(i)+"@scnry-mail.it")
	}
	for _, c := range []struct {
		column, name string
		limit        int
		stay, others []string
	}{
		{"a phone hint, one digit", "phone_ext_tel", 0, digits[:2], digits[2:7]},
		{"an email hint, one character", "contact_email", 1, digits, long},
	} {
		for _, first := range []bool{true, false} {
			for seed := range 20 {
				s, _ := newSweeper(t, pseudo.Realistic, "unique settings "+strconv.Itoa(seed))
				f := sweep.Field{Path: []string{c.name}, Limit: c.limit, Unique: true}
				vals := slices.Concat(c.others, c.stay)
				if first {
					vals = slices.Concat(c.stay, c.others)
				}
				holder := map[string]string{}
				for _, v := range vals {
					got, n := s.Sweep(v, f)
					if o, taken := holder[got]; taken {
						t.Fatalf("%s, settings first %v: %q and %q both got %q", c.column, first, o, v, got)
					}
					holder[got] = v
					if first && slices.Contains(c.stay, v) && (got != v || n != (sweep.Counts{})) {
						t.Errorf("%s: %q, before every other value: %q, %+v; want it as it is", c.column, v, got, n)
					}
					if got != v && n == (sweep.Counts{}) {
						t.Errorf("%s: %q became %q and is not counted", c.column, v, got)
					}
					if again, _ := s.Sweep(v, f); again != got {
						t.Errorf("%s: %q got %q, then %q", c.column, v, got, again)
					}
				}
			}
		}
	}
}
