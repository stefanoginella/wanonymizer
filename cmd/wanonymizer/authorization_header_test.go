package main

import (
	"slices"
	"strings"
	"testing"
)

// Q-020.AC-02 (D-01): a value under the name of an authorization header,
// in any case, is empty in every place where the sweep meets it; a flag
// there stays, and so do the payment fields that hold the word.
func TestAnonymizeEmptiesAuthorizationHeadersAndKeepsPaymentAuthorizations(t *testing.T) {
	var emptied, kept []secretField
	for _, n := range []string{"Authorization", "Proxy-Authorization", "HTTP_AUTHORIZATION", "authorization"} {
		for _, v := range []string{"Basic c2NucnkScnry9kQ==", "Bearer scnry.7f3a9c2e", "Scnry7f3a9c2e"} {
			emptied = append(emptied, secretField{n, v})
		}
		for _, f := range secretFlags {
			kept = append(kept, secretField{n, f})
		}
	}
	for _, n := range []string{
		"authorization_code", "authorization_id", "authorization_status", "_acme_authorization_code", "payment_authorization",
	} {
		kept = append(kept, secretField{n, "KCNRY7A118245XK"})
	}
	checkSecretFields(t, emptied, kept)
}

// headerText is a text that holds a header: the text up to its value,
// the scheme of its credential, the credential, and the text after it.
type headerText struct{ before, scheme, credential, after string }

func (h headerText) text() string { return h.before + h.scheme + h.credential + h.after }

// cut returns the forms of the text once its credential is cut out: AC-02
// leaves open whether the scheme and the space before the credential go
// with it.
func (h headerText) cut() []string {
	return []string{
		h.before + h.scheme + h.after, h.before + strings.TrimSuffix(h.scheme, " ") + h.after,
		h.before + h.after, strings.TrimSuffix(h.before, " ") + h.after,
	}
}

// Q-020.AC-02: in a text, the credential after the name of an
// authorization header is cut out, in each form in which a log writes a
// header, and every byte around it stays; a text on the authorization of
// a payment stays as it is.
func TestAnonymizeCutsTheCredentialOfAnAuthorizationHeaderOutOfText(t *testing.T) {
	texts := []headerText{
		{"POST /v1/orders HTTP/1.1\r\nHost: api.kcnry.it\r\nAuthorization: ", "Basic ", "c2NucnkScnry9kQ==", "\r\nAccept: */*\r\n\r\nkcnry body"},
		{"CONNECT kcnry\nProxy-Authorization: ", "Bearer ", "scnry.7f3a9c2e-51d8_x", "\nX-Kcnry: 1"},
		{"curl -H 'Authorization: ", "Bearer ", "scnry7f3a9c2e", "' https://api.kcnry.it/v1/orders"},
		{"> authorization: ", "Bearer ", "scnry7f3a9c2e", "\n> accept: */*"},
		{`DEBUG request {"headers":{"Authorization":"`, "Basic ", "c2NucnkScnry9kQ==", `","Accept":"*/*"},"body":"kcnry"}`},
		{"Array\n(\n    [HTTP_HOST] => kcnry.it\n    [HTTP_AUTHORIZATION] => ", "Basic ", "c2NucnkScnry9kQ==", "\n    [HTTP_ACCEPT] => */*\n)\n"},
		{"Kcnry log\nAuthorization: ", "", "scnry7f3a9c2e51d8", "\nX-Kcnry: 1"},
		{"Kcnry log\nAuthorization: ", "AWS4-HMAC-SHA256 ",
			"Credential=ScnryKeyId/20261201/eu-west-1/s3/aws4_request, SignedHeaders=host;x-amz-date, Signature=scnry9f86d081",
			"\nX-Kcnry: 1"},
		{"Kcnry log, Proxy-Authorization: ", "Basic ", "c2NucnkScnry9kQ==", ""},
	}
	fields := make([]secretField, len(texts))
	wants := make([][]string, len(texts))
	for i, h := range texts {
		fields[i], wants[i] = secretField{textField, h.text()}, h.cut()
	}
	// Two headers in one text.
	var both []string
	for _, a := range texts[0].cut() {
		for _, b := range texts[1].cut() {
			both = append(both, a+"\n"+b)
		}
	}
	fields, wants = append(fields, secretField{textField, texts[0].text() + "\n" + texts[1].text()}), append(wants, both)
	// Texts that hold the word with no credential of a header after it.
	for _, v := range []string{
		"authorization_code: KCNRY7A118245XK", `Payment {"authorization_id":"KCNRY7A118245XK"} captured`,
		"Array\n(\n    [authorization_code] => KCNRY7A118245XK\n)\n",
		"Authorization is pending for the kcnry order 1042", "The bank gave its authorization, kcnry",
	} {
		fields, wants = append(fields, secretField{textField, v}), append(wants, []string{v})
	}

	out, got := sweepSecretFields(t, "", fields)
	for i, places := range got {
		for place, v := range places {
			if !slices.Contains(wants[i], v) {
				t.Errorf("%q in %s:\n got %q\nwant %q", fields[i].value, place, v, wants[i][0])
			}
		}
	}
	assertNoCanary(t, "stdout", out, sweptCanary)
}
