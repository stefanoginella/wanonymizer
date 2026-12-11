package dump_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// M-004.AC-01 (supersedes M-003.AC-08) property (risk: a rewritten value breaks the dump): on any
// input, the reader never panics and never loops; the tokens that it
// returns are a prefix of the input, and all of it when the read ends
// at io.EOF; it fails only with an *dump.Error; and each value decodes.
// The writer's round trip (T-03) builds on this.
func FuzzReaderReturnsEveryByteOfTheInput(f *testing.F) {
	addDumpSeeds(f)

	f.Fuzz(func(t *testing.T, input []byte) {
		r := dump.NewReader(bytes.NewReader(input), "fuzz.sql")
		var raw []byte
		for {
			tok, err := r.Next()
			if errors.Is(err, io.EOF) {
				if !bytes.Equal(raw, input) {
					t.Fatalf("at io.EOF the tokens' bytes differ from the input:\ninput  %q\ntokens %q", input, raw)
				}
				return
			}
			if err != nil {
				var e *dump.Error
				if !errors.As(err, &e) {
					t.Fatalf("error %v is not a *dump.Error", err)
				}
				if !bytes.HasPrefix(input, raw) {
					t.Fatalf("the tokens' bytes are not a prefix of the input:\ninput  %q\ntokens %q", input, raw)
				}
				return
			}
			if len(tok.Raw) == 0 {
				t.Fatalf("a token of type %d has no bytes", tok.Type)
			}
			if len(raw)+len(tok.Raw) > len(input) {
				t.Fatalf("the tokens hold more bytes than the input")
			}
			if tok.Column >= 0 {
				_ = tok.Decode()
			}
			raw = append(raw, tok.Raw...)
		}
	})
}

// addDumpSeeds adds the fixture dumps and the forms of R-003 as seeds.
func addDumpSeeds(f *testing.F) {
	f.Helper()
	paths, err := filepath.Glob(filepath.Join(fixtureDir, "*.sql"))
	if err != nil {
		f.Fatal(err)
	}
	for _, p := range paths {
		b, err := os.ReadFile(p) //nolint:gosec // G304: a fixture of the golden-dump tests
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
	}
	for _, s := range []string{
		stopBase,
		"INSERT INTO t VALUES (_binary 'a\\'b',0x0f,X'ff',b'1',-1.5e3,NULL,\"x\"\"y\");",
		"DELIMITER $$\nCREATE PROCEDURE p() BEGIN SELECT 1; END$$\nDELIMITER ;\n",
		"/*M!999999\\- enable the sandbox mode */ \n/*!40101 SET NAMES utf8mb4 */;\n",
		"CREATE TABLE t (`a` varchar(5) DEFAULT 'x', KEY (a)) ENGINE=InnoDB;\n",
		"INSERT INTO t (a) VALUES (1) ON DUPLICATE KEY UPDATE a = VALUES(a);",
	} {
		f.Add([]byte(s))
	}
}

// M-004.AC-01 (supersedes M-003.AC-08) property (risk: a rewritten value breaks the dump): any
// input that the reader reads to its end comes out of the output byte
// for byte when every token is kept.
func FuzzOutputCopiesAReadDumpByteForByte(f *testing.F) {
	addDumpSeeds(f)

	f.Fuzz(func(t *testing.T, input []byte) {
		var buf bytes.Buffer
		out, err := dump.CreateOutput("", "fuzz.sql", &buf)
		if err != nil {
			t.Fatal(err)
		}
		r := dump.NewReader(bytes.NewReader(input), "fuzz.sql")
		for {
			tok, err := r.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return // the reader does not read this input
			}
			if err := out.WriteToken(tok); err != nil {
				t.Fatal(err)
			}
		}
		if err := out.Commit(); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(buf.Bytes(), input) {
			t.Fatalf("the output differs from the input:\ninput  %q\noutput %q", input, buf.Bytes())
		}
	})
}

// replaceTemplate holds a string row value in the default delimiter and
// one in a DELIMITER ;; block; the round trip replaces both.
const replaceTemplate = "INSERT INTO `t` VALUES (1,'a');\n" +
	"DELIMITER ;;\nINSERT INTO `t` VALUES (2,'b');;\nDELIMITER ;\n"

// M-004.AC-01 (supersedes M-003.AC-08) property (risk: a rewritten value breaks the dump): a
// replaced value of any bytes, written in place of a row value, reads
// back as one string value that decodes to those bytes, and the rest of
// the dump reads as before.
func FuzzOutputReplacedValueDecodesToItself(f *testing.F) {
	for _, s := range []string{
		"",
		"maria.rossi.k7q2@example.com",
		"\x00\n\r\\'\"\x1a end",
		"\\0\\n\\%\\_\\b\\t''\"\"",
		"a);\nUPDATE t SET a = 1;;\n-- ",
		"/* */ /*!40101 */ # `x`",
		"\xff\xfe\x80caf\xc3\xa9",
	} {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, v []byte) {
		var buf bytes.Buffer
		out, err := dump.CreateOutput("", "fuzz.sql", &buf)
		if err != nil {
			t.Fatal(err)
		}
		r := dump.NewReader(strings.NewReader(replaceTemplate), "template.sql")
		var kept []byte // the template's bytes outside its string values
		for {
			tok, err := r.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if tok.Type == dump.TokString && tok.Column >= 0 {
				err = out.WriteValue(v)
			} else {
				kept = append(kept, tok.Raw...)
				err = out.WriteToken(tok)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		if err := out.Commit(); err != nil {
			t.Fatal(err)
		}

		r = dump.NewReader(bytes.NewReader(buf.Bytes()), "out.sql")
		var rest []byte
		values := 0
		for {
			tok, err := r.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatalf("the output does not read back: %v\noutput %q", err, buf.Bytes())
			}
			if tok.Column == 1 {
				values++
				if tok.Type != dump.TokString {
					t.Fatalf("the replaced value reads back as a token of type %d: %q", tok.Type, tok.Raw)
				}
				if got := tok.Decode(); !bytes.Equal(got, v) {
					t.Fatalf("the replaced value decodes to %q, want %q (written as %q)", got, v, tok.Raw)
				}
				continue
			}
			rest = append(rest, tok.Raw...)
		}
		if values != 2 {
			t.Fatalf("the output reads back with %d replaced values, want 2:\n%q", values, buf.Bytes())
		}
		if !bytes.Equal(rest, kept) {
			t.Fatalf("the bytes around the values changed:\nwant %q\ngot  %q", kept, rest)
		}
	})
}
