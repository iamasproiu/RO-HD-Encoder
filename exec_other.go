//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

var command = exec.Command
var commandContext = exec.CommandContext

func suspend(p *os.Process, pause bool) error {
	if pause {
		return p.Signal(syscall.SIGSTOP)
	}
	return p.Signal(syscall.SIGCONT)
}
