package main_test

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// This reader of PHP-serialized values shares no code with the program,
// because a shared defect would hide itself. TestPHPReadsEachChangedValue
// gives the same values to PHP.

// A leaf is a value inside a serialized value. Its path has the keys that
// lead to it, with a dot between them.
type leaf struct {
	path string
	keys string // the letter of the type of each key in the path
	kind byte   // the letter of its type, such as s for a text
	text string // without the quotes of a text; the class of an object
}

// leavesOf reads all of a serialized value, and returns the values in it that
// are no list and no object.
func leavesOf(value string, oneByte bool) ([]leaf, error) {
	parts, err := partsOf(value, oneByte)
	return slices.DeleteFunc(parts, func(part leaf) bool { return part.kind == 'a' || part.kind == 'O' }), err
}

// partsOf also returns each list and each object, before the values in it. In
// a table with a character set of one byte for each character, a length
// counts characters, because the dump has another character set than the
// table.
func partsOf(value string, oneByte bool) (parts []leaf, err error) {
	r := phpReader{rest: value, oneByte: oneByte}
	defer func() {
		switch reason := recover().(type) {
		case nil:
		case phpError:
			parts, err = nil, reason
		default:
			panic(reason)
		}
	}()
	r.value(nil, "")
	if r.rest != "" {
		r.fail("something stands behind the value")
	}
	return r.parts, nil
}

type phpReader struct {
	rest    string
	oneByte bool
	parts   []leaf
}

type phpError string

func (e phpError) Error() string { return string(e) }

func (r *phpReader) fail(reason string) { panic(phpError(fmt.Sprintf("%s: %.40q", reason, r.rest))) }

func (r *phpReader) skip(sign string) {
	rest, ok := strings.CutPrefix(r.rest, sign)
	if !ok {
		r.fail("want " + sign)
	}
	r.rest = rest
}

// until returns the text before a sign, and goes behind the sign.
func (r *phpReader) until(sign string) string {
	text, rest, ok := strings.Cut(r.rest, sign)
	if !ok {
		r.fail("want " + sign)
	}
	r.rest = rest
	return text
}

func (r *phpReader) number(text string) int {
	n, err := strconv.Atoi(text)
	if err != nil || n < 0 {
		r.fail("no number before this")
	}
	return n
}

// text reads a length, a text in quotes, and the sign behind it.
func (r *phpReader) text(behind string) string {
	length := r.number(r.until(":"))
	r.skip(`"`)
	at := min(length, len(r.rest))
	if r.oneByte {
		for at = 0; length > 0 && at < len(r.rest); length-- {
			_, size := utf8.DecodeRuneInString(r.rest[at:])
			at += size
		}
	}
	text := r.rest[:at]
	r.rest = r.rest[at:]
	r.skip(`"` + behind)
	return text
}

func (r *phpReader) value(path []string, keys string) {
	if len(r.rest) < 2 {
		r.fail("the value is cut")
	}
	kind := r.rest[0]
	r.rest = r.rest[1:]
	text := ""
	add := func() { r.parts = append(r.parts, leaf{strings.Join(path, "."), keys, kind, text}) }
	switch kind {
	case 'N':
		r.skip(";")
	case 'b', 'i', 'd', 'r', 'R':
		r.skip(":")
		text = r.until(";")
		if _, err := strconv.ParseFloat(text, 64); err != nil {
			r.fail("no number before this")
		}
	case 's', 'E':
		r.skip(":")
		text = r.text(";")
	case 'a', 'O':
		r.skip(":")
		if kind == 'O' {
			text = r.text(":")
		}
		add()
		for range r.number(r.until(":{")) {
			if !strings.HasPrefix(r.rest, "i:") && !strings.HasPrefix(r.rest, "s:") {
				r.fail("no key")
			}
			key := phpReader{rest: r.rest, oneByte: r.oneByte}
			key.value(nil, "")
			r.rest = key.rest
			r.value(append(slices.Clone(path), key.parts[0].text), keys+string(key.parts[0].kind))
		}
		r.skip("}")
		return
	default:
		r.fail("no known type before this")
	}
	add()
}

// A serialized is a value in the form that PHP writes.
type serialized string

// php writes a list with these keys and values, one after the other. Each is
// a text, a number, or a serialized value.
func php(pairs ...any) serialized {
	var list strings.Builder
	for _, part := range pairs {
		switch v := part.(type) {
		case string:
			fmt.Fprintf(&list, "s:%d:\"%s\";", len(v), v)
		case int:
			fmt.Fprintf(&list, "i:%d;", v)
		case serialized:
			list.WriteString(string(v))
		default:
			panic(fmt.Sprintf("php cannot write %T", v))
		}
	}
	return serialized(fmt.Sprintf("a:%d:{%s}", len(pairs)/2, list.String()))
}

// phpTexts writes a list of texts with the keys 0, 1, and so on.
func phpTexts(texts ...string) serialized {
	var pairs []any
	for i, text := range texts {
		pairs = append(pairs, i, text)
	}
	return php(pairs...)
}
