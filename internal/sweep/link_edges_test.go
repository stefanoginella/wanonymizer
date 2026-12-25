package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-020 F-03, F-19, F-20, F-38: where a secret at the end of a link stops:
// at a bracket or a mark of the text around the link, not at one of its
// own.
func TestSweepTellsTheMarksOfASecretFromThoseOfTheTextAroundItsLink(t *testing.T) {
	checkSecretTexts(t, []secretText{
		// A closing bracket inside the secret, and one of the text.
		{"https://k.it/?token=scnry7f3a)!scnry9c2e", "https://k.it/?token="},
		{"https://k.it/?token=scnry7f3a];scnry9c2e then", "https://k.it/?token= then"},
		{"log {\"u\":\"https://k.it/?token=scnry7f3a]scnry\"}", "log {\"u\":\"https://k.it/?token=\"}"},
		{"[button link=https://k.it/?token=scnry77]Read more[/button] text", "[button link=https://k.it/?token=]Read more[/button] text"},
		{"[embed]https://k.it/?token=scnry77[/embed] text", "[embed]https://k.it/?token=[/embed] text"},
		{"(see https://k.it/?token=scnry77)and", "(see https://k.it/?token=)and"},
		{"(https://k.it/?token=scnry77)", "(https://k.it/?token=)"},
		{"(https://k.it/?token=scnry77) now", "(https://k.it/?token=) now"},
		{"It is https://k.it/?token=scnry77). now", "It is https://k.it/?token=). now"},
		{"https://k.it/?q=(a&token=scnry77)scnry", "https://k.it/?q=(a&token="},
		{"(see https://k.it/?q=(a&token=scnry77)scnry) now", "(see https://k.it/?q=(a&token=) now"},
		{"log [\"https://k.it/?token=scnry77]scnry\"]", "log [\"https://k.it/?token=\"]"},
		// A quote or a mark outside ASCII goes on when a letter follows.
		{"https://k.it/reset?name=O'Brien&token=scnry7f3a", "https://k.it/reset?name=O'Brien&token="},
		{"https://k.it/reset?name=O&#039;Brien&amp;token=scnry7f3a", "https://k.it/reset?name=O&#039;Brien&amp;token="},
		{"https%3A%2F%2Fk.it%2F%3Fname%3DO%27Brien%26token%3Dscnry7f3a", "https%3A%2F%2Fk.it%2F%3Fname%3DO%27Brien%26token%3D"},
		{"https://k.it/?q=a–b&token=scnry7f3a", "https://k.it/?q=a–b&token="},
		{"https://k.it/?pass=x'scnry7f&v=2", "https://k.it/?pass=&v=2"},
		{"<a href='https://k.it/?token=scnry7'>", "<a href='https://k.it/?token='>"},
		{"f('https://k.it/?token=scnry7','b')", "f('https://k.it/?token=','b')"},
		{"f(&#039;https://k.it/?token=scnry7&#039;,1)", "f(&#039;https://k.it/?token=&#039;,1)"},
		{"to%27https%3A%2F%2Fk.it%2F%3Ftoken%3Dscnry7%27%3E", "to%27https%3A%2F%2Fk.it%2F%3Ftoken%3D%27%3E"},
		// A scheme takes the credential after it.
		{"GET /v1?authorization=Basic scnry9kQ== HTTP/1.1", "GET /v1?authorization= HTTP/1.1"},
		{"GET /v1?authorization=Bearer", "GET /v1?authorization="},
		// A mark at the end belongs to the secret where the link is the
		// whole value.
		{"https://k.it/?password=Scnry77!", "https://k.it/?password="},
		{"at https://k.it/?password=Scnry77!", "at https://k.it/?password=!"},
	})
}

// Q-020 F-19: the quote that stands right before a link ends it. Any other
// apostrophe and each mark outside ASCII is a part of it, but where the text
// around the link goes on.
func TestSweepEndsALinkAtTheQuoteBeforeItAndAtNoOtherOne(t *testing.T) {
	checkSecretTexts(t, []secretText{
		{"https://k.it/s?q=dogs'%20bowl&token=scnry7", "https://k.it/s?q=dogs'%20bowl&token="},
		{`<a href="https://k.it/s?q=dogs'%20bowl&token=scnry7">x</a>`, `<a href="https://k.it/s?q=dogs'%20bowl&token=">x</a>`},
		{"https://k.it/?pass=scnry7'-scnry8&v=2", "https://k.it/?pass=&v=2"},
		{"https://k.it/s?q=Rock%20&#8217;n&#8217;%20Roll&#038;token=scnry7", "https://k.it/s?q=Rock%20&#8217;n&#8217;%20Roll&#038;token="},
		{"https://k.it/s?q=a%20&hellip;%20b&amp;token=scnry7", "https://k.it/s?q=a%20&hellip;%20b&amp;token="},
		{"https://k.it/s?q=a…%20b&token=scnry7", "https://k.it/s?q=a…%20b&token="},
		{"https://k.it/s?q=don\\'t'+x&token=scnry7", "https://k.it/s?q=don\\'t'+x&token="},
		// The quote before the link, also escaped, encoded, or with no scheme
		// after it.
		{"load('https://k.it/?token=scnry7'+id)", "load('https://k.it/?token='+id)"},
		{"load(\\'https://k.it/?token=scnry7\\'+id)", "load(\\'https://k.it/?token=\\'+id)"},
		{"load(&#039;https://k.it/?token=scnry7&#039;+id)", "load(&#039;https://k.it/?token=&#039;+id)"},
		{"load(url+'/x?token=scnry7'+id)", "load(url+'/x?token='+id)"},
		{"load('x.php?token=scnry7'+id)", "load('x.php?token='+id)"},
		{"load(url+'?token='+id+'&b='+c)", ""},
		{"'https://k.it/?q=O'Brien&token=scnry7'+id", "'https://k.it/?q=O'Brien&token='+id"},
		{"'https://k.it/?q='a'&token=scnry7'+id", "'https://k.it/?q='a'&token='+id"},
		{"load('https://k.it/?to=%2Fv%3Fpass%3Dscnry7%27-scnry8'+id)", "load('https://k.it/?to=%2Fv%3Fpass%3D'+id)"},
		// The text around the link goes on.
		{"‘https://k.it/?token=scnry7’, then", "‘https://k.it/?token=’, then"},
		{"('see https://k.it/?token=scnry7')", "('see https://k.it/?token=')"},
		{"at https://k.it/?token=scnry7’» then", "at https://k.it/?token=’» then"},
	})
}

// Q-020 F-41: in a percent-encoded link, a + is the space after a scheme.
func TestSweepReadsAPlusAfterTheSchemeInAnEncodedLink(t *testing.T) {
	checkSecretTexts(t, []secretText{
		{"https://k.it/go?to=%2Fv1%3Fauthorization%3DBasic+scnry7f3a9c2e%26v%3D2", "https://k.it/go?to=%2Fv1%3Fauthorization%3D%26v%3D2"},
		{"https%3A%2F%2Fk.it%2Fv1%3Fauthorization%3DBasic+scnry7f3a9c2e", "https%3A%2F%2Fk.it%2Fv1%3Fauthorization%3D"},
	})
}

// Q-020 F-50: a ; separates two parameters only after a name and its value;
// in code it ends a statement.
func TestSweepReadsASemicolonAsASeparatorAfterAParameterOnly(t *testing.T) {
	checkSecretTexts(t, []secretText{
		{"x=a/b?c:d;token=e;f(1);g(2)", ""},
		{"var u=l/2?a:b;pass=r;return pass}", ""},
		{"i<n/2?b=1:c=2;token=z1x;d()", ""},
		{"https://k.it/?u=http://k.it;v=2;token=scnry7", "https://k.it/?u=http://k.it;v=2;token="},
	})
}

// Q-020 F-23, F-37: a parameter name is read as the name of a field is.
func TestSweepReadsEachNameOfAParameterAsAFieldName(t *testing.T) {
	texts := []secretText{
		// license[key] counts only with the form of a key.
		{"https://k.it/?license[key]=scnry7f3a9c2e&v=2", "https://k.it/?license[key]=&v=2"},
		{"https://k.it/?acme_settings%5Bkey%5D=scnry7f3a9c2e&v=2", "https://k.it/?acme_settings%5Bkey%5D=&v=2"},
		{"https://k.it/?license[key]=2026-12-31&acme[key]=kcnry7f3a9c2e", ""},
		{"https://k.it/?credentials[public_key]=Kcnry7f3a9c2e", ""},
		{"https://k.it/?v=1;token=scnry77", "https://k.it/?v=1;token="},
	}
	for _, n := range []string{"user%20token", "user+token", "x:token", "$token", "purchase_code", "consumer_key", "twiliotoken", "licence"} {
		texts = append(texts, secretText{"https://k.it/?" + n + "=scnry77&v=2", "https://k.it/?" + n + "=&v=2"})
	}
	checkSecretTexts(t, texts)
}

// Q-020 F-24, F-25, F-36: which texts before a ? make it the start of the
// parameters of a link.
func TestSweepReadsALinkByTheTextBeforeItsParameters(t *testing.T) {
	checkSecretTexts(t, []secretText{
		{"?token=scnry1\n?token=scnry2\n?token=scnry3", "?token=\n?token=\n?token="},
		{"https://k.it/l'offre?token=scnry77", "https://k.it/l'offre?token="},
		{"https://k.it/my file.pdf?token=scnry77", "https://k.it/my file.pdf?token="},
		{"GET /my file.pdf?token=scnry77", "GET /my file.pdf?token="},
		// A domain with no scheme and no slash.
		{"see updates.kcnry.it?license=scnry7f3a now", "see updates.kcnry.it?license= now"},
		{"www.kcnry.it?token=scnry7f3a", "www.kcnry.it?token="},
		{"(kcnry.it:8080?token=scnry7f3a)", "(kcnry.it:8080?token=)"},
		{"to%3Dupdates.kcnry.it%3Flicense%3Dscnry7f3a%26v", "to%3Dupdates.kcnry.it%3Flicense%3D%26v"},
		// A link that is encoded twice and stands alone.
		{"https%253A%252F%252Fk.it%252F%253Ftoken%253Dscnry77%2526v%253D2", "https%253A%252F%252Fk.it%252F%253Ftoken%253D%2526v%253D2"},
		{"https%253A%252F%252Fk.it%253Ftoken%253Dscnry77", "https%253A%252F%252Fk.it%253Ftoken%253D"},
		// Code, and a sentence.
		{"e.length?t.token=kcnry:r", ""},
		{"x=a/b?c:d;t.token=kcnry;", ""},
		{"Is it the and/or word?token=kcnry", ""},
	})
}

// Q-020 (review, Low): the secret of an embedded post stays also with
// parameters before its #, and a flag after package_download/ stays.
func TestSweepKeepsTheSecretOfAnEmbeddedPostWithParameters(t *testing.T) {
	checkSecretTexts(t, []secretText{
		{"https://k.it/news/embed/?lang=de#?secret=kcnryEmb12", ""},
		{"https://k.it/news/embed/?lang=de&secret=scnryEmb12#?secret=kcnryEmb12", "https://k.it/news/embed/?lang=de&secret=#?secret=kcnryEmb12"},
		{"https://k.it/news/?lang=de#?secret=scnryEmb12", "https://k.it/news/?lang=de#?secret="},
		{"https://k.it/package_download/1?v=2", ""},
		{"https://k.it/package_download/scnry1?v=2", "https://k.it/package_download/?v=2"},
	})
}

// Q-020 (review, Low): each HTML entity of a character that ends a link,
// and each mark between two links.
func TestSweepEndsALinkAtEntitiesAndBetweenLinks(t *testing.T) {
	var texts []secretText
	for _, e := range []string{
		"&quot;", "&#34;", "&#034;", "&#x22;", "&apos;", "&#39;", "&#039;", "&#x27;", "&lt;", "&#60;", "&#060;", "&#x3c;", "&#x3C;",
		"&gt;", "&#62;", "&#062;", "&#x3e;", "&nbsp;", "&#160;", "&rdquo;", "&amp;quot;",
	} {
		texts = append(texts, secretText{"https://k.it/?token=scnry77" + e + " x", "https://k.it/?token=" + e + " x"})
	}
	for _, a := range []string{"&", "&amp;", "&#38;", "&#038;", "&#x26;", "&amp;amp;"} {
		texts = append(texts, secretText{"https://k.it/?v=1" + a + "token=scnry77" + a + "w=3", "https://k.it/?v=1" + a + "token=" + a + "w=3"})
	}
	for _, m := range []string{",", ";", "|"} {
		for _, link := range []string{"https://k.it/?v=2", "HTTP%3A//k.it/?v=2"} {
			texts = append(texts, secretText{"https://k.it/?token=scnry77" + m + link, "https://k.it/?token=" + m + link})
		}
	}
	checkSecretTexts(t, texts)
}

// Q-020 F-35: a link is read up to 16 encodings, and one that is encoded
// more often changes nothing and stops nothing.
func TestSweepReadsALinkUpTo16Encodings(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "encodings")
	encoded := func(v string, times int) string {
		for _, c := range []string{"/", "?", "=", "&"} {
			hex := map[string]string{"/": "2F", "?": "3F", "=": "3D", "&": "26"}[c]
			v = strings.ReplaceAll(v, c, "%"+strings.Repeat("25", times-1)+hex)
		}
		return v
	}
	for times := 1; times <= 40; times++ {
		in := encoded("//k.it/?token=scnry77&v=2", times) + " https://k.it/?token=scnry78"
		want := encoded("//k.it/?token=&v=2", times) + " https://k.it/?token="
		if times > 16 {
			want = encoded("//k.it/?token=scnry77&v=2", times) + " https://k.it/?token="
		}
		if got, _ := s.Sweep(in, sweep.Field{}); got != want {
			t.Errorf("%d encodings, %q:\n got %q\nwant %q", times, in, got, want)
		}
	}
}
