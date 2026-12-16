package rewrite_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// addSeeds adds every PHP-made value of testdata/, readable or not, as a
// seed of the corpus.
func addSeeds(f *testing.F) {
	f.Helper()
	for _, dir := range []string{"cases", "unreadable"} {
		entries, err := os.ReadDir(filepath.Join("testdata", dir))
		if err != nil {
			f.Fatal(err)
		}
		for _, e := range entries {
			f.Add(readSeed(f, dir, e.Name()))
		}
	}
	f.Add([]byte(`N;`))
	f.Add([]byte(`s:0:"";`))
	f.Add([]byte(`a:1:{i:0;O:8:"stdClass":0:{}}`))
	f.Add([]byte(`a:2:{i:0;a:0:{}i:1;R:2;}`))
}

// M-003.AC-06 property (risk: a rewritten value breaks the dump): any
// value that Rewrite reads comes out byte-identical with no rule; it
// never panics, and fails only with ErrUnreadable.
func FuzzRewriteKeepsEveryByteWithNoRule(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, in []byte) {
		out, err := rewrite.Rewrite(in, nil)
		if err != nil {
			if !errors.Is(err, rewrite.ErrUnreadable) {
				t.Fatalf("error %v is not ErrUnreadable", err)
			}
			return
		}
		if !bytes.Equal(out, in) {
			t.Fatalf("no rule changed the value:\nin  %q\nout %q", in, out)
		}
	})
}

// M-003.AC-06 property: in any value that Rewrite reads, each string
// that a "*" rule replaces reads back from the output as its new bytes,
// whatever bytes they hold, and the output reads with no rule. A value
// whose string the path goes through may hold an unreadable inner value
// (double serialization), and is then unreadable with the rule.
func FuzzRewriteReadsBackAReplacedString(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, in []byte) {
		if _, err := rewrite.Rewrite(in, nil); err != nil {
			return
		}
		var replaced int
		out, err := rewrite.Rewrite(in, []rewrite.Rule{{Path: "*", Replace: func(old []byte) []byte {
			replaced++
			return append([]byte(`new";s:1:"é}`), old...)
		}}})
		if errors.Is(err, rewrite.ErrUnreadable) {
			return
		}
		if err != nil {
			t.Fatalf("error %v is not ErrUnreadable", err)
		}
		var back int
		if _, err := rewrite.Rewrite(out, []rewrite.Rule{{Path: "*", Replace: func(old []byte) []byte {
			if !bytes.HasPrefix(old, []byte(`new";s:1:"é}`)) {
				t.Errorf("a replaced string reads back as %q", old)
			}
			back++
			return old
		}}}); err != nil {
			t.Fatalf("the output does not read back: %v\nin  %q\nout %q", err, in, out)
		}
		if back != replaced {
			t.Fatalf("%d strings replaced, %d read back", replaced, back)
		}
	})
}
