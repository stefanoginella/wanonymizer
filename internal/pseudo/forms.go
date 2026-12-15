package pseudo

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// The replacements of the forms packs (M-008): a file upload's new file
// name (D-04), and the postcode of a form address with no country
// (D-13).

// The rule kinds of the forms packs, in the HMAC input kind || 0x00 ||
// original.
const (
	kindFile         = "file-url"        // a file name
	kindPostcodeBare = "postcode-digits" // a postcode with no country
	fileStem         = 16                // the characters of a new file name before its extension
	maxFileExt       = 16                // the longest extension that a new file name keeps
	fileQuery        = "?#"              // the bytes that end a URL's path
	fileFolder       = "/\\"             // the bytes that end a folder
)

// FileURL returns the file-url rule's value of orig, a file upload's URL,
// path, or file name (D-04): its scheme, host, and folders (all up to
// its last / or \) and the extension of its file name kept, and the
// file name before the extension a new one of lowercase letters and
// digits, from the HMAC of the run key and the original file name with
// its extension, so that one file name gets one new name in the run,
// wherever it sits (a URL, a path, a name alone). A query or fragment
// after the file name is dropped, as it can hold the name again. An
// extension is kept when it is a . and 1 to 16 ASCII letters and digits;
// another is dropped with the name, as it can hold words. The new name
// is cut so that the value fits limit characters (zero is no limit),
// never to nothing, and is never the original name in any case. An
// empty original, and one with no file name (a folder), stay as they
// are. A value of several lines, the files of a multiple upload joined
// by line ends (WPForms), gets each line's file a new name. The error
// comes when the folders and the extension leave no room.
func (g *Generator) FileURL(orig string, limit int) (string, error) {
	if !strings.Contains(orig, "\n") {
		return g.fileURL(orig, limit)
	}
	lines := strings.Split(orig, "\n")
	for i, l := range lines {
		cr := strings.HasSuffix(l, "\r")
		v, err := g.fileURL(strings.TrimSuffix(l, "\r"), 0)
		if err != nil {
			return "", err
		}
		if cr {
			v += "\r"
		}
		lines[i] = v
	}
	v := strings.Join(lines, "\n")
	if limit > 0 && utf8.RuneCountInString(v) > limit {
		return "", tooShort("a file-url column", limit)
	}
	return v, nil
}

// fileURL returns the file-url rule's value of one file's URL, path, or
// name (FileURL).
func (g *Generator) fileURL(orig string, limit int) (string, error) {
	path := orig
	if i := strings.IndexAny(path, fileQuery); i >= 0 {
		path = path[:i]
	}
	cut := strings.LastIndexAny(path, fileFolder) + 1
	dir, name := path[:cut], path[cut:]
	if name == "" {
		return orig, nil
	}
	stem, ext := name, ""
	if dot := strings.LastIndexByte(name, '.'); dot > 0 && fileExt(name[dot+1:]) {
		stem, ext = name[:dot], name[dot:]
	}
	room := fileStem
	if limit > 0 {
		room = min(room, limit-utf8.RuneCountInString(dir)-len(ext))
	}
	if room < 1 {
		return "", tooShort("a file-url column", limit)
	}
	for n := 0; n <= maxDraws; n++ {
		key := name
		if n > 0 {
			key += "\x00" + strconv.Itoa(n)
		}
		s := g.sum(kindFile, key)
		v := tagEncoding.EncodeToString(s[:])[:room]
		if !strings.EqualFold(v, stem) {
			return dir + v + ext, nil
		}
	}
	return "", tooShort("a file-url column", limit)
}

// fileExt reports whether s, an extension without its dot, is 1 to
// maxFileExt ASCII letters and digits.
func fileExt(s string) bool {
	if s == "" || len(s) > maxFileExt {
		return false
	}
	for i := 0; i < len(s); i++ {
		letter := 'a' <= s[i]|0x20 && s[i]|0x20 <= 'z'
		digit := '0' <= s[i] && s[i] <= '9'
		if !letter && !digit {
			return false
		}
	}
	return true
}

// PostcodeDigits returns the postcode of a form address with no country
// (D-13): each decimal digit of any script drawn again in its own
// script, and every letter and other character kept in place, so that
// the postcode keeps its shape and bytes. The draw comes from the HMAC
// of the run key and the postcode, so one postcode gets one value in the
// run, and it differs from the original; a postcode with no digit stays
// as it is, and so does an empty one.
func (g *Generator) PostcodeDigits(orig string) string {
	var digits []int // the byte index of each digit
	for i, r := range orig {
		if _, _, ok := digitZero(r); ok {
			digits = append(digits, i)
		}
	}
	if len(digits) == 0 {
		return orig
	}
	w := wordStream{seed: g.sum(kindPostcodeBare, orig)}
	b := []byte(orig)
	for range maxDraws {
		for _, at := range digits {
			r, _ := utf8.DecodeRuneInString(orig[at:])
			zero, _, _ := digitZero(r)
			utf8.EncodeRune(b[at:], zero+rune(w.digit()-'0'))
		}
		if string(b) != orig {
			return string(b)
		}
	}
	// Not reached but for a digit drawn as itself 64 times in a row: the
	// last digit moves on by one.
	at := digits[len(digits)-1]
	r, _ := utf8.DecodeRuneInString(orig[at:])
	zero, v, _ := digitZero(r)
	utf8.EncodeRune(b[at:], zero+rune((v+1)%10))
	return string(b)
}
