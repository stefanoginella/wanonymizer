package packs

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// FormRole is the role of a forms block of a table (M-008 D-05): what
// the rows or keys that it reads hold.
type FormRole string

// The roles of a forms block.
const (
	// FormDefinitions: a plugin's form definitions, which give each
	// field its type. The run reads them first, and keeps them byte for
	// byte, not swept, but for the fields that a json: rule of the
	// block's value column names, and the email addresses in the rest of
	// their top-level properties (Q-022 D-05, D-13).
	FormDefinitions FormRole = "definitions"
	// FormEntries: the values of a plugin's form entries, each ruled by
	// its field's type; or, in a block that reads no value, the
	// submitter of each entry.
	FormEntries FormRole = "entries"
)

// FormReader names the Go reader of a form plugin's storage (M-008
// D-11): it reads the plugin's definitions into field types and tells
// which field of a form an entry's stored value belongs to.
type FormReader string

// The readers of the form plugins (M-008).
const (
	GravityForms FormReader = "gravity-forms"
	NinjaForms   FormReader = "ninja-forms"
	FluentForms  FormReader = "fluent-forms"
	ContactForm7 FormReader = "contact-form-7"
	WPForms      FormReader = "wpforms"
)

// formReaders are the readers and the roles that each takes: a WPForms
// entry carries the type of each of its fields, so its reader reads no
// definitions.
var formReaders = map[FormReader][]FormRole{
	GravityForms: {FormDefinitions, FormEntries},
	NinjaForms:   {FormDefinitions, FormEntries},
	FluentForms:  {FormDefinitions, FormEntries},
	ContactForm7: {FormDefinitions, FormEntries},
	WPForms:      {FormEntries},
}

// The address parts of a form field (M-008 D-13): only a forms block's
// types take them, beside the rules. A country and a state are kept and
// give their address its country and state; city and postcode, the
// other two parts, are the rules of those names, read in the address of
// their field or entry.
const (
	FormCountry Rule = "country"
	FormState   Rule = "state"
)

// anyInput is the input name of a type's map that rules every input
// that the map does not name, and a value with no input.
const anyInput = "*"

// anyKey is the key pattern that reads every key of a table: the one
// pattern of a definitions block (M-008 D-31), each row kept byte for
// byte, not swept; in an entries block, it makes an entry table
// (EntryKeys).
const anyKey = "*"

// Forms is a forms block of a table (M-008 D-05): its role, its reader,
// and the columns of its rows that the reader reads, in lower case, ""
// for none: the form ID (Form), the entry ID (Entry: the rows of one
// entry are one key set, read for one address and one submitter), the
// submitter's user ID (User, M-008 D-02), the payment ID (Payment,
// M-008 D-17), the field ID (Field), the input of the field (Input), and
// the value: the definition or the entry value (Value). In a table of
// keys, Keys names the keys whose values the block reads, in ASCII lower
// case, as a key rule's name (exact, *, or a leading {prefix}), and
// Value is the value column of the table's keys. An entries block with
// neither a value column nor keys reads no value: it gives the
// submitter (User) of each entry (Entry), or links each payment
// (Payment) to its entry (Entry). In a block that reads values, Payment
// takes the place of Entry: a row's entry is its payment's.
type Forms struct {
	Role                                            FormRole
	Reader                                          FormReader
	Form, Entry, User, Payment, Field, Input, Value string
	Keys                                            []string
	// PostTypes: the WordPress post types whose rows or keys the block
	// reads, in ASCII lower case (M-008 D-25), nil for every row: its
	// post column (PostColumn) holds a post ID, and the run reads each
	// post's type from the post_type column of its site's posts table.
	PostTypes []string

	suffix string              // the pack table's suffix, for {prefix}
	types  map[string]formType // keyed by the type in ASCII lower case
	cfg    int                 // formsFile.cfg
}

// formType is the rule of a field type: one rule for every input, or a
// rule per input, keyed by the input in ASCII lower case, * for every
// input that it does not name.
type formType struct {
	rule   Rule
	inputs map[string]Rule
}

// Type returns the rule of a value of a field of the type, at the input
// (the reader's name of a part of a multi-input field; "" for a value
// with no input), compared in ASCII without case: a rule of the fixed
// list, or FormCountry or FormState, the address parts that are no
// rule. It returns false for a type that the block does not map, and
// for an input that its type's map does not name when the map has no
// *: such a value has no known type (M-008 D-12).
func (f *Forms) Type(typ, input string) (Rule, bool) {
	t, ok := f.types[LowerASCII(typ)]
	switch {
	case !ok:
		return "", false
	case t.inputs == nil:
		return t.rule, true
	}
	if r, ok := t.inputs[LowerASCII(input)]; ok {
		return r, true
	}
	r, ok := t.inputs[anyInput]
	return r, ok
}

// NamesInput reports whether the block maps the type to a map of inputs
// that names the input itself, not only *.
func (f *Forms) NamesInput(typ, input string) bool {
	_, ok := f.types[LowerASCII(typ)].inputs[LowerASCII(input)]
	return ok
}

// ReadsKey reports whether the block reads the value of a key in the
// dump table named table: a name of Keys matches it, exactly or as a
// pattern, as Keys.Rule matches a key, {prefix} the table's name
// without the pack table's suffix. A block that reads a column reads no
// key.
func (f *Forms) ReadsKey(table, key string) bool {
	key = LowerASCII(key)
	prefix := strings.TrimSuffix(LowerASCII(table), f.suffix)
	for _, name := range f.Keys {
		glob, own := strings.CutPrefix(name, prefixMark)
		rest := key
		if own {
			var ok bool
			if rest, ok = strings.CutPrefix(key, prefix); !ok {
				continue
			}
		}
		if globMatch(glob, rest) {
			return true
		}
	}
	return false
}

// PostColumn returns the column that holds the post ID of a block with
// post types: its entry column, or a definitions block's form column.
func (f *Forms) PostColumn() string {
	if f.Role == FormDefinitions {
		return f.Form
	}
	return f.Entry
}

// displayMetas are the columns, by the suffix of their pack table, that
// hold a Gravity Forms form definition, whose json: rules read more than
// those of every other column: a PHP-serialized value too, as Gravity
// Forms wrote display_meta that way before version 1.8, and still reads it
// (R-021); and a value with a number at a field whose rule finds nothing
// to replace in one (email-list, emails-in-text, sender-name, or keep),
// which stays (Q-022 AC-01). Everywhere else, both are unreadable, but for
// a whole number under filler-or-id.
var displayMetas = map[string]string{"gf_form_meta": "display_meta", "gf_form_revisions": "display_meta"}

// IsDisplayMeta reports whether a column, compared without case, is one of
// displayMetas. For a table of a project's config with a longer suffix, ask
// the pack table that it takes (Taken).
func (t *Table) IsDisplayMeta(column string) bool {
	c, ok := displayMetas[t.suffix]
	return ok && c == strings.ToLower(column)
}

// ReadsPostType reports whether the block reads the rows or keys of a
// post of the type, compared in ASCII without case; every type for a
// block with no post types.
func (f *Forms) ReadsPostType(typ string) bool {
	return len(f.PostTypes) == 0 || slices.Contains(f.PostTypes, LowerASCII(typ))
}

// columns returns the columns that the block names, with their YAML
// keys, Value last.
func (f *Forms) columns() [][2]string {
	var out [][2]string
	for _, c := range [][2]string{
		{"form", f.Form}, {"entry", f.Entry}, {"user", f.User}, {"payment", f.Payment}, {"field", f.Field},
		{"input", f.Input}, {"value", f.Value},
	} {
		if c[1] != "" {
			out = append(out, c)
		}
	}
	return out
}

// reads reports whether the block reads a value: a column, or keys.
func (f *Forms) reads() bool { return f.Value != "" }

// label names the block in the config's replaced rules: forms <reader>
// <role>.
func (f *Forms) label() string { return "forms " + string(f.Reader) + " " + string(f.Role) }

// equal reports whether two blocks are the same block.
func (f *Forms) equal(o *Forms) bool {
	return f.Role == o.Role && f.Reader == o.Reader && f.Form == o.Form && f.Entry == o.Entry &&
		f.User == o.User && f.Payment == o.Payment && f.Field == o.Field && f.Input == o.Input && f.Value == o.Value &&
		slices.Equal(f.Keys, o.Keys) && slices.Equal(f.PostTypes, o.PostTypes) && maps.EqualFunc(f.types, o.types, func(a, b formType) bool {
		return a.rule == b.rule && maps.Equal(a.inputs, b.inputs)
	})
}

// meets reports whether two blocks of one table read one value: one
// value column, key names that can match one key, or, two blocks of one
// reader that read no value, the submitters of one table.
func (f *Forms) meets(o *Forms) bool {
	switch {
	case len(f.Keys) > 0 && len(o.Keys) > 0:
		for _, a := range f.Keys {
			for _, b := range o.Keys {
				if globsMeet(keyGlob(a), keyGlob(b)) {
					return true
				}
			}
		}
		return false
	case len(f.Keys) > 0 || len(o.Keys) > 0:
		return false
	case !f.reads() && !o.reads():
		return f.Reader == o.Reader
	}
	return f.Value == o.Value
}

// conflicts reports whether two blocks of one table cannot both be its
// blocks: they read one value, but for two entries blocks of different
// readers that read keys, whose readers tell their keys apart (Ninja
// Forms' _field_<digits> and Flamingo's _field_<name> in one postmeta).
func (f *Forms) conflicts(o *Forms) bool {
	if !f.meets(o) {
		return false
	}
	return f.Role != FormEntries || o.Role != FormEntries || len(f.Keys) == 0 || f.Reader == o.Reader
}

// formsFile is the YAML form of a forms block. A type's rule is a rule
// name or a map of inputs, so the types are decoded from their node.
type formsFile struct {
	Role      string    `yaml:"role"`
	Reader    string    `yaml:"reader"`
	Form      string    `yaml:"form"`
	Entry     string    `yaml:"entry"`
	User      string    `yaml:"user"`
	Payment   string    `yaml:"payment"`
	Field     string    `yaml:"field"`
	Input     string    `yaml:"input"`
	Value     string    `yaml:"value"`
	Keys      []string  `yaml:"keys"`
	PostTypes []string  `yaml:"post_types"`
	Types     yaml.Node `yaml:"types"`

	// cfg: the block's number in its project config's table, 0 for a
	// block of a pack, so that a load error names it there (F-71).
	cfg int
}

// newForms decodes a forms block on its own, its columns in lower case:
// a known role and reader that takes it; a value column or keys, but
// not both, or, for an entries block, neither with an entry column and
// a user or payment column; the columns that its reader needs; no column
// in two places;
// and types, a map that only an entries block that reads a value has.
func newForms(ff formsFile) (*Forms, error) {
	f := &Forms{
		cfg: ff.cfg, Role: FormRole(ff.Role), Reader: FormReader(ff.Reader),
		Form: strings.ToLower(ff.Form), Entry: strings.ToLower(ff.Entry), User: strings.ToLower(ff.User),
		Payment: strings.ToLower(ff.Payment), Field: strings.ToLower(ff.Field), Input: strings.ToLower(ff.Input), Value: strings.ToLower(ff.Value),
	}
	switch f.Role {
	case FormDefinitions, FormEntries:
	case "":
		return nil, fmt.Errorf("no role (%s or %s)", FormDefinitions, FormEntries)
	default:
		return nil, fmt.Errorf("unknown role %q", ff.Role)
	}
	roles, ok := formReaders[f.Reader]
	switch {
	case f.Reader == "":
		return nil, errors.New("no reader")
	case !ok:
		return nil, fmt.Errorf("unknown reader %q", ff.Reader)
	case !slices.Contains(roles, f.Role):
		return nil, fmt.Errorf("reader %s: no %s role, as its entries carry their types", f.Reader, f.Role)
	}
	seen := map[string]string{}
	for _, c := range f.columns() {
		if first, dup := seen[c[1]]; dup {
			return nil, fmt.Errorf("column %s is the %s and the %s column", c[1], first, c[0])
		}
		seen[c[1]] = c[0]
	}
	keyed := len(ff.Keys) > 0
	for i, name := range ff.Keys {
		lower := LowerASCII(name)
		glob, _ := strings.CutPrefix(lower, prefixMark)
		switch {
		case name == "":
			return nil, errors.New("keys: a key without a name")
		case strings.ContainsAny(glob, "{}"):
			return nil, fmt.Errorf("keys: %s: { and } only in a leading %s", name, prefixMark)
		case f.Role == FormDefinitions && lower != anyKey && (glob != lower || strings.Contains(glob, "*")):
			return nil, fmt.Errorf("keys: %s: a definition's key is named exactly, or * for every key", name)
		case slices.Contains(f.Keys, lower):
			return nil, fmt.Errorf("keys: %s is named twice", ff.Keys[i])
		}
		f.Keys = append(f.Keys, lower)
	}
	switch {
	case keyed && f.Value != "":
		return nil, fmt.Errorf("value %s beside keys: a block reads a column or the values of keys", ff.Value)
	case keyed || f.Value != "":
	case f.Role == FormDefinitions:
		return nil, errors.New("no value column or keys: a definitions block reads the definitions")
	case f.Entry == "" || f.User == "" && f.Payment == "":
		return nil, errors.New("no value column or keys: an entries block reads entry values, or names the entry column of its entries and their user or payment column")
	}
	if err := f.checkNeeds(keyed); err != nil {
		return nil, err
	}
	if err := f.setPostTypes(ff.PostTypes); err != nil {
		return nil, err
	}
	reads := keyed || f.Value != ""
	switch {
	case ff.Types.Kind == 0:
		if f.Role == FormEntries && reads {
			return nil, errors.New("no types: an entries block maps the field types to rules")
		}
		return f, nil
	case f.Role == FormDefinitions:
		return nil, withLine(ff.Types.Line, errors.New("types: only an entries block maps types, a definitions block keeps its rows"))
	case !reads:
		return nil, withLine(ff.Types.Line, errors.New("types: a block that reads no value maps no types"))
	}
	types, err := formTypes(&ff.Types)
	if err != nil {
		return nil, withLine(ff.Types.Line, fmt.Errorf("types: %w", err))
	}
	f.types = types
	return f, nil
}

// checkNeeds reports whether the block names the columns that its reader
// needs: Gravity Forms and Fluent Forms keep their fields per form, so a
// block of theirs that reads a value names its form column; a Ninja
// Forms definition names its field; a WPForms entry field row (field)
// names its form; an input is a field's; and a block that reads values
// finds a row's entry by its entry or by its payment, not both.
func (f *Forms) checkNeeds(keyed bool) error {
	reads := keyed || f.Value != ""
	switch {
	case reads && f.Payment != "" && f.Entry != "":
		return fmt.Errorf("payment %s beside entry %s: a block that reads values finds a row's entry by one of them", f.Payment, f.Entry)
	case f.Input != "" && f.Field == "":
		return fmt.Errorf("input %s without a field column", f.Input)
	case reads && f.Form == "" && (f.Reader == GravityForms || f.Reader == FluentForms):
		return fmt.Errorf("reader %s: no form column", f.Reader)
	case f.Reader == NinjaForms && f.Role == FormDefinitions && f.Field == "":
		return fmt.Errorf("reader %s: a definition names its field column", f.Reader)
	case f.Reader == WPForms && f.Field != "" && f.Form == "":
		return fmt.Errorf("reader %s: field %s without a form column", f.Reader, f.Field)
	case f.Role == FormDefinitions && (f.Entry != "" || f.User != "" || f.Payment != ""):
		return errors.New("a definitions block names no entry, user, or payment column")
	}
	return nil
}

// setPostTypes sets the post types of the block (M-008 D-25): each named
// once, not empty; only on a block that reads keys or no value (the
// posts of a postmeta table, or the submitters of a posts table), and
// with its post column.
func (f *Forms) setPostTypes(types []string) error {
	if len(types) == 0 {
		return nil
	}
	switch {
	case f.Value != "" && len(f.Keys) == 0:
		return errors.New("post_types: only on a block that reads keys or no value")
	case f.PostColumn() == "" && f.Role == FormDefinitions:
		return errors.New("post_types: no form column, the post ID of each definition")
	case f.PostColumn() == "":
		return errors.New("post_types: no entry column, the post ID of each entry")
	}
	for _, t := range types {
		lower := LowerASCII(t)
		switch {
		case t == "":
			return errors.New("post_types: a post type without a name")
		case slices.Contains(f.PostTypes, lower):
			return fmt.Errorf("post_types: %s is named twice", t)
		}
		f.PostTypes = append(f.PostTypes, lower)
	}
	return nil
}

// formTypes decodes the types of an entries block: a map from a field
// type, not empty and not *, to a rule or an address part, or to a map
// from an input to one, * ruling the inputs that it does not name. Type
// and input names compare in ASCII without case.
func formTypes(n *yaml.Node) (map[string]formType, error) {
	if n.Kind != yaml.MappingNode || len(n.Content) == 0 {
		return nil, errors.New("a map of field types to rules")
	}
	out := make(map[string]formType, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		name, v := n.Content[i], n.Content[i+1]
		low := LowerASCII(name.Value)
		switch name.Value {
		case "":
			return nil, errors.New("a type without a name")
		case anyInput:
			return nil, withLine(name.Line, errors.New("type *: a type is named as its plugin names it; a type that the map does not name is filler"))
		}
		if _, dup := out[low]; dup {
			return nil, withLine(name.Line, fmt.Errorf("type %s is named twice", name.Value))
		}
		if v.Kind == yaml.ScalarNode {
			r, err := formRule(v)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name.Value, err)
			}
			out[low] = formType{rule: r}
			continue
		}
		if v.Kind != yaml.MappingNode || len(v.Content) == 0 {
			return nil, withLine(v.Line, fmt.Errorf("%s: a rule, or a map of its inputs to rules", name.Value))
		}
		if len(v.Content) == 2 && v.Content[0].Value == string(Literal) && !isFormRule(v.Content[1]) {
			// The literal rule's map, {value: <text>}: no type takes it,
			// and the error quotes no text of it (M-007 D-07). A map whose
			// one input is value, WPForms' input name, with a rule of a
			// field type, is a map of inputs (F-115).
			return nil, withLine(v.Line, fmt.Errorf("%s: the literal rule is no rule of a field type", name.Value))
		}
		inputs := make(map[string]Rule, len(v.Content)/2)
		for j := 0; j+1 < len(v.Content); j += 2 {
			in, rv := v.Content[j], v.Content[j+1]
			lowIn := LowerASCII(in.Value)
			if in.Value == "" {
				return nil, withLine(in.Line, fmt.Errorf("%s: an input without a name", name.Value))
			}
			if _, dup := inputs[lowIn]; dup {
				return nil, withLine(in.Line, fmt.Errorf("%s: input %s is named twice", name.Value, in.Value))
			}
			if rv.Kind != yaml.ScalarNode {
				return nil, withLine(rv.Line, fmt.Errorf("%s: input %s: not a rule", name.Value, in.Value))
			}
			r, err := formRule(rv)
			if err != nil {
				return nil, fmt.Errorf("%s: input %s: %w", name.Value, in.Value, err)
			}
			inputs[lowIn] = r
		}
		out[low] = formType{inputs: inputs}
	}
	return out, nil
}

// isFormRule reports whether n is the rule of a field type or input,
// which formRule decodes.
func isFormRule(n *yaml.Node) bool {
	if n.Kind != yaml.ScalarNode {
		return false
	}
	_, err := formRule(n)
	return err == nil
}

// formRule decodes the rule of a field type or input: a column rule of
// the fixed list, or the address part country or state.
func formRule(n *yaml.Node) (Rule, error) {
	r := Rule(n.Value)
	if r == FormCountry || r == FormState {
		return r, nil
	}
	if err := checkRule(r); err != nil {
		return "", withLine(n.Line, err)
	}
	if r == EmailSlug {
		return "", withLine(n.Line, errNotColumn)
	}
	if r == SenderName {
		return "", withLine(n.Line, fmt.Errorf("%s: a notification setting's rule, not a field type's", SenderName))
	}
	return r, nil
}

// FormPostTypes returns the post types that the forms blocks of the
// pack's tables name (M-008 D-25), each once, in ASCII lower case: the
// run reads the type of each post of those types.
func (p *Pack) FormPostTypes() []string {
	var out []string
	for _, t := range p.tables {
		for _, f := range t.forms {
			for _, typ := range f.PostTypes {
				if !slices.Contains(out, typ) {
					out = append(out, typ)
				}
			}
		}
	}
	return out
}

// Suffix returns the table's suffix, in lower case.
func (t *Table) Suffix() string { return t.suffix }

// Forms returns the forms blocks of the table (M-008 D-05), in the order
// of the packs and of each pack's list; none for a table without one.
func (t *Table) Forms() []Forms {
	out := make([]Forms, len(t.forms))
	for i, f := range t.forms {
		out[i] = *f
	}
	return out
}

// EntryKeys reports whether the table is an entry table: a table of
// keys whose every row is part of a form entry, as an entries block
// reads every key of it (keys: ["*"]), of any post (no post_types). A
// table that holds the entries among other rows, such as postmeta, is
// none. The report names the key rules that removed rows of an entry
// table (Q-022 D-10).
func (t *Table) EntryKeys() bool {
	return slices.ContainsFunc(t.forms, func(f *Forms) bool {
		return f.Role == FormEntries && len(f.PostTypes) == 0 && slices.Contains(f.Keys, anyKey)
	})
}

// decodeForms decodes the forms blocks of a table, each on its own
// (newForms); an error names the block by its number in the table's
// list.
func decodeForms(suffix string, files []formsFile) ([]*Forms, error) {
	out := make([]*Forms, len(files))
	for i, ff := range files {
		f, err := newForms(ff)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", suffix, formsNumber(ff.cfg, i), err)
		}
		out[i] = f
	}
	return out, nil
}

// addForms adds the decoded forms blocks of a table, checked against its
// other rules (M-008 D-05): keys only in a table of keys, reading
// its value column, which a block names by its keys only; each column
// that a block names a match column, whose column rule, if any, is
// keep, but an entries block's value column, whose rule, if any, rules
// the fields of its value (the strings that no field of the reader
// takes), and a definitions block's, whose rule can also be json:, the
// fields that do not stay (Q-022 D-05); no when block or address names
// such a column; a key of a definitions block has no key rule other than
// keep; and no two blocks that read one value (conflicts). Each error
// names the block by its number in the table's list.
func (t *Table) addForms(suffix string, blocks []*Forms) error {
	for i, f := range blocks {
		fail := func(err error) error { return fmt.Errorf("%s: %s: %w", suffix, formsNumber(f.cfg, i), err) }
		f.suffix = t.suffix
		switch {
		case len(f.Keys) > 0 && t.keys == nil:
			return fail(errors.New("keys: only in a table of keys"))
		case len(f.Keys) > 0:
			f.Value = t.keys.value
		case t.keys != nil && f.Value != "" && (f.Value == t.keys.value || f.Value == t.keys.key):
			return fail(fmt.Errorf("value %s: a column of the table's keys; name the keys that the block reads", f.Value))
		}
		for _, c := range f.columns() {
			if !slices.Contains(t.match, c[1]) {
				return fail(fmt.Errorf("%s column %s is not a match column", c[0], c[1]))
			}
			r, ok := t.rules[c[1]]
			switch {
			case !ok || r.Rule == Keep:
			case c[0] == "value" && f.Role == FormEntries && r.Fields != nil:
			case c[0] == "value" && f.Role == FormEntries:
				return fail(fmt.Errorf("value column %s: its column rule is none or the fields of its value (serialized: or json:), as the block rules it", c[1]))
			case c[0] == "value" && r.Fields != nil && r.JSON:
			case c[0] == "value":
				return fail(fmt.Errorf("value column %s: its column rule is keep or the fields of its value (json:), as the block keeps its definitions", c[1]))
			default:
				return fail(fmt.Errorf("%s column %s: its column rule must be keep, as the block reads it", c[0], c[1]))
			}
			for _, b := range t.whens {
				if _, ok := b.cols[c[1]]; ok {
					return fail(fmt.Errorf("%s column %s: %s rules it, which the block reads", c[0], c[1], b.label))
				}
			}
			if fields(t.addresses)[c[1]] {
				return fail(fmt.Errorf("%s column %s: an address names it, which the block reads", c[0], c[1]))
			}
		}
		if f.Role == FormDefinitions {
			for _, k := range f.Keys {
				if r, ok := t.keys.Rule(t.suffix, k); ok && (r.Rule != Keep || r.Fields != nil) {
					return fail(fmt.Errorf("key %s: its key rule must be keep, as the block keeps its definitions", k))
				}
				if k != anyKey {
					continue
				}
				// Every key is a definition (D-31): every key rule keeps.
				for _, r := range t.keys.all() {
					if r.Rule != Keep || r.Fields != nil {
						return fail(fmt.Errorf("keys: %s: every key rule of the table must be keep, as the block keeps every key", anyKey))
					}
				}
			}
		}
		for j, o := range t.forms {
			switch {
			case !o.conflicts(f):
			case o.cfg == 0 && f.cfg == 0:
				return fail(fmt.Errorf("forms %d and %d read one value", j+1, i+1))
			default:
				return fail(fmt.Errorf("%s and %s read one value", formsNumber(o.cfg, j), formsNumber(f.cfg, i)))
			}
		}
		t.forms = append(t.forms, f)
	}
	return nil
}

// formKeysTaken lists in ov each forms block of blocks, the merged blocks
// of a table, whose keys a key rule of rules, the config's, can match:
// the config's rule takes such a key from the block (M-006 D-02, M-008
// F-18), listed as forms <reader> <role> for key <name>.
func formKeysTaken(blocks []formsFile, rules map[string]yaml.Node, ov *replaced) {
	for name := range rules {
		for _, b := range blocks {
			f, err := newForms(b)
			if err != nil {
				continue
			}
			if slices.ContainsFunc(f.Keys, func(k string) bool { return globsMeet(keyGlob(k), keyGlob(name)) }) {
				ov.add(f.label() + " for key " + name)
			}
		}
	}
}

// formsNumber names a forms block in a load error: by its number in its
// project config's table (cfg), else by its number i+1 in the table's
// list.
func formsNumber(cfg, i int) string {
	if cfg > 0 {
		return fmt.Sprintf("config forms %d", cfg)
	}
	return fmt.Sprintf("forms %d", i+1)
}

// mergeForms returns the forms blocks of base, a table of an earlier
// pack, with those of add, a table of a later pack with its suffix: a
// block of add equal to one of base's once, every other after base's,
// for newTable to check against them. With ov, add is the config's
// table (M-006 D-02): each of its blocks replaces each block of base
// that conflicts with it, listed as forms <reader> <role>. A block that
// cannot be decoded is newTable's to report.
func mergeForms(base, add []formsFile, ov *replaced) []formsFile {
	out := slices.Clone(base)
	for j, a := range add {
		if ov != nil {
			a.cfg = j + 1
		}
		fa, err := newForms(a)
		if err != nil {
			out = append(out, a)
			continue
		}
		same := false
		kept := out[:0:0]
		for _, b := range out {
			fb, err := newForms(b)
			switch {
			case err != nil:
			case fa.equal(fb):
				same = true
			case ov != nil && fa.conflicts(fb):
				ov.add(fb.label())
				continue
			}
			kept = append(kept, b)
		}
		out = kept
		if !same {
			out = append(out, a)
		}
	}
	return out
}
