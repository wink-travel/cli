//go:build unix

package credential

import (
	"fmt"
	"syscall"
)

func printProcessGroup() { fmt.Println(syscall.Getpgrp()) }
