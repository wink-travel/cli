//go:build unix

// Package procgroup keeps a program wink starts out of the reach of the terminal's Ctrl-C.
package procgroup

import (
	"os/exec"
	"syscall"
)

// Detach puts the program in a process group of its own, so that an interrupt typed at the
// terminal reaches wink alone, which then decides what to stop.
func Detach(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}
