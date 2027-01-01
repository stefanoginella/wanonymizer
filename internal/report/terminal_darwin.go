package report

import "syscall"

// getSettings asks the system for the settings of a terminal.
const getSettings = syscall.TIOCGETA
