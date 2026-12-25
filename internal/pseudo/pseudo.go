// Package pseudo gives the replacement values of the users rules (M-002
// D-10) in the styles of D-04, and of the core pack's names, IP
// addresses, fillers, and post password (M-003, kinds.go), and of the
// phone numbers that the sweep finds (M-004, phone.go). It is the
// only holder of the run key: 32
// bytes from the random reader of New, kept in memory only, never stored
// or printed. Every replacement comes from HMAC-SHA256 of the run key,
// the rule kind, and the decoded original, never from a plain hash of
// the original, so a guessed original cannot be confirmed without the
// key.
//
// Equal originals get equal replacements through memo tables, and
// different originals get different logins, slugs, and emails through a
// table of the issued values, where a clash takes a longer tag. The
// tables are keyed by a digest of the original, never by the original
// itself, and they grow with the number of distinct logins and emails,
// not with the size of the dump.
package pseudo

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"hash"
	"io"
	"strconv"
	"strings"
)

// Style is the look of the replacements (D-04).
type Style int

// The styles of D-04.
const (
	Realistic Style = iota // Maria Rossi, maria.rossi.k7q2, maria.rossi.k7q2@example.com
	Synthetic              // User k7q2, user-k7q2, user-k7q2@example.com
)

// Password is the user_pass of every row (D-10). It has no hash form
// that WordPress checks (phpass and bcrypt start with $, MD5 is 32 hex
// characters), so no password matches it.
const Password = "!wanonymizer-locked" //nolint:gosec // G101: a fixed value that matches no password, not a credential

// Original is the decoded bytes of a row's user_login, user_email, and
// display_name.
type Original struct {
	Login       string // user_login
	Email       string // user_email
	DisplayName string // display_name, in the dump's charset: only compared, so that the row never gets it back (D-30)
}

// Lengths are the declared lengths of the replaced columns, in
// characters. Zero means that the column declares no length.
type Lengths struct {
	Login       int // user_login
	Slug        int // user_nicename
	Email       int // user_email
	URL         int // user_url
	DisplayName int // display_name
}

// User is the replacement of one row. Every value fits its length in
// Lengths, counted in characters. The display name is UTF-8 and may
// hold letters with marks (M-010); every other value is printable ASCII.
type User struct {
	Login       string // user_login; empty when the original login is empty
	Slug        string // user_nicename: the login with "-" for "."
	Email       string // user_email; empty when the original email is empty
	URL         string // user_url: https://example.com/<slug>, cut to fit
	DisplayName string // display_name: the name that the login is built from, in UTF-8
}

// The rule kinds of the HMAC input kind || 0x00 || original.
const (
	kindLogin        = "login"          // a user_login
	kindLoginOfEmail = "login-of-email" // the user_email of a row with an empty user_login
	kindLoginOfRow   = "login-of-row"   // a row counter, for a row with neither
	kindEmail        = "email"          // a user_email in ASCII lower case
	kindName         = "name"           // the seed of a realistic name
	kindNameAgain    = "name-again"     // the seed and draw number of a name drawn again (D-30)
)

const (
	keySize   = 32 // the bytes of the run key
	minTag    = 4  // the characters of a tag without a clash
	maxDraws  = 64 // the draws of a realistic name that may equal the row's own original
	domain    = "example.com"
	atDomain  = "@" + domain
	urlPrefix = "https://" + domain
)

// tagEncoding writes a tag: lowercase base32 of a digest.
var tagEncoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

// Generator gives the replacements of one run. It is not safe for
// concurrent use.
type Generator struct {
	mac   hash.Hash // HMAC-SHA256 keyed with the run key
	style Style
	names *lists // the name lists of the run's locale (M-010)
	rows  uint64 // the rows so far with neither a login nor an email

	logins map[digest]identity // by the digest of the original login
	emails map[digest]string   // by the digest of the lowered original email
	issued map[string]digest   // each issued login and email, to the digest of its original

	hashes map[digest]uint8    // the draw of each hash by the digest of the original (hash.go)
	hashOf map[digest]struct{} // the digest of each issued hash
}

// digest is the first 16 bytes of the HMAC of an original: the key of
// the memo tables, so that no table holds an original.
type digest [16]byte

// identity is the memo of one original login: 32 bytes.
type identity struct {
	login string // the first issued login
	realName
}

// New reads the 32-byte run key from random and returns a generator of
// the given style, whose realistic names come from the lists of locale
// for the whole run (M-010). The key stays in the HMAC state only.
func New(random io.Reader, style Style, locale Locale) (*Generator, error) {
	if style != Realistic && style != Synthetic {
		return nil, errors.New("pseudo: unknown style")
	}
	names, ok := localeLists[locale]
	if !ok {
		return nil, errors.New("pseudo: unknown locale")
	}
	var key [keySize]byte
	if _, err := io.ReadFull(random, key[:]); err != nil {
		return nil, fmt.Errorf("pseudo: read the run key: %w", err)
	}
	mac := hmac.New(sha256.New, key[:])
	clear(key[:])
	return &Generator{
		mac:    mac,
		style:  style,
		names:  names(),
		logins: map[digest]identity{},
		emails: map[digest]string{},
		issued: map[string]digest{},
		hashes: map[digest]uint8{},
		hashOf: map[digest]struct{}{},
	}, nil
}

// Format prints the generator as pseudo.Generator{...} in every verb, so
// that no fmt call prints the HMAC state or the tables.
func (Generator) Format(f fmt.State, _ rune) {
	_, _ = io.WriteString(f, "pseudo.Generator{...}")
}

// User returns the replacement of the row with the original login and
// email, fitted to the declared lengths. Equal logins get equal logins,
// slugs, and display names, and equal emails (compared in ASCII lower
// case) get equal emails, as long as the earlier value fits the lengths;
// a shorter length gets the value cut to fit, with the name part cut and
// the tag kept. For a login seen before, the realistic name is that
// login's: the login memo wins over the row's email (D-22). For a new
// login, the name comes from the row's email, or from the login when
// the email is empty. A realistic name whose display name equals the
// row's own original display name is drawn again (D-30): for a new
// login before its login is built, so that the login and the email
// follow it; for a login seen before, in this row's display name only,
// so that equal logins keep equal replacements. A synthetic display name
// that equals it takes a shorter form of User <tag> (D-40). The error
// names a column and its length, never a value.
func (g *Generator) User(orig Original, lengths Lengths) (User, error) {
	email := LowerASCII(orig.Email)
	id, err := g.identity(orig.Login, email, orig.DisplayName, lengths)
	if err != nil {
		return User{}, err
	}
	seed := orig.Login
	if seed == "" {
		seed = email
	}
	named, err := g.redraw(id, seed, orig.DisplayName, lengths.DisplayName)
	if err != nil {
		return User{}, err
	}
	u := User{
		Slug:        strings.ReplaceAll(id.login, ".", "-"),
		DisplayName: g.displayName(named, lengths.DisplayName),
	}
	if g.style == Synthetic {
		if u.DisplayName, err = syntheticDisplayName(named, orig.DisplayName, lengths.DisplayName); err != nil {
			return User{}, err
		}
	}
	if orig.Login != "" {
		u.Login = id.login
	}
	if u.URL, err = fitURL(u.Slug, lengths.URL); err != nil {
		return User{}, err
	}
	if email != "" {
		if u.Email, err = g.email(email, id, lengths.Email); err != nil {
			return User{}, err
		}
	}
	return u, nil
}

// RowUser returns what a later call of User will return for orig, a row
// with neither a login nor an email, when rows other rows of that kind
// come before it. User counts such rows instead of remembering them, so a
// run that reads its rows twice gives a row another replacement the
// second time, and only the count tells which one.
func (g *Generator) RowUser(orig Original, lengths Lengths, rows uint64) (User, error) {
	now := g.rows
	defer func() { g.rows = now }()
	g.rows += rows
	return g.User(orig, lengths)
}

// identity returns the identity of a row: from its login, else from its
// email, else from a row counter, so that a row with an empty login
// still gets a slug, a URL, and a display name. The realistic name of a
// new identity is drawn again while its display name equals own, the
// row's original display name (D-30).
func (g *Generator) identity(login, email, own string, lengths Lengths) (identity, error) {
	kind, orig := kindLogin, login
	switch {
	case login != "":
	case email != "":
		kind, orig = kindLoginOfEmail, email
	default:
		kind, orig = kindLoginOfRow, strconv.FormatUint(g.rows, 10)
		g.rows++
	}
	sum := g.sum(kind, orig)
	key := digestOf(sum)
	limit, column := loginLimit(lengths)
	id, seen := g.logins[key]
	if seen {
		if fits(id.login, limit) {
			return id, nil
		}
		// D-31: a shorter column cuts the memo login and keeps its tag.
		login, ok := g.cut(key, sum, id.login, "", limit)
		if !ok {
			return identity{}, tooShort(column, limit)
		}
		id.login = login
		return id, nil
	}
	seed := email
	if seed == "" {
		seed = orig
	}
	id.realName = g.name(seed)
	id, err := g.redraw(id, seed, own, lengths.DisplayName)
	if err != nil {
		return identity{}, err
	}
	login, ok := g.issue(key, sum, func(tag string) (string, bool) {
		if g.style == Synthetic {
			v := "user-" + tag
			return v, fits(v, limit)
		}
		return fitName(g.loginName(id), "."+tag, limit)
	})
	if !ok {
		return identity{}, tooShort(column, limit)
	}
	id.login = login
	if kind != kindLoginOfRow {
		g.logins[key] = id
	}
	return id, nil
}

// email returns the replacement of a lowered original email: the earlier
// one of an equal email, else <login>@example.com, else, when that is
// taken by another email or does not fit, a form with its own tag.
func (g *Generator) email(email string, id identity, limit int) (string, error) {
	sum := g.sum(kindEmail, email)
	key := digestOf(sum)
	prev, seen := g.emails[key]
	if seen {
		if fits(prev, limit) {
			return prev, nil
		}
		// D-31: a shorter column cuts the earlier email and keeps its
		// tag, also when it is not the tag of this row's login.
		v, ok := g.cut(key, sum, strings.TrimSuffix(prev, atDomain), atDomain, limit)
		if !ok {
			return "", tooShort("user_email", limit)
		}
		return v, nil
	}
	v, ok := id.login+atDomain, false
	if fits(v, limit) {
		if owner, taken := g.issued[v]; !taken || owner == key {
			g.issued[v] = key
			ok = true
		}
	}
	if !ok {
		v, ok = g.issue(key, sum, func(tag string) (string, bool) {
			if g.style == Synthetic {
				v := "user-" + tag + atDomain
				return v, fits(v, limit)
			}
			return fitName(g.loginName(id), "."+tag+atDomain, limit)
		})
	}
	if !ok {
		return "", tooShort("user_email", limit)
	}
	g.emails[key] = v
	return v, nil
}

// cut returns the form of prev, an earlier login or the local part of an
// earlier email, followed by suffix, that fits limit and that no other
// original holds, and records it as the value of owner (D-31). It keeps
// prev's tag and the longest prefix of prev's name part that fits; when
// another original holds that form, a shorter prefix with the same tag;
// and only when every prefix is taken, the tag made longer by characters
// of sum, the owner's own HMAC. It fails when no form fits.
func (g *Generator) cut(owner digest, sum [sha256.Size]byte, prev, suffix string, limit int) (string, bool) {
	i := strings.LastIndexAny(prev, ".-") // first.last.tag, or user-tag
	if i <= 0 {
		return "", false
	}
	name, tag := prev[:i], prev[i:]
	last := ""
	for n := min(limit-len(tag+suffix), len(name)); n >= 1; n-- {
		p := strings.TrimRight(name[:n], ".-")
		if p == last {
			continue
		}
		last = p
		if v := p + tag + suffix; g.claim(v, owner) {
			return v, true
		}
	}
	more := tagEncoding.EncodeToString(sum[:])
	for k := 1; k <= len(more); k++ {
		v, ok := fitName(name, tag+more[:k]+suffix, limit)
		if !ok {
			return "", false
		}
		if g.claim(v, owner) {
			return v, true
		}
	}
	return "", false
}

// claim records v as the value of owner, unless another original holds
// it, and reports whether owner holds it now.
func (g *Generator) claim(v string, owner digest) bool {
	if o, taken := g.issued[v]; taken && o != owner {
		return false
	}
	g.issued[v] = owner
	return true
}

// issue returns the first value that build makes from a tag of sum, at
// 4 characters and one more on each clash, that no other original holds,
// and records it as the value of owner. It fails when build cannot fit
// the value or the tags run out.
func (g *Generator) issue(owner digest, sum [sha256.Size]byte, build func(tag string) (string, bool)) (string, bool) {
	tags := tagEncoding.EncodeToString(sum[:])
	for n := minTag; n <= len(tags); n++ {
		v, ok := build(tags[:n])
		if !ok {
			return "", false
		}
		if o, taken := g.issued[v]; !taken || o == owner {
			g.issued[v] = owner
			return v, true
		}
	}
	return "", false
}

// displayName returns Given Last in UTF-8, or User <tag> of the login
// in the synthetic style, cut to limit characters. The tag is what
// follows the login's last "-", so that a cut login (D-31) gives the
// same display name.
func (g *Generator) displayName(id identity, limit int) string {
	if g.style == Synthetic {
		return cutChars("User "+id.login[strings.LastIndexByte(id.login, '-')+1:], limit)
	}
	return cutChars(g.names.displayName(id.realName), limit)
}

// syntheticDisplayName returns the synthetic display name of id cut to
// limit, User <tag>, unless it equals own, the row's original display
// name, as foldNames compares them (D-40, D-46); then the first of U <tag> and
// <tag>, cut to limit, that differs from own, so that the tag stays as
// far as the length allows. The error comes when every form equals own,
// which only a display_name of a character or two can give.
func syntheticDisplayName(id identity, own string, limit int) (string, error) {
	tag := id.login[strings.LastIndexByte(id.login, '-')+1:]
	forms := [...]string{"User " + tag, "U " + tag, tag}
	longest := 0
	for i, v := range forms {
		if limit > 0 && len(v) > limit {
			forms[i] = strings.TrimRight(v[:limit], " ")
		}
		longest = max(longest, len(forms[i]))
	}
	folds := foldNames(own, longest)
	for _, v := range forms {
		if !folds.same(v) {
			return v, nil
		}
	}
	return "", tooShort("display_name", limit)
}

// loginName returns the login form of a realistic name, given.last in
// lower-case ASCII (M-010 D-06).
func (g *Generator) loginName(id identity) string {
	return g.names.loginName(id.realName)
}

// name returns the realistic name of a seed.
func (g *Generator) name(seed string) realName {
	return g.names.nameOf(g.sum(kindName, seed))
}

// redraw returns id with its realistic name drawn again from seed, the
// n-th time from the HMAC of seed || 0x00 || n, until its display name
// cut to limit differs from own, the row's original display name (D-30).
// The names compare as foldNames folds them, under each reading of the
// bytes and of the letters, without accents, case, ignored characters,
// and the spaces around them, each Unicode space an ASCII space (D-40,
// D-46): a reader, and the accent- and case-insensitive collations, see
// the same name. A synthetic display name is not drawn again, and an own
// name with no ASCII fold equals no draw. The error comes after maxDraws
// draws, which only a display_name of a character or two can need. A
// draw's fold is at most the longest fold of a display name of the
// run's lists, and of limit characters of them (M-010), so a fold of own
// longer than that equals no draw and is not kept (D-24).
func (g *Generator) redraw(id identity, seed, own string, limit int) (identity, error) {
	if g.style != Realistic {
		return id, nil
	}
	folds := foldNames(own, g.names.foldBound(g.names.displayFold, limit))
	if len(folds) == 0 {
		return id, nil
	}
	for n := 1; folds.same(g.displayName(id, limit)); n++ {
		if n > maxDraws {
			return identity{}, tooShort("display_name", limit)
		}
		id.realName = g.names.nameOf(g.sum(kindNameAgain, seed+"\x00"+strconv.Itoa(n)))
	}
	return id, nil
}

// sum returns the HMAC of kind || 0x00 || orig under the run key.
func (g *Generator) sum(kind, orig string) [sha256.Size]byte {
	var s [sha256.Size]byte
	g.mac.Reset()
	_, _ = io.WriteString(g.mac, kind)
	_, _ = g.mac.Write([]byte{0})
	_, _ = io.WriteString(g.mac, orig)
	g.mac.Sum(s[:0])
	return s
}

func digestOf(sum [sha256.Size]byte) digest {
	var d digest
	copy(d[:], sum[:])
	return d
}

// fitName returns name, an ASCII login form, followed by suffix, with
// name cut so that the whole fits limit, and a "." or "-" left at the
// end of the cut dropped.
func fitName(name, suffix string, limit int) (string, bool) {
	if fits(name+suffix, limit) {
		return name + suffix, true
	}
	room := limit - len(suffix)
	if room < 1 {
		return "", false
	}
	return strings.TrimRight(name[:room], ".-") + suffix, true
}

// fitURL returns https://example.com/<slug>, cut to limit.
func fitURL(slug string, limit int) (string, error) {
	v := urlPrefix + "/" + slug
	if fits(v, limit) {
		return v, nil
	}
	if limit < len(urlPrefix) {
		return "", tooShort("user_url", limit)
	}
	return v[:limit], nil
}

// loginLimit returns the length that a login fits, the smaller of
// user_login and user_nicename, since the slug is as long as the login,
// and the column that declares it.
func loginLimit(l Lengths) (int, string) {
	if l.Slug > 0 && (l.Login == 0 || l.Slug < l.Login) {
		return l.Slug, "user_nicename"
	}
	return l.Login, "user_login"
}

// fits reports whether v fits limit; zero is no limit.
func fits(v string, limit int) bool {
	return limit == 0 || len(v) <= limit
}

func tooShort(column string, limit int) error {
	if limit == 0 {
		return fmt.Errorf("pseudo: %s: no unique replacement left", column)
	}
	return fmt.Errorf("pseudo: %s declares %d characters, too few for a replacement", column, limit)
}

// LowerASCII returns s with A to Z in lower case and every other byte
// as it is: how the always and never lists of a project's config fold
// case (M-006 D-07, D-08).
func LowerASCII(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; 'A' <= c && c <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if 'A' <= b[j] && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}
