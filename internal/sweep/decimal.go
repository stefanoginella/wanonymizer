package sweep

import "strings"

// decimalSpans reports whether v as a whole is a plain decimal number
// (0.703279, -122.4194155), or a list of them with a comma, or a comma
// and one space, between two (43.3625659,13.3453276): amounts, rates,
// and map points, which the phone matcher reads as phone numbers (Q-018
// D-01, D-02). It returns the phone numbers of such a v: only a number
// from 200 to 999 with 7 decimals and no minus sign (333.1234567) can be
// one, the form with one point of Italian and US numbers (D-01).
func (s *Sweeper) decimalSpans(v string) (out []span, plain bool) {
	var phones [][2]int
	for at := 0; ; {
		n := decimalLen(v[at:])
		if n == 0 {
			return nil, false
		}
		end := at + n
		if n == len("333.1234567") && v[at] >= '2' && v[at+3] == '.' {
			phones = append(phones, [2]int{at, end})
		}
		if end == len(v) {
			break
		}
		if v[end] != ',' {
			return nil, false
		}
		at = end + 1
		if strings.HasPrefix(v[at:], " ") {
			at++
		}
	}
	for _, p := range phones {
		out = append(out, phoneSpans(v[p[0]:p[1]], p[0], v, s.phones)...)
	}
	return out, true
}

// decimalLen returns the length of the plain decimal number that v
// starts with, 0 for none: a minus sign or none, digits with no leading
// zero but a lone 0, a point, and one digit or more.
func decimalLen(v string) int {
	digits := func(i int) int {
		for i < len(v) && isDigit(v[i]) {
			i++
		}
		return i
	}
	first := 0
	if strings.HasPrefix(v, "-") {
		first = 1
	}
	point := digits(first)
	if point == first || point == len(v) || v[point] != '.' || v[first] == '0' && point > first+1 {
		return 0
	}
	end := digits(point + 1)
	if end == point+1 {
		return 0
	}
	return end
}
