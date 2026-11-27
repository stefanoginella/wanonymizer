package dump_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// M-002.AC-01 property (risk: a rewritten value breaks the dump): on any
// input, the reader never panics and never loops; the tokens that it
// returns are a prefix of the input, and all of it when the read ends
// at io.EOF; it fails only with an *dump.Error; and each value decodes.
// The writer's round trip (T-03) builds on this.
func FuzzReaderReturnsEveryByteOfTheInput(f *testing.F) {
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
