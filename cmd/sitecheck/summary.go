package main

import (
	"fmt"
	"io"
	"strings"
)

// An answer tells if an export holds a value. The zero value means that
// nobody looked, so a gap in this program never counts as a zero.
type answer int

const (
	notMeasured answer = iota
	gone
	stays
)

// A summary is all that a run knows about a changed export.
type summary struct {
	export             string // the file name of the changed export
	onlyPlanted        bool   // the exit code follows only the first count
	values             []entry
	unchanged, changed []answer // by value
	gaps               []string // what is not measured, and why
}

// write prints the four numbers and the details, and returns the exit code.
func (s *summary) write(to io.Writer) (int, error) {
	all := func(entry) bool { return true }
	marked := func(v entry) bool { return v.Open != nil }
	unmarked := func(v entry) bool { return v.Open == nil }

	found, foundKnown := s.count(s.unchanged, all)
	stay, stayKnown := s.count(s.changed, unmarked)
	open, openKnown := s.count(s.changed, marked)
	lines := []string{
		s.export,
		"planted values found in the unchanged export: " +
			number(fmt.Sprintf("%d of %d", found, len(s.values)), foundKnown),
		"planted values that stay: " + number(fmt.Sprint(stay), stayKnown),
		"open values that stay: " + number(fmt.Sprint(open), openKnown),
		"failed checks: " + number("", false),
	}
	for i, v := range s.values {
		if s.changed[i] == stays && v.Open == nil {
			lines = append(lines, "stays: "+v.label())
		}
	}
	for i, v := range s.values {
		if s.changed[i] == stays && v.Open != nil {
			lines = append(lines, "open: "+v.label()+", until "+*v.Open)
		}
	}
	for i, v := range s.values {
		if s.changed[i] == gone && v.Open != nil {
			lines = append(lines, "open mark can be removed: "+v.Name)
		}
	}
	for _, gap := range s.gaps {
		lines = append(lines, "not measured: "+gap)
	}
	if _, err := io.WriteString(to, strings.Join(lines, "\n")+"\n"); err != nil {
		return 2, err
	}

	switch {
	case !foundKnown || !stayKnown || !openKnown || !s.onlyPlanted:
		return 2, nil
	case stay > 0:
		return 1, nil
	}
	return 0, nil
}

// count returns how many of these values an export holds, and if that is
// known for each of them.
func (s *summary) count(answers []answer, of func(entry) bool) (int, bool) {
	n, known := 0, true
	for i, v := range s.values {
		if !of(v) {
			continue
		}
		if answers[i] == stays {
			n++
		}
		known = known && answers[i] != notMeasured
	}
	return n, known
}

func number(text string, known bool) string {
	if !known {
		return "not measured"
	}
	return text
}
