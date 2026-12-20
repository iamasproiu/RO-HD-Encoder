package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func commandContext(ctx context.Context, n string, a ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, n, a...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}
func command(n string, a ...string) *exec.Cmd { return commandContext(context.Background(), n, a...) }

// suspend pauses or resumes every thread of a process (Task Manager's
// "Suspend"); the encode continues exactly where it stopped.
func suspend(p *os.Process, pause bool) error {
	k := syscall.NewLazyDLL("kernel32.dll")
	nt := syscall.NewLazyDLL("ntdll.dll")
	h, _, e := k.NewProc("OpenProcess").Call(0x800, 0, uintptr(p.Pid))
	if h == 0 {
		return e
	}
	defer k.NewProc("CloseHandle").Call(h)
	fn := "NtResumeProcess"
	if pause {
		fn = "NtSuspendProcess"
	}
	if r, _, _ := nt.NewProc(fn).Call(h); r != 0 {
		return fmt.Errorf("NTSTATUS %x", r)
	}
	return nil
}
