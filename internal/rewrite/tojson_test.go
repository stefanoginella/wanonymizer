package rewrite_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// Q-022.AC-04, Q-022.AC-05 (Q-022 F-06): a serialized value becomes the
// JSON text of the same data: a list, also with a gap in its keys, an
// array with string keys, an object with a private property, each scalar,
// and a string with bytes that JSON escapes or that are no UTF-8. What JSON
// has no form for, and a reference, also one to the value around it, is
// null. A value that cannot be read whole is unreadable.
func TestToJSONWritesTheDataOfASerializedValue(t *testing.T) {
	for _, c := range []struct{ php, json string }{
		{`a:0:{}`, `[]`},
		{`a:2:{i:0;s:1:"a";i:2;i:-5;}`, `["a",-5]`},
		{`a:2:{i:0;s:1:"a";s:1:"k";d:1.5;}`, `{"0":"a","k":1.5}`},
		{"O:1:\"F\":2:{s:4:\"\x00F\x00a\";b:1;s:1:\"b\";b:0;}", `{"a":true,"b":false}`},
		{`O:1:"F":0:{}`, `{}`},
		{"a:2:{i:0;s:6:\"\"\\/\n\u00e9\";i:1;s:1:\"\xe9\";}", `["\"\\/\n` + "\u00e9" + `","\ufffd"]`},
		{`a:5:{i:0;N;i:1;d:NAN;i:2;i:+5;i:3;R:1;i:4;E:3:"A:B";}`, `[null,null,null,null,null]`},
		{` s:8:"a:1:{i:0"; `, `"a:1:{i:0"`},
	} {
		if got, err := rewrite.ToJSON([]byte(c.php)); err != nil || string(got) != c.json {
			t.Errorf("%q: %s, %v; want %s", c.php, got, err, c.json)
		}
	}
	for _, v := range []string{"", `a:1:{i:0;s:9:"Rcnry";}`, `a:0:{}a:0:{}`, `{"a":1}`} {
		if got, err := rewrite.ToJSON([]byte(v)); !errors.Is(err, rewrite.ErrUnreadable) {
			t.Errorf("%q: %s, %v; want ErrUnreadable", v, got, err)
		}
	}
}
