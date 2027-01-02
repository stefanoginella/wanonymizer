package main_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// openTerminal opens a pseudo terminal of the system. What a program writes
// to the second file can be read from the first one. The sandbox of an agent
// can forbid it, and then this test must run outside of the sandbox.
func openTerminal(t *testing.T) (reader, screen *os.File) {
	t.Helper()
	reader, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatalf("the system gives no pseudo terminal: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close() })
	control := func(request uintptr, argument unsafe.Pointer) {
		if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, reader.Fd(), request, uintptr(argument)); errno != 0 {
			t.Fatalf("the system gives no pseudo terminal: %v", errno)
		}
	}
	name := ""
	if runtime.GOOS == "darwin" {
		const grant, unlock, getName = 0x20007454, 0x20007452, 0x40807453
		var text [128]byte
		control(grant, nil)
		control(unlock, nil)
		control(getName, unsafe.Pointer(&text[0])) //nolint:gosec // the system writes at most these 128 bytes
		name = string(text[:bytes.IndexByte(text[:], 0)])
	} else {
		const setLock, getNumber = 0x40045431, 0x80045430
		var locked, number int32
		control(setLock, unsafe.Pointer(&locked))   //nolint:gosec // the system reads one number
		control(getNumber, unsafe.Pointer(&number)) //nolint:gosec // the system writes one number
		name = "/dev/pts/" + strconv.Itoa(int(number))
	}
	screen, err = os.OpenFile(name, os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatalf("the system gives no pseudo terminal: %v", err)
	}
	t.Cleanup(func() { _ = screen.Close() })
	return reader, screen
}

// runInTerminal runs the program with its stderr in a terminal, and returns
// the text there and the exit code.
func runInTerminal(t *testing.T, folder string, environment []string, args ...string) (printed string, code int) {
	t.Helper()
	program, err := buildProgram()
	if err != nil {
		t.Fatal(err)
	}
	reader, screen := openTerminal(t)
	const end = "\x00end of the run\x00" // no text of the program
	text := make(chan string, 1)
	go func() {
		var all []byte
		block := make([]byte, 4096)
		for !bytes.Contains(all, []byte(end)) {
			n, err := reader.Read(block)
			all = append(all, block[:n]...)
			if err != nil {
				break
			}
		}
		text <- string(all)
	}()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir, cmd.Stderr = folder, screen
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(variable string) bool {
		return strings.HasPrefix(variable, "TERM=") || strings.HasPrefix(variable, "NO_COLOR=")
	}), environment...)
	_ = cmd.Run() // The exit code says more than the error.
	if _, err := screen.WriteString(end); err != nil {
		t.Fatal(err)
	}
	select {
	case all := <-text:
		printed, _, _ = strings.Cut(all, end)
	case <-time.After(time.Minute):
		t.Fatal("the terminal gives no text")
	}
	return strings.ReplaceAll(printed, "\r\n", "\n"), cmd.ProcessState.ExitCode()
}

const (
	red     = "\x1b[31m"
	green   = "\x1b[32m"
	yellow  = "\x1b[33m"
	noColor = "\x1b[0m"
)

// colored puts each line with one of these starts into a color.
func colored(text string) string {
	var lines strings.Builder
	for line := range strings.Lines(text) {
		line = strings.TrimSuffix(line, "\n")
		switch {
		case strings.HasPrefix(line, "changed: "):
			line = green + line + noColor
		case strings.HasPrefix(line, "kept by its rules: "), strings.HasPrefix(line, "emptied, no rule: "):
		default:
			line = yellow + line + noColor
		}
		lines.WriteString(line + "\n")
	}
	return lines.String()
}

// The dump has all kinds of lines: a table that changes, one that stays, and
// one without a rule, a column, an option, a key, and a trigger without a
// rule, a value that cannot be read, and no last line.
func dumpWithAllLines() string {
	return dumpStart + createUsers("wp_users", "`acme_note` text") +
		"INSERT INTO `wp_users` (`ID`, `user_login`) VALUES (1,'vlasta');\n" +
		createCore("terms", "wp_terms") + insertCore("terms", "wp_terms", rowOf{}) +
		createNotes + "INSERT INTO `wp_notes` VALUES (1,'a note');\n" +
		createCore("options", "wp_options") + insertCore("options", "wp_options", option("acme_size", "9"), option("widget_rss", "no list")) +
		createCore("postmeta", "wp_postmeta") + insertCore("postmeta", "wp_postmeta", meta("acme_color", "blue")) +
		"DELIMITER ;;\nCREATE TRIGGER `acme_log` BEFORE INSERT ON `wp_notes` FOR EACH ROW SET NEW.id = 1 ;;\nDELIMITER ;\n"
}

const textOfAllLines = "changed: wp_users (1 row)\n" +
	"changed: wp_options (2 rows)\n" +
	"kept by its rules: wp_terms (1 row)\n" +
	"kept by its rules: wp_postmeta (1 row)\n" +
	"emptied, no rule: wp_notes (1 row removed)\n" +
	"not changed, no rule: column wp_users.acme_note\n" +
	"not changed, no rule: option acme_size\n" +
	"not changed, no rule: postmeta key acme_color (1 row)\n" +
	"not changed: trigger acme_log\n" +
	"emptied, not readable: option widget_rss (1 value)\n" +
	cutWarning + endWarning +
	"check: 1 column, 1 option, 1 key, 1 trigger, 1 value that was not readable\n"

// M-004.AC-09
func TestLinesHaveTheirColorInATerminal(t *testing.T) {
	folder := newFolder(t, map[string]string{"dump.sql": dumpWithAllLines()})

	printed, code := runInTerminal(t, folder, []string{"TERM=xterm-256color"}, "dump.sql", "-o", "copy.sql")

	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if want := colored(textOfAllLines); printed != want {
		t.Errorf("the text in the terminal is\n%q\nwant\n%q", printed, want)
	}
}

// M-004.AC-09
func TestErrorOfAStoppedRunIsRedInATerminal(t *testing.T) {
	folder := newFolder(t, map[string]string{"dump.sql": unreadable})

	printed, code := runInTerminal(t, folder, []string{"TERM=xterm-256color"}, "dump.sql", "-o", "copy.sql")

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if want := red + "wanonymizer: dump.sql: line 1: unknown statement" + noColor + "\n"; printed != want {
		t.Errorf("the text in the terminal is\n%q\nwant\n%q", printed, want)
	}
}

// M-004.AC-09
func TestTextHasNoColorWhenTheUserOrTheTerminalWantsNone(t *testing.T) {
	for name, environment := range map[string][]string{
		"NO_COLOR":      {"TERM=xterm-256color", "NO_COLOR=1"},
		"dumb terminal": {"TERM=dumb"},
	} {
		t.Run(name, func(t *testing.T) {
			folder := newFolder(t, map[string]string{"dump.sql": dumpWithAllLines(), "broken.sql": unreadable})

			printed, _ := runInTerminal(t, folder, environment, "dump.sql", "-o", "copy.sql")
			stopped, _ := runInTerminal(t, folder, environment, "broken.sql", "-o", "other.sql")

			checkText(t, printed, textOfAllLines)
			checkText(t, stopped, "wanonymizer: broken.sql: line 1: unknown statement\n")
		})
	}
}

// Here, the text goes into a pipe, and TERM has the value of a terminal.
//
// M-004.AC-09
func TestTextHasNoColorWithoutATerminal(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")

	_, printed := anonymize(t, dumpWithAllLines())

	checkText(t, printed, textOfAllLines)
}
