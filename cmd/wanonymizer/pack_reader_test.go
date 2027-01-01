package main_test

import (
	"strings"
	"testing"
)

// This reader knows the part of YAML that a pack needs: lists and maps by
// their indent, and lists and maps in brackets, also over several lines. It
// shares no code with the loader of the program. It returns a text, a []any,
// or a map[string]any, and stops the test at a form that it does not know.

func readPack(t *testing.T, text string) map[string]any {
	t.Helper()
	r := packReader{t: t}
	for line := range strings.Lines(text) {
		line = withoutComment(line)
		content := strings.TrimLeft(line, " ")
		if content == "" || content == "---" {
			continue
		}
		if last := len(r.lines) - 1; last >= 0 && openBrackets(r.lines[last].text) > 0 {
			r.lines[last].text += " " + content
			continue
		}
		r.lines = append(r.lines, packLine{len(line) - len(content), content})
	}
	if len(r.lines) == 0 {
		t.Fatal("the pack is empty")
	}
	pack, ok := r.block(r.lines[0].indent).(map[string]any)
	if !ok || r.at < len(r.lines) {
		t.Fatal("cannot read the pack")
	}
	return pack
}

type packLine struct {
	indent int
	text   string
}

type packReader struct {
	t     *testing.T
	lines []packLine
	at    int
}

// outside calls a function for each sign that is not in quotes, and stops
// when it returns false.
func outside(text string, visit func(at int, sign byte) bool) {
	quote := byte(0)
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case quote != 0:
			if c == '\\' && quote == '"' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"', c == '\'':
			quote = c
		case !visit(i, c):
			return
		}
	}
}

func withoutComment(line string) string {
	line = strings.TrimRight(line, " \t\r\n")
	outside(line, func(at int, sign byte) bool {
		if sign == '#' && (at == 0 || line[at-1] == ' ') {
			line = strings.TrimRight(line[:at], " ")
			return false
		}
		return true
	})
	return line
}

func openBrackets(text string) int {
	open := 0
	outside(text, func(_ int, sign byte) bool {
		switch sign {
		case '[', '{':
			open++
		case ']', '}':
			open--
		}
		return true
	})
	return open
}

// block reads the lines with this indent, and all that is below them.
func (r *packReader) block(indent int) any {
	r.t.Helper()
	if isItem(r.lines[r.at].text) {
		var list []any
		for r.at < len(r.lines) && r.lines[r.at].indent == indent && isItem(r.lines[r.at].text) {
			line := &r.lines[r.at]
			rest := strings.TrimLeft(line.text[1:], " ")
			if _, _, isMap := splitKey(rest); isMap && openBracketAtStart(rest) == 0 {
				line.indent += len(line.text) - len(rest)
				line.text = rest
				list = append(list, r.block(line.indent))
				continue
			}
			r.at++
			list = append(list, r.inline(rest))
		}
		return list
	}
	pairs := map[string]any{}
	for r.at < len(r.lines) && r.lines[r.at].indent == indent && !isItem(r.lines[r.at].text) {
		key, rest, ok := splitKey(r.lines[r.at].text)
		if !ok {
			r.t.Fatalf("cannot read the line %q of the pack", r.lines[r.at].text)
		}
		r.at++
		switch {
		case rest != "":
			pairs[key] = r.inline(rest)
		case r.at < len(r.lines) && (r.lines[r.at].indent > indent || r.lines[r.at].indent == indent && isItem(r.lines[r.at].text)):
			pairs[key] = r.block(r.lines[r.at].indent)
		default:
			pairs[key] = ""
		}
	}
	return pairs
}

func isItem(text string) bool { return text == "-" || strings.HasPrefix(text, "- ") }

func openBracketAtStart(text string) int { return strings.IndexAny(text[:min(1, len(text))], "[{") + 1 }

// splitKey splits "key: value" at the first colon that has a space or
// nothing behind it.
func splitKey(text string) (key, value string, ok bool) {
	outside(text, func(at int, sign byte) bool {
		if sign == ':' && (at == len(text)-1 || text[at+1] == ' ') {
			key, value, ok = unquote(text[:at]), strings.TrimSpace(text[at+1:]), true
			return false
		}
		return true
	})
	return key, value, ok
}

func unquote(text string) string {
	text = strings.TrimSpace(text)
	if len(text) >= 2 && (text[0] == '"' || text[0] == '\'') && text[len(text)-1] == text[0] {
		return text[1 : len(text)-1]
	}
	return text
}

// inline reads a text, or a list or map in brackets.
func (r *packReader) inline(text string) any {
	r.t.Helper()
	if openBracketAtStart(text) == 0 {
		return unquote(text)
	}
	if openBrackets(text) != 0 || !strings.ContainsAny(text[len(text)-1:], "]}") {
		r.t.Fatalf("cannot read %q in the pack", text)
	}
	var parts []string
	inner, from, open := text[1:len(text)-1], 0, 0
	outside(inner, func(at int, sign byte) bool {
		switch sign {
		case '[', '{':
			open++
		case ']', '}':
			open--
		case ',':
			if open == 0 {
				parts = append(parts, inner[from:at])
				from = at + 1
			}
		}
		return true
	})
	if last := strings.TrimSpace(inner[from:]); last != "" {
		parts = append(parts, last)
	}
	if text[0] == '[' {
		var list []any
		for _, part := range parts {
			list = append(list, r.inline(strings.TrimSpace(part)))
		}
		return list
	}
	pairs := map[string]any{}
	for _, part := range parts {
		key, value, ok := splitKey(strings.TrimSpace(part))
		if !ok {
			r.t.Fatalf("cannot read %q in the pack", part)
		}
		pairs[key] = r.inline(value)
	}
	return pairs
}
