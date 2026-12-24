package sweep

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/phonenumbers"
)

// phoneRegions are the regions of D-05 whose national numbers the
// sweep finds, in the order that breaks a tie between two of them. A
// number written with + or 00 is found whatever its country.
var phoneRegions = [...]string{"US", "CA", "GB", "IE", "DE", "FR", "IT", "ES", "NL", "BE", "CH", "AT", "AU", "BR", "IN"}

// minPhoneDigits is the fewest digits that a part of a value must
// hold, and a number found in it, for the phone detector to run (D-05):
// shorter digit runs are mostly IDs, prices, and dates.
const minPhoneDigits = 7

// phoneSpans returns the phone numbers of part (D-05), a part of value
// at offset base, each with the calling code that the matcher read.
//
// libphonenumber's matcher runs at VALID for each region of D-05, in
// their order, all on one scan of the candidates (FindNumbersInRegions
// yields each region's FindNumbersWithLeniency matches in turn). Its
// matches then pass a filter, because a valid national number of one
// region is often an ID, a timestamp, or a ZIP+4 code (1716000000 is a
// valid Indian number, 90210-1234 a valid Spanish one):
//   - the number holds 7 digits or more;
//   - it does not sit inside a longer run of letters or digits, also
//     not one joined by a dot, hyphen, or slash (2026-0123-4567);
//   - a number without + holds a separator, or is a digit run of 00,
//     the calling code that the matcher read, and the national number
//     (D-05: numbers written with + or 00): a bare digit run is an ID as
//     likely as a phone (a phone written as digits only is found by its
//     name, D-04);
//   - a number without + has its digits grouped as its region writes
//     them: exactly as one of the region's formats groups them
//     (libphonenumber's EXACT_GROUPING check, with its alternate
//     formats), or with no group of the format split (STRICT_GROUPING)
//     and the format's first group, the area code or mobile prefix, as a
//     group of its own (leadGroupOwn); so 90210-1234 is no Spanish
//     902 10 12 34.
//
// Where the matches of several regions overlap, the longest wins, then
// the first, then the one of the earlier region.
//
// The matcher reads only the windows of phoneWindows, which give it the
// matches that it finds in the whole part, so a long text costs it
// little more than its digits. Once a region keeps a match as long as
// any match of its window can be, the later regions cannot change the
// result, and do not run.
//
// With a cache, each window's result comes from it when it holds the
// window's key (phoneWindowKey), and goes into it when it does not: the
// result is the one that the window gives without the cache, in the
// same order.
//
// Last, a match that reads the pixel size of an image file name is
// dropped, and the text before the size read again (dropSize); and a
// match that is the date and time in the slug of an order is dropped
// (inOrderSlug).
func phoneSpans(part string, base int, value string, cache *phoneCache) []span {
	if n := digitCount(part); n < minPhoneDigits || n == len(part) && !strings.HasPrefix(part, "00") {
		// Too few digits, or digits only: phoneKept keeps no number
		// without +, 00, or a separator.
		return nil
	}
	type found struct {
		span
		region int
	}
	var out []span
	var all []found
	var claimed []bool
	var keyBuf [128]byte
	buf := keyBuf[:0]
	for _, w := range phoneWindows(part) {
		n := len(out)
		var key phoneKey
		keyed := false // the window has a key: its result is cached
		if cache != nil {
			key, buf, keyed = phoneWindowKey(buf, part, base, value, w)
		}
		if keyed {
			if hits, ok := cache.get(key); ok {
				at := base + w.start
				for _, h := range hits {
					out = append(out, span{start: at + int(h.start), end: at + int(h.end), kind: kindPhone, country: int(h.country)})
				}
				out = dropSize(out, n, at, value, cache)
				continue
			}
		}
		text := part[w.start:w.end]
		all = all[:0]
		r := 0 // the index of region in phoneRegions
		for region, m := range phonenumbers.FindNumbersInRegions(text, phoneRegions[:], phonenumbers.VALID, math.MaxInt) {
			for phoneRegions[r] != region {
				r++
			}
			s, e := w.start+m.Start(), w.start+m.End()
			if s >= w.last {
				// A number of the next cluster, which its own window finds.
				// A region's matches come in order, each from the end of the
				// one before, so its later ones are of that cluster too; the
				// text holds at most phoneTrail runes after last.
				continue
			}
			if !phoneKept(m, region, value, base+s, base+e) {
				continue
			}
			cc := int(m.Number().GetCountryCode())
			all = append(all, found{span{start: base + s, end: base + e, kind: kindPhone, country: cc}, r})
			if s == w.from && e == w.to {
				// Every match of the cluster lies in [from, to): none of a
				// later region is longer, or as long and earlier. The later
				// matches of this region start at e or after it, past last,
				// and would be dropped above. So the result is settled.
				break
			}
		}
		// The matches of a window lie in its text, and the windows do
		// not share a match: each window's overlaps are settled on its
		// own, with a mark per byte of its text, so the cost grows with
		// the matches' lengths only.
		slices.SortFunc(all, func(a, b found) int {
			if d := (b.end - b.start) - (a.end - a.start); d != 0 {
				return d
			}
			if a.start != b.start {
				return a.start - b.start
			}
			return a.region - b.region
		})
		claimed = slices.Grow(claimed[:0], len(text))[:len(text)]
		clear(claimed)
		at := base + w.start
		for _, f := range all {
			if !slices.Contains(claimed[f.start-at:f.end-at], true) {
				out = append(out, f.span)
				for i := f.start - at; i < f.end-at; i++ {
					claimed[i] = true
				}
			}
		}
		if keyed {
			cache.put(key, out[n:], at)
		}
		out = dropSize(out, n, at, value, cache)
	}
	out = slices.DeleteFunc(out, func(sp span) bool { return inOrderSlug(value, sp) })
	slices.SortFunc(out, func(a, b span) int { return a.start - b.start })
	return out
}

const (
	// phoneLead is the most runes that a match holds before its first
	// digit: two of ( [ + each with up to 4 runes of punctuation.
	phoneLead = 10
	// phoneTrail is the most runes that the matcher reads after the last
	// digit of a match: a # that ends an extension, then the 3 runes of
	// the :mm after a time that it skips (2026-11-30 10:00).
	phoneTrail = 4
)

// phoneWindow is the part [start, end) of a text that the matcher reads
// for one cluster of digits, whose last digit ends at last; every match
// of the cluster lies in [from, to).
type phoneWindow struct {
	start, end, from, last, to int
}

// phoneWindows returns the windows of text in which the matcher finds
// the numbers of each cluster of digits that holds minPhoneDigits ASCII
// digits or more, as it finds them in the whole text.
//
// Two digits are in one cluster when the text between them could sit
// between two digits of one match of the matcher (phoneGap), so every
// match holds the digits of one cluster only. A match starts at a digit,
// or at a ( [ or + up to phoneLead runes of those and punctuation before
// its first digit, so not before from; it ends at a digit or at a # after
// one, so not after to; and the matcher reads the rune before it and up
// to phoneTrail runes after its last digit. The regular expression of
// its candidates cannot cross a gap, and holds no anchor. So the
// matcher, run on a window from the rune before from (not before the
// last digit of the cluster before) to phoneTrail runes after the last
// digit, finds the same candidates of the cluster with the same runes
// around them, and then those of the next cluster, cut short, which
// phoneSpans drops. A cluster with fewer ASCII digits holds no number
// that phoneKept keeps, and neither does a plainCluster.
func phoneWindows(text string) []phoneWindow {
	var (
		out   []phoneWindow
		back  [phoneLead + 2]int // the starts of the last runes
		runes int
		w     = phoneWindow{start: -1} // the cluster's window, start -1 before the first digit
		first int                      // the start of the cluster's first digit
		ascii int                      // the ASCII digits of the cluster
	)
	flush := func() {
		if w.start < 0 || ascii < minPhoneDigits {
			return
		}
		w.to = w.last
		if w.last < len(text) && text[w.last] == '#' {
			w.to++
		}
		if plainCluster(text[first:w.last], text[w.last:], w.from == first && w.to == w.last) {
			return
		}
		w.end = runesAfter(text, w.last, phoneTrail)
		out = append(out, w)
	}
	for i := 0; i < len(text); {
		r, n := utf8.DecodeRuneInString(text[i:])
		if unicode.IsDigit(r) {
			if w.start < 0 || !phoneGap(text[w.last:i]) {
				flush()
				// Walk back over the runes that can start a match, to the
				// first one that can, from; the window starts at the rune
				// before it, which the matcher checks.
				prev := w.last // the end of the digit before, or 0
				w.from, first, ascii = i, i, 0
				lead := 0 // the runes from from to i
				for j := 1; j <= min(runes, phoneLead); j++ {
					p := back[(runes-j)%len(back)]
					c, _ := utf8.DecodeRuneInString(text[p:])
					if p < prev || !phonePunct(c) && !phoneLeadRune(c) {
						break
					}
					if phoneLeadRune(c) {
						w.from, lead = p, j
					}
				}
				w.start = prev
				if runes > lead {
					w.start = max(prev, back[(runes-lead-1)%len(back)])
				}
			}
			if r < utf8.RuneSelf {
				ascii++
			}
			w.last = i + n
		}
		back[runes%len(back)] = i
		runes++
		i += n
	}
	flush()
	return out
}

// phoneLeadRune reports whether r can start a match before its first
// digit: ( [ + or, to be safe, any rune beyond ASCII (as （ ［ ＋).
func phoneLeadRune(r rune) bool {
	return r >= utf8.RuneSelf || r == '(' || r == '[' || r == '+'
}

// phonePunct reports whether r is punctuation of the matcher: - x ( ) [ ]
// . / ~ space, or, to be safe, any rune beyond ASCII.
func phonePunct(r rune) bool {
	return r >= utf8.RuneSelf || strings.ContainsRune("-xX ()[]./~", r)
}

// plainCluster reports whether c, a cluster of digits from its first
// digit to its last, with after the text after it, holds no number that
// phoneKept keeps. bare reports that no match can start before c or end
// after it.
//
// A bare c holds none when it is ASCII digits only and does not start
// with 00, so every match in it is a bare digit run, or when it is an
// ISO date of isoDate
// (2026-11-30, also the date of 2026-11-30T10:00:00Z).
//
// Any c holds none when it is groups of up to 20 ASCII digits joined by
// up to 4 of - . / and space, and is a date with slashes (30/11/2026) or
// a time stamp followed by :mm (2026-11-30 10:00): the matcher's first
// candidate of the cluster is c as a whole, after the ( [ + and
// punctuation before it if any (they hold no digit, so its patterns read
// the same in both), and the matcher drops that candidate, before it
// tries any part of it, with those patterns.
func plainCluster(c, after string, bare bool) bool {
	if bare && (digitCount(c) == len(c) && !strings.HasPrefix(c, "00") || isoDate(c)) {
		return true
	}
	if !rePlainCluster.MatchString(c) {
		return false
	}
	return reSlashDate.MatchString(c) || reTimeStamp.MatchString(c) && reTimeStampEnd.MatchString(after)
}

// isoDate reports whether c is an ISO date in the digits of the
// matcher's time stamps (2026-11-30): yyyy-mm-dd with the year from 1000
// to 2999, the month from 00 to 19, and the day from 00 to 39.
//
// In a bare cluster, such a date holds no number that phoneKept keeps:
// every part of it with 7 digits or more but the whole is joined to a
// digit, and the matcher at VALID finds the whole as a number of no
// region of D-05 that phoneKept keeps. Of the text around the date, the
// matcher and phoneKept read only the runes next to it, and those can
// only drop a match. A check of every such date alone against
// phonenumbers v2.1.0 found none (2026-12-05); and a date is no phone
// by AC-02 whatever the matcher's data.
func isoDate(c string) bool {
	if len(c) != len("2026-11-30") || c[4] != '-' || c[7] != '-' {
		return false
	}
	return (c[0] == '1' || c[0] == '2') && c[5] <= '1' && c[8] <= '3' &&
		digitCount(c[:4]) == 4 && digitCount(c[5:7]) == 2 && digitCount(c[8:]) == 2
}

var (
	// rePlainCluster is a cluster whose groups the matcher's pattern takes
	// whole: up to 21 groups of up to 20 digits, each joined by up to 4
	// runes of its punctuation.
	rePlainCluster = regexp.MustCompile(`^[0-9]{1,20}(?:[-./ ]{1,4}[0-9]{1,20}){0,20}$`)
	// reSlashDate, reTimeStamp, and reTimeStampEnd are the matcher's
	// slashSeparatedDates, timeStamps, and timeStampsSuffix (anchored, as
	// the matcher reads it right after its candidate), from
	// phonenumbermatcher.go of github.com/nyaruka/phonenumbers/v2 v2.1.0
	// (MIT).
	reSlashDate    = regexp.MustCompile(`(?:(?:[0-3]?\d/[01]?\d)|(?:[01]?\d/[0-3]?\d))/(?:[12]\d)?\d{2}`)
	reTimeStamp    = regexp.MustCompile(`[12]\d{3}[-/]?[01]\d[-/]?[0-3]\d +[0-2]\d$`)
	reTimeStampEnd = regexp.MustCompile(`^:[0-5]\d`)
)

// runesAfter returns the offset of text n runes after i, or its end.
func runesAfter(text string, i, n int) int {
	for ; n > 0 && i < len(text); n-- {
		_, size := utf8.DecodeRuneInString(text[i:])
		i += size
	}
	return i
}

// phoneGap reports whether g, the text between two digits, can sit
// between two digits of one match of libphonenumber's matcher: up to 4
// runes of its punctuation, ;ext=, a run of - and space, or the label of
// an extension with the separators that its pattern allows around it.
// Every rune beyond ASCII counts as punctuation and as a letter of a
// label, so g may pass where the matcher does not join, never the other
// way.
func phoneGap(g string) bool {
	if g == "" || strings.EqualFold(g, ";ext=") {
		return true
	}
	if utf8.RuneCountInString(g) <= 4 && !strings.ContainsFunc(g, func(r rune) bool {
		return r < utf8.RuneSelf && !strings.ContainsRune("-xX ()[]./~", r)
	}) {
		return true
	}
	if strings.Trim(g, "- ") == "" {
		return true
	}
	label := strings.TrimLeft(g, " \u00a0\t,")
	label = strings.TrimRight(label, " \u00a0\t,-")
	for _, sep := range []string{":", ".", "\uff0e"} {
		if s, ok := strings.CutSuffix(label, sep); ok {
			label = s
			break
		}
	}
	return extLabel(label)
}

// extLabels are the extension labels of the matcher's pattern in ASCII,
// matched without case.
var extLabels = [...]string{
	"xt", "ext", "xtn", "extn", "xtensio", "extensio", "xtension", "extension",
	"anexo", "x", "#", "~", "int",
}

// extLabel reports whether s can be an extension label of the matcher:
// one of extLabels, or up to 12 runes beyond ASCII and of the letters of
// extLabels (as extensión, ｅｘｔ, or доб).
func extLabel(s string) bool {
	if s == "" {
		return false
	}
	if strings.ContainsFunc(s, func(r rune) bool { return r >= utf8.RuneSelf }) {
		return utf8.RuneCountInString(s) <= 12 && !strings.ContainsFunc(s, func(r rune) bool {
			return r < utf8.RuneSelf && !strings.ContainsRune("aeinostxAEINOSTX#~", r)
		})
	}
	for _, l := range extLabels {
		if strings.EqualFold(s, l) {
			return true
		}
	}
	return false
}

// phoneKept reports whether m, a match of the matcher for region at
// [s, e) of value, passes the filter of phoneSpans.
//
// The matcher made m from ParseAndKeepRawInputToNumber(m.RawString(),
// region), which succeeded, and then cleared only the number's country
// code source, raw input, and preferred carrier code (parseAndVerify in
// internal/phonenumbers). So ParseAndKeepRawInput(raw, region) here
// succeeds too, and gives the calling code of m.Number(): a digit run
// reads it from m with no parse. The grouping checks read the country
// code source and the raw input, so they parse raw again.
func phoneKept(m *phonenumbers.PhoneNumberMatch, region, value string, s, e int) bool {
	raw := m.RawString()
	if digitCount(raw) < minPhoneDigits || joined(value, s-1, -1) || joined(value, e, 1) {
		return false
	}
	if strings.HasPrefix(strings.TrimLeft(raw, "("), "+") {
		return true
	}
	if digitCount(raw) == len(raw) {
		// A digit run is a number only as 00, its calling code, and the
		// rest: the matcher read the 00 as the region's international
		// prefix.
		return strings.HasPrefix(raw, "00"+strconv.Itoa(int(m.Number().GetCountryCode())))
	}
	n, err := phonenumbers.ParseAndKeepRawInput(raw, region)
	if err != nil {
		return false
	}
	return phonenumbers.EXACT_GROUPING.Verify(n, raw) ||
		phonenumbers.STRICT_GROUPING.Verify(n, raw) && leadGroupOwn(n, raw)
}

// leadGroupOwn reports whether raw, a number without + that parsed as
// n, writes the first group of its national number (the area code or
// mobile prefix, as libphonenumber formats n) as a digit group of its
// own, with or without the national prefix: (201) 555-0123 and
// 0412 345 678, not 90210-1234 for 902 10 12 34. A number with 00
// writes it as the group after 00 and the calling code.
func leadGroupOwn(n *phonenumbers.PhoneNumber, raw string) bool {
	tel := phonenumbers.Format(n, phonenumbers.RFC3966) // tel:+CC-G1-G2...;ext=X
	if i := strings.IndexByte(tel, ';'); i >= 0 {
		tel = tel[:i]
	}
	want := strings.Split(tel, "-")
	groups := strings.FieldsFunc(raw, func(r rune) bool { return r < '0' || r > '9' })
	cc := strconv.Itoa(int(n.GetCountryCode()))
	if len(groups) > 0 && groups[0] == "00"+cc {
		groups = groups[1:]
	}
	if len(want) < 2 || len(groups) == 0 {
		return false
	}
	ndd := phonenumbers.GetNddPrefixForRegion(phonenumbers.GetRegionCodeForCountryCode(int(n.GetCountryCode())), true)
	return groups[0] == want[1] || ndd != "" && groups[0] == ndd+want[1]
}

// joined reports whether the byte of v at i, next to a match, ties the
// match to a longer run: a letter or a digit, or a dot, hyphen, or
// slash with a digit after it in the direction dir (-1 before the
// match, 1 after it).
func joined(v string, i, dir int) bool {
	if alnumAt(v, i) {
		return true
	}
	if i < 0 || i >= len(v) {
		return false
	}
	switch v[i] {
	case '.', '-', '/':
		return digitAt(v, i+dir)
	}
	return false
}

// phoneCountry returns the calling code of value when it parses as a
// valid number, with + or 00 or as a national number of a region of
// D-05 (the first in their order), else 0.
func phoneCountry(value string) int {
	for _, region := range phoneRegions {
		n, err := phonenumbers.Parse(value, region)
		if err == nil && phonenumbers.IsValidNumber(n) {
			return int(n.GetCountryCode())
		}
	}
	return 0
}

// digitCount returns the number of ASCII digits of v.
func digitCount(v string) int {
	n := 0
	for i := 0; i < len(v); i++ {
		if isDigit(v[i]) {
			n++
		}
	}
	return n
}
