package report

import (
	"os"
	"syscall"
	"unsafe"
)

// Colors reports whether a text in this file gets colors: it must be a
// terminal that knows them, and the user must not have set NO_COLOR
// (https://no-color.org).
func Colors(file *os.File) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	// Only a terminal has these settings. Another device, such as /dev/null,
	// gives an error.
	var settings syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, file.Fd(), getSettings,
		uintptr(unsafe.Pointer(&settings))) //nolint:gosec // the system writes one syscall.Termios
	return errno == 0
}
