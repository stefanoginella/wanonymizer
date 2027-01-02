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
// the same one, unless its columns have other lengths, or one of them is a
// password. Two values that differ by more than letter case never do, except
// in Browser, and when IP returns an empty text. Only one goroutine can use it
// at a time.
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
	return r.replace(value, form{text: value}, limit)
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

const passwordLetters = 12

// Password replaces a password with one word that shows nothing of it, also
// not its length. If the form of the password stayed, a few tries could find
// it. If a name in it had the same invented word as elsewhere, a reader of the
// copy could turn it back, because the live site shows the names. Two
// passwords that differ only in letter case get two words too.
func (r *Replacer) Password(value string, limit int) (string, error) {
	if value == "" {
		return "", nil
	}
	length := passwordLetters
	if limit > 0 {
		length = min(length, limit)
	}
	old := fold(value[:min(len(value), maxPart)]) // A longer one does not fit into the word anyway.
	original := r.hash('p', value, strings.Clone)
	from := r.source('l', string(original[:]))
	for range 50 { // More than 5 only in a very short column.
		made := string(from.letters(length))
		if !strings.Contains(made, old) && r.give(made, short(original)) {
			return made, nil
		}
	}
	return "", errNoRoom
}

// Email replaces an email address. Text that is none is read as words.
func (r *Replacer) Email(value string, limit int) (string, error) {
	if at := strings.LastIndexByte(value, '@'); at >= 0 {
		f := form{text: value[:at], end: "@" + domain}
		if f.hasWord() {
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
	f := form{start: []part{{kind: signs, old: []byte(start)}}, text: rest}
	if server != "" { // http:// alone has none
		host, port := splitServer(server)
		if start == "" { // The digits can belong to a name, as in St.Gallen:90210.
			port = ""
		}
		name := part{kind: word, old: []byte(fold(host[:min(len(host), maxPart)]))}
		about := max(shortestWord, utf8.RuneCount(name.old)-len("."+domain))
		name.new = r.source('h', host).like(name, about)
		f.start = append(f.start, name, part{kind: signs, old: []byte("." + domain + port)})
	}
	return r.replace(value, f, limit)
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
	if !f.hasWord() {
		return value, nil
	}
	original := short(r.hash('v', value, fold))
	extra := r.source('x', value)
	for attempt := range 50 { // More than 5 only in a very short column.
		text, ok := r.write(f, limit, extra, min(2*attempt, 8))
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
	replacement := short(r.hash('r', strings.TrimRightFunc(text, isIgnoredAtEnd), comparedText))
	if first, taken := r.given[replacement]; taken && first != original {
		return false
	}
	r.given[replacement] = original
	return true
}

// comparedText and isIgnoredAtEnd leave the part of a replacement in which all
// of them must differ. MySQL and MariaDB can ignore letter case, control
// characters, and spaces at the end, and then a unique key refuses the second
// value.
func comparedText(text string) string {
	return strings.Map(func(c rune) rune {
		if isControl(c) {
			return -1
		}
		return c
	}, strings.ToLower(text))
}

func isIgnoredAtEnd(c rune) bool { return c == ' ' || isControl(c) }

func isControl(c rune) bool { return c < ' ' || c == 0x7f }

// hash returns a hash that nobody can make without the key. Each use has its
// own letter, so that two uses of one text have nothing in common. Only the
// form of the text counts. The text is read in pieces, because a second copy of
// a large one would need too much memory.
func (r *Replacer) hash(use byte, text string, form func(piece string) string) (sum [sha256.Size]byte) {
	r.mac.Reset()
	piece := []byte{use}
	for more := true; more; more = text != "" {
		size := min(len(text), maxPart)
		for range utf8.UTFMax { // A piece does not end inside a character.
			if size < len(text) && !utf8.RuneStart(text[size]) {
				size--
			}
		}
		r.mac.Write(append(piece, form(text[:size])...))
		piece, text = piece[:0], text[size:]
	}
	r.mac.Sum(sum[:0])
	return sum
}

func short(sum [sha256.Size]byte) uint64 { return binary.BigEndian.Uint64(sum[:]) }

// A source is an endless row of numbers that the key and a text decide. Letter
// case in the text makes no difference.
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
		s.sum = s.r.hash(s.use, s.text, fold)
	} else if i == 0 {
		s.sum = s.r.hash('n', string(s.sum[:]), strings.Clone)
	}
	s.read++
	return s.sum[i]
}
