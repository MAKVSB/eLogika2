//go:build windows
// +build windows

package handlers

import (
	"os/exec"
	"syscall"
)

func launchDetached(path string) error {
	cmd := exec.Command(path)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		// This constant ONLY exists when GOOS=windows
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | syscall.DETACHED_PROCESS,
	}
	return cmd.Start()
}
