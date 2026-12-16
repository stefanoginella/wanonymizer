package pseudo_test

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// The interface of the name lists that these tests define (M-010 plan,
// Approach and T-01, T-02):
//
//	type Locale string
//	const LocaleEN, LocaleFR, LocaleES Locale = "en", "fr", "es"
//	func New(random io.Reader, style Style, locale Locale) (*Generator, error)
//	func GivenNames(l Locale) []string // a copy of the locale's list, in its committed order
//	func Surnames(l Locale) []string
//
// The lists are generated into names_en.go, names_fr.go, and
// names_es.go by scripts/gen-names.py, which restores accents and marks
// from the committed Wikidata tables scripts/names/wikidata-<locale>.tsv.

// listLocales are the locales of --locale.
var listLocales = []pseudo.Locale{pseudo.LocaleEN, pseudo.LocaleFR, pseudo.LocaleES}

// The bands of AC-04: about 500 female and 500 male given names, a name
// of both sexes counted once, and about 1,000 surnames.
const (
	minGiven, maxGiven       = 800, 1000
	minSurnames, maxSurnames = 900, 1000
)

// wikidataSpellings returns the spellings of the committed Wikidata
// table of a locale: the second field of each row of
// scripts/names/wikidata-<locale>.tsv, an accent-free key and its
// spelling, lines that start with # left out.
func wikidataSpellings(t *testing.T, l pseudo.Locale) map[string]bool {
	t.Helper()
	path := filepath.Join("..", "..", "scripts", "names", "wikidata-"+string(l)+".tsv")
	f, err := os.Open(path) //nolint:gosec // G304: a committed file of the repository
	if err != nil {
		t.Fatalf("the committed Wikidata table of %s: %v", l, err)
	}
	defer func() { _ = f.Close() }()
	out := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if fields := strings.Split(line, "\t"); len(fields) >= 2 {
			out[fields[1]] = true
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if len(out) == 0 {
		t.Fatalf("%s holds no spelling", path)
	}
	return out
}

// titleCase reports whether each word part of name, after a space, a
// hyphen, or an apostrophe, is an upper-case letter and lower-case
// letters (Jean-Pierre, Le Gall, O'Brien, D'Angelo).
func titleCase(name string) bool {
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == ' ' || r == '-' || r == '\'' || r == '’' })
	if len(parts) == 0 {
		return false
	}
	for _, p := range parts {
		for i, r := range []rune(p) {
			if i == 0 && !unicode.IsUpper(r) || i > 0 && !unicode.IsLower(r) {
				return false
			}
		}
	}
	// No separator at either end, and no two in a row.
	return !regexp.MustCompile(`^[ '’-]|[ '’-]$|[ '’-]{2}`).MatchString(name)
}

// M-010.AC-04 (D-05, D-06, D-07): each locale's given-name list holds
// 800 to 1,000 names and its surname list 900 to 1,000; each list is
// sorted in Go byte order of its UTF-8 strings with no name twice; no
// given name holds a space; and every name is in title case per word
// part or a spelling of the locale's committed Wikidata table (McDonald,
// De la Cruz).
func TestEachLocaleHasSortedNameListsOfTheirBand(t *testing.T) {
	for _, l := range listLocales {
		t.Run(string(l), func(t *testing.T) {
			spellings := wikidataSpellings(t, l)
			for _, c := range []struct {
				what     string
				list     []string
				min, max int
			}{
				{"given names", pseudo.GivenNames(l), minGiven, maxGiven},
				{"surnames", pseudo.Surnames(l), minSurnames, maxSurnames},
			} {
				if n := len(c.list); n < c.min || n > c.max {
					t.Errorf("%s: %d %s, want %d to %d", l, n, c.what, c.min, c.max)
				}
				if !slices.IsSorted(c.list) {
					t.Errorf("%s: the %s are not sorted in byte order", l, c.what)
				}
				for i := 1; i < len(c.list); i++ {
					if c.list[i] == c.list[i-1] {
						t.Errorf("%s: the %s hold %q twice", l, c.what, c.list[i])
					}
				}
				for _, name := range c.list {
					if !titleCase(name) && !spellings[name] {
						t.Errorf("%s: the %s hold %q, neither in title case nor a spelling of the Wikidata table", l, c.what, name)
					}
				}
			}
			for _, name := range pseudo.GivenNames(l) {
				if strings.ContainsRune(name, ' ') {
					t.Errorf("%s: the given name %q holds a space", l, name)
				}
			}
		})
	}
}

// M-010.AC-04 (I-001 D-23, R-005): THIRD_PARTY_NOTICES credits each
// source of the name lists: the SSA, the Census Bureau, INSEE with its
// credit line word for word, INE, and Wikidata.
func TestThirdPartyNoticesCreditTheNameSources(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "THIRD_PARTY_NOTICES"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for _, c := range []struct {
		source string
		re     *regexp.Regexp
	}{
		{"the SSA", regexp.MustCompile(`Social Security Administration|\bSSA\b`)},
		{"the Census Bureau", regexp.MustCompile(`Census Bureau`)},
		{"INSEE", regexp.MustCompile(`Source : Insee`)},
		{"INE", regexp.MustCompile(`\bINE\b`)},
		{"Wikidata", regexp.MustCompile(`\bWikidata\b`)},
	} {
		if !c.re.MatchString(text) {
			t.Errorf("THIRD_PARTY_NOTICES does not credit %s (no %s)", c.source, c.re)
		}
	}
}
