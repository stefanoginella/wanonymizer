package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/config"
)

// M-006 D-05: the local file is the committed file's path with .local
// before the extension of its last element, the rest of the path as
// given: a dot in a folder is no extension, a name without one takes
// .local at its end, and a leading dot starts no extension.
func TestTheLocalFileIsTheConfigPathWithLocalBeforeItsExtension(t *testing.T) {
	for _, c := range []struct{ path, want string }{
		{"wanonymizer.yaml", "wanonymizer.local.yaml"},
		{"site.yml", "site.local.yml"},
		{filepath.Join("conf.d", "wanonymizer"), filepath.Join("conf.d", "wanonymizer.local")},
		{"." + string(filepath.Separator) + filepath.Join("my.configs", "site.v2.yaml"),
			"." + string(filepath.Separator) + filepath.Join("my.configs", "site.v2.local.yaml")},
		{".wanonymizer", ".wanonymizer.local"},
		{filepath.Join("dir", ".wanonymizer.yaml"), filepath.Join("dir", ".wanonymizer.local.yaml")},
	} {
		if got := config.LocalPath(c.path); got != c.want {
			t.Errorf("LocalPath(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}

// M-006.AC-07 (risk: an original in a log or error), the local file's
// cases that the CLI tests do not hold: an empty entry, an always entry
// with no letter or digit (D-24), a list or an entry of the wrong type,
// a key named twice, a key or a format that is a word, no format, an
// empty file, and the line of an entry in both lists, the later of its
// two. Each is an *Error that names the local
// file and the line, and no word of the file: every word in these files
// holds "planted".
func TestALocalFileThatFailsToLoadNamesItsLineAndNoWordOfIt(t *testing.T) {
	for _, c := range []struct {
		name, local string
		line        int
	}{
		{"a null entry", "format: 1\nalways:\n  - Plantedalways\n  -\n", 4},
		{"a blank entry", "format: 1\nnever:\n  - planted never\n  - \"  \"\n", 4},
		{"an always entry with no letter or digit", "format: 1\nalways:\n  - Plantedalways\n  - \"+-+ / ..\"\n", 4},
		{"a string in place of a list", "format: 1\nalways: Plantedalways\n", 2},
		{"a mapping in place of a list", "format: 1\nnever:\n  Plantedkey: planted value\n", 3},
		{"a list in place of an entry", "format: 1\nalways:\n  - [Plantedone, Plantedtwo]\n", 3},
		{"a key named twice", "format: 1\nalways:\n  - Plantedone\nalways:\n  - Plantedtwo\n", 4},
		{"an unknown key that is a word", "format: 1\nPlantedname:\n  - Plantedalways\n", 2},
		{"a format that is a word", "format: Plantedformat\nalways:\n  - Plantedalways\n", 1},
		{"no format", "always:\n  - Plantedalways\n", 0},
		{"an empty file", "", 0},
		{"an entry in both lists", "format: 1\nnever:\n  - Planted Shared\nalways:\n  - Plantedalways\n  - PLANTED shared\n", 6},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := filepath.Join(dir, "wanonymizer.yaml")
			local := filepath.Join(dir, "wanonymizer.local.yaml")
			if err := os.WriteFile(cfg, []byte("format: 1\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(local, []byte(c.local), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := config.Load(cfg)
			var ce *config.Error
			if !errors.As(err, &ce) {
				t.Fatalf("Load: %v, want a *config.Error", err)
			}
			if ce.File != local || ce.Line != c.line {
				t.Errorf("the error names %s line %d, want %s line %d", ce.File, ce.Line, local, c.line)
			}
			if strings.Contains(strings.ToLower(ce.Reason), "planted") {
				t.Errorf("the reason %q holds a word of the local file", ce.Reason)
			}
		})
	}
}
