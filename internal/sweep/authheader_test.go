package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-020.AC-02, edges of the text forms: where a credential ends inside
// quotes, escapes, and parameters, and what is no header or no
// credential.
func TestSweepFindsWhereTheCredentialOfAHeaderEnds(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "authorization headers")
	for _, c := range []struct{ in, want string }{
		// JSON inside a text keeps its quotes, also when it is written twice.
		{`log {"Authorization":"Digest username=\"bob\", response=\"9f86\"","a":"b"}`, `log {"Authorization":"Digest ","a":"b"}`},
		{`log {"body":"{\"Authorization\":\"Basic c2\\\/Nu=\",\"a\":\"b\"}"}`, `log {"body":"{\"Authorization\":\"Basic \",\"a\":\"b\"}"}`},
		{`log {"raw":"GET \/\r\nAuthorization: Basic c2\/Nu=\r\nAccept: *\/*"}`, `log {"raw":"GET \/\r\nAuthorization: Basic \r\nAccept: *\/*"}`},
		{`log {"raw":"Authorization: Basic c2Nu=","a":"b"}`, `log {"raw":"Authorization: Basic ","a":"b"}`},
		{`log {"raw":"GET\nAuthorization: Basic c2Nu=","a":"b"}`, `log {"raw":"GET\nAuthorization: Basic ","a":"b"}`},
		{`log {"raw":"GET\nAuthorization: Hawk id=\"d h\", ext=\"\", mac=\"6R4=\"\nHost: h"}`, `log {"raw":"GET\nAuthorization: Hawk \nHost: h"}`},
		{`log {"Authorization":["Bearer scnry77"],"a":"b"}`, `log {"Authorization":["Bearer "],"a":"b"}`},
		{`log {"Authorization":"Bearer scnry77`, `log {"Authorization":"Bearer `},
		{"'Authorization' => 'Basic c2Nu=',\n'a' => 'b'", "'Authorization' => 'Basic ',\n'a' => 'b'"},
		// Without quotes, the text after the credential stays.
		{`Authorization: Digest username="bob", realm="My shop", response="9f86" sent`, "Authorization: Digest  sent"},
		{"(Authorization: Bearer scnry77), status 200", "(Authorization: Bearer ), status 200"},
		{"Authorization: Bearer scnry77, status=200", "Authorization: Bearer , status=200"},
		{"<p>authorization: Bearer scnry77</p>", "<p>authorization: Bearer </p>"},
		// A scheme that is not on the list goes with the credential.
		{"Authorization: AcmeKey scnry-77\nHost: h", "Authorization: \nHost: h"},
		{"Authorization: scnry77 Host: h", "Authorization:  Host: h"},
		// No header, or no credential.
		{"X-Authorization: Kcnry77", "X-Authorization: Kcnry77"},
		{"payment_authorization: Kcnry77", "payment_authorization: Kcnry77"},
		{"Authorization::check(Kcnry77)", "Authorization::check(Kcnry77)"},
		{"Authorization: pending for the order 1042", "Authorization: pending for the order 1042"},
		{`log {"authorization":"1","a":"b"}`, `log {"authorization":"1","a":"b"}`},
		{"Authorization: Bearer <token>", "Authorization: Bearer <token>"},
		{"Authorization: Basic ", "Authorization: Basic "},
		{"Authorization:", "Authorization:"},
		{`Authorization: "`, `Authorization: "`},
		{`"Authorization\`, `"Authorization\`},
	} {
		want := sweep.Counts{}
		if c.want != c.in {
			want.Token = 1
		}
		if got, n := s.Sweep(c.in, sweep.Field{}); got != c.want || n != want {
			t.Errorf("%q:\n got %q, %+v\nwant %q, %+v", c.in, got, n, c.want, want)
		}
	}
}

// Q-020.AC-02: a credential that the never list names stays, as a token
// does.
func TestSweepKeepsAHeaderCredentialOfTheNeverList(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "authorization never list")
	s.Never([]string{"kcnry-77"})
	const in = "Authorization: Bearer Kcnry-77\nHost: h"
	if got, n := s.Sweep(in, sweep.Field{}); got != in || n != (sweep.Counts{Never: 1}) {
		t.Errorf("%q: %q, %+v; want it as it is, counted under Never", in, got, n)
	}
}
