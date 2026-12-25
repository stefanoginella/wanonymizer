package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-021.AC-03 (Q-021 F-10 and F-11, D-12 and D-16): the own name of a value
// decides about a slug. A name with the word nicename gets the new slug,
// also of a value that is a login, an email, or a display name too. Under
// post_name, a slug stays, and a login does not. A list takes the name of
// its key, and a name around the own name decides nothing.
func TestTheOwnNameOfAValueDecidesAboutASlug(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "slug names")
	// ada: the slug is the login. bea: the slug is the login of cid, who
	// comes first, and the display name of dan, who comes last.
	s.Know("ada", "ann.example.aaaa")
	s.KnowSlug("ada", "ann-example-aaaa")
	s.Know("cid", "carl.example.cccc")
	s.Know("bea_x", "beth.example.bbbb")
	s.KnowSlug("cid", "beth-example-bbbb")
	s.KnowSlug("dan-nice", "dora-example-dddd")
	s.Know("dan-nice", "Dean Example")
	s.Know("rcnry@mail.test", "ann.example.aaaa@example.com")
	for _, c := range []struct {
		value, want string
		path        []string
	}{
		{"ada", "ann.example.aaaa", []string{"note"}},
		{"ADA", "ann-example-aaaa", []string{"acme_user_nicename"}},
		{"ada", "ann-example-aaaa", []string{"note", "nicename"}},
		{"ada", "ann-example-aaaa", []string{"userNicename", "0"}},
		{"ada", "ann.example.aaaa", []string{"nicename", "note"}},
		{"cid", "carl.example.cccc", []string{"note"}},
		{"cid", "beth-example-bbbb", []string{"nicename"}},
		{"dan-nice", "Dean Example", []string{"note"}},
		{"dan-nice", "dora-example-dddd", []string{"nicename"}},
		{"rcnry@mail.test", "ann.example.aaaa@example.com", []string{"nicename"}},
		{"ada", "ann.example.aaaa", []string{"post_name"}},
		{"cid", "carl.example.cccc", []string{"post_name"}},
	} {
		if got, n := s.Sweep(c.value, sweep.Field{Path: c.path}); got != c.want || n != (sweep.Counts{KnownUser: 1}) {
			t.Errorf("%q under %q: %q, %+v; want %q", c.value, c.path, got, n, c.want)
		}
	}
	s.KnowSlug("eve-nice", "eva-example-eeee")
	for _, path := range [][]string{{"post_name"}, {"POST_NAME"}, {"acme", "post_name", "3"}} {
		if got, n := s.Sweep("eve-nice", sweep.Field{Path: path}); got != "eve-nice" || n != (sweep.Counts{}) {
			t.Errorf("eve-nice under %q: %q, %+v; want it as it is", path, got, n)
		}
	}
	for _, path := range [][]string{{"slug"}, {"old_post_name"}, {"post_name", "slug"}, {"post_name", "author"}} {
		if got, _ := s.Sweep("eve-nice", sweep.Field{Path: path}); got != "eva-example-eeee" {
			t.Errorf("eve-nice under %q: %q, want the new slug", path, got)
		}
	}
}
