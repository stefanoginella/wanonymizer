package sweep

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/nyaruka/phonenumbers/v2"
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
// libphonenumber's matcher runs at VALID once per region of D-05. Its
// matches then pass a filter, because a valid national number of one
// region is often an ID, a timestamp, or a ZIP+4 code (1716000000 is a
// valid Indian number, 90210-1234 a valid Spanish one):
//   - the number holds 7 digits or more;
//   - it does not sit inside a longer run of letters or digits, also
//     not one joined by a dot, hyphen, or slash (2026-0123-4567);
//   - a number without + holds a separator: a bare digit run is an ID
//     as likely as a phone (a phone written as digits only is found by
//     its name, D-04);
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
func phoneSpans(part string, base int, value string) []span {
	if n := digitCount(part); n < minPhoneDigits || n == len(part) {
		// Too few digits, or digits only: phoneKept keeps no number
		// without + and a separator.
		return nil
	}
	type found struct {
		span
		region int
	}
	var all []found
	for r, region := range phoneRegions {
		for m := range phonenumbers.FindNumbersWithLeniency(part, region, phonenumbers.VALID, math.MaxInt) {
			s, e := base+m.Start(), base+m.End()
			if !phoneKept(m.RawString(), region, value, s, e) {
				continue
			}
			cc := int(m.Number().GetCountryCode())
			all = append(all, found{span{start: s, end: e, kind: kindPhone, country: cc}, r})
		}
	}
	slices.SortFunc(all, func(a, b found) int {
		if d := (b.end - b.start) - (a.end - a.start); d != 0 {
			return d
		}
		if a.start != b.start {
			return a.start - b.start
		}
		return a.region - b.region
	})
	var out []span
	for _, f := range all {
		if !slices.ContainsFunc(out, func(sp span) bool { return f.start < sp.end && sp.start < f.end }) {
			out = append(out, f.span)
		}
	}
	slices.SortFunc(out, func(a, b span) int { return a.start - b.start })
	return out
}

// phoneKept reports whether raw, a match of the matcher for region at
// [s, e) of value, passes the filter of phoneSpans.
func phoneKept(raw, region, value string, s, e int) bool {
	if digitCount(raw) < minPhoneDigits || joined(value, s-1, -1) || joined(value, e, 1) {
		return false
	}
	if strings.HasPrefix(strings.TrimLeft(raw, "("), "+") {
		return true
	}
	if digitCount(raw) == len(raw) {
		return false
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
