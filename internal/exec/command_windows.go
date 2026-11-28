//go:build windows

package exec

import (
	"os/exec"
	"syscall"
)

// createNoWindow runs console tools such as plumesign without a new window.
const createNoWindow = 0x08000000

// hideWindow keeps the console window of a console program off the screen:
// no window is created for the child, and its standard handles still reach
// the pipes of the caller.
func hideWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= createNoWindow
}
