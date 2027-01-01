// Package replace makes the replacements for personal values: invented words,
// other digits in the form of the original, and other IP addresses. They all
// come from a random key that is new in each run, so nobody can turn a
// replacement back, or check a guess of the original. The short form of a
// browser needs no key: it comes from a fixed list.
package replace

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"hash"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// domain is reserved, so no real person gets an email or a visit.
const domain = "example.com"

var errNoRoom = errors.New("a value cannot be shortened to fit its column")

// A Replacer makes the replacements of one run. The same value always gets
// the same one, unless its columns have other lengths. Two values that differ
// by more than letter case never do, except in Browser, and when IP returns an
// empty text. Only one goroutine can use it at a time.
type Replacer struct {
	mac hash.Hash // has the only copy of the key, where a print does not show it
	// given holds a hash of each replacement, and a hash of its original.
	given map[uint64]uint64
}

// New returns a Replacer with a new random key.
func New() *Replacer {
	key := make([]byte, 32)
	rand.Read(key) // It never returns an error.
	return &Replacer{mac: hmac.New(sha256.New, key), given: map[uint64]uint64{}}
}

// Words replaces a login, a page address, or another text. Like all methods
// here, it returns at most limit characters, and an error when the column has
// no room for a replacement. The limit 0 means that the column has none. A
// value of only signs stays as it is.
func (r *Replacer) Words(value string, limit int) (string, error) {
	return r.replace(value, form{parts: r.invent(value)}, limit)
}

var wholeEmail = regexp.MustCompile(`^[^\s@]+@[^\s@]+$`)

// Name replaces the name of a person. A name that is an email as a whole is
// read like a login, because WordPress uses the login when a user gives no
// name. In Rose @ Paris, the sign stays between two words.
func (r *Replacer) Name(value string, limit int) (string, error) {
	if wholeEmail.MatchString(value) {
		return r.Email(value, limit)
	}
	return r.Words(value, limit)
}

// Email replaces an email address. Text that is none is read as words.
func (r *Replacer) Email(value string, limit int) (string, error) {
	if at := strings.LastIndexByte(value, '@'); at >= 0 {
		f := form{parts: r.invent(value[:at]), end: "@" + domain}
		if f.firstWord() >= 0 {
			return r.replace(value, f, limit)
		}
	}
	return r.Words(value, limit)
}

// URL replaces a web address. Text that is none is read as words. A login
// and a password in the address go away.
func (r *Replacer) URL(value string, limit int) (string, error) {
	start, server, rest, ok := splitAddress(value)
	if !ok {
		return r.Words(value, limit)
	}
	parts := []part{{kind: signs, old: []byte(start)}}
	if server != "" { // http:// alone has none
		host, port := splitServer(server)
		if start == "" { // The digits can belong to a name, as in St.Gallen:90210.
			port = ""
		}
		name := part{kind: word, old: []byte(fold(host))}
		about := max(shortestWord, utf8.RuneCountInString(host)-len("."+domain))
		name.new = r.source('h', string(name.old)).like(name, about)
		parts = append(parts, name, part{kind: signs, old: []byte("." + domain + port)})
	}
	return r.replace(value, form{parts: append(parts, r.invent(rest)...), fixed: len(parts)}, limit)
}

// A server name without http:// before it.
var bareServer = regexp.MustCompile(`^[^\s@]*[^\s@.]\.[^\s@.][^\s@]*$`)

// splitAddress splits a web address into its start, such as https://, the
// server with all that belongs to it, and the rest from the path on.
func splitAddress(text string) (start, server, rest string, ok bool) {
	start, server, ok = strings.Cut(text, "//")
	switch strings.ToLower(start) {
	case "", "http:", "https:":
		start += "//"
	default:
		ok = false
	}
	if !ok {
		start, server = "", text
	}
	if i := strings.IndexAny(server, "/?#"); i >= 0 {
		server, rest = server[:i], server[i:]
	}
	return start, server, rest, ok || bareServer.MatchString(server)
}

// Another colon before the port is a part of a password or of an IPv6
// address, and then the digits after the last colon can be one too.
var hostAndPort = regexp.MustCompile(`(?s)^([^:]+|\[.*\]):([0-9]+)$`)

// splitServer splits login:password@host:port, and leaves out the login, the
// password, and a number that is too high for a port. The port has its colon.
func splitServer(server string) (host, port string) {
	if at := strings.LastIndexByte(server, '@'); at < len(server)-1 {
		server = server[at+1:]
	}
	found := hostAndPort.FindStringSubmatch(server)
	if found == nil {
		return server, ""
	}
	if _, err := strconv.ParseUint(found[2], 10, 16); err != nil {
		return found[1], ""
	}
	return found[1], ":" + found[2]
}

// replace writes the replacement of a value. When another value has it
// already, it gets extra letters.
func (r *Replacer) replace(value string, f form, limit int) (string, error) {
	if f.firstWord() < 0 {
		return value, nil
	}
	value = fold(value)
	original := r.short('v', value)
	extra := r.source('x', value)
	for attempt := range 50 { // More than 5 only in a very short column.
		text, ok := f.write(limit, extra, min(2*attempt, 8))
		if !ok {
			break
		}
		if r.give(text, original) {
			return text, nil
		}
	}
	return "", errNoRoom
}

// give gives a replacement to the value with this hash, and returns false when
// another value has it already. The same value finds the same one again,
// because no replacement is ever taken back.
func (r *Replacer) give(text string, original uint64) bool {
	replacement := r.short('r', comparedText(text))
	if first, taken := r.given[replacement]; taken && first != original {
		return false
	}
	r.given[replacement] = original
	return true
}

// comparedText returns the part of a replacement in which all of them must
// differ. MySQL and MariaDB can ignore letter case, control characters, and
// spaces at the end, and then a unique key refuses the second value.
func comparedText(text string) string {
	return strings.TrimRight(strings.Map(func(c rune) rune {
		if c < ' ' || c == 0x7f {
			return -1
		}
		return c
	}, strings.ToLower(text)), " ")
}

// hash returns a hash that nobody can make without the key. Each use has its
// own letter, so that two uses of one text have nothing in common.
func (r *Replacer) hash(use byte, text string) (sum [sha256.Size]byte) {
	r.mac.Reset()
	r.mac.Write(append([]byte{use}, text...))
	r.mac.Sum(sum[:0])
	return sum
}

func (r *Replacer) short(use byte, text string) uint64 {
	sum := r.hash(use, text)
	return binary.BigEndian.Uint64(sum[:])
}

// A source is an endless row of numbers that the key and a text decide.
type source struct {
	r    *Replacer
	use  byte
	text string
	sum  [sha256.Size]byte
	read int
}

func (r *Replacer) source(use byte, text string) *source {
	return &source{r: r, use: use, text: text}
}

// below returns the next number. It is at least 0 and less than n.
func (s *source) below(n int) int {
	return int(s.next()) % n
}

func (s *source) next() byte {
	i := s.read % len(s.sum)
	if s.read == 0 {
		s.sum = s.r.hash(s.use, s.text)
	} else if i == 0 {
		s.sum = s.r.hash('n', string(s.sum[:]))
	}
	s.read++
	return s.sum[i]
}
