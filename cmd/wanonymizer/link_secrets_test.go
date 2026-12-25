package main

import "testing"

// embeddedPost is an embedded post as WordPress writes it: the secret of
// its frame pairs the frame with its script.
const embeddedPost = `<blockquote class="wp-embedded-content" data-secret="kcnryEmb12"><a href="https://kcnry-site.it/news/">News</a></blockquote>` +
	`<iframe class="wp-embedded-content" sandbox="allow-scripts" security="restricted" ` +
	`src="https://kcnry-site.it/news/embed/#?secret=kcnryEmb12" data-secret="kcnryEmb12"></iframe>`

// Q-020.AC-05 (D-07): in a link, plain or percent-encoded, alone or inside
// a text, the value of each parameter with a secret name is empty and
// every other byte stays, in every place where the sweep meets it.
func TestAnonymizeEmptiesTheSecretParametersOfALink(t *testing.T) {
	var texts []sweptText
	add := func(in, want string) { texts = append(texts, sweptText{in, want}) }
	for _, n := range []string{"license", "token", "api_key", "authorization", "auth_key", "license_key", "client_secret"} {
		add("https://updates.kcnry.it/?action=get_version&"+n+"=Scnry7f3a9c2e51d8&item_id=12#top",
			"https://updates.kcnry.it/?action=get_version&"+n+"=&item_id=12#top")
		add("https://kcnry-site.it/go?to=https%3A%2F%2Fupdates.kcnry.it%2F%3F"+n+"%3DScnry7f3a9c2e51d8%26item_id%3D12&ref=7",
			"https://kcnry-site.it/go?to=https%3A%2F%2Fupdates.kcnry.it%2F%3F"+n+"%3D%26item_id%3D12&ref=7")
	}
	// Lower-case escapes, a value with escapes of its own, and a value at
	// the end.
	add("https%3a%2f%2fupdates.kcnry.it%2f%3fv%3d2%26token%3dscnry7f3a9c2e", "https%3a%2f%2fupdates.kcnry.it%2f%3fv%3d2%26token%3d")
	add("https://api.kcnry.it/v1?authorization=Basic%20c2Nu%2BScnry%3D%3D&v=2", "https://api.kcnry.it/v1?authorization=&v=2")
	add("http://api.kcnry.it/v1?token=scnry7f3a9c2e", "http://api.kcnry.it/v1?token=")
	// Two secrets in one link, and two links in one text.
	add("GET https://api.kcnry.it/?token=scnry7f3a&v=2&license=scnry9c2e then https://api.kcnry.it/b?api_key=scnry51d8 (200)",
		"GET https://api.kcnry.it/?token=&v=2&license= then https://api.kcnry.it/b?api_key= (200)")
	// Links in HTML, with each form in which WordPress writes the &.
	add(`<p>Kcnry: <a href="https://api.kcnry.it/?v=2&amp;token=scnry7f3a&amp;item=3">Update</a></p>`,
		`<p>Kcnry: <a href="https://api.kcnry.it/?v=2&amp;token=&amp;item=3">Update</a></p>`)
	add(`<a href='https://api.kcnry.it/?v=2&#038;license=scnry7f3a&#038;item=3'>Update</a>`,
		`<a href='https://api.kcnry.it/?v=2&#038;license=&#038;item=3'>Update</a>`)
	checkSweptTexts(t, "", texts, asWritten)
}

// Q-020.AC-05: in a link, plain or percent-encoded, the value of the
// parameter key is empty when an email parameter is beside it, before or
// after it, and stays when none is.
func TestAnonymizeEmptiesTheKeyBesideTheEmailOfALink(t *testing.T) {
	checkSweptTexts(t, janesUser, []sweptText{
		{"https://updates.kcnry.it/?slug=acme&key=Scnry7f3a9c2e&email=scnry.jane%40scnry-shop.it&v=2",
			"https://updates.kcnry.it/?slug=acme&key=&email=" + janesMark + "&v=2"},
		{"https://updates.kcnry.it/?email=kcnry%40example.com&v=2&key=Scnry7f3a9c2e", "https://updates.kcnry.it/?email=kcnry%40example.com&v=2&key="},
		{"https%3A%2F%2Fupdates.kcnry.it%2F%3Fkey%3DScnry7f3a9c2e%26email%3Dkcnry%2540example.com%26v%3D2",
			"https%3A%2F%2Fupdates.kcnry.it%2F%3Fkey%3D%26email%3Dkcnry%2540example.com%26v%3D2"},
		{"https://kcnry-shop.it/checkout/order-received/42/?key=wc_order_Kcnry7f3a9c2e",
			"https://kcnry-shop.it/checkout/order-received/42/?key=wc_order_Kcnry7f3a9c2e"},
	}, withJanesReplacement(t))
}

// Q-020.AC-05: the part of the path of a link after package_download/ is
// empty, in a plain and in a percent-encoded link, and the parameters
// after it stay.
func TestAnonymizeEmptiesThePackageDownloadPathOfALink(t *testing.T) {
	checkSweptTexts(t, "", []sweptText{
		{"https://my.kcnry.it/api/v2/package_download/U2NucnkScnry7f3a", "https://my.kcnry.it/api/v2/package_download/"},
		{"https://my.kcnry.it/api/v2/package_download/Scnry7f3a/scnry9c2e/?v=3#top", "https://my.kcnry.it/api/v2/package_download/?v=3#top"},
		{`Package "https://my.kcnry.it/package_download/Scnry7f3a" of kcnry`, `Package "https://my.kcnry.it/package_download/" of kcnry`},
		{"https%3A%2F%2Fmy.kcnry.it%2Fpackage_download%2FScnry7f3a%2Fscnry9c2e%3Fv%3D3",
			"https%3A%2F%2Fmy.kcnry.it%2Fpackage_download%2F%3Fv%3D3"},
	}, asWritten)
}

// Q-020.AC-05 (D-01): a flag under a secret name of a link, a parameter
// whose name names a setting, and the secret of an embedded post stay,
// the last also beside a link whose token is emptied.
func TestAnonymizeKeepsFlagsAndTheSecretOfAnEmbeddedPostInLinks(t *testing.T) {
	texts := []sweptText{
		{embeddedPost, embeddedPost},
		{embeddedPost + ` <a href="https://api.kcnry.it/?token=scnry7f3a">Get</a>`, embeddedPost + ` <a href="https://api.kcnry.it/?token=">Get</a>`},
	}
	for _, v := range append([]string{
		"https://api.kcnry.it/?token_type=kcnry7f3a&license_id=kcnry9c2e&v=2",
		"https://my.kcnry.it/downloads/kcnry7f3a?v=3",
	}, flagLinks()...) {
		texts = append(texts, sweptText{v, v})
	}
	checkSweptTexts(t, "", texts, asWritten)
}

// flagLinks are a plain and a percent-encoded link for each flag, each
// with the flag under secret names and as the key beside an email.
func flagLinks() []string {
	var out []string
	for _, f := range secretFlags {
		out = append(out,
			"https://api.kcnry.it/?license="+f+"&token="+f+"&key="+f+"&email=kcnry%40example.com",
			"https%3A%2F%2Fapi.kcnry.it%2F%3Flicense%3D"+f+"%26token%3D"+f+"%26v%3D2")
	}
	return out
}
