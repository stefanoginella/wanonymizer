package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/config"
	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

const anonymizeHelp = `Usage: wanonymizer anonymize FILE [flags]

It applies the rules of every core table of WordPress 7.1 to a SQL
dump, single site or multisite: it replaces the logins, emails, names,
URLs, IP addresses, and password hashes of users, comments, settings,
and signups, fills comment bodies with filler text, and removes the
secrets, sessions, and transients. It keeps and sweeps every other
value: the rows of the tables of plugins and themes, the rows of each
key that no rule names, the columns that no rule names, and the values
that a rule keeps, such as post content; --config can give such a
table rules, or keep or empty it whole. The sweep replaces the
emails, phone numbers, public IP addresses, and values of known users
that it finds, cuts out keys and tokens, and keeps every other byte.
It reads the dump FILE, plain or gzip-compressed, and writes the dump
to stdout. The run report goes to stderr. FILE must be a regular file,
which the tool reads twice so that profile and comment names and the
values of known users match their users: it does not read stdin, and
it refuses - as FILE, a pipe, a FIFO, a directory, a device, and any
path under /dev, so save the dump to a file first.

What stays: names, addresses, and other text that the sweep finds no
pattern in; the site domain, but for the words of a --config always
list in it; the IDs and dates, which can link a row to the live
site's public author data. No password of the dump works, unless
--config takes the users table whole: set one with wp user update
after the import. Check the output before
you share it.

Flags:
  -o, --output FILE    write the dump to FILE instead of stdout
      --style STYLE    the look of the replacements: realistic (the
                       default) or synthetic
      --locale LOCALE  the language of the realistic names, and of the
                       logins and emails made from them: en (the
                       default), fr, or es; it changes nothing with
                       --style synthetic
      --prefix PREFIX  apply the rules in full only to the tables of PREFIX
      --report FILE    also write the run report to FILE as JSON
      --config FILE    also apply the project config FILE, and the
                       lists of its local file beside it, such as
                       wanonymizer.local.yaml for wanonymizer.yaml;
                       see docs/packs.md
      --strict         remove what no rule names: the rows of the
                       tables and keys without a rule, and the strings,
                       hex, and bit values of the columns that no rule
                       names, except in a PRIMARY KEY or UNIQUE key:
                       there each value gets a filler of its own, and
                       the run stops when the column is not of a string
                       type, a key holds a prefix of it, or it is too
                       short for a free filler
  -h, --help           print this help

Flags go before or after FILE.

Exit codes: 0 on success, 1 when the run fails, 2 on a usage error.
`

// The replacement styles of D-04.
const (
	styleRealistic = "realistic"
	styleSynthetic = "synthetic"
)

// locales are the values of --locale (M-010), the default first.
var locales = []pseudo.Locale{pseudo.LocaleEN, pseudo.LocaleFR, pseudo.LocaleES}

// anonymizeOptions are the parsed arguments of anonymize.
type anonymizeOptions struct {
	input  string // the FILE
	output string // the -o FILE, or "" for stdout
	style  string
	locale string // --locale (M-010)
	prefix string
	report string // the --report FILE, or "" for none
	config string // the --config FILE, or "" for none (M-006 D-05)
	strict bool   // --strict (M-004 D-02)
}

// runAnonymize parses the arguments of anonymize, runs it, and returns
// the exit code.
// random is the source of the run key. An error names the input or the
// output itself (D-15).
func runAnonymize(args []string, stdout, stderr io.Writer, random io.Reader, stop *stopper) int {
	opts, err := parseAnonymize(args)
	if err != nil {
		return parseFailed(err, anonymizeHelp, stdout, stderr)
	}
	if reason := sameOutputs(opts); reason != "" {
		return usageError(stderr, anonymizeHelp, reason)
	}
	// The config loads before any output is created: a file that fails to
	// load is a read error of an input (M-006 plan), and its error names
	// the file and its line, never a word of the local file.
	var cfg *config.Config
	if opts.config != "" {
		if cfg, err = config.Load(opts.config); err != nil {
			_, _ = fmt.Fprintf(stderr, "wanonymizer: %v\n", err)
			return exitFail
		}
	}
	style := pseudo.Realistic
	if opts.style == styleSynthetic {
		style = pseudo.Synthetic
	}
	ao := anonymize.Options{
		Input:   opts.input,
		Output:  opts.output,
		Report:  opts.report,
		Prefix:  opts.prefix,
		Style:   style,
		Locale:  pseudo.Locale(opts.locale),
		Version: buildVersion(),
		Strict:  opts.strict,
		Config:  cfg,
	}
	if stop != nil {
		ao.Stop, ao.Stopped = stop.signals, stop.stopped
	}
	err = anonymize.Run(ao, nil, stdout, stderr, random)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "wanonymizer: %v\n", err)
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
	fs.StringVar(&opts.locale, "locale", string(locales[0]), "")
	fs.StringVar(&opts.prefix, "prefix", "", "")
	fs.StringVar(&opts.report, "report", "", "")
	fs.StringVar(&opts.config, "config", "", "")
	fs.BoolVar(&opts.strict, "strict", false, "")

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

	// A --config with an empty value names no file: a usage error, as a
	// flag without its value is (M-006 F-38).
	named := false
	fs.Visit(func(f *flag.Flag) { named = named || f.Name == "config" })
	if named && opts.config == "" {
		return opts, errors.New("--config needs a FILE, not an empty value")
	}

	// No FILE, or - as FILE, would read stdin, which the tool never
	// reads (I-002 D-01, M-011 D-03); an empty FILE names no file, as an
	// unset "$DUMP" gives, and is no FILE.
	switch {
	case len(files) > 1:
		return opts, fmt.Errorf("more than one FILE given: %q", files[1])
	case len(files) == 0 || files[0] == "-" || files[0] == "":
		return opts, errors.New("anonymize needs a dump FILE; it does not read stdin")
	}
	opts.input = files[0]
	if opts.style != styleRealistic && opts.style != styleSynthetic {
		return opts, fmt.Errorf("--style must be %s or %s, not %q", styleRealistic, styleSynthetic, opts.style)
	}
	if !slices.Contains(locales, pseudo.Locale(opts.locale)) {
		return opts, fmt.Errorf("--locale must be %s, %s, or %s, not %q", locales[0], locales[1], locales[2], opts.locale)
	}
	// D-02: neither output may be the input, however it is spelled.
	if opts.output != "" && dump.SameFile(opts.input, opts.output) {
		return opts, fmt.Errorf("-o names the input file %s", opts.input)
	}
	if opts.report != "" && dump.SameFile(opts.input, opts.report) {
		return opts, fmt.Errorf("--report names the input file %s", opts.input)
	}
	// Neither output may be a config file that the run reads (M-006), the
	// local file included when it does not exist yet.
	if opts.config != "" {
		for _, in := range []struct{ what, path string }{
			{"the config file", opts.config}, {"the local config file", config.LocalPath(opts.config)},
		} {
			if opts.output != "" && dump.SamePath(in.path, opts.output) {
				return opts, fmt.Errorf("-o names %s %s", in.what, in.path)
			}
			if opts.report != "" && dump.SamePath(in.path, opts.report) {
				return opts, fmt.Errorf("--report names %s %s", in.what, in.path)
			}
		}
	}
	return opts, nil
}

// sameOutputs returns the reason of a usage error when -o and --report
// name one file (D-27), and "" otherwise.
func sameOutputs(opts anonymizeOptions) string {
	if opts.output != "" && opts.report != "" && dump.SamePath(opts.output, opts.report) {
		return "-o and --report name the same file " + opts.output
	}
	return ""
}
