package main_test

import "testing"

// Only a value of NO_COLOR turns the colors off (https://no-color.org).
//
// M-004.AC-09 (F-25)
func TestEmptyNoColorKeepsTheColorsInATerminal(t *testing.T) {
	folder := newFolder(t, map[string]string{"dump.sql": dumpWithAllLines()})

	printed, _ := runInTerminal(t, folder, []string{"TERM=xterm-256color", "NO_COLOR="}, "dump.sql", "-o", "copy.sql")

	if want := colored(textOfAllLines); printed != want {
		t.Errorf("the text in the terminal is\n%q\nwant\n%q", printed, want)
	}
}
