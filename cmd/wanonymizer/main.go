// Command wanonymizer will replace the personal data in a WordPress
// database dump. For now, it only prints its version.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
)

// version is set in a release build with -ldflags "-X main.version=...".
var version string

const usage = `Usage: wanonymizer --version

  --version  print the version

This version cannot read a dump yet.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the program and returns its exit code: 0 for success, 1 when
// the output cannot be written, 2 for a wrong call.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("wanonymizer", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { _, _ = io.WriteString(stderr, usage) }
	showVersion := flags.Bool("version", false, "")
	if err := flags.Parse(args); err != nil {
		return 2 // Parse has already printed the error and the usage.
	}
	if !*showVersion || flags.NArg() > 0 {
		flags.Usage()
		return 2
	}
	if _, err := fmt.Fprintf(stdout, "wanonymizer %s\n", buildVersion()); err != nil {
		return 1
	}
	return 0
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
