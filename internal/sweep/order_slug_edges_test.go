package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018.AC-03: only a real date and time in the exact form of WooCommerce
// makes a slug of an order. A phone number in any other form, or next to
// that date, is replaced, also when the sweep read an order slug with the
// same digits before.
func TestSweepReplacesAPhoneNumberInAFormCloseToAnOrderSlug(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "order slug edges")
	const slug = "order-apr-01-2018-0844-pm"
	for _, c := range []struct{ before, phone, after string }{
		{"order-apr-", "31-2018-0844", "-pm"},        // no such day
		{"order-apr-", "01-2018-1344", "-pm"},        // no hour of 12
		{"order-apr-", "01-2018-0044", "-pm"},        // no hour of 12
		{"order-apr-", "01-2018-0860", "-pm"},        // no such minute
		{"order-apr-", "01-2018-0844", ""},           // no am or pm
		{"order-apr-", "01-2018-0844", "-pmx"},       // no am or pm
		{"order-xpr-", "01-2018-0844", "-pm"},        // no month
		{"order-", "01-2018-0844", "-pm"},            // no month
		{"apr-", "01-2018-0844", "-pm"},              // no word before the month
		{"--apr-", "01-2018-0844", "-pm"},            // no word before the month
		{"orderapr-", "01-2018-0844", "-pm"},         // no month of its own
		{"Order-Apr-", "01-2018-0844", "-PM"},        // no slug: capital letters
		{"order-apr-", "01 2018 0844", "-pm"},        // no slug: spaces
		{slug + "-", "201-555-0123", ""},             // after the date
		{"", "201-555-0123", "-apr-01-2018-0844-pm"}, // before the date
		{"order-apr-", "201-555-0123", "-pm"},        // in the place of the date
	} {
		if got, n := s.Value(slug, "", 0); got != slug || n != (sweep.Counts{}) {
			t.Fatalf("Value(%q) = %q, %+v; want it as it is", slug, got, n)
		}
		v := c.before + c.phone + c.after
		got, n := s.Value(v, "", 0)
		if len(got) != len(v) || got[:len(c.before)] != c.before || got[len(v)-len(c.after):] != c.after || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want only %q replaced", v, got, n, c.phone)
			continue
		}
		if why := samePhoneShape(got[len(c.before):len(v)-len(c.after)], c.phone); why != "" {
			t.Errorf("Value(%q) = %q: %s", v, got, why)
		}
	}
}

// Q-018.AC-03, Q-018 F-14: an order slug stays whatever its year is.
func TestSweepKeepsAnOrderSlugOfEachYear(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "order slug years")
	for _, v := range []string{
		"order-apr-01-2009-0844-pm", "order-apr-01-2012-0844-pm",
		"order-apr-01-2026-0844-pm", "order-apr-01-2100-0844-pm",
	} {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
}

// Q-018.AC-03, Q-018 F-17: the word before the month can end in a letter
// outside ASCII.
func TestSweepKeepsAnOrderSlugAfterAWordOutsideASCII(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "order slug words")
	for _, v := range []string{"заказ-apr-01-2018-0844-pm", "commandé-apr-01-2018-0844-pm"} {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
}
