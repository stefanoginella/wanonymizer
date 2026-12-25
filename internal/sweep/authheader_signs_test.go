package sweep_test

import "testing"

// Q-020 F-44, F-45, F-48: where no strong sign says that the value of a
// header comes, as after a heading or in any other call, only a known
// scheme with a word that can be a secret, or with parameters, is read.
func TestSweepReadsAHeaderNameWithNoStrongSignByItsSchemeOnly(t *testing.T) {
	checkSecretTexts(t, []secretText{
		// A heading, a list, and a table head.
		{"<h2>Credit Card Authorization</h2>\n<!-- /wp:heading -->\n\n<!-- wp:shortcode -->\n[gravityform id=\"3\" title=\"false\"]", ""},
		{"<h2>Authorization</h2>\n[contact-form-7 id=\"123\" title=\"Card form\"]", ""},
		{"<h2>Authorization</h2>\n<p>Basic authentication sends a name.</p>", ""},
		{"<strong>Authorization</strong> token required", ""},
		{"<h3>Authorization</h3><p>PayPal sends the money later.</p>", ""},
		{"<li>Authorization</li><li>iPhone and iPad</li>", ""},
		{"<tr><th>Authorization</th><th>PayPal</th></tr>", ""},
		{"<tr><td>Authorization</td></tr><tr><td>PayPal</td></tr>", ""},
		{"<h2>Authorization</h2><p>Bearer scnry7f3a</p>", "<h2>Authorization</h2><p>Bearer </p>"},
		{"<h2>Authorization</h2><p>Digest username=\"bob\", response=\"scnry\"</p>", "<h2>Authorization</h2><p>Digest </p>"},
		// The cell or the term after a name is a strong sign.
		{"<tr><th>Authorization</th>\n<td><code>scnry7f3a</code></td></tr>", "<tr><th>Authorization</th>\n<td><code></code></td></tr>"},
		{"<dt>Authorization</dt>\n<dd>scnry7f3a</dd>", "<dt>Authorization</dt>\n<dd></dd>"},
		// A call sets a header by its name; other calls and pairs do not.
		{"__( 'Authorization', 'acme-shop' )", ""},
		{"add_action('authorization', 'acme_authorize')", ""},
		{"define( 'AUTHORIZATION', 'acme-mode' )", ""},
		{"$request->get_header( 'authorization', 'none' )", ""},
		{`<!-- wp:acme/select {"options":[{"label":"Credit Card Authorization","value":"cc-auth"}]} /-->`, ""},
		{"r.setRequestProperty(\"Authorization\", \"Basic scnry7f3a\")", "r.setRequestProperty(\"Authorization\", \"Basic \")"},
		{"headers.set('Authorization', 'scnryhorse')", "headers.set('Authorization', '')"},
		{"$r->withHeader('Authorization', 'scnryhorse')", "$r->withHeader('Authorization', '')"},
		{`{name: "Authorization", value: "scnryhorse"}`, `{name: "Authorization", value: ""}`},
		// A shortcode and a style after a strong sign, and a list of Java.
		{"Authorization:\n[acme_button id=\"b3\" label=\"PayPal2\"]", ""},
		{".authorization:hover{color:#Ff00aa}", ""},
		{"{Authorization=[Signature id=\"a\", mac=\"scnry7\"], Host=[k.it]}", "{Authorization=[Signature ], Host=[k.it]}"},
	})
}

// Q-020 F-46, F-47: the variable, the call, or the number that code gives a
// header stays with each byte after it, and so does the scheme before it.
func TestSweepKeepsTheVariableThatCodeGivesAHeader(t *testing.T) {
	texts := []secretText{
		{`{"Authorization": Bearer scnry7f3a}`, `{"Authorization": Bearer }`},
		{"{Authorization: scnry7f3a9c2e, b: 1}", "{Authorization: , b: 1}"},
		{`log {"Authorization":"open scnry7f3a $x"}`, `log {"Authorization":""}`},
		{"curl -H 'Authorization: scnry7f3a9c2e' https://k.it", "curl -H 'Authorization: ' https://k.it"},
		{`log {"Authorization":"scnry$horse"}`, `log {"Authorization":""}`},
	}
	for _, code := range []string{
		"headers: {'Authorization': auth, 'Content-Type': 'application/json'}",
		"headers: { 'Authorization': auth },",
		`headers:{"Authorization":t},method:"POST"`,
		`log [{"authorization":null},{"id":1}] end`,
		`log [{"authorization":1},{"id":1}] end`,
		`log [{"authorization":null},{"authorization":null}] end`,
		`headers:{"Authorization":accessToken2,"b":c}`,
		"x.setRequestHeader('Authorization',accessToken2);x.send('b2C')",
		// A name with no quotes, in an object and in an assignment.
		"{headers:{Authorization:authToken,Accept:'a'}}",
		"{\n  Authorization: authToken\n}",
		"{'Authorization': token\n  otherToken2: 1}",
		"config.headers.Authorization = authToken\nreturn config",
		"var authorization=e.headers.authHeader;return authorization",
		"if (h.authorization === authHeader2) { next(); }",
		`n=t.authorization?t.authorization:"none1a"`,
		// A scheme, known or not, that code joins with a variable.
		"'Authorization' => 'Klaviyo-API-Key ' . $apiKey, 'b' => 'c'",
		"[ 'Authorization: Klaviyo-API-Key ' . $apiKey, 'b' ]",
		"{Authorization:`Bearer ${localStorage.getItem('accessToken')}`,b:'c'}",
		"\"Authorization: Bearer {$this->apiKey}\", \"b\"",
		"\"Authorization: AcmeKey $apiKey\", \"b\"",
		"'Authorization' => \"$authHeader\"",
		"sprintf( 'Authorization: Bearer %s', $t )",
		"Authorization: Bearer <?php echo esc_html( $apiToken2 ); ?>",
		// The same in the parameters of a credential.
		"'Authorization: Digest username=\"' . $u . '\", realm=\"' . $r . '\"'",
		"{'Authorization': 'Token token=' + token2, 'b': 'c'}",
		"`Digest`; h.set('Authorization', `Digest username=\"${u}\", response=\"${r}\"`)",
		// A placeholder of a manual, and a mask.
		"Authorization: Bearer {token}",
		"Authorization: Bearer <YOUR_TOKEN>",
		"Authorization: Bearer ****",
	} {
		texts = append(texts, secretText{code, ""})
	}
	checkSecretTexts(t, texts)
}

// Q-020 F-42, F-49: after a mark that separates the parameters of a link, a
// name with = right after it is a parameter, and any other one is a header.
func TestSweepTellsAHeaderFromAParameterOfALink(t *testing.T) {
	checkSecretTexts(t, []secretText{
		{"#Authorization: Bearer scnry7f3a", "#Authorization: Bearer "},
		{"host=k.it&Authorization: Bearer scnry7f3a", "host=k.it&Authorization: Bearer "},
		{"?Authorization: Bearer scnry7f3a", "?Authorization: Bearer "},
		{"a&amp;Authorization => scnry7f3a", "a&amp;Authorization => "},
		{"a%26Authorization%3A%20Bearer%20scnry7f3a", "a%26Authorization%3A%20Bearer%20"},
		{`<a href="https://k.it/?v=1&amp;authorization=scnry77&amp;page=kcnry2">`, `<a href="https://k.it/?v=1&amp;authorization=&amp;page=kcnry2">`},
		{`<a href="https://k.it/?v=1&#038;authorization=scnry77&#038;page=kcnry2">`, `<a href="https://k.it/?v=1&#038;authorization=&#038;page=kcnry2">`},
		{`<a href="https://k.it/?v=1&amp;authorization=1&amp;page=kcnry2">`, ""},
	})
}

// Q-020 F-51: a text in braces or square brackets is a credential inside
// quotes, and in a plain text when it is one word that can be a secret.
func TestSweepCutsACredentialInBraces(t *testing.T) {
	checkSecretTexts(t, []secretText{
		{`log {"Authorization":"{SCNRY7F3-9C2E-4A1B-8D7E-0123456789AB}","b":1}`, `log {"Authorization":"","b":1}`},
		{`log {"Authorization":"[scnryhorse]","b":1}`, `log {"Authorization":"","b":1}`},
		{`log {"authorization":"{\"type\":\"Bearer\",\"token\":\"scnry7f3a\"}","b":1}`, `log {"authorization":"","b":1}`},
		{"Authorization: {SCNRY7F3-9C2E-4A1B-8D7E-0123456789AB}\nX: 1", "Authorization: \nX: 1"},
		{"Authorization: [SCNRY7F3-9C2E]\nX: 1", "Authorization: []\nX: 1"},
		{"    [Authorization] => {SCNRY7F3-9C2E}\n    [b] => 1", "    [Authorization] => \n    [b] => 1"},
		{"Authorization: Bearer <scnry7f3a>", "Authorization: Bearer "},
		{"Authorization: {id:x7f3a9c2e}", ""},
		{"Authorization: {pending}", ""},
	})
}

// Q-020 F-12, F-43: the quote after the = of a parameter opens its value,
// whatever comes first in it and after its end, and a parameter with no
// value does not end the credential.
func TestSweepReadsEachParameterOfACredential(t *testing.T) {
	checkSecretTexts(t, []secretText{
		{"<p>Authorization: Hawk id=\"scnry1\", mac=\"+scnry7=\"</p>", "<p>Authorization: Hawk </p>"},
		{"(Authorization: Digest username=\"bob\", response=\".scnry7f\")", "(Authorization: Digest )"},
		{"Sent Authorization: Hawk id=\"scnry1\", mac=\"+scnry7=\". Then", "Sent Authorization: Hawk . Then"},
		{"[Authorization: Hawk mac='/scnry7'] then", "[Authorization: Hawk ] then"},
		{"Authorization: Hawk mac=\"+scnry7=\"", "Authorization: Hawk "},
		{"&quot;Authorization: Hawk mac='+scnry7='&quot;", "&quot;Authorization: Hawk &quot;"},
		{`{&quot;Authorization&quot;:&quot;Digest realm=&amp;quot;.x&amp;quot;, response=&amp;quot;scnry7&amp;quot;&quot;}`, `{&quot;Authorization&quot;:&quot;Digest &quot;}`},
		{"Authorization: Digest username=\"bob\", opaque=, response=\"scnry7f3a\"\nX: 1", "Authorization: Digest \nX: 1"},
		{"Authorization: Digest opaque=, username=\"scnry1\", response=\"scnry7f3a\"\nX: 1", "Authorization: Digest \nX: 1"},
		{"Authorization: OAuth realm=,oauth_token=\"scnry7f3a\"\nX: 1", "Authorization: OAuth \nX: 1"},
		{"Authorization: AcmeKey id=\"scnry1\", mac=\"scnry7f3a\"\nX: 1", "Authorization: \nX: 1"},
		{"Authorization: Digest opaque= ; response=\"scnry7f3a\"\nX: 1", "Authorization: Digest \nX: 1"},
		// The quote after a credential in base64 closes the text around it.
		{`log {"raw":"GET\nAuthorization: Basic scnryHorse=","<p>":"b"}`, `log {"raw":"GET\nAuthorization: Basic ","<p>":"b"}`},
	})
}

// Q-020 F-15: the scheme and the credential in tags of their own; the next
// paragraph is other text.
func TestSweepReadsACredentialInTheTagAfterItsScheme(t *testing.T) {
	checkSecretTexts(t, []secretText{
		{"<p>Authorization: <strong>Bearer</strong> <code>scnry7f3a</code></p>", "<p>Authorization: <strong>Bearer</strong> <code></code></p>"},
		{"<p>Authorization: <b>Bearer</b><i>scnryhorse</i></p>", "<p>Authorization: <b>Bearer</b><i></i></p>"},
		{"<p>Authorization: <b>Digest</b> username=\"bob\", response=\"scnry7\"</p>", "<p>Authorization: <b>Digest</b> </p>"},
		{"<p>Authorization: <b>Token</b> <code>Basic scnry7f3a</code></p>", "<p>Authorization: <b>Token</b> <code>Basic </code></p>"},
		{"<div>Authorization: Bearer</div><div>scnry7f3a</div>", "<div>Authorization: Bearer</div><div></div>"},
		{"<b>Authorization: Bearer</b> is the usual form", ""},
		{"<p>Authorization: Basic</p><p>WordPress asks for it.</p>", ""},
		{"<li>Authorization: Basic</li><li>PayPal</li>", ""},
	})
}
