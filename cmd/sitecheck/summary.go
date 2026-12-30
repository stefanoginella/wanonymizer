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
	stopped            bool   // nothing is known about the changed export
	values             []entry
	unchanged, changed []answer // by value
	places             []spot   // by value: the place that the output names
	gaps               []string // which count is not measured, and why
	checks             map[string]outcome
}

// The names of the counts in the output.
const (
	foundCount = "planted values found in the unchanged export"
	stayCount  = "planted values that stay"
	openCount  = "open values that stay"
)

// write prints the four numbers and the details, and returns the exit code.
func (s *summary) write(to io.Writer) (int, error) {
	all := func(entry) bool { return true }
	marked := func(v entry) bool { return v.Open != nil }
	unmarked := func(v entry) bool { return v.Open == nil }

	found, foundKnown := s.count(s.unchanged, all)
	stay, stayKnown := s.count(s.changed, unmarked)
	open, openKnown := s.count(s.changed, marked)
	// Only a complete unchanged export gives the next two numbers a meaning,
	// also when no value is of this kind.
	if s.stopped || !foundKnown {
		stayKnown, openKnown = false, false
	}
	checks, checksFailed, checksNotRun := s.checkResults()
	lines := []string{
		s.export,
		foundCount + ": " + number(fmt.Sprintf("%d of %d", found, len(s.values)), foundKnown),
		stayCount + ": " + number(fmt.Sprint(stay), stayKnown),
		openCount + ": " + number(fmt.Sprint(open), openKnown),
		"failed checks: " + checks,
	}
	for i, v := range s.values {
		if s.changed[i] == stays && v.Open == nil {
			lines = append(lines, "stays: "+label(v.Name, s.places[i]))
		}
	}
	for i, v := range s.values {
		if s.changed[i] == stays && v.Open != nil {
			lines = append(lines, "open: "+label(v.Name, s.places[i])+", until "+*v.Open)
		}
	}
	for i, v := range s.values {
		if s.changed[i] == gone && v.Open != nil {
			lines = append(lines, "open mark can be removed: "+v.Name)
		}
	}
	lines = append(lines, s.checkLines("failed", failed)...)
	for _, gap := range s.gaps {
		lines = append(lines, "not measured: "+gap)
	}
	lines = append(lines, s.checkLines("not measured", notRun)...)
	if _, err := io.WriteString(to, strings.Join(lines, "\n")+"\n"); err != nil {
		return 2, err
	}

	switch {
	case !foundKnown || !stayKnown || !openKnown || checksNotRun > 0 && !s.onlyPlanted:
		return 2, nil
	case stay > 0 || checksFailed > 0:
		return 1, nil
	}
	return 0, nil
}

// checkResults returns the number of the failed checks as it is printed,
// how many checks failed, and how many have no complete result.
func (s *summary) checkResults() (text string, failures, gaps int) {
	for _, name := range checkNames {
		result := s.checks[name]
		if result.state == failed {
			failures++
		}
		if result.state == notRun || result.gap != "" {
			gaps++
		}
	}
	text = number(fmt.Sprint(failures), failures > 0 || gaps == 0)
	if failures > 0 && gaps > 0 {
		text += fmt.Sprintf(", not measured: %d", gaps)
	}
	return text, failures, gaps
}

// checkLines returns the details of all checks in this state. When no check
// ran for the same reason, one line says so.
func (s *summary) checkLines(kind string, in state) []string {
	var lines []string
	reasons := map[string]int{}
	for _, name := range checkNames {
		result := s.checks[name]
		if in == notRun && result.gap != "" {
			lines = append(lines, kind+": "+name+": "+result.gap)
		}
		if result.state != in {
			continue
		}
		for _, reason := range result.reasons {
			lines = append(lines, kind+": "+name+": "+reason)
			reasons[reason]++
		}
	}
	for reason, checks := range reasons {
		if checks == len(checkNames) {
			return []string{kind + ": failed checks: " + reason}
		}
	}
	return lines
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
