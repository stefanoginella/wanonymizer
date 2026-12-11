package dump_test

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// F-20, M-004.AC-01 (supersedes M-003.AC-08), M-002.AC-04 (risk: a rewritten value breaks the
// dump): the tokenizer's branches that the dump tools' forms reach, each
// with the input that tells it from its neighbour.

// mustStop reads input and returns its stop, failing when it reads to
// its end.
func mustStop(t *testing.T, input string) *dump.Error {
	t.Helper()
	res := readAll(t, []byte(input))
	var e *dump.Error
	if !errors.As(res.err, &e) {
		t.Fatalf("error = %v, want a stop on %q", res.err, input)
	}
	return e
}

func TestLexerReadsTheFormsAroundItsBranches(t *testing.T) {
	// Each input reads to its end, its tokens give back every byte, and
	// its statements have these kinds.
	for _, c := range []struct {
		name, input string
		kinds       []string
	}{
		// lexer.go: -- is a comment only before a space or a control byte.
		{"-- before a non-space is two minuses", "SET @a = 5--1;\n", []string{"SET"}},
		{"-- before a tab is a comment", "SET @a = 1;\n--\tc;\nSET @b = 2;\n", []string{"SET", "SET"}},
		{"-- at a line end is a comment", "--\nSET @a = 1;\n", []string{"SET"}},
		// lexer.go: a dump that ends in a line comment without a line end.
		{"a -- comment at the end without a line end", "SET @a = 1;\n-- Dump completed", []string{"SET"}},
		{"a # comment at the end without a line end", "SET @a = 1;\n# end", []string{"SET"}},
		// lexer.go: /*M! is MariaDB's executable comment; its sandbox line
		// is a comment.
		{"the sandbox line", "/*M!999999\\- enable the sandbox mode */ \nSET @a = 1;\n", []string{"SET"}},
		{"a /*M! comment", "/*M!100100 SET @a = 1 */;\n", []string{"SET"}},
		// reader.go: DELIMITER with one field of plain characters.
		{"DELIMITER |", "DELIMITER |\nSET @a = 1|\nDELIMITER ;\n", []string{"SET"}},
		{"DELIMITER with CRLF", "DELIMITER ;;\r\nSET @a = 1;;\r\nDELIMITER ;\r\n", []string{"SET"}},
		// reader.go: the paren depth of a SET value.
		{"a charset compared inside a call", "SET @a = CONCAT('x', character_set_client = 'sjis');\n", []string{"SET"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := mustRead(t, []byte(c.input))
			if got := statementKinds(res.tokens); !reflect.DeepEqual(got, c.kinds) {
				t.Errorf("statement kinds %q, want %q", got, c.kinds)
			}
		})
	}
}

func TestLexerStopsOnTheFormsAroundItsBranches(t *testing.T) {
	for _, c := range []struct {
		name, input, kind, reason string
	}{
		// lexer.go: /*M! opens a conditional comment, read as code.
		{"a charset in a /*M! comment", "/*M!100100 SET NAMES sjis */;\n", "SET NAMES", "the charset sjis can hold a backslash byte inside a character"},
		// reader.go: a conditional comment in an INSERT's head.
		{"a conditional comment in an INSERT head", "INSERT /*!40000 IGNORE */ INTO `t` VALUES (1);\n", "INSERT", "an INSERT with a conditional comment"},
		{"a conditional comment before VALUES", "INSERT INTO `t` /*!40000 VALUES */ (1);\n", "INSERT", "an INSERT with a conditional comment"},
		// reader.go: the paren depth and := of a SET.
		{"a charset after a value in parentheses", "SET @a = (1), character_set_client = sjis;\n", "SET", "the charset sjis can hold a backslash byte inside a character"},
		{"SET CHARSET", "SET CHARSET gbk;\n", "SET CHARSET", "the charset gbk can hold a backslash byte inside a character"},
		{"a charset set with :=", "SET character_set_client := big5;\n", "SET", "the charset big5 can hold a backslash byte inside a character"},
		// reader.go: a literal after VALUES(col) in an update clause.
		{"a literal after VALUES(col)", "INSERT INTO `t` (`a`) VALUES (1) ON DUPLICATE KEY UPDATE `a` = VALUES(`a`) + 1;\n",
			"INSERT", "a literal value in its ON DUPLICATE KEY UPDATE clause"},
		{"a string after VALUES(col)", "INSERT INTO `t` (`a`) VALUES (1) ON DUPLICATE KEY UPDATE `a` = VALUES(`a`) 'rcnry';\n",
			"INSERT", "a literal value in its ON DUPLICATE KEY UPDATE clause"},
		// reader.go: CREATE TABLE ... TABLE and ... VALUES copy rows.
		{"CREATE TABLE ... TABLE", "CREATE TABLE `c` (`a` int) TABLE `wp_users`;\n", "CREATE TABLE",
			"a CREATE TABLE ... SELECT copies rows that the run cannot see"},
		{"CREATE TABLE ... VALUES", "CREATE TABLE `c` (`a` int) VALUES ROW('rcnry');\n", "CREATE TABLE",
			"a CREATE TABLE ... SELECT copies rows that the run cannot see"},
		// reader.go: a DELIMITER that holds or starts a comment bound, or
		// more than one field.
		{"DELIMITER /*", "DELIMITER /*\n", "DELIMITER", "a DELIMITER line without one delimiter of plain characters"},
		{"DELIMITER */", "DELIMITER */\n", "DELIMITER", "a DELIMITER line without one delimiter of plain characters"},
		{"DELIMITER --", "DELIMITER --\n", "DELIMITER", "a DELIMITER line without one delimiter of plain characters"},
		{"DELIMITER /", "DELIMITER /\n", "DELIMITER", "a DELIMITER line without one delimiter of plain characters"},
		{"DELIMITER -", "DELIMITER -\n", "DELIMITER", "a DELIMITER line without one delimiter of plain characters"},
		{"DELIMITER with two fields", "DELIMITER ;; $$\n", "DELIMITER", "a DELIMITER line without one delimiter of plain characters"},
		// lexer.go: a backslash outside a string.
		{"a backslash in a statement", "SET @a = 1 \\G\n;\n", "SET", "a backslash outside a string"},
		{"a backslash command", "\\! rcnry\n", "statement", "a backslash outside a string"},
		// lexer.go: a comment, or another conditional comment, inside a
		// conditional comment.
		{"a comment inside a conditional comment", "/*!40101 SET @a = /* rcnry */ 1 */;\n", "SET", "a comment inside a conditional comment"},
		{"a nested conditional comment", "/*!40101 SET @a = /*!40101 1 */ */;\n", "SET", "a conditional comment inside another"},
		// lexer.go: a minus before hex or bit is no literal.
		{"signed hex", "INSERT INTO `t` VALUES (-0x41);\n", "INSERT", "a row value that is not a literal"},
		{"signed bits", "INSERT INTO `t` VALUES (-0b1);\n", "INSERT", "a row value that is not a literal"},
		// The no-value check on the hex and bit literal errors.
		{"a canary in a bad X''", "INSERT INTO `t` VALUES (X'rcnry');\n", "INSERT",
			"a hex literal with an odd number of digits or a byte that is not a hex digit"},
		{"a canary in a bad b''", "INSERT INTO `t` VALUES (b'rcnry');\n", "INSERT", "a bit literal with a byte other than 0 and 1"},
		{"a canary after 0x", "INSERT INTO `t` VALUES (0xrcnry);\n", "INSERT", "a row value that is not a literal"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := mustStop(t, c.input)
			if e.Kind != c.kind || e.Reason != c.reason {
				t.Errorf("stop kind %q reason %q, want kind %q reason %q", e.Kind, e.Reason, c.kind, c.reason)
			}
			if strings.Contains(strings.ToLower(e.Error()), canary) {
				t.Errorf("error %q holds a value of the dump", e.Error())
			}
		})
	}
}

// F-20: hex digits in upper case read and decode, in 0x… and X'…'.
func TestLexerReadsHexDigitsInAnyCase(t *testing.T) {
	for lit, want := range map[string][]byte{
		"0xAbCd":      {0xab, 0xcd},
		"X'7F0A'":     {0x7f, 0x0a},
		"x'fFeE'":     {0xff, 0xee},
		"_binary 0XA": nil, // 0X is not a hex prefix
	} {
		t.Run(lit, func(t *testing.T) {
			res := readAll(t, []byte("INSERT INTO t VALUES ("+lit+");"))
			if want == nil {
				if res.err == nil {
					t.Fatalf("read %q, want a stop", lit)
				}
				return
			}
			if res.err != nil {
				t.Fatalf("read: %v", res.err)
			}
			for _, tok := range res.tokens {
				if tok.Column == 0 {
					if tok.Type != dump.TokHex || !bytes.Equal(tok.Decode(), want) {
						t.Errorf("value type %d decodes to %x, want hex %x", tok.Type, tok.Decode(), want)
					}
					return
				}
			}
			t.Fatal("no row value")
		})
	}
}

// F-20: a /* */ comment whose */ straddles two reads of the 64 KB read
// buffer ends at its */.
func TestLexerEndsACommentWhoseEndStraddlesTheReadBuffer(t *testing.T) {
	const buffer = 64 << 10
	for _, star := range []int{buffer - 1, buffer, buffer - 2} {
		pad := strings.Repeat("x", star-len("/*"))
		input := "/*" + pad + "*/\nSET @a = 1;\n"
		res := mustRead(t, []byte(input))
		if got := statementKinds(res.tokens); !reflect.DeepEqual(got, []string{"SET"}) {
			t.Errorf("* at byte %d: statement kinds %q, want [SET]", star, got)
		}
		if res.tokens[0].Type != dump.TokComment || len(res.tokens[0].Raw) != star+2 {
			t.Errorf("* at byte %d: first token type %d of %d bytes, want the comment of %d", star,
				res.tokens[0].Type, len(res.tokens[0].Raw), star+2)
		}
	}
}
