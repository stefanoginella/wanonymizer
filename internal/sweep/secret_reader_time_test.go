package sweep_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// slowUnits are the parts whose repetition is a text made to be slow: each
// form that a reader of headers, links, or encoded addresses looks at.
var slowUnits = []string{
	"authorization:", "a=authorization:x=1, ", "Authorization: Digest a=\"x\n ", "authorization: digest a=\".", "'authorization: x",
	"\"authorization\":[", "\"authorization\":[\"1\",", "[authorization] => array ( [0] => ", "authorization: basic ", "authorization: a, bearer ",
	"authorization: a b c ", "<b>authorization</b>: <", "&quot;authorization&quot;:&quot;1", `\"authorization\":\\\"`, "authorization%3A%20",
	"authorization: a='", "authorization: a=\",'", "authorization:\\", "authorization: (", "s:13:\"authorization\";a:1:{i:0;",
	"\"authorization\",\"value\":\"a://", "authorization: digest a=1 , ", "\"1\",", "&amp;",
	"'authorization' => '", "authorization: `", "authorization: token a=' ", "authorization: digest a='b\", ", "authorization: digest a=\"+", "authorization: digest a=\\\"b",
	"<td>authorization</td><td>", "<b>authorization</b><b>basic</b><b>", "<b>basic</b>", "<p>authorization: basic</p><", "authorization: {", "authorization: [a b=\"",
	"authorization: $a", "\"authorization\":\"$a[", "{authorization:a", ".authorization=a.b", "#authorization:", "&amp;authorization=", "authorization: basic {{", "authorization: a='", "x.set('authorization','",
	"?", "?token=", "/?token=(", "/?token=)", "/?token=a) ", "[/?token=a]", "/?token=a]", "?a=1&key=2", "/?key=?key=", "/?a;b", "/?a'b", "a b?token=",
	"package_download/", "/package_download/)a", "%253F", "/%3Ftoken%3D", "k.it?a=1 ", "a.a?", "/embed/#?secret=", "/?authorization=basic ",
	"/?q=a'%20", "'/?a='&b", "'/?a=1'&b=", "/?a=1;b=2:c=", "/?a''", "/?a–", "/?token='&#8217;", "/?authorization%3Dbasic+", "'/?token='", "l'/a",
	"a%40", "a%40a.", "a@a%40", "%2E%40a%2E", "a@a.it%40",
}

// Q-020 F-10: the sweep of a text takes time in line with its length, also
// where a header name, a link, or a part of one comes again and again. A
// text 16 times as long takes about 16 times as long, and 256 times as
// long when a reader starts again from each of them.
func TestSweepReadsARepeatedSecretFormInLinearTime(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "linear time")
	timeOf := func(unit string, size int) time.Duration {
		text := "\"authorization\":[" + strings.Repeat(unit, size/len(unit))
		start := time.Now()
		s.Sweep(text, sweep.Field{Path: []string{"acme_note"}})
		return time.Since(start)
	}
	const short, long = 5_000, 80_000
	for _, unit := range slowUnits {
		// A busy machine can slow one run down, not each of three.
		for tries := 1; ; tries++ {
			a, b := timeOf(unit, short), timeOf(unit, long)
			if b <= 64*max(a, 100*time.Microsecond) {
				break
			}
			if tries == 3 {
				t.Errorf("%q: %v for %d bytes and %v for %d bytes", unit, a, short, b, long)
				break
			}
		}
	}
}
