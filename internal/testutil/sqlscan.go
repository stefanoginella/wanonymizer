package testutil

// OpenAtEnd scans a SQL text as MySQL reads it and returns what is still
// open at its end: "" when the text ends outside any string, quoted
// name, or comment, else the name of the open construct. A run that
// fails must end its output outside them (M-002 AC-04), or the line that
// makes the import fail would be read as part of a value.
func OpenAtEnd(sql []byte) string {
	const (
		normal = iota
		single
		double
		backtick
		lineComment
		blockComment
	)
	state := normal
	for i := 0; i < len(sql); i++ {
		c := sql[i]
		switch state {
		case normal:
			switch {
			case c == '\'':
				state = single
			case c == '"':
				state = double
			case c == '`':
				state = backtick
			case c == '#':
				state = lineComment
			case c == '-' && i+1 < len(sql) && sql[i+1] == '-' &&
				(i+2 == len(sql) || isSpace(sql[i+2])):
				state = lineComment
				i++
			case c == '/' && i+1 < len(sql) && sql[i+1] == '*':
				state = blockComment
				i++
			}
		case single, double:
			quote := byte('\'')
			if state == double {
				quote = '"'
			}
			switch c {
			case '\\':
				i++
			case quote:
				state = normal
			}
		case backtick:
			if c == '`' {
				state = normal
			}
		case lineComment:
			if c == '\n' {
				state = normal
			}
		case blockComment:
			if c == '*' && i+1 < len(sql) && sql[i+1] == '/' {
				state = normal
				i++
			}
		}
	}
	switch state {
	case single:
		return "a single-quoted string"
	case double:
		return "a double-quoted string"
	case backtick:
		return "a quoted name"
	case lineComment:
		return "a line comment"
	case blockComment:
		return "a block comment"
	}
	return ""
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}
