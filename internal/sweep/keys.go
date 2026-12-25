package sweep

import (
	"slices"
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Key sweeps a string key of an array, or a property name of an object,
// at f, whose Path holds the names around the key, the outermost first,
// and never the key itself (Q-021.AC-04). inner holds the names that
// follow those of f.Path, so that a caller with two lists joins none for
// each key. The caller changes neither list after the call.
//
// A key equal to the login, email, display name, or slug of a known user
// gets that user's replacement, as Sweep gives it to a value, when the
// names around it name a user (aroundUser), and it is no common word. A
// URL is not matched. Every other key goes through the detectors only: a
// key is a name and data alike, so no name hint applies to it (F-05).
func (s *Sweeper) Key(key string, f Field, inner ...string) (string, Counts) {
	if v, c, ok := s.userKey(key, f, inner); ok {
		return v, c
	}
	return s.Sweep(key, Field{Limit: f.Limit, Kept: true, Latin1: f.Latin1})
}

// minKeyDigits is the fewest digits of an integer key that is matched with
// a known user (Q-021 D-13): a shorter number is as likely the ID of a
// user or a place in a list. A phone number has as many digits or more.
const minKeyDigits = minPhoneDigits

// IntKey sweeps an integer key of a serialized array, in decimal, as Key
// sweeps a string key: PHP stores a login of digits only as such a key. A
// key of minKeyDigits digits or more that equals a value of a known user
// gets that user's replacement. Every other one stays, and no detector
// reads it.
func (s *Sweeper) IntKey(key string, f Field, inner ...string) (string, Counts) {
	if digitCount(key) >= minKeyDigits {
		if v, c, ok := s.userKey(key, f, inner); ok {
			return v, c
		}
	}
	return key, Counts{}
}

// userKey returns the new text of key, which sits at f and inner as Key
// says, and false when the key is not matched with a known user.
func (s *Sweeper) userKey(key string, f Field, inner []string) (string, Counts, bool) {
	// The names come before the digest of the key: they are read once for
	// all the keys of an array, and few names name a user.
	if f.Kept || s.knownRunes == 0 || !s.aroundUser(f.Path, inner) {
		return "", Counts{}, false
	}
	repl, ok := s.knownValue(key, f.Latin1, nil)
	// Only the replacement of a URL is a URL.
	if !ok || strings.HasPrefix(repl, "https://") || commonWord(key) {
		return "", Counts{}, false
	}
	v, c := s.replaceKnown(key, repl, Field{Limit: f.Limit, Latin1: f.Latin1, Name: f.Name})
	return v, c, true
}

// commonWord reports whether v is a common word, without case.
func commonWord(v string) bool {
	return isCommonWord[strings.ToLower(v)] || isCommonWord[pseudo.LowerASCII(v)]
}

// roleWords are the words of a name that names roles, not users (Q-021
// D-04). A role can have the same name as the login of a user.
var roleWords = map[string]bool{"role": true, "roles": true, "capabilities": true}

// aroundNames is an answer of aroundUser: whether the names of path and
// inner name a user. set: it holds one.
type aroundNames struct {
	path, inner []string
	user, set   bool
}

// aroundUser reports whether path and inner, the names around a key, name
// a user (Q-021 D-09): the innermost name that holds a word of roleWords
// or of userWords decides, and one that holds both names a role. Without
// such a name, they name no user. It keeps its last answer for the next
// key of the same array or object.
func (s *Sweeper) aroundUser(path, inner []string) bool {
	if a := &s.around; !a.set || !sameList(a.path, path) || !sameList(a.inner, inner) {
		user, found := namesUser(inner)
		if !found {
			user, _ = namesUser(path)
		}
		*a = aroundNames{path: path, inner: inner, user: user, set: true}
	}
	return s.around.user
}

// sameList reports whether a and b are the same part of one array.
func sameList(a, b []string) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

// namesUser reports whether the innermost of names that holds a word of
// roleWords or userWords names a user, and whether there is such a name.
func namesUser(names []string) (user, found bool) {
	for _, name := range slices.Backward(names) {
		if slices.ContainsFunc(words(name), func(w string) bool { return roleWords[w] }) {
			return false, true
		}
		if UserField(name) {
			return true, true
		}
	}
	return false, false
}
