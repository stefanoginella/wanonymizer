// These tests use one function of the package:
//
//	func Copy(w io.Writer, r io.Reader, rules Rules) (Report, error)
//
// It reads the text of a dump from r, which is not packed, and writes it to
// w. Rules says what changes in a table, and nil means that the run has no
// rules at all: then Copy writes each byte as it is, also the rows of each
// table. Report has what the command prints, such as the tables and other
// objects of the dump. A dump without a users table is no error here, because
// only the rules know that table.
package dump_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// shortDumps are texts with the signs that a reader can take for the end of
// a cell, a comment, or a statement.
var shortDumps = []string{
	"",
	"\n",
	"-- a comment with 'one quote and a ;\n",
	"# a comment with \"one quote\n",
	"/* a comment; with `one quote */\n",
	"/*!40101 SET NAMES utf8 */;\n/*M!100616 SET @a = 1 */;\n",
	"SET @a = 'a;b', @b = \"c;'d\";\n",
	"SET @a = 'it''s', @b = 'it\\'s', @c = '\\\\';\n",
	"CREATE TABLE `odd``;name` (\n  `a,(b` int COMMENT 'a ) and a ;'\n);\nINSERT INTO `odd``;name` VALUES (1);\n",
	"CREATE TABLE `t` (`a` text, `b` blob);\n" +
		"INSERT INTO `t` VALUES ('),(''\\'\\\\','');\n" +
		"INSERT IGNORE INTO `t` (`b`, `a`) VALUES (0x00ff, NULL), (X'6b', _binary '\\0\\Z\"'), (b'101', -1.5e3);\n" +
		"REPLACE INTO `t` VALUES\n('/* no comment */', '-- no comment'),\n('a',\t'b');\n",
	"CREATE TABLE `t` (`a` int);\n" +
		"INSERT INTO `t` (`a`) VALUES (1)\nON DUPLICATE KEY UPDATE `a` = VALUES(`a`);\n",
	"CREATE TABLE `t` (`a` int);\nDELIMITER ;;\n" +
		"CREATE TRIGGER `r` BEFORE INSERT ON `t` FOR EACH ROW BEGIN SET NEW.a = 1; END;;\nDELIMITER ;\n",
	"CREATE TABLE `t` (`a` text);\nINSERT INTO `t` VALUES ('Zo\xeb \xc3\xab \xe6\x97\xa5');\n", // latin1 and UTF-8
	"CREATE TABLE `t` (`a` text);\r\nINSERT INTO `t` VALUES ('a\r\nb');\r\n",
}

// seeds returns the short texts, the eight exports of the core site, and the
// eleven dumps of D-16.
func seeds(t testing.TB) []string {
	t.Helper()
	exports := filesLike(t, 8, "..", "..", "testsites", "core", "exports", "*.sql.gz")
	dumps := filesLike(t, 11, "..", "..", "cmd", "wanonymizer", "testdata", "*.sql")
	texts := append([]string{}, shortDumps...)
	for _, path := range append(exports, dumps...) {
		content, err := os.ReadFile(path) //nolint:gosec // a file of the project
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(path, ".gz") {
			unpacked, err := gzip.NewReader(bytes.NewReader(content))
			if err != nil {
				t.Fatal(err)
			}
			if content, err = io.ReadAll(unpacked); err != nil {
				t.Fatal(err)
			}
		}
		texts = append(texts, string(content))
	}
	return texts
}

func filesLike(t testing.TB, atLeast int, pattern ...string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(pattern...))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < atLeast {
		t.Fatalf("there are %d files like %s, want at least %d", len(files), filepath.Join(pattern...), atLeast)
	}
	return files
}

// The reader gets one byte at a time, so no sign may depend on the byte
// after it being there already.
//
// M-004.AC-02
func TestCopyWithoutARuleAcceptsEachSeedAndChangesNoByte(t *testing.T) {
	for _, text := range seeds(t) {
		var copied bytes.Buffer
		if _, err := dump.Copy(&copied, iotest.OneByteReader(strings.NewReader(text)), nil); err != nil {
			t.Errorf("Copy stopped at %.200q: %v", text, err)
		} else if copied.String() != text {
			t.Errorf("Copy changed %.200q to %.200q", text, copied.String())
		}
	}
}

// M-004.AC-02
func FuzzCopyWithoutARuleChangesNoByteOfADumpThatItAccepts(f *testing.F) {
	for _, text := range seeds(f) {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		var copied bytes.Buffer
		if _, err := dump.Copy(&copied, strings.NewReader(text), nil); err == nil && copied.String() != text {
			t.Errorf("Copy changed %q to %q", text, copied.String())
		}
	})
}
