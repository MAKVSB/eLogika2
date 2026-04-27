//go:build windows
// +build windows

package handlers

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows" // Use this for Windows-specific constants
)

func launchDetached(path string) error {
	cmd := exec.Command(path)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		// windows.DETACHED_PROCESS is properly defined only in the x/sys/windows package
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS,
	}
	return cmd.Start()
}
