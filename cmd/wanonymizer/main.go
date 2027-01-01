// Command wanonymizer copies a WordPress database dump and replaces personal
// data in the copy. It has rules for the tables of WordPress itself.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/packs"
	"github.com/stefanoginella/wanonymizer/internal/replace"
)

// version is set in a release build with -ldflags "-X main.version=...".
var version string

const usage = `Usage: wanonymizer <dump> -o <output> [--force]
       wanonymizer --version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the program and returns its exit code: 0 for success, 1 for a
// stopped run or a text that cannot be printed, 2 for a wrong call.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("wanonymizer", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { _, _ = io.WriteString(stderr, usage) }
	output := flags.String("o", "", "")
	force := flags.Bool("force", false, "")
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

	switch {
	case *showVersion && flags.NFlag() == 1 && len(names) == 0:
		if _, err := fmt.Fprintf(stdout, "wanonymizer %s\n", buildVersion()); err != nil {
			return 1
		}
		return 0
	// An output such as --force is a missing name before the next option.
	case !*showVersion && *output != "" && (*output)[0] != '-' && len(names) == 1 && names[0] != "":
		return copyDump(names[0], *output, *force, stderr)
	}
	flags.Usage()
	return 2
}

// copyDump writes the changed copy of a dump, and prints what it changed.
func copyDump(input, output string, force bool, stderr io.Writer) int {
	stop := func(err error) int {
		_, _ = fmt.Fprintf(stderr, "wanonymizer: %v\n", err)
		return 1
	}
	pack, err := packs.WordPress()
	if err != nil {
		return stop(err)
	}
	// Nothing prints the names of keys without a rule yet.
	run := pack.NewRun(replace.New(), func(string) string { return "*" })
	report, err := dump.CopyFile(input, output, force, run.Rules)
	if err != nil {
		return stop(err)
	}
	// Without this text, nobody sees the warnings. So the run is no success.
	if _, err := io.WriteString(stderr, summary(report, run)); err != nil {
		return 1
	}
	return 0
}

// summary returns the text of a complete run: the changed tables, then all
// other tables and what stays as it is, then the warnings.
func summary(report dump.Report, run *packs.Run) string {
	var changed, rest strings.Builder
	for _, object := range report.Objects {
		name := printable(object.Name)
		switch {
		case object.Rules != nil && object.Removed == 0 && !run.Table(object.Rules).Changed():
			fmt.Fprintf(&rest, "kept by its rules: %s (%d rows)\n", name, object.Rows)
		case object.Rules != nil:
			fmt.Fprintf(&changed, "changed: %s (%d rows)\n", name, object.Rows)
		case object.Kind == "table":
			fmt.Fprintf(&rest, "emptied, no rule: %s (%d rows removed)\n", name, object.Removed)
		default:
			fmt.Fprintf(&rest, "not changed: %s %s\n", object.Kind, name)
		}
	}
	if report.Cut {
		rest.WriteString("warning: the dump looks cut, because its last line \"-- Dump completed\" is missing\n")
	}
	rest.WriteString("warning: names and emails inside texts, and data without a rule, can still be in the output. " +
		"Do not share it.\n")
	return changed.String() + rest.String()
}

// printable returns a name with escapes for all that could change the screen
// of a terminal, or look like another line.
func printable(name string) string {
	quoted := strconv.Quote(name)
	return quoted[1 : len(quoted)-1]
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
