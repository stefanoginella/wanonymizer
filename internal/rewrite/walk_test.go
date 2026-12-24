package rewrite_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// The public API of the string-leaf walk that these tests define (M-004
// plan, Approach and T-04):
//
//	func Walk(value []byte, visit func(name string, old []byte) []byte) ([]byte, error)
//	func WalkJSON(value []byte, visit func(name string, old []byte) []byte) ([]byte, error)
//
// Walk reads a PHP-serialized value whole from its decoded bytes, as
// Rewrite does, and calls visit with each string leaf, in the order of
// the value: its name (its array key or property name without its
// class, an integer key in decimal, "" for a value that is a string
// itself) and its decoded bytes. A string that WordPress reads as
// serialized is read again and is no leaf: its own strings are (double
// serialization). visit returns the new bytes, or old for no change.
// Walk writes the value again with each changed string's s: length in
// bytes, an outer string's included, and every other byte as read; with
// no change it gives the value byte for byte. A value that it cannot
// read whole gives an error that errors.Is reports as ErrUnreadable.
//
// WalkJSON reads a JSON object or array whole and calls visit with each
// string value, in the order of the text: its name (its property name;
// for an element of an array, the name of the array, "" at the top) and
// its decoded bytes. Property names are no leaves. It writes each
// changed string as a JSON string and keeps every other byte, escapes
// and spaces included; text that is not JSON gives an error.

// walkCase is one entry of testdata/walk.json, written by
// testdata/gen-seeds.php with PHP's serialize().
type walkCase struct {
	Name    string            `json:"name"`
	Replace map[string]string `json:"replace"`
	Empty   []string          `json:"empty"`
}

func loadWalkCases(t testing.TB) []walkCase {
	t.Helper()
	var cases []walkCase
	if err := json.Unmarshal(readSeed(t, "walk.json"), &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("testdata/walk.json holds no case")
	}
	return cases
}

// M-004.AC-05: each serialized value that PHP 8 made (plugin settings
// with an email, phones, a name-hinted field, an object, an integer
// key, and quotes, a backslash, a line end, and multibyte text in its
// strings; the same value double-serialized; a signups meta; a string
// alone) hands visit each string leaf with its name, in order, and comes
// out exactly as PHP serializes the structure with only the visited
// strings changed: each changed s: length is its new byte count, the
// outer one of a double-serialized value too, and every other byte is
// the input's.
func TestWalkHandsEachStringLeafToVisitAndGivesWhatPHPSerializes(t *testing.T) {
	for _, c := range loadWalkCases(t) {
		t.Run(c.Name, func(t *testing.T) {
			in := readSeed(t, "walk", c.Name+".in")
			want := readSeed(t, "walk", c.Name+".want")
			var wantLeaves [][2]string
			if err := json.Unmarshal(readSeed(t, "walk", c.Name+".leaves"), &wantLeaves); err != nil {
				t.Fatal(err)
			}
			var leaves [][2]string
			got, err := rewrite.Walk(in, func(name string, old []byte) []byte {
				leaves = append(leaves, [2]string{name, string(old)})
				for _, e := range c.Empty {
					if name == e {
						return []byte{}
					}
				}
				if v, ok := c.Replace[string(old)]; ok {
					return []byte(v)
				}
				return old
			})
			if err != nil {
				t.Fatalf("Walk: %v", err)
			}
			if !reflect.DeepEqual(leaves, wantLeaves) {
				t.Errorf("visit saw\n%q\nwant\n%q", leaves, wantLeaves)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("Walk gave\n%q\nwant (PHP serialize of the changed structure)\n%q", got, want)
			}
		})
	}
}

// M-004.AC-05 (risk: a rewritten value breaks the dump): a value that
// Walk reads comes out byte for byte when visit changes nothing, and its
// input is never changed in place.
func TestWalkWithNoChangeKeepsEveryByte(t *testing.T) {
	var seeds []string
	for _, c := range loadCases(t) {
		seeds = append(seeds, filepath.Join("cases", c.Name+".in"))
	}
	for _, c := range loadWalkCases(t) {
		seeds = append(seeds, filepath.Join("walk", c.Name+".in"))
	}
	for _, seed := range seeds {
		t.Run(seed, func(t *testing.T) {
			in := readSeed(t, seed)
			orig := bytes.Clone(in)
			got, err := rewrite.Walk(in, func(_ string, old []byte) []byte { return old })
			if err != nil {
				t.Fatalf("Walk: %v", err)
			}
			if !bytes.Equal(got, orig) {
				t.Errorf("Walk with no change gave\n%q\nwant the input\n%q", got, orig)
			}
			if !bytes.Equal(in, orig) {
				t.Errorf("Walk changed its input in place")
			}
		})
	}
}

// M-004.AC-05 (D-09): a value that cannot be read whole is unreadable: a
// length in characters instead of bytes, a length past the string, an
// unknown token, a C: object, data after the end, a cut value, nesting
// deeper than PHP's 4096, and plain text.
func TestWalkReportsAValueThatCannotBeReadAsUnreadable(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("testdata", "unreadable"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if e.Name() == "double-inner-length.ser" {
			continue // a readable outer string: what its inner value gives is not pinned
		}
		n++
		t.Run(strings.TrimSuffix(e.Name(), ".ser"), func(t *testing.T) {
			in := readSeed(t, "unreadable", e.Name())
			if _, err := rewrite.Walk(in, func(_ string, old []byte) []byte { return old }); !errors.Is(err, rewrite.ErrUnreadable) {
				t.Errorf("error %v, want ErrUnreadable", err)
			}
		})
	}
	if n < 8 {
		t.Fatalf("testdata/unreadable holds %d of the values, want the 8 of gen-seeds.php", n)
	}
}

// jsonForm is a JSON value with escapes, spaces, nested objects and
// arrays, and every kind of scalar.
const jsonForm = `{ "name": "Zoë \"K\"", "contact": {"email": "jane.scnry@scnry-shop.com",` +
	"\n" + `  "phones": ["+39 312 345 6789", "5550100"], "url": "https:\/\/kcnry.test\/a"},` +
	` "n": 1.50, "ok": true, "x": null, "list": [[ "a" ], {"city": "Scnryville"}] }`

// M-004.AC-05: WordPress and plugin JSON hands visit each string value
// with its name, in order, and comes out with only the changed strings
// rewritten: every other byte, the escapes and spaces of the kept
// strings included, is the input's, and the result parses to the same
// structure with only those strings changed.
func TestWalkJSONHandsEachStringToVisitAndKeepsEveryOtherByte(t *testing.T) {
	var leaves [][2]string
	got, err := rewrite.WalkJSON([]byte(jsonForm), func(name string, old []byte) []byte {
		leaves = append(leaves, [2]string{name, string(old)})
		switch string(old) {
		case "jane.scnry@scnry-shop.com":
			return []byte("maria.rossi.k7q2@example.com")
		case "+39 312 345 6789":
			return []byte("+39 398 102 7741")
		case "Scnryville":
			return []byte{}
		}
		return old
	})
	if err != nil {
		t.Fatalf("WalkJSON: %v", err)
	}
	wantLeaves := [][2]string{
		{"name", `Zoë "K"`}, {"email", "jane.scnry@scnry-shop.com"}, {"phones", "+39 312 345 6789"},
		{"phones", "5550100"}, {"url", "https://kcnry.test/a"}, {"list", "a"}, {"city", "Scnryville"},
	}
	if !reflect.DeepEqual(leaves, wantLeaves) {
		t.Errorf("visit saw\n%q\nwant\n%q", leaves, wantLeaves)
	}
	want := strings.NewReplacer("jane.scnry@scnry-shop.com", "maria.rossi.k7q2@example.com",
		"+39 312 345 6789", "+39 398 102 7741", `"Scnryville"`, `""`).Replace(jsonForm)
	if string(got) != want {
		t.Errorf("WalkJSON gave\n%s\nwant\n%s", got, want)
	}
}

// M-004.AC-05 (risk: a rewritten value breaks the dump): a new string
// with a quote, a backslash, a control character, and multibyte text is
// written so that the value still parses, to the same structure with
// that string changed.
func TestWalkJSONWritesANewStringAsValidJSON(t *testing.T) {
	const in = `{"a": ["x", {"b": "y"}], "c": 2}`
	newB := "q\"uote\\ back\nline\x01 Zoë"
	got, err := rewrite.WalkJSON([]byte(in), func(name string, old []byte) []byte {
		if name == "b" {
			return []byte(newB)
		}
		return old
	})
	if err != nil {
		t.Fatalf("WalkJSON: %v", err)
	}
	var v, want any
	if err := json.Unmarshal(got, &v); err != nil {
		t.Fatalf("the output %q is not JSON: %v", got, err)
	}
	if err := json.Unmarshal([]byte(in), &want); err != nil {
		t.Fatal(err)
	}
	want.(map[string]any)["a"].([]any)[1].(map[string]any)["b"] = newB
	if !reflect.DeepEqual(v, want) {
		t.Errorf("the output parses to %#v, want %#v", v, want)
	}
}

// M-004.AC-05: text that starts like JSON but is not JSON gives an
// error, so the caller sweeps it as text; a JSON value with no change
// comes out byte for byte.
func TestWalkJSONRejectsTextThatIsNotJSON(t *testing.T) {
	for _, in := range []string{`{not json}`, `[1, 2`, `{"a": "b"} trailing`, `{"a": 'b'}`} {
		if _, err := rewrite.WalkJSON([]byte(in), func(_ string, old []byte) []byte { return old }); err == nil {
			t.Errorf("WalkJSON(%q): no error, want one", in)
		}
	}
	for _, in := range []string{jsonForm, `[]`, ` [ "a" , "é" ] `} {
		got, err := rewrite.WalkJSON([]byte(in), func(_ string, old []byte) []byte { return old })
		if err != nil || string(got) != in {
			t.Errorf("WalkJSON(%q) with no change: %q, %v; want the input", in, got, err)
		}
	}
}

// M-004.AC-05 property (risk: a rewritten value breaks the dump): any
// value that Walk or WalkJSON reads comes out byte for byte when visit
// changes nothing.
func FuzzWalkKeepsEveryByteWhenNothingChanges(f *testing.F) {
	for _, c := range loadCases(f) {
		f.Add(readSeed(f, "cases", c.Name+".in"))
	}
	for _, c := range loadWalkCases(f) {
		f.Add(readSeed(f, "walk", c.Name+".in"))
	}
	f.Add([]byte(jsonForm))
	f.Add([]byte(`[{"a":"😀"},"\/"]`))
	f.Fuzz(func(t *testing.T, in []byte) {
		keep := func(_ string, old []byte) []byte { return old }
		if got, err := rewrite.Walk(in, keep); err == nil && !bytes.Equal(got, in) {
			t.Errorf("Walk with no change gave %q for %q", got, in)
		}
		if got, err := rewrite.WalkJSON(in, keep); err == nil && !bytes.Equal(got, in) {
			t.Errorf("WalkJSON with no change gave %q for %q", got, in)
		}
		// The same with the marks of names, as the sweep walks (Q-019.AC-03).
		marks := rewrite.Visitor{
			Leaf:   func(_ []string, old []byte) []byte { return old },
			Mark:   func(name []byte) uint8 { return 1 << (len(name) % 8) },
			Marked: func(rewrite.Holder) {},
		}
		if got, err := rewrite.WalkWith(in, marks); err == nil && !bytes.Equal(got, in) {
			t.Errorf("WalkWith with marks and no change gave %q for %q", got, in)
		}
		if got, err := rewrite.WalkJSONWith(in, marks); err == nil && !bytes.Equal(got, in) {
			t.Errorf("WalkJSONWith with marks and no change gave %q for %q", got, in)
		}
	})
}
