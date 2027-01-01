package replace

import (
	"slices"
	"strings"
)

// A known browser or system has one of these marks in the text that a browser
// sends.
type known struct {
	name  string
	marks []string
}

// The order matters: most browsers also have the marks of those after them,
// and so do Android and iOS. The marks need their capital letters, because
// Microsoft has the letters of CrOS.
var (
	browsers = []known{
		{"Edge", []string{"Edg/", "EdgA/", "EdgiOS/", "Edge/"}},
		{"Opera", []string{"OPR/", "OPT/", "OPX/", "OPiOS/", "Opera/"}},
		{"Samsung Internet", []string{"SamsungBrowser/"}},
		{"Chrome", []string{"Chrome/", "CriOS/"}},
		{"Firefox", []string{"Firefox/", "FxiOS/"}},
		{"Safari", []string{"Safari/"}},
	}
	systems = []known{
		{"Android", []string{"Android"}},
		// On an iPad, a browser can say that it runs on a Mac. Then only its
		// own mark shows the system.
		{"iOS", []string{"iPhone", "iPad", "iPod", "EdgiOS/", "OPiOS/", "CriOS/", "FxiOS/"}},
		{"ChromeOS", []string{"CrOS"}},
		{"Windows", []string{"Windows"}},
		{"macOS", []string{"Macintosh", "Mac OS X"}},
		{"Linux", []string{"Linux"}},
	}
)

// Browser replaces the text that a browser sends with its name and its system,
// such as Firefox, Linux. When only one of the two is known, it returns only
// this one, and nothing when none is. So each result is from the lists above,
// and many values get the same one.
func (*Replacer) Browser(value string, limit int) (string, error) {
	browser, system := find(browsers, value), find(systems, value)
	text := browser + system
	if browser != "" && system != "" {
		text = browser + ", " + system
	}
	if limit > 0 && len(text) > limit {
		return "", errNoRoom
	}
	return text, nil
}

// find returns the name of the first entry that has a mark in the text.
func find(list []known, text string) string {
	for _, k := range list {
		if slices.ContainsFunc(k.marks, func(mark string) bool { return strings.Contains(text, mark) }) {
			return k.name
		}
	}
	return ""
}
