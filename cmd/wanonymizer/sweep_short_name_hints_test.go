package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-021.AC-01 (D-01): f_name, l_name, author_name, and contact_no are
// name hints, also in camel case, with words around them, and with a
// number at the end. As a column of a table without a rule, a key
// without a rule, an array key, and a JSON property, each gives a first
// name, a last name, a full name, or a phone number of the same shape,
// for a phone written as digits only too. One original gets one
// replacement in all four places.
func TestAnonymizeReplacesNamesAndPhonesUnderShortFieldNames(t *testing.T) {
	kinds := []struct {
		kind, value string
		names       []string
		check       func(style, got string) string
	}{
		{"first name", "Scnry Maria", []string{"f_name", "billing_f_name", "fName", "f_name_2"}, nameCheck(hintFirst)},
		{"last name", "Scnry Rossi", []string{"l_name", "billing_l_name", "lName", "l_name_2"}, nameCheck(hintLast)},
		{"full name", "Scnry Mario Rossi", []string{"author_name", "review_author_name", "AuthorName", "author_name_2"}, nameCheck(hintFull)},
		{"phone", "3125550147", []string{"contact_no", "emergency_contact_no", "contactNo", "contact_no_2"},
			func(_, got string) string { return samePhoneForm(got, "3125550147") }},
	}
	var names, row []string
	for _, k := range kinds {
		for _, n := range k.names {
			names, row = append(names, n), append(row, k.value)
		}
	}
	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		t.Run(style, func(t *testing.T) {
			r, got := anonymizeFields(t, "", names, [][]string{row}, styleFlag(style)...)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary)
			assertNoValue(t, "stdout", r.stdout, []string{"3125550147"})
			i := 0
			for _, k := range kinds {
				first := got[0][i][0]
				for range k.names {
					for _, p := range got[0][i] {
						if why := k.check(style, p.value); why != "" {
							t.Errorf("%s = %q: %q is %s; want a new %s", p.where, k.value, p.value, why, k.kind)
						}
						if p.value != first.value {
							t.Errorf("%s = %q: %q, but %s of the same original holds %q", p.where, k.value, p.value, first.where, first.value)
						}
					}
					i++
				}
			}
		})
	}
}

// Q-021.AC-01, edges: a name that names a setting holds no hint, and a
// hint is a run of whole words, so pdf_name holds no f_name.
func TestAnonymizeKeepsValuesUnderNamesThatOnlyResembleShortFieldNames(t *testing.T) {
	assertFieldsKept(t, "", "Kcnry setting",
		"f_name_label", "l_name_required", "show_author_name", "contact_no_placeholder",
		"pdf_name", "url_name", "author_names_list", "contact_note")
}
