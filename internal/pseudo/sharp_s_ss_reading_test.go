package pseudo

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
)

// The unicode collations read ß as "ss": an own display name with ß in
// place of the "ss" of the draw must get another name.
func TestRedrawFoldsSharpSAsDoubleS(t *testing.T) {
	var email, draw string
	for i := range 200000 {
		email = "russ" + strconv.Itoa(i) + "@mail.test"
		if d := firstDraw(t, email); strings.Contains(d, "ss") {
			draw = d
			break
		}
	}
	if draw == "" {
		t.Fatal("no draw with ss")
	}
	own := strings.Replace(draw, "ss", "ß", 1)
	if got := foldName(own); got != foldName(draw) {
		t.Errorf("foldName(%q) = %q, want %q", own, got, foldName(draw))
	}
	g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	u, err := g.User(Original{Login: "russ", Email: email, DisplayName: own}, redrawLengths)
	if err != nil {
		t.Fatal(err)
	}
	if u.DisplayName == draw {
		t.Errorf("own display name %q got the equal draw %q back", own, u.DisplayName)
	}
}
