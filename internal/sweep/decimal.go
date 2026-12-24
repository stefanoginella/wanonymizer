package sweep

import "strings"

// plainDecimals reports whether v as a whole is a plain decimal number
// (0.703279, -122.4194155), or a list of them with a comma, or a comma
// and one space, between two (43.3625659,13.3453276): amounts, rates,
// and map points, which the phone matcher reads as phone numbers (Q-018
// D-01, D-02).
func plainDecimals(v string) bool {
	for {
		n := decimalLen(v)
		if n == 0 {
			return false
		}
		if n == len(v) {
			return true
		}
		if v[n] != ',' {
			return false
		}
		v = strings.TrimPrefix(v[n+1:], " ")
	}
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

// decimalSpans returns the phone numbers of v, a value of plainDecimals:
// only a number from 200 to 999 with 7 decimals and no minus sign
// (333.1234567) can be one, the form with one point of Italian and US
// numbers (Q-018 D-01).
func (s *Sweeper) decimalSpans(v string) []span {
	var out []span
	for at := 0; at < len(v); {
		if v[at] == ',' || v[at] == ' ' {
			at++
			continue
		}
		end := at + decimalLen(v[at:])
		if end-at == len("333.1234567") && v[at] >= '2' && v[at+3] == '.' {
			out = append(out, phoneSpans(v[at:end], at, v, s.phones)...)
		}
		at = end
	}
	return out
}
