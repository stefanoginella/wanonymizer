// These tests use one function of the package, its error, and one type:
//
//	func Serialized(value string, oneByte bool, fields []Field) (string, error)
//
//	var ErrNotReadable error
//
//	type Field struct {
//		Path   string
//		Change func(text string) (string, error)
//	}
//
// Serialized changes texts inside a value that PHP has serialized, and
// returns the new value. Each byte that no field changes stays.
//
// The value is the text of a cell without its quotes and escapes of SQL. The
// number before a text counts bytes. With oneByte, it counts characters: the
// table has a character set of one byte for each character, and the dump is
// UTF-8.
//
// The path of a field joins the keys that lead to it with a dot, and a * is
// each element of a list. Change gets each text in the field: the field
// itself, or each text inside it when it is a list or an object. Numbers and
// keys stay. An error of Change ends the call.
//
// When PHP cannot read the value, the error is ErrNotReadable, and the
// returned text is empty. The error never holds a part of the value.
package rewrite_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

func empty(string) (string, error) { return "", nil }

// rose is a replacement with other lengths in bytes and in characters than
// the texts of the tests.
func rose(string) (string, error) { return "Rosé", nil }

// M-004.AC-04
func TestOnlyTheTextOfTheFieldIsDifferent(t *testing.T) {
	cases := []struct {
		name, value string
		fields      []rewrite.Field
		want        string
	}{
		{
			"field of a list",
			`a:2:{s:5:"title";s:4:"News";s:6:"artist";s:6:"Vlasta";}`,
			[]rewrite.Field{{Path: "artist", Change: rose}},
			`a:2:{s:5:"title";s:4:"News";s:6:"artist";s:5:"Rosé";}`,
		},
		{
			"field of a list in a list",
			`a:2:{s:6:"artist";s:1:"x";s:10:"image_meta";a:2:{s:6:"artist";s:6:"Vlasta";s:3:"iso";i:200;}}`,
			[]rewrite.Field{{Path: "image_meta.artist", Change: empty}},
			`a:2:{s:6:"artist";s:1:"x";s:10:"image_meta";a:2:{s:6:"artist";s:0:"";s:3:"iso";i:200;}}`,
		},
		{
			"each element",
			`a:3:{i:2;a:1:{s:3:"url";s:1:"a";}i:7;a:1:{s:3:"url";s:1:"b";}s:12:"_multiwidget";i:1;}`,
			[]rewrite.Field{{Path: "*.url", Change: rose}},
			`a:3:{i:2;a:1:{s:3:"url";s:5:"Rosé";}i:7;a:1:{s:3:"url";s:5:"Rosé";}s:12:"_multiwidget";i:1;}`,
		},
		{
			"each text in a field that is a list",
			`a:1:{s:8:"keywords";a:3:{i:0;s:1:"a";i:1;a:1:{s:1:"k";s:1:"b";}i:2;i:9;}}`,
			[]rewrite.Field{{Path: "keywords", Change: empty}},
			`a:1:{s:8:"keywords";a:3:{i:0;s:0:"";i:1;a:1:{s:1:"k";s:0:"";}i:2;i:9;}}`,
		},
		{
			"two fields",
			`a:3:{s:1:"a";s:1:"x";s:1:"b";s:1:"y";s:1:"c";s:1:"z";}`,
			[]rewrite.Field{{Path: "c", Change: empty}, {Path: "a", Change: rose}},
			`a:3:{s:1:"a";s:5:"Rosé";s:1:"b";s:1:"y";s:1:"c";s:0:"";}`,
		},
		{
			"object with a private, a protected, and a public field",
			"O:4:\"User\":3:{s:10:\"\x00User\x00mail\";s:1:\"a\";s:7:\"\x00*\x00name\";s:1:\"b\";s:4:\"name\";s:1:\"c\";}",
			[]rewrite.Field{{Path: "name", Change: rose}},
			"O:4:\"User\":3:{s:10:\"\x00User\x00mail\";s:1:\"a\";s:7:\"\x00*\x00name\";s:1:\"b\";s:4:\"name\";s:5:\"Rosé\";}",
		},
		{
			"text with quotes and the signs of the format",
			`a:2:{s:1:"a";s:16:"";s:1:"b";s:1:"x";s:1:"b";s:1:"d";}`,
			[]rewrite.Field{{Path: "b", Change: empty}},
			`a:2:{s:1:"a";s:16:"";s:1:"b";s:1:"x";s:1:"b";s:0:"";}`,
		},
		{
			"text with accents and other alphabets",
			`a:2:{s:1:"a";s:14:"小鳥遊 Zoë";s:1:"b";s:4:"🌹";}`,
			[]rewrite.Field{{Path: "b", Change: rose}},
			`a:2:{s:1:"a";s:14:"小鳥遊 Zoë";s:1:"b";s:5:"Rosé";}`,
		},
		{
			"field that is not there, a number, or a part of a name",
			`a:2:{s:6:"artist";i:5;s:9:"my_artist";s:1:"x";}`,
			[]rewrite.Field{{Path: "artist", Change: rose}, {Path: "title", Change: rose}},
			`a:2:{s:6:"artist";i:5;s:9:"my_artist";s:1:"x";}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := rewrite.Serialized(c.value, false, c.fields)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("the new value is\n%q\nwant\n%q", got, c.want)
			}
		})
	}
}

// M-004.AC-04
func TestChangeGetsTheWholeTextOfAField(t *testing.T) {
	var got []string
	remember := func(text string) (string, error) {
		got = append(got, text)
		return text, nil
	}
	const value = `a:2:{s:1:"a";s:11:"it's "Zoë"";s:1:"b";a:1:{i:0;s:2:"\x";}}`

	same, err := rewrite.Serialized(value, false, []rewrite.Field{{Path: "a", Change: remember}, {Path: "b", Change: remember}})

	if err != nil || same != value {
		t.Errorf("the value became %q with the error %v, want it unchanged", same, err)
	}
	if strings.Join(got, "|") != `it's "Zoë"|\x` {
		t.Errorf("Change got %q", got)
	}
}

// Each byte of the text in the database is one character in the dump. The
// letter ë of UTF-8 has two bytes, and the dump shows them as Ã and «.
//
// M-004.AC-04
func TestLengthCountsCharactersWithOneBytePerCharacter(t *testing.T) {
	const value = `a:2:{s:1:"a";s:4:"ZoÃ«";s:1:"b";s:5:"ZoÃ«â";}`

	got, err := rewrite.Serialized(value, true, []rewrite.Field{{Path: "b", Change: rose}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `a:2:{s:1:"a";s:4:"ZoÃ«";s:1:"b";s:4:"Rosé";}`; got != want {
		t.Errorf("the new value is %q, want %q", got, want)
	}
	if got, err := rewrite.Serialized(value, false, nil); !errors.Is(err, rewrite.ErrNotReadable) || got != "" {
		t.Errorf("with bytes, the value became %q with the error %v, want %v", got, err, rewrite.ErrNotReadable)
	}
}

// readable are values of each form that unserialize of PHP reads.
var readable = []string{
	`N;`, `b:0;`, `b:1;`, `i:0;`, `i:-12;`, `i:+5;`, `d:0.5;`, `d:-1.0E+25;`, `d:INF;`, `d:-INF;`, `d:NAN;`,
	`s:0:"";`, `s:3:"";}";`, `s:5:"Rosé";`, `E:11:"Suit:Hearts";`,
	`a:0:{}`, `a:1:{i:-3;N;}`, `a:2:{i:0;a:1:{i:0;a:0:{}}s:0:"";b:1;}`,
	`O:8:"stdClass":0:{}`, `O:8:"stdClass":1:{s:4:"name";s:4:"Rose";}`,
	`O:3:"A\B":1:{i:0;d:1;}`, `a:3:{i:0;O:8:"stdClass":0:{}i:1;r:2;i:2;R:2;}`,
	`a:2:{s:3:"url";s:1:"a";s:3:"url";s:1:"b";}`,
}

// M-004.AC-04
func TestEachFormOfPHPIsReadAndStaysTheSame(t *testing.T) {
	for _, value := range readable {
		if got, err := rewrite.Serialized(value, false, nil); err != nil || got != value {
			t.Errorf("%s became %q with the error %v, want it unchanged", value, got, err)
		}
	}
}

// M-004.AC-04
func TestValueThatPHPCannotReadGivesAnErrorThatHidesIt(t *testing.T) {
	deep := strings.Repeat(`a:1:{i:0;`, 1_000_000)
	cases := map[string]string{
		"nothing":                     ``,
		"text that is not serialized": `Vlasta`,
		"JSON":                        `{"name":"Vlasta"}`,
		"length that is too small":    `s:5:"Vlasta";`,
		"length that is too large":    `s:7:"Vlasta";`,
		"length that has no end":      `s:99999999999999999999:"Vlasta";`,
		"negative length":             `s:-6:"Vlasta";`,
		"cut inside a text":           `a:1:{i:0;s:6:"Vlas`,
		"cut before the last bracket": `a:1:{i:0;s:6:"Vlasta";`,
		"fewer elements":              `a:2:{i:0;s:6:"Vlasta";}`,
		"more elements":               `a:1:{i:0;s:6:"Vlasta";i:1;i:2;}`,
		"very many elements":          `a:9999999999:{}`,
		"something behind the value":  `a:1:{i:0;s:6:"Vlasta";}Vlasta`,
		"second value":                `i:1;s:6:"Vlasta";`,
		"list as a key":               `a:1:{a:0:{}s:6:"Vlasta";}`,
		"key without a value":         `a:1:{s:6:"Vlasta";}`,
		"text without its quotes":     `s:6:Vlasta;`,
		"no sign at the end":          `s:6:"Vlasta"`,
		"no number":                   `i:Vlasta;`,
		"unknown type":                `V:6:"Vlasta";`,
		// Only its own class can read this form.
		"object with its own format": `C:4:"User":6:{Vlasta}`,
		"very deep list":             deep,
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := rewrite.Serialized(value, false, []rewrite.Field{{Path: "*", Change: rose}})
			if !errors.Is(err, rewrite.ErrNotReadable) || got != "" {
				t.Fatalf("the value became %.100q with the error %v, want %v", got, err, rewrite.ErrNotReadable)
			}
			if strings.Contains(err.Error(), "Vlas") {
				t.Errorf("the error %q holds a part of the value", err)
			}
		})
	}
}

// M-004.AC-04
func TestErrorOfAChangeEndsTheCall(t *testing.T) {
	noRoom := errors.New("no room")
	fields := []rewrite.Field{{Path: "a", Change: func(string) (string, error) { return "", noRoom }}}

	if _, err := rewrite.Serialized(`a:1:{s:1:"a";s:6:"Vlasta";}`, false, fields); !errors.Is(err, noRoom) {
		t.Errorf("the error is %v, want %v", err, noRoom)
	}
}

// A value that the reader accepts is the same after a change of nothing, and
// the reader accepts it again after a change of each text in it.
//
// Risk: a serialized value breaks.
//
// M-004.AC-04
func FuzzChangedValueCanBeReadAgain(f *testing.F) {
	for _, value := range readable {
		f.Add(value, false)
	}
	f.Add(`a:2:{s:1:"a";s:4:"ZoÃ«";s:1:"b";a:1:{i:0;s:3:"â‚¬";}}`, true)
	f.Add(`a:2:{s:10:"image_meta";a:1:{s:6:"credit";s:6:"Vlasta";}i:5;s:3:"a";}";}`, false)
	f.Add("a:1:{i:0;s:2:\"\xeb\xff\";}", true) // no UTF-8
	f.Fuzz(func(t *testing.T, value string, oneByte bool) {
		same, err := rewrite.Serialized(value, oneByte, nil)
		if err != nil {
			return
		}
		if same != value {
			t.Fatalf("%q became %q without a change", value, same)
		}
		texts := 0
		changed, err := rewrite.Serialized(value, oneByte, []rewrite.Field{{Path: "*", Change: func(text string) (string, error) {
			texts++
			return text + `";é}`, nil
		}}})
		if err != nil {
			t.Fatalf("%q: %v", value, err)
		}
		if texts == 0 && changed != value {
			t.Errorf("%q has no text to change, and became %q", value, changed)
		}
		again := 0
		if _, err := rewrite.Serialized(changed, oneByte, []rewrite.Field{{Path: "*", Change: func(text string) (string, error) {
			if !strings.HasSuffix(text, `";é}`) {
				t.Errorf("%q: the text %q is not changed", value, text)
			}
			again++
			return text, nil
		}}}); err != nil {
			t.Errorf("%q became %q, which cannot be read: %v", value, changed, err)
		}
		if again != texts {
			t.Errorf("%q became %q with %d texts, want %d", value, changed, again, texts)
		}
	})
}
