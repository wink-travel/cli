//go:build !unix && !windows

// Package procgroup keeps a program wink starts out of the reach of the terminal's Ctrl-C.
package procgroup

import "os/exec"

// Detach does nothing where there are no process groups.
func Detach(*exec.Cmd) {}
