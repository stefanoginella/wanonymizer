// Command sitecheck measures a changed export of a test site: which of the
// planted values are still in it. It shares no code with wanonymizer,
// because a shared defect would hide itself.
//
// It never prints a planted value, only its name and its place.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

const usage = `Usage: sitecheck [-only planted] -build <build> <site folder> <unchanged export> <changed export>

  -build <build>  the build of the site: mysql, mariadb, or latin1
  -only planted   count only the unique planted values

An export is plain or gzip. Exit codes: 0 when no value stays that must be
gone, 1 when one stays, 2 for a wrong call or something not measured.

This version cannot read the common words or run the checks yet, so a run
without -only planted ends with exit code 2.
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
		return 2
	}
	code, err := s.write(stdout)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "sitecheck: cannot print the report:", err)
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

// measure makes the first count. The common words and the checks need the
// database, so they stay not measured.
func measure(c call) (*summary, error) {
	entries, err := readEntries(c.site, c.build)
	if err != nil {
		return nil, err
	}
	commonReason := "sitecheck cannot read the database yet"
	checksReason := "sitecheck cannot run them yet"
	if c.onlyPlanted {
		commonReason = "-only planted does not read the database"
		checksReason = "-only planted does not run them"
	}

	s := &summary{export: filepath.Base(c.changed), onlyPlanted: c.onlyPlanted}
	var texts []string
	for _, e := range entries {
		if e.Kind == unique {
			texts = append(texts, e.Value)
		}
		if e.Kind == unique || !c.onlyPlanted {
			s.values = append(s.values, e)
		}
	}
	if len(texts) == 0 {
		return nil, fmt.Errorf("the lists in %s hold no unique value", c.site)
	}
	if len(texts) < len(entries) {
		s.gaps = append(s.gaps, "common words: "+commonReason)
	}

	search := newValueSearch(texts)
	held, err := search.in(c.unchanged)
	if err != nil {
		return nil, err
	}
	s.unchanged = uniqueAnswers(s.values, held)
	s.changed = make([]answer, len(s.values))
	for i, v := range s.values {
		if s.unchanged[i] == gone {
			s.gaps = append(s.gaps, "planted values that stay: the unchanged export does not hold "+v.label())
		}
	}
	if slices.Contains(s.unchanged, gone) {
		// Then the search or the export is wrong, and a zero means nothing.
		const reason = "the unchanged export does not hold each planted value"
		s.gaps = append(s.gaps, "open values that stay: "+reason, "failed checks: "+reason)
		return s, nil
	}

	if held, err = search.in(c.changed); err != nil {
		return nil, err
	}
	s.changed = uniqueAnswers(s.values, held)
	s.gaps = append(s.gaps, "failed checks: "+checksReason)
	return s, nil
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
