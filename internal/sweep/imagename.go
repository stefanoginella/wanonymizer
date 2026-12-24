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
	// imageTypes is the end of an image file name; a plugin adds a second
	// type to the first (made-up.jpg.webp).
	imageTypes = `(?:\.(?i:png|jpe?g|gif|webp|avif|svg|bmp|ico|tiff?|heic))+`
	// imageSize is a pixel size as WordPress writes it, with no leading
	// zero, so that the end of 201-555-0123x1024.jpg is none.
	imageSize = `-[1-9][0-9]{0,4}x[1-9][0-9]{0,4}`
	// imageMark is a density mark after its @, 2x or 1.5x, maybe with a
	// number right after it (0.5x2).
	imageMark = `[0-9]+(?:\.[0-9]+)?(?i:x)[0-9]{0,2}`
	// imageEdit is what WordPress adds for a scaled, a turned, or an
	// edited image, the last with the time and 3 random digits.
	imageEdit = `-(?:scaled|rotated|e[0-9]{13})`
	// imageSuffix is any one part that WordPress adds, a number for a name
	// that is taken included.
	imageSuffix = `(?:` + imageSize + `|` + imageEdit + `|-[0-9]{1,3})`
)

var (
	// reRetina is what the email detector reads as a domain in the name of
	// a high-density image, such as photo@2x-300x300.png: no address. Only
	// an image type counts, so that an address at 10x.vc stays an address.
	reRetina = regexp.MustCompile(`^` + imageMark + imageSuffix + `*` + imageTypes + `$`)
	// reSizeEnd is the end of an image file name from a pixel size on: one
	// that ends in a pixel size, or that holds a density mark after it.
	reSizeEnd = regexp.MustCompile(`^` + imageSize + `(?:` + imageSuffix + `*` + imageSize + `)?` +
		`(?:` + imageSuffix + `*@` + imageMark + imageSuffix + `*)?` + imageTypes + `\b`)
	// reImageName is a value that is an image file name as a whole, maybe
	// with folders or a URL before it.
	reImageName = regexp.MustCompile(`^\S*[^\s/]` + imageTypes + `$`)
	// reNameEnd is the end of the name of such a value without its number:
	// the parts that WordPress adds, but the number, and the image type.
	reNameEnd = regexp.MustCompile(`(?:` + imageSize + `|` + imageEdit + `|@` + imageMark + `)*(?:` + imageTypes + `)?$`)
	// reNameNumber is the number that WordPress adds to a taken name.
	reNameNumber = regexp.MustCompile(`-[0-9]{1,3}$`)
)

// sizeStart returns the offset in value of the pixel size of an image
// file name that sp, a phone number of the matcher, reads as its last
// digits and its extension (02-1024x1024 in made_up_02-1024x1024.jpg),
// and false when it reads none. A number with + or with brackets, as in
// (201) 555-1234x1024.jpg, is a phone number: WordPress writes neither in
// a file name.
func sizeStart(value string, sp span) (int, bool) {
	m := value[sp.start:sp.end]
	if strings.IndexByte(m, 'x') < 0 || strings.ContainsAny(m, "+)") {
		return 0, false
	}
	i := strings.LastIndexByte(m, '-')
	if i < 0 || !reSizeEnd.MatchString(value[sp.start+i:]) {
		return 0, false
	}
	return sp.start + i, true
}

// dropSize returns out without the phone number of out[n:], those of the
// window of value that starts at start, that reads a pixel size
// (sizeStart), and with the numbers that the text before the size holds,
// so that a number in the rest of the name is still found. A size ends
// its cluster of digits, as an image type or an @ follows it, so a window
// has one such number at most, its last.
//
// It reads more of value than the key of the window holds, so it runs on
// what the phone cache gives and never on what goes into it.
func dropSize(out []span, n, start int, value string, cache *phoneCache) []span {
	for i := n; i < len(out); i++ {
		sp := out[i]
		size, ok := sizeStart(value, sp)
		if !ok {
			continue
		}
		out = slices.Delete(out, i, i+1)
		for _, o := range out[n:] {
			if o.end <= sp.start {
				start = max(start, o.end)
			}
		}
		return append(out, phoneSpans(value[start:size], start, value[:size], cache)...)
	}
	return out
}

// sizeName returns the index in f.Path of the name of an image size that
// gives no name hint to value, an image file name, and -1 for none.
func (f Field) sizeName(value string) int {
	if f.Size <= 0 || !reImageName.MatchString(value) {
		return -1
	}
	return f.Size
}

// namePhones returns the phone numbers of value, a value of reImageName,
// that its file name holds without the parts that WordPress adds at its
// end: the number of 201-555-0123-480x212.jpg, which phoneSpans reads as
// a part of a longer run. It finds them only where the hint of a size
// name replaced them before that name gave no hint (Q-018 AC-02).
func (s *Sweeper) namePhones(value string) []span {
	base := strings.LastIndexByte(value, '/') + 1
	name := value[base:]
	for {
		name = name[:reNameEnd.FindStringIndex(name)[0]]
		if out := phoneSpans(name, 0, name, s.phones); len(out) > 0 {
			for i := range out {
				out[i].start += base
				out[i].end += base
			}
			return out
		}
		loc := reNameNumber.FindStringIndex(name)
		if loc == nil {
			return nil
		}
		name = name[:loc[0]]
	}
}
