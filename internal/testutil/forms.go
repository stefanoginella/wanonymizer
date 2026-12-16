package testutil

import (
	"fmt"
	"strings"
	"testing"
)

// FileRedrawError returns why got is not a file upload URL, path, or
// file name drawn again from orig (M-008 D-04), or "": with every \/
// of a JSON string read as /, got keeps orig's folders (all up to its
// last /, the scheme and host included) and the extension of its file
// name (from the name's last .), and its file name before the extension
// is neither empty nor orig's in any case.
func FileRedrawError(orig, got string) string {
	od, ob := splitFile(orig)
	gd, gb := splitFile(got)
	if gd != od {
		return fmt.Sprintf("its folders %q are not the original's %q", gd, od)
	}
	oe, ge := fileExt(ob), fileExt(gb)
	if ge != oe {
		return fmt.Sprintf("its extension %q is not the original's %q", ge, oe)
	}
	stem := strings.TrimSuffix(gb, ge)
	switch {
	case stem == "":
		return "its file name is empty before the extension"
	case strings.EqualFold(stem, strings.TrimSuffix(ob, oe)):
		return "its file name is the original's"
	}
	return ""
}

// FileName returns the file name of a URL, path, or file name, with
// every \/ read as /: all after its last /.
func FileName(v string) string {
	_, b := splitFile(v)
	return b
}

// splitFile returns the folders of v, up to and with its last /, and
// its file name, with every \/ read as /.
func splitFile(v string) (string, string) {
	v = strings.ReplaceAll(v, `\/`, "/")
	i := strings.LastIndexByte(v, '/')
	return v[:i+1], v[i+1:]
}

// fileExt returns the extension of a file name, from its last ., or "".
func fileExt(name string) string {
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		return name[i:]
	}
	return ""
}

// checkFormValues checks the file placeholders of the forms packs
// (M-008), as MatchGoldenInput says.
func checkFormValues(t testing.TB, segs []segment, vals []Value) {
	t.Helper()
	var holders []segment
	for _, s := range segs {
		if s.lit == nil {
			holders = append(holders, s)
		}
	}
	byGroup := map[string]string{} // group -> file name
	owner := map[string]string{}   // lower(file name) -> group
	for i, v := range vals {
		s := holders[i]
		if v.Kind != KindFile {
			continue
		}
		where := fmt.Sprintf("template line %d, {{%s}}", v.Line, s.raw)
		if why := FileRedrawError(s.orig, v.Value); why != "" {
			t.Errorf("%s: %q is not a file drawn again from %q: %s", where, v.Value, s.orig, why)
		}
		name := FileName(v.Value)
		if prev, ok := byGroup[s.group]; ok && prev != name {
			t.Errorf("%s: file name %q differs from %q of the same original file", where, name, prev)
		}
		byGroup[s.group] = name
		if g, ok := owner[strings.ToLower(name)]; ok && g != s.group {
			t.Errorf("%s: file name %q is also the new name of another original file (group %s)", where, name, g)
		}
		owner[strings.ToLower(name)] = s.group
	}
}
