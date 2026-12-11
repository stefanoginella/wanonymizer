package dump

// Decode returns the bytes that a literal token stands for: a string
// without its introducer, quotes, and escapes; the bytes of a hex or a
// bit literal; and a number's text. It returns nil for NULL and for
// every other token. A value is decoded only when a caller asks for it.
func (t Token) Decode() []byte { return decode(t.Type, t.Raw) }

// Empty reports whether a literal token stands for no bytes: an empty
// string, hex, or bit literal, with or without an introducer. Unlike
// Decode, it reads no more than the token's ends, so a long value is
// not copied to tell.
func (t Token) Empty() bool {
	raw := skipIntroducer(t.Raw)
	switch t.Type {
	case TokString:
		return len(raw) == 2
	case TokHex, TokBit:
		return len(raw) == 3 && raw[1] == '\''
	}
	return false
}

func decode(t TokenType, raw []byte) []byte {
	switch t {
	case TokString, TokNumber, TokHex, TokBit:
	default:
		return nil
	}
	raw = skipIntroducer(raw)
	switch t {
	case TokString:
		return unescape(raw[1:len(raw)-1], raw[0])
	case TokHex:
		return hexBytes(literalDigits(raw))
	case TokBit:
		return bitBytes(literalDigits(raw))
	}
	return append([]byte(nil), raw...)
}

// Charset returns the charset that the server reads a row value token's
// literal in, as far as the run writes the letters of a name in it
// (M-010 D-03): its _charset introducer's (_utf8mb4, _utf8mb3, and
// _utf8 are CharsetUTF8, _latin1 CharsetLatin1, any other, such as
// _ascii or _binary, CharsetOther), or conn, the statement's connection
// charset, for a token without one.
func (t Token) Charset(conn Charset) Charset {
	if len(t.Raw) == 0 || t.Raw[0] != '_' {
		return conn
	}
	i := 1
	for i < len(t.Raw) && isIdent(t.Raw[i]) {
		i++
	}
	return charsetOf(&setValue{text: string(t.Raw[1:i])})
}

// skipIntroducer returns raw without a leading _charset introducer and
// the spaces after it.
func skipIntroducer(raw []byte) []byte {
	if len(raw) == 0 || raw[0] != '_' {
		return raw
	}
	i := 0
	for i < len(raw) && isIdent(raw[i]) {
		i++
	}
	for i < len(raw) && isSpace(raw[i]) {
		i++
	}
	return raw[i:]
}

// literalDigits returns the digits of 0x…, 0b…, X'…', or b'…'.
func literalDigits(raw []byte) []byte {
	if raw[0] == '0' {
		return raw[2:]
	}
	return raw[2 : len(raw)-1]
}

// unescape undoes the escapes of a string body in quote q as MySQL
// reads them: \0 \b \n \r \t \Z, \% and \_ kept with their backslash,
// any other escaped byte as itself, and a doubled quote as one.
func unescape(s []byte, q byte) []byte {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s):
			i++
			c = s[i]
			switch c {
			case '0':
				c = 0
			case 'b':
				c = '\b'
			case 'n':
				c = '\n'
			case 'r':
				c = '\r'
			case 't':
				c = '\t'
			case 'Z':
				c = 0x1a
			case '%', '_':
				out = append(out, '\\')
			}
		case c == q && i+1 < len(s) && s[i+1] == q:
			i++
		}
		out = append(out, c)
	}
	return out
}

// appendQuoted appends v to dst as a single-quoted string, with the
// backslash escapes that mysqldump writes: \0 \n \r \\ \' \" \Z. Every
// other byte is written as it is, so unescape gives v back.
func appendQuoted(dst, v []byte) []byte {
	dst = append(dst, '\'')
	for _, c := range v {
		switch c {
		case 0:
			dst = append(dst, '\\', '0')
		case '\n':
			dst = append(dst, '\\', 'n')
		case '\r':
			dst = append(dst, '\\', 'r')
		case '\\', '\'', '"':
			dst = append(dst, '\\', c)
		case 0x1a:
			dst = append(dst, '\\', 'Z')
		default:
			dst = append(dst, c)
		}
	}
	return append(dst, '\'')
}

// hexBytes decodes hex digits, with a 0 before an odd count.
func hexBytes(d []byte) []byte {
	out := make([]byte, (len(d)+1)/2)
	j := len(out) - 1
	for i := len(d) - 1; i >= 0; i -= 2 {
		b := nibble(d[i])
		if i > 0 {
			b |= nibble(d[i-1]) << 4
		}
		out[j] = b
		j--
	}
	return out
}

func nibble(c byte) byte {
	if isDigit(c) {
		return c - '0'
	}
	return c | 0x20 - 'a' + 10
}

// bitBytes decodes bits into the fewest bytes that hold them.
func bitBytes(d []byte) []byte {
	out := make([]byte, (len(d)+7)/8)
	for i := range d {
		pos := len(d) - 1 - i // the bit's place from the right
		if d[i] == '1' {
			out[len(out)-1-pos/8] |= 1 << (pos % 8)
		}
	}
	return out
}
