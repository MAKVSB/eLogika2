//go:build linux || darwin

package handlers

import (
	"os/exec"
	"syscall"
)

func launchDetached(path string) error {
	cmd := exec.Command(path)
	// On Unix, we set the Process Group ID to detach it
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
		Pgid:    0,
	}
	return cmd.Start()
}
