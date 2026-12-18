package main

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// mdBlock is a paragraph of a Markdown file or a fenced code block, with
// the heading of the section that holds it.
type mdBlock struct {
	text    string
	code    bool
	section string
}

// mdBlocks splits a Markdown file into its paragraphs, list items
// included, and its fenced code blocks, in order, and returns them with
// the slug of each heading in order (headings in code blocks are code).
func mdBlocks(md string) (blocks []mdBlock, headings []string) {
	section, fence := "", ""
	var cur []string
	code := false
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, mdBlock{text: strings.Join(cur, "\n"), code: code, section: section})
		}
		cur, code = nil, false
	}
	for _, line := range strings.Split(md, "\n") {
		if m := reFence.FindStringSubmatch(line); m != nil {
			switch {
			case fence == "":
				flush()
				fence, code = m[1], true
			case m[1] == fence:
				flush()
				fence = ""
			default:
				cur = append(cur, line)
			}
			continue
		}
		switch {
		case fence != "":
			cur = append(cur, line)
		case strings.HasPrefix(line, "#"):
			flush()
			title := strings.TrimSpace(strings.TrimLeft(line, "#"))
			section = title
			headings = append(headings, title)
		case strings.TrimSpace(line) == "":
			flush()
		default:
			cur = append(cur, line)
		}
	}
	flush()
	return blocks, headings
}

// headingSlugs returns the anchors of the headings as GitHub makes them:
// lower case, code marks and punctuation dropped, each space a hyphen,
// and -1, -2, ... after a slug that came before.
func headingSlugs(headings []string) map[string]bool {
	slugs := map[string]bool{}
	seen := map[string]int{}
	for _, h := range headings {
		var b strings.Builder
		for _, r := range strings.ToLower(h) {
			switch {
			case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
				b.WriteRune(r)
			case r == ' ':
				b.WriteByte('-')
			}
		}
		s := b.String()
		if n := seen[s]; n > 0 {
			slugs[s+"-"+strconv.Itoa(n)] = true
		} else {
			slugs[s] = true
		}
		seen[s]++
	}
	return slugs
}

// reSentenceEnd ends a sentence of prose.
var reSentenceEnd = regexp.MustCompile(`[.!?]\s+`)

// sentences returns the sentences of the prose blocks and the lines of
// the code blocks.
func sentences(blocks []mdBlock) []string {
	var out []string
	for _, b := range blocks {
		if b.code {
			out = append(out, strings.Split(b.text, "\n")...)
			continue
		}
		out = append(out, reSentenceEnd.Split(strings.Join(strings.Fields(b.text), " "), -1)...)
	}
	return out
}

// reRefusal is a word that refuses an input; reDash is the - that names
// stdin as a FILE, not a flag.
var (
	reRefusal = regexp.MustCompile(`(?i)\b(not|never|cannot|refuses?|refused)\b`)
	reDash    = regexp.MustCompile("(^|[\\s(\"'`])-($|[\\s,.;:)\"'`])")
)

// checkInputDocs checks what a doc says about the input (M-011.AC-05):
// that the tool reads a dump file, plain or gzip, and that it refuses
// stdin, -, a pipe, and a /dev path, each in a sentence that refuses it;
// and that every sentence or code line that names stdin refuses it.
func checkInputDocs(t *testing.T, what string, blocks []mdBlock) {
	t.Helper()
	all := sentences(blocks)
	if !slices.ContainsFunc(all, func(s string) bool { return strings.Contains(strings.ToLower(s), "gzip") }) {
		t.Errorf("%s does not say that the dump may be gzip-compressed", what)
	}
	for _, term := range []struct {
		name  string
		match func(string) bool
	}{
		{"stdin", func(s string) bool { return strings.Contains(s, "stdin") }},
		{"-", reDash.MatchString},
		{"a pipe", func(s string) bool { return strings.Contains(strings.ToLower(s), "pipe") }},
		{"a /dev path", func(s string) bool { return strings.Contains(s, "/dev") }},
	} {
		if !slices.ContainsFunc(all, func(s string) bool { return term.match(s) && reRefusal.MatchString(s) }) {
			t.Errorf("%s has no sentence that refuses %s", what, term.name)
		}
	}
	for _, s := range all {
		if strings.Contains(s, "stdin") && !reRefusal.MatchString(s) {
			t.Errorf("%s names stdin in a sentence that does not refuse it: %q", what, s)
		}
	}
}

// M-011.AC-05 (D-03, D-05; constitution: the docs match the behavior):
// anonymize --help names FILE as required in its usage line, says that
// the tool reads a dump file, plain or gzip, and refuses stdin, -, a
// pipe, and a /dev path, and names stdin in no other sentence.
func TestTheAnonymizeHelpSaysThatItReadsOnlyAFile(t *testing.T) {
	r := runCLI(t, []string{"anonymize", "--help"}, nil, testutil.SeededReader("m011 help"))
	mustExit(t, r, 0)
	help := string(r.stdout)
	usage, _, _ := strings.Cut(help, "\n")
	if !regexp.MustCompile(`\banonymize\b.*\bFILE\b`).MatchString(usage) || strings.Contains(usage, "[FILE]") {
		t.Errorf("the usage line %q does not name FILE as required", usage)
	}
	var blocks []mdBlock
	for _, p := range strings.Split(help, "\n\n") {
		blocks = append(blocks, mdBlock{text: p})
	}
	checkInputDocs(t, "anonymize --help", blocks)
}

// M-011.AC-05 (D-03, D-05): the README and docs/packs.md say that the
// tool reads a dump file, plain or gzip, and refuses stdin, -, a pipe,
// and a /dev path, and name stdin in no other sentence or code line;
// every link of the README to one of its headings, and every link of
// docs/packs.md to a heading of the README, finds its heading.
func TestTheDocsSayThatTheToolReadsOnlyAFileAndLinkToLiveHeadings(t *testing.T) {
	readme := readDoc(t, "README.md")
	packs := readDoc(t, "docs", "packs.md")
	readmeBlocks, headings := mdBlocks(readme)
	packsBlocks, _ := mdBlocks(packs)
	checkInputDocs(t, "README.md", readmeBlocks)
	checkInputDocs(t, "docs/packs.md", packsBlocks)

	slugs := headingSlugs(headings)
	for _, l := range []struct {
		doc, text string
		re        *regexp.Regexp
	}{
		{"README.md", readme, regexp.MustCompile(`\]\(#([^)\s]+)\)`)},
		{"docs/packs.md", packs, regexp.MustCompile(`\]\(\.\./README\.md#([^)\s]+)\)`)},
	} {
		links := l.re.FindAllStringSubmatch(l.text, -1)
		if len(links) == 0 {
			t.Errorf("%s holds no link to a heading of the README", l.doc)
		}
		for _, m := range links {
			if !slugs[m[1]] {
				t.Errorf("%s links to #%s, which no heading of the README makes", l.doc, m[1])
			}
		}
	}
}

// reUnpack is a command that unpacks an xz, bzip2, zstd, or zip dump.
var reUnpack = regexp.MustCompile(`\b(unxz|xzcat|bunzip2|bzcat|unzstd|zstdcat|unzip|(xz|bzip2|zstd)\s+(-\w*d\w*|--decompress))\b`)

// reMakeDump is a command that makes a dump of a WordPress database.
var reMakeDump = regexp.MustCompile(`\b(wp\s+db\s+export|mysqldump|mariadb-dump)\b`)

// reRunAnonymize is a code line that starts with an anonymize run, so
// that no pipe feeds it; rePipeToAnonymize is a pipe into one.
var (
	reRunAnonymize    = regexp.MustCompile(`^\s*(\S*/)?wanonymizer\s+anonymize\b`)
	rePipeToAnonymize = regexp.MustCompile(`\|.*\bwanonymizer\s+anonymize\b`)
)

// M-011.AC-05 (D-05): the README tells a user with an xz, bzip2, zstd,
// or zip dump to unpack it to a file first, in a section that names the
// four formats and shows an unpack command, and says "to a file" or runs
// anonymize on a later code line than the unpack; no code line of the
// README pipes an unpacked dump into anonymize; and it tells a user
// whose raw dump must not leave the server to make the dump and run the
// tool there, in a section that names the server and shows the command
// that makes the dump and then an anonymize run.
func TestTheReadmeTellsHowToUnpackADumpAndToRunOnTheServer(t *testing.T) {
	blocks, _ := mdBlocks(readDoc(t, "README.md"))
	sections := map[string][]mdBlock{}
	var order []string
	for _, b := range blocks {
		if _, ok := sections[b.section]; !ok {
			order = append(order, b.section)
		}
		sections[b.section] = append(sections[b.section], b)
		if !b.code {
			continue
		}
		for _, line := range strings.Split(b.text, "\n") {
			if i := reUnpack.FindStringIndex(line); i != nil && rePipeToAnonymize.MatchString(line[i[1]:]) {
				t.Errorf("the README pipes an unpacked dump into anonymize, which refuses a pipe: %q", line)
			}
		}
	}
	has := func(blocks []mdBlock, code bool, ok func(string) bool) bool {
		return slices.ContainsFunc(blocks, func(b mdBlock) bool { return b.code == code && ok(b.text) })
	}
	unpack, server := false, false
	for _, name := range order {
		s := sections[name]
		var text strings.Builder
		for _, b := range s {
			if !b.code {
				text.WriteString(strings.ToLower(b.text) + "\n")
			}
		}
		prose := func(words ...string) bool {
			for _, w := range words {
				if !regexp.MustCompile(`\b` + regexp.QuoteMeta(w) + `\b`).MatchString(text.String()) {
					return false
				}
			}
			return true
		}
		anonymizeAfter := func(re *regexp.Regexp) bool {
			return has(s, true, func(text string) bool {
				i := re.FindStringIndex(text)
				return i != nil && strings.Contains(text[i[1]:], "wanonymizer anonymize")
			})
		}
		runAfterUnpack := has(s, true, func(text string) bool {
			lines := strings.Split(text, "\n")
			i := slices.IndexFunc(lines, reUnpack.MatchString)
			return i >= 0 && slices.ContainsFunc(lines[i+1:], reRunAnonymize.MatchString)
		})
		toFile := regexp.MustCompile(`\bto\s+a\s+file\b`).MatchString(text.String())
		unpack = unpack || prose("xz", "bzip2", "zstd", "zip") && has(s, true, reUnpack.MatchString) && (toFile || runAfterUnpack)
		server = server || prose("server") && anonymizeAfter(reMakeDump)
	}
	if !unpack {
		t.Error("no section of the README names xz, bzip2, zstd, and zip, shows an unpack command, " +
			"and says to unpack to a file or runs anonymize after the unpack")
	}
	if !server {
		t.Error("no section of the README names the server and shows the command that makes the dump before an anonymize run")
	}
}
