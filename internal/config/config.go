// Package config reads a project's config (M-006): the committed file
// that anonymize --config names, a pack document loaded after the
// built-in packs, and the local file beside it, which holds the
// always-anonymize and never-anonymize lists (D-05).
//
// The local file is the committed file's name with .local before its
// extension, in the same folder: wanonymizer.yaml takes
// wanonymizer.local.yaml, site.yml takes site.local.yml, and a name with
// no extension takes .local at its end. It is read only when it exists.
// It is YAML of the keys format (1), always, and never, each list a
// sequence of strings; an unknown key, a key named twice, another
// format, a list or an entry of the wrong type, an empty entry, an
// always entry with neither a letter nor a digit (M-006 D-24), and one
// entry in both lists (in ASCII without case) fail the load.
//
// The local file can hold personal data, so each of its load errors is
// rebuilt from the line of its YAML and a reason of this package, never
// from the YAML library's message, which can quote a value, and never
// names an entry or a key of the file (constitution: no original value
// in an error). Every load error is an *Error, which names the file as
// given and derived, and its line where one is known.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v4"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// LocalFormat is the format of the local file that this package reads.
const LocalFormat = 1

// Config is a project's config as Load read it.
type Config struct {
	// Path is the committed file, as given to Load.
	Path string
	// LocalPath is the local file, derived from Path by LocalPath.
	LocalPath string
	// LocalRead is whether the local file existed and was read.
	LocalRead bool
	// Pack is the built-in packs with the committed file loaded after
	// them (packs.BuiltinWithConfig).
	Pack *packs.Pack
	// Overrides are the built-in rules that the committed file replaced
	// (D-02), and the built-in tables that it took whole (D-19), in the
	// order of packs.LoadWithConfig: by the table's suffix,
	// then by what each rules, its kind and then its name.
	Overrides []packs.Override
	// Always and Never are the entries of the local file's lists, byte
	// for byte as read and in the order of the file: their case is not
	// folded. Both are empty when the local file was not read.
	Always, Never []string
}

// Files returns the config files that Load read, as given and derived:
// the committed file, then the local file when it was read.
func (c *Config) Files() []string {
	if c.LocalRead {
		return []string{c.Path, c.LocalPath}
	}
	return []string{c.Path}
}

// Error is a load error of a config file: the file as given or derived,
// the line of the file that the error is at (0 when none is known), and
// the reason, which quotes no value of the local file.
type Error struct {
	File   string
	Line   int
	Reason string
}

// Error returns "<file>:<line>: <reason>", or "<file>: <reason>" without
// a line.
func (e *Error) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Reason)
	}
	return e.File + ": " + e.Reason
}

// LocalPath returns the local file of the committed file path: the same
// path with .local before the extension of its last element, or after
// that element when it has no extension (a leading dot starts no
// extension). The rest of path stays as given.
func LocalPath(path string) string {
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	if ext == base {
		ext = ""
	}
	stem := strings.TrimSuffix(path, ext)
	return stem + ".local" + ext
}

// Load reads the committed config file at path and loads it after the
// built-in packs, then reads its local file when it exists. Each load
// error is an *Error.
func Load(path string) (*Config, error) {
	c := &Config{Path: path, LocalPath: LocalPath(path)}
	data, err := os.ReadFile(path) //nolint:gosec // G304: the user names the config file
	if err != nil {
		return nil, &Error{File: path, Reason: readReason(err)}
	}
	c.Pack, c.Overrides, err = packs.BuiltinWithConfig(data)
	if err != nil {
		var le *packs.LoadError
		if errors.As(err, &le) && le.Pack == "" {
			return nil, &Error{File: path, Line: le.Line, Reason: le.Err.Error()}
		}
		return nil, fmt.Errorf("built-in packs: %w", err)
	}

	local, err := os.ReadFile(c.LocalPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return c, nil
	case err != nil:
		return nil, &Error{File: c.LocalPath, Reason: readReason(err)}
	}
	c.LocalRead = true
	var line int
	if c.Always, c.Never, line, err = parseLocal(local); err != nil {
		return nil, &Error{File: c.LocalPath, Line: line, Reason: err.Error()}
	}
	return c, nil
}

// readReason returns the reason of a file that cannot be read: the
// system's text without the path, which the Error names.
func readReason(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	if errors.Is(err, fs.ErrNotExist) {
		return "no such file"
	}
	return err.Error()
}

// The keys of the local file, as its errors name them.
const localKeys = "format, always, and never"

// parseLocal reads the local file's YAML: its always and never lists, or
// the error and the line that it is at (0 for none).
func parseLocal(data []byte) (always, never []string, line int, _ error) {
	var root yaml.Node
	if err := yaml.Load(data, &root); err != nil {
		line, reason := yamlReason(err)
		return nil, nil, line, errors.New(reason)
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return nil, nil, 0, errors.New("an empty file: it needs format: 1")
	}
	doc := resolve(root.Content[0])
	if doc.Kind == yaml.ScalarNode && doc.Tag == "!!null" {
		return nil, nil, 0, errors.New("an empty file: it needs format: 1")
	}
	if doc.Kind != yaml.MappingNode {
		return nil, nil, doc.Line, errors.New("not a mapping of the keys " + localKeys)
	}

	type entry struct {
		value string
		line  int
	}
	var lists [2][]entry // always, never
	seen := map[string]bool{}
	for i := 0; i+1 < len(doc.Content); i += 2 {
		k, v := doc.Content[i], resolve(doc.Content[i+1])
		name := ""
		if k.Kind == yaml.ScalarNode {
			name = k.Value
		}
		var list *[]entry
		switch name {
		case "format":
		case "always":
			list = &lists[0]
		case "never":
			list = &lists[1]
		default:
			// The name is not quoted: a mistyped line may hold a word of a
			// list.
			return nil, nil, k.Line, errors.New("an unknown key: the keys are " + localKeys)
		}
		if seen[name] {
			return nil, nil, k.Line, errors.New("key " + name + " is named twice")
		}
		seen[name] = true
		if list == nil {
			if err := checkFormat(v); err != nil {
				return nil, nil, v.Line, err
			}
			continue
		}
		switch {
		case v.Kind == yaml.ScalarNode && v.Tag == "!!null":
		case v.Kind != yaml.SequenceNode:
			return nil, nil, v.Line, errors.New(name + " is not a list of strings")
		}
		for _, n := range v.Content {
			n = resolve(n)
			switch {
			case n.Kind != yaml.ScalarNode:
				return nil, nil, n.Line, errors.New("an entry of " + name + " is not a string")
			case n.Tag == "!!null" || strings.Trim(n.Value, " \t") == "":
				return nil, nil, n.Line, errors.New("an empty entry in " + name)
			case name == "always" && !strings.ContainsFunc(n.Value, letterOrDigit):
				// Its filler would be the entry itself (D-24).
				return nil, nil, n.Line, errors.New("an entry of always has no letter or digit, so no filler can replace it")
			}
			*list = append(*list, entry{n.Value, n.Line})
		}
	}
	if !seen["format"] {
		return nil, nil, 0, fmt.Errorf("no format: only format %d is known", LocalFormat)
	}

	// One entry in both lists: the error is at the later of its two lines,
	// the first such line of the file.
	alwaysAt := map[string]int{}
	for _, e := range lists[0] {
		if _, ok := alwaysAt[packs.LowerASCII(e.value)]; !ok {
			alwaysAt[packs.LowerASCII(e.value)] = e.line
		}
	}
	both := 0
	for _, e := range lists[1] {
		if a, ok := alwaysAt[packs.LowerASCII(e.value)]; ok {
			if at := max(a, e.line); both == 0 || at < both {
				both = at
			}
		}
	}
	if both > 0 {
		return nil, nil, both, errors.New("an entry is in both always and never")
	}

	values := func(l []entry) []string {
		out := make([]string, len(l))
		for i, e := range l {
			out[i] = e.value
		}
		return out
	}
	return values(lists[0]), values(lists[1]), 0, nil
}

// letterOrDigit reports whether r is a letter or an ASCII digit: the
// characters that an always entry's filler changes (M-006 D-24).
func letterOrDigit(r rune) bool {
	return '0' <= r && r <= '9' || unicode.IsLetter(r)
}

// checkFormat returns the error of a format value other than
// LocalFormat; it names the value only when it is a whole number.
func checkFormat(v *yaml.Node) error {
	if v.Kind == yaml.ScalarNode && v.Tag == "!!int" {
		n, err := strconv.Atoi(v.Value)
		if err == nil && n == LocalFormat {
			return nil
		}
		if err == nil {
			return fmt.Errorf("format %d: only format %d is known", n, LocalFormat)
		}
	}
	return fmt.Errorf("format is not a number: only format %d is known", LocalFormat)
}

// resolve returns the node that an alias names, or n.
func resolve(n *yaml.Node) *yaml.Node {
	for n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	return n
}

// yamlReason returns the line and a reason of its own for an error of the
// YAML library, whose message is never used: it can quote a value.
func yamlReason(err error) (int, string) {
	var many *yaml.LoadErrors
	var one *yaml.LoadError
	switch {
	case errors.As(err, &many) && len(many.Errors) > 0:
		one = many.Errors[0]
	case errors.As(err, &one):
	default:
		return 0, "not valid YAML"
	}
	switch {
	case strings.Contains(one.Message, "no documents"):
		return 0, "an empty file: it needs format: 1"
	case strings.Contains(one.Message, "multiple"):
		return 0, "more than one YAML document"
	}
	return one.Mark.Line, "not valid YAML"
}
