package testutil

import (
	"math/rand/v2"
	"strconv"
	"strings"
)

// PhoneLike returns n strings that the phone matcher reads closely,
// drawn from seed: digit runs with separators in the national formats
// of the regions of M-004 D-05, numbers with + or 00, extensions,
// dates, time stamps, ZIP+4 codes, IDs, and letters outside ASCII next
// to digits (M-009 test design, AC-01), alone or inside a short text.
// One seed gives the same strings in one build; a test that pins
// results stores the strings with them.
func PhoneLike(seed uint64, n int) []string {
	r := rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15)) //nolint:gosec // G404: test strings drawn from a seed, no secret
	out := make([]string, 0, n)
	for range n {
		v := phoneLikeKinds[r.IntN(len(phoneLikeKinds))](r)
		switch r.IntN(4) {
		case 0: // alone
		case 1:
			v = phoneLikeWords[r.IntN(len(phoneLikeWords))] + " " + v
		case 2:
			v = v + " " + phoneLikeWords[r.IntN(len(phoneLikeWords))]
		default:
			v = phoneLikeWords[r.IntN(len(phoneLikeWords))] + " " + v + ", " +
				phoneLikeKinds[r.IntN(len(phoneLikeKinds))](r)
		}
		out = append(out, v)
	}
	return out
}

// phoneLikeWords are the texts around a phone-like string.
var phoneLikeWords = []string{
	"Call me on", "tel:", "Tel.", "Phone", "fax", "order", "id", "Ref.", "please ring", "Bestellung Nr.",
	"Téléphone :", "telefono", "móvil", "WhatsApp", "or", "at", "since", "ZIP", "post code", "SKU",
}

// phoneLikeKinds each draw one phone-like string.
var phoneLikeKinds = []func(r *rand.Rand) string{
	nationalNumber, nationalNumber, nationalNumber,
	internationalNumber, internationalNumber, internationalNumber,
	withExtension, withExtension,
	digitGroups, digitGroups,
	dateLike, timeStampLike, zipPlusFour, bareDigits,
	nonASCIINextToDigits, nonASCIINextToDigits,
}

// digits returns k random ASCII digits.
func digits(r *rand.Rand, k int) string {
	var b strings.Builder
	for range k {
		b.WriteByte("0123456789"[r.IntN(10)])
	}
	return b.String()
}

// nationalShapes are national number shapes of the regions of D-05: d
// is a random digit, every other byte is kept.
var nationalShapes = []string{
	"(ddd) ddd-dddd", "ddd-ddd-dddd", "ddd.ddd.dddd", "(201) 555-01dd", "1-800-ddd-dddd", // US, CA
	"020 dddd dddd", "0161 ddd dddd", "07ddd dddddd", "(020) dddd dddd", // GB
	"01 ddd dddd", "087 ddd dddd", // IE
	"030 dddddddd", "089 dddd-dddd", "0151 dddddddd", "(0)89 dddddddd", // DE
	"01 dd dd dd dd", "06.dd.dd.dd.dd", "0d dd dd dd dd", // FR
	"06 dddd dddd", "3dd ddd dddd", "02-dddd dddd", // IT
	"9dd ddd ddd", "6dd dd dd dd", // ES
	"020 ddd dddd", "06-dddddddd", // NL
	"02 ddd dd dd", "04dd dd dd dd", // BE
	"044 ddd dd dd", "07d ddd dd dd", // CH
	"01 ddd dddd", "0664 dddddd", // AT
	"(02) dddd dddd", "04dd ddd ddd", // AU
	"(11) 9dddd-dddd", "(21) dddd-dddd", // BR
	"0dddd dddddd", "9dddd ddddd", "+91 9dddd ddddd", // IN
}

// fill returns shape with each d replaced by a random digit.
func fill(r *rand.Rand, shape string) string {
	var b strings.Builder
	for i := 0; i < len(shape); i++ {
		if shape[i] == 'd' {
			b.WriteByte("0123456789"[r.IntN(10)])
		} else {
			b.WriteByte(shape[i])
		}
	}
	return b.String()
}

func nationalNumber(r *rand.Rand) string {
	return fill(r, nationalShapes[r.IntN(len(nationalShapes))])
}

// callingCodes are the calling codes of the regions of D-05 and a few
// others.
var callingCodes = []string{"1", "44", "353", "49", "33", "39", "34", "31", "32", "41", "43", "61", "55", "91", "7", "81", "86", "972", "420"}

func internationalNumber(r *rand.Rand) string {
	cc := callingCodes[r.IntN(len(callingCodes))]
	lead := "+"
	switch r.IntN(5) {
	case 0:
		lead = "00"
	case 1:
		lead = "(+"
		cc += ")"
	}
	rest := []string{
		digits(r, 2) + " " + digits(r, 4) + " " + digits(r, 4),
		digits(r, 3) + " " + digits(r, 3) + " " + digits(r, 4),
		"(0)" + digits(r, 2) + " " + digits(r, 4) + " " + digits(r, 4),
		digits(r, 3) + "-" + digits(r, 3) + "-" + digits(r, 4),
		digits(r, 9+r.IntN(3)),
		digits(r, 1) + " " + digits(r, 2) + " " + digits(r, 2) + " " + digits(r, 2) + " " + digits(r, 2),
	}[r.IntN(6)]
	sep := " "
	if r.IntN(4) == 0 {
		sep = ""
	}
	return lead + cc + sep + rest
}

// extensions are the extension forms that the matcher reads, with a %
// for the extension's digits.
var extensions = []string{
	" ext. %", " ext %", " x%", " X %", " #%", ";ext=%", " extension %", " anexo %", " extn: %",
	" доб. %", " ｅｘｔ %", ", ext. %#", " - ext %", " int %", " ~%",
}

func withExtension(r *rand.Rand) string {
	var base string
	if r.IntN(2) == 0 {
		base = nationalNumber(r)
	} else {
		base = internationalNumber(r)
	}
	ext := extensions[r.IntN(len(extensions))]
	return base + strings.Replace(ext, "%", digits(r, 1+r.IntN(5)), 1)
}

func digitGroups(r *rand.Rand) string {
	seps := []string{" ", "-", ".", "/", "  ", " - ", "–", "~"}
	groups := 2 + r.IntN(4)
	var b strings.Builder
	if r.IntN(5) == 0 {
		b.WriteString("(")
		b.WriteString(digits(r, 2+r.IntN(3)))
		b.WriteString(") ")
	}
	for i := range groups {
		if i > 0 {
			b.WriteString(seps[r.IntN(len(seps))])
		}
		b.WriteString(digits(r, 2+r.IntN(4)))
	}
	return b.String()
}

func dateLike(r *rand.Rand) string {
	y := strconv.Itoa(1990 + r.IntN(50))
	m := pad2(1 + r.IntN(12))
	d := pad2(1 + r.IntN(28))
	return []string{
		y + "-" + m + "-" + d, d + "/" + m + "/" + y, m + "/" + d + "/" + y[2:], y + "/" + m + "/" + d,
		d + "." + m + "." + y, y + m + d, d + "-" + m + "-" + y,
	}[r.IntN(7)]
}

func timeStampLike(r *rand.Rand) string {
	date := strconv.Itoa(1990+r.IntN(50)) + "-" + pad2(1+r.IntN(12)) + "-" + pad2(1+r.IntN(28))
	clock := pad2(r.IntN(24)) + ":" + pad2(r.IntN(60))
	return []string{
		date + " " + clock, date + " " + clock + ":" + pad2(r.IntN(60)), date + "T" + clock + ":00Z",
		date + " " + clock + ":00.123456", "1" + digits(r, 9), "17" + digits(r, 11),
		strings.ReplaceAll(date, "-", "") + strings.ReplaceAll(clock, ":", "") + "00",
	}[r.IntN(7)]
}

func zipPlusFour(r *rand.Rand) string {
	return digits(r, 5) + "-" + digits(r, 4)
}

func bareDigits(r *rand.Rand) string {
	if r.IntN(3) == 0 {
		return "00" + digits(r, 9+r.IntN(5))
	}
	return digits(r, 7+r.IntN(9))
}

// nonASCIINear are texts outside ASCII that sit next to digits: letters,
// fullwidth punctuation, and digits of other scripts.
var nonASCIINear = []string{
	"ñ", "é", "ü", "Ж", "Телефон", "電話", "日本", "：", "（", "）", "＋", "－", " ", " ", "·", "№",
	"٠١٢٣٤٥٦٧٨٩", "０３１２", "३४५६",
}

func nonASCIINextToDigits(r *rand.Rand) string {
	a := nonASCIINear[r.IntN(len(nonASCIINear))]
	b := nonASCIINear[r.IntN(len(nonASCIINear))]
	var num string
	switch r.IntN(3) {
	case 0:
		num = nationalNumber(r)
	case 1:
		num = internationalNumber(r)
	default:
		num = digitGroups(r)
	}
	switch r.IntN(3) {
	case 0:
		return a + num
	case 1:
		return num + b
	default:
		return a + num + b
	}
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
