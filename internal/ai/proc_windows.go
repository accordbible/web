//go:build windows

package ai

import "os/exec"

func configureProcessGroup(cmd *exec.Cmd) {
	// Default Windows process handling.
}

func killProcessGroup(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = cmd.Process.Kill()
}
