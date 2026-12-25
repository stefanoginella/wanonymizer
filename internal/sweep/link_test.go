package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-020.AC-05, edges of the forms in which a link reaches the sweep: where
// a value ends, which parameters are of one link, and what is no link.
func TestSweepFindsWhereASecretInALinkEnds(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "links")
	const encoded = "https%3A%2F%2Fk.it%2F%3F"
	for _, c := range []struct{ in, want string }{
		// Relative links, a fragment, and a value that is one link.
		{"GET /wp-json/x?token=scnry77 HTTP/1.1", "GET /wp-json/x?token= HTTP/1.1"},
		{"https://k.it/cb#access_token=scnry77&state=7", "https://k.it/cb#access_token=&state=7"},
		{"wp-login.php?token=scnry77", "wp-login.php?token="},
		{`<a href="?page=x&amp;token=scnry77">`, `<a href="?page=x&amp;token=">`},
		{"https://k.it/?token=scnry77#top", "https://k.it/?token=#top"},
		{"https://k.it/#/reset?token=scnry77", "https://k.it/#/reset?token="},
		// The text around a link stays.
		{"[Reset](https://k.it/?token=scnry77), or call.", "[Reset](https://k.it/?token=), or call."},
		{"url(https://k.it/a.png?token=scnry77);color:red", "url(https://k.it/a.png?token=);color:red"},
		{"Is it https://k.it/?token=scnry77?", "Is it https://k.it/?token=?"},
		{"“https://k.it/?token=scnry77”", "“https://k.it/?token=”"},
		{"\x93https://k.it/?token=scnry77\x94", "\x93https://k.it/?token=\x94"},
		{"https://k.it/?token=scnry77,https://k.it/?v=2&token=scnry78", "https://k.it/?token=,https://k.it/?v=2&token="},
		// A template's placeholder, and punctuation inside a value.
		{"https://k.it/?token={scnry}&v=2", "https://k.it/?token=&v=2"},
		{"https://k.it/?token=12|sc,n;r.y!&v=2", "https://k.it/?token=&v=2"},
		// JSON inside a text, as PHP and the block editor write it.
		{`log {"url":"https:\/\/k.it\/?v=2&token=sc\/nry77","a":"b"}`, `log {"url":"https:\/\/k.it\/?v=2&token=","a":"b"}`},
		{`<!-- wp:embed {"url":"https://k.it/?v=2\u0026token=scnry\u002d\u002d77\u0026w=3"} -->`, `<!-- wp:embed {"url":"https://k.it/?v=2\u0026token=\u0026w=3"} -->`},
		{`log {"body":"{\"url\":\"https:\\\/\\\/k.it\\\/?token=scnry77\"}"}`, `log {"body":"{\"url\":\"https:\\\/\\\/k.it\\\/?token=\"}"}`},
		// HTML entities around and inside a link, also written twice.
		{`<i data-a="{&quot;url&quot;:&quot;https://k.it/?token=scnry77&quot;,&quot;b&quot;:1}">`, `<i data-a="{&quot;url&quot;:&quot;https://k.it/?token=&quot;,&quot;b&quot;:1}">`},
		{"https://k.it/?v=2&amp;amp;token=scnry77&amp;amp;w=3", "https://k.it/?v=2&amp;amp;token=&amp;amp;w=3"},
		{"https://k.it/?t=It&#8217;s&#038;token=scnry77", "https://k.it/?t=It&#8217;s&#038;token="},
		// Percent-encoded links: in a text that is encoded with them, twice
		// encoded, and with an &amp;.
		{"https://k.it/s?text=see%20" + encoded + "token%3Dscnry77%20now&v=2", "https://k.it/s?text=see%20" + encoded + "token%3D%20now&v=2"},
		{"/s?a=see+" + encoded + "token%3Dscnry77+now", "/s?a=see+" + encoded + "token%3D+now"},
		{"https://k.it/?a=https%3A%2F%2Fk.it%3Fb%3Dhttps%253A%252F%252Fk.it%253Ftoken%253Dscnry77%2526v%253D2%26c%3D3",
			"https://k.it/?a=https%3A%2F%2Fk.it%3Fb%3Dhttps%253A%252F%252Fk.it%253Ftoken%253D%2526v%253D2%26c%3D3"},
		{encoded + "v%3D2%26amp%3Btoken%3Dscnry77%26amp%3Bw%3D3", encoded + "v%3D2%26amp%3Btoken%3D%26amp%3Bw%3D3"},
		// The names of fields inside a parameter.
		{"/?data%5Btoken%5D=scnry77&license[2]=scnry&data[token_type]=kcnry", "/?data%5Btoken%5D=&license[2]=&data[token_type]=kcnry"},
		// key counts only beside an email parameter of its own link.
		{"https://k.it/?key=kcnry77&to=" + encoded + "email%3Dkcnry", "https://k.it/?key=kcnry77&to=" + encoded + "email%3Dkcnry"},
		{"https://k.it/?email=kcnry&to=" + encoded + "key%3Dkcnry77", "https://k.it/?email=kcnry&to=" + encoded + "key%3Dkcnry77"},
		{"https://k.it/?key=kcnry77 https://k.it/?email=kcnry", "https://k.it/?key=kcnry77 https://k.it/?email=kcnry"},
		{"https://k.it/?user_email=kcnry&KEY=scnry77", "https://k.it/?user_email=kcnry&KEY="},
		// The secret of an embedded post, and secrets that are none.
		{`https:\/\/k.it\/news\/embed\/#?secret=kcnryEmb12`, `https:\/\/k.it\/news\/embed\/#?secret=kcnryEmb12`},
		{"https://k.it/?p=7&embed=true#?secret=kcnryEmb12", "https://k.it/?p=7&embed=true#?secret=kcnryEmb12"},
		{"https%3A%2F%2Fk.it%2Fembed%2F%23%3Fsecret%3DkcnryEmb12", "https%3A%2F%2Fk.it%2Fembed%2F%23%3Fsecret%3DkcnryEmb12"},
		{"https://k.it/embed/?secret=scnryEmb12", "https://k.it/embed/?secret="},
		{"https://k.it/news/#?secret=scnryEmb12", "https://k.it/news/#?secret="},
		{"https://k.it/embed/#?secret=scnryEmb12345", "https://k.it/embed/#?secret="},
		{"https://k.it/embed/#?token=scnryEmb12", "https://k.it/embed/#?token="},
		// A download path in a relative link and in JSON; a folder of
		// another name.
		{"GET /v2/package_download/scnry77/8 HTTP/1.1", "GET /v2/package_download/ HTTP/1.1"},
		{`log {"p":"https:\/\/k.it\/package_download\/scnry\/77"}`, `log {"p":"https:\/\/k.it\/package_download\/"}`},
		{"/my_package_download/kcnry77 and package_download/kcnry77", "/my_package_download/kcnry77 and package_download/kcnry77"},
		// No parameter of a link, or an empty one.
		{"a=1&token=kcnry77", "a=1&token=kcnry77"},
		{"a?b.token=kcnry77:c?d.token=kcnry78:e", "a?b.token=kcnry77:c?d.token=kcnry78:e"},
		{"Kcnry &#038;token=kcnry77", "Kcnry &#038;token=kcnry77"},
		{"https://k.it/?token&v=2&token=&pass%", "https://k.it/?token&v=2&token=&pass%"},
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

// Q-020.AC-05: a secret in a link that the never list names stays, as a
// token does.
func TestSweepKeepsASecretInALinkOfTheNeverList(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "links never list")
	s.Never([]string{"kcnry-77"})
	const in = "https://k.it/?token=Kcnry-77&v=2"
	if got, n := s.Sweep(in, sweep.Field{}); got != in || n != (sweep.Counts{Never: 1}) {
		t.Errorf("%q: %q, %+v; want it as it is, counted under Never", in, got, n)
	}
}
