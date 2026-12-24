package sweep

import (
	"regexp"
	"slices"
	"strings"
)

// The image file names that the sweep keeps (Q-018 AC-02): the files on
// disk keep their names, so a changed name is a missing image. Each rule
// needs a known image type at the end of the name. A phone number or an
// email address in the rest of the name is still replaced (D-03).

const (
	// maxName is the most bytes of a file name that the rules read, the
	// limit of the common file systems, and maxPath the most of a value
	// that is an image file name with its folders. A longer one gets what
	// it got before these rules: it is an address, a phone number, or a
	// value under a hint. So their cost grows with the length of a value.
	maxName = 255
	maxPath = 4096

	// imageTypes is the end of an image file name; a plugin adds a second
	// type to the first (made-up.jpg.webp).
	imageTypes = `(?:\.(?i:png|jpe?g|jpe|jfif|gif|webp|avif|svgz?|bmp|ico|tiff?|hei[cf]))+`
	// imageSize is a pixel size as WordPress writes it, with no leading
	// zero, so that the end of 201-555-0123x1024.jpg is none.
	imageSize = `-[1-9][0-9]{0,4}x[1-9][0-9]{0,4}`
	// imageMark is a density mark after its @, 2x or 1.5x, maybe with a
	// number right after it (0.5x2).
	imageMark = `[0-9]+(?:\.[0-9]+)?(?i:x)[0-9]{0,2}`

	// The parts of a date with a time.
	year     = `(?:19|20)[0-9]{2}`
	month    = `(?:0[1-9]|1[0-2])`
	day      = `(?:0[1-9]|[12][0-9]|3[01])`
	dayMonth = `(?:` + day + `[-. ]` + month + `|` + month + `[-. ]` + day + `)`
	hour     = `(?:[01][0-9]|2[0-3])`
	sixty    = `[0-5][0-9]` // a minute or a second
	// clock is a time, 0844, 084412, or 08-44-12, maybe with thousandths.
	// One with separators needs its seconds, because 01-04-18-08-44 is a
	// French phone number.
	clock = `(?:[-. ]?|[-. ]at[-. ])` + hour +
		`(?:` + sixty + `(?:[-. ]?` + sixty + `)?|[-. ]` + sixty + `[-. ]` + sixty + `)(?:[-. ]?[0-9]{3})?`
)

var (
	// reDensity is what the email detector reads as a domain in the name
	// of a high-density image, such as photo@2x-300x300.png: no address.
	// Any text may follow the mark, but with no dot before the image
	// type, so that scnry@2x-studio.it.jpg holds an address.
	reDensity = regexp.MustCompile(`^` + imageMark + `(?:-[A-Za-z0-9-]*)?` + imageTypes + `$`)
	// rePlainDensity is a mark with one image type right after it.
	rePlainDensity = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?x\.(?:png|jpe?g|gif|webp|avif|svg|bmp|ico|tiff?|heic)$`)
	// reSize is a pixel size alone.
	reSize = regexp.MustCompile(`^` + imageSize + `$`)
	// reTypeEnd is an image type that ends a file name in a text.
	reTypeEnd = regexp.MustCompile(imageTypes + `[-._@]*(?:$|[^-._@A-Za-z0-9])`)
	// reImageName is a value that is an image file name as a whole, maybe
	// with folders or a URL before it.
	reImageName = regexp.MustCompile(`^[^\n]*[^\s/]` + imageTypes + `$`)
	// reNamePart is a part of an image file name whose digits are of no
	// number: a pixel size or a density mark.
	reNamePart = regexp.MustCompile(imageSize + `(?:[^0-9A-Za-z]|$)|@` + imageMark)
	// reDateTime is a date with a time in a file name (20180401-084412,
	// 01-04-18-08-44-12), as one of its two groups. One that starts with
	// the day or the month comes after no other number, so that the end of
	// 0033-1-43-63-04-28-2026-2026 is none.
	reDateTime = regexp.MustCompile(`(?:` +
		`(?:^|[^0-9+(])(` + year + `[-. ]?` + month + `[-. ]?` + day + clock + `)|` +
		`(?:^|[^-. 0-9+(])[-. ]*(` + dayMonth + `[-. ](?:` + year + clock + `|` +
		`[0-3][0-9][-. ]` + hour + `[-. ]` + sixty + `[-. ]` + sixty + `))` +
		`)(?:[^0-9]|$)`)
)

// sizeStart returns the offset in value of the pixel size of an image
// file name that sp, a phone number of the matcher, reads as its last
// digits and its extension (02-1024x1024 in made_up_02-1024x1024.jpg),
// and false when it reads none. A number with + or with brackets, as in
// (201) 555-1234x1024.jpg, is a phone number: WordPress writes neither in
// a file name.
func sizeStart(value string, sp span) (int, bool) {
	m := value[sp.start:sp.end]
	i := strings.LastIndexByte(m, '-')
	if i < 0 || strings.ContainsAny(m, "+()[]") || !reSize.MatchString(m[i:]) {
		return 0, false
	}
	return sp.start + i, endsImageName(value[sp.end:])
}

// endsImageName reports whether the file name that goes on at the start
// of rest ends in an image type, within maxName bytes.
func endsImageName(rest string) bool {
	name := rest[:min(len(rest), maxName)]
	whole := len(name) == len(rest)
	if i := strings.IndexAny(name, " \t\r\n/\\?#\"'<>|,;:=&"); i >= 0 {
		name, whole = name[:i], true
	}
	loc := reTypeEnd.FindStringIndex(name)
	return loc != nil && (whole || loc[1] < len(name))
}

// dropSizes returns out without each phone number of out[n:], those of
// the window of value that starts at start, that reads a pixel size
// (sizeStart), and with the numbers that the text before the size holds,
// so that a number in the rest of the name is still found: phoneSpans
// finds those that stand alone, and namePhones those that the match read
// only the end of, as in 201 555 0171-12-1024x768.jpg. They can overlap.
//
// It reads more of value than the key of the window holds, so it runs on
// what the phone cache gives and never on what goes into it. It reads no
// number that starts before base, the start of the part that phoneSpans
// got: an earlier detector took the text there.
func dropSizes(out []span, n, base, start int, value string, cache *phoneCache) []span {
	sized := func(sp span) bool { _, ok := sizeStart(value, sp); return ok }
	if !slices.ContainsFunc(out[n:], sized) {
		return out
	}
	found := slices.Clone(out[n:])
	slices.SortFunc(found, func(a, b span) int { return a.start - b.start })
	out = out[:n]
	for _, sp := range found {
		if size, ok := sizeStart(value, sp); ok {
			out = append(out, phoneSpans(value[start:size], start, value[:size], cache)...)
			s := base + numberStart(value[base:], sp.start-base)
			out = append(out, namePhones(value[s:size], s, cache)...)
		} else {
			out = append(out, sp)
		}
		start = sp.end
	}
	return out
}

// ignoredSize returns the index in f.Path of the name of an image size
// that gives no name hint to value, an image file name, and 0 for none.
func (f Field) ignoredSize(value string) int {
	if f.SizeName == 0 || len(value) > maxPath || !reImageName.MatchString(value) {
		return 0
	}
	return f.SizeName
}

// densityNames returns the start and end offsets, plus base, of the names
// of the high-density images in part. A name with only the mark before its
// type (201-555-0123@2x.png) is left to phoneSpans, as it was before
// Q-018; each other one was an email address, so all of its text was
// replaced.
func densityNames(part string, base int) [][2]int {
	var out [][2]int
	eachAddress(part, true, func(s, e int, domain string) {
		if !rePlainDensity.MatchString(domain) {
			out = append(out, [2]int{base + s, base + e})
		}
	})
	return out
}

// densityPhones returns the phone numbers that namePhones finds in part, a
// part of a value at offset base, in what it holds of names, the sorted
// densityNames of the value: an IP address can split a name.
func densityPhones(names [][2]int, part string, base int, cache *phoneCache) []span {
	var out []span
	first, _ := slices.BinarySearchFunc(names, base+1, func(n [2]int, at int) int { return n[1] - at })
	for _, n := range names[first:] {
		if n[0] >= base+len(part) {
			break
		}
		s := numberStart(part, max(0, n[0]-base)) // an address takes no space and no bracket
		out = append(out, namePhones(part[s:min(len(part), n[1]-base)], base+s, cache)...)
	}
	return out
}

// numberStart returns where a number that goes on at offset i of v can
// start: before the digits and the separators before i, maxName bytes of
// them at most.
func numberStart(v string, i int) int {
	least := max(0, i-maxName)
	for i > least && strings.IndexByte("0123456789 ()[]+-._", v[i-1]) >= 0 {
		i--
	}
	return i
}

const (
	// maxPhoneGroups is the most groups of digits of a phone number that
	// namePhones reads: 00 33 (0)1 23 45 67 89 has 8.
	maxPhoneGroups = 8
	// maxPhoneDigits is the most digits of one: 00 and the 15 of E.164.
	maxPhoneDigits = 17
)

// namePhones returns the phone numbers of name, an image file name at
// offset base of a value, maybe with folders before it. It finds a
// number whatever stands next to it, where phoneSpans finds none that is
// joined to other digits (201-555-0123-1-480x212.jpg), and takes _ as a
// separator. It leaves out the parts that hold no number (reNamePart), and
// a number that lies as a whole in a date with a time or in the slug of an
// order. A number that goes past the date on either side is one, also when
// it takes digits of the date with it (20180401_0844_201-555-0123). It runs
// in the name of a high-density image and under the name of an image size
// that holds a hint word, where all of the name was replaced before Q-018
// (AC-02), and on the text right before a pixel size that the phone
// matcher read as the end of a number (dropSizes).
//
// It tries each run of groups of digits as a number of its own, the
// longest first, and joins the numbers that overlap: which one is real
// cannot be told, so the digits of both are replaced.
func namePhones(name string, base int, cache *phoneCache) []span {
	text := []byte(name)
	for i, c := range text {
		switch c {
		case '_':
			text[i] = '-'
		case '/':
			text[i] = 0 // no number goes on over a 0 byte
		}
	}
	for _, loc := range reNamePart.FindAllStringIndex(name, -1) {
		clear(text[loc[0]:loc[1]])
	}
	read := string(text)
	var dates [][2]int // in order, with no overlap
	for _, loc := range reDateTime.FindAllStringSubmatchIndex(read, -1) {
		if loc[2] < 0 {
			loc = loc[2:] // the second group
		}
		dates = append(dates, [2]int{loc[2], loc[3]})
	}
	groups := reDigits.FindAllStringIndex(read, -1)
	var out []span
	end := 0 // of the last number of out
	for i, g := range groups {
		for len(dates) > 0 && dates[0][1] <= g[0] {
			dates = dates[1:]
		}
		dateEnd := 0 // of the date that holds g, 0 for none
		if len(dates) > 0 && dates[0][0] <= g[0] {
			dateEnd = dates[0][1]
		}
		lead := g[0] // the matcher takes two of + ( [ before a number
		for lead > max(0, g[0]-2) && strings.IndexByte("+([", read[lead-1]) >= 0 {
			lead--
		}
		last, digits := i, g[1]-g[0]
		for j := i + 1; j < min(len(groups), i+maxPhoneGroups); j++ {
			n := groups[j][1] - groups[j][0]
			if digits+n > maxPhoneDigits || !phoneGap(read[groups[j-1][1]:groups[j][0]]) {
				break
			}
			last, digits = j, digits+n
		}
		for j := last; j >= i && groups[j][1] > max(end, dateEnd) && digits >= minPhoneDigits; j-- {
			digits -= groups[j][1] - groups[j][0]
			s, ok := wholePhone(read[:groups[j][1]], lead, g[0], cache)
			if !ok || inOrderSlug(name, s) {
				continue
			}
			if len(out) > 0 && s.start < end {
				out[len(out)-1].end = base + s.end
			} else {
				out = append(out, span{start: base + s.start, end: base + s.end, kind: s.kind, country: s.country})
			}
			end = s.end
			break
		}
	}
	return out
}

// wholePhone returns the phone number of v that ends at its end and whose
// first digit is at first, with the + and brackets from lead on that belong
// to it: in +0412-345-678, the + does not.
func wholePhone(v string, lead, first int, cache *phoneCache) (span, bool) {
	for ; lead <= first; lead++ {
		number := v[lead:]
		sp := phoneSpans(number, 0, number, cache)
		if len(sp) == 1 && lead+sp[0].start <= first && sp[0].end == len(number) {
			return span{start: lead + sp[0].start, end: len(v), kind: kindPhone, country: sp[0].country}, true
		}
	}
	return span{}, false
}

// reDigits is a group of digits.
var reDigits = regexp.MustCompile(`[0-9]+`)
