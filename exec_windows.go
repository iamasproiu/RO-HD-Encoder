package main

import (
	"context"
	"os/exec"
	"syscall"
)

func commandContext(ctx context.Context, n string, a ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, n, a...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}
func command(n string, a ...string) *exec.Cmd { return commandContext(context.Background(), n, a...) }
