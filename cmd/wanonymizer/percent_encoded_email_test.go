package main

import "testing"

// Q-020.AC-06: an email address written with %40, in any case, alone,
// inside a text, and in a plain or a percent-encoded link, becomes the
// replacement that the users table holds for the same address, also
// written with %40, in every place where the sweep meets it; every byte
// around it stays. The reserved addresses and the names of high-density
// images, which stay when they are written with @, stay with %40 too.
func TestAnonymizeReplacesAnEmailWrittenWithAPercentEncodedAtSign(t *testing.T) {
	texts := []sweptText{
		{"scnry.jane%40scnry-shop.it", janesMark},
		{"Scnry.Jane%40SCNRY-Shop.it", janesMark},
		{"Invite to scnry.jane%40scnry-shop.it, 2 seats left", "Invite to " + janesMark + ", 2 seats left"},
		{"https://kcnry-site.it/?user=scnry.jane%40scnry-shop.it&ref=7", "https://kcnry-site.it/?user=" + janesMark + "&ref=7"},
		{"https%3A%2F%2Fkcnry-site.it%2F%3Fuser%3Dscnry.jane%40scnry-shop.it%26ref%3D7",
			"https%3A%2F%2Fkcnry-site.it%2F%3Fuser%3D" + janesMark + "%26ref%3D7"},
		{"scnry.jane%40scnry-shop.it;scnry.jane%40scnry-shop.it", janesMark + ";" + janesMark},
	}
	for _, v := range []string{"To kcnry%40example.com", "https://kcnry-site.it/logo%402x.png", "Kcnry 50%40 off"} {
		texts = append(texts, sweptText{v, v})
	}
	checkSweptTexts(t, janesUser, texts, withJanesReplacement(t))
}

// Q-020.AC-06: an address written with %40 that is the whole value of a
// field with an email name gets the same replacement, written with %40.
func TestAnonymizeKeepsThePercentEncodedAtSignUnderAnEmailName(t *testing.T) {
	out, got := sweepSecretFields(t, janesUser, []secretField{{"contact_email", "scnry.jane%40scnry-shop.it"}})
	want := withJanesReplacement(t)(out, janesMark)
	for place, v := range got[0] {
		if v != want {
			t.Errorf("contact_email in %s: %q, want %q", place, v, want)
		}
	}
	assertNoCanary(t, "stdout", out, sweptCanary)
}
