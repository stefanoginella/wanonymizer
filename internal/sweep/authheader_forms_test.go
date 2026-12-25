package sweep_test

import "testing"

// Q-020 F-01, F-11, F-12, F-13, F-17, F-33: the whole credential after a
// scheme is cut out, however its parameters are written, and the text
// after the header stays.
func TestSweepCutsTheWholeCredentialAfterAScheme(t *testing.T) {
	texts := []secretText{
		// No space after a comma, a space before it, no comma, spaces
		// around the =, and a header over folded lines.
		{"Authorization: Digest username=\"scnry1\",realm=\"scnry2\",response=\"scnry3\"\nX-A: 1", "Authorization: Digest \nX-A: 1"},
		{"Authorization: Digest username=\"scnry1\",algorithm=MD5,response=\"scnry3\"\nX-A: 1", "Authorization: Digest \nX-A: 1"},
		{"Authorization: OAuth oauth_consumer_key=\"scnry1\",oauth_token=\"scnry2\"\nX-A: 1", "Authorization: OAuth \nX-A: 1"},
		{"Authorization: Digest username=\"bob\",\r\n  response=\"scnry7f\"\r\nHost: h", "Authorization: Digest \r\nHost: h"},
		{"Authorization: Digest username=\"bob\" , realm=\"s\" , response=\"scnry7f\"\nX: 1", "Authorization: Digest \nX: 1"},
		{"Authorization: Digest username=\"bob\" realm=\"s\" response=\"scnry7f\"\nX: 1", "Authorization: Digest \nX: 1"},
		{"Authorization: Digest username = \"bob\", response = \"scnry7f\"\nX: 1", "Authorization: Digest \nX: 1"},
		{"Authorization: Digest realm=\"my\r\n shop\", response=\"scnry7f\"\r\nHost: h", "Authorization: Digest \r\nHost: h"},
		{"Authorization: Bearer\r\n scnry7f3a\r\nHost: h", "Authorization: Bearer\r\n \r\nHost: h"},
		{`log {"raw":"Authorization: Digest username=\"bob\",\r\n response=\"scnry7f\"\r\nHost: h"}`, `log {"raw":"Authorization: Digest \r\nHost: h"}`},
		// Quoted values that hold marks, line-end letters, and quotes.
		{"Authorization: Digest realm=\".shop\", username=\"bob\", response=\"scnry7f\"\nX: 1", "Authorization: Digest \nX: 1"},
		{"Authorization: Digest username=\"CORP\\rossi\", realm=\"s\", response=\"scnry7f\"\nX: 1", "Authorization: Digest \nX: 1"},
		{`log {"raw":"Authorization: Digest username=\"CORP\\rossi\", response=\"scnry7f\"\r\nHost: h"}`, `log {"raw":"Authorization: Digest \r\nHost: h"}`},
		{"[\"Authorization\"]=>\n  string(44) \"Digest username=\"bob\", response=\"scnry7f\"\"\n  [\"b\"]=>", "[\"Authorization\"]=>\n  string(44) \"Digest \"\n  [\"b\"]=>"},
		// A credential in quotes, with letters outside ASCII, after a
		// scheme that comes twice, and a second one after a comma.
		{"Authorization: Bearer \"scnry7f3a\"\nX: 1", "Authorization: Bearer \"\"\nX: 1"},
		{"Authorization: Bearer scnrypässword x", "Authorization: Bearer  x"},
		{"Authorization: Bearer Bearer scnryhorse", "Authorization: Bearer Bearer "},
		{"Authorization: Basic scnryhorse, Bearer scnrypony", "Authorization: Basic , Bearer "},
		// A scheme that is not on the list, with parameters.
		{"Authorization: Signature keyId=\"scnry1\",algorithm=\"hs2019\",signature=\"scnry2\"\nX-A: 1", "Authorization: Signature \nX-A: 1"},
		// A credential with a bracket and a mark in it.
		{"Authorization: Bearer scnry7f3a)!scnry9c2e then", "Authorization: Bearer  then"},
		// A scheme with nothing after it, as in the output of a run.
		{"Array\n(\n    [Authorization] => Basic \n    [Host] => kcnry.it\n)", ""},
		{"Array\n(\n    [HTTP_AUTHORIZATION] => \n    [HTTP_X_ID] => kcnry77\n)", ""},
		{"Authorization: Bearer\n  Accept: */*", ""},
		{`$h = array( 'Authorization' => 'Bearer ' . $token, 'b' => "c" );`, ""},
		{`log {"raw":"GET\nAuthorization: Basic ","a":"b"}`, ""},
	}
	for _, scheme := range []string{"Basic", "bearer", "Digest", "Negotiate", "NTLM", "OAuth", "Token", "ApiKey", "Hawk", "AWS", "AWS4-HMAC-SHA256"} {
		texts = append(texts, secretText{"Authorization: " + scheme + " scnryhorse now", "Authorization: " + scheme + "  now"})
	}
	checkSecretTexts(t, texts)
}

// Q-020 F-07, F-15, F-16: the credential is found behind what a log or a
// page writes between the name of a header and its value.
func TestSweepFindsTheValueOfAHeaderInEachFormOfALog(t *testing.T) {
	checkSecretTexts(t, []secretText{
		// Lists: as PHP prints them, and in JSON over several lines.
		{"Array\n(\n    [Authorization] => Array\n        (\n            [0] => Bearer scnry7f3a\n            [1] => Basic scnryhorse\n        )\n\n    [Host] => Array\n",
			"Array\n(\n    [Authorization] => Array\n        (\n            [0] => Bearer \n            [1] => Basic \n        )\n\n    [Host] => Array\n"},
		{"log {\n  \"Authorization\": [\n    \"Bearer scnry7f3a\"\n  ],\n  \"b\": 1\n}", "log {\n  \"Authorization\": [\n    \"Bearer \"\n  ],\n  \"b\": 1\n}"},
		{"'Authorization' => \n  array (\n    0 => 'Bearer scnry7f3a',\n    1 => 'scnryhorse',\n  ),\n 'Host' => 1", "'Authorization' => \n  array (\n    0 => 'Bearer ',\n    1 => '',\n  ),\n 'Host' => 1"},
		{"log {\"Authorization\":[\"Bearer scnry7f3a\", \"Basic scnry9c2e\"],\"b\":1}", "log {\"Authorization\":[\"Bearer \", \"Basic \"],\"b\":1}"},
		{"[\"Authorization\"]=>\n  array(1) {\n    [0]=>\n    string(16) \"Bearer scnry7f3a\"\n  }", "[\"Authorization\"]=>\n  array(1) {\n    [0]=>\n    string(16) \"Bearer \"\n  }"},
		// HTML around the name and the value, and entities for quotes.
		{`<i data-a="{&quot;Authorization&quot;:&quot;Basic scnry7f3a&quot;,&quot;b&quot;:1}">`, `<i data-a="{&quot;Authorization&quot;:&quot;Basic &quot;,&quot;b&quot;:1}">`},
		{`<strong>Authorization:</strong> Bearer scnry7f3a</p>`, `<strong>Authorization:</strong> Bearer </p>`},
		{`<dt>Authorization</dt><dd>Bearer scnry7f3a</dd>`, `<dt>Authorization</dt><dd>Bearer </dd>`},
		{`<p>Authorization: Bearer <code>scnry7f3a</code></p>`, `<p>Authorization: Bearer <code></code></p>`},
		{`<Authorization>scnry7f3a</Authorization>`, `<Authorization></Authorization>`},
		{`curl -H &#039;Authorization: Bearer scnry7f3a&#039; https://k.it`, `curl -H &#039;Authorization: Bearer &#039; https://k.it`},
		{`Authorization:&nbsp;Bearer&nbsp;scnry7f3a&lt;`, `Authorization:&nbsp;Bearer&nbsp;&lt;`},
		{`<input name="Authorization" value="Bearer scnry7f3a">`, `<input name="Authorization" value="Bearer ">`},
		{`\u0022Authorization\u0022:\u0022Bearer scnry7f3a\u0022`, `\u0022Authorization\u0022:\u0022Bearer \u0022`},
		{"**Authorization:** Bearer scnry7f3a", "**Authorization:** Bearer "},
		// The server's name of the header, var_dump(), a call, a pair of
		// name and value, serialized data, and a percent-encoded text.
		{"HTTP_AUTHORIZATION=Basic scnry7f3a==\nHTTP_HOST=k.it", "HTTP_AUTHORIZATION=Basic \nHTTP_HOST=k.it"},
		{"[\"HTTP_AUTHORIZATION\"]=>\n  string(26) \"Basic scnry7f3a\"\n  [\"b\"]=>", "[\"HTTP_AUTHORIZATION\"]=>\n  string(26) \"Basic \"\n  [\"b\"]=>"},
		{`x.setRequestHeader("Authorization", "Bearer scnry7f3a"); x.send()`, `x.setRequestHeader("Authorization", "Bearer "); x.send()`},
		{`x.setRequestHeader("Authorization", "scnryhorse"); x.send()`, `x.setRequestHeader("Authorization", ""); x.send()`},
		{`log [{"name":"Authorization","value":"Bearer scnry7f3a"},{"name":"b"}]`, `log [{"name":"Authorization","value":"Bearer "},{"name":"b"}]`},
		{`log s:13:"Authorization";s:16:"Bearer scnry7f3a";s:1:"b";`, `log s:13:"Authorization";s:16:"Bearer ";s:1:"b";`},
		{`log s:13:"Authorization";a:1:{i:0;s:16:"Bearer scnry7f3a";}`, `log s:13:"Authorization";a:1:{i:0;s:16:"Bearer ";}`},
		{"raw=Authorization%3A%20Bearer%20scnry7f3a%0D%0AHost%3A%20h", "raw=Authorization%3A%20Bearer%20%0D%0AHost%3A%20h"},
		// The names of headers in a list, and a class, are followed by no
		// value.
		{`log {"allow_headers":["Authorization","X-WP-Nonce-77"]} end`, ""},
		{`log a:2:{i:0;s:13:"Authorization";i:1;s:10:"X-WP-Nonce";}`, ""},
		{"RewriteRule .* - [E=HTTP_AUTHORIZATION:%{HTTP:Authorization}]", ""},
		{"$authorization = $request->get_header( 'x_acme' );", ""},
	})
}

// Q-020 F-09, F-14, F-18, F-34: with no scheme before it, the whole value
// is cut out where it stands in quotes, in a list, or behind a name in
// quotes or brackets; in a plain text only a word that can be a secret.
func TestSweepReadsAHeaderWithNoKnownScheme(t *testing.T) {
	checkSecretTexts(t, []secretText{
		{`log {"Authorization":"scnryhorse","b":1}`, `log {"Authorization":"","b":1}`},
		{`log {"Authorization":"scnry horse of mine","b":1}`, `log {"Authorization":"","b":1}`},
		{"Array\n(\n    [Authorization] => scnry horse\n    [b] => 1\n)", "Array\n(\n    [Authorization] => \n    [b] => 1\n)"},
		// A flag, a number, null, an object, and a link stay.
		{`log {"authorization":{"id":"5O190127"}} end`, ""},
		{`log {"authorization":[{"id":1}]} end`, ""},
		{"Array\n(\n    [authorization] => Array\n        (\n            [id] => 5O190127\n        )\n)", ""},
		{"'authorization' => \n  array (\n    'id' => '5O190127',\n  ),", ""},
		{`log {"authorization":null,"b":1}`, ""},
		{`log {"authorization":"49.90","b":1}`, ""},
		{`log {"authorization":["true","1042"],"b":1}`, ""},
		{`log {"authorization":"https://kcnry.it/oauth2/authorize","b":1}`, ""},
		// Words before the credential, and a sentence.
		{"Authorization: AcmeKey client scnry7f3a9c2e", "Authorization:  client "},
		{"Authorization: Custom scheme scnry7f3a9c2e", "Authorization: Custom scheme "},
		{"Authorization: Custom one two scnry77", "Authorization: Custom one two "},
		{"Authorization: Custom one two three kcnry77", ""},
		{"Authorization: scnrypässword77 x", "Authorization:  x"},
		{"Authorization: pending 1042", ""},
		{"Payment authorization: 49.90 EUR captured", ""},
		{"Authorization: approved (ID 4821) by the bank", ""},
		{"Authorization: pending. Order KC1042 waits", ""},
		{"Authorization: see https://kcnry.it/docs/2 first", ""},
		{"Authorization:\n\nPOST /v2/orders HTTP/1.1", ""},
		// The limits of a word that can be a secret.
		{"Authorization: kcnryqwertzuiop now", ""}, // 15 letters
		{"Authorization: scnryqwertzuiopa now", "Authorization:  now"},
		{"Authorization: scnryHorse now", "Authorization:  now"},
		{"Authorization: Kcnryhorse now", ""},
	})
}

// Q-020 F-29: the names under which PHP and a web server give the same
// headers, as a field and in a text.
func TestSweepReadsTheServerNamesOfAnAuthorizationHeader(t *testing.T) {
	var emptied, kept []hintedField
	for _, n := range []string{"REDIRECT_HTTP_AUTHORIZATION", "HTTP_PROXY_AUTHORIZATION"} {
		emptied = append(emptied, hintedField{[]string{n}, "Basic scnry7f3a"})
		kept = append(kept, hintedField{[]string{n}, "1"}, hintedField{[]string{"acme_" + n}, "Kcnry7f3a"})
		checkSecretTexts(t, []secretText{
			{"    [" + n + "] => Basic scnry7f3a\n    [b] => 1", "    [" + n + "] => Basic \n    [b] => 1"},
		})
	}
	checkHintedFields(t, emptied, kept)
}
