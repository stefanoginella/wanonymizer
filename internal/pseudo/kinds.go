package pseudo

import (
	"crypto/sha256"
	"encoding/binary"
	"net/netip"
	"strconv"
	"strings"
)

// The replacements of the core pack's rules (M-003): names, IP
// addresses, filler text, and the post password. Each comes from the
// HMAC of the run key, the rule kind, and the decoded original, so equal
// originals get equal values within a run and a guessed original cannot
// be confirmed without the key. An empty original gives an empty value:
// an empty value stays as it is under every rule (M-002 D-10).

// PostPassword is the post_password of every protected post (M-003
// D-11): one fixed ASCII value that the README names, so that a
// protected post stays protected and opens in the copy.
const PostPassword = "wanonymizer-post" //nolint:gosec // G101: a fixed value that the README names, not a credential

// Person is the new display name and login of a users row: what the
// first pass keeps per user ID (M-003 D-09), so that the names of the
// user's profile and comments follow them. An empty one is a value that
// the row keeps empty: the names that would follow it are drawn on
// their own.
type Person struct {
	DisplayName string // the new display_name, or "" when the row's is empty
	Login       string // the new user_login, or "" when the row's is empty
}

// The rule kinds of the core pack, in the HMAC input kind || 0x00 ||
// original. A draw made again (n > 0) has the kind with againSuffix and
// the original followed by 0x00 and n.
const (
	kindFirstName = "first-name" // a first_name drawn on its own
	kindLastName  = "last-name"  // a last_name drawn on its own
	kindNickname  = "nickname"   // a nickname drawn on its own
	kindOwnName   = "own-name"   // a name of the name rule drawn on its own
	kindIP        = "ip"         // an IP address
	kindFiller    = "filler"     // a filler text
	againSuffix   = "-again"
)

// FirstName returns the first_name of a row (M-003 D-09). With the
// row's user p, it is the first word of p's new display name. Else it is
// drawn on its own from the original: a given name of the run's locale
// (realistic), drawn again while it folds as the original (D-30), or
// User (synthetic). The value is cut to limit characters; zero is no
// limit.
func (g *Generator) FirstName(orig string, p *Person, limit int) (string, error) {
	if orig == "" {
		return "", nil
	}
	if p != nil && p.DisplayName != "" {
		first, _, _ := strings.Cut(p.DisplayName, " ")
		return cutTo(first, limit), nil
	}
	if g.style == Synthetic {
		return cutTo("User", limit), nil
	}
	return g.drawOwn(kindFirstName, orig, limit, "a first-name column", func(s [sha256.Size]byte) (string, bool) {
		return cutTo(g.names.givenName(g.names.nameOf(s)), limit), true
	})
}

// LastName returns the last_name of a row (M-003 D-09). With the row's
// user p, it is what follows the first word of p's new display name.
// Else it is drawn on its own from the original: a last name of the
// run's locale, two surnames for es (realistic, M-010 D-09), or a tag
// (synthetic), drawn again while it folds as the original (D-30). The
// value is cut to limit characters; zero is no limit.
func (g *Generator) LastName(orig string, p *Person, limit int) (string, error) {
	if orig == "" {
		return "", nil
	}
	if p != nil && p.DisplayName != "" {
		_, last, _ := strings.Cut(p.DisplayName, " ")
		return cutTo(last, limit), nil
	}
	return g.drawOwn(kindLastName, orig, limit, "a last-name column", func(s [sha256.Size]byte) (string, bool) {
		if g.style == Synthetic {
			return cutTo(tagOf(s), limit), true
		}
		return cutTo(g.names.lastName(g.names.nameOf(s)), limit), true
	})
}

// Nickname returns the nickname of a row (M-003 D-09). With the row's
// user p, it is p's new login. Else it is drawn on its own from the
// original, in the login form of the style: given.last.tag in ASCII
// (realistic, M-010 D-06) or user-tag (synthetic), drawn again while it
// folds as the original.
// The value fits limit characters, the name part cut and the tag kept;
// zero is no limit. The error comes when no form fits.
func (g *Generator) Nickname(orig string, p *Person, limit int) (string, error) {
	if orig == "" {
		return "", nil
	}
	if p != nil && p.Login != "" {
		return cutTo(p.Login, limit), nil
	}
	return g.drawOwn(kindNickname, orig, limit, "a nickname column", func(s [sha256.Size]byte) (string, bool) {
		if g.style == Synthetic {
			v := "user-" + tagOf(s)
			return v, fits(v, limit)
		}
		return fitName(g.names.loginName(g.names.nameOf(s)), "."+tagOf(s), limit)
	})
}

// Name returns the value of the name rule, such as a comment_author
// (M-003 D-09). With the row's user p, it is p's new display name. Else
// it is drawn on its own from the original, so that equal originals get
// equal names: Given Last of the run's locale (realistic), drawn again
// while it folds as the original (D-30), or User <tag> (synthetic), in a
// shorter form when it equals the original (D-40). The value is cut to
// limit characters; zero is no limit.
func (g *Generator) Name(orig string, p *Person, limit int) (string, error) {
	if orig == "" {
		return "", nil
	}
	if p != nil && p.DisplayName != "" {
		return cutTo(p.DisplayName, limit), nil
	}
	if g.style == Synthetic {
		v, err := syntheticDisplayName(identity{login: "user-" + tagOf(g.sum(kindOwnName, orig))}, orig, limit)
		if err != nil {
			return "", tooShort("a name column", limit)
		}
		return v, nil
	}
	return g.drawOwn(kindOwnName, orig, limit, "a name column", func(s [sha256.Size]byte) (string, bool) {
		return cutTo(g.names.displayName(g.names.nameOf(s)), limit), true
	})
}

// drawOwn returns the first draw of orig under kind that build makes
// from the n-th HMAC and that does not fold as orig, as foldNames
// compares them (D-30, D-40): the 0th from kind || 0x00 || orig, the
// n-th from kind-again || 0x00 || orig || 0x00 || n. The error names
// column and limit when build cannot fit a draw, or after maxDraws
// draws, which only a limit of a character or two can need.
func (g *Generator) drawOwn(kind, orig string, limit int, column string, build func([sha256.Size]byte) (string, bool)) (string, error) {
	folds := foldNames(orig, g.names.foldBound(g.names.drawFold, limit))
	s := g.sum(kind, orig)
	for n := 1; ; n++ {
		v, ok := build(s)
		if !ok {
			return "", tooShort(column, limit)
		}
		if v != "" && !folds.same(v) {
			return v, nil
		}
		if n > maxDraws {
			return "", tooShort(column, limit)
		}
		s = g.sum(kind+againSuffix, orig+"\x00"+strconv.Itoa(n))
	}
}

// The ranges of the IP replacements: 240.0.0.0/4, which RFC 1112
// reserves for future use, for IPv4 (M-010 D-01, D-08), and the
// documentation range of RFC 3849 for IPv6 (M-003 D-07).
const (
	ip4PoolBase = 240 << 24 // 240.0.0.0
	ip4PoolBits = 28        // the host bits of 240.0.0.0/4
)

var ip6Net = [4]byte{0x20, 0x01, 0x0d, 0xb8}

// ip6Longest is the length of the longest IPv6 replacement:
// 2001:db8::xxxx:xxxx:xxxx:xxxx.
const ip6Longest = len("2001:db8::ffff:ffff:ffff:ffff")

// ip4Longest and ip4Shortest are the lengths of the longest and the
// shortest IPv4 replacements.
const (
	ip4Longest  = len("255.255.255.255")
	ip4Shortest = len("240.0.0.0")
)

// IP returns the replacement of an IP address (M-003 D-07, M-010 D-01),
// equal for equal originals. An original with a ":" is IPv6 and, in a
// column of at least ip6Longest characters, gets an address of
// 2001:db8::/32 with 64 bits of the HMAC. Every other original, and an
// IPv6 one in a shorter column, gets an address of 240.0.0.0/4 with 28
// bits of the HMAC, so that two originals share one by chance only; in a
// column shorter than the longest of them (255.255.255.255, 15
// characters), one of those that fit, drawn evenly. What fits depends on
// limit only, never on the draw: a column shorter than the shortest
// (240.0.0.0, 9 characters) fails for every original. Zero is no limit.
func (g *Generator) IP(orig string, limit int) (string, error) {
	return g.IPAgain(orig, limit, 0)
}

// IPAgain returns the n-th other draw of IP's replacement of orig (M-004
// D-29), for an address whose first draw another original holds in a
// UNIQUE column: the same ranges and fit, from the HMAC of the kind with
// againSuffix, and orig, 0x00, and n. n 0 is IP's draw.
func (g *Generator) IPAgain(orig string, limit, n int) (string, error) {
	if orig == "" {
		return "", nil
	}
	s := g.sum(kindIP, orig)
	if n > 0 {
		s = g.sum(kindIP+againSuffix, orig+"\x00"+strconv.Itoa(n))
	}
	if strings.Contains(orig, ":") && (limit == 0 || limit >= ip6Longest) {
		var a [16]byte
		copy(a[:4], ip6Net[:])
		copy(a[8:], s[:8])
		return netip.AddrFrom16(a).String(), nil
	}
	if limit == 0 || limit >= ip4Longest {
		var a [4]byte
		binary.BigEndian.PutUint32(a[:], ip4PoolBase|binary.BigEndian.Uint32(s[8:12])&(1<<ip4PoolBits-1))
		return netip.AddrFrom4(a).String(), nil
	}
	if limit < ip4Shortest {
		return "", tooShort("an ip column", limit)
	}
	// The first octet has 3 digits and the address 3 dots: the last three
	// octets have what is left of limit.
	return ip4Fitting(binary.BigEndian.Uint64(s[8:16]), limit-ip4Shortest+3).String(), nil
}

// The values of an octet by the digits they have in decimal: octetCount
// of them from octetFirst, for 1, 2, and 3 digits (0-9, 10-99, 100-255).
var (
	octetCount = [4]uint64{1: 10, 2: 90, 3: 156}
	octetFirst = [4]uint64{1: 0, 2: 10, 3: 100}
)

// ip4Fitting returns the address of 240.0.0.0/4 that the draw r picks,
// evenly, among those whose last three octets have at most digits
// decimal digits together; digits is at least 3. It counts them by the
// digits of each octet instead of a walk over the pool: the groups of
// the octets' digit lengths come in a fixed order, and inside a group
// the first octet varies fastest, then the fourth, the third, and the
// second.
func ip4Fitting(r uint64, digits int) netip.Addr {
	var groups [27][3]int
	n, total := 0, uint64(0)
	for b := 1; b <= 3; b++ {
		for c := 1; c <= 3; c++ {
			for d := 1; d <= 3; d++ {
				if b+c+d <= digits {
					groups[n] = [3]int{b, c, d}
					n++
					total += 16 * octetCount[b] * octetCount[c] * octetCount[d]
				}
			}
		}
	}
	k := r % total
	for _, grp := range groups[:n] {
		size := 16 * octetCount[grp[0]] * octetCount[grp[1]] * octetCount[grp[2]]
		if k >= size {
			k -= size
			continue
		}
		a := [4]byte{byte(240 + k%16)}
		k /= 16
		for i := 3; i >= 1; i-- {
			l := grp[i-1]
			a[i] = byte(octetFirst[l] + k%octetCount[l]) //nolint:gosec // G115: at most 255, the last value of 3 digits
			k /= octetCount[l]
		}
		return netip.AddrFrom4(a)
	}
	return netip.AddrFrom4([4]byte{240}) // not reached: k < total
}

// Filler returns ASCII filler text for a free-text original (M-003
// D-02): sentences of words of fillerWords, exactly as many bytes as the
// original, cut to limit characters (zero is no limit). It starts with a
// capital letter and never ends with a space. Equal originals get equal
// fillers; the words come from SHA-256 in counter mode over the HMAC of
// the original, so a filler of any length takes one HMAC of it.
func (g *Generator) Filler(orig string, limit int) string {
	n := len(orig)
	if limit > 0 {
		n = min(n, limit)
	}
	if n == 0 {
		return ""
	}
	w := wordStream{seed: g.sum(kindFiller, orig)}
	b := make([]byte, 0, n+16)
	for len(b) < n {
		words := 4 + int(w.next()%9) // a sentence of 4 to 12 words
		for k := range words {
			word := fillerWords[int(w.next())%len(fillerWords)]
			if k == 0 {
				b = append(b, word[0]-'a'+'A')
				b = append(b, word[1:]...)
			} else {
				b = append(b, ' ')
				b = append(b, word...)
			}
			if len(b) >= n {
				break
			}
		}
		b = append(b, '.', ' ')
	}
	b = b[:n]
	if b[n-1] == ' ' {
		b[n-1] = 'a'
		if n > 1 && b[n-2] == '.' {
			b[n-1] = 'A'
		}
	}
	return string(b)
}

// wordStream gives the bytes of SHA-256(seed || counter) for counter 0,
// 1, and so on.
type wordStream struct {
	seed    [sha256.Size]byte
	counter uint64
	block   [sha256.Size]byte
	rest    []byte
}

func (w *wordStream) next() byte {
	if len(w.rest) == 0 {
		var in [sha256.Size + 8]byte
		copy(in[:], w.seed[:])
		binary.BigEndian.PutUint64(in[sha256.Size:], w.counter)
		w.counter++
		w.block = sha256.Sum256(in[:])
		w.rest = w.block[:]
	}
	c := w.rest[0]
	w.rest = w.rest[1:]
	return c
}

// fillerWords are the words of a filler text: lowercase ASCII letters,
// at least two each, from the placeholder text lorem ipsum.
var fillerWords = [...]string{
	"lorem", "ipsum", "dolor", "sit", "amet", "consectetur",
	"adipiscing", "elit", "sed", "do", "eiusmod", "tempor", "incididunt",
	"ut", "labore", "et", "dolore", "magna", "aliqua", "enim", "ad",
	"minim", "veniam", "quis", "nostrud", "exercitation", "ullamco",
	"laboris", "nisi", "aliquip", "ex", "ea", "commodo", "consequat",
	"duis", "aute", "irure", "in", "reprehenderit", "voluptate", "velit",
	"esse", "cillum", "fugiat", "nulla", "pariatur", "excepteur", "sint",
	"occaecat", "cupidatat", "non", "proident", "sunt", "culpa", "qui",
	"officia", "deserunt", "mollit", "anim", "id", "est", "laborum",
}

// tagOf returns the 4-character tag of a sum.
func tagOf(s [sha256.Size]byte) string {
	return tagEncoding.EncodeToString(s[:])[:minTag]
}

// cutTo returns v, in UTF-8, cut to limit characters, never inside one,
// without spaces at the end of the cut; zero is no limit.
func cutTo(v string, limit int) string {
	return cutChars(v, limit)
}
