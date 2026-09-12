//go:build windows

package runner

import (
	"fmt"
	"os/exec"
	"syscall"
)

// setupProcessGroup configures Windows process group isolation.
func setupProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
}

// killProcessTree terminates the command and all its children on Windows.
func killProcessTree(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	killCmd := exec.Command("taskkill", "/F", "/T", "/PID", fmt.Sprintf("%d", cmd.Process.Pid))
	_ = killCmd.Run()
}
