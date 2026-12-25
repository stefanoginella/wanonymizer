package sweep

import (
	"slices"
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/cp1252"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Key sweeps a string key of an array, or a property name of an object,
// at f, whose Path holds the names around the key, the outermost first,
// and never the key itself (Q-021.AC-04). A key equal to the login,
// email, display name, or slug of a known user gets that user's
// replacement, as Sweep gives it to a value, when the names around it
// name a user (aroundUser), and it is no common word. A URL is not
// matched. Every other key goes through the detectors only: a key is a
// name and data alike, so no name hint applies to it (F-05).
func (s *Sweeper) Key(key string, f Field) (string, Counts) {
	own := Field{Limit: f.Limit, Kept: true, Latin1: f.Latin1}
	// The names are read last: few keys equal a value of a known user.
	if !f.Kept {
		if known, ok := s.knownKey(key, f.Latin1); ok && !commonWord(key) && aroundUser(f.Path) {
			own.Kept, own.Name = false, f.Name
			v, c := s.Sweep(known, own)
			if v == known {
				return key, c
			}
			return v, c
		}
	}
	return s.Sweep(key, own)
}

// knownKey returns the value of a known user, but for a URL, that key
// equals without case, in the bytes that the sweep knows it in, and false
// when there is none. A JSON value holds key in UTF-8, also in a latin1
// dump, whose users table gives a name in cp1252 bytes: with latin1, key
// is compared in both.
func (s *Sweeper) knownKey(key string, latin1 bool) (string, bool) {
	repl, ok := s.knownValue(key)
	if !ok && latin1 {
		if cp, held := cp1252.Encode(key); held && cp != key {
			key = cp
			repl, ok = s.knownValue(key)
		}
	}
	// Only the replacement of a URL is a URL.
	return key, ok && !strings.HasPrefix(repl, "https://")
}

// commonWord reports whether v is a common word, without case.
func commonWord(v string) bool {
	return isCommonWord[strings.ToLower(v)] || isCommonWord[pseudo.LowerASCII(v)]
}

// roleWords are the words of a name that names roles, not users (Q-021
// D-04). A role can have the same name as the login of a user.
var roleWords = map[string]bool{"role": true, "roles": true, "capabilities": true}

// aroundUser reports whether path, the names around a key, name a user
// (Q-021 D-09): the innermost name that holds a word of roleWords or of
// userWords decides, and one that holds both names a role. Without such
// a name, they name no user.
func aroundUser(path []string) bool {
	for _, name := range slices.Backward(path) {
		if slices.ContainsFunc(words(name), func(w string) bool { return roleWords[w] }) {
			return false
		}
		if UserField(name) {
			return true
		}
	}
	return false
}
