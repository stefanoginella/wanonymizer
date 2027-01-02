package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// checkNames are the checks of the second count, in the order of the output.
var checkNames = []string{
	"import", "structure", "duplicate users", "start", "pages",
	"links and images", "login", "admin pages", "rest api", "writing",
	"readable values", "blocks", "php log", "harmless values",
	"expected changes",
}

// A state tells how a check ended. The zero value means that it did not
// run, so a check that this program forgets never counts as passed.
type state int

const (
	notRun state = iota
	passed
	failed
)

// An outcome is the state of a check, and why it failed or did not run.
type outcome struct {
	state   state
	reasons []string
	gap     string // what a failed check could not look at, or nothing
}

// failedIf returns a failed check when there is a reason, else a passed one.
func failedIf(reasons []string) outcome {
	if len(reasons) > 0 {
		return outcome{state: failed, reasons: reasons}
	}
	return outcome{state: passed}
}

func without(reasons ...string) outcome {
	return outcome{state: notRun, reasons: reasons}
}

// counted returns the reasons, sorted, each with its number.
func counted(reasons map[string]int) []string {
	var all []string
	for _, reason := range slices.Sorted(maps.Keys(reasons)) {
		if n := reasons[reason]; n > 1 {
			reason += fmt.Sprintf(" (%d times)", n)
		}
		all = append(all, reason)
	}
	return all
}

// skipChecks gives a reason to each check that has no outcome yet.
func (s *summary) skipChecks(reason string) {
	for _, name := range checkNames {
		if _, ok := s.checks[name]; !ok {
			s.checks[name] = without(reason)
		}
	}
}

// checkImport also finds an export that is cut after a complete statement:
// all five tools end with a line that holds no data of the site.
func checkImport(unchanged, changed imported) outcome {
	reasons := changed.cut
	switch {
	case changed.broken != "":
		reasons = append(reasons, changed.broken)
	case changed.lastLine != unchanged.lastLine:
		reasons = append(reasons, "the last line is not that of the unchanged export, so the end can be missing")
	}
	return failedIf(reasons)
}

func checkStructure(unchanged, changed structure) outcome {
	var reasons []string
	for _, table := range namesOf(unchanged, changed) {
		old, now := unchanged[table], changed[table]
		switch {
		case now == nil:
			reasons = append(reasons, "the table "+table+" is missing")
		case old == nil:
			reasons = append(reasons, "the table "+table+" is not in the unchanged export")
		default:
			if parts := differences(old, now); len(parts) > 0 {
				reasons = append(reasons, table+": "+strings.Join(parts, ", "))
			}
		}
	}
	return failedIf(reasons)
}

// differences compares the parts of a table.
func differences(old, now map[string]string) []string {
	var all []string
	for _, part := range namesOf(old, now) {
		_, inOld := old[part]
		_, inNow := now[part]
		switch {
		case !inNow:
			all = append(all, "the "+part+" is missing")
		case !inOld:
			all = append(all, "the "+part+" is new")
		case old[part] != now[part] && part != columnOrder:
			all = append(all, "the "+part+" is different")
		}
	}
	// A missing column changes the order too.
	if len(all) == 0 && old[columnOrder] != now[columnOrder] {
		all = append(all, "the "+columnOrder+" is different")
	}
	return all
}

// namesOf returns the names in both maps, sorted.
func namesOf[T any](a, b map[string]T) []string {
	names := slices.AppendSeq(slices.Collect(maps.Keys(a)), maps.Keys(b))
	slices.Sort(names)
	return slices.Compact(names)
}

func checkUsers(changed imported) outcome {
	if changed.users == 0 {
		return without("the changed export has no users to compare")
	}
	return failedIf(changed.same)
}

func checkHarmless(values []harmlessValue, unchanged, changed imported) outcome {
	if len(values) == 0 {
		return without("harmless.json holds no value")
	}
	var mistakes, reasons []string
	for _, v := range values {
		holds := func(cell string) bool { return strings.Contains(cell, v.Value) }
		old, now := unchanged.cells[v.Place.key()], changed.cells[v.Place.key()]
		// A setting "email" with the value "no" is changed when it becomes
		// "nobody@example.com".
		whole := len(old) == 1 && old[0] == v.Value
		lost := len(now) == 0 || slices.ContainsFunc(now, func(cell string) bool {
			return !holds(cell) || whole && cell != v.Value
		})
		mistake := unchanged.mistakeAt(v.Place, holds)
		switch {
		case lost && len(old) == 1:
			reason := label(v.Name, v.Place) + " is changed or missing"
			if mistake != "" { // then the list or the unchanged export is wrong
				reason += ", also in the unchanged export"
			}
			reasons = append(reasons, reason)
		case mistake != "":
			mistakes = append(mistakes, "the unchanged export "+mistake+" "+label(v.Name, v.Place))
		}
	}
	if len(mistakes) > 0 {
		return without(mistakes...)
	}
	return failedIf(reasons)
}

// mistakeAt says what is wrong with a place of a list, or nothing. In the
// unchanged export, each place names one row, and its cell holds the value.
func (i imported) mistakeAt(p spot, holds func(cell string) bool) string {
	cells := i.cells[p.key()]
	switch {
	case len(cells) == 0:
		return "has no row for"
	case len(cells) > 1:
		return "has more than one row for"
	case !holds(cells[0]):
		return "does not hold"
	}
	return ""
}

// readCommonWords looks for each common word at its places. The word stays
// when one of them still holds it.
func (s *summary) readCommonWords(unchanged, changed imported) {
	for i, v := range s.values {
		if v.Kind != common {
			continue
		}
		word := wholeWord(v.Value)
		holds := func(cell string) bool { return holdsWord(cell, word) }
		s.unchanged[i] = stays
		for _, p := range v.Places {
			if mistake := unchanged.mistakeAt(p, holds); mistake != "" {
				s.unchanged[i] = gone
				s.gaps = append(s.gaps, stayCount+": the unchanged export "+mistake+" "+label(v.Name, p))
			}
		}
		if changed.broken != "" {
			continue
		}
		s.changed[i] = gone
		for _, p := range slices.Backward(v.Places) {
			if slices.ContainsFunc(changed.cells[p.key()], holds) {
				s.changed[i], s.places[i] = stays, p
			}
		}
	}
}
