// Command wanonymizer copies a WordPress database dump and replaces personal
// data in the copy. It has rules for the 12 tables of a single WordPress site,
// and empties all other tables. A report says what it changed, and what stays
// without a rule.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/packs"
	"github.com/stefanoginella/wanonymizer/internal/replace"
	"github.com/stefanoginella/wanonymizer/internal/report"
)

// version is set in a release build with -ldflags "-X main.version=...".
var version string

const usage = `Usage: wanonymizer <dump> -o <output> [--report <file>] [--force]
       wanonymizer --version
`

func main() {
	// By default, Go cleans up when the garbage has the size of the data in
	// use, so the program would need two times the memory of its list of
	// replacements. To clean up at a quarter costs almost no time, because this
	// list has no pointers that Go must follow.
	debug.SetGCPercent(25)
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the program and returns its exit code: 0 for success, 1 for a
// stopped run, or a report or text that cannot be written, 2 for a wrong call.
func run(args []string, stdout, stderr *os.File) int {
	flags := flag.NewFlagSet("wanonymizer", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { _, _ = io.WriteString(stderr, usage) }
	var files dump.Files
	flags.StringVar(&files.Output, "o", "", "")
	flags.StringVar(&files.Report, "report", "", "")
	flags.BoolVar(&files.Force, "force", false, "")
	showVersion := flags.Bool("version", false, "")

	options, names := args, []string(nil)
	if i := slices.Index(args, "--"); i >= 0 { // Only names stand after it.
		options, names = args[:i], args[i+1:]
	}
	for len(options) > 0 {
		if err := flags.Parse(options); err != nil {
			return 2 // Parse has already printed the error and the usage.
		}
		// Parse stops at the first name, but more options can follow.
		if options = flags.Args(); len(options) > 0 {
			names = append(names, options[0])
			options = options[1:]
		}
	}

	// A file name such as --force is a missing name before the next option.
	named := files.Output != ""
	flags.Visit(func(f *flag.Flag) {
		if name := f.Value.String(); name == "" || name[0] == '-' {
			named = false
		}
	})

	switch {
	case *showVersion && flags.NFlag() == 1 && len(names) == 0:
		if _, err := fmt.Fprintf(stdout, "wanonymizer %s\n", buildVersion()); err != nil {
			return 1
		}
		return 0
	case !*showVersion && named && len(names) == 1 && names[0] != "":
		files.Input = names[0]
		return copyDump(&files, stderr)
	}
	flags.Usage()
	return 2
}

// copyDump writes the changed copy of a dump and the report file, and prints
// the report as text.
func copyDump(files *dump.Files, stderr *os.File) int {
	colors := report.Colors(stderr)
	stop := func(err error) int {
		_, _ = io.WriteString(stderr, report.ErrorText(err, colors))
		return 1
	}
	pack, err := packs.WordPress()
	if err != nil {
		return stop(err)
	}
	run := pack.NewRun(replace.New(), report.ShownKey)
	copied, err := files.Copy(run.Rules)
	if err != nil {
		return stop(err)
	}

	// The output is complete now, and it stays. But a user without the report
	// or the text knows less than they must, so the run is no success.
	result := report.New(buildVersion(), copied, run)
	if files.Report != "" {
		err = writeReport(files, result)
	}
	if _, printError := io.WriteString(stderr, result.Text(colors)); printError != nil {
		return 1
	}
	if err != nil {
		return stop(err)
	}
	return 0
}

func writeReport(files *dump.Files, result *report.Report) error {
	text, err := result.JSON()
	if err != nil {
		return err
	}
	return files.WriteReport(text)
}

// buildVersion returns the version without a leading "v": the one of the
// release build, else the one that Go recorded, else "devel".
func buildVersion() string {
	v := version
	if v == "" {
		if info, ok := debug.ReadBuildInfo(); ok {
			v = info.Main.Version
		}
	}
	if v == "" || v == "(devel)" {
		return "devel"
	}
	return strings.TrimPrefix(v, "v")
}
