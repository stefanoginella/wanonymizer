// Command wanonymizer replaces the personal data of a WordPress SQL
// dump. Its command line follows one rule (M-002 D-01):
//
//	wanonymizer <command> [flags] [args]
//
// It exits 0 on success, 1 when the run fails, and 2 on a usage error.
package main

import (
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
)

// version is set at release time with -ldflags "-X main.version=...".
var version string

// Exit codes of the CLI rule (D-01).
const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
)

const rootHelp = `Usage: wanonymizer <command> [flags] [args]

Commands:
  anonymize   apply the rules of every WordPress core table to a SQL
              dump, and sweep each value that no rule changes, the
              tables of plugins included, for emails, phone numbers,
              IP addresses, and keys; names in text and the domain
              stay, and no password of the dump works (unless
              anonymize --config takes the users table whole)

Flags:
  -h, --help     print this help
      --version  print the version

Run 'wanonymizer anonymize --help' for the flags of anonymize.
`

// main runs the command line with the system's random source, so each
// run has its own key.
//
// The signals of D-28: SIGPIPE is ignored, so a write to a closed pipe
// returns an error, and the run fails with exit 1 and an error that
// names the output, instead of dying without a word. SIGINT, SIGTERM,
// and SIGHUP end a run through its failure path: no temporary file is
// left, stdout ends in the failure line, and the exit code is 1.
func main() {
	signal.Ignore(syscall.SIGPIPE)
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	stop := &stopper{signals: sigs, stopped: func(err error) {
		_, _ = fmt.Fprintf(os.Stderr, "wanonymizer: %v\n", err)
		os.Exit(exitFail)
	}}
	os.Exit(runStoppable(os.Args[1:], os.Stdout, os.Stderr, rand.Reader, stop))
}

// stopper is how signals end a run: the signals, and what to do once
// the failure path has run.
type stopper struct {
	signals <-chan os.Signal
	stopped func(error)
}

// run runs the command line args, os.Args[1:], and returns the exit
// code. random is the source of the run key. The reader in the second
// place stands for stdin, which no command reads (M-011): the tests give
// one to show that no byte of it is read.
func run(args []string, _ io.Reader, stdout, stderr io.Writer, random io.Reader) int {
	return runStoppable(args, stdout, stderr, random, nil)
}

// runStoppable is run, with the signals that end a run when stop is not
// nil.
func runStoppable(args []string, stdout, stderr io.Writer, random io.Reader, stop *stopper) int {
	fs := newFlagSet("wanonymizer")
	showVersion := fs.Bool("version", false, "")
	if err := fs.Parse(args); err != nil {
		return parseFailed(err, rootHelp, stdout, stderr)
	}
	if *showVersion {
		if _, err := fmt.Fprintf(stdout, "wanonymizer %s\n", buildVersion()); err != nil {
			return exitFail
		}
		return exitOK
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return usageError(stderr, rootHelp, "no command given")
	}
	switch rest[0] {
	case "anonymize":
		return runAnonymize(rest[1:], stdout, stderr, random, stop)
	default:
		return usageError(stderr, rootHelp, fmt.Sprintf("unknown command %q", rest[0]))
	}
}

// newFlagSet returns a flag set that prints nothing itself: run prints
// the help and the usage errors.
func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	return fs
}

// parseFailed handles an error of flag parsing: -h and --help print the
// usage to stdout and exit 0, any other error is a usage error.
func parseFailed(err error, usage string, stdout, stderr io.Writer) int {
	if errors.Is(err, flag.ErrHelp) {
		if _, err := io.WriteString(stdout, usage); err != nil {
			return exitFail
		}
		return exitOK
	}
	return usageError(stderr, usage, err.Error())
}

// usageError prints the reason and the usage to stderr, and returns the
// exit code of a usage error.
func usageError(stderr io.Writer, usage, reason string) int {
	_, _ = fmt.Fprintf(stderr, "wanonymizer: %s\n\n%s", reason, usage)
	return exitUsage
}

// buildVersion returns the release version, else the module version
// that the build recorded, else "devel".
func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return "devel"
}
