package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// neverEntries is a never list as a local file holds it.
var neverEntries = []string{"Help@Acme-Shop.it", "+1 202-555-0100", "93.184.216.34"}

// neverValues are free-text values that hold never entries, in another
// ASCII case than the list, beside values that the sweep replaces.
var neverValues = []string{
	"Write to HELP@acme-shop.IT, or scnry.buyer@scnry-mail.it",
	"Call +1 202-555-0100 now, not +1 202-555-0199",
	"Seen from 93.184.216.34 and 2a00:1450:4001:82a::200f",
	"help@acme-shop.it and +1 202-555-0100 and 93.184.216.34",
}

// M-006.AC-06, D-08 (M-009 D-01: the output is the same on one core and
// many): the never list filters the detections in the sweep, so a sweep
// that takes its spans from an Ahead, as the workers find them, gives the
// output and the counts of a sweep that runs the detectors itself.
func TestNeverEntriesStayAlikeWithDetectionAhead(t *testing.T) {
	const seed = "m006 never ahead"
	alone, _ := newSweeper(t, pseudo.Realistic, seed)
	alone.Never(neverEntries)
	ahead, _ := newSweeper(t, pseudo.Realistic, seed)
	ahead.Never(neverEntries)
	a := sweep.NewAhead()
	for _, v := range neverValues {
		ahead.Detect(a, []byte(v))
	}
	ahead.UseAhead(a, nil)
	kept := []int{1, 1, 1, 3} // the never entries of each value (F-13)
	for i, v := range neverValues {
		want, wc := alone.Value(v, "message", 0)
		got, gc := ahead.Value(v, "message", 0)
		if got != want || gc != wc {
			t.Errorf("%q: %q %+v with the spans ahead, want %q %+v", v, got, gc, want, wc)
		}
		if gc.Never != kept[i] {
			t.Errorf("%q: Never %d, want %d, one per kept detection", v, gc.Never, kept[i])
		}
	}
	got, _ := ahead.Value(neverValues[3], "message", 0)
	if got != neverValues[3] {
		t.Errorf("a value of never entries alone came out %q, want it as it is", got)
	}
}

// M-006.AC-06, D-08: under a phone hint, a number equal to a never entry
// stays, and the other number beside it is replaced; the phone rule
// (Phone) reads no never list and replaces both. A number written in
// another form than the entry is no entry: the sweep replaces it.
func TestNeverPhoneUnderAPhoneHintAndInAnotherForm(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "m006 never phone")
	s.Never(neverEntries)
	const v = "+1 202-555-0100 or +1 202-555-0199"
	got, c := s.Value(v, "phone", 0)
	other, ok := strings.CutPrefix(got, "+1 202-555-0100 or ")
	if !ok || other == "+1 202-555-0199" || len(other) != len("+1 202-555-0199") || c.Never != 1 {
		t.Errorf("phone hint: %q %+v, want the never number kept, the other replaced, Never 1", got, c)
	}
	if ruled := s.Phone(v, sweep.Field{}); strings.Contains(ruled, "202-555-0100") || strings.Contains(ruled, "202-555-0199") {
		t.Errorf("phone rule: %q, want both numbers replaced", ruled)
	}
	const form = "Call +1 (202) 555-0100 now"
	if got, c := s.Value(form, "message", 0); got == form || c.Never != 0 || c.Phone != 1 {
		t.Errorf("%q came out %q %+v, want its number replaced and Never 0", form, got, c)
	}
}

// M-006.AC-06, D-08: the count is of what the never list stopped the
// sweep from replacing: a value equal to an entry that the sweep would not
// replace anyway (no detector, hint, or known user) is no kept value.
func TestNeverCountsOnlyWhatTheSweepWouldReplace(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "m006 never count")
	s.Never([]string{"helpdesk team"})
	if got, c := s.Value("Helpdesk Team", "note", 0); got != "Helpdesk Team" || c != (sweep.Counts{}) {
		t.Errorf("a value no sweep replaces came out %q %+v, want it as it is with no count", got, c)
	}
	s.Know("Helpdesk Team", "Ann Example")
	if got, c := s.Value("HELPDESK TEAM", "note", 0); got != "HELPDESK TEAM" || c != (sweep.Counts{Never: 1}) {
		t.Errorf("a known user's value came out %q %+v, want it kept with Never 1", got, c)
	}
}
