package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

const anonymizeHelp = `Usage: wanonymizer anonymize [FILE] [flags]

Replaces the personal data in the users tables of a WordPress SQL dump
and removes the rows of every other table. It reads FILE, or stdin
when FILE is absent or -, plain or gzip-compressed, and writes the dump
to stdout. The run report goes to stderr.

Flags:
  -o, --output FILE    write the dump to FILE instead of stdout
      --style STYLE    the look of the replacements: realistic (the
                       default) or synthetic
      --prefix PREFIX  apply the rules only to the tables of PREFIX
      --report FILE    also write the run report to FILE as JSON
  -h, --help           print this help

Flags go before or after FILE.

Exit codes: 0 on success, 1 when the run fails, 2 on a usage error.
`

// The replacement styles of D-04.
const (
	styleRealistic = "realistic"
	styleSynthetic = "synthetic"
)

// anonymizeOptions are the parsed arguments of anonymize.
type anonymizeOptions struct {
	input  string // the FILE, or "" for stdin
	output string // the -o FILE, or "" for stdout
	style  string
	prefix string
	report string // the --report FILE, or "" for none
}

// inputName is how errors name the input (D-15).
func (o anonymizeOptions) inputName() string {
	if o.input == "" {
		return "stdin"
	}
	return o.input
}

// runAnonymize parses the arguments of anonymize, runs it, and returns
// the exit code.
func runAnonymize(args []string, _ io.Reader, stdout, stderr io.Writer, _ io.Reader) int {
	opts, err := parseAnonymize(args)
	if err != nil {
		return parseFailed(err, anonymizeHelp, stdout, stderr)
	}
	if err := anonymize(opts); err != nil {
		_, _ = fmt.Fprintf(stderr, "wanonymizer: %s: %v\n", opts.inputName(), err)
		return exitFail
	}
	return exitOK
}

// parseAnonymize parses the arguments of anonymize, with its flags
// before or after FILE (D-08): the flag set parses the rest again after
// each argument that is not a flag. The error is flag.ErrHelp for -h
// and --help, else the reason of a usage error.
func parseAnonymize(args []string) (anonymizeOptions, error) {
	var opts anonymizeOptions
	fs := newFlagSet("anonymize")
	fs.StringVar(&opts.output, "o", "", "")
	fs.StringVar(&opts.output, "output", "", "")
	fs.StringVar(&opts.style, "style", styleRealistic, "")
	fs.StringVar(&opts.prefix, "prefix", "", "")
	fs.StringVar(&opts.report, "report", "", "")

	var files []string
	for {
		if err := fs.Parse(args); err != nil {
			return opts, err
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		files = append(files, args[0])
		args = args[1:]
	}

	switch len(files) {
	case 0:
	case 1:
		if files[0] != "-" {
			opts.input = files[0]
		}
	default:
		return opts, fmt.Errorf("more than one FILE given: %q", files[1])
	}
	if opts.style != styleRealistic && opts.style != styleSynthetic {
		return opts, fmt.Errorf("--style must be %s or %s, not %q", styleRealistic, styleSynthetic, opts.style)
	}
	// D-02: neither output may be the input, however it is spelled.
	if opts.input != "" {
		if opts.output != "" && dump.SameFile(opts.input, opts.output) {
			return opts, fmt.Errorf("-o names the input file %s", opts.input)
		}
		if opts.report != "" && dump.SameFile(opts.input, opts.report) {
			return opts, fmt.Errorf("--report names the input file %s", opts.input)
		}
	}
	return opts, nil
}

// errNotBuilt is the error of anonymize until the run is built.
var errNotBuilt = errors.New("anonymize is not built yet")

// anonymize runs one anonymization with opts.
func anonymize(anonymizeOptions) error {
	return errNotBuilt
}
