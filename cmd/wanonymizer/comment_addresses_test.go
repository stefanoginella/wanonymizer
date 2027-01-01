package main_test

import (
	"fmt"
	"net/netip"
	"testing"
)

// commentsWith returns the new values of a column of the comments, one for
// each old value.
func commentsWith(t *testing.T, column string, values ...string) []string {
	t.Helper()
	var rows []rowOf
	for _, value := range values {
		rows = append(rows, rowOf{column: value})
	}
	copied, _ := anonymize(t, withUsers(createCore("comments", "wp_comments"), insertCore("comments", "wp_comments", rows...)))
	after := tablesIn(t, copied)[1].rows
	if len(after) != len(values) {
		t.Fatalf("the output has %d comments, want %d", len(after), len(values))
	}
	var got []string
	for _, row := range after {
		got = append(got, row[column].value(t))
	}
	return got
}

// M-004.AC-01
func TestIPAddressBecomesAnotherOneThatNoComputerUses(t *testing.T) {
	values := []string{
		"203.0.113.5", "127.0.0.1", "0.0.0.0", "240.1.2.3",
		"2001:db8:4a:9::17", "2001:DB8:77:1:0:0:0:C4D", "::1", "fe80::1", "::ffff:198.51.100.7",
	}
	for i, got := range commentsWith(t, "comment_author_IP", values...) {
		if err := valueError(ip, values[i], got); err != nil {
			t.Error(err)
		}
	}
}

// Such a text can come from a server before WordPress, or from a plugin. It
// can hold an address, so no part of it stays.
//
// M-004.AC-01
func TestTextThatIsNoIPAddressBecomesEmpty(t *testing.T) {
	values := []string{
		"unknown", "203.0.113.5, 198.51.100.7", "203.0.113.5:8080", "203.0.113.500", "203.0.113", "3405803781",
		"[2001:db8::17]", "2001:db8::17::1", "bozena.kolar.test", " ",
	}
	for i, got := range commentsWith(t, "comment_author_IP", values...) {
		if got != "" {
			t.Errorf("%q became %q, want it empty", values[i], got)
		}
	}
}

// An IPv6 address can be written in several ways.
//
// M-004.AC-03
func TestSameIPAddressGetsTheSameReplacementAndAnotherOneDoesNot(t *testing.T) {
	values := []string{"203.0.113.5", "2001:db8::17", "203.0.113.5", "2001:DB8::17", "2001:db8:0:0:0:0:0:17"}
	for i := range 2_000 {
		values = append(values, fmt.Sprintf("198.51.%d.%d", i/256, i%256), fmt.Sprintf("2001:db8:1::%x", i+1))
	}

	got := commentsWith(t, "comment_author_IP", values...)

	if got[2] != got[0] || got[3] != got[1] || got[4] != got[1] {
		t.Errorf("%q became %q, want one replacement for each of the two addresses", values[:5], got[:5])
	}
	first := map[netip.Addr]string{}
	for i, text := range got {
		if i >= 2 && i <= 4 {
			continue
		}
		address, err := netip.ParseAddr(text)
		if err != nil {
			t.Fatal(err)
		}
		if other, taken := first[address]; taken {
			t.Fatalf("%s and %s both became %s", other, values[i], text)
		}
		first[address] = values[i]
	}
}

// Risk: a replacement can be turned back.
//
// M-003.AC-05, M-004.AC-01
func TestTwoRunsGiveAnIPAddressOtherReplacements(t *testing.T) {
	values := []string{"203.0.113.5", "198.51.100.24", "2001:db8:4a:9::17"}

	first, second := commentsWith(t, "comment_author_IP", values...), commentsWith(t, "comment_author_IP", values...)

	for i, value := range values {
		if first[i] == second[i] {
			t.Errorf("%s became %s in both runs", value, first[i])
		}
	}
}

// The name of Edge, Opera, and Samsung Internet stands next to those of
// Chrome and Safari, the name of iOS next to that of macOS, and the name of
// Android next to that of Linux.
//
// M-004.AC-01
func TestBrowserOfACommentKeepsOnlyItsNameAndSystem(t *testing.T) {
	const (
		webKit = " AppleWebKit/537.36 (KHTML, like Gecko) "
		apple  = " AppleWebKit/605.1.15 (KHTML, like Gecko) "
	)
	cases := []struct{ agent, want string }{
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64)" + webKit + "Chrome/143.0.0.0 Safari/537.36 Edg/143.0.0.0", "Edge, Windows"},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)" + webKit + "Chrome/142.0.0.0 Safari/537.36 OPR/125.0.0.0", "Opera, macOS"},
		{"Mozilla/5.0 (Linux; Android 16; SM-S931B)" + webKit + "SamsungBrowser/29.0 Chrome/136.0.0.0 Mobile Safari/537.36", "Samsung Internet, Android"},
		{"Mozilla/5.0 (Linux; Android 16; Fairphone 6)" + webKit + "Chrome/143.0.7499.34 Mobile Safari/537.36", "Chrome, Android"},
		{"Mozilla/5.0 (X11; CrOS x86_64 14541.0.0)" + webKit + "Chrome/142.0.7444.181 Safari/537.36", "Chrome, ChromeOS"},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64)" + webKit + "Chrome/143.0.7499.40 Safari/537.36", "Chrome, Windows"},
		{"Mozilla/5.0 (X11; Linux aarch64; rv:146.0) Gecko/20100101 Firefox/146.0", "Firefox, Linux"},
		{"Mozilla/5.0 (Android 16; Mobile; rv:146.0) Gecko/146.0 Firefox/146.0", "Firefox, Android"},
		{"Mozilla/5.0 (iPad; CPU OS 26_1 like Mac OS X)" + apple + "Version/26.1 Mobile/15E148 Safari/604.1", "Safari, iOS"},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 26_1 like Mac OS X)" + apple + "Version/26.1 Mobile/15E148 Safari/604.1", "Safari, iOS"},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)" + apple + "Version/26.2 Safari/605.1.15", "Safari, macOS"},

		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) BozenaReader/4.2", "Windows"},
		{"Firefox/146.0", "Firefox"},

		{"python-requests/2.32.5 comment-poster", ""},
		{"The Incutio XML-RPC PHP Library -- WordPress/7.1.5", ""},
		{"Bozena Kolar, bozena@post.test", ""},
		{"Mozilla/5.0", ""},
		{"", ""},
	}
	var agents []string
	for _, c := range cases {
		agents = append(agents, c.agent)
	}
	for i, got := range commentsWith(t, "comment_agent", agents...) {
		if got != cases[i].want {
			t.Errorf("%q became %q, want %q", cases[i].agent, got, cases[i].want)
		}
	}
}
