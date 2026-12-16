// Package scripts holds the tests of the repository's release and
// upkeep files that are no Go package of their own: the shipped package
// graph, the record and notices of the phone library copy, the speed
// floor, and the upstream-watch workflow (M-009).
package scripts

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

const (
	copyPackage      = "github.com/stefanoginella/wanonymizer/internal/phonenumbers"
	publishedModule  = "github.com/nyaruka/phonenumbers/v2"
	upstreamPullBase = "https://github.com/nyaruka/phonenumbers/pull/"
)

// root is the repository's root, from scripts/.
var root = filepath.Join("..")

// releaseTargets returns the GOOS/GOARCH pairs of the build of
// .goreleaser.yaml, the targets that scripts/each-target.sh lists too.
func releaseTargets(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, ".goreleaser.yaml")) //nolint:gosec // G304: a file of the repository
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Builds []struct {
			Main   string   `yaml:"main"`
			Goos   []string `yaml:"goos"`
			Goarch []string `yaml:"goarch"`
		} `yaml:"builds"`
	}
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		t.Fatalf(".goreleaser.yaml: %v", err)
	}
	var out []string
	for _, bld := range cfg.Builds {
		if bld.Main != "./cmd/wanonymizer" {
			continue
		}
		for _, goos := range bld.Goos {
			for _, goarch := range bld.Goarch {
				out = append(out, goos+"/"+goarch)
			}
		}
	}
	if len(out) == 0 {
		t.Fatal(".goreleaser.yaml has no build of ./cmd/wanonymizer with its targets")
	}
	return out
}

// M-009.AC-05 (I-001 D-14, D-20): the package graph of the shipped
// binary, go list -deps ./cmd/wanonymizer, holds the copy
// internal/phonenumbers and no package of the published
// github.com/nyaruka/phonenumbers/v2, on each release target of
// .goreleaser.yaml (CGO_ENABLED=0, as the release builds) and on the
// host.
func TestShippedBinaryLinksTheCopyAndNoPackageOfThePublishedModule(t *testing.T) {
	envs := map[string][]string{"host": nil}
	for _, target := range releaseTargets(t) {
		goos, goarch, _ := strings.Cut(target, "/")
		envs[target] = []string{"GOOS=" + goos, "GOARCH=" + goarch, "CGO_ENABLED=0"}
	}
	for name, env := range envs {
		t.Run(name, func(t *testing.T) {
			cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", "./cmd/wanonymizer")
			cmd.Dir = root
			cmd.Env = append(os.Environ(), env...)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("go list -deps ./cmd/wanonymizer: %v\n%s", err, stderr.Bytes())
			}
			pkgs := strings.Fields(string(out))
			if !slices.Contains(pkgs, copyPackage) {
				t.Errorf("the graph of ./cmd/wanonymizer does not hold %s", copyPackage)
			}
			for _, p := range pkgs {
				if p == publishedModule || strings.HasPrefix(p, publishedModule+"/") {
					t.Errorf("the graph of ./cmd/wanonymizer holds %s, a package of the published module", p)
				}
			}
		})
	}
}

// upstreamRecord is internal/phonenumbers/UPSTREAM.md as its fixed line
// format gives it; scripts/upstreamwatch reads the same format.
//
// The format: every line that starts with "base: " or "change: " is a
// record line; every other line is prose for the reader. Exactly one
// base line names the upstream release that the copy is of:
//
//	base: v2.1.0
//
// Each change line names one change that the copy carries, with four
// fields separated by single spaces, the last one the rest of the line:
//
//	change: <ref> <state> <commit> <title>
//
// The fields:
//   - ref: the upstream pull request's URL,
//     https://github.com/nyaruka/phonenumbers/pull/<number>, or ours for
//     a change of our own that no pull request holds;
//   - state: the pull request's state when it was last recorded, open,
//     merged, or closed (closed without merge); - for ours;
//   - commit: the full 40-hex hash of the commit of this repository that
//     carried the change into internal/phonenumbers;
//   - title: what the change does, as THIRD_PARTY_NOTICES names a change
//     of ours.
type upstreamRecord struct {
	base    string
	changes []carriedChange
}

type carriedChange struct {
	ref, state, commit, title string
}

var (
	reRecordBase  = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)
	reRecordPull  = regexp.MustCompile(`^` + regexp.QuoteMeta(upstreamPullBase) + `[1-9]\d*$`)
	reCommitHash  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	upstreamPath  = filepath.Join(root, "internal", "phonenumbers", "UPSTREAM.md")
	noticesPath   = filepath.Join(root, "THIRD_PARTY_NOTICES")
	wantedChanges = []string{upstreamPullBase + "286", upstreamPullBase + "287", "ours"}
)

// readUpstreamRecord reads and checks the format of UPSTREAM.md.
func readUpstreamRecord(t *testing.T) upstreamRecord {
	t.Helper()
	b, err := os.ReadFile(upstreamPath) //nolint:gosec // G304: a file of the repository
	if err != nil {
		t.Fatalf("the record file next to the copy: %v", err)
	}
	var rec upstreamRecord
	bases := 0
	sc := bufio.NewScanner(bytes.NewReader(b))
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if v, ok := strings.CutPrefix(line, "base: "); ok {
			bases++
			if !reRecordBase.MatchString(v) {
				t.Errorf("UPSTREAM.md:%d: base %q, want a release tag such as v2.1.0", n, v)
			}
			rec.base = v
			continue
		}
		v, ok := strings.CutPrefix(line, "change: ")
		if !ok {
			continue
		}
		f := strings.SplitN(v, " ", 4)
		if len(f) != 4 || strings.TrimSpace(f[3]) == "" {
			t.Errorf("UPSTREAM.md:%d: %q, want change: <ref> <state> <commit> <title>", n, line)
			continue
		}
		c := carriedChange{ref: f[0], state: f[1], commit: f[2], title: f[3]}
		switch {
		case c.ref == "ours" && c.state != "-":
			t.Errorf("UPSTREAM.md:%d: state %q of a change of ours, want -", n, c.state)
		case c.ref != "ours" && !reRecordPull.MatchString(c.ref):
			t.Errorf("UPSTREAM.md:%d: ref %q, want %s<number> or ours", n, c.ref, upstreamPullBase)
		case c.ref != "ours" && !slices.Contains([]string{"open", "merged", "closed"}, c.state):
			t.Errorf("UPSTREAM.md:%d: state %q, want open, merged, or closed", n, c.state)
		}
		if !reCommitHash.MatchString(c.commit) {
			t.Errorf("UPSTREAM.md:%d: commit %q, want a full 40-hex hash", n, c.commit)
		}
		rec.changes = append(rec.changes, c)
	}
	if bases != 1 {
		t.Errorf("UPSTREAM.md has %d base lines, want 1", bases)
	}
	return rec
}

// M-009.AC-05 (I-001 D-14, D-20): internal/phonenumbers/UPSTREAM.md, in
// the line format of upstreamRecord, names the base v2.1.0 and the
// carried changes #286, #287, and one of ours, each with its own commit
// of this repository that git finds and that changes
// internal/phonenumbers.
func TestUpstreamRecordNamesTheBaseAndEachCarriedChangeWithItsCommit(t *testing.T) {
	rec := readUpstreamRecord(t)
	if rec.base != "v2.1.0" {
		t.Errorf("UPSTREAM.md: base %q, want v2.1.0", rec.base)
	}
	var refs, commits []string
	for _, c := range rec.changes {
		refs = append(refs, c.ref)
		if slices.Contains(commits, c.commit) {
			t.Errorf("UPSTREAM.md: commit %s carries more than one change, want one commit each", c.commit)
		}
		commits = append(commits, c.commit)
		//nolint:gosec // G204: a 40-hex hash that readUpstreamRecord checked
		if err := exec.Command("git", "-C", root, "cat-file", "-e", c.commit+"^{commit}").Run(); err != nil {
			t.Errorf("UPSTREAM.md: git cat-file -e finds no commit %s of %s (%v); a shallow clone lacks older commits", c.commit, c.ref, err)
			continue
		}
		//nolint:gosec // G204: a 40-hex hash that readUpstreamRecord checked
		out, err := exec.Command("git", "-C", root, "diff-tree", "--no-commit-id", "--name-only", "-r", "--root", c.commit).Output()
		if err != nil {
			t.Errorf("UPSTREAM.md: git diff-tree %s: %v", c.commit, err)
			continue
		}
		if !slices.ContainsFunc(strings.Fields(string(out)), func(p string) bool {
			return strings.HasPrefix(p, "internal/phonenumbers/")
		}) {
			t.Errorf("UPSTREAM.md: commit %s of %s changes no file of internal/phonenumbers: %q", c.commit, c.ref, out)
		}
	}
	for _, want := range wantedChanges {
		if !slices.Contains(refs, want) {
			t.Errorf("UPSTREAM.md names no carried change %s; it names %q", want, refs)
		}
	}
}

// notice is one entry of THIRD_PARTY_NOTICES: its header, between two
// lines of =, and its text, up to the next entry.
type notice struct {
	header, text string
}

func readNotices(t *testing.T) []notice {
	t.Helper()
	b, err := os.ReadFile(noticesPath) //nolint:gosec // G304: a file of the repository
	if err != nil {
		t.Fatal(err)
	}
	var parts []string
	var cur []string
	for _, line := range strings.Split(string(b), "\n") {
		if len(line) >= 10 && strings.Trim(line, "=") == "" {
			parts = append(parts, strings.Join(cur, "\n"))
			cur = nil
			continue
		}
		cur = append(cur, line)
	}
	parts = append(parts, strings.Join(cur, "\n"))
	var out []notice
	for i := 1; i+1 < len(parts); i += 2 {
		out = append(out, notice{header: parts[i], text: parts[i+1]})
	}
	return out
}

// mitNotice is the MIT notice of github.com/nyaruka/phonenumbers v2.1.0,
// the LICENSE file of the module, in its lines that matter.
var mitNotice = []string{
	"Copyright (c) 2017-2022 Trey Tacon, Nyaruka",
	"Permission is hereby granted, free of charge, to any person obtaining a copy",
	"The above copyright notice and this permission notice shall be included in all",
	`THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR`,
}

// M-009.AC-05 (I-001 D-14): THIRD_PARTY_NOTICES has an entry whose
// header names internal/phonenumbers, the copy, whose text holds the
// copy's MIT notice, and which names each change of UPSTREAM.md that the
// copy carries: a pull request by its URL, a change of ours by its
// title.
func TestThirdPartyNoticesHoldTheCopysNoticeAndNameItsCarriedChanges(t *testing.T) {
	notices := readNotices(t)
	i := slices.IndexFunc(notices, func(n notice) bool {
		return regexp.MustCompile(`(^|[^\w/])internal/phonenumbers\b`).MatchString(n.header)
	})
	if i < 0 {
		t.Fatalf("THIRD_PARTY_NOTICES has no entry whose header names internal/phonenumbers; headers: %q", headers(notices))
	}
	n := notices[i]
	for _, line := range mitNotice {
		if !strings.Contains(n.text, line) {
			t.Errorf("the entry of internal/phonenumbers does not hold the MIT notice line %q", line)
		}
	}
	whole := n.header + "\n" + n.text
	rec := readUpstreamRecord(t)
	if len(rec.changes) == 0 {
		t.Fatal("UPSTREAM.md names no carried change")
	}
	for _, c := range rec.changes {
		name := c.ref
		if c.ref == "ours" {
			name = c.title
		}
		if !strings.Contains(whole, name) {
			t.Errorf("the entry of internal/phonenumbers does not name the carried change %q", name)
		}
	}
}

func headers(ns []notice) []string {
	var out []string
	for _, n := range ns {
		out = append(out, strings.TrimSpace(n.header))
	}
	return out
}
