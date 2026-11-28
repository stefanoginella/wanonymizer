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
  anonymize   replace the personal data of a WordPress SQL dump

Flags:
  -h, --help     print this help
      --version  print the version

Run 'wanonymizer anonymize --help' for the flags of anonymize.
`

// main runs the command line with the system's random source, so each
// run has its own key.
//
// SIGPIPE is ignored (D-28), so a write to a closed pipe returns an
// error: the run fails with exit 1 and an error that names the output,
// instead of dying without a word.
func main() {
	signal.Ignore(syscall.SIGPIPE)
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, rand.Reader))
}

// run runs the command line args, os.Args[1:], and returns the exit
// code. random is the source of the run key.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer, random io.Reader) int {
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
		return runAnonymize(rest[1:], stdin, stdout, stderr, random)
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
