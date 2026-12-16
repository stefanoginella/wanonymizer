package rewrite_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// M-008 D-30 (AC-03): a * in a middle part of a path names each element
// of an array or object, whatever its key, in a JSON and in a serialized
// value, as WPForms keys its notifications by ID; a key-name pattern in a
// middle part names each key of its level that fits. A * last part still
// names a list's elements only, so a string key there is unreadable.
func TestAMiddleStarNamesEachElementOfAnObject(t *testing.T) {
	gone := func([]byte) []byte { return []byte("") }
	in := `{"n":{"1":{"email":"a@x.test","subject":"s"},"2":{"email":"b@x.test"}},"email":"c@x.test"}`
	got, err := rewrite.RewriteJSON([]byte(in), []rewrite.Rule{{Path: "n.*.email", Replace: gone}})
	if want := `{"n":{"1":{"email":"","subject":"s"},"2":{"email":""}},"email":"c@x.test"}`; err != nil || string(got) != want {
		t.Errorf("json: %s, %v; want %s", got, err, want)
	}
	ser := `a:1:{s:1:"n";a:2:{s:3:"one";a:1:{s:1:"e";s:1:"x";}i:2;a:1:{s:1:"e";s:1:"y";}}}`
	got, err = rewrite.Rewrite([]byte(ser), []rewrite.Rule{{Path: "n.*.e", Replace: gone}})
	if want := `a:1:{s:1:"n";a:2:{s:3:"one";a:1:{s:1:"e";s:0:"";}i:2;a:1:{s:1:"e";s:0:"";}}}`; err != nil || string(got) != want {
		t.Errorf("serialized: %s, %v; want %s", got, err, want)
	}
	pat := `{"a_conn":{"key":"k1"},"b_other":{"key":"k2"}}`
	got, err = rewrite.RewriteJSON([]byte(pat), []rewrite.Rule{{Path: "*_conn.key", Replace: gone}})
	if want := `{"a_conn":{"key":""},"b_other":{"key":"k2"}}`; err != nil || string(got) != want {
		t.Errorf("middle pattern: %s, %v; want %s", got, err, want)
	}
	if _, err := rewrite.RewriteJSON([]byte(`{"n":{"1":"x"}}`), []rewrite.Rule{{Path: "n.*", Replace: gone}}); !errors.Is(err, rewrite.ErrUnreadable) {
		t.Errorf("last * over an object: %v, want ErrUnreadable", err)
	}
}
