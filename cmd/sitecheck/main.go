// Command sitecheck measures a changed export of a test site: which of the
// planted values are still in it, and which checks fail on a copy of the
// site. It shares no code with wanonymizer, because a shared defect would
// hide itself.
//
// It never prints a planted value, only its name and its place.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
)

const usage = `Usage: sitecheck [-only planted] -build <build> <site folder> <unchanged export> <changed export>

  -build <build>  the build of the site: mysql, mariadb, or latin1
  -only planted   count only the unique planted values, without Docker

An export is plain or gzip. Exit codes: 0 when no value stays that must be
gone and no check fails, 1 when one stays or fails, 2 for a wrong call, a
file that sitecheck cannot read, something not measured, or containers that
cannot be removed. With -only planted, no check is measured, and the exit
code follows only the values.
`

// A call is what the command line asks for.
type call struct {
	onlyPlanted              bool
	build                    string
	site, unchanged, changed string
}

func main() {
	os.Exit(start(os.Args[1:], os.Stdout, os.Stderr))
}

// start runs the program and returns its exit code. The report is printed
// only when it is complete.
func start(args []string, stdout, stderr io.Writer) int {
	c, err := parseCall(args, stderr)
	if err != nil {
		return 2 // parseCall has already printed the error.
	}
	s, err := measure(c)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "sitecheck:", err)
	}
	if s == nil {
		return 2
	}
	code, printErr := s.write(stdout)
	if printErr != nil {
		_, _ = fmt.Fprintln(stderr, "sitecheck: cannot print the report:", printErr)
	}
	if err != nil || printErr != nil {
		return 2
	}
	return code
}

func parseCall(args []string, stderr io.Writer) (call, error) {
	var c call
	flags := flag.NewFlagSet("sitecheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { _, _ = io.WriteString(stderr, usage) }
	flags.StringVar(&c.build, "build", "", "")
	flags.Func("only", "", func(part string) error {
		c.onlyPlanted = part == "planted"
		if !c.onlyPlanted {
			return errors.New("the only part is planted")
		}
		return nil
	})
	if err := flags.Parse(args); err != nil {
		return c, err // Parse has already printed the error and the usage.
	}
	if flags.NArg() != 3 || !slices.Contains([]string{"mysql", "mariadb", "latin1"}, c.build) {
		flags.Usage()
		return c, errors.New("wrong call")
	}
	c.site, c.unchanged, c.changed = flags.Arg(0), flags.Arg(1), flags.Arg(2)
	return c, nil
}

// measure makes both counts. An error together with a summary is one of the
// removal of the containers: the counts are still good.
func measure(c call) (s *summary, err error) {
	entries, err := readEntries(c.site, c.build)
	if err != nil {
		return nil, err
	}
	var harmlessValues []harmlessValue
	var expected expectedChanges
	if !c.onlyPlanted {
		if harmlessValues, err = readHarmless(c.site); err != nil {
			return nil, err
		}
		if expected, err = readExpectedChanges(c.site); err != nil {
			return nil, err
		}
	}

	s = &summary{export: filepath.Base(c.changed), onlyPlanted: c.onlyPlanted, checks: map[string]outcome{}}
	var texts []string
	var places []spot // the cells to read from the databases
	for _, e := range entries {
		if e.Kind == unique {
			texts = append(texts, e.Value)
		} else if c.onlyPlanted {
			continue
		} else {
			places = append(places, e.Places...)
		}
		s.values = append(s.values, e)
		s.places = append(s.places, e.Places[0])
	}
	for _, v := range harmlessValues {
		places = append(places, v.Place)
	}
	places = append(places, homeSpot)
	if len(texts) == 0 {
		return nil, fmt.Errorf("the lists in %s hold no unique value", c.site)
	}

	// Both files first, so that a missing or damaged one starts no container.
	search := newValueSearch(texts)
	held, err := search.in(c.unchanged)
	if err != nil {
		return nil, err
	}
	s.unchanged = uniqueAnswers(s.values, held)
	if held, err = search.in(c.changed); err != nil {
		return nil, err
	}
	s.changed = uniqueAnswers(s.values, held)

	// skipCommonWords gives the reason to these counts, when they need the
	// common words.
	skipCommonWords := func(reason string, counts ...string) {
		for _, count := range counts {
			needs := func(e entry) bool {
				return e.Kind == common && (count == foundCount || (count == openCount) == (e.Open != nil))
			}
			if slices.ContainsFunc(entries, needs) {
				s.gaps = append(s.gaps, count+": common words: "+reason)
			}
		}
	}
	if c.onlyPlanted {
		skipCommonWords("-only planted does not read the database", stayCount, openCount)
		s.skipChecks("-only planted does not run them")
		s.stopWithoutPlanted()
		return s, nil
	}

	// These signals stop the work, but not the removal of the containers.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	docker := newContainers(c)
	defer func() { err = errors.Join(err, docker.remove(ctx)) }()
	var unchanged, changed imported
	var wayOut string
	var copyErr error
	if err = docker.start(ctx); err == nil {
		var both sync.WaitGroup
		both.Go(func() { unchanged, changed, err = docker.readExports(ctx, c, places, expected) })
		both.Go(func() { wayOut, copyErr = docker.startCopy(ctx) })
		both.Wait()
	}
	if ctx.Err() != nil {
		return nil, context.Cause(ctx)
	}
	reason := ""
	switch {
	case wayOut != "": // before any check
		reason = wayOut
	case err != nil:
		reason = err.Error()
	case unchanged.broken != "":
		reason = "the unchanged export does not import: " + unchanged.broken
	}
	if reason != "" {
		skipCommonWords(reason, foundCount, stayCount, openCount)
		s.skipChecks(reason)
		s.stopWithoutPlanted()
		return s, nil
	}

	s.readCommonWords(unchanged, changed)
	if s.stopWithoutPlanted() {
		return s, nil
	}
	s.checks["import"] = checkImport(unchanged, changed)
	if changed.broken != "" {
		const reason = "the changed export does not import"
		skipCommonWords(reason, stayCount, openCount)
		s.skipChecks(reason)
		return s, nil
	}
	s.checks["structure"] = checkStructure(unchanged.tables, changed.tables)
	s.checks["duplicate users"] = checkUsers(changed)
	s.checks["harmless values"] = checkHarmless(harmlessValues, unchanged, changed)
	s.checks["expected changes"] = checkChanges(expected, unchanged, changed)
	switch {
	case s.checks["import"].state != passed:
		s.skipChecks("the import failed")
	case copyErr != nil:
		s.skipChecks(copyErr.Error())
	default:
		home := strings.Join(unchanged.cells[homeSpot.key()], " ")
		s.checkWordPress(ctx, docker, home, personImages(entries), expected)
	}
	if ctx.Err() != nil {
		return nil, context.Cause(ctx)
	}
	return s, nil
}

// stopWithoutPlanted tells if the unchanged export lacks a planted value.
// Then the lists, the search, or the export is wrong, and a zero means
// nothing. So all other numbers become not measured.
func (s *summary) stopWithoutPlanted() bool {
	if !slices.Contains(s.unchanged, gone) {
		return false
	}
	for i, v := range s.values {
		if v.Kind == unique && s.unchanged[i] == gone {
			s.gaps = append(s.gaps, stayCount+": the unchanged export does not hold "+label(v.Name, s.places[i]))
		}
	}
	const reason = "the unchanged export does not hold each planted value"
	s.gaps = append(s.gaps, openCount+": "+reason)
	s.stopped = true
	s.changed = make([]answer, len(s.values))
	s.checks = map[string]outcome{}
	s.skipChecks(reason)
	return true
}

// uniqueAnswers gives each unique value its answer of a search. A common
// word stays not measured.
func uniqueAnswers(values []entry, held []bool) []answer {
	answers := make([]answer, len(values))
	next := 0
	for i, v := range values {
		if v.Kind != unique {
			continue
		}
		answers[i] = gone
		if held[next] {
			answers[i] = stays
		}
		next++
	}
	return answers
}
