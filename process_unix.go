//go:build unix

package main

import (
	"os/exec"
	"syscall"
)

func configureCancellation(cmd *exec.Cmd) {
	// Terminate the whole group if EOF did not stop the helper.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
