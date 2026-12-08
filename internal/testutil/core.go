package testutil

import (
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"testing"
)

var (
	reSynTag = regexp.MustCompile(`^[a-z2-7]{4,}$`)
	reFiller = regexp.MustCompile(`^[A-Za-z .,]*[A-Za-z][A-Za-z .,]*$`)
)

// The ranges of the IP replacements: 240.0.0.0/4 for IPv4 (M-010 D-01,
// D-08), and the documentation range of RFC 3849 for IPv6 (M-003 D-07).
var (
	ip4Pool  = netip.MustParsePrefix("240.0.0.0/4")
	ip6Range = netip.MustParsePrefix("2001:db8::/32")
)

// IP4Pool is the range of every IPv4 replacement (M-010.AC-05).
var IP4Pool = ip4Pool

// checkCoreValues checks the placeholders of the core pack (M-003), as
// MatchGoldenInput says. The values of every kind are already known to
// be non-empty printable ASCII that fits max.
func checkCoreValues(t testing.TB, segs []segment, vals []Value, maxes []int, style, input string, lists *localeNames) {
	t.Helper()
	var holders []segment
	for _, s := range segs {
		if s.lit == nil {
			holders = append(holders, s)
		}
	}
	logins := map[string]string{}
	names := map[string]string{}
	for _, v := range vals {
		switch v.Kind {
		case KindLogin:
			logins[v.Group] = v.Value
		case KindName:
			names[v.Group] = v.Value
		}
	}
	byGroup := map[string]string{} // kind + " " + group -> value
	var postPass string
	for i, v := range vals {
		s := holders[i]
		where := fmt.Sprintf("template line %d, {{%s}}", v.Line, s.raw)
		if v.Value == "" {
			continue // reported by checkValues
		}
		same := func(group string) {
			key := v.Kind + " " + group
			if prev, ok := byGroup[key]; ok && prev != v.Value {
				t.Errorf("%s: %q differs from %q of the same original", where, v.Value, prev)
			}
			byGroup[key] = v.Value
		}
		switch v.Kind {
		case KindFirst, KindLast, KindNick, KindAuthor:
			if input == FileInput && s.user != "-" {
				checkLinked(t, where, v, s.user, logins, names)
				continue
			}
			same(s.group)
			checkOwnName(t, where, v, style, lists, s.cs)
		case KindIP4, KindIP6:
			same(s.group)
			checkIP(t, where, v)
		case KindFiller:
			want := min(s.size, maxes[i])
			if len(v.Value) != want {
				t.Errorf("%s: filler of %d bytes, want %d (the original's %d bytes, cut to %d)",
					where, len(v.Value), want, s.size, maxes[i])
			}
			if !reFiller.MatchString(v.Value) {
				t.Errorf("%s: %q is not ASCII filler words", where, v.Value)
			}
		case KindPostPass:
			if postPass != "" && v.Value != postPass {
				t.Errorf("%s: post_password %q differs from the earlier %q; want one fixed value", where, v.Value, postPass)
			}
			postPass = v.Value
		case KindSerLogins, KindSerLogins2:
			var b strings.Builder
			fmt.Fprintf(&b, "a:%d:{", len(s.groups))
			for k, g := range s.groups {
				login, ok := logins[g]
				if !ok {
					t.Fatalf("%s: the template has no login of group %s", where, g)
				}
				fmt.Fprintf(&b, "i:%d;s:%d:\"%s\";", k, len(login), login)
			}
			b.WriteString("}")
			want := b.String()
			if v.Kind == KindSerLogins2 {
				want = fmt.Sprintf("s:%d:\"%s\";", len(want), want)
			}
			if v.Value != want {
				t.Errorf("%s: %q, want the new logins %q", where, v.Value, want)
			}
		}
	}
}

// checkLinked checks a name of D-09 against the user of login group u.
func checkLinked(t testing.TB, where string, v Value, u string, logins, names map[string]string) {
	t.Helper()
	if v.Kind == KindNick {
		login, ok := logins[u]
		if !ok {
			t.Fatalf("%s: the template has no login of group %s", where, u)
		}
		if v.Value != login {
			t.Errorf("%s: nickname %q is not the new login %q of the user", where, v.Value, login)
		}
		return
	}
	name, ok := names[u]
	if !ok {
		t.Fatalf("%s: the template has no display name of group %s", where, u)
	}
	first, last, _ := strings.Cut(name, " ")
	want := map[string]string{KindFirst: first, KindLast: last, KindAuthor: name}[v.Kind]
	if v.Value != want {
		t.Errorf("%s: %s %q is not %q of the user's new display name %q", where, v.Kind, v.Value, want, name)
	}
}

// checkOwnName checks the form of a name drawn on its own (D-09): a
// realistic one is built from the names of the locale (M-010.AC-01),
// written in the charset class cs (M-010.AC-03); a nickname is the login
// form of a name and a tag.
func checkOwnName(t testing.TB, where string, v Value, style string, names *localeNames, cs string) {
	t.Helper()
	var ok bool
	switch {
	case v.Kind == KindNick && style == Realistic:
		m := ReRealisticLogin.FindStringSubmatch(v.Value)
		ok = m != nil && LoginNameOf(names.locale, m[1])
	case v.Kind == KindNick:
		ok = reSynLogin.MatchString(v.Value)
	case v.Kind == KindAuthor && style == Realistic:
		ok = DisplayNameOf(names.locale, v.Value, cs)
	case v.Kind == KindAuthor:
		ok = reSynName.MatchString(v.Value)
	case v.Kind == KindFirst && style == Realistic:
		ok = GivenNameOf(names.locale, v.Value, cs)
	case style == Realistic:
		ok = LastNameOf(names.locale, v.Value, cs)
	case v.Kind == KindFirst:
		ok = v.Value == "User"
	default:
		ok = reSynTag.MatchString(v.Value)
	}
	if !ok {
		t.Errorf("%s: %q does not have the %s form of a %s of its own, of the %s lists in the %s charset",
			where, v.Value, style, v.Kind, names.locale, cs)
	}
}

// checkIP checks that an address is of the ranges of its placeholder's
// family: 240.0.0.0/4 (M-010 D-01) or 2001:db8::/32 (M-003 D-07).
func checkIP(t testing.TB, where string, v Value) {
	t.Helper()
	a, err := netip.ParseAddr(v.Value)
	if err != nil {
		t.Errorf("%s: %q is not an IP address", where, v.Value)
		return
	}
	if v.Kind == KindIP6 {
		if !a.Is6() || a.Is4In6() || !ip6Range.Contains(a) {
			t.Errorf("%s: %q is not an IPv6 address in 2001:db8::/32", where, v.Value)
		}
		return
	}
	if !a.Is4() || !ip4Pool.Contains(a) {
		t.Errorf("%s: %q is not an IPv4 address of 240.0.0.0/4", where, v.Value)
	}
}
